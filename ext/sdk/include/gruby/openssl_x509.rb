module OpenSSL
  module X509
    class NameError < OpenSSLError; end

    class Name
      include Comparable

      COMPAT, RFC2253, ONELINE, MULTILINE = X509.__name_flags
      DEFAULT_OBJECT_TYPE = ASN1::UTF8STRING
      OBJECT_TYPE_TEMPLATE = Hash.new(DEFAULT_OBJECT_TYPE).tap do |types|
        %w[C countryName serialNumber dnQualifier].each { |key| types[key] = ASN1::PRINTABLESTRING }
        %w[DC domainComponent emailAddress].each { |key| types[key] = ASN1::IA5STRING }
      end.freeze

      def initialize(source = [], template = nil)
        raise TypeError, "already initialized" if defined?(@der)
        if (rows = Array.try_convert(source))
          @der = native(0).freeze
          rows.each do |oid, value, type|
            add_entry(oid, value, type || (template || OBJECT_TYPE_TEMPLATE)[oid])
          end
        else
          source = source.to_der if source.respond_to?(:to_der)
          @der = String.try_convert(source) or raise TypeError, "expected DER or name entries"
          @der = native(0).freeze
        end
      end

      def add_entry(oid, value, type = nil, loc: -1, set: 0)
        oid = String.try_convert(oid) or raise TypeError, "expected an object identifier"
        value = String.try_convert(value) or raise TypeError, "expected a name value"
        @der = native(7, [oid, value, type || OBJECT_TYPE_TEMPLATE[oid], loc, set]).freeze
        self
      end

      def to_der = @der.dup
      def to_s(flags = nil) = native(1, flags)
      def to_utf8 = native(2).force_encoding(Encoding::UTF_8)
      def inspect = "#<#{self.class} #{to_utf8}>"
      def to_a = native(3)
      def hash = native(4)
      def hash_old = native(5)
      def cmp(other) = Name === other ? native(6, other.to_der) : nil
      alias <=> cmp
      def eql?(other) = cmp(other) == 0

      private

      def native(operation, argument = nil)
        X509.__native_name(@der, operation, argument)
      rescue ArgumentError => error
        raise NameError, error.message
      end
    end
  end
end
require_relative "x509"

module OpenSSL::X509
  class CertificateError < OpenSSL::OpenSSLError; end
  class ExtensionError < OpenSSL::OpenSSLError
    def initialize(message, errors = [])
      super(message)
      @errors = errors
    end
  end

  class Extension
    def initialize(oid, value = nil, critical = false)
      if value.nil?
        der = oid.respond_to?(:to_der) ? oid.to_der : oid
      else
        value = value.to_der if value.respond_to?(:to_der)
        fields = [OpenSSL::ASN1.ObjectId(oid)]
        fields << OpenSSL::ASN1.Boolean(true) if critical
        fields << OpenSSL::ASN1.OctetString(value)
        der = OpenSSL::ASN1.Sequence(fields).to_der
      end
      load_fields(OpenSSL::X509.__extension(der, nil, nil))
    rescue ArgumentError => error
      raise ExtensionError, error.message
    end
    def oid=(name)
      replace_field(0, name)
    end
    def value=(data)
      replace_field(1, data.respond_to?(:to_der) ? data.to_der : data)
    end
    def critical=(flag)
      replace_field(2, !!flag)
      flag
    end
    private def replace_field(index, data)
      load_fields(OpenSSL::X509.__extension(@der, index, data))
      data
    rescue ArgumentError => error
      raise ExtensionError, error.message
    end
    def oid = @oid.dup
    def value = @value.dup
    def value_der = @value_der.dup
    def critical? = @critical
    def to_der = @der.dup

    private

    def load_fields(fields)
      @der, @oid, @value, @value_der, @critical = fields.each(&:freeze)
      self
    end
  end

  class ExtensionFactory
    attr_accessor :subject_certificate, :issuer_certificate, :subject_request, :crl, :config

    def initialize(issuer = nil, subject = nil, request = nil, crl = nil)
      @issuer_certificate, @subject_certificate, @subject_request, @crl = issuer, subject, request, crl
    end

    def create_ext(oid, value, critical = false)
      raise ExtensionError, "unsupported extension context" if @subject_request
      args = [oid, critical ? "critical,#{value}" : value, @config&.instance_variable_get(:@source), @crl&.send(:fields)]
      fields = OpenSSL::X509.__extension(args, @subject_certificate&.send(:snapshot),
                                        @issuer_certificate&.send(:snapshot))
      unless fields.first
        errors = fields.last
        raise ExtensionError.new(errors.last || "extension creation failed", errors)
      end
      Extension.allocate.send(:load_fields, fields)
    rescue ArgumentError => error
      raise ExtensionError, error.message
    end
  end

  class Certificate
    PEM = /-----BEGIN CERTIFICATE-----\s*([A-Za-z0-9+\/=\s]+?)-----END CERTIFICATE-----/n

    def self.load(bytes)
      bytes = bytes.b
      return [new(bytes)] if bytes.getbyte(0) == 0x30
      return [new(bytes)] unless bytes.include?("-----BEGIN CERTIFICATE-----")
      rows = bytes.scan(PEM)
      raise CertificateError, "invalid certificate chain" if rows.empty?
      rows.map { |body,| new(body.unpack1("m")) }
    end

    def initialize(source = nil)
      if source
        source = source.read if source.respond_to?(:read)
        source = source.to_der if source.respond_to?(:to_der)
        bytes = source.b
        # DER may itself contain a PEM-encoded certificate in an extension.
        begin
          read_der(bytes)
        rescue CertificateError
          pem = PEM.match(bytes) or raise
          read_der(pem[1].unpack1("m"))
        end
      else
        @version = @serial = 0
        @subject = @issuer = Name.new.to_der.freeze
        @extensions = [].freeze
      end
    end

    attr_reader :version, :serial, :not_before, :not_after
    def subject = Name.new(@subject)
    def issuer = Name.new(@issuer)
    def public_key = OpenSSL::PKey.read(@public_key || raise(CertificateError, "missing public key"))
    def extensions = @extensions.map { |der| Extension.new(der) }
    def signature_algorithm = @algorithm&.dup
    def version=(value)
      number = value.to_int
      raise CertificateError, "negative version" if number < 0
      update(:@version, number)
    end
    def serial=(value)
      update(:@serial, value.to_int)
    end
    def subject=(name)
      update(:@subject, name.to_der.freeze)
    end
    def issuer=(name)
      update(:@issuer, name.to_der.freeze)
    end
    def public_key=(key)
      update(:@public_key, key.public_to_der.freeze)
    end
    def not_before=(value)
      update(:@not_before, Time.at(value.to_i).utc.freeze)
    end
    def not_after=(value)
      update(:@not_after, Time.at(value.to_i).utc.freeze)
    end
    def extensions=(list)
      update(:@extensions, list.map { |ext| ext.to_der.freeze }.freeze)
    end
    def add_extension(ext)
      update(:@extensions, [*@extensions, ext.to_der.freeze].freeze)
      ext
    end

    def sign(key, digest)
      digest = OpenSSL.__gruby_digest_name(digest) unless digest.nil?
      read_der(operation(fields, 1, key.private_to_der, digest))
      self
    end
    def verify(key) = !!@der && operation(@der, 2, key.public_to_der)
    def check_private_key(key) = operation(to_der, 3, key.private_to_der)
    def tbs_bytes = operation(to_der, 4)
    def to_text = operation(to_der, 5)
    def to_der = @der&.dup || raise(CertificateError, "certificate requires signing")
    def to_pem = "-----BEGIN CERTIFICATE-----\n" + [to_der].pack("m48") + "-----END CERTIFICATE-----\n"
    alias to_s to_pem
    def ==(other) = equal?(other) || (Certificate === other && !!@der && @der == other.instance_variable_get(:@der))

    private

    def operation(input, op, key = nil, digest = nil)
      OpenSSL::X509.__certificate(input, op, key, digest)
    rescue ArgumentError => error
      raise CertificateError, error.message
    end

    def update(field, value)
      @der = @algorithm = nil
      instance_variable_set(field, value)
    end

    def read_der(bytes)
      result = operation(bytes, 0)
      unless result.first
        error = CertificateError.new("OpenSSL operation failed")
        error.instance_variable_set(:@errors, result.last)
        raise error
      end
      der, version, serial, subject, issuer, key, start, finish, extensions, algorithm = result
      @der, @version, @algorithm = der.freeze, version, algorithm&.freeze
      @serial = serial[0].unpack1("H*").to_i(16) * (serial[1] ? -1 : 1)
      @subject, @issuer, @public_key = subject.freeze, issuer.freeze, key.freeze
      @not_before, @not_after = Time.utc(*start).freeze, Time.utc(*finish).freeze
      @extensions = extensions.each(&:freeze).freeze
    end

    def fields
      [@version, OpenSSL::ASN1.Integer(@serial).to_der, @subject, @issuer, @public_key,
       @not_before&.to_i, @not_after&.to_i, @extensions]
    end

    def snapshot = @der || fields
  end
end

module OpenSSL::X509
  class AttributeError < OpenSSL::OpenSSLError; end
  class RequestError < OpenSSL::OpenSSLError; end

  class Attribute
    def initialize(oid, value = nil)
      if value.nil?
        read_der(oid.respond_to?(:to_der) ? oid.to_der : oid)
      else
        replace(oid, value)
      end
    end

    def oid = @oid.dup
    def value = OpenSSL::ASN1.decode(@value_der)
    def to_der = @der.dup
    def oid=(name)
      replace(name, value)
      name
    end
    def value=(data)
      replace(oid, data)
      data
    end

    private

    def replace(name, data)
      raise TypeError, "expected ASN1Data" unless OpenSSL::ASN1::ASN1Data === data
      read_der(OpenSSL::ASN1.Sequence([OpenSSL::ASN1.ObjectId(name), data]).to_der)
    rescue OpenSSL::ASN1::ASN1Error => error
      raise AttributeError, error.message
    end

    def read_der(bytes)
      der = OpenSSL::X509.__attribute(bytes)
      id, data = OpenSSL::ASN1.decode(der).value
      @oid, @value_der, @der = id.value.freeze, data.to_der.freeze, der.freeze
    rescue ArgumentError => error
      raise AttributeError, error.message
    end
  end

  class Request
    def initialize(source = nil)
      @version = 0
      @subject = Name.new.to_der.freeze
      @attributes = [].freeze
      return unless source
      source = source.read if source.respond_to?(:read)
      source = source.to_der if source.respond_to?(:to_der)
      begin
        read_der(source.b)
      rescue RequestError
        pem = /-----BEGIN (?:NEW )?CERTIFICATE REQUEST-----\s*([A-Za-z0-9+\/=\s]+?)-----END (?:NEW )?CERTIFICATE REQUEST-----/n.match(source.b) or raise
        read_der(pem[1].unpack1("m"))
      end
    end

    attr_reader :version
    def signature_algorithm = @algorithm&.dup
    def subject = Name.new(@subject)
    def public_key = OpenSSL::PKey.read(@public_key || raise(RequestError, "missing public key"))
    def attributes = @attributes.map { |data| Attribute.new(data) }
    def version=(number)
      raise RequestError, "negative version" if number < 0
      @version = number.to_int
      @der = @algorithm = nil
    end
    def subject=(name)
      @subject = name.to_der.freeze
      @der = @algorithm = nil
    end
    def public_key=(key)
      @public_key = key.public_to_der.freeze
      @der = @algorithm = nil
    end
    def add_attribute(attribute)
      self.attributes = [*attributes, attribute]
      attribute
    end
    def attributes=(list)
      rows = list.map { |attr| attr.to_der.freeze }.freeze
      if @der
        read_der(operation([@version, @subject, @public_key, rows, @der], 3))
      else
        @attributes = rows
      end
    end

    def sign(key, digest)
      digest = OpenSSL.__gruby_digest_name(digest) unless digest.nil?
      read_der(operation([@version, @subject, @public_key, @attributes, nil], 1, key.private_to_der, digest))
      self
    end
    def verify(key) = !!@der && operation(@der, 2, key.public_to_der)
    def to_der = @der&.dup || raise(RequestError, "request requires signing")
    def to_pem = "-----BEGIN CERTIFICATE REQUEST-----\n" + [to_der].pack("m48") + "-----END CERTIFICATE REQUEST-----\n"
    alias to_s to_pem

    private

    def operation(input, op, key = nil, digest = nil)
      OpenSSL::X509.__request(input, op, key, digest)
    rescue ArgumentError => error
      raise RequestError, error.message
    end

    def read_der(bytes)
      der, version, subject, key, attrs, algorithm = operation(bytes, 0)
      @der, @version, @subject, @public_key = der.freeze, version, subject.freeze, key.freeze
      @attributes, @algorithm = attrs.each(&:freeze).freeze, algorithm&.freeze
    end
  end
end

module OpenSSL::X509
  class CRLError < OpenSSL::OpenSSLError; end
  class RevokedError < OpenSSL::OpenSSLError; end

  module RevocationExtensions
    def extensions = @extensions.map { |der| Extension.new(der) }
    def extensions=(list)
      @extensions = list.map { |ext| extension_bytes(ext) }.freeze
    end
    def add_extension(ext)
      @extensions = (@extensions + [extension_bytes(ext)]).freeze
      ext
    end

    private

    def extension_bytes(ext)
      raise TypeError, "expected X509 extension" unless Extension === ext
      ext.to_der.freeze
    end
  end

  class Revoked
    include RevocationExtensions
    attr_reader :serial, :time

    def initialize(bytes = nil)
      @extensions = [].freeze
      return unless bytes
      serial, time, list = OpenSSL::X509.__revoked(String.try_convert(bytes) || raise(TypeError))
      @serial = serial[0].unpack1("H*").to_i(16) * (serial[1] ? -1 : 1)
      @time = Time.utc(*time).freeze
      @extensions = list.each(&:freeze).freeze
    rescue ArgumentError => error
      raise RevokedError, error.message
    end

    def serial=(num)
      @serial = Integer.try_convert(num) || raise(TypeError)
    end
    def time=(value)
      @time = Time.at(value.to_i).utc.freeze
    end
    def to_der
      raise RevokedError, "missing serial or date" unless @serial && @time
      OpenSSL::X509.__revoked([OpenSSL::ASN1.Integer(@serial).to_der, @time.to_i, @extensions])
    rescue ArgumentError => error
      raise RevokedError, error.message
    end
  end

  class CRL
    include RevocationExtensions
    attr_reader :version, :last_update, :next_update, :signature_algorithm

    def initialize(source = nil)
      @version = 0
      @issuer = Name.new.to_der.freeze
      @revoked = @extensions = [].freeze
      return unless source
      source = source.read if source.respond_to?(:read)
      source = source.to_der if source.respond_to?(:to_der)
      bytes = source.b
      if bytes.start_with?("-----BEGIN X509 CRL-----")
        bytes = bytes.lines[1...-1].join.unpack1("m")
      end
      read_der(bytes)
    end

    def issuer = Name.new(@issuer)
    def issuer=(name)
      raise TypeError, "expected X509 name" unless Name === name
      @issuer = name.to_der.freeze
    end
    def version=(value)
      @version = Integer.try_convert(value) || raise(TypeError)
    end
    def last_update=(value)
      @last_update = Time.at(value.to_i).utc.freeze
    end
    def next_update=(value)
      @next_update = Time.at(value.to_i).utc.freeze
    end

    def revoked = @revoked.map { |der| Revoked.new(der) }
    def revoked=(list)
      @revoked = list.map { |rev| revoked_bytes(rev) }.freeze
    end
    def add_revoked(rev)
      @revoked = (@revoked + [revoked_bytes(rev)]).freeze
      rev
    end

    def by_serial(value)
      num = Integer.try_convert(value) || raise(TypeError)
      return revoked.find { |rev| rev.serial == num } unless @der
      bytes = operation(to_der, 5, OpenSSL::ASN1.Integer(num).to_der)
      Revoked.new(bytes) if bytes
    end

    def sign(key, digest)
      digest = OpenSSL.__gruby_digest_name(digest) unless digest.nil?
      read_der(operation(fields, 1, key.private_to_der, digest))
      self
    end
    def verify(key) = operation(to_der, 2, key.public_to_der)
    def to_text = operation(to_der, 4)
    def to_der
      raise CRLError, "CRL requires signing" unless @der
      fields == @signed_fields ? @der.dup : operation(fields + [@der], 3)
    end
    def to_pem = "-----BEGIN X509 CRL-----\n" + [to_der].pack("m48") + "-----END X509 CRL-----\n"
    alias to_s to_pem

    private

    def revoked_bytes(rev)
      raise TypeError, "expected revoked certificate" unless Revoked === rev
      rev.to_der.freeze
    end
    def fields = [@version, @issuer, @last_update&.to_i, @next_update&.to_i, @revoked, @extensions]
    def operation(input, op, key = nil, digest = nil)
      OpenSSL::X509.__crl(input, op, key, digest)
    rescue ArgumentError => error
      raise CRLError, error.message
    end
    def read_der(bytes)
      @version, issuer, start, finish, revoked, extensions, @signature_algorithm = operation(bytes, 0)
      @der, @issuer = bytes.freeze, issuer.freeze
      @last_update = Time.utc(*start).freeze
      @next_update = Time.utc(*finish).freeze if finish
      @revoked, @extensions = revoked.each(&:freeze).freeze, extensions.each(&:freeze).freeze
      @signed_fields = fields.freeze
    end
  end
end

class OpenSSL::PKCS12
  class PKCS12Error < OpenSSL::OpenSSLError; end
  KEY_EX = 0x10
  KEY_SIG = 0x80

  attr_reader :key, :certificate, :ca_certs

  def self.create(pass, name, key, cert, ca = nil, key_pbe = nil, cert_pbe = nil,
                  key_iter = nil, mac_iter = nil, keytype = nil)
    raise TypeError unless OpenSSL::PKey::PKey === key && OpenSSL::X509::Certificate === cert
    raise TypeError unless ca.nil? || Array === ca
    chain = ca&.map do |issuer|
      raise TypeError unless OpenSSL::X509::Certificate === issuer
      issuer.to_der
    end
    numbers = [key_iter, mac_iter, keytype].map { |v| v.nil? ? nil : Integer.try_convert(v) || raise(TypeError) }
    der = OpenSSL.__pkcs12(1, nil, [pass, name, key.private_to_der, cert.to_der,
                                   chain, key_pbe, cert_pbe, *numbers])
    allocate.send(:install, der, key, cert, ca)
  end

  def initialize(source = nil, pass = nil)
    return unless source
    source = source.read if source.respond_to?(:read)
    source = source.to_der if source.respond_to?(:to_der)
    der = String.try_convert(source)&.b || raise(TypeError)
    key, cert, chain = OpenSSL.__pkcs12(0, der, [pass])
    install(der, key && OpenSSL::PKey.read(key), cert && OpenSSL::X509::Certificate.new(cert),
            chain.map { |bytes| OpenSSL::X509::Certificate.new(bytes) })
  rescue ArgumentError => error
    raise PKCS12Error, error.message
  end

  def to_der = @der&.dup || raise(PKCS12Error, "empty PKCS12")
  def set_mac(pass, salt = nil, iter = nil, digest = nil)
    raise FrozenError if frozen?
    iter = Integer.try_convert(iter) || raise(TypeError) unless iter.nil?
    digest = OpenSSL.__gruby_digest_name(digest) unless digest.nil?
    @der = OpenSSL.__pkcs12(2, to_der, [pass, salt, iter, digest]).freeze
    nil
  rescue ArgumentError => error
    raise PKCS12Error, error.message
  end

  private

  def install(der, key, cert, ca)
    @der, @key, @certificate, @ca_certs = der.freeze, key, cert, ca
    self
  end
end
