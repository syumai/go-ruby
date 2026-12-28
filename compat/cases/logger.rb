require 'logger'
require 'stringio'

io = StringIO.new
Logger.new(io).warn('message')
raise 'unexpected result' unless io.string.include?('WARN') && io.string.include?('message')
