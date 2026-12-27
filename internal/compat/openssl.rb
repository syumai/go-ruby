# Limited Rack/Roda compatibility using Go crypto. No TLS or certificate API.
require 'json'
require 'digest'
require 'digest/sha1'
require 'digest/sha2'
module OpenSSL
  class OpenSSLError < StandardError; end
  def self.dispatch(op,key,iv,data)
    req = {op: op, key: [key].pack('m0'), iv: [iv].pack('m0'), data: [data].pack('m0')}
    File.binwrite('/.crypto-in', JSON.generate(req))
    File.binread('/.crypto-out')
  ensure
    File.binwrite('/.crypto-in','')
  end
  module Digest
    SHA1 = ::Digest::SHA1
    SHA256 = ::Digest::SHA256
    SHA384 = ::Digest::SHA384
    SHA512 = ::Digest::SHA512
  end
  module HMAC
    def self.digest(hash, key, data)
      name = (hash.is_a?(String) ? hash : (hash.is_a?(Class) ? hash : hash.class).name).split('::').last.upcase
      OpenSSL.dispatch(name, key, '', data)
    end
    def self.hexdigest(*) = digest(*).unpack1('H*')
  end
  class Cipher
    class CipherError < OpenSSLError; end
    def initialize(name)
      raise CipherError, 'unsupported cipher' unless name.downcase == 'aes-256-ctr'
    end
    def encrypt
      @key = @iv = nil
      self
    end
    alias decrypt encrypt
    attr_writer :key, :iv
    def random_iv
      @iv = Random.urandom(16)
    end
    def update(bytes)
      raise CipherError, 'expected a fresh key and IV' unless @key&.bytesize == 32 && @iv&.bytesize == 16
      result = OpenSSL.dispatch('aes-256-ctr',@key,@iv,bytes)
      @iv = nil
      result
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
