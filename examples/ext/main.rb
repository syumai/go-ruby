require "demo"
raise unless Demo.reverse("a\0b") == "b\0a"
raise unless Demo.twice(-21) == -42
puts Demo.twice(21)
raise unless Class.new { include Demo }.new.send(:twice, 6) == 12
