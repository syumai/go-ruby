# wasi-libc uses pointers for clockid_t. Expose the numeric WASI preview1
# IDs and pass the corresponding symbols to CRuby, never guest pointers.
if Process::CLOCK_MONOTONIC == :CLOCK_MONOTONIC && Process::CLOCK_REALTIME == :CLOCK_REALTIME
  module Process
    remove_const :CLOCK_REALTIME
    remove_const :CLOCK_MONOTONIC
    CLOCK_REALTIME = 0
    CLOCK_MONOTONIC = 1

    module WASIClocks
      def clock_gettime(clock, *args)
        super(guest_clock(clock), *args)
      end

      def clock_getres(clock, *args)
        super(guest_clock(clock), *args)
      end

      private
      def guest_clock(clock)
        case clock
        when CLOCK_REALTIME then :CLOCK_REALTIME
        when CLOCK_MONOTONIC then :CLOCK_MONOTONIC
        else clock
        end
      end
    end
    singleton_class.prepend(WASIClocks)
  end
end

# WASI has no passwd database. Keep tilde expansion in the private guest FS.
ENV["HOME"] ||= "/tmp"

module WASIHomeDirectory
  def home(user = nil)
    return super() if nil.equal?(user)
    require "etc"
    Etc.getpwnam(user).dir
  end
end
Dir.singleton_class.prepend(WASIHomeDirectory)

# CRuby normally loads this through RubyGems before application startup.
require "rbconfig" if defined?(GRUBY_NATIVE_GEMS) && GRUBY_NATIVE_GEMS.key?("bootsnap")

# WASI lacks pipe(2). Independent descriptors on an unlinked guest file
# provide a byte stream while retaining CRuby's IO and io/nonblock methods.
class IO
  module GuestPipe
    CAPACITY = 65_536
    # Match PIPE_BUF from the guest WASI SDK's limits.h. Short nonblocking
    # writes must fit in full, independent of the total pipe capacity.
    ATOMIC_WRITE = 4096

    # Both ends share a size and the read offset. The backing file grows
    # on demand, so changing capacity never allocates a host buffer.
    class Buffer
      attr_reader :capacity
      def initialize(reader)
        @reader = reader
        @capacity = CAPACITY
      end

      def unread(size)
        offset = @reader.guest_read_offset
        offset ? size - offset : 0
      end

      def resize(bytes, size)
        n = Integer.try_convert(bytes) or raise TypeError, "expected integer"
        raise Errno::EINVAL if n < 0
        raise Errno::EPERM if n > 1_048_576
        target = [ATOMIC_WRITE, 1 << (n - 1).bit_length].max
        raise Errno::EBUSY if target < unread(size)
        @capacity = target
      end
    end

    def fcntl(command, *args)
      return super unless defined?(Fcntl::F_GETPIPE_SZ) &&
        (command == Fcntl::F_GETPIPE_SZ || command == Fcntl::F_SETPIPE_SZ)
      raise ArgumentError if args.length > 1
      raise IOError, "closed stream" if closed?
      return @pipe_buffer.capacity if command == Fcntl::F_GETPIPE_SZ
      @pipe_buffer.resize(args.fetch(0, 0), stat.size)
    end

    def pathconf(name)
      raise IOError, "closed stream" if closed?
      require "etc"
      key = Integer.try_convert(name) or raise TypeError, "expected integer"
      return ATOMIC_WRITE if key == Etc::PC_PIPE_BUF
      super(key)
    end

    def closed_read? = closed? || @writing
    def closed_write? = closed? || !@writing

    def close
      @child_end&.close
      super
    end

    def take_child_end
      io, @child_end = @child_end, nil
      raise IOError, "pipe already redirected" unless io
      @redirected_writer = io if @writing
      io
    end

    # A suspended reader still holds a WASI descriptor after the parent
    # closes its end. Its offset cannot change until the parent joins it.
    def hold_reader
      @fork_offset = guest_offset
      @fork_refs = @fork_refs.to_i + 1
    end

    def release_reader
      @fork_offset = nil if (@fork_refs -= 1).zero?
    end

    def guest_read_offset = closed? ? @fork_offset : guest_offset

    # Closing the parent's writer does not imply EOF while its child
    # still holds the redirected write end of this guest pipe.
    def guest_writer_closed? = closed? && (!@redirected_writer || @redirected_writer.closed?)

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
      buffer = GuestPipe::Buffer.new(reader)
      [reader, writer].each do |io|
        io.instance_variable_set(:@pipe_buffer, buffer)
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
    reader.define_singleton_method(:guest_readable?) { !eof? || writer.guest_writer_closed? }
    reader.define_singleton_method(:guest_writable?) { false }
    writer.define_singleton_method(:guest_readable?) { false }
    writer.define_singleton_method(:guest_writable?) { !reader.guest_read_offset || buffer.unread(stat.size) < buffer.capacity }
    writer.define_singleton_method(:write_nonblock) do |bytes, exception: true|
      raise IOError, "closed stream" if closed?
      raise Errno::EPIPE unless reader.guest_read_offset
      available = buffer.capacity - buffer.unread(stat.size)
      required = bytes.bytesize <= GuestPipe::ATOMIC_WRITE ? bytes.bytesize : 1
      if required > 0 && available < required
        raise IO::EAGAINWaitWritable if exception
        next :wait_writable
      end
      write(bytes.byteslice(0, [available, 0].max))
    end
    reader.define_singleton_method(:writer_closed?) { writer.guest_writer_closed? }
    reader.define_singleton_method(:read_nonblock) do |length, buffer = nil, exception: true|
      if !writer.guest_writer_closed? && eof? && length > 0
        raise IO::EAGAINWaitReadable if exception
        next :wait_readable
      end
      super(length, buffer, exception: exception)
    end
    reader.define_singleton_method(:read) do |*args|
      # Blocking reads can be the first scheduling point after Thread.start.
      # Leave read_nonblock alone and do not spin when no writer can run.
      while args.first != 0 && !guest_readable?
        unless defined?(GuestProcess::Task) && GuestProcess::Task.suspend { !guest_readable? }
          raise Errno::EAGAIN
        end
      end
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

# These open flags require guest memory. WASI preview1 cannot pass them
# to a host filesystem.
File::Constants::TMPFILE = 0x400000
File::Constants::NOATIME = 0x40000
File::Constants::DIRECT = 0x80000
module GuestMemoryFile
  FLAGS = File::TMPFILE | File::NOATIME | File::DIRECT
  def self.descriptor_flags(mode)
    mode &= ~File::EXCL if mode & File::TMPFILE != 0
    mode & ~FLAGS
  end

  def sysopen(path, mode = "r", perm = 0666)
    return super unless Integer === mode && mode & GuestMemoryFile::FLAGS != 0
    anonymous = mode & File::TMPFILE != 0
    raise Errno::EINVAL if anonymous && (mode & File::WRONLY == 0 || mode & File::CREAT != 0)
    service = anonymous ? "tmpfile" : "memfile"
    path = File.path(path)
    raise Errno::ENOENT if path.empty?
    flags = GuestMemoryFile.descriptor_flags(mode)
    bits = perm.to_int & ~File.umask & 0777
    begin
      File.binwrite("/.service-in", File.absolute_path(path))
      super("/.service-#{service}-%03o" % bits, flags, bits)
    ensure
      File.binwrite("/.service-in", "")
    end
  end
end
IO.singleton_class.prepend(GuestMemoryFile)

module WASIFileOperations
  def initialize(path, *args, **opts)
    mode = args.first || opts[:mode]
    return super unless Integer === mode && mode & GuestMemoryFile::FLAGS != 0 && !(Integer === path)
    raise ArgumentError if args.size > 2
    target = File.path(path)
    perm = args[1] || opts.fetch(:perm, 0666)
    fd = IO.sysopen(target, mode, perm)
    begin
      super(fd, GuestMemoryFile.descriptor_flags(mode), **opts.except(:mode, :perm), path: target)
      self.sync = true if mode & File::DIRECT != 0
    rescue Exception
      IO.new(fd).close rescue nil
      raise
    end
  end

  # WASI preview1 lacks flock. Retry contended locks on the Ruby side so
  # another guest fiber can release its descriptor between attempts.
  def flock(operation)
    flags = Integer.try_convert(operation) or raise TypeError, "expected an integer lock operation"
    super(flags)
  rescue Errno::EINVAL
    mode = case flags & ~File::LOCK_NB
           when File::LOCK_SH then "shared"
           when File::LOCK_EX then "exclusive"
           when File::LOCK_UN then "unlock"
           else raise
           end
    require "go_services"
    flush unless closed?
    loop do
      result = GoServices.request(op: "flock", id: fileno, mode: mode)
      case result["error"]
      when nil then return 0
      when "EAGAIN"
        return false unless (flags & File::LOCK_NB).zero?
        sleep 0.01
      when "EBADF" then raise Errno::EBADF, "flock"
      else raise Errno::ENOTSUP, "flock"
      end
    end
  end

  # WASI has no ownership setter. Preserve existing metadata only when
  # the requested owner and group are already in effect.
  def self.owner_id(value)
    return -1 if nil.equal?(value)
    Integer.try_convert(value) or raise TypeError, "expected an integer owner or group"
  end

  def self.same_owner?(info, uid, gid)
    (uid == -1 || uid == info.uid) && (gid == -1 || gid == info.gid)
  end

  def chown(owner, group)
    uid = WASIFileOperations.owner_id(owner)
    gid = WASIFileOperations.owner_id(group)
    begin
      super(uid, gid)
    rescue Errno::ENOTSUP, Errno::ENOSYS
      raise unless WASIFileOperations.same_owner?(stat, uid, gid)
      0
    end
  end

  def chmod(mode)
    bits = Integer.try_convert(mode) or raise TypeError, "expected an integer mode"
    begin
      super(bits)
    rescue Errno::ENOTSUP, Errno::ENOSYS
      # Atomic replacement may restore the complete st_mode, including
      # the file type. Only accept those extra bits for an exact match.
      return 0 if bits == stat.mode
      raise unless bits.between?(0, 0o7777)
      # Never apply a descriptor change to a replacement at the old path.
      raise unless path && File.identical?(self, path)
      File.chmod(bits, path)
      0
    end
  end

  def stat
    info = super
    # Preview1 omits permissions. The descriptor retains its service name
    # even after Tempfile wraps it in a new File with a different path.
    if info.nlink.zero? && info.file?
      target = File.readlink("/dev/fd/#{fileno}") rescue nil
      if target && (bits = target[%r{\A/\.service-tmpfile-([0-7]{3})\z}, 1])
        info.extend(WASIPathPermissions::GuestStatPermissions)
        info.instance_variable_set(:@guest_permissions, bits.oct)
      end
      return info
    end
    return info unless path && File.identical?(self, path)
    File.stat(path)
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

# WASI resolves an empty relative path to the preopened directory. It
# names no file for Ruby's existence and directory checks.
# Capture the original method directly. A prepend wrapper using super
# recurses after libraries alias and restore a singleton method.
[File.singleton_class, FileTest.singleton_class, FileTest].each do |owner|
  %i[exist? directory?].each do |predicate|
    original = owner.instance_method(predicate)
    owner.define_method(predicate) do |file|
      !(String === file && file.empty?) && original.bind_call(self, file)
    end
    owner.send(:private, predicate) if owner == FileTest
  end
end

# The WASI libc system stub reports success for commands it never runs.
# With guest processes enabled gruby_process.rb replaces this fallback.
module Kernel
  def system(*args)
    options = Hash === args.last ? args.pop : {}
    args.shift if Hash === args.first
    raise ArgumentError, "command argument expected" if args.empty?
    command = Array === args.first ? args.first.first : args.first
    name = String.try_convert(command) or raise TypeError, "expected command"
    raise ArgumentError, "string contains null byte" if name.include?("\0")
    raise Errno::ENOENT, name if options[:exception]
    nil
  end
  module_function :system
end

# Path-based chmod on private guest files. The service declines mounted
# storage. Special bits are metadata only.
module WASIPathPermissions
  # Inode lookups must not recursively open the permissions service.
  RAW_STAT = File.method(:stat)

  {chown: :stat, lchown: :lstat}.each do |operation, query|
    define_method(operation) do |owner, group, *files|
      uid = WASIFileOperations.owner_id(owner)
      gid = WASIFileOperations.owner_id(group)
      begin
        super(uid, gid, *files)
      rescue Errno::ENOTSUP, Errno::ENOSYS, NotImplementedError
        files.each do |file|
          raise unless WASIFileOperations.same_owner?(public_send(query, file), uid, gid)
        end
        files.size
      end
    end
  end

  def chmod(mode, *files)
    super
  rescue Errno::ENOSYS, Errno::ENOTSUP
    require "go_services"
    files.each do |file|
      path = File.absolute_path(file)
      # FileUtils copies st_mode, including the source file type.
      bits = mode.to_int
      if bits > 0o7777 && (bits & ~0o7777) == (File.stat(path).mode & ~0o7777)
        bits &= 0o7777
      end
      result = GoServices.request(op: "chmod", payload: path, id: bits)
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
    WASIPathPermissions.snapshot(super, file)
  end

  def lstat(file)
    info = super
    info.symlink? ? info : WASIPathPermissions.snapshot(info, file)
  end

  def self.snapshot(info, file)
    if (bits = lookup(file))
      info.extend(GuestStatPermissions)
      info.instance_variable_set(:@guest_permissions, bits)
    end
    info
  end

  {readable?: 0o400, writable?: 0o200, executable?: 0o100}.each do |predicate, bit|
    define_method(predicate) do |file|
      bits = WASIPathPermissions.lookup(file) if @gruby_guest_modes
      bits ? (bits & bit) != 0 : super(file)
    end
  end

  FLAGS = {setuid?: 0o4000, setgid?: 0o2000, sticky?: 0o1000,
           world_readable?: 0o004, world_writable?: 0o002}.freeze

  def self.permission(bits, bit)
    return (bits & bit) != 0 if bit >= 0o1000
    bits & 0o777 unless (bits & bit).zero?
  end

  FLAGS.each do |predicate, bit|
    define_method(predicate) do |file|
      bits = WASIPathPermissions.lookup(file)
      bits ? WASIPathPermissions.permission(bits, bit) : super(file)
    end
  end

  module GuestStatPermissions
    FLAGS.each do |predicate, bit|
      define_method(predicate) { WASIPathPermissions.permission(mode, bit) }
    end
    def mode = (super & ~0o7777) | @guest_permissions
    def readable? = (mode & 0o400) != 0
    def writable? = (mode & 0o200) != 0
    def executable? = (mode & 0o100) != 0
  end

  def self.lookup(file)
    if IO === file
      path = File.readlink("/dev/fd/#{file.fileno}")
      return unless File.identical?(file, path)
    else
      path = File.absolute_path(file)
    end
    # Avoid loading JSON during require, and preserve non-UTF-8 filenames.
    begin
      File.binwrite("/.service-in", path)
      bits = File.binread("/.service-out")
      Integer(bits, 10) unless bits == "null"
    ensure
      File.binwrite("/.service-in", "")
    end
  rescue SystemCallError
    nil
  end

  module StatConstructor
    def new(path)
      WASIPathPermissions.snapshot(super, path)
    end
  end
  File::Stat.singleton_class.prepend(StatConstructor)
end
File.singleton_class.prepend(WASIPathPermissions)

class File
  def self.mkfifo(path, mode = 0o666)
    require "gruby_fifo"
    GuestFIFO.create(File.path(path), mode)
  end
end

# Preview1 exposes directory descriptors but no process-wide fchdir.
# Only follow the VM's descriptor path when it still names the same inode.
module WASIDirectoryChange
  def fchdir(fd, &block)
    number = Integer.try_convert(fd) or raise TypeError, "expected a file descriptor"
    io = IO.for_fd(number, autoclose: false)
    raise Errno::ENOTDIR unless io.stat.directory?
    path = File.readlink("/dev/fd/#{number}")
    raise Errno::ENOENT unless File.identical?(io, path)
    return chdir(path) unless block
    chdir(path) { block.call }
  end
end
Dir.singleton_class.prepend(WASIDirectoryChange)
