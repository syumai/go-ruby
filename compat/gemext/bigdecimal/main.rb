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
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} bigdecimal 4.1.4 arithmetic"
