require 'pg'

begin
  PG.connect
  raise 'unexpected database access'
rescue PG::ConnectionBad => error
  raise unless error.message.include?('not configured')
end
