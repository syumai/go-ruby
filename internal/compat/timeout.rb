# Use the bundled timeout gem for errors and scheduler integration. A
# single-threaded guest needs a cooperative clock instead of a timer thread.
require_relative 'gruby_stdlib_timeout'

module Timeout::CooperativeClock
  def timeout(seconds, klass = nil, message = nil, &block)
    return super if !seconds || seconds.zero? || seconds.negative?
    return super if Fiber.respond_to?(:current_scheduler) && Fiber.current_scheduler&.respond_to?(:timeout_after)

    previous = Thread.current[:gruby_timeout]
    Thread.current[:gruby_timeout] = true
    begin
      message ||= 'execution expired'
      deadline = Process.clock_gettime(Process::CLOCK_MONOTONIC) + seconds
      count = 0
      perform = proc do |exception|
        hook = TracePoint.new(:line) do
          count += 1
          if count % 256 == 0 && Process.clock_gettime(Process::CLOCK_MONOTONIC) >= deadline
            hook.disable
            raise exception, message
          end
        end
        hook.enable { yield seconds }
      end
      klass ? perform.call(klass) : Timeout::Error.handle_timeout(message, &perform)
    ensure
      Thread.current[:gruby_timeout] = previous
    end
  end
end

Timeout.singleton_class.prepend(Timeout::CooperativeClock)
