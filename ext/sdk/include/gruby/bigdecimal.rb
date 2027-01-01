require "gruby_bigdecimal"
class BigDecimal
  alias __wasm_cmp <=>
  alias __wasm_mul *
  def <=>(other)
    return __wasm_cmp(other) unless __sdk_decimal_pair?(other)
    BigDecimal.__native_decimal(split, other.split, false)
  end
  def *(other)
    return __wasm_mul(other) unless __sdk_decimal_pair?(other) && BigDecimal.limit.zero?
    product = BigDecimal.__native_decimal(split, other.split, true)
    product ? BigDecimal(product) : __wasm_mul(other)
  end
  %i[< <= > >= ==].each do |op|
    original = instance_method(op)
    remove_method(op)
    define_method(op) do |other|
      if __sdk_decimal_pair?(other)
        BigDecimal.__native_decimal(split, other.split, false).public_send(op, 0)
      else
        original.bind_call(self, other)
      end
    end
  end
  private
  def __sdk_decimal_pair?(other)
    other.instance_of?(BigDecimal) && finite? && other.finite? &&
      n_significant_digits <= 1143 && other.n_significant_digits <= 1143
  end
end

# BigDecimal 4.1.4 evaluates erf(-x) by negating erf(x). Reverse directed
# rounding while evaluating a negative tail, preserving the upstream method.
module BigMath::Erf
  module DirectedTail
    def erf(x, prec)
      if (Integer === x || BigDecimal === x) && x < -8
        mode = BigDecimal.mode(BigDecimal::ROUND_MODE)
        reverse = case mode
                  when BigDecimal::ROUND_CEILING then BigDecimal::ROUND_FLOOR
                  when BigDecimal::ROUND_FLOOR then BigDecimal::ROUND_CEILING
                  end
        if reverse
          return BigDecimal.save_rounding_mode do
            BigDecimal.mode(BigDecimal::ROUND_MODE, reverse)
            -super(-x, prec)
          end
        end
      end
      super
    end
  end
  singleton_class.prepend(DirectedTail)
end
