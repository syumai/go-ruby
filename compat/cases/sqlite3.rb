require 'sqlite3'

db = SQLite3::Database.new(':memory:')
raise 'unexpected result' unless db.get_first_value('SELECT ? + 1', [2]) == 3
