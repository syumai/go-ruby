package ruby_test

import (
	"context"
	"github.com/syumai/go-ruby"
	"testing"
	"testing/fstest"
)

func TestAppFiles(t *testing.T) {
	files := fstest.MapFS{
		"app/start.rb":   {Data: []byte(`require_relative 'part'; require 'message'; puts [Part,Message].join; File.write('/tmp/output','ok')`)},
		"app/part.rb":    {Data: []byte("Part=42")},
		"lib/message.rb": {Data: []byte("Message='!'")},
	}
	cfg := ruby.Config{FS: files, LoadPaths: []string{"/lib"}}
	r, err := ruby.Run(t.Context(), "load '/app/start.rb'", cfg)
	if err != nil || r.Status != 0 || r.Stdout != "42!\n" {
		t.Fatal(r, err)
	}
	r, err = ruby.Run(t.Context(), "p File.exist?('/tmp/output')", cfg)
	if err != nil || r.Stdout != "false\n" {
		t.Fatal(r, err)
	}
}

func TestLibraries(t *testing.T) {
	s, err := ruby.NewSession(t.Context(), ruby.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	for code, want := range map[string]string{
		`require "yaml"; YAML.safe_load("n: 42")["n"]`:                      "42",
		`require "erb"; ERB.new("<%= 6*7 %>").result.to_i`:                  "42",
		`require "date"; Date.iso8601("2026-01-01").year`:                   "2026",
		`require "bigdecimal"; (BigDecimal("4.2")*10).to_i`:                 "42",
		`require "strscan"; StringScanner.new("42").scan_integer`:           "42",
		`require "zlib"; Zlib.inflate(Zlib.deflate("42")).to_i`:             "42",
		`require "openssl"; OpenSSL::HMAC.hexdigest("SHA256","key","data")`: `"5031fe3d989c6d1537a013fa6e739da23463fdaec3b70137d828e36ace221bd0"`,
		`require "openssl"; c=OpenSSL::Cipher.new("aes-256-ctr"); c.encrypt; c.key="a"*32; iv=c.random_iv; buf=c.update("42"); c.decrypt; c.key="a"*32; c.iv=iv; c.update(buf).to_i`: "42",
		`IO.pipe { |r,w| w.write("42");w.close;r.read.to_i }`:                                             "42",
		`require "timeout"; begin; Timeout.timeout(0.01){loop { 1 + 2 }}; rescue Timeout::Error; 42; end`: "42",
	} {
		r, err := s.Eval(t.Context(), code)
		if err != nil || r.Value != want {
			t.Fatalf("%s returned %v %v", code, r, err)
		}
	}
}

func TestAuthenticatedSession(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
require 'openssl'
[128, 256].each do |bits|
  c = OpenSSL::Cipher.new("aes-#{bits}-gcm")
  raise unless c.key_len == bits / 8
  key = Random.urandom(c.key_len)
  c.encrypt
  c.key = key
  iv = c.random_iv
  c.auth_data = 'session'
  data = c.update('42') + c.final
  tag = c.auth_tag(16)
  read = lambda do |purpose|
    c.decrypt
    c.key = key
    c.iv = iv
    c.auth_tag = tag
    c.auth_data = purpose
    c.update(data) + c.final
  end
  raise unless read.call('session') == '42'
  begin
    read.call('other')
    raise 'unexpected success'
  rescue OpenSSL::Cipher::CipherError
    next
  end
end
puts 'ok'
`, ruby.Config{})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" {
		t.Fatal(r, err)
	}
}

func TestLinkedGems(t *testing.T) {
	for range 2 {
		r, err := ruby.Run(t.Context(), `
require "rubygems"
gem "sqlite3", ">= 2.1"
require "sqlite3"
gem "msgpack", ">= 1.7"
require "msgpack"
db = SQLite3::Database.new("/tmp/items.sqlite3")
db.execute("CREATE TABLE items (name text)")
db.execute("INSERT INTO items VALUES (?)", ["紅茶"])
db.close
db = SQLite3::Database.new("/tmp/items.sqlite3")
rows = db.execute("SELECT name FROM items")
raise unless MessagePack.unpack(rows.to_msgpack) == [["紅茶"]]
db.close
puts "ok"
`, ruby.Config{})
		if err != nil || r.Status != 0 || r.Stdout != "ok\n" {
			t.Fatal(r, err)
		}
	}
}

func TestSQLiteTimeout(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
require "sqlite3"
require "timeout"
db = SQLite3::Database.new(":memory:")
[true, false].each do |as_hash|
  db.results_as_hash = as_hash
  db.prepare("WITH RECURSIVE seq(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM seq WHERE x<20000) SELECT x FROM seq") do |stmt|
    begin
      Timeout.timeout(0.001) { stmt.execute.to_a }
      raise "timeout missing"
    rescue Timeout::Error
      raise if stmt.done?
    end
  end
  raise unless db.get_first_value("SELECT 42") == 42
end
db.close
puts "ok"
`, ruby.Config{})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" {
		t.Fatal(r, err)
	}
}
