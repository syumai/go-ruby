# Limited Rack/Roda compatibility using Go crypto. No TLS or certificate API.
require 'json'
require 'digest'
require 'digest/md5'
require 'digest/sha1'
require 'digest/sha2'
module OpenSSL
  class OpenSSLError < StandardError; end
  # Offline clients include this exception in their rescue lists.
  module SSL
    class SSLError < OpenSSLError; end
    # Allow selectors to inspect the transport. Never pass plaintext through
    # a socket presented as a secure connection.
    class SSLSocket
      attr_reader :io
      attr_accessor :sync_close
      def initialize(io, context = nil)
        @io = io.to_io
        @sync_close = false
      end
      alias to_io io
      def connect = raise(SSLError, "TLS unavailable")
      alias accept connect
      def close
        @io.close if @sync_close
      end
    end
  end
  def self.dispatch(op,key,iv,data,aad='', iterations: 0, length: 0)
    req = {op: op, iterations: iterations, length: length, aad: [aad].pack('m0'), key: [key].pack('m0'), iv: [iv].pack('m0'), data: [data].pack('m0')}
    File.binwrite('/.crypto-in', JSON.generate(req))
    File.binread('/.crypto-out')
  ensure
    File.binwrite('/.crypto-in','')
  end
  module Digest
    def self.new(name)
      name = name.to_s.upcase.delete("-")
      raise OpenSSLError unless %w[SHA1 SHA256 SHA384 SHA512].include?(name)
      const_get(name, false).new
    end
    MD5 = ::Digest::MD5
    SHA1 = ::Digest::SHA1
    SHA256 = ::Digest::SHA256
    SHA384 = ::Digest::SHA384
    SHA512 = ::Digest::SHA512
    [MD5,SHA1,SHA256,SHA384,SHA512].each { |klass| klass.include(self) }
  end
  module PKCS5
    def self.pbkdf2_hmac(password, salt, iterations, length, digest)
      name = (digest.is_a?(String) ? digest : digest.class.name.split('::').last).upcase
      OpenSSL.dispatch("pbkdf2-#{name}", password, salt, '', iterations: iterations, length: length)
    end
  end
  module HMAC
    def self.digest(hash, key, data)
      name = (hash.is_a?(String) ? hash : (hash.is_a?(Class) ? hash : hash.class).name).split('::').last.upcase
      OpenSSL.dispatch(name, key, '', data)
    end
    def self.base64digest(*) = [digest(*)].pack("m0")
    def self.hexdigest(*) = digest(*).unpack1('H*')
  end
  class Cipher
    class CipherError < OpenSSLError; end
    def initialize(name)
      @mode = name.downcase
      raise CipherError, 'unsupported cipher' unless %w[aes-256-ctr aes-256-cbc aes-128-gcm aes-256-gcm].include?(@mode)
      @size = authenticated? ? 12 : 16
      encrypt
    end
    def encrypt
      @key = @iv = @auth_tag = nil
      @auth_data = ''.b
      @decrypt = false
      self
    end
    def decrypt
      encrypt
      @decrypt = true
      self
    end
    attr_writer :key, :iv, :auth_data, :auth_tag
    def key_len = @mode == 'aes-128-gcm' ? 16 : 32
    def iv_len = @size
    def authenticated? = @mode.end_with?('-gcm')
    def iv_len=(n)
      raise CipherError unless n == @size
    end
    def random_iv
      @iv = ::Random.urandom(@size)
    end
    def auth_tag(n = 16)
      raise CipherError unless n == 16 && @auth_tag && !@decrypt
      @auth_tag
    end
    def update(bytes)
      raise CipherError unless @key&.bytesize == key_len && @iv&.bytesize == @size
      iv, @iv = @iv, nil
      return OpenSSL.dispatch(@mode, @key, iv, bytes) if @mode == 'aes-256-ctr'
      if @mode == 'aes-256-cbc'
        return OpenSSL.dispatch(@decrypt ? 'cbc-decrypt' : 'cbc-encrypt', @key, iv, bytes)
      end
      if @decrypt
        raise CipherError unless @auth_tag&.bytesize == 16
        OpenSSL.dispatch('gcm-open', @key, iv, bytes.b + @auth_tag.b, @auth_data)
      else
        data = OpenSSL.dispatch('gcm-seal', @key, iv, bytes, @auth_data)
        @auth_tag = data.slice!(-16, 16)
        data
      end
    rescue SystemCallError
      raise CipherError, 'cipher operation failed'
    end
    def final = ''.b
  end
end

# ruby-jwt registers algorithm families at load time. Only symmetric
# signing is available. Reject all attempts to import asymmetric keys.
module OpenSSL
  OPENSSL_VERSION = 'Go crypto compatibility'
  OPENSSL_VERSION_NUMBER = 0
  class HMACError < OpenSSLError; end
  module PKey
    class PKeyError < OpenSSLError; end
    class RSA
      def initialize(*args)
        raise PKeyError, 'RSA is unavailable' unless args.empty?
      end
    end
    class EC
      def initialize(*) = raise(PKeyError, 'EC is unavailable')
    end
  end
end

module OpenSSL
  module Random
    def self.random_bytes(length)
      raise ArgumentError, "negative length" if length < 0
      ::Random.urandom(length) or raise OpenSSLError, "random source unavailable"
    end
  end

  def self.fixed_length_secure_compare(left, right)
    raise ArgumentError, "inputs must be of equal length" unless left.bytesize == right.bytesize
    dispatch("compare", left, "", right) == "\x01"
  end

  def self.secure_compare(left, right)
    left.bytesize == right.bytesize && fixed_length_secure_compare(left, right)
  end

  module KDF
    def self.hkdf(key, salt:, info:, length:, hash:)
      name = (hash.is_a?(String) ? hash : hash.class.name.split('::').last).upcase.delete("-")
      OpenSSL.dispatch("hkdf-#{name}", key, salt, info, length: length)
    end
    def self.pbkdf2_hmac(password, salt:, iterations:, length:, hash:)
      PKCS5.pbkdf2_hmac(password, salt, iterations, length, hash)
    end
  end
end
