require "parity"

a, b = [], []
a << a
b << b
nested = {}.compare_by_identity
nested["x".dup] = 1
[[nested, nested.dup], [nested, {"x" => 1}], [a,b], [[{a: 1}], [{a: 1}]], [:same,:same], ["text", "text".dup],
 ["豆", "豆".b], ["ascii", "ascii".b],
 [1,1.0], [1,1], [nil,nil], [false,false]].each do |original,key|
  item = Object.new
  list = [nil]
  table = {original => item}
  begin
    Parity.change(list, table, key)
  rescue ArgumentError => e
    p [e.message, table.size, list[0].equal?(item), table[:list].equal?(list), list.last.equal?(table)]
  end
end
key = "identity".dup
[key, key.dup].each do |probe|
  table = {}.compare_by_identity
  item = Object.new
  table[key] = item
  table[:list] = nil
  list = [nil]
  begin
    Parity.change(list, table, probe)
  rescue ArgumentError
    p [table.compare_by_identity?, table.key?(key), list.first.equal?(item), table.size]
  end
end
frozen = [1].freeze
table = {k: 3}
begin
  Parity.change(frozen, table, :k)
rescue FrozenError => e
  p [e.class, frozen, table.empty?]
end
obj = Object.new
def obj.process(value)
  GC.start
  value
end
p Parity.transform(nil, 41)
p Parity.transform(obj, 42)
p Parity.transform(obj, obj) { |a,b| [a.equal?(b), a.equal?(obj)] }
p Parity.transform(obj, 42) { |a| break a }
begin
  Parity.transform(obj, 1) { raise "block failed" }
rescue RuntimeError => e
  p e.message
end
p Parity.transform(obj, 20) { |a,b| Parity.transform(obj, a + b) { |c| c + 2 } }
