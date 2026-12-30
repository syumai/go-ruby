# The extension is optional on builds without the OpenSSL HPKE API.
if OpenSSL.respond_to?(:__hpke_setup)
  module OpenSSL::HPKE
    class HPKEError < OpenSSL::OpenSSLError; end

    class Suite
      attr_reader :kem_id, :kdf_id, :aead_id
      def initialize(kem, kdf, aead)
        raise TypeError, "already initialized" if @kem_id
        fields = [kem, kdf, aead]
        if fields.all?(Integer)
          raise HPKEError, "invalid suite ID" unless fields.all? { |id| id.between?(0, 65535) }
        else
          fields.map!(&:to_s)
        end
        @kem_id, @kdf_id, @aead_id = OpenSSL.__hpke_setup(0, fields)
        freeze
      rescue ArgumentError => error
        raise HPKEError, error.message
      end
    end

    def self.setup(operation, suite)
      raise HPKEError, "invalid suite specified" unless Suite === suite
      OpenSSL.__hpke_setup(operation, [suite.kem_id, suite.kdf_id, suite.aead_id])
    rescue ArgumentError => error
      raise HPKEError, error.message
    end

    def self.keygen(suite)
      OpenSSL::PKey.send(:from_fields, setup(1, suite))
    end

    class Context
      def initialize_copy(other)
        raise TypeError, "cannot copy HPKE context"
      end

      def export(length, label)
        length = Integer.try_convert(length) || raise(TypeError, "expected integer")
        raise HPKEError, "invalid export length" unless length.between?(0, 65535)
        call(4, length, string(label))
      end

      def close
        call(5) if @token
        @token = nil
      end

      private

      def start(operation, suite)
        raise TypeError, "already initialized" if defined?(@token)
        @token = OpenSSL::HPKE.setup(operation, suite)
      end

      def string(value)
        String.try_convert(value) || raise(TypeError, "expected string")
      end

      def call(operation, *args)
        raise HPKEError, "uninitialized HPKE context" unless @token
        OpenSSL.__hpke(@token, operation, args)
      rescue ArgumentError => error
        raise HPKEError, error.message
      end

      class Sender < Context
        def initialize(suite) = start(2, suite)
        def encap(pub, info) = call(0, string(pub), string(info))
        def seal(aad, message) = call(2, string(aad), string(message))
      end

      class Receiver < Context
        def initialize(suite) = start(3, suite)
        def decap(enc, key, info)
          raise TypeError, "expected a key" unless OpenSSL::PKey::PKey === key
          call(1, string(enc), string(info), key.private_to_der)
        end
        def open(aad, ciphertext) = call(3, string(aad), string(ciphertext))
      end
    end
  end
end
