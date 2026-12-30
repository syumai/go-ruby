class IO
  module Console
    VERSION = "0.9.6".freeze
    class Mode
      VERSION = Console::VERSION
      deprecate_constant :VERSION
    end
  end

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

  def raw(min: nil, time: nil, intr: false)
    console_mode
  end
end

require "stringio"
class StringIO
  def getch(*, **)
    getc
  end
end
