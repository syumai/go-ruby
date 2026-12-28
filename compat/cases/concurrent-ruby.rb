require 'concurrent/map'

map = Concurrent::Map.new
map.compute_if_absent(:x) { 42 }
raise 'unexpected result' unless map.compute_if_absent(:x) { 0 } == 42
