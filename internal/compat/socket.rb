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

class IPSocket < BasicSocket
  def addr(reverse_lookup = nil)
    a = local_address
    ["AF_INET", a.ip_port, a.ip_address, a.ip_address]
  end

  def peeraddr(reverse_lookup = nil)
    a = remote_address
    ["AF_INET", a.ip_port, a.ip_address, a.ip_address]
  end

  def remote_address
    check_open
    @remote || @peer&.local_address || raise(Errno::ENOTCONN)
  end
end

module GuestStreamSocket
  attr_accessor :timeout
  def guest_readable? = @peer && (!@input.empty? || @peer.closed_write?)
  def guest_writable? = @peer && (@peer.closed? || @peer.input.bytesize < CAPACITY)

  def read_nonblock(length, buffer = nil, exception: true)
    check_open
    raise Errno::ENOTCONN unless @peer
    raise ArgumentError if length < 0
    if length > 0 && @input.empty?
      if @peer.closed_write?
        buffer&.clear
        raise EOFError if exception
        return nil
      end
      raise IO::EAGAINWaitReadable if exception
      return :wait_readable
    end
    bytes = @input.slice!(0, length)
    buffer ? buffer.replace(bytes) : bytes
  end

  def closed_write? = closed? || !!@write_closed
  def close_write
    check_open
    @write_closed = true
    nil
  end

  def wait_readable(timeout = nil) = IO.select([self], nil, nil, timeout) && self
  def wait_writable(timeout = nil) = IO.select(nil, [self], nil, timeout) && self

  def readpartial(n, buf = nil)
    wait_readable if n > 0 && !guest_readable?
    read_nonblock(n, buf)
  end
  alias sysread readpartial

  def read(length = nil, buffer = nil)
    check_open
    raise ArgumentError, "negative length" if length && length < 0
    result = buffer ? buffer.replace(+"".b) : +"".b
    while !length || result.bytesize < length
      break if eof?
      result << read_nonblock(length ? length - result.bytesize : @input.bytesize)
    end
    result unless length && length > 0 && result.empty?
  end

  def eof?
    check_open
    wait_readable unless guest_readable?
    @input.empty?
  end
  alias eof eof?
  def getc = read(1)
  def getbyte = getc&.ord
  def readchar = getc || raise(EOFError)
  def readbyte = getbyte || raise(EOFError)
  def ungetc(c)
    check_open
    @input.prepend(Integer === c ? c.chr(Encoding::BINARY) : c.b) if c
    nil
  end
  def ungetbyte(c) = ungetc(Integer === c ? c & 255 : c)

  # Use the guest's StringIO for IO separator, limit and chomp semantics.
  # Release consumed bytes before waiting so large lines can span the pipe.
  def gets(separator = $/, limit = nil, chomp: false)
    require "stringio"
    separator, limit = $/, separator if Integer === separator
    return +"".b if limit == 0
    bytes = +"".b
    loop do
      done = eof?
      bytes << @input
      @input.clear
      stream = StringIO.new(bytes, "rb")
      line = stream.gets(separator, limit)
      if done || (line && ((limit && limit > 0 && stream.pos >= limit) ||
          (separator && line.end_with?(separator.empty? ? "\n\n" : separator))))
        @input << bytes.byteslice(stream.pos..)
        stream.rewind
        return stream.gets(separator, limit, chomp: chomp)
      end
    end
  end

  def readline(...) = gets(...) || raise(EOFError)
  def readlines(...) = each_line(...).to_a
  def each_line(*args, **opts)
    raise ArgumentError, "invalid limit: 0" if args.first == 0 || args[1] == 0
    return enum_for(__method__, *args, **opts) unless block_given?
    while (line = gets(*args, **opts))
      yield line
    end
    self
  end
  alias each each_line
  def each_char
    return enum_for(__method__) unless block_given?
    yield getc until eof?
    self
  end
  def each_byte
    return enum_for(__method__) unless block_given?
    each_char { |c| yield c.ord }
  end

  def write(*values)
    values.sum do |value|
      bytes = value.to_s.b
      offset = 0
      while offset < bytes.bytesize
        n = write_nonblock(bytes.byteslice(offset..), exception: false)
        n == :wait_writable ? wait_writable : offset += n
      end
      offset
    end
  end
  def syswrite(value) = write(value)
  def <<(value)
    write(value)
    self
  end
  def puts(*args)
    require "stringio"
    output = StringIO.new(+"".b)
    output.puts(*args)
    write(output.string)
    nil
  end
  def putc(value)
    write(String === value ? value[0].to_s : (value.to_int & 255).chr)
    value
  end

  def write_nonblock(bytes, exception: true)
    check_open
    raise Errno::ENOTCONN unless @peer
    raise Errno::EPIPE if @peer.closed?
    raise IOError, "closed write stream" if closed_write?
    available = CAPACITY - @peer.input.bytesize
    if available.zero? && !bytes.empty?
      raise IO::EAGAINWaitWritable if exception
      return :wait_writable
    end
    data = bytes.b.byteslice(0, available)
    @peer.input << data
    data.bytesize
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
  alias connect_address local_address
  def sync = true
  # Guest streams always deliver writes immediately, without a Nagle queue.
  def setsockopt(level, option, value)
    check_open
    raise Errno::ENOPROTOOPT unless [:TCP, Socket::IPPROTO_TCP].include?(level) &&
      [:NODELAY, Socket::TCP_NODELAY].include?(option) && [true, 1].include?(value)
    0
  end
  include GuestStreamSocket
  def initialize(host, port, local_host = nil, local_port = nil)
    raise NotImplementedError, "local bind unavailable" if local_host || local_port
    connect_guest(host, port)
  end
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
  IPPROTO_TCP = 6
  TCP_NODELAY = 1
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
        # A joiner can resume the same timed waiter on every yield. Give the
        # peer a turn to make the descriptor ready before sleeping.
        next if defined?(GuestProcess::Task) && GuestProcess::Task.step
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
# IO.copy_stream otherwise asks CRuby for a real descriptor on IO subclasses.
# Use its generic readpartial/write path for guest endpoints.
module GuestStreamCopy
  Adapter = Struct.new(:socket) do
    def readpartial(...) = socket.readpartial(...)
    def write(...) = socket.write(...)
  end
  private_constant :Adapter

  def copy_stream(src, dst, ...)
    src = Adapter.new(src) if GuestStreamSocket === src
    dst = Adapter.new(dst) if GuestStreamSocket === dst
    super(src, dst, ...)
  end
end
IO.singleton_class.prepend(GuestStreamCopy)
IO.singleton_class.prepend(GuestSelect)
Kernel.singleton_class.prepend(GuestSelect)
Kernel.prepend(Module.new do
  include GuestSelect
  private :select
end)
