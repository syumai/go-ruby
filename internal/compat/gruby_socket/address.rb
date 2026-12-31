# Address metadata is independent of the transport. Connecting rechecks the grant.
class Addrinfo
  attr_reader :ip_address, :ip_port, :socktype, :unix_path, :afamily
  alias pfamily afamily
  def initialize(host, port, type = 0, path = nil)
    @unix_path = path&.dup&.freeze
    @ip_address = host&.dup&.freeze
    @ip_port, @socktype = port, type
    @afamily = path ? Socket::AF_UNIX : host.include?(":") ? Socket::AF_INET6 : Socket::AF_INET
    freeze
  end
  def self.ip(host) = getaddrinfo(host, 0).first
  def self.tcp(host, port) = getaddrinfo(host, port, nil, Socket::SOCK_STREAM).first
  def self.udp(host, port) = getaddrinfo(host, port, nil, Socket::SOCK_DGRAM).first
  def self.unix(path) = new(nil, nil, Socket::SOCK_STREAM, path)
  def self.getaddrinfo(host, port, family = nil, type = nil, protocol = nil, flags = nil, timeout: nil)
    host = "127.0.0.1" if host == "localhost"
    unless ["127.0.0.1", "::1", "0.0.0.0"].include?(host) ||
        (type == Socket::SOCK_STREAM && defined?(GuestExternalStream) && GuestExternalStream.allowed?(host, port))
      raise Socket::ResolutionError, "unknown guest address"
    end
    port = Integer(port || 0)
    raise SocketError, "invalid port" unless (0..65535).cover?(port)
    address = new(host, port, type || 0)
    if family && ![Socket::AF_UNSPEC, address.afamily].include?(Socket::Option.number(family, "AF_"))
      raise Socket::ResolutionError, "address family mismatch"
    end
    [address]
  end
  def ipv4? = afamily == Socket::AF_INET
  def ipv6? = afamily == Socket::AF_INET6
  def unix? = afamily == Socket::AF_UNIX
  def ip? = !unix?
  def ip_unpack = [ip_address, ip_port]
  def protocol
    return 0 if unix? || socktype.zero?
    socktype == Socket::SOCK_STREAM ? Socket::IPPROTO_TCP : Socket::IPPROTO_UDP
  end
  def ==(other)
    Addrinfo === other && ip_unpack == other.ip_unpack && unix_path == other.unix_path && socktype == other.socktype
  end

  def bind(&block) = open_socket(nil, &block)
  def listen(backlog = Socket::SOMAXCONN, &block) = open_socket(backlog, &block)
  def connect(timeout: nil, &block) = Socket.tcp(ip_address, ip_port, connect_timeout: timeout, &block)
  def connect_from(*local, timeout: nil, &block)
    local = local.first.ip_unpack if local.size == 1 && Addrinfo === local.first
    Socket.tcp(ip_address, ip_port, *local, connect_timeout: timeout, &block)
  end
  def connect_to(*remote, timeout: nil, &block)
    target = remote.size == 1 ? remote.first : Addrinfo.tcp(*remote)
    target.connect_from(self, timeout: timeout, &block)
  end

  private def open_socket(backlog)
    socket = Socket.new(afamily, socktype)
    begin
      socket.bind(self)
      socket.listen(backlog) if backlog
      return socket unless block_given?
      yield socket
    rescue Exception
      socket.close
      raise
    ensure
      socket.close if block_given?
    end
  end
end
