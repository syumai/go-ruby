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
raise unless Flags.collect(cyclic).first.equal?(cyclic)
mirror = []
mirror << mirror
raise unless Flags.lookup({cyclic => 9}, mirror) == 9
loop_hash = {}
loop_hash[:self] = loop_hash
raise unless Flags.lookup(loop_hash, :self).equal?(loop_hash)
mixed = [loop_hash]
loop_hash[:array] = mixed
raise unless Flags.lookup(loop_hash, :array).equal?(mixed)
Flags.direct(mixed, {7 => mixed})
raise unless mixed.first.equal?(mixed)
[[nil] * 4097, Array.new(4096) { |i| i }].each do |input|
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
raise unless Flags.lookup({[1, {a: 2, b: 3}] => 7}, [1, {b: 3, a: 2}]) == 7
obj = Flags::Counter.new
obj.remember(["kept"])
3.times { GC.start }
raise unless obj.recall == ["kept"] && obj.recall.equal?(obj.recall)
obj.remember(nil)
GC.start
raise unless obj.recall.nil?
raise unless Flags.callback("abc") == "cba"
bad = "bad".dup
def bad.reverse
  raise ArgumentError, "callback"
end
begin
  Flags.callback(bad)
  raise "lost exception"
rescue ArgumentError => e
  raise unless e.message == "callback"
end
raise unless Flags.callback([1,2]) == [2,1]
obj.remember(obj)
GC.start
raise unless obj.recall.equal?(obj)
obj.remember(nil)
array, map = [], {}
begin
  Flags.change_then_raise(array, map)
  raise "lost exception"
rescue ArgumentError
  raise unless array == [1] && map == {2 => 3}
end
target = Object.new
def target.adjust(n)
  GC.start
  Demo.twice(n)
end
raise unless Flags.calculate(target, 10) == 41
broken = Object.new
def broken.adjust(n)
  raise ArgumentError, "stopped"
end
begin
  Flags.calculate(broken, 0)
  raise "lost callback exception"
rescue ArgumentError => e
  raise unless e.message == "stopped"
end
raise unless Flags.calculate(target, 1) == 5
def target.adjust(n)
  raise unless Flags.collect([n]) == [n]
  return n + 1 if n > 1
  Flags.calculate(self, n + 1)
end
raise unless Flags.calculate(target, 1) == 7
def target.adjust(n)
  Flags.calculate(self, n)
end
begin
  Flags.calculate(target, 1)
  raise "missing callback depth limit"
rescue SystemStackError => e
  raise unless e.message.include?("gruby callback nesting")
end
target.define_singleton_method(:adjust) do |n|
  begin
    Flags.calculate(broken, n)
    raise "lost nested exception"
  rescue ArgumentError => e
    raise unless e.message == "stopped"
  end
  n + 1
end
raise unless Flags.calculate(target, 2) == 5
def target.adjust(n)
  "x" * (16 * 1024 * 1024)
  GC.start
  n + 1
end
raise unless Flags.calculate(target, 2) == 5

# Dense signed integers, duplicate IDs and a reference to an earlier argument.
numbers = [-(1 << 30), (1 << 30) - 1, -1, 0, 1, 2, -1, 0]
raise unless Flags.collect(numbers) == numbers
raise unless Flags.collect(numbers + [1 << 30, -(1 << 30) - 1, (1 << 64) - 1]) ==
  numbers + [1 << 30, -(1 << 30) - 1, (1 << 64) - 1]
table = {7 => -1, 2 => 2, 3 => 0, 4 => 1}
raise unless Flags.lookup(table, 7) == -1
raise unless Flags.direct(numbers, table).equal?(table)
raise unless numbers == [-1, (1 << 30) - 1, -1, 0, 1, 2, -1, 0]
begin
  Flags.direct(numbers.freeze, table.merge(7 => 1))
  raise "packed array ignored freeze"
rescue FrozenError
end
raise unless numbers.first == -1
refs = Array.new(16) { |n| [n] }
copy = Flags.collect(refs)
raise unless copy.each_index.all? { |i| copy[i].equal?(refs[i]) }
refs[-1] = nil
raise unless Flags.collect(refs) == refs
# Keep the outer identity table intact when converting an argument calls C.
class NestedArray < Array
  def each(&block)
    raise unless Flags.collect([:nested]) == [:nested]
    super
  end
end
item = Object.new
result = Flags.collect(NestedArray.new([item, item]))
raise unless result.all? { |v| v.equal?(item) }

pair = Flags::Pair.new
raise unless pair.values == [nil, nil, 0]
shared = ["saved"]
raise unless pair.replace(shared, shared).equal?(pair)
shared = nil
3.times { GC.start }
a, b, n = pair.values
raise unless a.equal?(b) && a == ["saved"] && n == 1
pair.replace(pair, nil)
GC.start
raise unless pair.values == [pair, nil, 2]
begin
  pair.replace(:updated, false)
  raise "missing pair exception"
rescue ArgumentError
  raise unless pair.values == [:updated, false, 3]
end
begin
  pair.freeze.replace(nil, nil)
  raise "frozen pair accepted a mutation"
rescue FrozenError
  raise unless pair.values == [:updated, false, 3]
end

begin
  Flags.yield_twice(1)
  raise "missing block accepted"
rescue LocalJumpError
end
raise unless Flags.yield_twice(21) { |x, y| y ? x + y : x } == 42
raise unless Flags.yield_twice(item) { |x| break x }.equal?(item)
begin
  Flags.yield_twice(item) { raise ArgumentError, "yielded" }
  raise "lost block exception"
rescue ArgumentError => e
  raise unless e.message == "yielded"
end
answer = Flags.yield_twice(item) do |x, y|
  GC.start
  next Flags.yield_twice(20) { |a, b| b ? a + b : a + 1 } unless y
  raise unless y.equal?(item)
  x + 1
end
raise unless answer == 42

# An opaque object can be stored even when its only root is the guest slot.
pair = Flags::Pair.new
previous = GC.stress
begin
  GC.stress = true
  pair.replace(Object.new, pair)
  obj, owner, count = pair.values
  raise unless owner.equal?(pair) && count == 1 && pair.truthy?
  2.times do
    raise unless pair.values.first.equal?(obj)
    pair.replace(pair, obj)
    raise unless pair.values[1].equal?(obj)
    pair.replace(obj, pair)
  end
  pair.replace(false, true)
  raise if pair.truthy?
  pair.replace(nil, nil)
  raise unless pair.values == [nil, nil, 7]
ensure
  GC.stress = previous
end

key_class = Class.new do
  def hash = 42
  def eql?(other) = other.instance_of?(self.class)
end
key = key_class.new
table = Hash.new { |_, k| k }
table[key] = 11
items = [42]
raise unless Flags.transfer(table, key_class.new, items) == 42
raise unless table.empty? && items == [11]
raise unless Flags.transfer(table, key, items) == 11
raise unless items.first.equal?(key) && table.empty?
begin
  Flags.transfer(table, key, [])
  raise "expected IndexError"
rescue IndexError
  raise unless table.key?(key) && table[key].nil?
end
