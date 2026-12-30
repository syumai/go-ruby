module GoRack
  # Run Action Cable callbacks on the VM thread. The host polls timers and
  # transfers frames without lending its network descriptors to the guest.
  module Cable
    SOCKETS = {}
    TIMERS = []
    Timer = Struct.new(:interval, :due, :callback) do
      def shutdown = TIMERS.delete(self)
    end

    module Loop
      def post(task = nil, &block)
        (task || block).call
        true
      end
      def timer(interval, &callback)
        timer = Timer.new(interval, Time.now.to_f + interval, callback)
        TIMERS << timer
        timer
      end
    end

    class Transport
      attr_reader :target
      def initialize(id, target)
        @id, @target = id, target
        @messages = []
        @closed = false
      end
      def possible? = true
      def protocol = "actioncable-v1-json"
      def alive? = !@closed
      def close = @closed = true
      def transmit(message)
        return close if @messages.size >= 128 || message.bytesize > 65536
        @messages << message unless @closed
      end
      def rack_response
        SOCKETS[@id] = self
        [101, {}, []]
      end
      def drain
        frames, @messages = @messages, []
        [JSON.generate([@closed, frames])].pack("m0")
      end
    end

    module Factory
      def new(env, target, ...)
        return super unless env["gruby.socket"]
        Transport.new(env.fetch("gruby.socket"), target)
      end
    end

    def self.setup
      return if @ready
      server = ActionCable.server
      server.event_loop.extend(Loop)
      server.worker_pool.instance_variable_set(:@executor, Concurrent::ImmediateExecutor.new)
      ActionCable::Connection::WebSocket.singleton_class.prepend(Factory)
      @ready = true
    end

    def self.open(app, id, env)
      setup
      env.update("rack.input" => StringIO.new, "rack.errors" => $stderr,
                 "rack.response_finished" => [], "gruby.socket" => id)
      status, headers, body = app.call(env)
      begin
        status == 101 && SOCKETS.key?(id)
      ensure
        body.close if body.respond_to?(:close)
        env["rack.response_finished"].reverse_each { |cb| cb.call(env, status, headers, $!) }
      end
    end

    def self.step(id, command, payload = nil)
      socket = SOCKETS.fetch(id)
      case command
      when :start then socket.target.on_open
      when :message then socket.target.on_message(payload.force_encoding("UTF-8"))
      when :tick
        now = Time.now.to_f
        TIMERS.dup.each do |timer|
          next if timer.due > now
          timer.due = now + timer.interval
          timer.callback.call
        end
      when :close
        SOCKETS.delete(id)
        socket.close
        socket.target.on_close("client closed", 1000)
      end
      socket.drain
    end
  end
end
