require 'roda'
require 'rack/mock'

app = Class.new(Roda) { route { |r| r.get('hello') { 'world' } } }
raise 'unexpected result' unless Rack::MockRequest.new(app).get('/hello').body == 'world'
