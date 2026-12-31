class IO
  module Console
    VERSION = "0.9.6".freeze
    class Mode
      VERSION = Console::VERSION
      deprecate_constant :VERSION
      attr_reader :min, :echo, :canonical, :output, :signals
      alias echo? echo
      def initialize
        change(false)
      end
      def echo=(value)
        @echo = !!value
        self
      end
      def min=(value)
        @min = value.nil? ? 1 : Integer(value).clamp(0, 255)
        value
      end
      def time = Rational(@ticks, 10)
      def time=(value)
        @ticks = value.nil? ? 0 : (value * 10).to_i.clamp(0, 255)
        value
      end
      def raw!(min: nil, time: nil, intr: false)
        change(true, min, time, intr)
      end
      def raw(**opts) = dup.raw!(**opts)

      private
      def change(raw, min = nil, time = nil, intr = false)
        self.min = min
        self.time = time
        @min, @ticks, @echo, @canonical, @output, @signals =
          IO.__terminal_mode(raw, @min, @ticks, !!intr)
        self
      end
    end
  end

  ConsoleMode = Console::Mode
  deprecate_constant :ConsoleMode

  # CRuby validates the optional command before opening the controlling tty.
  def self.console(*args)
    unless args.empty? || Symbol === args.first
      raise TypeError, "wrong argument type #{args.first.nil? ? 'nil' : args.first.class} (expected Symbol)"
    end
    nil
  end

  alias __gruby_isatty isatty
  private :__gruby_isatty
  def tty?(*modes)
    modes.each do |mode|
      next if mode.nil? || mode == :any
      raise TypeError, "expected Symbol" unless Symbol === mode
      raise ArgumentError, "unknown tty type: #{mode.inspect}"
    end
    __gruby_isatty
  end
  alias isatty tty?

  # WASI streams have no termios device. Preserve the guest pathname.
  def console_mode
    raise IOError, "closed stream" if closed?
    raise Errno::ENOTTY, (path if respond_to?(:path))
  end
  alias echo? console_mode
  alias winsize console_mode
  def winsize=(size)
    raise ArgumentError unless size.to_ary.length == 2
    console_mode
  end
  def ttyname = nil
  def input_pending? = respond_to?(:nread) ? nread > 0 : !eof?

  def raw(min: nil, time: nil, intr: false)
    console_mode
  end
end

require "io/wait"
require "stringio"
class StringIO
  def getch(*, **)
    getc
  end
end
