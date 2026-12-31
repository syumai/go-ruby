# Block-only guest forks never call fork(2). Each child runs retained Ruby
# blocks in its own Wasm heap. The parent owns all inherited descriptors.
require "go_services"
require "socket"
require_relative "gruby_socket/parent"

module GuestProcess
  module ForkListener
    def close
      if !closed? && (copy = @fork_listener)
        @fork_listener = nil
        @pending = []
        @bound = nil
        copy.instance_variable_set(:@bound, :tcp)
        BasicSocket::BINDINGS[:tcp][@local.ip_port] = copy
      end
      super
    end

    def wake_acceptor
      @fork_job&.wake(self)
    end
  end

  module ForkClient
    def write_nonblock(...)
      super.tap { @fork_job&.resume_reader(self) }
    end
    def close_write
      super.tap { @fork_job&.resume_reader(self) }
    end
    def close
      super.tap { @fork_job&.resume_reader(self) }
    end
  end

  class ForkJob < SocketRelay
    attr_reader :result, :error
    def initialize(pid, block)
      super({})
      @pipes, @servers = [], {}
      @captured = {}.compare_by_identity
      source = GuestProcess.retained_source(RubyVM::InstructionSequence.of(block))
      raise NotImplementedError, "guest fork requires a Ruby block" unless source.start_with?("do", "{")
      context = block.binding
      captures = {}
      context.local_variables.each do |name|
        next unless source.match?(/\b#{Regexp.escape(name)}\b/)
        captures[name] = snapshot(context.local_variable_get(name))
      end
      owner = context.receiver
      owner.instance_variables.each do |name|
        next unless source.match?(/#{Regexp.escape(name)}\b/)
        captures[name] = snapshot(owner.instance_variable_get(name))
      end
      @captured = nil
      script = <<~RUBY
        require "gruby_fork_child"
        def Process.pid = #{pid}
        def Process.ppid = #{Process.pid}
        GuestProcess.run_fork(#{source.dump}, Marshal.load(#{Marshal.dump(captures).dump}.b))
      RUBY
      @fiber = Fiber.new do
        @result = catch(:fork_exit) do
          reply = GuestProcess.run(script, relay: self)
          $stdout.write(reply.fetch("stdout"))
          $stderr.write(reply.fetch("stderr"))
          reply.fetch("status") & 255
        end
      rescue Exception => e
        @error = e
      ensure
        release
      end
    rescue Exception
      release
      raise
    end

    def done? = !@fiber.alive?
    def running? = @running
    def schedule = nil

    def complete(signal = nil)
      return if done? || running?
      raise Errno::EAGAIN if !signal && (@reading || (@accepting && !@accepting.guest_readable?))
      @running = true
      begin
        @fiber.resume(signal)
      ensure
        @running = false
      end
    end

    def wake(server)
      complete if @accepting && @accepting.local_address.ip_port == server.local_address.ip_port
    end

    def resume_reader(client)
      return unless @reading.equal?(client)
      @reading = nil
      complete
    end

    private

    def suspend
      signal = Fiber.yield
      throw :fork_exit, -signal if signal
    end

    def release
      @pipes.each(&:close)
      @servers.each do |server, copy|
        server.instance_variable_set(:@fork_listener, nil)
        server.instance_variable_set(:@fork_job, nil)
        copy.instance_variable_set(:@fork_job, nil)
        copy.close if server.closed?
      end
    end

    def snapshot(value)
      @captured[value] ||= capture(value)
    end

    def capture(value)
      case value
      when TCPServer
        raise IOError, "closed or already inherited listener" if value.closed? || value.instance_variable_get(:@fork_job)
        copy = TCPServer.allocate
        [:local, :pending, :backlog].each do |key|
          copy.instance_variable_set(:"@#{key}", value.instance_variable_get(:"@#{key}"))
        end
        [copy, value].each do |server|
          server.extend(ForkListener)
          server.instance_variable_set(:@fork_job, self)
        end
        @servers[value] = copy
        value.instance_variable_set(:@fork_listener, copy)
        port = value.local_address.ip_port
        @listeners[port] = copy
        [:listener, port]
      when IO::GuestPipe
        io = value.take_child_end
        @pipes << io
        [:pipe, @pipes.length - 1, value.closed_read?]
      else
        [:value, Marshal.dump(value)]
      end
    end

    def exchange(action, id, arg = nil)
      case action
      when "accept"
        server = @listeners.fetch(id)
        while (socket = server.accept_nonblock(exception: false)) == :wait_readable
          @accepting = server
          suspend
          @accepting = nil
        end
        if @sockets.size >= 128
          socket.close
          raise Errno::EMFILE
        end
        client = socket.instance_variable_get(:@peer)
        client.extend(ForkClient)
        client.instance_variable_set(:@fork_job, self)
        @sockets[@next_id += 1] = socket
        ["ok", @next_id, socket.remote_address.ip_port]
      when "read"
        loop do
          result = super
          return result unless result.first == "wait"
          @reading = @sockets.fetch(id).instance_variable_get(:@peer)
          suspend
        end
      when "close"
        client = @sockets.fetch(id).instance_variable_get(:@peer)
        client.instance_variable_set(:@fork_job, nil)
        super
      when "pipe_write"
        data = arg.unpack1("m0")
        raise ArgumentError if data.bytesize > 16384
        io = @pipes.fetch(id)
        n = io.write(data)
        io.flush
        ["ok", n]
      when "pipe_read"
        ["ok", [@pipes.fetch(id).read(16384).to_s].pack("m0")]
      when "pipe_close"
        @pipes.fetch(id).close
        ["ok"]
      else
        super
      end
    end
  end

  class ClosingVM < StandardError; end

  def self.run_copy
    pid, parent, block = @copy
    @pending = {}
    @copy = nil
    Process.define_singleton_method(:pid) { pid }
    Process.define_singleton_method(:ppid) { parent }
    block.call
    nil
  end

  def self.copy_job(pid, block, output = $stdout)
    Child.new(nil) do
      begin
        @copy = [pid, Process.pid, block]
        reply = GoServices.request(op: "ruby", action: "fork")
      ensure
        @copy = nil
      end
      raise ClosingVM, "cannot copy a closing VM" if reply["closing"]
      output.write(reply.fetch("stdout").unpack1("m0"))
      $stderr.write(reply.fetch("stderr").unpack1("m0"))
      reply.fetch("status") & 255
    end
  end

  def self.fork(block)
    raise NotImplementedError, "guest fork requires a block" unless block
    pid = serial
    # Listeners and pipe ends need the parent relay. Avoid reconstructing
    # ordinary closures from source so they retain anonymous classes,
    # methods, local procs and the receiver.
    env = block.binding
    relay = !BasicSocket::BINDINGS[:tcp].empty? ||
      env.local_variables.any? { |name| IO::GuestPipe === env.local_variable_get(name) } ||
      env.receiver.instance_variables.any? { |name| IO::GuestPipe === env.receiver.instance_variable_get(name) }
    child = @pending[pid] = relay ? ForkJob.new(pid, block) : copy_job(pid, block)
    child.complete
    if child.error.is_a?(ClosingVM) && !relay
      @pending.delete(pid)
      child = @pending[pid] = ForkJob.new(pid, block)
      child.complete
    end
    pid
  end
end

def Process.fork(&block) = GuestProcess.fork(block)

module Kernel
  def fork(&block) = Process.fork(&block)
  module_function :fork
end

module GuestProcess
  def self.popen_copy(&block)
    reader, writer = IO.pipe
    pid = serial
    reader.define_singleton_method(:pid) { pid }
    child = @pending[pid] = copy_job(pid, proc { block.call(nil) }, writer)
    begin
      child.complete
      raise child.error if child.error
      writer.close
      block.call(reader)
    ensure
      writer.close
      reader.close
      wait(pid, 0) if @pending.key?(pid)
    end
  end
end

module GuestProcess::ForkPopen
  def popen(*args, &block)
    return super unless block && (args == ["-"] || args == ["-", "r"])
    GuestProcess.popen_copy(&block)
  end
end
IO.singleton_class.prepend(GuestProcess::ForkPopen)
