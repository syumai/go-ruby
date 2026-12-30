# Trust anchors are explicit guest inputs. Never consult the host CA paths.
class OpenSSL::X509::Store
  def initialize
    @certificates = []
  end
  def add_cert(cert)
    @certificates << cert.to_der.freeze
    self
  end
  def add_file(path)
    certs = File.binread(path).scan(/-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----/m)
    raise OpenSSL::X509::CertificateError, "no certificates" if certs.empty?
    certs.each { |pem| add_cert(OpenSSL::X509::Certificate.new(pem)) }
    self
  end
  def set_default_paths
    add_file(ENV["SSL_CERT_FILE"]) if ENV["SSL_CERT_FILE"]
    nil
  end
  def each_der(&block) = @certificates.each(&block)
end

module OpenSSL::SSL
  VERIFY_NONE = 0
  VERIFY_PEER = 1
  VERIFY_FAIL_IF_NO_PEER_CERT = 2
  SSL2_VERSION, SSL3_VERSION = 2, 0x300
  TLS1_VERSION, TLS1_1_VERSION, TLS1_2_VERSION, TLS1_3_VERSION = (0x301..0x304).to_a
  OP_ALL, OP_DONT_INSERT_EMPTY_FRAGMENTS, OP_NO_COMPRESSION, DEFAULT_OPTIONS = OpenSSL.__tls_options
  class SSLErrorWaitReadable < SSLError
    include IO::WaitReadable
  end
  class SSLErrorWaitWritable < SSLError
    include IO::WaitWritable
  end

  class SSLContext
    undef_method :initialize_copy
    attr_accessor :cert, :key, :verify_mode, :verify_hostname, :cert_store, :ca_file,
                  :extra_chain_cert
    attr_reader :ca_path, :min_version, :max_version
    VERSIONS = {TLS1: TLS1_VERSION, TLS1_1: TLS1_1_VERSION,
                TLS1_2: TLS1_2_VERSION, TLS1_3: TLS1_3_VERSION}.freeze
    def min_version=(value)
      @min_version = protocol(value)
    end
    def max_version=(value)
      @max_version = protocol(value)
    end
    private def protocol(value)
      return value if value.nil? || Integer === value
      VERSIONS.fetch(value.to_sym) { raise ArgumentError, "unknown SSL version" }
    end
    SETTINGS = {
      ciphers: [24, "SSL_CTX_set_cipher_list"],
      ciphersuites: [25, "SSL_CTX_set_ciphersuites"],
      groups: [26, "SSL_CTX_set1_groups_list"],
      sigalgs: [27, "SSL_CTX_set1_sigalgs_list"],
      client_sigalgs: [28, "SSL_CTX_set1_client_sigalgs_list"]
    }.freeze
    SETTINGS.each do |name, (op, function)|
      define_method("#{name}=") do |value|
        raise FrozenError, "frozen SSLContext" if frozen?
        next if value.nil? && (name == :ciphers || name == :ciphersuites)
        text = if Array === value
          value.map { |v| Array === v ? v.first : v }.join(":")
        else
          String.try_convert(value) || raise(TypeError, "expected a string")
        end
        error = OpenSSL.__tls_check(op, text)
        raise SSLError, "#{function}: #{error}" if error
        @settings = (@settings || {}).merge(op => text.dup.freeze).freeze
        value
      end
    end
    def each_setting(&block) = @settings&.each(&block)

    def ciphers
      # Use the same libssl defaults and per-connection settings as handshake.
      id = OpenSSL.__tls_open(false, nil, nil, VERIFY_NONE)
      each_setting { |op, value| OpenSSL.__tls(id, op, value) }
      OpenSSL.__tls(id, 30, nil)
    ensure
      OpenSSL.__tls(id, 0, nil) if id
    end
    def options = @options || DEFAULT_OPTIONS
    def options=(mask)
      @options = mask || OP_ALL
    end
    def add_certificate(cert, key, chain = nil)
      @cert, @key, @extra_chain_cert = cert, key, chain
      self
    end
    def setup
      return if frozen?
      raise SSLError, "certificate and key mismatch" if cert && key && !cert.check_private_key(key)
      freeze
      true
    end
  end

  remove_const(:SSLSocket)
  class SSLSocket
    undef_method :initialize_copy
    attr_reader :io
    # A caller may close only the transport. Reclaim those sessions before
    # allocating the next one, without native calls in GC finalizers.
    TRANSPORTS = {}
    private_constant :TRANSPORTS

    def initialize(io, context = SSLContext.new)
      @io, @context = io, context
      @context.setup
      @sync_close = false
      super()
    end

    def to_io = @io.to_io
    def guest_readable? = !@rbuffer.empty? || (@id && native(19)) || to_io.guest_readable?
    def guest_writable? = to_io.guest_writable?
    def pending = native(7)
    def ssl_version = native(8)
    def cert = @context.cert
    def peer_cert
      der = native(9)
      OpenSSL::X509::Certificate.new(der) if der
    end
    def peer_cert_chain = native(10)&.map { |der| OpenSSL::X509::Certificate.new(der) }
    def verify_result = native(18)
    def cipher = native(20)
    def sigalg = native(21)
    def peer_sigalg = native(22)
    def group = native(23)
    def export_keying_material(label, length, context = nil)
      native(29, [label.to_str, length.to_int, context&.to_str])
    end
    def hostname=(value)
      raise SSLError, "SSL session already started" if @id
      @hostname = value
    end

    def ssl_shutdown
      return unless @id
      drive(6)
    end

    private

    def release
      native(0) if TRANSPORTS.delete(@id)
      @id = nil
    end

    def native(op, arg = nil)
      raise SSLError, "SSL session is not started" unless @id
      OpenSSL.__tls(@id, op, arg)
    rescue ArgumentError => e
      raise SSLError, e.message
    end

    def configure(server)
      TRANSPORTS.delete_if do |id, io|
        next false unless io.closed?
        OpenSSL.__tls(id, 0, nil)
        true
      end
      ctx = @context
      raise SSLError, "server name callbacks unavailable" if ctx.servername_cb
      @id = OpenSSL.__tls_open(server, ctx.cert&.to_der, ctx.key&.private_to_der, ctx.verify_mode)
      TRANSPORTS[@id] = @io
      native(17, ctx.options)
      ctx.each_setting { |op, value| native(op, value) }
      native(15, ctx.min_version) if ctx.min_version
      native(16, ctx.max_version) if ctx.max_version
      native(13, @hostname) if @hostname && !server
      if ctx.verify_hostname && !server
        raise SSLError, "hostname and peer verification required" unless @hostname && ctx.verify_mode & VERIFY_PEER != 0
        native(14, @hostname)
      end
      ctx.cert_store&.each_der { |der| native(11, der) }
      OpenSSL::X509::Store.new.add_file(ctx.ca_file).each_der { |der| native(11, der) } if ctx.ca_file
      ctx.extra_chain_cert&.each { |cert| native(12, cert.to_der) }
    end

    def ssl_connect = handshake(false)
    def ssl_accept = handshake(true)
    def handshake(server)
      configure(server) unless @id
      result = drive(3)
      return result if Symbol === result
      raise SSLError, "TLS handshake closed" unless result == 1
      self
    rescue ArgumentError, SSLError, IOError => e
      release
      raise SSLError, e.message
    end

    def string_new_capacity(n) = String.new(capacity: n)
    def ssl_read(n, buf)
      raise ArgumentError, "negative length" if n < 0
      data = n.zero? ? +"".b : drive(4, [n, BLOCK_SIZE].min)
      String === data ? buf.replace(data) : data
    end

    def ssl_write(s)
      s = s.to_s
      return 0 if s.empty?
      drive(5, s.byteslice(0, BLOCK_SIZE))
    end

    def drain
      while (@output ||= native(2))
        n = @io.write_nonblock(@output, exception: false)
        return false if n == :wait_writable
        raise IOError, "invalid write count" unless n.between?(1, @output.bytesize)
        @output = n == @output.bytesize ? nil : @output.byteslice(n..)
      end
      true
    end

    # Keep completed results across partial transport writes. Retrying the
    # same SSL_write would otherwise duplicate the record.
    def drive(op, arg = nil)
      loop do
        if @retry
          raise SSLError, "bad TLS retry" unless @retry == [op, arg]
          result = @completed
        else
          result = native(op, arg)
        end
        unless drain
          @retry = [op, arg]
          @completed = result
          return :wait_writable
        end
        @retry = @completed = nil
        return result unless result == -1 || result == -2
        next if result == -2
        data = @io.read_nonblock(BLOCK_SIZE, exception: false)
        raise SSLError, "unexpected EOF" unless data
        return data if data == :wait_readable
        raise IOError, "empty TLS record input" if data.empty?
        native(1, data)
      end
    end
  end
end

require_relative "ssl"

class OpenSSL::SSL::SSLSocket
  module ReleaseSession
    def sysclose
      super
    ensure
      release
    end
  end
  prepend ReleaseSession
end
