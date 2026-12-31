module OpenSSL::Netscape
  class SPKIError < OpenSSL::OpenSSLError; end
  class SPKI
    def initialize(source = nil)
      if source
        @der, @public_der, @challenge = native("read", String.try_convert(source) || raise(TypeError)).map(&:freeze)
      else
        @challenge = "".b.freeze
      end
    end

    def public_key
      raise SPKIError, "missing public key" unless @public_der
      OpenSSL::PKey.read(@public_der)
    end
    def public_key=(key)
      update(key.public_to_der.freeze, @challenge)
      key
    end
    def challenge = @challenge.dup
    def challenge=(value)
      bytes = String.try_convert(value) || raise(TypeError)
      update(@public_der, bytes.b.freeze)
      value
    end
    def sign(key, digest)
      raise SPKIError, "missing public key" unless @public_der
      digest = digest.name if OpenSSL::Digest === digest
      @der = native("sign", nil, [@public_der, @challenge, key.private_to_der, digest]).freeze
      self
    end
    def verify(key) = native("verify", to_der, key.public_to_der)
    def to_der
      raise SPKIError, "unsigned request" unless @der
      @der.dup
    end
    def to_pem = native("pem", to_der)
    alias to_s to_pem
    def to_text = native("text", to_der)

    private
    def update(pub, challenge)
      @der = native("update", @der, [pub, challenge]).freeze if @der
      @public_der, @challenge = pub, challenge
    end
    def native(action, data, args = nil)
      OpenSSL.__spki(action, data, args)
    rescue ArgumentError => error
      raise SPKIError, error.message
    end
  end
end
