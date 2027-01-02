require "sqlite3"
raise unless RUBY_PLATFORM == "wasm64-wasi" && GRUBY_NATIVE_GEMS.fetch("sqlite3") == "2.12.0"
%w[open packaged_version prepare step bind receive supply errmsg errcode_ enable_load_extension load_extension_internal set_busy_timeout backup_init register_function register_collation callback_step callback_batch authorized_prepare].each do |op|
  raise op unless SQLite3::NativeMemory.method(op).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
end
db = SQLite3::Database.new(":memory:")
raise unless db.instance_of?(SQLite3::Database) && db.is_a?(SQLite3::MemoryDatabase)
raise unless SQLite3::VERSION_INFO.dig(:sqlite, :packaged)
if ARGV == ["fork"]
  statement = db.prepare("select 42")
  pid = Process.fork do
    raise "inherited live handles" unless db.closed? && statement.closed?
    fresh = SQLite3::Database.new(":memory:")
    db.close
    raise unless fresh.get_first_value("select 1") == 1
    fresh.close
  end
  raise unless Process.wait2(pid).last.success?
  raise unless statement.step == [42]
  statement.close
  db.close
  puts "ok fork isolated sqlite3 handles"
  exit 0
end
raise unless db.get_first_value("select sqlite_version()") == SQLite3::SQLITE_VERSION
raise unless db.get_first_value("select count(*) from sqlite_dbpage").is_a?(Integer)
raise unless db.execute("select * from dbstat").is_a?(Array)
raise unless db.errcode == 0 && db.errmsg.is_a?(String)
SQLite3::Database.new(":memory:") do |pages|
  pages.execute("CREATE TABLE sample(value)")
  raise unless pages.get_first_value("SELECT count(*) FROM sqlite_dbpage") > 0
  begin
    pages.execute("UPDATE sqlite_dbpage SET data=data WHERE pgno=1")
    raise "raw page write accepted"
  rescue SQLite3::Exception => error
    raise unless error.message.include?("read-only")
  end
end
def rejects_extension
  yield
  raise "unexpected extension access"
rescue SQLite3::Exception
end
rejects_extension { db.load_extension("uint") }
raise unless db.enable_load_extension(true).equal?(db)
rejects_extension { db.load_extension("/tmp/uint") }
rejects_extension { db.execute("SELECT load_extension('uint')") }
SQLite3::Database.new(":memory:") do |other|
  rejects_extension { other.load_extension("uint") }
end
raise unless db.load_extension("uint").equal?(db)
db.enable_load_extension(false)
rejects_extension { db.load_extension("uint") }
query = "SELECT 'x9' < 'x10' COLLATE uint, 'x001' = 'x1' COLLATE uint"
raise unless db.get_first_row(query) == [1, 1]
SQLite3::Database.new(":memory:", extensions: ["uint"]) do |other|
  raise unless other.get_first_row(query) == [1, 1]
  rejects_extension { other.load_extension("uint") }
end
# Warm the call sites before measuring the guest bridge. Keep the row
# alive across subsequent calls to detect accidental reply-buffer reuse.
db.prepare("select ?") do |statement|
  ["雪", "abc".encode("ISO-8859-1")].each do |text|
    expected = text.encode(Encoding::UTF_8)
    rows = []
    2.times do |pass|
      statement.reset!
      start = GC.stat(:total_allocated_objects)
      statement.bind_param(1, text)
      binds = GC.stat(:total_allocated_objects) - start
      rows << statement.step
      start = GC.stat(:total_allocated_objects)
      done = statement.step
      steps = GC.stat(:total_allocated_objects) - start
      raise unless done.nil? && rows.all? { |row| row == [expected] }
      raise "guest allocations: bind=#{binds}, step=#{steps}" if pass == 1 && (binds != 0 || steps != 0)
    end
  end
end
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
traced = []
db.trace { |sql| traced << sql }
raise unless db.get_first_value("select 42") == 42 && traced == ["select 42"]
db.trace { raise "trace failure" }
begin
  db.execute("select 1")
  raise "trace exception lost"
rescue RuntimeError => error
  raise unless error.message == "trace failure"
ensure
  db.trace(nil)
end
probe_db = SQLite3::Database.new(":memory:")
other_values = []
db.trace do
  other_values << probe_db.get_first_value("select 3")
  begin
    db.close
    raise "active connection closed"
  rescue SQLite3::BusyException
  end
end
db.execute("select 1")
db.trace(nil)
raise unless other_values == [3]
probe_db.close
db.authorizer = proc { false }
begin
  db.prepare("select 1")
  raise "unexpected permission"
rescue SQLite3::AuthorizationException
end
db.authorizer = proc { true }
raise unless db.get_first_value("select 2") == 2
begin
  db.execute("attach database ':memory:' as other")
  raise "attach accepted"
rescue SQLite3::AuthorizationException
end
db.authorizer = nil
destination = SQLite3::Database.new(":memory:")
backup = SQLite3::Backup.new(destination, "main", db, "main")
GC.start
raise unless backup.step(-1) == SQLite3::Constants::ErrorCode::DONE
raise unless backup.pagecount > 0 && backup.remaining.zero?
backup.finish
raise unless destination.get_first_value("select title from books") == "雪"
destination.close
if SQLite3::NativeMemory.can_deserialize
  copy = SQLite3::Database.new(":memory:")
  busy = false
  copy.trace do
    begin
      SQLite3::Backup.new(copy, "main", db, "main")
      raise "backup started during deserialize"
    rescue SQLite3::BusyException
      busy = true
    end
  end
  copy.deserialize(db.serialize)
  copy.trace(nil)
  raise "missing deserialize trace" unless busy
  raise unless copy.get_first_value("select title from books") == "雪"
  begin
    copy.execute("attach database 'x' as other")
    raise "attach accepted after deserialize"
  rescue SQLite3::AuthorizationException
  end
  copy.close
  disk = SQLite3::Database.new("/tmp/backup.db")
  restored = SQLite3::Database.new(":memory:")
  bridge = SQLite3::Backup.new(disk, "main", db, "main")
  raise unless bridge.step(-1) == SQLite3::Constants::ErrorCode::DONE
  bridge.finish
  raise unless disk.get_first_value("select title from books") == "雪"
  disk.execute("create table blobs as select zeroblob(4096) as value")
  5.times { disk.execute("insert into blobs select * from blobs") }
  bridge = SQLite3::Backup.new(restored, "main", disk, "main")
  raise unless bridge.step(1) == SQLite3::Constants::ErrorCode::OK
  raise unless bridge.remaining > 0
  begin
    restored.deserialize(db.serialize)
    raise "deserialized during backup"
  rescue SQLite3::BusyException
  end
  raise unless bridge.step(-1) == SQLite3::Constants::ErrorCode::DONE
  bridge.finish
  raise unless restored.get_first_value("select count(*) from blobs") == 32
  restored.close
  disk.close
end
db.define_function("double_it") { |number| number * 2 }
raise unless db.execute_batch2("select double_it(21); select null;") == [["42"], [nil]]
comparator = Object.new
def comparator.compare(left, right) = right <=> left
db.collation("reverse_order", comparator)
raise unless db.get_first_value("select 'a' > 'b' collate reverse_order") == 1
db.create_aggregate("sum_books", 1) do
  step { |ctx, item| ctx[:sum] = (ctx[:sum] || 0) + item }
  finalize { |ctx| ctx.result = ctx[:sum] }
end
raise unless db.execute("select sum_books(1), sum_books(2) from books") == [[1, 2]]
db.define_function("fail_with") { |x| raise "guest error #{x}" }
begin
  db.execute("select fail_with(9)")
  raise "callback error lost"
rescue RuntimeError => ex
  raise unless ex.message == "guest error 9"
end
raise unless db.get_first_value("select double_it(3)") == 6
# Exercise both directions of the callback copy across guest GC, including
# embedded NULs, multiple columns, and an exception before SQLite resumes.
large = "猫\0" * 32768
binary = SQLite3::Blob.new("\xff\0".b * 65536)
db.define_function("large_identity") do |value|
  raise unless value.frozen?
  GC.start
  value
end
row = db.get_first_row("select large_identity(?), large_identity(?)", [large, binary])
raise unless row == [large, binary] && row.all?(&:frozen?)
raise unless row.map(&:encoding) == [Encoding::UTF_8, Encoding::BINARY]
db.define_function("large_failure") { |value| raise "large failure" if value == large }
begin
  db.get_first_value("select large_failure(?)", [large])
  raise "lost exception"
rescue RuntimeError => ex
  raise unless ex.message == "large failure"
end
db.define_function("too_large") { "x" * (8 * 1024 * 1024 + 1) }
begin
  db.get_first_value("select too_large()")
  raise "oversized result accepted"
rescue SQLite3::SQLException => ex
  raise unless ex.message.include?("oversized")
end
db.create_aggregate("large_aggregate", 1) do
  step { |ctx, value| ctx[:value] = value }
  finalize { |ctx| ctx.result = ctx[:value] }
end
raise unless db.get_first_value("select large_aggregate(?)", [large]) == large
db.define_function("large_text") { "z" * 90000 }
raise unless db.execute_batch2("select large_text()") == [["z" * 90000]]
raise unless db.get_first_value("select large_text()") == "z" * 90000
begin
  SQLite3::NativeMemory.supply(db.native_id, large)
  raise "accepted an unsolicited result"
rescue SQLite3::SQLException
end
stale = db.prepare("select ?")
stale.bind_params(1)
raise unless stale.expanded_sql == "select 1"
old_id = db.native_id
db.close
raise unless db.closed? && !stale.closed? && stale.step == [1]
stale.close
raise unless stale.closed?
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
SQLite3::Database.new("file:#{file}?mode=ro") do |disk|
  raise if disk.is_a?(SQLite3::MemoryDatabase)
  raise unless disk.execute("select id from saved") == [[42]]
  begin
    disk.execute("delete from saved")
    raise "read-only URI allowed a write"
  rescue SQLite3::ReadOnlyException
  end
end
if SQLite3::NativeMemory.can_deserialize
  SQLite3::Database.new(":memory:") do |conn|
    empty = "/tmp/empty.db"
    File.binwrite(empty, "")
    conn.execute "attach '#{empty}' as blank"
    raise unless conn.filename("blank") == File.realpath(empty)
    conn.execute "detach blank"
    ["attach 'file:/tmp/test' as bad", "attach '#{file}' as bad; select 1"].each do |sql|
      begin
        conn.execute(sql)
        raise "unsafe attachment"
      rescue SQLite3::AuthorizationException
      end
    end
    conn.authorizer = proc { true }
    begin
      conn.execute "attach '#{file}' as bad"
      raise "authorizer bypass"
    rescue SQLite3::AuthorizationException
    ensure
      conn.authorizer = nil
    end
    conn.execute "ATTACH DATABASE '#{file}' AS 'aux'"
    begin
      conn.prepare("attach '#{file}' as bad")
      raise "raw attachment"
    rescue SQLite3::AuthorizationException
    end
    raise unless conn.filename("AUX") == File.realpath(file)
    raise unless conn.execute("select id from aux.saved") == [[42]]
    conn.execute "insert into aux.saved values (43)"
    conn.execute "DETACH aux"
    conn.execute "attach '#{file}' as aux"
    raise unless conn.get_first_value("select max(id) from aux.saved") == 43
    conn.execute "delete from aux.saved where id = 43"
  end
  SQLite3::Database.new(file) do |disk|
    raise unless disk.execute("select id from saved") == [[42]]
  end
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} sqlite3 2.12.0 memory"
