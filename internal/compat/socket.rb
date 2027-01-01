# Guest-local by default. An explicit TCP grant allows outbound streams.
class SocketError < StandardError; end
class BasicSocket < IO
  CAPACITY = 65536
  BINDINGS = {tcp: {}, udp: {}, unix: {}}

  def self.open(*args, **kwargs)
    socket = new(*args, **kwargs)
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
    DESCRIPTORS.delete(@descriptor) if @descriptor
    if @peer && @linger == [true, 0] && @family == Socket::AF_INET
      @peer.__send__(:reset_connection)
    end
    BINDINGS[@bound].delete(@local.unix_path || @local.ip_port) if @bound
    @pending&.each(&:close)
    @pending&.clear
    nil
  end

  def local_address
    check_open
    @local || Addrinfo.new("0.0.0.0", 0)
  end

  def remote_address
    check_open
    @remote || raise(Errno::ENOTCONN)
  end

  def closed_read? = closed?
  def closed_write? = closed?
  def wait_readable(timeout = nil) = IO.select([self], nil, nil, timeout) && self
  def wait_writable(timeout = nil) = IO.select(nil, [self], nil, timeout) && self
  def flush = self
  def to_io = self
  # Virtual handles are scoped to this guest and never sent to IO.for_fd.
  # Use weak values so looking up a number does not pin an abandoned pair.
  DESCRIPTORS = ObjectSpace::WeakMap.new
  private_constant :DESCRIPTORS
  @next_descriptor = 65536
  def self.register_descriptor(socket)
    raise Errno::EMFILE if @next_descriptor > 0x7fff_ffff
    fd = @next_descriptor
    @next_descriptor += 1
    DESCRIPTORS[fd] = socket
    fd
  end
  private_class_method :register_descriptor

  def fileno
    check_open
    @descriptor ||= BasicSocket.__send__(:register_descriptor, self)
  end
  alias to_i fileno
  def autoclose? = @autoclose != false
  def autoclose=(value)
    @autoclose = !!value
  end

  module DescriptorView
    def closed? = !@endpoint || @endpoint.closed?
    def close
      endpoint, @endpoint = @endpoint, nil
      endpoint.close if endpoint && autoclose?
      nil
    end
  end
  private_constant :DescriptorView

  def self.for_fd(number)
    fd = Integer.try_convert(number) or raise TypeError, "expected descriptor"
    socket = DESCRIPTORS[fd]
    raise Errno::EBADF unless socket && !socket.closed?
    raise Errno::ENOTSOCK unless self === socket
    # Share the endpoint, including buffers, shutdown and socket options.
    # Only ownership and the wrapper's closed state belong to this view.
    view = allocate
    view.instance_variable_set(:@endpoint, socket)
    view.extend(DescriptorView)
    # Only forward methods implemented by the guest socket classes.
    # A listening Socket has GuestListener on its singleton class.
    owners = socket.singleton_class.ancestors.take_while { |type| type != IO }
    methods = owners.flat_map { |type| type.public_instance_methods(false) }.uniq
    methods -= %i[close closed? autoclose? autoclose= to_io]
    methods.each do |name|
      view.define_singleton_method(name) do |*args, **kwargs, &block|
        check_open
        result = @endpoint.public_send(name, *args, **kwargs, &block)
        result.equal?(@endpoint) ? self : result
      end
    end
    view
  end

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
    Addrinfo.new("127.0.0.1", port, UDPSocket === self ? Socket::SOCK_DGRAM : Socket::SOCK_STREAM)
  end

  def bind_unix(path)
    check_open
    raise Errno::EINVAL if @bound
    path = File.path(path)
    raise Errno::ENOENT if path.empty?
    Socket.sockaddr_un(path)
    key = File.expand_path(path)
    raise Errno::EADDRINUSE if BINDINGS[:unix].key?(key) || File.exist?(key) || File.symlink?(key)
    raise Errno::ENOENT unless File.directory?(File.dirname(key))
    @local = Addrinfo.unix(key)
    @bound = :unix
    BINDINGS[:unix][key] = self
    0
  end

  def bind_guest(kind, host, port)
    check_open
    raise Errno::EINVAL if @bound
    host = "127.0.0.1" if host == "0.0.0.0"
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

require_relative "gruby_socket/options"
require_relative "gruby_socket/address"

class IPSocket < BasicSocket
  def self.getaddress(host) = Addrinfo.ip(host).ip_address
  def addr(reverse_lookup = nil)
    a = local_address
    ["AF_INET", a.ip_port, a.ip_address, a.ip_address]
  end

  def peeraddr(reverse_lookup = nil)
    a = remote_address
    ["AF_INET", a.ip_port, a.ip_address, a.ip_address]
  end
end

module GuestStreamSocket
  def sync = true
  def wait(*args)
    numeric = args.length == 2 && Integer === args.first && !args.last.is_a?(Symbol)
    if numeric
      mask, timeout = args
    else
      timeout = args.shift if args.first.nil? || Numeric === args.first
      mask = 0
      args.each do |mode|
        mask |= case mode
                when :r, :read, :readable then IO::READABLE
                when :w, :write, :writable then IO::WRITABLE
                when :rw, :read_write then IO::READABLE | IO::WRITABLE
                else raise ArgumentError, "invalid wait mode"
                end
      end
      mask = IO::READABLE if mask.zero?
    end
    readers = (mask & IO::READABLE).zero? ? [] : [self]
    writers = (mask & IO::WRITABLE).zero? ? [] : [self]
    result = IO.select(readers, writers, nil, timeout)
    return nil unless result
    return self unless numeric
    (result[0].empty? ? 0 : IO::READABLE) | (result[1].empty? ? 0 : IO::WRITABLE)
  end

  def recv_nonblock(length, flags = 0, buffer = nil, exception: true)
    raise NotImplementedError unless flags.zero?
    read_nonblock(length, buffer, exception: exception)
  rescue EOFError
    nil
  end
  def recvfrom_nonblock(*args, **opts)
    data = recv_nonblock(*args, **opts)
    String === data ? [data, remote_address] : data
  end
  def recvmsg_nonblock(length = 4096, flags = 0, exception: true)
    data = recv_nonblock(length, flags, exception: exception)
    String === data ? [data, remote_address, 0] : data
  end
  def sendmsg_nonblock(bytes, flags = 0, exception: true)
    raise NotImplementedError unless flags.zero?
    write_nonblock(bytes, exception: exception)
  end

  def self.pair(klass)
    a, b = klass.allocate, klass.allocate
    a.__send__(:attach, b, Addrinfo.unix(""))
    b.__send__(:attach, a, Addrinfo.unix(""))
    return [a, b] unless block_given?
    begin
      yield a, b
    ensure
      a.close
      b.close
    end
  end

  attr_accessor :timeout
  def guest_readable? = @peer && (!@input.empty? || @peer.closed_write?)
  def guest_writable? = @peer && (@peer.closed? || @peer.input.bytesize < CAPACITY)

  private def reset_connection
    @reset = true
  end

  private def check_reset
    return unless @reset && @input.empty?
    @reset = false
    raise Errno::ECONNRESET
  end

  def read_nonblock(length, buffer = nil, exception: true)
    check_open
    raise Errno::ENOTCONN unless @peer
    raise ArgumentError if length < 0
    if length > 0 && @input.empty?
      check_reset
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
    check_reset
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
  def attach(peer, address, remote = address)
    @remote = remote
    @family = address.afamily
    @local, @peer, @input = address, peer, +"".b
  end

  def connect_guest(host, port)
    check_open
    raise Errno::EISCONN if @peer
    if defined?(GuestExternalStream) && GuestExternalStream.allowed?(host, port)
      raise NotImplementedError, "external socket binding unavailable" if @local
      extend GuestExternalStream
      return connect_external(host, port)
    end
    address = endpoint(host, port)
    server = BasicSocket::BINDINGS[:tcp][address.ip_port]
    if !server && defined?(GuestProcess) && GuestProcess.respond_to?(:parent_ports) &&
        GuestProcess.parent_ports&.include?(address.ip_port)
      require_relative "gruby_socket/parent"
      extend GuestParentStream
      return connect_parent(address)
    end
    raise NotImplementedError, "network sockets unavailable" unless server && server.respond_to?(:enqueue)
    connect_pair(server, @local || endpoint(host, rand(49152..65535)), address, TCPSocket)
  end

  def connect_unix(path)
    check_open
    raise Errno::EISCONN if @peer
    server = BasicSocket::BINDINGS[:unix][File.expand_path(path)]
    raise Errno::ENOENT unless server
    raise Errno::ECONNREFUSED unless GuestListener === server
    connect_pair(server, Addrinfo.unix(""), server.local_address, UNIXSocket)
  end

  def connect_pair(server, local, remote, klass)
    peer = (Socket === server ? Socket : klass).allocate
    peer.attach(self, remote, local)
    server.enqueue(peer)
    attach(peer, local, remote)
    server.wake_acceptor if server.respond_to?(:wake_acceptor)
    0
  end
end

class TCPSocket < IPSocket
  alias connect_address local_address
  include GuestStreamSocket
  def initialize(host, port, local_host = nil, local_port = nil, fast_fallback: nil,
                 resolv_timeout: nil, connect_timeout: nil, open_timeout: nil)
    bind_guest(:tcp, local_host || "127.0.0.1", local_port || 0) if local_host || local_port
    connect_guest(host, port)
  rescue Exception
    close
    raise
  end
end

module GuestListener
  def listen(backlog)
    check_open
    @backlog = backlog.to_int.clamp(1, Socket::SOMAXCONN)
    @pending ||= []
    0
  end
  def guest_readable? = !@pending.empty?
  def guest_writable? = false
  def accept_nonblock(exception: true)
    check_open
    unless @pending.empty?
      socket = @pending.shift
      return Socket === self ? [socket, socket.remote_address] : socket
    end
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
    raise Errno::ECONNREFUSED if @pending.size >= @backlog
    @pending << peer
  end
end

class TCPServer < TCPSocket
  include GuestListener
  def initialize(host, port = nil)
    host, port = "127.0.0.1", host unless port
    bind_guest(:tcp, host || "127.0.0.1", port)
    listen(Socket::SOMAXCONN)
  end
end

class UDPSocket < IPSocket
  attr_accessor :timeout
  def sync = true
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
    if (recipient = BINDINGS[:udp][target.ip_port])
      recipient.enqueue(bytes.b, @local)
    elsif target.ip_port == 53
      require_relative "gruby_socket/loopback_dns"
      reply = GuestLoopbackDNS.reply(bytes.b)
      enqueue(reply, target) if reply
    end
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
  def recv_nonblock(length, flags = 0, buffer = nil, exception: true)
    packet = recvfrom_nonblock(length, flags, exception: exception)
    return packet if packet == :wait_readable
    buffer ? buffer.replace(packet.first) : packet.first
  end

  def read_nonblock(length, buffer = nil, exception: true)
    recv_nonblock(length, 0, buffer, exception: exception)
  end

  def write_nonblock(bytes, exception: true)
    send(bytes, 0)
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
  class << self
    attr_accessor :tcp_fast_fallback
    def gethostname = "localhost"
    def ip_address_list = [Addrinfo.ip("127.0.0.1")]
    def tcp(host, port, local_host = nil, local_port = nil, connect_timeout: nil,
            resolv_timeout: nil, fast_fallback: nil, open_timeout: nil)
      socket = new(AF_INET, SOCK_STREAM)
      begin
        socket.bind(Addrinfo.tcp(local_host || "127.0.0.1", local_port || 0)) if local_host || local_port
        socket.__send__(:connect_guest, host, port)
        return socket unless block_given?
        # Give a waiting listener a chance to accept before a short block
        # closes the client, as a blocking connect would do on CRuby.
        Thread.pass if defined?(GuestProcess::Task)
        yield socket
      rescue Exception
        socket.close
        raise
      ensure
        socket.close if block_given?
      end
    end
    def unix_server_socket(path)
      server = new(AF_UNIX, SOCK_STREAM)
      begin
        server.bind(Addrinfo.unix(File.path(path)))
        server.listen(SOMAXCONN)
        return server unless block_given?
        yield server
      rescue Exception
        server.close
        raise
      ensure
        server.close if block_given?
      end
    end
    def sockaddr_un(path)
      raise ArgumentError, "invalid UNIX address" if path.include?("\0") || path.bytesize > 107
      [AF_UNIX, path].pack("SZ108")
    end
    def pair(family, type, protocol = 0, &block)
      raise NotImplementedError unless Option.number(family, "AF_") == AF_UNIX &&
        Option.number(type, "SOCK_") == SOCK_STREAM && protocol.zero?
      GuestStreamSocket.pair(self, &block)
    end
  end
  self.tcp_fast_fallback = true

  def initialize(family, type, protocol = 0)
    @family = Option.number(family, "AF_")
    unless [AF_INET, AF_UNIX].include?(@family) && Option.number(type, "SOCK_") == SOCK_STREAM &&
        [0, IPPROTO_TCP].include?(protocol)
      raise NotImplementedError, "network sockets unavailable"
    end
  end

  def bind(address)
    raise Errno::EAFNOSUPPORT unless address.afamily == @family
    return bind_unix(address.unix_path) if @family == AF_UNIX
    bind_guest(:tcp, *address.ip_unpack)
  end

  def listen(backlog)
    check_open
    raise Errno::EINVAL unless @bound
    extend GuestListener
    listen(backlog)
  end

  def connect_nonblock(address, exception: true)
    if @family == AF_UNIX
      family, path = address.unpack("SZ108")
      raise Errno::EAFNOSUPPORT unless family == AF_UNIX
      return connect_unix(path)
    end
    connect_guest(address.ip_address, address.ip_port)
    raise Errno::EINPROGRESS if exception
    :wait_writable
  end
end

class UNIXSocket < BasicSocket
  include GuestStreamSocket
  def initialize(path) = connect_unix(path)
  def addr = ["AF_UNIX", local_address.unix_path]
  def peeraddr = ["AF_UNIX", remote_address.unix_path]
  def path = local_address.unix_path
  def self.pair(type = Socket::SOCK_STREAM, protocol = 0, &block)
    raise NotImplementedError unless Socket::Option.number(type, "SOCK_") == Socket::SOCK_STREAM && protocol.zero?
    GuestStreamSocket.pair(self, &block)
  end
end

class UNIXServer < UNIXSocket
  include GuestListener
  def initialize(path)
    @family = Socket::AF_UNIX
    bind_unix(path)
    listen(Socket::SOMAXCONN)
  end
end

# Guest endpoints have no host inode. Resolve live bindings in the same
# namespace as UNIXSocket, preserving normal IO and filesystem queries.
module GuestSocketPaths
  def socket?(path)
    io = IO.try_convert(path)
    return super(io) if io
    path = File.path(path)
    BasicSocket::BINDINGS[:unix].key?(File.expand_path(path)) || super(path)
  end
end
File.singleton_class.prepend(GuestSocketPaths)
FileTest.singleton_class.prepend(GuestSocketPaths)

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
      elsif readers.any? { |io| io.respond_to?(:external_stream?) }
        sleep 0.001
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
