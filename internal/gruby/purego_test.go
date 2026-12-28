package gruby

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPureGoBuild(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "check.rb")
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte("SPDX-License-Identifier: MIT\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source := `
raise unless GRUBY_PUREGO && GRUBY_NATIVE_GEMS.empty?
%w[bcrypt_ext msgpack/msgpack sqlite3/sqlite3_native racc/cparse].each do |name|
  begin
    require name
    raise "native feature available: #{name}"
  rescue LoadError
  end
end
require "bcrypt"
hash = BCrypt::Password.create("tea", cost: 4)
raise unless hash == "tea" && !(hash == "other")
require "msgpack"
data = {"茶" => [1, -2, true, nil, 1.5]}
raise unless MessagePack.unpack(data.to_msgpack) == data
raise unless MessagePack.pack([1, true]).unpack1("H*") == "9201c3"
require "racc/grammarfileparser"
raise unless Racc::Parser.racc_runtime_type == "ruby"
Racc::GrammarFileParser.parse("class Sum\nrule\n start: INTEGER\nend\n")
require "sqlite3"
db = SQLite3::Database.new(":memory:")
db.execute("CREATE TABLE notes (body TEXT)")
db.transaction { db.execute("INSERT INTO notes VALUES (?)", ["tea"]) }
raise unless db.get_first_value("SELECT body FROM notes") == "tea"
begin
 db.transaction { db.execute("DELETE FROM notes"); raise "rollback" }
rescue RuntimeError
end
raise unless db.get_first_value("SELECT COUNT(*) FROM notes") == 1
begin
 SQLite3::Database.new("blocked.db")
 raise "host path accepted"
rescue SQLite3::CantOpenException
end
["ATTACH DATABASE ':memory:' AS another", "PRAGMA temp_store=FILE", "VACUUM INTO 'blocked.db'"].each do |statement|
 begin
   db.execute(statement)
   raise "forbidden statement accepted: #{statement}"
 rescue SQLite3::SQLException
 end
end
blob = SQLite3::Blob.new(data.to_msgpack)
db.transaction { db.execute("INSERT INTO notes VALUES (?)", [blob]) }
bytes = db.get_first_value("SELECT body FROM notes WHERE rowid = ?", db.last_insert_row_id)
raise unless bytes == blob && MessagePack.unpack(bytes) == data
db.close
puts "portable"
`
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	bin := filepath.Join(dest, "portable")
	var log bytes.Buffer
	if buildApp(t.Context(), false, []string{"-purego", "-o", bin, file}, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	for _, args := range [][]string{nil, {"licenses", "-strict"}} {
		cmd := exec.CommandContext(t.Context(), bin, args...)
		cmd.Dir = dest
		cmd.Env = []string{"PATH="}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %.800s ... %.800s", err, out, out[max(0, len(out)-800):])
		}
		if len(args) == 0 && string(out) != "portable\n" {
			t.Fatal(string(out))
		}
		if len(args) > 0 && (bytes.Contains(out, []byte("Native gem ")) || !bytes.Contains(out, []byte("modernc.org/sqlite"))) {
			t.Fatal("incorrect purego notices")
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "blocked.db")); !os.IsNotExist(err) {
		t.Fatal("unexpected database file")
	}
}

func TestPureGoRejectsCustomReactor(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "internal/internal/wasm2go"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := stagePureGo(root, t.TempDir()); err == nil || !strings.Contains(err.Error(), "custom") {
		t.Fatal(err)
	}
}

func TestPureGoRejectsSharedObjects(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"main.rb", "lib.so"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("ignored"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := packApp(root, "main.rb", filepath.Join(t.TempDir(), "app.zip"), true); err == nil || !strings.Contains(err.Error(), "lib.so") {
		t.Fatal(err)
	}
}
