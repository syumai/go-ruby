package ruby_test

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	ruby "github.com/syumai/go-ruby"
)

func TestDataDir(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "store")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "private"), []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../private", filepath.Join(dir, "outside")); err != nil {
		t.Fatal(err)
	}
	cfg := ruby.Config{DataDir: dir}
	for _, code := range []string{
		`Dir.mkdir("/data/child")
 File.binwrite("/data/child/tmp","a\x00b")
 File.rename("/data/child/tmp","/data/record")
 Dir.rmdir("/data/child")
 File.write("/tmp/private","ephemeral")
 raise if File.readable?("/data/../private")
 begin
   File.read("/data/outside")
   raise "followed a host link outside the mount"
 rescue SystemCallError
 end
 begin
   File.rename("/tmp/private","/data/escape")
   raise "cross mount rename"
 rescue SystemCallError
 end
 require "sqlite3"
 db=SQLite3::Database.new("/data/test.sqlite3")
 db.execute("create table things(id integer)")
 db.execute("insert into things values (42)")
 db.close`,
		`raise if File.exist?("/tmp/private")
 raise unless File.binread("/data/record")=="a\x00b"
 require "sqlite3"
 db=SQLite3::Database.new("/data/test.sqlite3")
 raise unless db.get_first_value("select id from things")==42
 db.close
 File.unlink("/data/record")`,
	} {
		r, err := ruby.Run(t.Context(), code, cfg)
		if err != nil || r.Status != 0 {
			t.Fatal(r, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "test.sqlite3")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "record")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestRejectDataDir(t *testing.T) {
	dir := t.TempDir()
	for _, cfg := range []ruby.Config{
		{DataDir: "/"},
		{DataDir: filepath.Join(dir, "missing")},
		{DataDir: dir, FS: fstest.MapFS{"data/x": &fstest.MapFile{}}},
	} {
		if s, err := ruby.NewSession(t.Context(), cfg); err == nil {
			s.Close(t.Context())
			t.Fatal("invalid mount accepted")
		}
	}
}

func TestGuestHardLinks(t *testing.T) {
	for _, dir := range []string{"", t.TempDir()} {
		r, err := ruby.Run(t.Context(), `
    File.write("/tmp/a","a")
    File.link("/tmp/a","/tmp/b")
    raise unless File.identical?("/tmp/a","/tmp/b") && File.stat("/tmp/a").nlink == 2
    File.write("/tmp/b","b")
    raise unless File.read("/tmp/a") == "b"
    File.unlink("/tmp/a")
    raise unless File.stat("/tmp/b").nlink == 1
    if File.directory?("/data")
      File.write("/data/file","disk")
      File.open("/data/file") do |disk|
        begin
          disk.flock(File::LOCK_SH | File::LOCK_NB)
          raise "host lock accepted"
        rescue Errno::ENOTSUP
        end
      end
      [["/tmp/b","/data/new"],["/data/file","/tmp/new"],["/data/file","/data/alias"]].each do |src,dst|
        begin
          File.link(src,dst)
          raise "unexpected host hard link"
        rescue Errno::EACCES, Errno::EPERM, Errno::EXDEV
        end
      end
    end`, ruby.Config{DataDir: dir})
		if err != nil || r.Status != 0 {
			t.Fatal(r, err)
		}
	}
}
