# Address constants for IPAddr on a guest without a network stack.
class BasicSocket < IO
  def initialize(*) = raise(NotImplementedError, 'network sockets unavailable')
end
class IPSocket < BasicSocket; end
class Socket < BasicSocket
  AF_UNSPEC = 0
  AF_INET = 2
  AF_INET6 = 10
end
class SocketError < StandardError; end
class UNIXSocket < BasicSocket; end
class UNIXServer < UNIXSocket; end
