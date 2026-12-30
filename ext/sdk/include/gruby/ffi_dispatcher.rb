module FFI
  # Notifications arrive only after the native producer has joined its
  # helpers. Dispatch each event in a separate cooperative guest thread.
  module CallbackDispatcher
    @handlers = {}
    def self.start
      return if @thread&.alive?
      @queue = Queue.new
      @thread = Thread.new do
        loop do
          handler, value, reply = @queue.pop
          worker = Thread.new(handler, value) { |fn, arg| fn.call(arg) }
          worker.name = "FFI Callback Runner"
          reply << worker
        end
      end
      @thread.name = "FFI Callback Dispatcher"
      @thread.thread_variable_set(:fork_safe, true)
    end

    def self.invoke(op, descriptor, args)
      kind, group = descriptor
      if kind == 9
        handler = @handlers.fetch(group) { raise ArgumentError, "unregistered callback" }
        value = args.first
      else
        handler, value = args
        raise TypeError unless handler.respond_to?(:call)
        if Function === handler
          raise ArgumentError unless handler.param_types == [Type::INT] && handler.return_type == Type::VOID
        end
      end
      start
      data = +"".b
      unless kind == 8
        raise RangeError unless Integer === value && (-2147483648..2147483647).cover?(value)
        data = [value].pack("l")
      end
      events = FFI.__extra_call(op, data)
      @handlers[op] = handler if kind == 8
      events.each do |event|
        reply = Queue.new
        @queue << [handler, event, reply]
        reply.pop.value
      end
      nil
    end
  end
end
