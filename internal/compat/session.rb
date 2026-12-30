# WASI has no passwd database. Keep tilde expansion in the private guest FS.
ENV["HOME"] ||= "/tmp"

# CRuby normally loads this through RubyGems before application startup.
require "rbconfig" if defined?(GRUBY_NATIVE_GEMS) && GRUBY_NATIVE_GEMS.key?("bootsnap")

# Single-threaded WASI cannot block waiting for a writer. A pipe holds
# bytes until consumed. Empty reads with an open writer would block.
class IO
  def self.pipe
    require 'stringio'
    data = +''.b
    reader = StringIO.new(data, 'r')
    writer = StringIO.new(data, 'a')
    class << reader
      undef_method :size, :length, :seek, :rewind
    end
    reader.define_singleton_method(:writer_closed?) { writer.closed? }
    reader.define_singleton_method(:read_nonblock) do |length, buffer = nil, exception: true|
      if !writer.closed? && eof? && length > 0
        raise IO::EAGAINWaitReadable if exception
        next :wait_readable
      end
      super(length, buffer, exception: exception)
    end
    reader.define_singleton_method(:read) do |*args|
      raise Errno::EAGAIN if !writer.closed? && eof? && args.first != 0
      super(*args)
    end
    return reader, writer unless block_given?
    begin
      yield reader, writer
    ensure
      reader.close
      writer.close
    end
  end
end

# WASI lacks advisory locking. CRuby's fallback reports EINVAL even for
# valid operations. Report unsupported locks so callers such as RubyGems
# can apply their own fallback without assuming a lock was acquired.
module WASIFileOperations
  def flock(operation)
    super
  rescue Errno::EINVAL
    raise unless Integer === operation &&
      [File::LOCK_SH, File::LOCK_EX, File::LOCK_UN].include?(operation & ~File::LOCK_NB)
    raise Errno::ENOTSUP, "flock"
  end

  # Atomic replacements copy the previous file's metadata. WASI has no
  # setters, but preserving an already identical value needs no change.
  def chown(owner, group)
    super
  rescue Errno::ENOTSUP, Errno::ENOSYS
    current = stat
    raise unless [nil, -1, current.uid].include?(owner) && [nil, -1, current.gid].include?(group)
    0
  end

  def chmod(mode)
    super
  rescue Errno::ENOTSUP, Errno::ENOSYS
    raise unless Integer === mode && (mode & 0o7777) == (stat.mode & 0o7777)
    0
  end
end
File.prepend(WASIFileOperations)
