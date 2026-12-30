module NIO
  # The single-threaded guest can observe guest endpoints and StringIO buffers.
  class Selector
    def self.backends = [:ruby]
    def initialize(backend = :ruby)
      raise ArgumentError unless backend.nil? || backend == :ruby
      @monitors = {}
      @closed = @wake = false
    end
    def backend = :ruby
    def closed? = @closed
    def empty? = @monitors.empty?
    def registered?(io) = @monitors.key?(io)
    def register(io, interests)
      raise TypeError, "expected StringIO, pipe or guest socket" unless io.is_a?(StringIO) || (io.is_a?(IO) && io.respond_to?(:guest_readable?))
      raise IOError if closed? || io.closed?
      raise ArgumentError if registered?(io) || ![:r, :w, :rw].include?(interests)
      @monitors[io] = Monitor.new(io, interests, self)
    end
    def deregister(io)
      monitor = @monitors.delete(io)
      monitor&.close(false)
      monitor
    end
    def wakeup
      raise IOError if closed?
      @wake = true
    end
    def select(timeout = nil)
      raise IOError if closed?
      raise ArgumentError if timeout && timeout < 0
      ready = nil
      loop do
        ready = ready_monitors
        break unless ready.empty? && !@wake
        if timeout
          sleep(timeout) if timeout > 0
          return nil
        end
        # A manually resumed fiber gives its caller control until the next poll.
        if Fiber.blocking? || Fiber.scheduler
          raise NotImplementedError, "indefinite wait requires a manually resumed fiber"
        end
        Fiber.yield
        raise IOError if closed?
      end
      @wake = false
      return ready unless block_given?
      ready.each { |m| yield m }
      ready.size
    end
    def close
      @monitors.keys.each { |io| deregister(io) }
      @closed = true
    end

    private

    def ready_monitors
      @monitors.filter_map do |io, m|
        raise IOError if io.closed?
        r = [:r, :rw].include?(m.interests) &&
          (io.is_a?(StringIO) ? !io.closed_read? && !io.eof? : io.guest_readable?)
        w = [:w, :rw].include?(m.interests) &&
          (io.is_a?(StringIO) ? !io.closed_write? : io.guest_writable?)
        m.readiness = r && w ? :rw : r ? :r : w ? :w : nil
        m if m.readiness
      end
    end
  end
end
