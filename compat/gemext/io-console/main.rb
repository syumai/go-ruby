require "io/console"
require "io/console/size"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("io-console") == "0.9.6"
raise unless IO.instance_method(:goto).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
class TerminalProbe < IO
  attr_reader :output
  def initialize
    @output = "".b
  end
  def write(text)
    GC.start
    @output << text
    text.bytesize
  end
  def flush = self
end
term = TerminalProbe.new
raise unless term.clear_screen.equal?(term)
term.hide_cursor
raise unless IO.instance_method(:cursor=).source_location.first.include?("/gruby_entry_")
term.cursor = [2, 5]
begin
  term.cursor = [0]
  raise "invalid cursor accepted"
rescue ArgumentError
end
term.cursor_up(2)
term.cursor_right(1)
term.erase_line(2)
term.scroll_backward(4)
term.show_cursor
raise term.output.inspect unless term.output == "\e[2J\e[1;1H\e[?25l\e[3;6H\e[2A\e[1C\e[2K\e[4T\e[?25h"
begin
  term.erase_screen(5)
  raise "invalid mode accepted"
rescue ArgumentError
end
raise unless IO.console.nil? && IO.console(:close).nil? && IO.console(:winsize).nil?
begin
  IO.console("close")
  raise "non-symbol console command accepted"
rescue TypeError
end
raise unless IO.console_size == IO.default_console_size
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} io-console 0.9.6 output"
