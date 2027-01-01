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
    server.setsockopt(Socket::Option.linger(false, 0))
    raise unless server.getsockopt(:SOCKET, :LINGER).linger == [false, 0]
    server << "a\0b"
    server.close
    raise unless client.read == "a\0b" && client.read(1).nil?
  end
end

TCPServer.open("127.0.0.1", 0) do |listener|
  TCPSocket.open("localhost", listener.local_address.ip_port) do |client|
    server = listener.accept
    fd = server.fileno
    raise unless fd == server.to_i && fd != client.fileno
    begin
      UDPSocket.for_fd(fd)
      raise "incompatible socket type"
    rescue Errno::ENOTSOCK
    end
    GC.start
    view = TCPSocket.for_fd(fd)
    view.autoclose = false
    raise unless view.fileno == fd && view.to_io.equal?(view)
    client.write("ab")
    raise unless view.read(1) == "a" && server.read(1) == "b"
    view.setsockopt(:SOCKET, :LINGER, [1, 0].pack("ii"))
    raise unless server.getsockopt(:SOCKET, :LINGER).linger == [true, 0]
    view.close
    raise unless view.closed? && !server.closed?
    server.write("x")
    server.close
    raise unless client.read(1) == "x" && client.wait_readable(0)
    begin
      client.read_nonblock(1, exception: false)
      raise "reset was treated as EOF"
    rescue Errno::ECONNRESET
    end
    raise unless client.eof?
    [fd, 0, -1].each do |invalid|
      begin
        TCPSocket.for_fd(invalid)
        raise "invalid descriptor accepted"
      rescue Errno::EBADF
      end
    end
  end
end

UNIXSocket.pair do |a, b|
  UNIXSocket.for_fd(a.fileno).close
  raise unless a.closed? && b.eof?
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
    receiver.connect("127.0.0.1", sender.local_address.ip_port)
    raise unless receiver.sync && receiver.timeout.nil?
    receiver.timeout = 0.25
    raise unless receiver.timeout == 0.25
    raise unless receiver.read_nonblock(8, exception: false) == :wait_readable
    begin
      receiver.recv_nonblock(8)
      raise "expected nonblocking UDP read to wait"
    rescue IO::WaitReadable
    end
    UDPSocket.open do |other|
      other.send("wrong peer", 0, "127.0.0.1", receiver.local_address.ip_port)
    end
    raise unless sender.write_nonblock("abc", exception: false) == 3
    sender.write_nonblock("next")
    buffer = +"old content"
    raise unless receiver.read_nonblock(2, buffer).equal?(buffer) && buffer == "ab"
    raise unless receiver.recv_nonblock(8, 0, buffer).equal?(buffer) && buffer == "next"
    raise unless receiver.recv_nonblock(1, exception: false) == :wait_readable
    begin
      sender.send("forbidden", 0, "192.0.2.1", 1234)
      raise "unexpected external send"
    rescue NotImplementedError
    end
  end
end

Socket.open(:INET, :STREAM) do |s|
  keepalive = Socket::Option.bool(:INET, :SOCKET, :KEEPALIVE, true)
  raise unless s.setsockopt(keepalive).zero?
  raise unless s.getsockopt(Socket::SOL_SOCKET, Socket::SO_KEEPALIVE).bool
  s.setsockopt(:SOCKET, :KEEPALIVE, false)
  raise if s.getsockopt(:SOCKET, :KEEPALIVE).bool
end
raise unless Socket::Option.linger(true, 5).linger == [true, 5]
raise unless Socket::Option.byte(:INET, :IP, :TTL, 8).byte == 8

Addrinfo.tcp("127.0.0.1", 0).listen do |listener|
  listener.local_address.connect_from("127.0.0.1", 0) do |client|
    peer, address = listener.accept
    raise unless address == client.local_address && peer.local_address == client.remote_address
    client.write("guest")
    raise unless peer.wait(IO::READABLE, 0) == IO::READABLE
    raise unless peer.read(5) == "guest"
    peer.close
  end
end

UNIXSocket.pair do |a, b|
  raise unless a.recv_nonblock(1, exception: false) == :wait_readable
  b.sendmsg_nonblock("pair")
  b.close_write
  raise unless a.recv_nonblock(4) == "pair" && a.recv_nonblock(1).nil?
end
UNIXServer.open("/tmp/local.sock") do |listener|
  UNIXSocket.open("/tmp/local.sock") do |client|
    peer = listener.accept
    peer.puts("local")
    raise unless client.gets == "local\n"
    peer.close
  end
end
begin
  UNIXSocket.new("/tmp/local.sock")
  raise "closed UNIX listener remained bound"
rescue Errno::ENOENT
end

require "resolv"
Resolv::DNS.open(nameserver: ["127.0.0.1"]) do |resolver|
  raise unless resolver.getaddress("localhost").to_s == "127.0.0.1"
  raise unless resolver.getname("127.0.0.1").to_s == "localhost"
  raise unless resolver.getaddresses("missing.invalid").empty?
end

# Both UNIX server APIs share the guest binding and accept queue.
path = "/tmp/stream.sock"
result = Socket.unix_server_socket(path) do |listener|
  raise unless listener.instance_of?(Socket) && File.socket?(path)
  raise unless FileTest.socket?("/tmp/./stream.sock")
  [:to_str, :to_path].each do |conversion|
    wrapper = Class.new(BasicObject) { define_method(conversion) { path } }.new
    raise unless File.socket?(wrapper) && FileTest.socket?(wrapper)
  end
  begin
    UNIXServer.new(path)
    raise "duplicate UNIX binding"
  rescue Errno::EADDRINUSE
  end
  UNIXSocket.open(path) do |client|
    peer, address = listener.accept
    raise unless peer.instance_of?(Socket) && address.afamily == Socket::AF_UNIX
    client.write("ping")
    raise unless peer.read(4) == "ping"
    peer.write("pong")
    raise unless client.read(4) == "pong"
    peer.close
  end
  :done
end
raise unless result == :done && !File.socket?(path)
begin
  Socket.unix_server_socket(path) { raise IOError }
rescue IOError
end
raise if File.socket?(path)
listener = Socket.unix_server_socket(path)
raise unless File.socket?(path)
listener.close
raise if File.socket?(path)
File.write(path, "existing")
begin
  Socket.unix_server_socket(path)
  raise "overwrote guest file"
rescue Errno::EADDRINUSE
end
raise unless File.read(path) == "existing" && !File.socket?(path)
File.unlink(path)
