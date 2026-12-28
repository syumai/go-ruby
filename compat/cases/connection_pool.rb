require 'connection_pool'

pool = ConnectionPool.new(size: 1) { Object.new }
raise 'unexpected result' unless pool.with(&:object_id) == pool.with(&:object_id)
