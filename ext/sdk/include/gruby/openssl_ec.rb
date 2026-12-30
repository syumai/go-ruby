class OpenSSL::PKey::EC
  NAMED_CURVE = 1

  class Group
    class Error < OpenSSL::OpenSSLError; end
    attr_reader :curve_name, :point_conversion_form, :parameters
    attr_accessor :asn1_flag

    def initialize(*args)
      unless [1, 4].include?(args.size)
        raise ArgumentError, "wrong number of arguments (given #{args.size}, expected 1 or 4)"
      end
      if args.size == 4
        type, *numbers = args
        raise ArgumentError, "expected :GFp" unless type == :GFp
        @parameters = numbers.map { |n| Group.number(n) }.freeze
        @curve_name = nil
        @asn1_flag = 0
        @point_conversion_form = :uncompressed
        field(4)
        return
      end
      source = args.first
      if Group === source
        @parameters = source.parameters
        @curve_name = source.curve_name
        @asn1_flag = source.asn1_flag
        @point_conversion_form = source.point_conversion_form
      else
        name = String.try_convert(source) || raise(TypeError, "expected curve name or DER")
        @curve_name = OpenSSL::PKey.__ec_field(name, 0, true).freeze
        @parameters = @curve_name
        @asn1_flag = NAMED_CURVE
        @point_conversion_form = :uncompressed
      end
    rescue ArgumentError => error
      raise if args.size != 1
      raise Error, error.message
    end

    def self.number(n)
      raise TypeError, "expected Integer or BN" unless Integer === n || OpenSSL::BN === n
      raise ArgumentError, "invalid EC parameter" if n.negative? || n.to_i.bit_length > 640
      n.zero? ? "\0".b.freeze : n.to_bn.to_s(2).freeze
    end

    def set_generator(point, order, cofactor)
      raise TypeError, "expected EC point" unless Point === point
      raise Error, "expected a prime-field group" unless Array === parameters
      candidate = [*parameters.first(3), point.to_octet_string(:uncompressed).freeze,
                   Group.number(order), Group.number(cofactor)].freeze
      OpenSSL::PKey.__ec_field(candidate, 4, false)
      @parameters = candidate
      self
    rescue ArgumentError => error
      raise Error, error.message
    end

    def point_conversion_form=(value)
      raise ArgumentError, "unsupported point form" unless Point::FORMS.key?(value)
      @point_conversion_form = value
    end
    def ==(other) = Group === other && parameters == other.parameters
    def to_der = field(1)
    def to_pem = field(2)
    def seed = field(3)
    def degree = field(4)
    def order = OpenSSL::BN.new(field(5), 2)
    def cofactor = OpenSSL::BN.new(field(6), 2)
    def generator = Point.new(self, OpenSSL::PKey.__ec_point(parameters, nil, 4, false))

    private def field(operation)
      OpenSSL::PKey.__ec_field(parameters, operation, (asn1_flag & NAMED_CURVE) != 0)
    rescue ArgumentError => error
      raise Error, error.message
    end
  end

  class Point
    class Error < OpenSSL::OpenSSLError; end
    FORMS = {compressed: 2, uncompressed: 4, hybrid: 6}.freeze
    attr_reader :group
    def initialize(group, bytes = nil)
      if Point === group
        bytes = group.to_octet_string(:uncompressed)
        group = group.group
      end
      raise TypeError, "expected EC group" unless Group === group
      @group = group
      bytes = bytes.to_s(2) if OpenSSL::BN === bytes
      bytes = "\0".b if bytes.nil?
      raise TypeError, "expected octets or BN" unless String === bytes
      @octets = OpenSSL::PKey.__ec_point(group.parameters, bytes, 4, false).freeze
    rescue ArgumentError => error
      raise Error, error.message
    end

    def ==(other)
      Point === other && group == other.group && @octets == other.to_octet_string(:uncompressed)
    end
    def to_octet_string(form)
      format = FORMS.fetch(form) { raise ArgumentError, "unsupported point form" }
      OpenSSL::PKey.__ec_point(group.parameters, @octets, format, false)
    end
    def infinity? = operation(0)
    def on_curve? = operation(1)
    def set_to_infinity!
      @octets = operation(2).freeze
      self
    end
    def add(other)
      raise TypeError, "expected EC point" unless Point === other
      Point.new(group, operation(3, other.to_octet_string(:uncompressed)))
    end
    def mul(scalar, generator_scalar = nil)
      raise NotImplementedError, "arrays not supported" if Array === scalar
      second = Group.number(generator_scalar) unless generator_scalar.nil?
      Point.new(group, operation(4, Group.number(scalar), second))
    end
    private def operation(code, *args)
      OpenSSL::PKey.__ec_operation(group.parameters, @octets, code, args)
    rescue ArgumentError => error
      raise Error, error.message
    end
    def invert!
      @octets = OpenSSL::PKey.__ec_point(group.parameters, @octets, 4, true).freeze
      self
    end
  end

  def self.builtin_curves = OpenSSL::PKey.__ec_curves
  def self.generate(curve)
    name = Group === curve ? curve.curve_name : curve
    OpenSSL::PKey.generate_key("EC", "ec_paramgen_curve" => name)
  end

  def self.new(source, password = nil, &block)
    if Group === source || (String === source && source.bytesize <= 128 && source.b.match?(/\A[A-Za-z0-9_.-]+\z/))
      group = Group.new(source)
      return allocate.tap { |obj| obj.instance_variable_set(:@group, group) }
    end
    super
  rescue Group::Error => error
    raise OpenSSL::PKey::PKeyError, error.message
  end

  def group = @group ? @group.dup : Group.new(get_param("group"))
  def public_key = public? ? Point.new(group, get_param("pub")) : nil
  def private_key = private? ? get_param("priv") : nil
  def check_key
    OpenSSL::PKey.__ec_check(@private_der || public_to_der, private?)
  rescue ArgumentError => error
    raise OpenSSL::PKey::PKeyError, error.message
  end
end
