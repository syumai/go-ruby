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
    BigDecimal(BigDecimal.__native_decimal(split, other.split, true))
  end
  private
  def __sdk_decimal_pair?(other)
    other.instance_of?(BigDecimal) && finite? && other.finite? &&
      exponent.abs <= 1_000_000 && other.exponent.abs <= 1_000_000 &&
      n_significant_digits <= 1143 && other.n_significant_digits <= 1143
  end
end
