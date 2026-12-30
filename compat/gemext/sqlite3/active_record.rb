require "active_record"
ActiveRecord::Base.establish_connection(adapter: "sqlite3", database: ":memory:", pool: 1, reaping_frequency: 0)
class SdkBook < ActiveRecord::Base
  self.table_name = "sdk_books"
end
ActiveRecord::Base.connection_pool.with_connection do |connection|
  raise connection.raw_connection.class.name unless SQLite3::MemoryDatabase === connection.raw_connection
  connection.create_table(:sdk_books) { |t| t.string(:title, null: false) }
  book = SdkBook.create!(title: "雪")
  raise unless SdkBook.find(book.id).title == "雪"
  SdkBook.transaction do
    book.update!(title: "other")
    raise ActiveRecord::Rollback
  end
  raise unless book.reload.title == "雪"
  puts "PASS ActiveRecord #{connection.raw_connection.class}"
end
