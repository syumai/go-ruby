require 'sequel'

raise 'unexpected result' unless Sequel.mock[:items].where(id: 7).sql == 'SELECT * FROM items WHERE (id = 7)'
