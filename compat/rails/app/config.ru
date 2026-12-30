require "rubygems"
require_relative "config/application"
app = lambda do |env|
  Rails.application.call(env)
rescue StandardError => e
  [500, {"content-type" => "text/plain"}, [e.full_message]]
end
run app
Rails.application.load_server
