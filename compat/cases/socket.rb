require 'socket'

[-> { TCPSocket.new('localhost', 25) }, -> { Socket.tcp('localhost', 25) }].each do |connect|
  begin
    connect.call
    raise 'unexpected connection'
  rescue NotImplementedError => error
    raise unless error.message.include?('network sockets unavailable')
  end
end

TCPServer.open("127.0.0.1", 0) do |listener|
  port = listener.local_address.ip_port
  raise if IO.select([listener], nil, nil, 0)
  TCPSocket.open("localhost", port) do |client|
    raise unless IO.select([listener], nil, nil, 0).first == [listener]
    server = listener.accept
    raise unless server.read_nonblock(1, exception: false) == :wait_readable
    count = client.write_nonblock("x" * 100_000)
    raise unless count > 0 && count < 100_000
    raise if IO.select(nil, [client], nil, 0)
    raise unless client.write_nonblock("y", exception: false) == :wait_writable
    raise unless server.read(count) == "x" * count
    server << "a\0b"
    server.close
    raise unless client.read == "a\0b" && client.read(1).nil?
  end
end

UDPSocket.open do |receiver|
  receiver.bind("127.0.0.1", 0)
  UDPSocket.open do |sender|
    sender.connect("localhost", receiver.local_address.ip_port)
    sender.send("abc", 0)
    sender.send("def", 0)
    data, source = receiver.recvfrom(2)
    raise unless data == "ab" && source[1] == sender.local_address.ip_port
    raise unless receiver.recv(3) == "def"
    raise unless receiver.recvfrom_nonblock(1, exception: false) == :wait_readable
    begin
      sender.send("forbidden", 0, "192.0.2.1", 1234)
      raise "unexpected external send"
    rescue NotImplementedError
    end
  end
end
