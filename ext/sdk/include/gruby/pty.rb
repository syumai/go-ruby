# Virtual terminal pairs. All stream data stays inside the guest.
require "io/console"

module PTY
  class Terminal
    attr_accessor :mode, :size, :eof, :hung_up
    attr_reader :input, :output, :name
    def initialize
      @mode = IO::Console::Mode.new
      @input = +"".b
      @output = +"".b
      @size = [0, 0]
      @name = "/dev/pts/#{object_id}"
    end

    def write(master, bytes)
      raise Errno::EIO if @hung_up
      if master
        bytes = bytes.tr("\r", "\n") if mode.canonical
        if mode.canonical && bytes.include?("\x04")
          @eof = true
          bytes = bytes.delete("\x04")
        end
        @input << bytes
        return unless mode.echo?
      end
      @output << (mode.output ? bytes.gsub("\n", "\r\n") : bytes)
    end

    def read(master, count, separator, timeout)
      data = master ? @output : @input
      deadline = Process.clock_gettime(Process::CLOCK_MONOTONIC) + timeout if timeout
      loop do
        done = @hung_up || (!master && @eof)
        length = if separator
          pos = data.index(separator)
          pos + separator.bytesize if pos
        elsif count && !data.empty?
          [count, data.bytesize].min
        end
        return data.slice!(0, length) if length
        if done
          @eof = false unless master
          return data.slice!(0, data.bytesize) unless data.empty?
          return nil
        end
        break if deadline && deadline <= Process.clock_gettime(Process::CLOCK_MONOTONIC)
        if defined?(GuestProcess::Task)
          previous = data.bytesize
          waiting = GuestProcess::Task.suspend do
            !deadline && data.bytesize == previous && !@hung_up && (master || !@eof)
          end
          next if waiting
        end
        raise IO::EAGAINWaitReadable unless deadline
        sleep([deadline - Process.clock_gettime(Process::CLOCK_MONOTONIC), 0].max)
      end
      nil
    end
  end

  module Endpoint
    def attach(terminal, master)
      @terminal, @master = terminal, master
      self.sync = true
      self
    end

    def __gruby_isatty
      raise IOError, "closed stream" if closed?
      true
    end
    def ttyname = @terminal.name
    def console_mode = @terminal.mode.dup
    def console_mode=(value)
      raise TypeError unless IO::Console::Mode === value
      @terminal.mode = value.dup
      value
    end
    def echo? = @terminal.mode.echo?
    def echo=(value)
      self.console_mode = console_mode.tap { |m| m.echo = value }
    end
    def winsize = @terminal.size.dup
    def winsize=(size)
      raise ArgumentError unless size.to_ary.length == 2
      @terminal.size = size.map { Integer(it) }
    end
    def iflush
      @terminal.input.clear
      @terminal.eof = false
      self
    end
    def oflush
      @terminal.output.clear
      self
    end
    def ioflush = iflush.oflush
    def input_pending? = !(@master ? @terminal.output : @terminal.input).empty?
    def raw!(**opts)
      self.console_mode = console_mode.raw!(**opts)
      self
    end
    def cooked!
      self.console_mode = IO::Console::Mode.new
      self
    end
    def raw(**opts, &block) = with_mode(console_mode.raw!(**opts), &block)
    def cooked(&block) = with_mode(IO::Console::Mode.new, &block)
    def noecho(&block) = with_mode(console_mode.tap { |m| m.echo = false }, &block)
    def with_mode(mode)
      saved = console_mode
      self.console_mode = mode
      yield self
    ensure
      self.console_mode = saved
    end
    def getch(**opts)
      raw(**opts) do
        mode = console_mode
        timeout = mode.time.to_f if mode.time.positive? || mode.min.zero?
        @terminal.read(@master, 1, nil, timeout)
      end
    end
    def getpass(prompt = nil)
      write(prompt) if prompt
      noecho { gets("\n")&.chomp("\n") }
    ensure
      write("\n")
    end
    def cursor
      raw do
        write("\e[6n")
        match = /\A\e\[(\d+);(\d+)R\z/.match(gets("R").to_s)
        [match[1].to_i - 1, match[2].to_i - 1] if match
      end
    end
    def write(*values)
      raise IOError, "closed stream" if closed?
      values.sum do |v|
        bytes = v.to_s.b
        @terminal.write(@master, bytes)
        bytes.bytesize
      end
    end
    def receive(count, sep = nil)
      raise IOError, "closed stream" if closed?
      @terminal.read(@master, count, sep, nil)
    end
    def gets(sep = $/) = receive(nil, sep)
    def getc = receive(1)
    def getbyte = getc&.ord
    def guest_readable? = input_pending? || @terminal.hung_up
    def guest_writable? = !closed? && !@terminal.hung_up
    def readpartial(n)
      raise ArgumentError if n < 0
      return "".b if n.zero?
      receive(n) || raise(EOFError)
    end
    def read(n = nil)
      return receive(nil) || "".b unless n
      raise ArgumentError if n < 0
      data = +"".b
      while data.bytesize < n
        chunk = receive(n - data.bytesize)
        return data.empty? ? nil : data unless chunk
        data << chunk
      end
      data
    end
    def each_line(sep = $/)
      return enum_for(__method__, sep) unless block_given?
      while (line = gets(sep))
        yield line
      end
      self
    end
    alias each each_line
    def close
      @terminal.hung_up = true unless closed?
      super
    end
  end

  def self.endpoint(term, master)
    File.open(IO::NULL, "r+").extend(Endpoint).attach(term, master)
  end

  def self.open
    term = Terminal.new
    master = endpoint(term, true)
    slave = endpoint(term, false)
    return [master, slave] unless block_given?
    begin
      yield [master, slave]
    ensure
      master.close
      slave.close
    end
  end
end

module PTY
  class ChildExited < RuntimeError
    attr_reader :status
    def initialize(status)
      @status = status
      super(status.to_s)
    end
  end

  # Child VMs communicate only with their immediate parent. Use the same
  # bounded request channel as the guest socket relay.
  class Relay
    def initialize(term)
      @term = term
    end

    def run(code, input, cwd)
      prefix = "require 'pty'; PTY.attach_child\n"
      reply = GoServices.request(op: "ruby", action: "start", cwd: cwd,
        stdin: [input].pack("m0"), payload: [prefix + code].pack("m0"))
      while reply.key?("socket")
        id = reply.fetch("id")
        response = exchange(*JSON.parse(reply.fetch("socket")))
        reply = GoServices.request(op: "ruby", action: "resume", id: id, payload: JSON.generate(response))
        id = nil
      end
      reply
    ensure
      GoServices.request(op: "ruby", action: "cancel", id: id) if id
    end

    def exchange(op, *args)
      case op
      when "write"
        @term.write(false, args.fetch(0).unpack1("m0"))
        nil
      when "read"
        count, sep, timeout = args
        raise ArgumentError unless count.nil? || (Integer === count && count.between?(1, 32768))
        raise ArgumentError unless timeout.nil? || (Numeric === timeout && timeout.between?(0, 25.5))
        line = @term.read(false, count, sep, timeout)
        raise IOError, "terminal read too large" if line && line.bytesize > 65536
        line && [line].pack("m0")
      when "mode"
        canonical, min, time, signals, echo = args
        mode = IO::Console::Mode.new
        mode.raw!(min: min, time: time, intr: signals) unless canonical
        mode.echo = echo
        @term.mode = mode
        nil
      else
        raise ArgumentError, "unknown terminal operation"
      end
    end
  end

  class Remote < Terminal
    def request(*args)
      reply = GoServices.request(op: "ruby", action: "socket", payload: JSON.generate(args))
      JSON.parse(reply.fetch("data"))
    end
    def write(master, bytes)
      0.step(bytes.bytesize - 1, 16384) do |offset|
        request("write", [bytes.byteslice(offset, 16384)].pack("m0"))
      end
    end
    def read(master, count, sep, timeout)
      data = request("read", count, sep, timeout)&.unpack1("m0")
      raise Interrupt, "" if mode.signals && data == "\x03"
      data
    end
    def mode=(value)
      request("mode", value.canonical, value.min, value.time.to_f, value.signals, value.echo?)
      super
    end
  end

  module ControllingTerminal
    def console(command = nil, *args, **keywords, &block)
      if command == :close
        @console&.close
        return nil
      end
      @console = PTY.endpoint(PTY.controlling, false) if !@console || @console.closed?
      return @console unless command
      @console.public_send(command, *args, **keywords, &block)
    end
  end

  def self.controlling = @controlling
  def self.attach_child
    require "go_services"
    @controlling = Remote.new
    IO.singleton_class.prepend(ControllingTerminal)
    [STDIN, STDOUT, STDERR].each { |io| io.extend(Endpoint).attach(@controlling, false) }
  end

  def self.spawn(*args)
    raise NotImplementedError, "guest processes disabled" unless defined?(GuestProcess)
    term = Terminal.new
    reader, writer = endpoint(term, true), endpoint(term, true)
    started = Process.clock_gettime(Process::CLOCK_MONOTONIC)
    pid = GuestProcess.schedule_child do |signal|
      begin
        next -signal if signal
        if args.size == 1 && /\Asleep (\d+(?:\.\d+)?)\z/ =~ args.first
          remaining = Float($1) - (Process.clock_gettime(Process::CLOCK_MONOTONIC) - started)
          sleep remaining if remaining.positive?
          next 0
        end
        result = GuestProcess.execute(args, "", nil, relay: Relay.new(term))
        term.write(false, result.fetch("stdout") + result.fetch("stderr")) unless term.hung_up
        result.fetch("status")
      ensure
        term.hung_up = true
      end
    end
    return [reader, writer, pid] unless block_given?
    begin
      yield [reader, writer, pid]
    ensure
      reader.close
      writer.close
      Process.detach(pid) if GuestProcess.pending?(pid)
    end
    nil
  end
  class << self
    alias getpty spawn
  end

  def self.check(pid, exception = false)
    status = Process.waitpid2(pid, Process::WNOHANG)&.last
    raise ChildExited.new(status) if status && exception
    status
  rescue Errno::ECHILD
    nil
  end
end
