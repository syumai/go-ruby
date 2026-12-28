require 'csv'

raise 'unexpected result' unless CSV.parse("name,price\n\"a,b\",3", headers: true).first['name'] == 'a,b'
