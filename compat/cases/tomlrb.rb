require 'tomlrb'

raise 'unexpected result' unless Tomlrb.parse("[db]\nport = 5432").dig('db', 'port') == 5432
