require 'multi_json'

raise 'unexpected result' unless MultiJson.load('{"n":2}', symbolize_keys: true) == {n: 2}
