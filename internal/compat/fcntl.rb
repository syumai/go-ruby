# WASI has no kernel pipes. The guest IO.pipe implementation handles
# these commands using the numbers reserved by musl's fcntl.h.
require "fcntl.so"
module Fcntl
  F_SETPIPE_SZ = 1031 unless const_defined?(:F_SETPIPE_SZ, false)
  F_GETPIPE_SZ = 1032 unless const_defined?(:F_GETPIPE_SZ, false)
end

module Fcntl
  F_GETLK = 5
  F_SETLK = 6
  F_SETLKW = 7
  F_RDLCK = 0
  F_WRLCK = 1
  F_UNLCK = 2
end

# MemFS lock owners are guest processes. A block fork snapshots the table
# while the parent is suspended. Its locks remain visible to the child,
# which cannot modify them. Child locks disappear with the child VM.
module GuestRecordLocks
  include Fcntl
  # wasm32-wasi struct flock: short, short, padding, off_t, off_t, pid_t.
  FORMAT = "s<s<x4q<q<l<x4"
  LIMIT = 1 << 63
  Entry = Struct.new(:first, :limit, :type, :pid, :handle)
  TABLE = {}

  def self.release(io)
    return if TABLE.empty? || io.closed?
    info = IO.instance_method(:stat).bind_call(io)
    key = [info.dev, info.ino]
    rows = TABLE[key] or return
    rows.delete_if { |row| row.pid == Process.pid }
    TABLE.delete(key) if rows.empty?
  rescue IOError, SystemCallError
    # Closing a stream without a file stat must still reach IO#close.
  end

  def self.apply(io, cmd, buffer)
    require "weakref"
    data = String.try_convert(buffer) or raise TypeError, "expected packed struct flock"
    raise Errno::EINVAL if data.bytesize < 32
    type, whence, offset, length = data.unpack(FORMAT)
    raise Errno::EINVAL unless [F_RDLCK, F_WRLCK, F_UNLCK].include?(type)
    raise Errno::EINVAL if cmd == F_GETLK && type == F_UNLCK
    info = io.stat
    raise Errno::ENOTSUP unless info.file? && WASIPathPermissions.lookup(io)
    if cmd != F_GETLK && type != F_UNLCK
      access = type == F_RDLCK ? O_RDONLY : O_WRONLY
      raise Errno::EBADF if io.fcntl(F_GETFL) & access == 0
    end
    base = case whence
           when IO::SEEK_SET then 0
           when IO::SEEK_CUR then io.pos
           when IO::SEEK_END then info.size
           else raise Errno::EINVAL
           end
    first = base + offset
    limit = length.zero? ? LIMIT : first + length
    first, limit = limit, first if length.negative?
    raise Errno::EINVAL if first < 0
    raise Errno::EOVERFLOW if first >= LIMIT || limit > LIMIT

    key = [info.dev, info.ino]
    pid = Process.pid
    rows = TABLE[key] || []
    rows.delete_if { |row| row.pid == pid && (!row.handle.weakref_alive? || row.handle.closed?) }
    conflict = rows.find do |row|
      row.pid != pid && row.first < limit && first < row.limit &&
        type != F_UNLCK && (type == F_WRLCK || row.type == F_WRLCK)
    end
    if cmd == F_GETLK
      if conflict
        size = conflict.limit == LIMIT ? 0 : conflict.limit - conflict.first
        data.bytesplice(0, 32, [conflict.type, IO::SEEK_SET, conflict.first, size, conflict.pid].pack(FORMAT))
      else
        data.bytesplice(0, 2, [F_UNLCK].pack("s<"))
      end
      return 0
    end
    # The only competing process is a suspended ancestor.
    raise Errno::EDEADLK if conflict && cmd == F_SETLKW
    raise Errno::EAGAIN if conflict

    updated = []
    rows.each do |row|
      if row.pid != pid || row.limit <= first || limit <= row.first
        updated << row
      else
        updated << row.dup.tap { |part| part.limit = first } if row.first < first
        updated << row.dup.tap { |part| part.first = limit } if limit < row.limit
      end
    end
    updated << Entry.new(first, limit, type, pid, WeakRef.new(io)) unless type == F_UNLCK
    updated.empty? ? TABLE.delete(key) : TABLE[key] = updated.sort_by!(&:first)
    0
  end

  module Operations
    def fcntl(command, *args)
      return super unless [Fcntl::F_GETLK, Fcntl::F_SETLK, Fcntl::F_SETLKW].include?(command)
      raise ArgumentError unless args.size == 1
      GuestRecordLocks.apply(self, command, args.first)
    end

    def close
      GuestRecordLocks.release(self)
      super
    end
  end
end
IO.prepend(GuestRecordLocks::Operations)

module Fcntl
  F_PREALLOCATE = 42
  F_ALLOCATECONTIG = 2
  F_ALLOCATEALL = 4
  F_ALLOCATEPERSIST = 8
  F_PEOFPOSMODE = 3
  F_DUPFD = 0
  F_DUPFD_CLOEXEC = 1030
  F_DUP2FD = 10
  F_DUP2FD_CLOEXEC = 18
end

module GuestDescriptors
  # GuestProcess gives pipes synthetic fileno values for redirection.
  # The WASI descriptor table only accepts the underlying IO number.
  DESCRIPTOR = IO.instance_method(:fileno)
  COMMANDS = {
    Fcntl::F_DUPFD => "dupfd", Fcntl::F_DUPFD_CLOEXEC => "dupfd",
    Fcntl::F_DUP2FD => "dup2", Fcntl::F_DUP2FD_CLOEXEC => "dup2_cloexec",
    Fcntl::F_GETFD => "getfd", Fcntl::F_SETFD => "setfd"
  }.freeze

  # Darwin fstore_t: flags, position mode, offset, length, bytes allocated.
  # Guest memory has no physical volume offsets.
  def self.preallocate(io, buffer)
    data = String.try_convert(buffer) or raise TypeError, "expected packed fstore_t"
    raise Errno::EINVAL if data.bytesize < 32
    raise FrozenError, "frozen fstore_t" if data.frozen?
    flags, position, offset, length = data.unpack("L<l<q<q<")
    supported = Fcntl::F_ALLOCATECONTIG | Fcntl::F_ALLOCATEALL | Fcntl::F_ALLOCATEPERSIST
    raise Errno::EINVAL unless (flags & ~supported).zero? && length.positive?
    raise Errno::ENOTSUP unless position == Fcntl::F_PEOFPOSMODE
    raise Errno::EINVAL unless offset.zero?
    raise Errno::EFBIG if length > 64 << 20
    raise Errno::ENOTSUP if IO::GuestPipe === io
    require "go_services"
    result = GoServices.request(op: "fcntl", mode: "preallocate", id: DESCRIPTOR.bind_call(io), target: length)
    raise Errno.const_get(result["error"]) if result["error"]
    data.bytesplice(24, 8, [result.fetch("value")].pack("q<"))
    0
  end

  def fcntl(command, *args)
    if command == Fcntl::F_PREALLOCATE
      raise ArgumentError unless args.size == 1
      return GuestDescriptors.preallocate(self, args.first)
    end
    op = COMMANDS[command]
    return super unless op
    fd = DESCRIPTOR.bind_call(self)
    return super if fd < 4
    raise ArgumentError if args.size > 1
    number = case arg = args.first
             when true then 1
             when false, nil then 0
             else Integer.try_convert(arg)
             end
    raise TypeError, "expected descriptor or flags" unless number
    raise RangeError, "descriptor or flags outside int range" unless number.between?(-2147483648, 2147483647)
    require "go_services"
    result = GoServices.request(op: "fcntl", mode: op, id: fd, target: number)
    raise Errno.const_get(result["error"]) if result["error"]
    result.fetch("value")
  end

  def close_on_exec?
    return super if DESCRIPTOR.bind_call(self) < 4
    fcntl(Fcntl::F_GETFD) & Fcntl::FD_CLOEXEC != 0
  end

  def close_on_exec=(value)
    return super if DESCRIPTOR.bind_call(self) < 4
    fcntl(Fcntl::F_SETFD, value ? Fcntl::FD_CLOEXEC : 0)
    nil
  end
end
IO.prepend(GuestDescriptors)
