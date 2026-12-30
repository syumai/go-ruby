require "json"
shared = [1]
raise unless JSON.generate([shared, shared], max_nesting: false) == "[[1],[1]]"
cycle = {}
cycle[:self] = [cycle]
begin
  Class.new { include JSON; public :generate }.new.generate(cycle, max_nesting: false)
  raise "recursive structure accepted"
rescue SystemStackError
end
raise unless JSON.method(:__native_parse).source_location.first.include?("/gruby_entry_")
raise unless JSON.__native_parse(%q({"a":[1,true,null,"雪"]})) == {"a"=>[1,true,nil,"雪"]}
nested = JSON.__native_parse("[" * 100 + "42" + "]" * 100)
100.times { nested = nested.fetch(0) }
raise unless nested == 42
raise unless JSON.__native_parse("1e4294967296") == Float::INFINITY
raise unless JSON.__native_parse("-1e400") == -Float::INFINITY
raise unless JSON.parse(%q({"a":1}), symbolize_names: true) == {a: 1}
begin
  JSON.parse("[")
  raise "invalid JSON accepted"
rescue JSON::ParserError
end
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("json") == "3.3.2"
raise unless JSON.method(:__native_generate).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
[{}, [], nil, true, false, -42, 1.25, 1.0, -0.0, 1.0e-17, (1 << 62), "日本語", (0..31).map(&:chr).join.force_encoding("UTF-8"),
 {title: "a\"b\\c", count: 42}, {"a" => [nil, {}, [], "ok"]}].each do |value|
  result = JSON.__native_generate(value)
  raise value.inspect unless JSON.__wasm_generate(value) == result && JSON.generate(value) == result
  raise unless result.encoding == Encoding::UTF_8
  JSON.parse(result)
end
raise unless JSON.generate([1.25]) == "[1.25]"
raise unless JSON.generate("я", ascii_only: true) == JSON.__wasm_generate("я", ascii_only: true)
raise unless JSON.method(:__native_format).source_location.first.include?("/gruby_entry_")
formatting = {indent: "  ", space: " ", space_before: " ", array_nl: "\n", object_nl: "\n"}
sample = {a: [1, 2, {"x"=>true}]}
expected = JSON.__wasm_generate(sample, formatting)
raise unless expected == JSON.__native_format(sample, formatting.values)
raise unless expected == JSON.generate(sample, formatting)
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} json 3.3.2 generator"
