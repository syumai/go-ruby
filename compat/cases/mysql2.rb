require 'mysql2'

begin
  Mysql2::Client.new
  raise 'unexpected database access'
rescue Mysql2::Error => error
  raise unless error.message.include?('not configured')
end
