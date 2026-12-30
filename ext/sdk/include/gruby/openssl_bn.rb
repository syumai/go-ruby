require_relative "bn"

module OpenSSL
  class BNError < OpenSSLError; end

  class BN
    CONSTTIME = 4

    def initialize(value, base = 10)
      @flags = 0
      @number = case value
      when BN, Integer then value.to_i
      when String
        case base
        when 10, 16 then Integer(value, base)
        when 2 then value.empty? ? 0 : value.unpack1("H*").to_i(16)
        when 0
          raise BNError, "invalid MPI" unless value.bytesize >= 4 && value.unpack1("N") == value.bytesize - 4
          data = value.byteslice(4..).b
          negative = !data.empty? && data.getbyte(0) >= 128
          data.setbyte(0, data.getbyte(0) & 127) if negative
          data.unpack1("H*").to_i(16) * (negative ? -1 : 1)
        else raise ArgumentError, "invalid radix"
        end
      else raise ArgumentError, "expected Integer, String or BN"
      end
    end

    def to_i = @number
    alias to_int to_i
    def to_bn = self
    def zero? = @number.zero?
    def one? = @number == 1
    def odd? = @number.odd?
    def negative? = @number.negative?
    def num_bits = @number.abs.bit_length
    def num_bytes = (num_bits + 7) / 8
    def bit_set?(bit) = @number.abs[bit] == 1
    def get_flags(mask) = @flags & mask.to_int
    def set_flags(mask)
      @flags |= mask.to_int & CONSTTIME
      nil
    end

    def to_s(base = 10)
      return @number.to_s if base == 10
      hex = @number.abs.to_s(16).upcase
      hex = "0" + hex if hex.size.odd? && !zero?
      return negative? ? "-" + hex : hex if base == 16
      data = zero? ? "".b : [hex].pack("H*")
      return data if base == 2
      raise ArgumentError, "invalid radix" unless base == 0
      data.prepend("\0") if num_bits > 0 && num_bits % 8 == 0
      data.setbyte(0, data.getbyte(0) | 128) if negative?
      [data.bytesize].pack("N") + data
    end

    def coerce(other)
      case other
      when String then [other, to_s]
      when Integer then [other, to_i]
      when BN then [other, self]
      else raise TypeError, "cannot coerce to BN"
      end
    end

    def cmp(other) = @number <=> BN.convert(other).to_i
    alias <=> cmp
    def ucmp(other) = @number.abs <=> BN.convert(other).to_i.abs
    def ==(other) = (BN === other || Integer === other) && cmp(other).zero?
    def eql?(other) = BN === other && self == other
    def hash = @number.hash

    def self.convert(value)
      return value if BN === value
      raise TypeError, "expected Integer or BN" unless Integer === value
      new(value)
    end

    def self.compute(operation, numbers, bits = 0)
      flags = 0
      hex = numbers.each_with_index.map do |value, i|
        bn = convert(value)
        flags |= 1 << i unless bn.get_flags(CONSTTIME).zero?
        bn.to_s(16)
      end
      bits = Integer.try_convert(bits) or raise TypeError, "expected integer bit count"
      raise BNError, "bit count outside SDK limits" unless (0..16_384).cover?(bits)
      result = OpenSSL.__bn(operation.to_s, hex, bits, flags)
      case result
      when Array then result.map { |n| new(n, 16) }
      when String then new(result, 16)
      else result
      end
    rescue ArgumentError => error
      raise BNError, error.message
    end

    {:+@ => :uplus, :-@ => :uminus, abs: :abs, sqr: :sqr}.each do |name, op|
      define_method(name) { BN.compute(op, [self]) }
    end
    {:+ => :add, :- => :sub, :* => :mul, :/ => :div, :% => :mod, :** => :exp,
     gcd: :gcd, mod_sqr: :mod_sqr, mod_sqrt: :mod_sqrt, mod_inverse: :mod_inverse}.each do |name, op|
      define_method(name) { |other| BN.compute(op, [self, other]) }
    end
    %i[mod_add mod_sub mod_mul mod_exp].each do |op|
      define_method(op) { |b, m| BN.compute(op, [self, b, m]) }
    end
    def <<(bits) = BN.compute(:lshift, [self], bits)
    def >>(bits) = BN.compute(:rshift, [self], bits)
    %i[set_bit clear_bit mask_bits lshift rshift].each do |op|
      define_method("#{op}!") do |bits|
        @number = BN.compute(op, [self], bits).to_i
        self
      end
    end
    def prime?(*args) = BN.compute(:prime, [self])
    alias prime_fasttest? prime?
    def self.rand(bits, top = 0, odd = false)
      raise BNError, "invalid top" unless (-1..1).cover?(top)
      compute(:rand, [(top + 1) * 2 + (odd ? 1 : 0)], bits)
    end
    def self.generate_prime(bits, safe = true, add = nil, rem = nil)
      numbers = [safe == false ? 0 : 1]
      unless add.nil?
        numbers << add
        numbers << rem unless rem.nil?
      end
      compute(:generate_prime, numbers, bits)
    end
    def self.rand_range(range) = compute(:rand_range, [range])
    class << self
      alias pseudo_rand rand
      alias pseudo_rand_range rand_range
    end
  end
end
