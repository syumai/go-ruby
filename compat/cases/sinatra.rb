require 'sinatra/base'

app = Class.new(Sinatra::Base) { get('/hi/:id') { params[:id] } }
raise 'unexpected result' unless Rack::MockRequest.new(app).get('http://localhost/hi/42').body == '42'
