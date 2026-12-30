module OpenSSL::ASN1
  class ASN1Error < OpenSSL::OpenSSLError; end
  CLASSES = [nil, :UNIVERSAL, :APPLICATION, :CONTEXT_SPECIFIC, :PRIVATE].freeze
  TAGGING = {nil => nil, EXPLICIT: 5, IMPLICIT: 6}.freeze

  class ASN1Data
    attr_accessor :value, :tag, :tag_class, :indefinite_length

    def initialize(value, tag, tag_class)
      raise ASN1Error, "invalid tag class" unless Symbol === tag_class
      @value, @tag, @tag_class, @indefinite_length = value, tag, tag_class, false
    end

    def to_der
      constructed = Constructive === self || (!(Primitive === self) && Array === @value)
      if constructed
        children = @value.to_a
        if @indefinite_length
          children = children[0...-1] if EndOfContent === children.last
          raise ASN1Error, "unexpected end of content" if children.any?(EndOfContent)
        end
        body = children.map { |item| item.respond_to?(:to_der) ? item.to_der : item }.join.b
      else
        body = primitive_bytes
      end
      raise TypeError, "expected a string" unless String === body
      kind = CLASSES.index(@tag_class) or raise ASN1Error, "invalid tag class"
      tagging = TAGGING.fetch(@tagging) { raise ASN1Error, "invalid tagging method" }
      base = self.class.const_defined?(:DEFAULT_TAG) ? self.class::DEFAULT_TAG : -1
      OpenSSL::ASN1.__encode([nil, @tag, kind, tagging, @indefinite_length, nil, base], constructed, body)
    rescue ArgumentError => error
      raise ASN1Error, error.message
    end

    private

    def primitive_bytes
      case self
      when Boolean then @value ? "\xff".b : "\0".b
      when Null, EndOfContent then "".b
      when Integer, Enumerated
        n = @value.to_int
        bytes = n.bit_length / 8 + 1
        [n.modulo(1 << (bytes * 8)).to_s(16).rjust(2 * bytes, "0")].pack("H*")
      when BitString
        raise ASN1Error, "invalid unused bits" unless (0..7).cover?(@unused_bits)
        @unused_bits.chr.b + @value.b
      when ObjectId then info.last
      when UTCTime, GeneralizedTime
        time = (Time === @value ? @value : Time.at(@value)).getutc
        if UTCTime === self
          raise ASN1Error, "invalid UTC time" unless (1950..2049).cover?(time.year)
          time.strftime("%y%m%d%H%M%SZ")
        else
          raise ASN1Error, "invalid generalized time" unless (0..9999).cover?(time.year)
          time.strftime("%Y%m%d%H%M%SZ")
        end
      else @value
      end
    end
  end

  module Tagged
    attr_accessor :tagging
    def initialize(value, tag = nil, tagging = nil, tag_class = nil)
      tag ||= self.class::DEFAULT_TAG if self.class.const_defined?(:DEFAULT_TAG)
      raise ASN1Error, "must specify tag number" unless tag
      @tagging = tagging
      @unused_bits = 0 if BitString === self
      super(value, tag, tag_class || (tagging ? :CONTEXT_SPECIFIC : :UNIVERSAL))
    end
  end

  class Primitive < ASN1Data
    include Tagged
    undef_method :indefinite_length=
  end

  class Constructive < ASN1Data
    include Tagged
    include Enumerable
    def each(&block) = @value.each(&block)
  end

  UNIVERSAL_TAG_NAME = %w[EOC BOOLEAN INTEGER BIT_STRING OCTET_STRING NULL OBJECT
    OBJECT_DESCRIPTOR EXTERNAL REAL ENUMERATED EMBEDDED_PDV UTF8STRING RELATIVE_OID
    - - SEQUENCE SET NUMERICSTRING PRINTABLESTRING T61STRING VIDEOTEXSTRING
    IA5STRING UTCTIME GENERALIZEDTIME GRAPHICSTRING ISO64STRING GENERALSTRING
    UNIVERSALSTRING CHARACTER_STRING BMPSTRING].freeze
  TYPES = {}
  %w[EndOfContent Boolean Integer BitString OctetString Null ObjectId
    - - - Enumerated - UTF8String - - - Sequence Set NumericString PrintableString
    T61String VideotexString IA5String UTCTime GeneralizedTime GraphicString
    ISO64String GeneralString UniversalString - BMPString].each_with_index do |name, tag|
    label = UNIVERSAL_TAG_NAME.fetch(tag)
    const_set(label, tag) unless label == "-"
    next if name == "-"
    klass = Class.new([16, 17].include?(tag) ? Constructive : Primitive)
    klass.const_set(:DEFAULT_TAG, tag)
    const_set(name, klass)
    TYPES[tag] = klass
    define_singleton_method(name) { |*args| klass.new(*args) }
  end
  TYPES.freeze

  class BitString
    attr_accessor :unused_bits
  end

  class EndOfContent
    def initialize = super("".b)
  end

  class ObjectId
    # Registered names belong to this guest, not libcrypto's global registry.
    NAMES = {}
    def self.register(oid, short, long)
      numeric, existing, _, bytes = OpenSSL::ASN1.__oid(oid)
      raise ASN1Error, "OID already registered" if existing || [numeric, short, long].any? { |key| NAMES.key?(key) }
      row = [numeric, short.dup, long.dup, bytes].each(&:freeze).freeze
      [numeric, short, long].each { |key| NAMES[key] = row }
      true
    rescue ArgumentError => error
      raise ASN1Error, error.message
    end
    def oid = info[0].dup
    def sn = info[1]&.dup
    alias short_name sn
    def ln = info[2]&.dup
    alias long_name ln
    def ==(other) = ObjectId === other && oid == other.oid

    private

    def info
      NAMES[@value] || OpenSSL::ASN1.__oid(@value)
    rescue ArgumentError => error
      raise ASN1Error, error.message
    end
  end

  def self.traverse(input)
    rows, error = __traverse(input.respond_to?(:to_der) ? input.to_der : input)
    rows.each do |row|
      row[5] = CLASSES.fetch(row[5])
      yield row
    end
    raise ASN1Error, error if error
    nil
  end

  def self.decode(input) = decode_rows(input, false).fetch(0)
  def self.decode_all(input) = decode_rows(input, true)

  def self.decode_rows(input, all)
    bytes = input.respond_to?(:to_der) ? input.to_der : input
    stack = []
    __decode(bytes, all).each do |value, tag, kind, _, indefinite, unused|
      constructed = ::Integer === value
      value = stack.pop(value) if constructed
      if kind != 1
        node = ASN1Data.new(value, tag, CLASSES.fetch(kind))
      elsif constructed
        klass = [SEQUENCE, SET].include?(tag) ? TYPES.fetch(tag) : Constructive
        node = klass.new(value, tag)
      else
        case tag
        when INTEGER, ENUMERATED
          data, negative = value
          value = data.unpack1("H*").to_i(16)
          value = -value if negative
        when UTCTIME, GENERALIZEDTIME then value = Time.utc(*value)
        when OBJECT then value = ObjectId::NAMES.dig(value, 1) || value
        end
        klass = TYPES[tag]
        node = if tag == EOC
          EndOfContent.new
        elsif klass
          klass.new(value)
        else
          ASN1Data.new(value, tag, :UNIVERSAL)
        end
        node.unused_bits = unused if tag == BIT_STRING
      end
      node.indefinite_length = true if indefinite
      stack << node
    end
    stack
  rescue ArgumentError => error
    raise ASN1Error, error.message
  end
  private_class_method :decode_rows
end
