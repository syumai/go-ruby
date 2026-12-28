require 'socket'

[-> { TCPSocket.new('localhost', 25) }, -> { Socket.tcp('localhost', 25) }].each do |connect|
  begin
    connect.call
    raise 'unexpected connection'
  rescue NotImplementedError => error
    raise unless error.message.include?('network sockets unavailable')
  end
end
