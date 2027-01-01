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

# On wasm32 the intermediate exp(-x*x) can underflow even though erf(x)
# rounds to a representable number. Leave erfc itself and the VM's
# overflow/underflow traps unchanged.
module BigMath::Erf
  module BoundedTail
    def erf(x, prec)
      prec = BigDecimal::Internal.coerce_validate_prec(prec, :erf)
      x = BigDecimal::Internal.coerce_to_bigdecimal(x, prec, :erf)
      return super(x, prec) unless x.finite? && x.abs >= Integer.sqrt(3 * (prec + 1)) + 1

      # For t = |x|, erfc(t) < exp(-t*t)/(t*sqrt(pi)) < 10^(-prec-1).
      # The result lies strictly between the last midpoint and +/-1.
      # Round a value in the same open interval using BigDecimal, so
      # directed rounding still distinguishes a finite input from infinity.
      unit = BigDecimal(x.negative? ? -1 : 1)
      unit.sub(unit._decimal_shift(-prec - 1), prec)
    end
  end
  singleton_class.prepend(BoundedTail)
end
