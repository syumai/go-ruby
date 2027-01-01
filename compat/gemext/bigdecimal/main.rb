require "bigdecimal"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("bigdecimal") == "4.1.4"
raise unless BigDecimal.method(:__native_decimal).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
decimals = %w[0 -0 1 -1.0 12.45 -12.45001 0.000000001 1e-24 -3e41 999999999999.999999999]
decimals << "9" * 1143
decimals.map! { |v| BigDecimal(v) }
decimals.product(decimals).each do |a, b|
  raise "comparison" unless (a <=> b) == a.__wasm_cmp(b)
  %i[< <= > >= ==].each do |op|
    raise op.to_s unless a.public_send(op, b) == a.__wasm_cmp(b).public_send(op, 0)
  end
  raise "product" unless (a * b).split == a.__wasm_mul(b).split
end
raise unless (BigDecimal("0.1") * 3).to_s("F") == "0.3"
raise unless (BigDecimal("NaN") <=> decimals.first).nil?
BigDecimal.save_limit do
  BigDecimal.limit(3)
  raise unless decimals[4] * decimals[5] == decimals[4].__wasm_mul(decimals[5])
end
large = BigDecimal("2e2000000000")
tiny = BigDecimal("3e-1900000000")
raise unless BigDecimal.__native_decimal(large.split, tiny.split, false) == 1
raise unless BigDecimal(BigDecimal.__native_decimal(large.split, tiny.split, true)) == BigDecimal("6e100000000")
raise unless (large * tiny).split == large.__wasm_mul(tiny).split
[large, tiny].each do |v|
  raise unless BigDecimal.__native_decimal(v.split, v.split, true).nil?
  raise unless (v * v).split == v.__wasm_mul(v).split
end

# Compare normalized results (including signed zero) and exceptions at
# both ends of the wasm32 exponent range, with traps on and off.
def decimal_outcome
  yield.split
rescue FloatDomainError => e
  [e.class, e.message]
end

exponents = [-2147483645, -2147483637, -2000000001, -1000001, -10, -1,
             0, 1, 8, 9, 10, 1000001, 2000000001, 2147483637, 2147483646]
values = exponents.flat_map do |exponent|
  %w[0.1 -0.99999999999999999999999999].map { |m| BigDecimal("#{m}e#{exponent}") }
end
values.concat([BigDecimal("-0"), BigDecimal(1)])
BigDecimal.save_exception_mode do
  [false, true].each do |trap|
    BigDecimal.mode(BigDecimal::EXCEPTION_UNDERFLOW, trap)
    BigDecimal.mode(BigDecimal::EXCEPTION_OVERFLOW, trap)
    values.product(values).each do |a, b|
      expected = decimal_outcome { a.__wasm_mul(b) }
      actual = decimal_outcome { a * b }
      raise [trap, a, b, expected, actual].inspect unless expected == actual
      raise "comparison: #{a}, #{b}" unless (a <=> b) == a.__wasm_cmp(b)
    end
  end
end

require "bigdecimal/math"
BigDecimal.save_exception_mode do
  BigDecimal.mode(BigDecimal::EXCEPTION_UNDERFLOW, true)
  BigDecimal.mode(BigDecimal::EXCEPTION_OVERFLOW, true)
  raise unless BigMath.erf(10_000_000, 100) == 1
  raise unless BigMath.erf(10, 45) < 1
  BigDecimal.save_rounding_mode do
    below = BigDecimal("0.999999")
    %i[up down half_up half_down ceiling floor half_even].each do |mode|
      BigDecimal.mode(BigDecimal::ROUND_MODE, mode)
      positive = %i[down floor].include?(mode) ? below : 1
      negative = %i[down ceiling].include?(mode) ? -below : -1
      raise mode.to_s unless BigMath.erf(10_000_000, 6) == positive
      raise mode.to_s unless BigMath.erf(-10_000_000, 6) == negative
    end
  end
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} bigdecimal 4.1.4 arithmetic"
