require_relative "../../../openssl"
# Replace the compatibility module before registering native class methods.
OpenSSL.send(:remove_const, :HMAC)
OpenSSL.send(:remove_const, :Digest)
# Drop only the fallback methods that the native profile replaces.
OpenSSL.singleton_class.remove_method(:fixed_length_secure_compare)
OpenSSL::Random.singleton_class.remove_method(:random_bytes)
OpenSSL::KDF.singleton_class.remove_method(:hkdf, :pbkdf2_hmac)
OpenSSL::PKCS5.singleton_class.remove_method(:pbkdf2_hmac)
require "gruby_openssl"
require_relative "openssl/version"
class OpenSSL::OpenSSLError
  attr_reader :errors
end
class OpenSSL::Digest < ::Digest::Class
  class DigestError < OpenSSL::OpenSSLError; end
  attr_reader :name, :digest_length, :block_length
  def self.digests = OpenSSL.__digests

  def initialize(name, data = nil)
    @algorithm = name.dup.freeze
    @name, @digest_length, @block_length = OpenSSL.__digest(@algorithm, nil, nil)
    reset
    update(data) unless data.nil?
  rescue ArgumentError => error
    raise DigestError, error.message
  end

  def initialize_copy(other)
    super
    @input = @input.dup
  end

  def reset
    @input = +"".b
    @offset = 0
    self
  end

  def update(data)
    raise DigestError, "cannot update after squeeze" if @offset > 0
    @input << (String.try_convert(data) || raise(TypeError, "expected string")).b
    self
  end
  alias << update

  def squeeze(length)
    length = Integer.try_convert(length) || raise(TypeError, "expected integer")
    raise ArgumentError, "invalid length" if length < 0
    bytes = OpenSSL.__digest(@algorithm, @input, @offset + length)
    @offset += length
    bytes.byteslice(@offset - length, length)
  rescue ArgumentError => error
    raise DigestError, error.message
  end

  private
  def finish
    OpenSSL.__digest(@algorithm, @input, nil)
  rescue ArgumentError => error
    raise DigestError, error.message
  end
end
require_relative "openssl/digest"
require_relative "openssl/hmac"
require_relative "openssl/pkcs5"
require_relative "openssl/buffering"

module OpenSSL
  remove_const(:OPENSSL_VERSION)
  remove_const(:OPENSSL_VERSION_NUMBER)
  OPENSSL_VERSION, OPENSSL_LIBRARY_VERSION, OPENSSL_VERSION_NUMBER = __versions.each(&:freeze)

  def self.__gruby_digest_name(hash)
    return hash.dup if String === hash
    return hash.name if OpenSSL::Digest === hash
    converted = String.try_convert(hash)
    return converted if converted
    klass = hash
    raise TypeError, "expected a digest" unless Class === klass && klass < OpenSSL::Digest
    klass.name.split("::").last
  end
  module KDF
    class KDFError < OpenSSL::OpenSSLError; end
    class << self
      alias __native_pbkdf2_hmac pbkdf2_hmac
      alias __native_hkdf hkdf
      def pbkdf2_hmac(password, hash:, salt:, iterations:, length:)
        __native_pbkdf2_hmac(bytes(password), hash: OpenSSL.__gruby_digest_name(hash),
          salt: bytes(salt), iterations: number(iterations), length: number(length))
      rescue ArgumentError => error
        raise KDFError, error.message
      end
      def hkdf(key, hash:, salt:, info:, length:)
        __native_hkdf(bytes(key), hash: OpenSSL.__gruby_digest_name(hash),
          salt: bytes(salt), info: bytes(info), length: number(length))
      rescue ArgumentError => error
        raise KDFError, error.message
      end
      if method_defined?(:__native_scrypt)
        def scrypt(password, salt:, r:, p:, length:, **options)
          raise ArgumentError, "expected N" unless options.keys == [:N]
          __native_scrypt(bytes(password), salt: bytes(salt), N: number(options[:N]),
            r: number(r), p: number(p), length: number(length))
        rescue ArgumentError => error
          raise KDFError, error.message
        end
      end
      private
      def bytes(value) = String.try_convert(value) || raise(TypeError, "expected string")
      def number(value) = Integer.try_convert(value) || raise(TypeError, "expected integer")
    end
  end
  # Keep the incremental input in guest memory. The upstream C HMAC
  # lifecycle runs atomically on digest, including for duplicated contexts.
  class HMAC
    def initialize(key, hash)
      raise TypeError, "already initialized" if @key
      @hash = OpenSSL.__gruby_digest_name(hash).dup.freeze
      @key = String.try_convert(key)&.b&.freeze or raise TypeError, "expected key bytes"
      reset
    end
    def reset
      raise RuntimeError, "not initialized" unless @key
      @input = +"".b
      self
    end
    def initialize_copy(other)
      super
      @input = @input.dup
    end
    def update(data)
      bytes = String.try_convert(data) or raise TypeError, "expected input bytes"
      @input << bytes.b
      self
    end
    alias << update
    def digest = HMAC.__native_digest(@hash, @key, @input)
    def hexdigest = digest.unpack1("H*")
    alias inspect hexdigest
    alias to_s hexdigest
  end
end

class OpenSSL::Cipher
  class AuthTagError < CipherError; end unless const_defined?(:AuthTagError, false)
  CIPHERS = %w[gcm ccm ocb cbc ctr ecb cfb ofb gcm-siv wrap-pad].flat_map do |mode|
    [128, 192, 256].map { |bits| "aes-#{bits}-#{mode}".freeze }
  end.select { |name| __available(name) }.freeze
  ALIASES = [128, 192, 256].each_with_object({}) do |bits, aliases|
    aliases["aes#{bits}"] = "aes-#{bits}-cbc".freeze
    aliases["id-aes#{bits}-wrap-pad"] = "aes-#{bits}-wrap-pad".freeze
  end.select { |_, name| CIPHERS.include?(name) }.freeze
  def self.ciphers = CIPHERS + ALIASES.keys
  remove_method :auth_tag, :key_len, :authenticated?, :encrypt, :decrypt, :key=, :iv=,
                :auth_data=, :auth_tag=, :iv_len=, :final, :update, :random_iv
  module NativeInitialization
    def initialize(name)
      raise TypeError, "already initialized" if @mode
      normalized = name.downcase
      @mode = ALIASES.fetch(normalized, normalized).freeze
      raise CipherError unless CIPHERS.include?(@mode)
      @size = case @mode
      when /-ecb$/ then 0
      when /-ccm$/ then 7
      when /-wrap-pad$/ then 4
      else authenticated? ? 12 : 16
      end
      encrypt
    end
  end
  prepend NativeInitialization
  def name = @mode.upcase
  def key_len = @mode.split("-")[1].to_i / 8
  def authenticated? = @mode.end_with?("-gcm", "-gcm-siv", "-ccm", "-ocb")
  def encrypt
    @decrypt = false
    @key = @iv = @auth_tag = @derivation = nil
    @tag_length = 16
    @auth_data = "".b
    reset
  end
  def decrypt
    encrypt
    @decrypt = true
    self
  end
  def reset
    @tail = @auth_error = @ccm_length = nil
    @used = false
    self
  end
  def key=(bytes)
    raise ArgumentError, "key must be #{key_len} bytes" unless bytes.bytesize == key_len
    @derivation = nil
    @key = bytes.b
  end
  def iv=(bytes)
    raise ArgumentError, "iv must be #{iv_len} bytes" unless bytes.bytesize == iv_len
    @derivation = nil
    @iv = bytes.b
  end
  def auth_data=(data)
    raise CipherError, "cipher does not support AEAD" unless authenticated?
    @auth_data = data.b
  end
  def auth_tag=(value)
    raise CipherError, "cipher does not support AEAD" unless authenticated?
    bytes = String.try_convert(value) || raise(TypeError, "expected a string")
    # The native call is deferred until update. Snapshot the tag now, as
    # OpenSSL does when it receives it, even if the caller reuses its buffer.
    @auth_tag = bytes.b
    bytes
  end
  def auth_tag_len=(value)
    raise CipherError, "unsupported tag length setting" unless @mode.end_with?("-ccm", "-ocb") && !@used
    n = Integer.try_convert(value) || raise(TypeError, "expected length")
    valid = @mode.end_with?("-ccm") ? n.even? && (4..16).cover?(n) : (1..16).cover?(n)
    raise CipherError, "invalid tag length" unless valid
    @tag_length = n
    value
  end
  def ccm_data_len=(value)
    raise CipherError, "expected CCM cipher" unless @mode.end_with?("-ccm") && !@used
    n = Integer.try_convert(value) || raise(TypeError, "expected length")
    raise CipherError, "invalid CCM data length" unless (0..2_147_483_647).cover?(n)
    @ccm_length = n
    value
  end
  def auth_tag(length = nil)
    raise CipherError unless @auth_tag && !@decrypt && @used
    unless length.nil?
      n = Integer.try_convert(length) || raise(TypeError, "expected length")
      raise CipherError unless n == @auth_tag.bytesize
    end
    @auth_tag.dup
  end
  def iv_len=(length)
    length = Integer.try_convert(length) || raise(TypeError, "expected length")
    raise CipherError, "invalid IV length" unless authenticated? && (1..128).cover?(length)
    raise CipherError, "invalid CCM IV length" if @mode.end_with?("-ccm") && !(7..13).cover?(length)
    raise CipherError, "invalid OCB IV length" if @mode.end_with?("-ocb") && length > 15
    @size = length
  end
  def padding=(value)
    @padding = Integer.try_convert(value) || raise(TypeError, "expected padding flag")
  end
  def pkcs5_keyivgen(password, salt = nil, iterations = 2048, digest = nil)
    raise CipherError if authenticated?
    raise CipherError, "invalid salt" if salt && salt.bytesize != 8
    raise ArgumentError, "invalid iterations" unless (1..10_000_000).cover?(iterations)
    @derivation = [password.b, salt&.b, iterations, digest && OpenSSL.__gruby_digest_name(digest)]
    @key = @iv = nil
  end
  def final
    raise RuntimeError, "cipher uninitialized" unless @mode
    raise @auth_error if @auth_error
    tail, @tail = @tail, nil
    tail || "".b
  end
  def update(data, buffer = nil)
    raise CipherError if @used
    valid_iv = @size.zero? || @iv&.bytesize == @size || (@iv.nil? && @mode.end_with?("-wrap-pad"))
    raise CipherError unless @derivation || (@key&.bytesize == key_len && valid_iv)
    raise FrozenError if buffer&.frozen?
    args = [@mode, @decrypt, @derivation || @key, @iv, @auth_data, @auth_tag, data, @padding]
    if @mode.end_with?("-ccm", "-ocb")
      if @mode.end_with?("-ccm") && @ccm_length != data.bytesize
        raise CipherError, "CCM data length does not match input"
      end
      args.push(@tag_length, @ccm_length)
    end
    part, @tail, tag = OpenSSL::Cipher.__native_crypt(*args)
    @used = true
    @auth_tag = tag unless @decrypt
    buffer ? buffer.replace(part) : part
  rescue AuthTagError => error
    # Upstream reports authentication failures at final. Withhold all
    # plaintext and leave no stale data in a caller-provided buffer.
    @used = true
    @auth_error = error
    buffer ? buffer.clear : "".b
  end
end

require_relative "openssl/cipher"

module OpenSSL::PKey
  # Portable copies of DER data. No host key pointer lives in a Ruby object.
  module EncodedKey
    def raw_public_key
      OpenSSL::PKey.__raw_key(nil, public_to_der, 2)
    rescue ArgumentError => error
      raise PKeyError, error.message
    end
    def raw_private_key
      return @mac_key.dup if @mac_key
      OpenSSL::PKey.__raw_key(nil, private_to_der, 3)
    rescue ArgumentError => error
      raise PKeyError, error.message
    end
    def encapsulate = operate(7, nil, "".b, nil, nil)
    def decapsulate(ciphertext)
      bytes = String.try_convert(ciphertext) || raise(TypeError, "expected ciphertext")
      operate(8, nil, bytes, nil, nil)
    end
    def compare?(other)
      raise TypeError, "expected PKey" unless OpenSSL::PKey::PKey === other
      OpenSSL::PKey.__compare(public_to_der, other.public_to_der)
    rescue ArgumentError => error
      raise PKeyError, error.message
    end
    def get_param(name)
      name = String.try_convert(name) || raise(TypeError, "expected parameter name")
      if @parameters_der && !public? && !private?
        value = OpenSSL::PKey.__param(@parameters_der, @type_name, name)
      else
        value = OpenSSL::PKey.__param(@private_der || public_to_der, private?, name)
      end
      Array === value ? OpenSSL::BN.new(value.first, 2) : value
    rescue ArgumentError => error
      raise PKeyError, error.message
    end
    attr_reader :oid
    def inspect = "#<#{self.class} oid=#{@oid} type_name=#{@type_name}>"
    def private? = !@private_der.nil?
    def public? = !@public_der.nil?
    def sign(digest, data, options = nil) = operate(0, digest, data, nil, options)
    def verify(digest, signature, data, options = nil) = operate(1, digest, data, signature, options)
    def sign_raw(digest, data, options = nil) = operate(2, digest, data, nil, options)
    def verify_raw(digest, signature, data, options = nil) = operate(3, digest, data, signature, options)
    def verify_recover(digest, signature, options = nil) = operate(4, digest, signature, nil, options)
    def encrypt(data, options = nil) = operate(5, nil, data, nil, options)
    def decrypt(data, options = nil) = operate(6, nil, data, nil, options)

    private def operate(op, digest, data, signature, options)
      raise TypeError, "expected Hash" unless options.nil? || Hash === options
      if op == 1 || op == 3
        raise TypeError, "expected signature bytes" unless String === signature
      end
      digest = OpenSSL.__gruby_digest_name(digest) unless digest.nil?
      if @mac_key
        raise PKeyError, "unsupported HMAC operation" unless op.zero? && (!options || options.empty?)
        return OpenSSL::PKey.__operate(@mac_key, 9, [digest, data, nil], [])
      end
      der = [0, 2, 6, 8].include?(op) ? private_to_der : public_to_der
      if op <= 1 && !options
        return OpenSSL::PKey.__signature(der, digest, data, signature)
      end
      controls = options ? options.flat_map { |name, value| [name.to_s, value.to_s] } : []
      OpenSSL::PKey.__operate(der, op, [digest, data, signature], controls)
    rescue ArgumentError => error
      raise PKeyError, error.message
    end
    def derive(peer)
      raise TypeError, "expected PKey" unless PKey === peer
      OpenSSL::PKey.__derive(private_to_der, peer.public_to_der)
    rescue ArgumentError => error
      raise PKeyError, error.message
    end
    def to_text = OpenSSL::PKey.__export(@private_der || public_to_der, 3, nil, nil)
    private def encrypted_key(format, cipher, password = nil)
      raise PKeyError, "private key unavailable" unless private?
      cipher = cipher.name if OpenSSL::Cipher === cipher
      raise PKeyError, "cipher required" unless String === cipher
      password = yield(true) if password.nil? && block_given?
      raise PKeyError, "password required" unless String === password
      OpenSSL::PKey.__export(@private_der, format, cipher, password)
    rescue ArgumentError => error
      raise PKeyError, error.message
    end
    def private_to_der(*args, &block)
      raise PKeyError, "private key unavailable" unless private?
      return encrypted_key(1, *args, &block) unless args.empty?
      @private_der.dup
    end
    def public_to_der
      raise PKeyError, "public key unavailable" unless public?
      @public_der.dup
    end
    def to_der = (@traditional || @public_der || private_to_der).dup
    def public_to_pem = pem("PUBLIC KEY", public_to_der)
    def private_to_pem(*args, &block)
      return encrypted_key(0, *args, &block) unless args.empty?
      pem("PRIVATE KEY", private_to_der)
    end
    def to_pem(*args, &block)
      unless args.empty?
        traditional = @traditional && %w[RSA EC DSA].include?(@type_name)
        return encrypted_key(traditional ? 2 : 0, *args, &block)
      end
      return public_to_pem unless private?
      return private_to_pem unless @traditional && %w[RSA EC DSA].include?(@type_name)
      pem("#{@type_name} PRIVATE KEY", @traditional)
    end
    alias export to_pem
    alias to_s to_pem

    private
    def pem(label, bytes)
      "-----BEGIN #{label}-----\n" + [bytes].pack("m48") + "-----END #{label}-----\n"
    end
    def load_der(fields)
      @type_name, @oid, @public_der, @private_der, @traditional, @parameters_der, @mac_key = fields.map { |x| x&.freeze }
      self
    end
  end

  class PKey
    include EncodedKey
  end
  remove_const(:RSA)
  remove_const(:EC)
  class RSA < PKey
    def sign_pss(digest, data, salt_length:, mgf1_hash:)
      sign(digest, data, rsa_padding_mode: "pss", rsa_pss_saltlen: salt_length, rsa_mgf1_md: mgf1_hash)
    end
    def verify_pss(digest, signature, data, salt_length:, mgf1_hash:)
      verify(digest, signature, data, rsa_padding_mode: "pss", rsa_pss_saltlen: salt_length, rsa_mgf1_md: mgf1_hash)
    end

    PARAMETERS = {"n"=>"n", "e"=>"e", "d"=>"d", "p"=>"rsa-factor1", "q"=>"rsa-factor2",
                  "dmp1"=>"rsa-exponent1", "dmq1"=>"rsa-exponent2", "iqmp"=>"rsa-coefficient1"}.freeze
    PARAMETERS.each do |name, parameter|
      define_method(name) { get_param(parameter) if private? || name == "n" || name == "e" }
    end
  end
  class EC < PKey; end
  class DSA < PKey
    def p = get_param("p")
    def q = get_param("q")
    def g = get_param("g")
    def pub_key = get_param("pub")
    def priv_key = private? ? get_param("priv") : nil
  end
  class DH < PKey
    def p = get_param("p")
    def g = get_param("g")
    def q = get_param("q")
    def pub_key = public? ? get_param("pub") : nil
    def priv_key = private? ? get_param("priv") : nil
    def to_der = @parameters_der.dup
    def params_ok? = OpenSSL::PKey.__dh_params(@parameters_der, true)
    def export = OpenSSL::PKey.__dh_params(@parameters_der, false)
    alias to_pem export
    alias to_s export
  end

  module KeyConstructor
    def new(source, password = nil, &block)
      if self == DH
        source = source.to_der if source.respond_to?(:to_der)
        if String === source && source.getbyte(0) == 0x30
          # As in DH.new, probe DH parameter DER before generic key decoding.
          begin
            source = OpenSSL::PKey.__dh_params(source, false)
          rescue ArgumentError
            # Other DER encodings still go through the generic decoder.
          end
        end
      end
      if self == RSA && String === source && source.getbyte(0) == 0x30
        fields = OpenSSL::PKey.__rsa_public(source)
        return allocate.send(:load_der, fields) if fields
      end
      key = OpenSSL::PKey.read(source, password, &block)
      raise PKeyError, "unexpected key type" unless self === key
      key
    end
  end
  [RSA, EC, DSA, DH].each { |klass| klass.extend(KeyConstructor) }

  def self.read(source, password = nil)
    source = source.read if source.respond_to?(:read)
    source = source.to_der if source.respond_to?(:to_der)
    fields = __native_read(source, password)
    if fields.nil? && password.nil? && block_given?
      supplied = yield(false)
      fields = __native_read(source, supplied) if String === supplied
    end
    raise PKeyError, "password required" unless fields
    from_fields(fields)
  rescue ArgumentError
    raise PKeyError, "could not parse key"
  end

  def self.new_raw_public_key(type, bytes)
    from_fields(__raw_key(type, bytes, 0))
  rescue ArgumentError => error
    raise PKeyError, error.message
  end

  def self.new_raw_private_key(type, bytes)
    from_fields(__raw_key(type, bytes, 1))
  rescue ArgumentError => error
    raise PKeyError, error.message
  end

  def self.generate_parameters(kind, options = {}, &progress)
    raise PKeyError, "expected key algorithm" unless String === kind
    name = kind.upcase
    settings = options.transform_keys(&:to_s)
    case name
    when "EC"
      first = settings.delete("ec_paramgen_curve")
      raise PKeyError, "expected named curve" unless String === first
      second = nil
    when "DSA"
      first = Integer(settings.delete("dsa_paramgen_bits") || 2048)
      second = Integer(settings.delete("dsa_paramgen_q_bits") || (first >= 2048 ? 256 : 160))
    when "DH"
      if settings.key?("group")
        first = String.try_convert(settings.delete("group")) || raise(PKeyError, "expected DH group")
        second = nil
      else
        first = Integer(settings.delete("dh_paramgen_prime_len") || 2048)
        second = Integer(settings.delete("dh_paramgen_generator") || 2)
      end
    else
      raise PKeyError, "unsupported parameter generation"
    end
    raise PKeyError, "unsupported parameter options" unless settings.empty?
    der = if progress
      __parameters_progress(name, first, second) do |*info|
        progress.call(*info)
        nil
      end
    else
      __parameters(name, first, second)
    end
    return EC.new(EC::Group.new(der)) if name == "EC"
    from_fields([name, nil, nil, nil, nil, der])
  rescue ArgumentError => error
    raise PKeyError, error.message
  end

  def self.generate_key(kind, options = {}, &progress)
    options = options.transform_keys(&:to_s)
    if PKey === kind
      raise PKeyError, "unsupported key options" unless options.empty?
      return EC.generate(kind.group) if EC === kind
      der = kind.instance_variable_get(:@parameters_der)
      raise PKeyError, "unsupported parameters" unless der && (DH === kind || DSA === kind)
      return from_fields(__from_params(DH === kind ? "DH" : "DSA", der))
    end
    raise PKeyError, "expected key algorithm" unless String === kind
    if kind.upcase == "HMAC"
      raise PKeyError, "expected an HMAC key" unless options.keys == ["key"] && String === options["key"]
      return new_raw_private_key("HMAC", options["key"])
    end
    if kind.upcase == "RSA"
      raise PKeyError, "unsupported key options" unless (options.keys - %w[rsa_keygen_bits rsa_keygen_pubexp]).empty?
      bits = Integer(options.fetch("rsa_keygen_bits", 2048))
      exponent = Integer(options.fetch("rsa_keygen_pubexp", 65537))
      if progress
        fields = __generate_progress(bits, exponent) do |*info|
          progress.call(*info)
          nil
        end
        return from_fields(fields)
      end
      return from_fields(__generate("RSA", [bits, exponent]))
    end
    allowed = kind.upcase == "EC" ? ["ec_paramgen_curve"] : []
    raise PKeyError, "unsupported key options" unless (options.keys - allowed).empty?
    option = options["ec_paramgen_curve"]
    raise PKeyError, "expected named curve" if kind.upcase == "EC" && !(String === option)
    from_fields(__generate(kind.upcase, option&.dup))
  rescue ArgumentError
    raise PKeyError, "could not generate key"
  end

  def self.from_fields(fields)
    klass = {"RSA"=>RSA, "EC"=>EC, "DSA"=>DSA, "DH"=>DH}.fetch(fields.first, PKey)
    klass.allocate.send(:load_der, fields)
  end
  private_class_method :from_fields
end

require_relative "openssl/gruby_bn"
require_relative "openssl/gruby_ec"
require_relative "openssl/pkey"
require_relative "openssl/gruby_asn1"
require_relative "openssl/gruby_config"
require_relative "openssl/gruby_x509"
require_relative "openssl/gruby_tls"
require_relative "openssl/gruby_hpke"
require_relative "openssl/gruby_ocsp"
require_relative "openssl/gruby_pkcs7"
require_relative "openssl/gruby_spki"
