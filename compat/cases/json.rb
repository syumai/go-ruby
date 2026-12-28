require 'json'

raise 'unexpected result' unless JSON.parse(JSON.generate([1, nil, '茶'])) == [1, nil, '茶']
