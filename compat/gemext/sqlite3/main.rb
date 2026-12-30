require "sqlite3"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("sqlite3") == "2.12.0"
%w[open prepare step bind errmsg errcode_ set_busy_timeout].each do |op|
  raise op unless SQLite3::NativeMemory.method(op).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
end
db = SQLite3::Database.new(":memory:")
raise unless db.is_a?(SQLite3::MemoryDatabase)
raise unless db.errcode == 0 && db.errmsg.is_a?(String)
db.statement_timeout = 1000
db.extended_result_codes = true
raise unless db.get_first_value("select 1") == 1
db.extended_result_codes = false
db.statement_timeout = 0
db.busy_timeout = 250
raise unless db.get_first_value("PRAGMA busy_timeout") == 250
db.execute("create table books (id integer primary key, title text unique, cover blob)")
db.transaction do
  raise unless db.transaction_active?
  db.execute("insert into books(title,cover) values (?,?)", ["雪", "a\x00b".b])
  raise unless db.changes == 1 && db.last_insert_row_id == 1
end
GC.start
db.transaction
db.execute("delete from books")
db.rollback
raise unless db.execute("select * from books") == [[1,"雪","a\x00b".b]]
raise unless db.execute("select :n, ?, null", {n: 2.5}) == [[2.5,nil,nil]]
db.prepare("select title from books where id=?") do |stmt|
  raise unless stmt.columns == ["title"]
  raise unless stmt.execute!(1) == [["雪"]] && stmt.execute!(2) == []
end
begin
  db.execute("insert into books(title) values (?)", ["雪"])
  raise "duplicate accepted"
rescue SQLite3::ConstraintException
end
begin
  db.execute("attach database ':memory:' as other")
  raise "attach accepted"
rescue SQLite3::SQLException
end
if SQLite3::NativeMemory.can_deserialize
  copy = SQLite3::Database.new(":memory:")
  copy.deserialize(db.serialize)
  raise unless copy.get_first_value("select title from books") == "雪"
  begin
    copy.execute("attach database 'x' as other")
    raise "attach accepted after deserialize"
  rescue SQLite3::SQLException
  end
  copy.close
end
stale = db.prepare("select 1")
old_id = db.native_id
db.close
raise unless db.closed? && stale.closed?
SQLite3::Database.new(":memory:", results_as_hash: true) do |other|
  begin
    SQLite3::NativeMemory.changes(old_id)
    raise "stale connection accepted"
  rescue SQLite3::SQLException
  end
  raise unless other.execute("select 42 as answer") == [{"answer"=>42}]
end
file = "/tmp/sdk-file.sqlite3"
SQLite3::Database.new(file) do |disk|
  raise if disk.is_a?(SQLite3::MemoryDatabase)
  disk.execute("create table if not exists saved (id integer primary key)")
  disk.execute("insert or replace into saved values (42)")
end
SQLite3::Database.new(file) do |disk|
  raise unless disk.execute("select id from saved") == [[42]]
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} sqlite3 2.12.0 memory"
