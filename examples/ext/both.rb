require "demo"
raise unless Demo.twice(4) == 8
require "flags"
raise unless Flags.empty?(nil) && !Flags.empty?(false)
puts "ok"
