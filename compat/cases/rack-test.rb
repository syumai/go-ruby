require 'rack/test'

client = Rack::Test::Session.new(->(env) { [201, {}, [env['rack.input'].read]] })
client.post('/', 'abc')
raise 'unexpected result' unless client.last_response.body == 'abc' && client.last_response.status == 201
