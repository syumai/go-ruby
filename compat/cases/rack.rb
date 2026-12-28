require 'rack'

raise 'unexpected result' unless Rack::Utils.parse_nested_query('ids[]=1&ids[]=2') == {'ids' => %w[1 2]}
