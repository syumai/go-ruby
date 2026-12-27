# Cooperative timeout for single-threaded Ruby. The host context remains
# responsible for terminating long native operations.
module Timeout
  class Error < RuntimeError; end
  def self.timeout(seconds, klass=nil, message=nil)
    return yield(seconds) if !seconds || seconds.zero?
    previous = Thread.current[:gruby_timeout]
    Thread.current[:gruby_timeout] = true
    deadline = Process.clock_gettime(Process::CLOCK_MONOTONIC) + seconds
    timeout = Object.new
    count = 0
    hook = TracePoint.new(:line) do
      count += 1
      if count % 256 == 0 && Process.clock_gettime(Process::CLOCK_MONOTONIC) >= deadline
        hook.disable
        raise klass, (message || 'execution expired') if klass
        throw timeout
      end
    end
    catch(timeout) { return hook.enable { yield seconds } }
    raise Error, (message || 'execution expired')
  ensure
    Thread.current[:gruby_timeout] = previous if seconds && !seconds.zero?
    hook&.disable
  end
end
