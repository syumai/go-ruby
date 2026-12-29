require "demo"
raise unless Demo.reverse("a\0b") == "b\0a"
raise unless Demo.twice(-21) == -42
raise unless Class.new { include Demo }.new.send(:twice, 6) == 12

# Exercise embedded and heap-backed buffers, including one larger than the
# metadata limit. Changes must reach aliases but leave shared copies intact.
[3, 128 * 1024].each do |size|
  text = "a" + "\0" * (size - 2) + "z"
  original = text.dup
  other = text
  raise unless Demo.swap_ends!(text).equal?(text)
  raise unless other == "z" + "\0" * (size - 2) + "a"
  raise unless original == "a" + "\0" * (size - 2) + "z"
  begin
    Demo.swap_ends!(original.freeze)
    raise "modified frozen buffer"
  rescue FrozenError
  end
  GC.start
  Demo.swap_ends!(text)
  raise unless text == original
end
puts Demo.twice(21)
