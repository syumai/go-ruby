require_relative "../../../openssl"
require "gruby_openssl"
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
  def HMAC.digest(hash, key, data)
    __native_digest(OpenSSL.__gruby_digest_name(hash), key, data)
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
