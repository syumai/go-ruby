require_relative "../../../openssl"
# Replace the compatibility module before registering native class methods.
OpenSSL.send(:remove_const, :HMAC)
require "gruby_openssl"
require_relative "openssl/hmac"
require_relative "openssl/pkcs5"
require_relative "openssl/buffering"

module OpenSSL
  def self.__gruby_digest_name(hash)
    return hash if String === hash
    klass = Class === hash ? hash : hash.class
    raise TypeError, "expected a digest" unless klass < OpenSSL::Digest
    klass.name.split("::").last
  end
  module KDF
    class << self
      alias __native_pbkdf2_hmac pbkdf2_hmac
      alias __native_hkdf hkdf
      def pbkdf2_hmac(password, hash:, **options)
        __native_pbkdf2_hmac(password, hash: OpenSSL.__gruby_digest_name(hash), **options)
      end
      def hkdf(key, hash:, **options)
        __native_hkdf(key, hash: OpenSSL.__gruby_digest_name(hash), **options)
      end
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
  CIPHERS = %w[aes-128-gcm aes-192-gcm aes-256-gcm aes-128-cbc aes-192-cbc aes-256-cbc aes-128-ctr aes-192-ctr aes-256-ctr].map(&:freeze).freeze
  def self.ciphers = CIPHERS.dup
  def initialize(name)
    @mode = name.downcase
    raise CipherError unless CIPHERS.include?(@mode)
    @size = authenticated? ? 12 : 16
    encrypt
  end
  def key_len = @mode.split("-")[1].to_i / 8
  def authenticated? = @mode.end_with?("-gcm")
  def update(data)
    raise CipherError unless @key&.bytesize == key_len && @iv&.bytesize == @size
    iv, @iv = @iv, nil
    part, tail, tag = OpenSSL::Cipher.__native_crypt(@mode, @decrypt, @key, iv, @auth_data, @auth_tag, data)
    @auth_tag = tag unless @decrypt
    part + tail
  end
end

module OpenSSL::PKey
  # Portable copies of DER data. No host key pointer lives in a Ruby object.
  module EncodedKey
    attr_reader :oid
    def inspect = "#<#{self.class} oid=#{@oid} type_name=#{@type_name}>"
    def private? = !@private_der.nil?
    def public? = !@public_der.nil?
    def private_to_der
      raise PKeyError, "private key unavailable" unless private?
      @private_der.dup
    end
    def public_to_der
      raise PKeyError, "public key unavailable" unless public?
      @public_der.dup
    end
    def to_der = (@traditional || @public_der || private_to_der).dup
    def public_to_pem = pem("PUBLIC KEY", public_to_der)
    def private_to_pem = pem("PRIVATE KEY", private_to_der)
    def to_pem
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
      @type_name, @oid, @public_der, @private_der, @traditional = fields.map { |x| x&.freeze }
      self
    end
  end

  class PKey
    include EncodedKey
  end
  class RSA
    include EncodedKey
    def public_key = OpenSSL::PKey.read(public_to_der)
  end
  class EC
    include EncodedKey
  end
  class DSA < PKey
    def public_key = OpenSSL::PKey.read(public_to_der)
  end
  class DH < PKey; end

  def self.read(source, password = nil)
    source = source.read if source.respond_to?(:read)
    fields = __native_read(source, password)
    klass = {"RSA"=>RSA, "EC"=>EC, "DSA"=>DSA, "DH"=>DH}.fetch(fields.first, PKey)
    klass.allocate.send(:load_der, fields)
  rescue ArgumentError
    raise PKeyError, "could not parse key"
  end
end
