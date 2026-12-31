package ruby_test

import (
	"testing"

	ruby "github.com/syumai/go-ruby"
)

func TestSQLitePrivateVFS(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
  require "sqlite3"
  path = "/tmp/file.db"
  a,b,c = 3.times.map { SQLite3::Database.new(path) }
  def busy
    yield
    raise "missing busy lock"
  rescue SQLite3::BusyException
  end
  a.execute("create table data (id integer)")
  a.execute("begin immediate")
  b.execute("select * from data")
  busy { b.execute("insert into data values(1)") }
  a.execute("rollback")
  b.execute("begin")
  b.execute("select * from data")
  a.execute("begin immediate")
  a.execute("insert into data values(2)")
  busy { a.execute("commit") }
  busy { c.execute("select * from data") }
  b.execute("rollback")
  a.execute("commit")
  raise unless a.get_first_value("pragma journal_mode=wal") == "wal"
  a.execute("pragma wal_autocheckpoint=0")
  b.execute("begin")
  raise unless b.get_first_value("select count(*) from data") == 1
  a.execute("insert into data values(3)")
  raise unless File.size?(path + "-wal")
  raise unless b.get_first_value("select count(*) from data") == 1
  b.execute("commit")
  raise unless b.get_first_value("select count(*) from data") == 2
  b.execute("begin immediate")
  busy { a.execute("begin immediate") }
  b.execute("rollback")
  [a,b,c].each(&:close)
  SQLite3::Database.new(path) do |db|
    raise unless db.get_first_value("pragma integrity_check") == "ok"
    raise unless db.get_first_value("select count(*) from data") == 2
  end
  SQLite3::Database.new("/data/store.db") do |db|
    raise if db.get_first_value("pragma journal_mode=wal") == "wal"
  end
 `, ruby.Config{DataDir: t.TempDir()})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}
