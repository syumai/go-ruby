# WASI has no passwd database. Keep tilde expansion in the private guest FS.
ENV["HOME"] ||= "/tmp"

# CRuby normally loads this through RubyGems before application startup.
require "rbconfig" if defined?(GRUBY_NATIVE_GEMS) && GRUBY_NATIVE_GEMS.key?("bootsnap")

# WASI lacks pipe(2). Independent descriptors on an unlinked guest file
# provide a byte stream while retaining CRuby's IO and io/nonblock methods.
class IO
  module GuestPipe
    def closed_read? = closed? || @writing
    def closed_write? = closed? || !@writing

    def close
      @child_end&.close
      super
    end

    def take_child_end
      io, @child_end = @child_end, nil
      io || raise(IOError, "pipe already redirected")
    end

    def wait_priority(timeout = nil)
      super
    rescue Errno::ENOSYS
      # A byte stream has no out-of-band data.
      raise if timeout.nil?
      sleep(timeout) if timeout > 0
      nil
    end

    def seek(*) = raise(Errno::ESPIPE)
    def rewind = raise(Errno::ESPIPE)
    def guest_offset = IO.instance_method(:pos).bind_call(self)
    def pos = raise(Errno::ESPIPE)
    alias tell pos
  end

  def self.pipe(*encodings, **opts)
    raise ArgumentError if encodings.size > 2
    path = "/tmp/.pipe-#{Random.urandom(16).unpack1('H*')}"
    writer = IO.open(IO.sysopen(path, File::CREAT | File::EXCL | File::WRONLY, 0600), "w")
    begin
      reader = IO.open(IO.sysopen(path, File::RDONLY), "r")
      writer.sync = true
      [reader, writer].each do |io|
        io.extend(GuestPipe)
        io.instance_variable_set(:@writing, io == writer)
      end
      if defined?(GuestProcess)
        # Child streams must remain usable after the parent closes its end.
        reader.instance_variable_set(:@child_end, File.open(path, "rb"))
        writer.instance_variable_set(:@child_end, File.open(path, "ab"))
      end
      reader.binmode if opts.delete(:binmode)
      opts.delete(:textmode)
      reader.set_encoding(*encodings, **opts) unless encodings.empty?
    rescue Exception
      reader&.close
      writer.close
      raise
    ensure
      File.unlink(path)
    end
    reader.define_singleton_method(:guest_readable?) { !eof? || writer.closed? }
    reader.define_singleton_method(:guest_writable?) { false }
    writer.define_singleton_method(:guest_readable?) { false }
    writer.define_singleton_method(:guest_writable?) { reader.closed? || stat.size - reader.guest_offset < 65536 }
    writer.define_singleton_method(:write_nonblock) do |bytes, exception: true|
      raise IOError, "closed stream" if closed?
      raise Errno::EPIPE if reader.closed?
      available = 65536 - (stat.size - reader.guest_offset)
      if available <= 0 && !bytes.empty?
        raise IO::EAGAINWaitWritable if exception
        next :wait_writable
      end
      write(bytes.byteslice(0, [available, 0].max))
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
      yield [reader, writer]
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

# Blocking port waits enter an unreachable WASI thread primitive. Preserve
# the distinction between a queued nil and an empty port via Ractor.select.
module WASIPortReceive
  def receive(timeout: nil)
    return super if timeout.nil? || timeout == 0
    raise ArgumentError, "negative timeout" if timeout < 0
    deadline = Process.clock_gettime(Process::CLOCK_MONOTONIC) + timeout
    loop do
      pair = Ractor.select(self, timeout: 0)
      return pair.last if pair
      remaining = deadline - Process.clock_gettime(Process::CLOCK_MONOTONIC)
      return nil if remaining <= 0
      if defined?(GuestProcess::Task) && (task = GuestProcess::Task.ready.first)
        task.join
      else
        sleep remaining
      end
    end
  end
end
Ractor::Port.prepend(WASIPortReceive)

# Path-based chmod on private guest files. The service declines mounted
# storage and special mode bits, which WASI cannot safely emulate.
module WASIPathPermissions
  def chmod(mode, *files)
    super
  rescue Errno::ENOSYS, Errno::ENOTSUP
    require "go_services"
    files.each do |file|
      path = File.absolute_path(file)
      result = GoServices.request(op: "chmod", payload: path, id: mode.to_int)
      case result["error"]
      when nil then @gruby_guest_modes = true
      when "ENOENT" then raise Errno::ENOENT, path
      when "EINVAL" then raise Errno::EINVAL, path
      when "ENOTSUP" then raise Errno::ENOTSUP, path
      else raise Errno::EACCES, path
      end
    end
    files.size
  end

  def stat(file)
    info = super
    if @gruby_guest_modes && (bits = guest_mode(file))
      info.extend(GuestStatPermissions)
      info.instance_variable_set(:@guest_permissions, bits)
    end
    info
  end

  {readable?: 0o400, writable?: 0o200, executable?: 0o100}.each do |predicate, bit|
    define_method(predicate) do |file|
      bits = guest_mode(file) if @gruby_guest_modes
      bits ? (bits & bit) != 0 : super(file)
    end
  end

  module GuestStatPermissions
    def mode = (super & ~0o777) | @guest_permissions
    def readable? = (mode & 0o400) != 0
    def writable? = (mode & 0o200) != 0
    def executable? = (mode & 0o100) != 0
  end

  private
  def guest_mode(file)
    return if IO === file
    GoServices.request(op: "guest_mode", payload: File.absolute_path(file))["value"]
  end
end
File.singleton_class.prepend(WASIPathPermissions)
