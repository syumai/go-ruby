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

counter = Flags::Counter.new
raise unless counter.add(40) == 40
GC.start
raise unless counter.add(2) == 42 && Flags::Counter.new.add(1) == 1
first = ["nested"]
ary = [first]
hash = {from: "second", "from" => 1}
raise unless Flags.edit(ary, hash, counter).equal?(ary)
raise unless ary == ["second", counter] && hash[:saved].equal?(first)
raise unless hash == {"from" => 1, saved: first, 7 => 42}
raise unless Flags.pairs({key: first, 7 => counter}) == {key: [first, :key], 7 => [counter, 7]}
raise unless Flags.direct(ary, hash).equal?(hash) && ary.first == 42
begin
  Flags.edit([], {}, [])
  raise "wrong type accepted"
rescue TypeError
end
[-> { Flags.direct([1].freeze, hash) },
 -> { Flags.edit([], {}.freeze, counter) },
 -> { counter.freeze.add(1) }].each do |call|
  begin
    call.call
    raise "frozen write accepted"
  rescue FrozenError
  end
end
GC.start
raise unless ary.last.equal?(counter)
puts "ok"
