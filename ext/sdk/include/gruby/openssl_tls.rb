# Trust anchors are explicit guest inputs. Never consult the host CA paths.
module OpenSSL::X509
  OpenSSL.__store_constants.each { |name, value| const_set(name, value) }
  class StoreError < OpenSSL::OpenSSLError; end unless const_defined?(:StoreError, false)

  module StoreSettings
    attr_reader :flags, :purpose, :trust, :time

    def flags=(bits)
      bits = Integer.try_convert(bits) or raise TypeError, "expected flags"
      raise RangeError, "negative flags" if bits < 0
      warn "use clear_flags before replacing flags" if (@flags & ~bits) != 0
      @flags |= bits
    end
    def clear_flags(bits = nil)
      mask = nil.equal?(bits) ? @flags : Integer.try_convert(bits)
      raise TypeError, "expected flags" unless mask
      @flags &= ~mask
      nil
    end
    def purpose=(value)
      @purpose = Integer.try_convert(value) or raise TypeError, "expected purpose"
    end
    def trust=(value)
      @trust = Integer.try_convert(value) or raise TypeError, "expected trust"
    end
    def time=(value)
      @time = Integer(value)
      value
    end
    def verification_parameters = [@flags, @purpose, @trust, @time]
  end

  class Store
    include StoreSettings
    undef_method :initialize_copy
    attr_reader :chain, :error, :error_string
    attr_accessor :verify_callback

    def initialize(*args)
      warn "OpenSSL::X509::Store.new does not take any arguments" unless args.empty?
      @certificates, @crls = [], []
      @flags = 0
    end
    def add_cert(cert)
      raise TypeError, "expected certificate" unless Certificate === cert
      der = cert.to_der.freeze
      @certificates << der unless @certificates.include?(der)
      self
    end
    def add_crl(crl)
      raise TypeError, "expected CRL" unless CRL === crl
      der = crl.to_der.freeze
      @crls << der unless @crls.include?(der)
      self
    end
    def each_crl(&block) = @crls.each(&block)
    def add_file(path)
      certs = File.binread(path).scan(/-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----/m)
      raise StoreError, "no certificates" if certs.empty?
      certs.each { |pem| add_cert(Certificate.new(pem)) }
      self
    end
    def add_path(path)
      Dir.each_child(path) do |file|
        next unless /\A[0-9a-f]{8}\.\d+\z/.match?(file)
        cert = Certificate.new(File.binread(File.join(path, file)))
        add_cert(cert) if file.start_with?("%08x." % cert.subject.hash)
      end
      self
    end
    def set_default_paths
      add_file(ENV["SSL_CERT_FILE"]) if ENV["SSL_CERT_FILE"]
      nil
    end
    def each_der(&block) = @certificates.each(&block)
    def verify(cert, intermediates = nil, &block)
      ctx = StoreContext.new(self, cert, intermediates)
      result = ctx.verify(&block)
      @error, @error_string, @chain = ctx.error, ctx.error_string, ctx.chain
      result
    end
  end

  class StoreContext
    include StoreSettings
    undef_method :initialize_copy
    %i[chain error error_string error_depth current_cert current_crl].each do |field|
      define_method(field) do
        raise RuntimeError, "StoreContext is out of scope" if @detached
        instance_variable_get(:"@#{field}")
      end
    end

    def error=(value)
      raise RuntimeError, "StoreContext is out of scope" if @detached
      @error = Integer.try_convert(value) || raise(TypeError)
    end

    def initialize(store, cert = nil, intermediates = nil)
      raise TypeError, "expected certificate store" unless Store === store
      raise TypeError, "expected certificate" unless cert.nil? || Certificate === cert
      @store, @cert = store, cert
      @flags, @purpose, @trust, @time = store.verification_parameters
      @intermediates = (intermediates || []).map do |issuer|
        raise TypeError, "expected certificate" unless Certificate === issuer
        issuer.to_der
      end
    end
    def self.verify_message(certs, store, flags, error_class)
      cb = store.verify_callback
      settings = store.verification_parameters
      settings[3] ||= Time.now.to_i if cb
      answers = [] if cb
      inputs = [certs.map(&:to_der), store.each_der.to_a, store.each_crl.to_a, settings, flags || 0, answers]
      # The callback can change the receiver or the store. Keep this pass's
      # inputs fixed while libcrypto replays prior callback decisions.
      loop do
        result = yield inputs
        return result unless Array === result && result.size == 4
        pending, error, depth, current = result
        raise error_class, "too many verification callbacks" if answers.length >= 128
        view = OpenSSL::X509::StoreContext.allocate
        view.error = error
        view.instance_variable_set(:@error_depth, depth)
        view.instance_variable_set(:@current_cert, OpenSSL::X509::Certificate.new(current)) if current
        decision = view.send(:callback_decision, cb, pending.positive?)
        answers << [pending.positive? ? 1 : 0, error, depth, decision]
      end
    end

    def verify(&block)
      raise RuntimeError, "StoreContext is out of scope" if @detached
      raise StoreError, "missing certificate" unless @cert
      callback = block || @store.verify_callback
      answers = [] if callback
      # Store callbacks can themselves modify the store or verify a new chain.
      # Pin all inputs for this verification, including the libcrypto clock.
      trusted = [@store.each_der.to_a.dup, @store.each_crl.to_a.dup, answers]
      settings = verification_parameters
      settings[3] ||= Time.now.to_i if callback
      leaf = @cert.to_der
      loop do
        result, @error, @error_string, @error_depth, ders, current, pending =
          verify_pass(trusted, leaf, settings)
        @chain = ders.map { |der| Certificate.new(der) }
        @current_cert = current && Certificate.new(current)
        return result if pending.zero?
        raise StoreError, "too many verification callbacks" if answers.size >= 128
        decision = callback_decision(callback, pending.positive?)
        answers << [pending.positive? ? 1 : 0, @error, @error_depth, decision]
      end
    end

    private

    def verify_pass(trusted, leaf, settings)
      OpenSSL.__store_verify(trusted, leaf, @intermediates, settings)
    rescue ArgumentError => error
      raise StoreError, error.message
    end

    def callback_decision(callback, ok)
      view = StoreContext.allocate
      %i[chain error error_string error_depth current_cert current_crl].each do |field|
        view.instance_variable_set(:"@#{field}", public_send(field))
      end
      return V_OK if true.equal?(callback.call(ok, view))
      view.error == V_OK ? V_ERR_CERT_REJECTED : view.error
    ensure
      view.instance_variable_set(:@detached, true)
    end
  end
end

module OpenSSL::SSL
  OpenSSL.__ssl_constants.each { |name, value| const_set(name, value) }
  VERIFY_NONE = 0
  VERIFY_PEER = 1
  VERIFY_FAIL_IF_NO_PEER_CERT = 2
  SSL2_VERSION, SSL3_VERSION = 2, 0x300
  TLS1_VERSION, TLS1_1_VERSION, TLS1_2_VERSION, TLS1_3_VERSION = (0x301..0x304).to_a
  OP_ALL, OP_DONT_INSERT_EMPTY_FRAGMENTS, OP_NO_COMPRESSION, DEFAULT_OPTIONS, DEFAULT_SECURITY_LEVEL = OpenSSL.__tls_options
  class SSLError
    attr_reader :errors
    def initialize(message = nil, errors: [])
      super(message)
      @errors = errors
    end
  end
  class SSLErrorWaitReadable < SSLError
    include IO::WaitReadable
  end
  class SSLErrorWaitWritable < SSLError
    include IO::WaitWritable
  end

  class Session
    class SessionError < OpenSSL::OpenSSLError; end

    def initialize(source)
      raise TypeError, "already initialized" if defined?(@der)
      if SSLSocket === source
        begin
          @der = source.__send__(:native, 58).freeze
        rescue SSLError
          raise SessionError, "no session available"
        end
      else
        data = String.try_convert(source) or raise TypeError, "expected a session string"
        @der = OpenSSL.__session(data, 0, nil).freeze
      end
    end

    def initialize_copy(other)
      super
      @der = OpenSSL.__session(other.to_der, 9, nil).freeze
    end

    # Avoid printing session secrets with the default ivar inspection.
    def inspect = to_s
    def to_der = @der.dup
    def to_pem = OpenSSL.__session(@der, 1, nil)
    def to_text = OpenSSL.__session(@der, 2, nil)
    def id = OpenSSL.__session(@der, 3, nil)
    def ==(other)
      raise TypeError, "expected SSL session" unless Session === other
      OpenSSL.__session(@der, 8, other.to_der)
    end

    def time
      seconds = OpenSSL.__session(@der, 4, nil)
      Time.at(seconds) if seconds
    end
    def time=(value)
      value = value.to_i if value.instance_of?(Time)
      seconds = Integer.try_convert(value) or raise TypeError, "expected session time"
      @der = OpenSSL.__session(@der, 6, seconds).freeze
      time
    end
    def timeout = OpenSSL.__session(@der, 5, nil)
    def timeout=(value)
      seconds = Integer.try_convert(value) or raise TypeError, "expected timeout"
      @der = OpenSSL.__session(@der, 7, seconds).freeze
      timeout
    end
  end

  private_constant :HAVE_SRTP if defined?(HAVE_SRTP)

  class SSLContext
    if OpenSSL.respond_to?(:__dtls_open)
      def self.dtls
        new.tap { |ctx| ctx.instance_variable_set(:@datagram, true) }
      end
    end
    if defined?(HAVE_SRTP)
      attr_reader :srtp_profiles
      def srtp_profiles=(profiles)
        raise SSLError, "DTLS context required" unless @datagram
        list = String.try_convert(profiles) or raise TypeError, "expected SRTP profiles"
        id = OpenSSL.__dtls_open(false, VERIFY_NONE)
        OpenSSL.__tls(id, 65, list)
        @srtp_profiles = list.dup.freeze
      rescue ArgumentError => error
        raise SSLError, error.message
      ensure
        OpenSSL.__tls(id, 0, nil) if id
      end
    end

    def datagram? = !!@datagram
    OpenSSL.__tls_cache(nil, 0, nil).each { |name, value| const_set(name, value) }
    CACHE_OWNERS = ObjectSpace::WeakMap.new
    CACHE_IDS = []
    private_constant :CACHE_OWNERS, :CACHE_IDS
    attr_accessor :session_new_cb, :session_remove_cb, :session_get_cb
    def session_cache_mode = @session_cache_mode || SESSION_CACHE_SERVER
    def session_cache_mode=(mode)
      @session_cache_mode = Integer.try_convert(mode) || raise(TypeError, "expected cache mode")
    end

    def session_cache_stats
      setup
      totals = {}
      @caches.each_value do |id|
        OpenSSL.__tls_cache(id, 3, nil).each do |name, value|
          key = name.to_sym
          totals[key] = totals.fetch(key, 0) + value
        end
      end
      totals
    end

    def session_add(session)
      raise TypeError, "expected SSL session" unless Session === session
      setup
      cache = cache_for(true)
      raise SSLError, "server cache unavailable" unless cache
      added = OpenSSL.__tls_cache(cache, 7, session.to_der)
      notify_cache(cache, nil)
      added
    end

    def session_remove(session)
      raise TypeError, "expected SSL session" unless Session === session
      setup
      @caches.values.any? do |id|
        removed = OpenSSL.__tls_cache(id, 4, session.to_der)
        notify_cache(id, nil)
        removed
      end
    end

    def flush_sessions(time = nil)
      raise ArgumentError, "arg must be Time or nil" unless time.nil? || Time === time
      setup
      seconds = (time || Time.now).to_i
      @caches.values.each do |id|
        OpenSSL.__tls_cache(id, 6, seconds)
        notify_cache(id, nil)
      end
      self
    end

    def notify_cache(cache, socket)
      return unless cache && (session_new_cb || session_remove_cb)
      OpenSSL.__tls_cache(cache, 5, nil).each do |added, der|
        session = Session.new(der)
        if added
          session_new_cb&.call([socket, session])
        else
          # Like ossl_sslctx_session_remove_cb, preserve the pending TLS
          # exception even if the Ruby removal callback raises.
          begin
            session_remove_cb&.call([self, session])
          rescue StandardError
            nil
          end
        end
      end
    end

    def cache_for(server)
      if server
        # Dynamic identity selection and client authentication need a full
        # handshake. Only share a context with immutable identity data.
        return if servername_cb || alpn_select_cb || verify_mode != VERIFY_NONE
        return unless @identities
        return if (cert || key || extra_chain_cert) && !@fixed_identity
      elsif (session_cache_mode & SESSION_CACHE_CLIENT).zero?
        return
      end
      return @caches[server] if @caches[server]
      CACHE_IDS.delete_if do |id|
        next false if CACHE_OWNERS[id]
        OpenSSL.__tls_cache(id, 2, nil)
        true
      end
      flags = (session_new_cb ? 1 : 0) | (session_remove_cb ? 2 : 0)
      flags |= 4 if server
      flags |= 8 if server && session_get_cb
      id = OpenSSL.__tls_cache(session_cache_mode, 1, flags)
      CACHE_OWNERS[id] = self
      CACHE_IDS << id
      @caches[server] = id
    end

    undef_method :initialize_copy
    attr_accessor :cert, :key, :verify_mode, :verify_hostname, :cert_store, :ca_file,
                  :extra_chain_cert, :client_cert_cb, :client_ca, :session_id_context,
                  :alpn_select_cb, :alpn_protocols, :verify_callback,
                  :renegotiation_cb, :tmp_dh_callback
    attr_reader :fallback_scsv
    def enable_fallback_scsv
      @fallback_scsv = true
      nil
    end
    attr_reader :tmp_dh
    def tmp_dh=(value)
      raise TypeError, "expected DH parameters" unless OpenSSL::PKey::DH === value
      @tmp_dh = value
    end
    # Read only the guest's TLS defaults. Do not activate providers, engines,
    # certificate paths or other process-wide OpenSSL configuration.
    def self.system_defaults
      path = ENV["OPENSSL_CONF"]
      return unless path && File.file?(path)
      config = OpenSSL::Config.new(path)
      section = "default"
      %w[openssl_conf ssl_conf system_default].each do |key|
        section = config[section][key]
        return unless section
      end
      fields = config[section].transform_keys(&:downcase)
      options = fields["options"]&.split(",")&.map(&:strip)&.join(",")
      OpenSSL.__tls_defaults(options, fields["minprotocol"], fields["maxprotocol"])
    rescue ArgumentError => error
      raise OpenSSL::ConfigError, error.message
    end
    SYSTEM_DEFAULTS = (system_defaults || [DEFAULT_OPTIONS, nil, nil]).freeze
    private_constant :SYSTEM_DEFAULTS
    attr_reader :ca_path
    def min_version = defined?(@min_version) ? @min_version : SYSTEM_DEFAULTS[1]
    def max_version = defined?(@max_version) ? @max_version : SYSTEM_DEFAULTS[2]
    VERSIONS = {SSL3: SSL3_VERSION, TLS1: TLS1_VERSION, TLS1_1: TLS1_1_VERSION,
                TLS1_2: TLS1_2_VERSION, TLS1_3: TLS1_3_VERSION}.freeze
    def min_version=(value)
      @min_version = SSLContext.protocol(value)
    end
    def max_version=(value)
      @max_version = SSLContext.protocol(value)
    end
    def self.protocol(value)
      return value if value.nil? || Integer === value
      return DTLS1_VERSION if defined?(DTLS1_VERSION) && value.to_sym == :DTLS1
      return DTLS1_2_VERSION if defined?(DTLS1_2_VERSION) && value.to_sym == :DTLS1_2
      return DTLS1_3_VERSION if defined?(DTLS1_3_VERSION) && value.to_sym == :DTLS1_3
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
    alias ecdh_curves= groups=
    def security_level = @security_level || DEFAULT_SECURITY_LEVEL
    def security_level=(value)
      level = Integer.try_convert(value) || raise(TypeError, "expected security level")
      raise RangeError, "invalid security level" unless (0..5).cover?(level)
      @security_level = level
    end
    def each_setting(&block) = @settings&.each(&block)

    def ciphers
      # Use the same libssl defaults and per-connection settings as handshake.
      id = OpenSSL.__tls_open(false, nil, nil, VERIFY_NONE)
      OpenSSL.__tls(id, 42, security_level)
      each_setting { |op, value| OpenSSL.__tls(id, op, value) }
      OpenSSL.__tls(id, 30, nil)
    ensure
      OpenSSL.__tls(id, 0, nil) if id
    end
    def options = @options || SYSTEM_DEFAULTS[0]
    def options=(mask)
      @options = mask || OP_ALL
    end
    def add_certificate(cert, key, chain = nil)
      identity = validate_identity(cert, key, chain)
      @identities = [*@identities, identity].freeze
      self
    end
    def each_identity(&block) = @identities&.each(&block)
    def fixed_identity? = !!@fixed_identity
    # Validate at registration time, including provider security policy.
    def validate_identity(cert, key, chain)
      raise ArgumentError, "certificate and key mismatch" unless cert.check_private_key(key)
      der = [cert.to_der.freeze, key.private_to_der.freeze].freeze
      extra = Array(chain).map { |ca| ca.to_der.freeze }.freeze
      id = OpenSSL.__tls_open(false, nil, nil, VERIFY_NONE)
      OpenSSL.__tls(id, 42, security_level)
      OpenSSL.__tls(id, 43, der)
      extra.each { |ca| OpenSSL.__tls(id, 12, ca) }
      [der, extra].freeze
    rescue ArgumentError => e
      raise unless id
      raise SSLError, e.message
    ensure
      OpenSSL.__tls(id, 0, nil) if id
    end
    def setup
      return if frozen?
      raise SSLError, "certificate and key mismatch" if cert && key && !cert.check_private_key(key)
      if @session_id_context && @session_id_context.bytesize > 32
        raise SSLError, "session id context too long"
      end
      if @ca_file
        warn "cert_store is shared; prefer cert_store#add_file" if @cert_store
        (@cert_store ||= OpenSSL::X509::Store.new).add_file(@ca_file)
      end
      @session_id_context = @session_id_context.dup.freeze if @session_id_context
      if cert && key
        @fixed_identity = validate_identity(cert, key, extra_chain_cert)
        @identities = [*@identities, @fixed_identity].freeze
      end
      @caches = {}
      freeze
      true
    rescue SystemCallError, OpenSSL::X509::StoreError, OpenSSL::X509::CertificateError => e
      raise SSLError, e.message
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

    def initialize(io, context = SSLContext.new, sync_close: false)
      @datagram = defined?(DTLSSocket) && DTLSSocket === self
      raise ArgumentError, "wrong SSL context type" unless !!@datagram == context.datagram?
      @io, @context = io, context
      @context.setup
      @sync_close = sync_close
      super()
    end

    def to_io = @io
    def min_version=(value)
      version = SSLContext.protocol(value)
      native(15, version || 0) if @id
      @min_version = version
      value
    end
    def max_version=(value)
      version = SSLContext.protocol(value)
      native(16, version || 0) if @id
      @max_version = version
      value
    end
    def alpn_protocol = @id && native(49)
    def guest_readable? = !@rbuffer.empty? || (@id && native(19)) || to_io.guest_readable?
    def guest_writable? = to_io.guest_writable?
    def tmp_key
      fields = native(40)
      OpenSSL::PKey.send(:from_fields, fields) if fields
    end
    def pending = native(7)
    def ssl_version = native(8)
    def add_certificate(cert, key, chain = nil)
      raise SSLError, "handshake already started" if @id && !@in_servername
      identity = @context.validate_identity(cert, key, chain)
      @identities = [*@identities, identity].freeze
      self
    end
    def cert
      return @context.cert unless @id
      der = native(44)
      OpenSSL::X509::Certificate.new(der) if der
    end
    def client_ca = native(33).map { |der| OpenSSL::X509::Name.new(der) }
    def peer_cert
      der = native(9)
      OpenSSL::X509::Certificate.new(der) if der
    end
    def peer_cert_chain = native(10)&.map { |der| OpenSSL::X509::Certificate.new(der) }
    def verify_result = @id ? native(18) : @last_verify_result
    def finished_message = native(36)
    def peer_finished_message = native(37)
    def session_reused? = native(38)
    def session=(value)
      raise TypeError, "expected SSL session" unless Session === value
      raise SSLError, "SSL session already started" if @id
      @resume = value.to_der.freeze
      value
    end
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
      raise SSLError, "SSL call reentered" if @in_callback
      native(0) if TRANSPORTS.delete(@id)
      @id = nil
    end

    def native(op, arg = nil)
      raise SSLError, "SSL session is not started" unless @id
      if @eventful && (3..6).cover?(op)
        callback_error = nil
        return OpenSSL.__tls_events(@id, op, arg) do |event, export, bits|
          begin
            @in_callback = true
            if String === event
              found = @context.session_get_cb.call([self, event])
              found.instance_of?(Session) ? found.to_der : nil
            elsif event
              params = @context.tmp_dh_callback.call(self, export, bits)
              raise TypeError, "expected DH parameters" unless OpenSSL::PKey::DH === params
              params.to_der
            else
              @context.renegotiation_cb&.call(self)
              nil
            end
          rescue ArgumentError => error
            callback_error = error
            raise
          ensure
            @in_callback = false
          end
        end
      end
      OpenSSL.__tls(@id, op, arg)
    rescue ArgumentError => e
      raise if e.equal?(callback_error)
      raise SSLError, e.message
    end

    def configure(server)
      TRANSPORTS.delete_if do |id, io|
        next false unless io.closed?
        OpenSSL.__tls(id, 0, nil)
        true
      end
      ctx = @context
      @cache = ctx.cache_for(server) unless @datagram || (server && @identities)
      @id = if @datagram
        OpenSSL.__dtls_open(server, ctx.verify_mode)
      elsif @cache
        OpenSSL.__tls_cached_open(@cache, ctx.verify_mode)
      else
        OpenSSL.__tls_open(server, nil, nil, ctx.verify_mode)
      end
      TRANSPORTS[@id] = @io
      native(59, ctx.session_cache_mode) if server && !@cache
      @eventful = false
      if server && @cache && ctx.session_get_cb
        native(60)
        @eventful = true
      end
      if server && ctx.renegotiation_cb
        native(56)
        @eventful = true
      elsif !server && ctx.fallback_scsv
        native(55)
      end
      if server && (ctx.servername_cb || ctx.alpn_select_cb)
        native(45)
      else
        apply_settings(server)
      end
    end

    def apply_settings(server)
      ctx = @context
      native(42, ctx.security_level)
      if server
        if ctx.tmp_dh_callback && !ctx.tmp_dh
          native(57)
          @eventful = true
        else
          native(41, ctx.tmp_dh&.to_der)
        end
      end
      if @datagram
        native(17, ctx.options | OP_NO_QUERY_MTU)
        native(62, @mtu || 1200)
        native(65, ctx.srtp_profiles) if defined?(HAVE_SRTP) && ctx.srtp_profiles
      else
        native(17, ctx.options)
      end
      native(35, ctx.session_id_context) if ctx.session_id_context
      native(32, true) if !server && ctx.client_cert_cb
      Array(ctx.client_ca).each { |ca| native(34, ca.to_der) } if server
      ctx.each_setting { |op, value| native(op, value) }
      minimum = defined?(@min_version) ? @min_version : ctx.min_version
      maximum = defined?(@max_version) ? @max_version : ctx.max_version
      native(15, minimum) if minimum
      native(16, maximum) if maximum
      if !server && ctx.alpn_protocols
        wire = ctx.alpn_protocols.map do |item|
          protocol = String.try_convert(item) || raise(TypeError, "expected protocol string")
          raise SSLError, "invalid ALPN protocol length" unless (1..255).cover?(protocol.bytesize)
          [protocol.bytesize].pack("C") + protocol.b
        end.join
        native(48, wire)
      end
      native(13, @hostname) if @hostname && !server
      if ctx.verify_hostname && !server
        raise SSLError, "peer verification required" if ctx.verify_mode & VERIFY_PEER == 0
        native(14, @hostname) if @hostname
        @missing_hostname = !@hostname
      end
      @verify_callback = ctx.verify_callback || ctx.cert_store&.verify_callback
      settings = ctx.cert_store&.verification_parameters || [0, nil, nil, nil]
      if @verify_callback || @missing_hostname
        raise SSLError, "server verification callbacks unavailable" if server
        settings[3] ||= Time.now.to_i
        native(50)
      end
      native(31, settings) if ctx.cert_store || @verify_callback || @missing_hostname
      ctx.cert_store&.each_crl { |der| native(39, der) }
      ctx.cert_store&.each_der { |der| native(11, der) }
      install = proc do |der, extra|
        native(43, der)
        extra.each { |ca| native(12, ca) }
      end
      ctx.each_identity(&install)
      # A snapshot alone cannot attest to this connection's trust store,
      # hostname policy or verification callback. Reverify those connections.
      if !server && @resume && ctx.verify_mode == VERIFY_NONE && !ctx.verify_hostname && !@verify_callback
        native(61, @resume)
      end
      unless ctx.fixed_identity?
        native(43, [ctx.cert&.to_der, ctx.key&.private_to_der]) if ctx.cert || ctx.key
        ctx.extra_chain_cert&.each { |cert| native(12, cert.to_der) }
      end
      @identities&.each(&install)
    end

    # Decode the length-prefixed extensions supplied by libssl. The callback
    # receives one [socket, hostname] argument, as in Ruby/OpenSSL.
    def hello_list(bytes, names)
      return [] unless bytes
      raise SSLError, "invalid extension length" unless bytes.bytesize > 2 && bytes.unpack1("n") == bytes.bytesize - 2
      items = []
      offset = 2
      while offset < bytes.bytesize
        if names
          raise SSLError, "invalid server name" unless bytes.getbyte(offset) == 0 && items.empty?
          length = bytes.byteslice(offset + 1, 2)&.unpack1("n")
          offset += 3
        else
          length = bytes.getbyte(offset)
          offset += 1
        end
        raise SSLError, "invalid extension" unless length && length > 0 && offset + length <= bytes.bytesize
        item = bytes.byteslice(offset, length)
        raise SSLError, "invalid server name" if names && (length > 255 || item.include?("\0"))
        items << item
        offset += length
      end
      items
    end

    def client_hello
      alert = 50
      sni, alpn = native(46)
      name = hello_list(sni, true).first
      protocols = hello_list(alpn, false)
      alert = 112
      if name && @context.servername_cb
        begin
          @in_servername = true
          chosen = @context.servername_cb.call([self, name])
        ensure
          @in_servername = false
        end
        unless chosen.nil?
          raise ArgumentError, "servername_cb must return SSLContext or nil" unless SSLContext === chosen
          raise ArgumentError, "wrong SSL context type" unless !!@datagram == chosen.datagram?
          chosen.setup
          @context = chosen
        end
      end
      native(53, @context.verify_mode)
      apply_settings(true)
      alert = 120
      if !protocols.empty? && @context.alpn_select_cb
        value = @context.alpn_select_cb.call(protocols)
        selected = String.try_convert(value) || raise(TypeError, "invalid ALPN protocol: #{value.inspect}")
        raise SSLError, "ALPN protocol was not offered" unless protocols.include?(selected)
      end
      native(47, selected)
    rescue Exception
      # Emit libssl's fatal alert before propagating the Ruby exception.
      native(47, alert)
      begin
        tls_operation(3, nil)
      rescue SSLError
        drain
      end
      raise
    end

    def verify_peer
      ok, error, depth, current, chain, message = native(51)
      if @missing_hostname && ok && depth.zero?
        native(52, OpenSSL::X509::V_ERR_HOSTNAME_MISMATCH)
        return
      end
      decision = error
      if @verify_callback
        view = OpenSSL::X509::StoreContext.allocate
        view.error = error
        view.instance_variable_set(:@error_depth, depth)
        view.instance_variable_set(:@error_string, message)
        view.instance_variable_set(:@current_cert, OpenSSL::X509::Certificate.new(current)) if current
        view.instance_variable_set(:@chain, chain.map { |der| OpenSSL::X509::Certificate.new(der) })
        begin
          decision = view.send(:callback_decision, @verify_callback, ok)
        rescue Exception
          @last_verify_result = OpenSSL::X509::V_ERR_CERT_REJECTED
          raise
        end
      end
      native(52, decision)
    end

    def ssl_connect = handshake(false)
    def ssl_accept = handshake(true)
    def handshake(server)
      raise SSLError, "SSL call reentered" if @driving
      begin
        result = perform_handshake(server)
        completed = true
        result
      ensure
        # A callback can also leave via throw, bypassing rescue.
        release unless completed
      end
    end

    def perform_handshake(server)
      @last_verify_result = nil unless @id
      configure(server) unless @id
      result = drive(3)
      return result if Symbol === result
      raise SSLError, "TLS handshake closed" unless result == 1
      self
    rescue SSLError, IOError => e
      begin
        @last_verify_result ||= native(18) if @id
        drain if @id
      rescue SSLError, IOError, SystemCallError
        # Preserve the original handshake error if the peer has closed.
      end
      address = @io.peeraddr(false)[3] rescue nil
      message = address ? "peeraddr=#{address}: #{e.message}" : e.message
      raise SSLError.new(message, errors: SSLError === e ? e.errors : [])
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
      raise SSLError, "DTLS message too big" if @datagram && s.bytesize > BLOCK_SIZE
      drive(5, s.byteslice(0, BLOCK_SIZE))
    end

    def drain
      while (@output ||= native(2))
        n = @io.write_nonblock(@output, exception: false)
        return false if n == :wait_writable
        raise IOError, "partial datagram write" if @datagram && n != @output.bytesize
        raise IOError, "invalid write count" unless n.between?(1, @output.bytesize)
        @output = n == @output.bytesize ? nil : @output.byteslice(n..)
      end
      true
    end

    # Keep completed results across partial transport writes. Retrying the
    # same SSL_write would otherwise duplicate the record.
    def drive(op, arg = nil)
      raise SSLError, "SSL call reentered" if @driving
      raise IOError, "closed stream" if (op == 4 || op == 5) && @io.closed?
      begin
        @driving = true
        drive_records(op, arg)
      ensure
        @driving = false
      end
    end

    # Record operations return a pair on SSL_ERROR_SSL. Decode it even
    # when flushing the fatal alert after a ClientHello callback failed.
    def tls_operation(op, arg)
      result = native(op, arg)
      raise SSLError.new(result[0], errors: result[1]) if Array === result
      result
    ensure
      @context.notify_cache(@cache, self) if @cache
    end

    def drive_records(op, arg)
      loop do
        if @retry
          raise SSLError, "bad TLS retry" unless @retry == [op, arg]
          result = @completed
        else
          result = tls_operation(op, arg)
          raise Errno::EBADF if @cache && @io.closed? && op != 6
        end
        unless drain
          @retry = [op, arg]
          @completed = result
          return :wait_writable
        end
        @retry = @completed = nil
        if result == -4
          client_hello
          next
        elsif result == -5
          verify_peer
          next
        elsif result == -3
          answer = @context.client_cert_cb.call(self)
          if answer.nil?
            native(32, nil)
          else
            unless Array === answer && answer.size == 2 && OpenSSL::X509::Certificate === answer[0] &&
                   OpenSSL::PKey::PKey === answer[1]
              raise TypeError, "client_cert_cb must return nil or [cert, key]"
            end
            cert, key = answer
            raise ArgumentError, "private key required" unless key.private?
            native(32, [cert.to_der, key.private_to_der])
          end
          next
        end
        return result unless result == -1 || result == -2
        next if result == -2
        data = @io.read_nonblock(@datagram ? 65535 : BLOCK_SIZE, exception: false)
        unless data
          raise SSLError, "unexpected EOF" if @transport_eof
          @transport_eof = true
          native(54)
          next
        end
        return data if data == :wait_readable
        return :wait_readable if @datagram && data.empty?
        raise IOError, "empty TLS record input" if data.empty?
        native(1, data)
      end
    end
  end

  # The gem's ssl.rb reopens this class to implement blocking operations,
  # deadline accounting and retransmission over nonblocking datagram IO.
  if OpenSSL.respond_to?(:__dtls_open)
    class DTLSSocket < SSLSocket
      def mtu=(value)
        mtu = Integer.try_convert(value) or raise TypeError, "expected integer MTU"
        raise SSLError, "invalid DTLS MTU" unless mtu.between?(1, 65535)
        if @id
          native(62, mtu)
        else
          id = OpenSSL.__dtls_open(false, VERIFY_NONE)
          OpenSSL.__tls(id, 62, mtu)
        end
        @mtu = mtu
        value
      rescue ArgumentError => error
        raise SSLError, error.message
      ensure
        OpenSSL.__tls(id, 0, nil) if id
      end

      def event_timeout
        usec = native(63) if @id
        usec && usec / 1_000_000.0
      end

      def handle_events
        if @id
          native(64)
          drain
        end
        nil
      end

      if defined?(HAVE_SRTP)
        def srtp_profile = @id && native(66)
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
