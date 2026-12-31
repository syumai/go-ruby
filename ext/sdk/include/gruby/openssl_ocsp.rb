module OpenSSL::OCSP
  class OCSPError < OpenSSL::OpenSSLError; end
  OpenSSL.__ocsp_constants.each { |name, value| const_set(name, value) }

  def self.native(kind, data, op, arg = nil)
    OpenSSL.__ocsp(kind, data, op, arg)
  rescue ArgumentError => error
    raise OCSPError, error.message
  end

  def self.der(value)
    value.respond_to?(:to_der) ? value.to_der : String.try_convert(value) || raise(TypeError)
  end

  def self.digest_name(digest)
    OpenSSL::Digest === digest ? digest.name : digest
  end

  class CertificateId
    def initialize(cert, issuer = nil, digest = nil)
      @der = if issuer
        OpenSSL::OCSP.native(0, nil, 1, [cert.to_der, issuer.to_der, OpenSSL::OCSP.digest_name(digest) || "SHA1"])
      else
        OpenSSL::OCSP.native(0, OpenSSL::OCSP.der(cert), 0)
      end.freeze
    end
    def to_der = @der.dup
    def serial = fields[3].value
    def hash_algorithm = fields[0].value.first.ln
    def issuer_name_hash = OpenSSL::OCSP.native(0, @der, 2)
    def issuer_key_hash = OpenSSL::OCSP.native(0, @der, 3)
    def cmp(other) = OpenSSL::OCSP.native(0, @der, 4, other.to_der)
    def cmp_issuer(other) = OpenSSL::OCSP.native(0, @der, 5, other.to_der)
    private def fields = OpenSSL::ASN1.decode(@der).value
  end

  module Signed
    def sign(cert, key, certs = nil, flags = 0, digest = nil)
      args = [cert.to_der, key.private_to_der, certs&.map(&:to_der), flags || 0, OpenSSL::OCSP.digest_name(digest)]
      replace_der(native(2, args))
      self
    end

    def verify(certs, store, flags = 0)
      cb = store.verify_callback
      settings = store.verification_parameters
      settings[3] ||= Time.now.to_i if cb
      answers = [] if cb
      inputs = [certs.map(&:to_der), store.each_der.to_a, store.each_crl.to_a, settings, flags || 0, answers]
      # The callback can change the receiver or the store. Keep this pass's
      # inputs fixed while libcrypto replays prior callback decisions.
      data = @data
      loop do
        result = OpenSSL::OCSP.native(kind, data, 3, inputs)
        return result unless Array === result
        pending, error, depth, current = result
        raise OCSPError, "too many verification callbacks" if answers.length >= 128
        view = OpenSSL::X509::StoreContext.allocate
        view.error = error
        view.instance_variable_set(:@error_depth, depth)
        view.instance_variable_set(:@current_cert, OpenSSL::X509::Certificate.new(current)) if current
        decision = view.send(:callback_decision, cb, pending.positive?)
        answers << [pending.positive? ? 1 : 0, error, depth, decision]
      end
    end

    private def native(op, arg = nil) = OpenSSL::OCSP.native(kind, @data, op, arg)
  end

  class Request
    include Signed
    def initialize(source = nil)
      replace_der(OpenSSL::OCSP.native(1, source && OpenSSL::OCSP.der(source), 0))
    end
    def to_der = @data.dup
    def add_nonce(value = nil)
      replace_der(native(4, value || OpenSSL::Random.random_bytes(16)))
      self
    end
    def add_certid(id)
      replace_der(native(5, id.to_der))
      self
    end
    def signed? = native(6)
    def check_nonce(basic) = native(7, basic.send(:snapshot))
    private def kind = 1
    private def replace_der(der) = @data = der.freeze
  end

  class BasicResponse
    include Signed
    def initialize(source = nil)
      replace_der(source && OpenSSL::OCSP.native(2, [OpenSSL::OCSP.der(source), []], 0))
    end
    def to_der = native(0)
    def add_nonce(value = nil)
      append(1, (value || OpenSSL::Random.random_bytes(16)).b.freeze)
      self
    end
    def copy_nonce(req) = append(2, req.to_der.freeze)
    def add_status(id, status, reason, revoked, this_update, next_update, extensions)
      now = Time.now.to_i
      times = [revoked, this_update, next_update].map do |time|
        next if time.nil?
        Time === time ? time.to_i : now + Integer(time)
      end
      extra = Array(extensions).map { |ext| ext.to_der.freeze }.freeze
      append(0, [id.to_der.freeze, status, reason || 0, *times, extra].freeze)
      self
    end
    def responses = native(4).map { |der| SingleResponse.new(der) }
    def find_response(id) = responses.find { |single| single.certid.cmp(id) }
    def status
      responses.map do |single|
        [single.certid, single.cert_status, single.revocation_reason || REVOKED_STATUS_NOSTATUS,
         single.revocation_time, single.this_update, single.next_update, single.extensions]
      end
    end
    private def kind = 2
    private def snapshot = @data
    private def replace_der(der) = @data = [der&.freeze, [].freeze].freeze
    private def append(op, value)
      der, actions = @data
      updated = [der, [*actions, [op, value].freeze].freeze].freeze
      result = OpenSSL::OCSP.native(kind, updated, 5)
      @data = updated
      result
    end
  end

  class SingleResponse
    def initialize(source)
      @der = OpenSSL::OCSP.native(3, OpenSSL::OCSP.der(source), 0).freeze
    end
    def to_der = @der.dup
    def certid = CertificateId.new(fields[0])
    def cert_status = fields[1]
    def revocation_reason = fields[2]
    def revocation_time = time_at(3)
    def this_update = time_at(4)
    def next_update = time_at(5)
    def extensions = fields[6].map { |der| OpenSSL::X509::Extension.new(der) }
    def check_validity(skew = 0, max_age = -1)
      OpenSSL::OCSP.native(3, @der, 5, [skew || 0, max_age || -1])
    end
    private def fields = OpenSSL::OCSP.native(3, @der, 4)
    private def time_at(index)
      parts = fields[index]
      Time.utc(*parts) if parts
    end
  end

  class Response
    def self.create(status, basic = nil)
      new(OpenSSL::OCSP.native(4, status, 1, basic&.to_der))
    end
    def initialize(source)
      @der = OpenSSL::OCSP.native(4, OpenSSL::OCSP.der(source), 0).freeze
    end
    def to_der = @der.dup
    def status = OpenSSL::OCSP.native(4, @der, 4)
    def basic
      der = OpenSSL::OCSP.native(4, @der, 5)
      BasicResponse.new(der) if der
    end
  end
end
