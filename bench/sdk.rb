require "demo"
require "flags"
def measure(label, count)
  yield
  allocated = GC.stat(:total_allocated_objects)
  start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
  count.times { yield }
  elapsed = Process.clock_gettime(Process::CLOCK_MONOTONIC) - start
  objects = GC.stat(:total_allocated_objects) - allocated
  puts "%s %d iterations %.2f us/call %.2f Ruby objects/call" %
    [label, count, elapsed * 1_000_000 / count, objects.fdiv(count)]
end
measure("integer", 1000) { raise unless Demo.twice(21) == 42 }
text = "a" * (1024 * 1024)
measure("string-1MiB", 100) { raise unless Demo.swap_ends!(text).equal?(text) }
array = (1..128).to_a
measure("array-128", 100) { raise unless Flags.collect(array) == array }
hash = (1..64).to_h { |i| [i,i] }
measure("hash-64", 100) { raise unless Flags.lookup(hash,64)==64 }
updates = [{7 => 0}, {7 => 1}]
index = 0
measure("array-store-128", 100) do
  Flags.direct(array, updates[index])
  raise unless array[0] == index
  index ^= 1
end
counter = Flags::Counter.new
measure("typed", 1000) { counter.add(1) }
