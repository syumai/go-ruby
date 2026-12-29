require "demo"
raise unless Demo.twice(4) == 8
require "flags"
raise unless Flags.empty?(nil) && !Flags.empty?(false)
puts "ok"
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
[cyclic, [nil] * 4097, ["a" * 65536]].each do |input|
  begin
    Flags.collect(input)
    raise "oversized argument accepted"
  rescue ArgumentError
  end
end
raise unless Flags.collect([42]) == [42]
