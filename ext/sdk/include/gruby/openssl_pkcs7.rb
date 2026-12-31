class OpenSSL::PKCS7
  class PKCS7Error < OpenSSL::OpenSSLError; end
  OpenSSL.__pkcs7_constants.each { |name, value| const_set(name, value) }

  module Identity
    attr_reader :serial
    def issuer = OpenSSL::X509::Name.new(@issuer)
    private def load_identity(issuer, serial)
      @issuer = issuer.freeze
      @serial = serial[0].unpack1("H*").to_i(16) * (serial[1] ? -1 : 1)
    end
  end

  class SignerInfo
    include Identity
    def initialize(cert, key, digest)
      @issuer, @serial = cert.issuer.to_der.freeze, cert.serial
      digest = digest.name if OpenSSL::Digest === digest
      @credentials = [cert.to_der.freeze, key.private_to_der.freeze, digest.to_s.dup.freeze].freeze
    end

    def signed_time
      raise PKCS7Error, "missing signing time" unless @time
      Time.utc(*@time)
    end

    private def load_fields(issuer, serial, time, der)
      load_identity(issuer, serial)
      @time, @der = time&.freeze, der.freeze
      self
    end
  end
  Signer = SignerInfo

  class RecipientInfo
    include Identity
    def initialize(cert)
      @issuer, @serial = cert.issuer.to_der.freeze, cert.serial
      @cert = cert.to_der.freeze
    end
    def enc_key = @enc_key&.dup
    private def load_fields(issuer, serial, key)
      load_identity(issuer, serial)
      @enc_key = key.freeze
      self
    end
  end

  def self.native(op, input, args = nil)
    OpenSSL.__pkcs7(op, input, args)
  rescue ArgumentError => error
    raise PKCS7Error, error.message
  end

  def self.sign(cert, key, data, certs = [], flags = 0)
    bytes = native("sign", data, [cert.to_der, key.private_to_der, Array(certs).map(&:to_der), flags || 0])
    allocate.send(:load_message, bytes, data)
  end

  def self.encrypt(certs, data, cipher = nil, flags = 0)
    raise ArgumentError, "cipher required, implicit RC2-40-CBC is unavailable" unless cipher
    cipher = cipher.name if OpenSSL::Cipher === cipher
    bytes = native("encrypt", data, [certs.map(&:to_der), cipher, flags || 0])
    allocate.send(:load_message, bytes, data)
  end

  def self.read_smime(input)
    der, data = native("read_smime", input)
    allocate.send(:load_message, der, data)
  end

  def self.write_smime(message, data = nil, flags = 0)
    native("write_smime", message.to_der, [data || message.data, flags || 0])
  end

  attr_reader :data, :error_string, :type
  def initialize(input = nil)
    if input
      input = input.to_der if input.respond_to?(:to_der)
      load_message(OpenSSL::PKCS7.native("der", input), nil)
    end
  end

  def type=(value)
    name = value.to_s
    OpenSSL::PKCS7.native("new_type", name)
    @type = name.to_sym
    @der = @data = @error_string = @cipher = nil
    @signers = @recipients = @certs = [].freeze
    value
  end

  def detached? = @der ? native("detached") : false
  alias detached detached?

  def verify(certs, store, data = nil, flags = 0)
    der = to_der
    content = (data || @data)&.dup
    result = OpenSSL::X509::StoreContext.verify_message(Array(certs), store, flags, PKCS7Error) do |inputs|
      OpenSSL::PKCS7.native("verify", der, [content, inputs])
    end
    ok, @data, @error_string = result
    ok
  end

  def decrypt(key, cert = nil, flags = 0)
    native("decrypt", [key.private_to_der, cert&.to_der, flags || 0])
  end

  def certificates
    rows = @der ? native("certificates") : @certs
    rows&.map { |der| OpenSSL::X509::Certificate.new(der) }
  end

  def crls = @der && native("crls")&.map { |der| OpenSSL::X509::CRL.new(der) }

  def signers
    return @signers&.dup || [] unless @der
    native("signers").map { |row| SignerInfo.allocate.send(:load_fields, *row) }
  end

  def recipients
    return @recipients&.dup || [] unless @der
    native("recipients").map { |row| RecipientInfo.allocate.send(:load_fields, *row) }
  end

  def add_certificate(cert)
    raise PKCS7Error, "expected signed message" unless [:signed, :signedAndEnveloped].include?(@type)
    if @der
      @der = native("add_certificate", cert.to_der).freeze
    else
      @certs = [*@certs, cert.to_der.freeze].freeze
    end
    self
  end

  def certificates=(list)
    raise PKCS7Error, "expected unsigned builder" if @der || ![:signed, :signedAndEnveloped].include?(@type)
    @certs = list.map { |cert| cert.to_der.freeze }.freeze
  end

  def add_signer(info)
    raise PKCS7Error, "expected signed message" unless @type == :signed
    raise TypeError unless SignerInfo === info
    if @der
      signed = info.instance_variable_get(:@der) || raise(PKCS7Error, "expected completed signature")
      @der = native("add_signer", signed).freeze
    else
      @signers = [*@signers, info].freeze
    end
    self
  end

  def cipher=(value)
    raise PKCS7Error, "expected enveloped message" unless @type == :enveloped && !@der
    @cipher = OpenSSL::Cipher === value ? value.name : value
  end

  def add_recipient(info)
    raise PKCS7Error, "expected enveloped message" unless @type == :enveloped && !@der
    raise TypeError unless RecipientInfo === info
    @recipients = [*@recipients, info].freeze
    self
  end

  def add_data(bytes)
    raise PKCS7Error, "expected unfinished message" if @der || !@type
    der = if @type == :enveloped
      certs = @recipients.map { |r| r.instance_variable_get(:@cert) || raise(PKCS7Error) }
      OpenSSL::PKCS7.native("encrypt", bytes, [certs, @cipher || raise(PKCS7Error), BINARY])
    else
      signers = @signers.map { |si| si.instance_variable_get(:@credentials) || raise(PKCS7Error) }
      OpenSSL::PKCS7.native("build", nil, [@type.to_s, bytes, signers, @certs])
    end
    load_message(der, nil)
    bytes
  end
  alias data= add_data

  def to_der
    raise PKCS7Error, "uninitialized message" unless @der
    @der.dup
  end
  def to_pem = native("pem")
  alias to_s to_pem
  def to_text
    return native("text") if @der
    raise PKCS7Error, "uninitialized message" unless @type
    OpenSSL::PKCS7.native("empty_text", @type.to_s)
  end

  private
  def native(op, arg = nil) = OpenSSL::PKCS7.native(op, to_der, arg)
  def load_message(der, data)
    @der, @data = der.freeze, data
    @type = native("type")&.to_sym
    @error_string = @certs = @signers = @recipients = @cipher = nil
    self
  end
end
