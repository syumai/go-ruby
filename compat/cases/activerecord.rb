require 'active_record'

ActiveRecord::Base.establish_connection(adapter: 'sqlite3', database: ':memory:', reaping_frequency: nil)
db = ActiveRecord::Base.connection
db.create_table(:items) { |t| t.string :name }
class Item < ActiveRecord::Base
end
Item.create!(name: 'tea')
raise 'unexpected result' unless Item.first.name == 'tea'
