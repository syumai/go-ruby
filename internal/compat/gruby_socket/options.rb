# Numeric values describe the guest ABI, independent of the host OS.
class Socket < BasicSocket
  AF_UNSPEC = 0
  AF_UNIX = 1
  AF_INET = 2
  AF_INET6 = 10
  SOCK_STREAM = 1
  SOCK_DGRAM = 2
  IPPROTO_IP = 0
  IPPROTO_TCP = 6
  IPPROTO_UDP = 17
  IP_PKTINFO = 8
  IPPROTO_IPV6 = 41
  IPV6_PKTINFO = 50
  TCP_NODELAY = 1
  IP_TTL = 2
  IP_MULTICAST_TTL = 33
  IP_MULTICAST_LOOP = 34
  SOL_SOCKET = 1
  SO_ERROR = 4
  SO_KEEPALIVE = 9
  SO_LINGER = 13
  SOMAXCONN = 128

  class ResolutionError < SocketError
    attr_reader :error_code
    def initialize(message, code = -2)
      @error_code = code
      super(message)
    end
  end

  class Option
    attr_reader :family, :level, :optname, :data
    PREFIXES = {SOL_SOCKET => "SO_", IPPROTO_TCP => "TCP_", IPPROTO_IP => "IP_",
                IPPROTO_IPV6 => "IPV6_"}.freeze

    def self.number(value, prefix)
      return value.to_int unless String === value || Symbol === value
      name = value.to_s
      name = prefix + name unless name.start_with?(prefix)
      return Socket.const_get(name, false) if name.match?(/\A[A-Z0-9_]+\z/) && Socket.const_defined?(name, false)
      raise SocketError, "unknown socket constant: #{name}"
    end

    def self.identifiers(level, name)
      level = SOL_SOCKET if [:SOCKET, "SOCKET", "SOL_SOCKET", :SOL_SOCKET].include?(level)
      level = number(level, "IPPROTO_")
      [level, number(name, PREFIXES.fetch(level) { raise Errno::ENOPROTOOPT })]
    end

    def initialize(family, level, name, data)
      @family = Option.number(family, "AF_")
      @level, @optname = Option.identifiers(level, name)
      @data = data.to_str.b.freeze
    end

    def self.int(family, level, name, value) = new(family, level, name, [value].pack("i"))
    def self.byte(family, level, name, value) = new(family, level, name, [value].pack("C"))
    def self.bool(family, level, name, value) = int(family, level, name, value ? 1 : 0)
    def self.ipv4_multicast_ttl(value) = int(:INET, :IP, :MULTICAST_TTL, value)
    def self.ipv4_multicast_loop(value) = int(:INET, :IP, :MULTICAST_LOOP, value)
    def self.linger(enabled, seconds)
      flag = enabled.respond_to?(:to_int) ? enabled.to_int : (enabled ? 1 : 0)
      new(:UNSPEC, :SOCKET, :LINGER, [flag, seconds].pack("ii"))
    end

    alias to_s data
    def unpack(...) = data.unpack(...)
    def int = decode("i", 4)
    def byte = decode("C", 1)
    def bool = !(data.bytesize == 1 ? byte : int).zero?
    def ipv4_multicast_ttl = int
    def ipv4_multicast_loop = int
    def linger
      raise TypeError, "expected linger" unless data.bytesize == 8
      flag, seconds = unpack("ii")
      [!flag.zero?, seconds]
    end

    private def decode(format, size)
      raise TypeError, "wrong socket option size" unless data.bytesize == size
      data.unpack1(format)
    end
  end
end

class BasicSocket
  def self.do_not_reverse_lookup = BasicSocket.instance_variable_get(:@no_reverse) != false
  def self.do_not_reverse_lookup=(value)
    BasicSocket.instance_variable_set(:@no_reverse, !!value)
  end
  attr_writer :do_not_reverse_lookup
  def do_not_reverse_lookup
    defined?(@do_not_reverse_lookup) ? !!@do_not_reverse_lookup : self.class.do_not_reverse_lookup
  end
  def close_on_exec? = @close_on_exec != false
  def close_on_exec=(flag)
    @close_on_exec = !!flag
  end

  # There is no kernel keepalive timer or Nagle queue on a guest stream.
  # Preserve these flags on the endpoint; all writes are delivered immediately.
  def setsockopt(*args)
    check_open
    if args.length == 1
      opt = args.first
    elsif args.length == 3
      level, name, value = args
      type = case value
             when true, false then :bool
             when Integer then :int
             else :new
             end
      opt = Socket::Option.public_send(type, Socket::AF_INET, level, name, value)
    else
      raise ArgumentError, "expected an option or level, name and value"
    end
    case [opt.level, opt.optname]
    when [Socket::SOL_SOCKET, Socket::SO_LINGER]
      @linger = opt.linger.freeze
    when [Socket::SOL_SOCKET, Socket::SO_KEEPALIVE] then @keepalive = opt.bool
    when [Socket::IPPROTO_TCP, Socket::TCP_NODELAY] then @nodelay = opt.bool
    else raise Errno::ENOPROTOOPT
    end
    0
  end

  def getsockopt(level, name)
    check_open
    value = case Socket::Option.identifiers(level, name)
            when [Socket::SOL_SOCKET, Socket::SO_LINGER]
              enabled, seconds = @linger || [false, 0]
              return Socket::Option.new(@family || Socket::AF_INET, level, name, [enabled ? 1 : 0, seconds].pack("ii"))
            when [Socket::SOL_SOCKET, Socket::SO_KEEPALIVE] then @keepalive
            when [Socket::IPPROTO_TCP, Socket::TCP_NODELAY] then @nodelay
            when [Socket::SOL_SOCKET, Socket::SO_ERROR] then false
            else raise Errno::ENOPROTOOPT
            end
    Socket::Option.bool(@family || Socket::AF_INET, level, name, value)
  end
end

class Socket
  # Pack control messages for guest code. No host descriptors or interfaces
  # are passed through the VM boundary.
  class AncillaryData
    attr_reader :family, :level, :type, :data

    def initialize(family, level, type, data)
      @family = Option.number(family, "AF_")
      @level, @type = Option.identifiers(level, type)
      @data = data.to_str.b.freeze
    end

    def self.ip_pktinfo(destination, index, local = destination)
      require "ipaddr"
      raise ArgumentError, "expected IPv4" unless destination.ipv4? && local.ipv4?
      payload = [index].pack("I") + IPAddr.new(local.ip_address).hton + IPAddr.new(destination.ip_address).hton
      new(AF_INET, IPPROTO_IP, IP_PKTINFO, payload)
    end

    def self.ipv6_pktinfo(destination, index)
      require "ipaddr"
      raise ArgumentError, "expected IPv6" unless destination.ipv6?
      new(AF_INET6, IPPROTO_IPV6, IPV6_PKTINFO, IPAddr.new(destination.ip_address).hton + [index].pack("I"))
    end
  end
end
