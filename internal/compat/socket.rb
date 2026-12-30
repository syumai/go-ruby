# Address constants for IPAddr on a guest without a network stack.
class BasicSocket < IO
  def initialize(*) = raise(NotImplementedError, 'network sockets unavailable')
end
class IPSocket < BasicSocket; end
# net-protocol inspects these signatures even for offline Mail parsing.
class TCPSocket < IPSocket; end
class Socket < BasicSocket
  # A stable guest name for Message-ID construction. Hide the host name.
  def self.gethostname = "localhost"
  def self.tcp(*) = raise(NotImplementedError, "network sockets unavailable")
  AF_UNSPEC = 0
  AF_INET = 2
  AF_INET6 = 10
end
class SocketError < StandardError; end
class UNIXSocket < BasicSocket; end
class UNIXServer < UNIXSocket; end
