# WASI preview1 has no FIFO file type. A private MemFS inode gives the
# name normal link, rename and unlink semantics. Bytes flow through an
# anonymous guest pipe, so reopening a drained FIFO cannot replay them.
require "go_services"

module GuestFIFO
  @nodes = {}

  def self.create(path, mode)
    bits = Integer.try_convert(mode) or raise TypeError, "expected an integer mode"
    raise Errno::ENOENT if path.empty?
    raise ArgumentError, "path name contains null byte" if path.include?("\0")
    result = GoServices.request(op: "mkfifo", payload: File.absolute_path(path), id: bits & 0o7777 & ~File.umask)
    raise Errno.const_get(result["error"]), path if result["error"]
    File.instance_variable_set(:@gruby_guest_modes, true)
    info = File.stat(path)
    @nodes[[info.dev, info.ino]] = Channel.new
    0
  end

  def self.node(info)
    @nodes[[info.dev, info.ino]]
  end

  def self.lookup(path)
    return if @nodes.empty?
    node(WASIPathPermissions::RAW_STAT.call(path))
  rescue SystemCallError, TypeError
    # Leave descriptors, conversion objects and invalid paths to CRuby.
    nil
  end

  def self.forget(info)
    @nodes.delete([info.dev, info.ino]) if info && info.nlink == 1
  end

  # A single reader and writer may rendezvous in either order. Never
  # block the host when the cooperative guest scheduler has no peer.
  class Channel
    def open(writing, nonblock)
      index = writing ? 1 : 0
      raise Errno::ENXIO if writing && nonblock && (!@ends || @ends.all?(&:closed?))
      if !@ends || @ends.all?(&:closed?)
        @ends = IO.pipe
        @opened = [false, false]
      end
      raise Errno::EBUSY if @opened[index]
      raise Errno::ENXIO if writing && nonblock && !@opened[0]
      @opened[index] = true
      begin
        until nonblock || @opened[1-index]
          unless defined?(GuestProcess::Task) && GuestProcess::Task.suspend { !@opened[1-index] }
            raise Errno::EAGAIN
          end
        end
        @ends[index]
      rescue Exception
        @opened[index] = false
        @ends.each(&:close) unless @opened.any?
        raise
      end
    end

    def close(endpoint)
      endpoint.close unless endpoint.closed?
      @ends.each(&:close) unless @opened.all?
      @ends = @opened = nil if @ends.all?(&:closed?)
    end
  end

  module Stat
    def pipe? = true
    def file? = false
    def ftype = "fifo"
    def mode = (super & 0o7777) | 0o010000
  end

  module Metadata
    def snapshot(info, file)
      super.tap { |stat| stat.extend(Stat) if GuestFIFO.node(stat) }
    end
  end
  WASIPathPermissions.singleton_class.prepend(Metadata)

  module Predicates
    def pipe?(file)
      io = IO.try_convert(file)
      return io.stat.pipe? if Endpoint === io
      !!GuestFIFO.lookup(file) || super
    end

    def file?(file)
      super && !(Endpoint === IO.try_convert(file)) && !GuestFIFO.lookup(file)
    end
  end
  File.singleton_class.prepend(Predicates)
  FileTest.singleton_class.prepend(Predicates)

  module Paths
    def unlink(*paths, **options)
      # Preserve CRuby's multi-path handling and recursive deletion.
      entries = paths.filter_map do |path|
        info = lstat(path)
        info if info.pipe?
      rescue SystemCallError
        nil
      end
      super.tap { entries.each { |info| GuestFIFO.forget(info) } }
    end
    alias delete unlink

    def ftype(path)
      lstat(path).ftype
    end

    def read(path, *args, **opts)
      return super unless GuestFIFO.lookup(path)
      raise Errno::ESPIPE if args.size > 1
      open(path, "r", **opts) { |io| io.read(*args) }
    end

    def binread(path, *args)
      return super unless GuestFIFO.lookup(path)
      raise Errno::ESPIPE if args.size > 1
      open(path, "rb") { |io| io.read(*args) }
    end

    def write(path, data, *offset, **opts)
      return super unless GuestFIFO.lookup(path)
      raise Errno::ESPIPE unless offset.empty?
      open(path, "w", **opts) { |io| io.write(data) }
    end

    def binwrite(path, data, *offset, **opts)
      return super unless GuestFIFO.lookup(path)
      raise Errno::ESPIPE unless offset.empty?
      open(path, "wb", **opts) { |io| io.write(data) }
    end
  end
  File.singleton_class.prepend(Paths)

  module Endpoint
    def path = @fifo_path.dup
    alias to_path path
    def stat = @fifo_stat
    def close
      return if closed?
      super
    ensure
      @fifo.close(@endpoint) if @endpoint && !@endpoint.closed?
    end
    def guest_readable? = @endpoint.guest_readable?
    def guest_writable? = @endpoint.guest_writable?
    def read_nonblock(...) = @endpoint.read_nonblock(...)
    def write_nonblock(...) = @endpoint.write_nonblock(...)
    def read(...) = @endpoint.read(...)
    def seek(*) = raise(Errno::ESPIPE)
    def rewind = raise(Errno::ESPIPE)
    def pos = raise(Errno::ESPIPE)
    alias tell pos
  end

  module Open
    def initialize(path, *args, **opts)
      return super if Integer === path || !(@fifo = GuestFIFO.lookup(path))
      mode = args.first || opts[:mode] || "r"
      if Integer === mode
        raise Errno::EEXIST if mode & File::EXCL != 0
        raise Errno::ENOTSUP if mode & File::RDWR == File::RDWR
        writing = mode & File::WRONLY != 0
        nonblock = mode & File::NONBLOCK != 0
      else
        raise Errno::EEXIST if mode.include?("x")
        raise Errno::ENOTSUP if mode.include?("+")
        writing = mode.start_with?("w", "a")
        nonblock = false
      end
      @fifo_path = File.path(path).dup
      @fifo_stat = File.stat(path)
      raise Errno::EACCES unless writing ? @fifo_stat.writable? : @fifo_stat.readable?
      @endpoint = @fifo.open(writing, nonblock)
      begin
        fd = IO.instance_method(:fileno).bind_call(@endpoint)
        super(fd, writing ? "w" : "r", **opts.except(:mode), autoclose: false)
        binmode if String === mode && mode.include?("b")
        self.sync = true if writing
        extend Endpoint
      rescue Exception
        @fifo.close(@endpoint)
        raise
      end
    end
  end
  File.prepend(Open)
end
