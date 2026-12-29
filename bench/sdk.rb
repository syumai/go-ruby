require "demo"
require "flags"
def measure(label, count)
  yield
  start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
  count.times { yield }
  elapsed = Process.clock_gettime(Process::CLOCK_MONOTONIC) - start
  puts "%s %d iterations %.2f us/call" % [label, count, elapsed * 1_000_000 / count]
end
measure("integer", 1000) { raise unless Demo.twice(21) == 42 }
text = "a" * (1024 * 1024)
measure("string-1MiB", 100) { raise unless Demo.swap_ends!(text).equal?(text) }
array = (1..128).to_a
measure("array-128", 100) { raise unless Flags.collect(array) == array }
hash = (1..64).to_h { |i| [i,i] }
measure("hash-64", 100) { raise unless Flags.lookup(hash,64)==64 }
counter = Flags::Counter.new
measure("typed", 1000) { counter.add(1) }
