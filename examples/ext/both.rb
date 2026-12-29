require "demo"
raise unless Demo.twice(4) == 8
require "flags"
raise unless Flags.empty?(nil) && !Flags.empty?(false)
values = [-(1 << 63), (1 << 64) - 1, 1.25, nil, true, false, ["豆", "\xff".b]]
raise unless Flags.collect(values) == values
[1 << 64, -(1 << 63) - 1].each do |n|
  begin
    Flags.collect([n])
    raise "integer out of range accepted"
  rescue RangeError
  end
end
cyclic = []
cyclic << cyclic
[cyclic, [nil] * 4097, Array.new(4096) { |i| i }].each do |input|
  begin
    Flags.collect(input)
    raise "oversized argument accepted"
  rescue ArgumentError
  end
end
raise unless Flags.collect([42]) == [42]
begin
  Flags.invalid_span
  raise ArgumentError, "out-of-range span accepted"
rescue RuntimeError => e
  raise unless e.message.include?("native extension call failed")
end
before = Flags.memory_size
text = "a" + "x" * (8 * 1024 * 1024) + "z"
Demo.swap_ends!(text)
raise unless text.start_with?("z") && text.end_with?("a")
raise unless Flags.memory_size >= before
puts "ok"
