# Guest-local IPv4 loopback. No DNS, host descriptors or network access.
class SocketError < StandardError; end
class BasicSocket < IO
  Address = Struct.new(:ip_address, :ip_port)
  CAPACITY = 65536
  BINDINGS = {tcp: {}, udp: {}}

  def self.open(*args)
    socket = new(*args)
    return socket unless block_given?
    begin
      yield socket
    ensure
      socket.close
    end
  end

  def initialize(*) = raise(NotImplementedError, 'network sockets unavailable')
  def closed? = !!@closed
  def close
    return if closed?
    @closed = true
    BINDINGS[@bound].delete(@local.ip_port) if @bound
    @pending&.each(&:close)
    @pending&.clear
    nil
  end

  def local_address
    check_open
    @local || Address.new("0.0.0.0", 0)
  end

  def closed_read? = closed?
  def closed_write? = closed?
  def flush = self
  def to_io = self
  def fileno = raise(Errno::EBADF)

  private

  def check_open
    raise IOError, "closed stream" if closed?
  end

  def endpoint(host, port)
    unless ["127.0.0.1", "localhost"].include?(host)
      raise NotImplementedError, "network sockets unavailable"
    end
    port = Integer(port)
    raise SocketError, "invalid port" unless (0..65535).cover?(port)
    Address.new("127.0.0.1", port).freeze
  end

  def bind_guest(kind, host, port)
    check_open
    raise Errno::EINVAL if @bound
    address = endpoint(host, port)
    bindings = BINDINGS.fetch(kind)
    if address.ip_port.zero?
      available = (49152..65535).find { |candidate| !bindings.key?(candidate) }
      raise Errno::EADDRINUSE unless available
      address = endpoint(host, available)
    end
    raise Errno::EADDRINUSE if bindings.key?(address.ip_port)
    @local, @bound = address, kind
    bindings[address.ip_port] = self
    0
  end
end

class IPSocket < BasicSocket; end

module GuestStreamSocket
  def guest_readable? = @peer && (!@input.empty? || @peer.closed?)
  def guest_writable? = @peer && (@peer.closed? || @peer.input.bytesize < CAPACITY)

  def read_nonblock(length, buffer = nil, exception: true)
    check_open
    raise Errno::ENOTCONN unless @peer
    raise ArgumentError if length < 0
    if length > 0 && @input.empty?
      if @peer.closed?
        raise EOFError if exception
        return nil
      end
      raise IO::EAGAINWaitReadable if exception
      return :wait_readable
    end
    bytes = @input.slice!(0, length)
    buffer ? buffer.replace(bytes) : bytes
  end

  def read(length = nil, buffer = nil)
    check_open
    raise Errno::ENOTCONN unless @peer
    raise Errno::EAGAIN if length.nil? && !@peer.closed?
    read_nonblock(length || @input.bytesize, buffer)
  rescue EOFError
    nil
  end

  def write_nonblock(bytes, exception: true)
    check_open
    raise Errno::ENOTCONN unless @peer
    raise Errno::EPIPE if @peer.closed?
    available = CAPACITY - @peer.input.bytesize
    if available.zero? && !bytes.empty?
      raise IO::EAGAINWaitWritable if exception
      return :wait_writable
    end
    data = bytes.b.byteslice(0, available)
    @peer.input << data
    data.bytesize
  end
  alias write write_nonblock
  def <<(bytes)
    raise IO::EAGAINWaitWritable if @peer && bytes.bytesize > CAPACITY - @peer.input.bytesize
    write(bytes)
    self
  end

  protected

  CAPACITY = BasicSocket::CAPACITY
  attr_reader :input
  def attach(peer, address)
    @local, @peer, @input = address, peer, +"".b
  end

  def connect_guest(host, port)
    check_open
    raise Errno::EISCONN if @peer
    address = endpoint(host, port)
    server = BasicSocket::BINDINGS[:tcp][address.ip_port]
    raise NotImplementedError, "network sockets unavailable" unless server
    peer = TCPSocket.allocate
    attach(peer, endpoint(host, rand(49152..65535)))
    peer.attach(self, address)
    server.enqueue(peer)
    0
  end
end

class TCPSocket < IPSocket
  include GuestStreamSocket
  def initialize(host, port) = connect_guest(host, port)
end

class TCPServer < TCPSocket
  def initialize(host, port = nil)
    host, port = "127.0.0.1", host unless port
    @pending = []
    bind_guest(:tcp, host, port)
  end

  def guest_readable? = !@pending.empty?
  def guest_writable? = false
  def accept_nonblock(exception: true)
    check_open
    return @pending.shift unless @pending.empty?
    raise IO::EAGAINWaitReadable if exception
    :wait_readable
  end
  def accept
    while @pending.empty?
      check_open
      unless defined?(GuestProcess::Task) && GuestProcess::Task.suspend { !closed? && @pending.empty? }
        raise IO::EAGAINWaitReadable
      end
    end
    accept_nonblock
  end

  def enqueue(peer)
    check_open
    raise Errno::ECONNREFUSED if @pending.size >= 128
    @pending << peer
  end
end

class UDPSocket < IPSocket
  def self.new(family = 2)
    allocate.tap { |socket| socket.__send__(:initialize, family) }
  end
  def initialize(family = 2)
    raise NotImplementedError, "network sockets unavailable" unless family == 2
    @packets = []
    @used = 0
  end
  def bind(host, port) = bind_guest(:udp, host, port)
  def connect(host, port)
    check_open
    @remote = endpoint(host, port)
    bind("127.0.0.1", 0) unless @bound
    0
  end
  def guest_readable? = !@packets.empty?
  def guest_writable? = true
  def send(bytes, flags, *address)
    check_open
    raise NotImplementedError unless flags == 0
    target = address.empty? ? @remote : endpoint(*address)
    raise Errno::EDESTADDRREQ unless target
    raise Errno::EMSGSIZE if bytes.bytesize > 65507
    bind("127.0.0.1", 0) unless @bound
    BINDINGS[:udp][target.ip_port]&.enqueue(bytes.b, @local)
    bytes.bytesize
  end

  def recvfrom_nonblock(length, flags = 0, exception: true)
    check_open
    raise NotImplementedError unless flags == 0
    raise ArgumentError if length < 0
    if @packets.empty?
      raise IO::EAGAINWaitReadable if exception
      return :wait_readable
    end
    data, source = @packets.shift
    @used -= data.bytesize + 1
    [data.byteslice(0, length), ["AF_INET", source.ip_port, source.ip_address, source.ip_address]]
  end
  alias recvfrom recvfrom_nonblock
  def recv(length, flags = 0) = recvfrom(length, flags).first

  protected
  def enqueue(bytes, source)
    return if @remote && @remote != source
    return if @used + bytes.bytesize + 1 > CAPACITY
    @packets << [bytes, source]
    @used += bytes.bytesize + 1
  end
end

class Socket < BasicSocket
  include GuestStreamSocket
  def self.gethostname = "localhost"
  def self.tcp(*args, &block) = TCPSocket.open(*args, &block)
  AF_UNSPEC = 0
  AF_INET = 2
  AF_INET6 = 10
  SOCK_STREAM = 1
  SOL_SOCKET = 1
  SO_ERROR = 4
  def initialize(family, type, protocol = 0)
    raise NotImplementedError, "network sockets unavailable" unless [family, type, protocol] == [AF_INET, SOCK_STREAM, 0]
  end
  def connect_nonblock(address, exception: true)
    connect_guest(address.ip_address, address.ip_port)
    raise Errno::EINPROGRESS if exception
    :wait_writable
  end
  def getsockopt(level, name)
    raise NotImplementedError unless level == SOL_SOCKET && name == SO_ERROR
    [0].pack("i")
  end
end
class UNIXSocket < BasicSocket; end
class UNIXServer < UNIXSocket; end

# Route guest endpoints through the same readiness predicate for Kernel,
# IO.select and the upstream NIO Ruby selector.
module GuestSelect
  def select(readers, writers = nil, errors = nil, timeout = nil)
    groups = [readers, writers, errors].map { |list| list || [] }
    return super unless groups.all? { |list| Array === list }
    all = groups.flatten(1)
    return super unless all.any? { |io| io.respond_to?(:guest_readable?) }
    unless all.all? { |io| io.respond_to?(:guest_readable?) }
      raise NotImplementedError, "cannot mix guest endpoints and other descriptors"
    end
    readers, writers = groups
    raise ArgumentError if timeout && timeout < 0
    deadline = Process.clock_gettime(Process::CLOCK_MONOTONIC) + timeout if timeout
    loop do
      all.each { |io| raise IOError, "closed stream" if io.closed? }
      ready = [readers.select { |io| io.guest_readable? },
               writers.select { |io| io.guest_writable? }, []]
      return ready if ready.any? { |list| !list.empty? }
      if deadline
        remaining = deadline - Process.clock_gettime(Process::CLOCK_MONOTONIC)
        return nil if remaining <= 0
        sleep([remaining, 0.01].min)
      elsif defined?(GuestProcess::Task)
        blocked = GuestProcess::Task.suspend do
          all.none?(&:closed?) && readers.none?(&:guest_readable?) && writers.none?(&:guest_writable?)
        end
        raise ThreadError, "no runnable guest task can unblock select" unless blocked
      else
        raise ThreadError, "indefinite guest select requires cooperative tasks"
      end
    end
  end
end
IO.singleton_class.prepend(GuestSelect)
Kernel.singleton_class.prepend(GuestSelect)
Kernel.prepend(Module.new do
  include GuestSelect
  private :select
end)
