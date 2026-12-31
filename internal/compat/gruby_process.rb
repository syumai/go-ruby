# Opt-in single-threaded process support for Wasm scripts.
RubyVM.keep_script_lines = true
# Prism's default load path discards script lines. compile_file honors
# keep_script_lines, so blocks in required files survive for Ractor.new
# even if the source is replaced or deleted after loading.
class RubyVM::InstructionSequence
  unless respond_to?(:load_iseq, true)
    def self.load_iseq(path)
      compile_file(path) if RubyVM.keep_script_lines
    end
  end
end

module GuestProcess
  @pending = {}
  @serial = 10000
  def self.pending?(pid) = @pending.key?(pid)
  def self.serial = (@serial += 1)

  def self.run(code, input = '', cwd = nil, relay: nil, &on_message)
    require "go_services"
    listeners = BasicSocket::BINDINGS[:tcp].select { |_, s| s.respond_to?(:enqueue, true) && s.respond_to?(:accept) } if defined?(BasicSocket::BINDINGS)
    reply = if relay
      relay.run(code, input, cwd)
    elsif on_message || (listeners && !listeners.empty?)
      require_relative "gruby_socket/parent"
      SocketRelay.new(listeners || {}, &on_message).run(code, input, cwd)
    else
      GoServices.request(op: "ruby", cwd: cwd, stdin: [input].pack("m0"), payload: [code].pack("m0"))
    end
    raise IOError, reply["error"] if reply["error"]
    %w[stdout stderr extra].each { |key| reply[key] = reply.fetch(key).unpack1("m0") }
    reply
  end

  # An explicit Ruby script in a temporary working directory may depend
  # on its siblings. Copy a bounded snapshot, without following symlinks
  # or exposing parent file descriptors, mounted data or the host shell.
  Snapshot = Struct.new(:setup, :root, :original)
  def self.temporary_tree(cwd)
    root = File.realpath(cwd)
    return Snapshot.new("") unless root.start_with?("/tmp/")
    # Commands such as bundle exec find a project by walking up from
    # a subdirectory. Never include the shared /tmp directory itself.
    project = root
    while project.start_with?("/tmp/")
      manifest = File.join(project, "Gemfile")
      if File.file?(manifest) && !File.symlink?(manifest)
        root = project
        break
      end
      project = File.dirname(project)
    end
    original = {}
    setup = +"require 'fileutils'\n"
    setup << "FileUtils.mkdir_p(#{root.dump})\n"
    queue = [root]
    remaining = 512
    until queue.empty?
      dir = queue.pop
      Dir.each_child(dir) do |name|
        raise IOError, "too many guest files" if (remaining -= 1) < 0
        path = File.join(dir, name)
        stat = File.lstat(path)
        if stat.symlink?
          setup << "File.symlink(#{File.readlink(path).dump}, #{path.dump})\n"
        elsif stat.directory?
          queue << path
          setup << "FileUtils.mkdir_p(#{path.dump})\n"
        elsif stat.file?
          raise IOError, "guest file too large" if stat.size > 262144
          original[path.b] = File.binread(path)
          data = original[path.b].unpack1("H*")
          setup << "File.binwrite(#{path.dump}, [#{data.dump}].pack('H*'))\n"
        end
        raise IOError, "guest snapshot too large" if setup.bytesize > 524288
      end
    end
    Snapshot.new(setup, root.b, original)
  end

  # Only publish directories and regular files. Keep changes made by
  # the parent while a deferred child was pending. A renamed temporary
  # file replaces the directory entry without writing through hard links.
  def self.publish(snapshot, files)
    root = snapshot.root
    return unless root && files && File.directory?(root) && File.realpath(root).b == root
    directories = {root => true}
    files.each do |entry|
      path = File.join(root, entry.fetch("Name").unpack1("m0"))
      parent = File.dirname(path)
      next unless directories[parent] && !File.symlink?(path)
      unless entry["Data"]
        Dir.mkdir(path) unless File.exist?(path)
        directories[path] = true if File.directory?(path)
        next
      end
      data = entry["Data"].unpack1("m0")
      before = snapshot.original[path]
      next if data == before
      if before
        next unless File.file?(path) && File.size(path) == before.bytesize && File.binread(path) == before
        tmp = File.join(parent, ".gruby-child-#{serial}")
        File.open(tmp, "wbx", File.stat(path).mode & 0o777) do |io|
          begin
            io.write(data)
            io.close
            File.rename(tmp, path)
          ensure
            File.unlink(tmp) if File.exist?(tmp)
          end
        end
      elsif !File.exist?(path)
        File.open(path, "wbx") { |io| io.write(data) }
      end
    end
  end

  # The packaged RDoc library writes its index directly into the guest FS.
  # No shell expansion, PATH lookup or host process is involved.
  def self.rdoc(args, cwd)
    if args.length == 1
      raise Errno::ENOENT, "rdoc" if args.first.match?(/[;&|<>$`\n]/)
      require "shellwords"
      args = Shellwords.split(args.first)
    end
    require "stringio"
    original = [$stdout, $stderr]
    out, err = StringIO.new, StringIO.new
    status = 0
    begin
      $stdout, $stderr = out, err
      Dir.chdir(cwd) do
        require "rdoc"
        require "rdoc/rdoc"
        RDoc::RDoc.new.document(args.drop(1))
      end
    rescue SystemExit => e
      status = e.status
    rescue LoadError => e
      raise Errno::ENOENT, "rdoc" if e.path == "rdoc"
      err.puts e.full_message
      status = 1
    rescue StandardError => e
      err.puts e.full_message
      status = 1
    ensure
      $stdout, $stderr = original
    end
    { "stdout" => out.string, "stderr" => err.string, "status" => status }
  end

  # Kernel.load discards main-script DATA. Let CRuby's lexer distinguish a
  # real end marker from one inside a heredoc or a multiline string. Its
  # line reader leaves this file positioned at the first payload byte.
  def self.load_main(path)
    if File.file?(path)
      file = File.open(path, "r")
      begin
        if file.each_line("\n", 8192).any? { |line| line.b.start_with?("__END__") }
          require "ripper"
          file.rewind
          lexer = Ripper.new(file, path)
          lexer.parse
          Object.const_set(:DATA, file) if lexer.end_seen?
        end
      ensure
        file.close unless defined?(::DATA) && ::DATA.equal?(file)
      end
    end
    load path
  end

  # Resolve -S after entering the child's guest filesystem and cwd. Only
  # the Ruby loader consumes the result, never a host command interpreter.
  def self.script_path(name)
    return name if name.include?("/")
    search = ENV["RUBYPATH"] || ENV["PATH"] || "/usr/local/lib/ruby/libexec"
    search.split(File::PATH_SEPARATOR, -1).each do |dir|
      path = dir.empty? ? name : File.join(dir, name)
      return path if File.file?(path)
    end
    name
  end

  # Only VM-private files accept chmod. No execution of host utilities.
  def self.chmod(args, cwd)
    raise Errno::ENOENT, cwd unless File.directory?(cwd)
    mode, *paths = args
    errors = +""
    begin
      raise ArgumentError, "missing operand" if paths.empty?
      paths.each do |name|
        path = File.absolute_path(name, cwd)
        bits = if /\A[0-7]{1,4}\z/.match?(mode)
          mode.oct
        else
          current = File::Stat.new(path).mode & 0o7777
          mode.split(",", -1).each do |clause|
            match = /\A([ugoa]*)([+=-])([rwxst]*)\z/.match(clause)
            raise ArgumentError, "invalid mode" unless match
            who, op, perms = match.captures
            mask = 0
            mask |= 0o4700 if who.match?(/[ua]/)
            mask |= 0o2070 if who.match?(/[ga]/)
            mask |= 0o1007 if who.match?(/[oa]/)
            mask = 0o7777 & ~File.umask if who.empty?
            value = {"r"=>0o444, "w"=>0o222, "x"=>0o111, "s"=>0o6000, "t"=>0o1000}
              .sum { |letter, flag| perms.include?(letter) ? flag : 0 } & mask
            current &= ~mask if op == "="
            current = op == "-" ? current & ~value : current | value
          end
          current
        end
        File.chmod(bits, path)
      rescue SystemCallError => e
        errors << "chmod: #{e.message}\n"
      end
    rescue ArgumentError => e
      errors << "chmod: #{e.message}\n"
    end
    {"stdout"=>"", "stderr"=>errors, "extra"=>"", "status"=>errors.empty? ? 0 : 1}
  end

  # Recognize literal argv only. A semicolon in a quoted -e script is
  # data, but an unquoted separator would need a shell. Never spawn one.
  def self.literal_argv(command)
    raise ArgumentError, "command contains null byte" if command.include?("\0")
    unless /\A(?:[^'"\\;&|<>$`\n]|'[^']*'|"(?:[^"\\$`]|\\.)*"|\\.)*\z/.match?(command)
      raise Errno::ENOENT, "shell"
    end
    require "shellwords"
    Shellwords.split(command)
  end

  def self.execute(args, input, fd, cwd = Dir.pwd, snapshot: nil, relay: nil)
    env = ENV.to_h
    env.update(args.shift) if Hash === args.first
    # A bounded subset of shell builtins operates on guest strings only.
    # No PATH lookup, command substitution, shell, or host environment.
    if args.length == 1 && String === args.first &&
        (match = /\Aexit(?:[ \t]+([+-]?\d+))?[ \t]*\z/.match(args.first))
      raise Errno::ENOENT, cwd unless File.directory?(cwd)
      return {"stdout"=>"", "stderr"=>"", "extra"=>"", "status"=>match[1].to_i & 255}
    end
    if args.length == 1 && String === args.first && /\A(?:echo|chmod|:)(?:[ \t]|\z)/.match?(args.first)
      require "shellwords"
      command = args.first
      raise Errno::ENOENT, "shell" if command.match?(/[;&|<>`\n]/)
      args = Shellwords.split(command)
      if command.include?("$")
        match = /\Aecho[ \t]+\$([A-Za-z_]\w*)\z/.match(command)
        raise Errno::ENOENT, "shell" unless match
        args = ["echo", *env[match[1]].to_s.split]
      end
    end
    if args == ["stty -a"] && defined?(PTY) && PTY.controlling
      mode = PTY.controlling.mode
      flags = [mode.echo? ? "echo" : "-echo", mode.canonical ? "icanon" : "-icanon"]
      output = "intr = ^C; min = #{mode.min}; time = #{(mode.time * 10).to_i}; #{flags.join(" ")}\n"
      return {"stdout"=>output, "stderr"=>"", "extra"=>"", "status"=>0}
    end
    if args == ["make"] && File.file?(File.join(cwd, ".gruby-make.json"))
      require_relative "gruby_prebuilt"
      begin
        GrubyPrebuilt.verify(cwd)
        return {"stdout"=>"", "stderr"=>"", "extra"=>"", "status"=>0}
      rescue LoadError, KeyError, JSON::ParserError, SystemCallError => error
        return {"stdout"=>"", "stderr"=>error.message + "\n", "extra"=>"", "status"=>1}
      end
    end
    if args.first == "git"
      require_relative "gruby_git"
      return Git.run(args.drop(1), cwd)
    end
    return chmod(args.drop(1), cwd) if args.first == "chmod"
    if args.first == "echo" || args.first == ":"
      raise Errno::ENOENT, cwd unless File.directory?(cwd)
      output = args.first == "echo" ? args.drop(1).join(" ") + "\n" : ""
      return {"stdout"=>output, "stderr"=>"", "extra"=>"", "status"=>0}
    end
    if args.length == 1 && String === args.first && %r{\A(?:/usr/local/bin/)?ruby[ \t]}.match?(args.first)
      args = literal_argv(args.first)
    end
    exe = args.shift
    raise Errno::ENOENT, exe.to_s unless ["ruby", "/usr/local/bin/ruby"].include?(exe)
    preload = []
    # Bundler propagates setup through RUBYOPT. Only honor preload
    # options that refer to files inside the guest.
    # The base reactor boots without RubyGems or diagnostic plugins.
    # --disable=all additionally suppresses inherited Ruby options.
    switches = args.take_while { |arg| String === arg && arg.start_with?("-") && arg != "--" && arg != "-" }
    if env["RUBYOPT"] && !switches.intersect?(%w[--disable=all --disable=rubyopt])
      require "shellwords"
      options = Shellwords.split(env["RUBYOPT"])
      options.each do |option|
        preload << option.delete_prefix("-r") if option.start_with?("-r") && option.size > 2
      end
    end
    paths = []
    source = []
    search = false
    setup = +"ENV.update(#{env.inspect})\n"
    snapshot ||= temporary_tree(cwd)
    setup << snapshot.setup
    # Ruby -ropenssl reads its configuration before the script starts.
    # Carry an explicitly named temporary guest file, never its siblings.
    if (config = env["OPENSSL_CONF"]) && String === config
      file = File.expand_path(config, cwd)
      if file.start_with?("/tmp/") && File.file?(file) && File.realpath(file) == file
        bytes = File.binread(file, 65536) || "".b
        raise IOError, "guest TLS configuration too large" if bytes.bytesize > 65535
        setup << "require 'fileutils'\nFileUtils.mkdir_p(#{File.dirname(file).dump})\n"
        setup << "File.binwrite(#{file.dump}, [#{bytes.unpack1("H*").dump}].pack('H*'))\n"
      end
    end
    setup << "Dir.chdir(#{cwd.dump})\n"
    setup << "GuestProcess.fd = #{Integer(fd)}\n" if fd
    while (arg = args.first) && arg != "-" && arg.start_with?("-")
      args.shift
      case arg
      when "--" then break
      when "-S" then search = true
      when "-w" then setup << "$VERBOSE = true\n"
      when "-W0" then setup << "$VERBOSE = nil\n"
      when "--disable=gems", "--disable-gems", "--disable=all", "--disable=rubyopt" then next
      when "-v"
        setup << "puts RUBY_DESCRIPTION; $VERBOSE = true\n"
        source << "nil" if args.empty?
      when "--version"
        source << "puts RUBY_DESCRIPTION"
        break
      when "--help"
        source << 'puts "Usage: ruby [-w] [-S] [-Ipath] [-rlibrary] [-e code] [script] [args]"'
      when /\A-([Ire])(.*)\z/m
        target = {"I"=>paths,"r"=>preload,"e"=>source}.fetch($1)
        target << ($2.empty? ? args.shift : $2)
      else raise ArgumentError, "unsupported Ruby option #{arg}"
      end
    end
    # A lone dash consumes the script slot. The rest belongs to ARGV,
    # including option-looking strings or numbers after stdin.
    path = source.empty? ? args.shift : "-e"
    path = nil if path == "-"
    paths = paths.flat_map { |path| path.split(File::PATH_SEPARATOR) }
    paths.concat(env.fetch("RUBYLIB", "").to_s.split(File::PATH_SEPARATOR))
    setup << "$LOAD_PATH.unshift(*#{paths.inspect})\nARGV.replace(#{args.inspect})\n"
    setup << "$0 = #{(path || "-").dump}\n"
    setup << "$0 = GuestProcess.script_path($0)\n" if search && source.empty? && path
    preload.each { |lib| setup << "require #{lib.dump}\n" }
    if source.empty? && path
      setup << (search ? "GuestProcess.load_main(File.absolute_path($0))" : "GuestProcess.load_main($0)")
    else
      script = source.empty? ? input : source.join("\n")
      setup << "eval(#{script.dump}.force_encoding('UTF-8'), TOPLEVEL_BINDING, $0)"
    end
    result = run(setup, path ? input : '', snapshot.root, relay: relay)
    publish(snapshot, result.delete('files'))
    result
  end

  class << self
    attr_accessor :fd
  end

  # A guest child is deferred until waited for, its input closes, or the
  # cooperative scheduler runs a task queued by a nonblocking wait.
  class Child
    attr_reader :result, :error
    def initialize(writer, &run)
      @writer, @run = writer, run
    end
    def done? = !@run
    def running? = @running
    def schedule
      return if @scheduled || running? || done? || (@writer && !@writer.closed?)
      @scheduled = true
      Task.new { complete }
    end
    def complete(signal = nil)
      return if done? || running?
      @running = true
      begin
        @result = @run.call(signal)
      rescue Exception => e
        @error = e
      ensure
        @running = false
        @writer = @run = nil
      end
    end
  end

  def self.schedule_child(&block)
    pid = serial
    child = @pending[pid] = Child.new(nil, &block)
    child.schedule
    pid
  end

  def self.cancel(pid, signal)
    child = @pending.fetch(pid) { raise Errno::ESRCH }
    raise Errno::ENOTSUP if signal == 15 && !(defined?(ForkJob) && ForkJob === child)
    raise Errno::ENOTSUP if child.running?
    child.complete(signal)
  end

  # Normalize standard output descriptors before spawn looks for an
  # additional pipe. Never pass numeric descriptors to the host.
  def self.output_options(args)
    raw = Hash === args.last ? args.pop : {}
    opts = {}
    raw.each do |key, value|
      keys = Array === key && !key.empty? && key.all? { |k| [1, 2, :out, :err].include?(k) } ? key : [key]
      keys.each do |name|
        name = :out if name == 1
        name = :err if name == 2
        raise ArgumentError, "duplicate output redirection" if opts.key?(name)
        opts[name] = value
      end
    end
    opts
  end

  def self.spawn(args)
    opts = output_options(args)
    cwd = File.expand_path(opts.fetch(:chdir, Dir.pwd))
    input = opts[:in]
    extra = opts.keys.reject { |key| Symbol === key }
    raise ArgumentError, "unsupported redirection" if extra.size > 1
    dest = opts[extra.first]
    snapshot = temporary_tree(cwd) unless args[Hash === args.first ? 1 : 0] == "git"
    source = input.take_child_end if IO::GuestPipe === input
    streams = [[opts[:out] || $stdout, "stdout"], [opts[:err] || $stderr, "stderr"], [dest, "extra"]]
    copies = {}
    streams.each do |io, _|
      copies[io] ||= io.take_child_end if IO::GuestPipe === io
    end
    files = {}
    streams.each do |io, _|
      files[io] = File.expand_path(io) if String === io
    end
    pid = serial
    writer = input&.instance_variable_get(:@guest_writer)
    child = @pending[pid] = Child.new(writer) do |signal|
      next -signal if signal
      data = source ? source.read : input ? input.string : ""
      result = execute(args, data, dest&.fileno, cwd, snapshot: snapshot)
      contents = {}
      streams.each do |io, key|
        io = copies.fetch(io, io)
        next unless io
        if files.key?(io)
          (contents[files[io]] ||= +"".b) << result[key]
          next
        end
        defined?(StringIO) && StringIO === io ? io.string << result[key] : io.write(result[key])
      end
      contents.each { |path, bytes| File.binwrite(path, bytes) unless path == File::NULL }
      result["status"] & 255
    ensure
      source&.close
      copies.each_value(&:close)
    end
    if writer
      writer.define_singleton_method(:close) do
        unless closed?
          super()
          child.complete
        end
      end
    end
    pid
  end

  def self.wait(pid, flags, publish: true)
    pid = Integer.try_convert(pid) or raise TypeError, "expected an integer pid"
    flags = 0 if nil.equal?(flags)
    flags = Integer.try_convert(flags) or raise TypeError, "expected integer flags"
    raise ArgumentError, "unsupported guest wait flags" unless (flags & ~Process::WNOHANG).zero?
    if pid == -1
      pid = @pending.find { |_, job| job.done? }&.first || @pending.each_key.first
    end
    child = @pending.fetch(pid) { raise Errno::ECHILD }
    if !flags.zero? && !child.done?
      child.schedule
      GrubyExtension.__exchange_status(nil) if publish
      return nil
    end
    while child.running?
      raise ThreadError, "child still running" unless Task.suspend { child.running? }
    end
    child.complete
    raise Errno::ECHILD unless @pending.delete(pid)
    raise child.error if child.error
    status = GrubyExtension.__guest_status(pid, child.result)
    GrubyExtension.__exchange_status(status) if publish
    [pid, status]
  end

  # Keep CRuby's Thread object for identity, name and thread-local data.
  # WASI has no native scheduler, so run the actual block in a Fiber.
  class Task < Thread
    @ready = []
    @live = []
    class << self
      # Preserve Thread's allocator before installing Thread.new below.
      alias new new
      attr_reader :ready, :live

      def step
        task = ready.find(&:runnable?)
        return false unless task
        task.resume
        true
      end

      def suspend(&blocked)
        task = Thread.current[:gruby_guest_task]
        unless task
          begin
            Thread.current.thread_variable_set(:gruby_waiting, true)
            return step
          ensure
            Thread.current.thread_variable_set(:gruby_waiting, nil)
          end
        end
        task.suspend(blocked)
        true
      end
    end
  end

  # Reuse the scheduler for Thread subclasses without changing their class
  # or bypassing their own initialize methods.
  module CooperativeThread
    def initialize(*args, &block)
      Kernel.raise ThreadError, "must be called with a block" unless block
      begin
        super() {}
      rescue NotImplementedError
        # thread_none.c initializes the thread and reports that no
        # native worker can be started. Only the fiber invokes user code.
      end
      @fiber = Fiber.new do
        Thread.current[:gruby_guest_task] = self
        self[:gruby_guest_task] = self
        block.call(*args)
      ensure
        # The WASI thread outlives the guest fiber, so CRuby's normal
        # thread-exit cleanup cannot unlock locks left by this task.
        @held_locks&.keys&.reverse_each do |lock|
          if Thread::Monitor === lock
            lock.exit while lock.mon_owned?
          elsif lock.owned?
            lock.unlock
          end
        end
        Task.live.delete(self)
      end
      Task.live << self
      Task.ready << self
    end
    def status
      return nil if @error
      return false unless alive?
      @blocked ? "sleep" : "run"
    end
    def held_locks = (@held_locks ||= {}.compare_by_identity)
    def stop? = !alive? || !!@blocked
    def wakeup
      Kernel.raise ThreadError, "killed thread" unless alive?
      @woken = true if @sleeping
      self
    end
    def sleep_on_mutex(timeout)
      start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
      @deadline = start + timeout if timeout
      @sleeping = true
      @woken = false
      suspend(-> { !@woken && (!@deadline || Process.clock_gettime(Process::CLOCK_MONOTONIC) < @deadline) })
      (Process.clock_gettime(Process::CLOCK_MONOTONIC) - start).to_i if @woken
    ensure
      @sleeping = @woken = @deadline = nil
    end
    def runnable? = alive? && !@blocked&.call
    def suspend(blocked)
      @blocked = blocked
      Fiber.yield
      @blocked = nil
    end
    def resume
      Task.ready.delete(self)
      previous = GrubyExtension.__exchange_status(@last_status)
      begin
        @value = @fiber.resume
      ensure
        @last_status = GrubyExtension.__exchange_status(previous)
      end
      Task.ready << self if alive?
    rescue Exception => e
      # A waiter may have resumed an unrelated worker. Deliver the worker's
      # exception to its joiner, never to the caller of Task.step.
      @error = e
    end
    def join(timeout = nil)
      return nil if alive? && timeout == 0
      while alive?
        if runnable?
          resume
        elsif !Task.step
          if @deadline
            Kernel.sleep([@deadline - Process.clock_gettime(Process::CLOCK_MONOTONIC), 0].max)
            next
          end
          Kernel.raise ThreadError, "no runnable guest task can unblock join"
        end
      end
      Kernel.raise @error if @error
      self
    end
    def value
      join
      @value
    end
    def alive? = @fiber && @fiber.alive?
    def kill
      Task.live.delete(self)
      Task.ready.delete(self)
      @fiber.kill if alive? && !@fiber.equal?(Fiber.current)
      @fiber = nil
      self
    end
    alias exit kill
    alias terminate kill
  end
  Task.include(CooperativeThread)
end

class << IO
  alias guest_pipe pipe
  def pipe(*args, **opts)
    reader, writer = guest_pipe(*args, **opts)
    reader.instance_variable_set(:@guest_writer, writer)
    [reader, writer].each do |io|
      fd = GuestProcess.serial
      io.define_singleton_method(:fileno) { fd }
    end
    return reader, writer unless block_given?
    begin
      yield [reader, writer]
    ensure
      reader.close
      writer.close
    end
  end

  alias guest_new new
  def new(fd, *args, **opts)
    if GuestProcess.fd && fd == GuestProcess.fd
      require "stringio"
      io = StringIO.new(+"".b, "w")
      at_exit { File.binwrite("/.rack-out", io.string) }
      return io
    end
    guest_new(fd, *args, **opts)
  end

  def popen(*arguments)
    require "stringio"
    env = Hash === arguments.first ? arguments.shift : {}
    opts = Hash === arguments.last ? arguments.pop.dup : {}
    command, mode = arguments
    raise ArgumentError unless (1..2).cover?(arguments.size) && [nil, "r"].include?(mode)
    if (argv = Array.try_convert(command))
      args = argv.dup
      opts = args.pop.merge(opts) if Hash === args.last
      env = env.merge(args.shift) if Hash === args.first
      args.map! { |arg| String.try_convert(arg) || raise(TypeError, "expected command string") }
    else
      text = String.try_convert(command) || raise(TypeError, "expected command")
      args = GuestProcess.literal_argv(text)
    end
    cwd = File.expand_path(opts.delete(:chdir) || Dir.pwd)
    result = GuestProcess.execute([env, *args], "", nil, cwd)
    data = result["stdout"]
    if opts[:err] == [:child, :out]
      data << result["stderr"]
    else
      $stderr.write(result["stderr"])
    end
    io, output = pipe
    begin
      output.write(data)
    ensure
      output.close
    end
    pid = GuestProcess.serial
    io.define_singleton_method(:pid) { pid }
    return io unless block_given?
    begin
      yield io
    ensure
      io.close
    end
  end
end

module Kernel
  def `(command)
    text = String.try_convert(command) || raise(TypeError, "expected command")
    result = GuestProcess.execute([text], "", nil)
    $stderr.write(result["stderr"])
    GrubyExtension.__child_status(GuestProcess.serial, result["status"] & 255)
    result["stdout"].force_encoding(Encoding.default_external)
  end
  module_function :`

  def spawn(*args) = GuestProcess.spawn(args)
  def system(*args)
    opts = GuestProcess.output_options(args)
    exception = opts.delete(:exception)
    cwd = File.expand_path(opts.delete(:chdir) || Dir.pwd)
    out = opts.delete(:out) || $stdout
    err = opts.delete(:err) || $stderr
    raise ArgumentError, "unsupported guest redirection" unless opts.empty?
    begin
      result = if args.first == "rdoc" || (args.length == 1 && String === args.first && /\Ardoc[ \t]/.match?(args.first))
        GuestProcess.rdoc(args, cwd)
      else
        GuestProcess.execute(args, "", nil, cwd)
      end
    rescue Errno::ENOENT
      raise if exception
      return nil
    end
    if out == err || err == [:child, :out]
      writes = [[out, result["stdout"] + result["stderr"]]]
    else
      writes = [[out, result["stdout"]], [err, result["stderr"]]]
    end
    writes.each do |dest, data|
      next if dest == File::NULL
      String === dest ? File.binwrite(dest, data) : dest.write(data)
    end
    ok = GrubyExtension.__child_status(GuestProcess.serial, result["status"] & 255).success?
    raise RuntimeError, "guest Ruby exited with status #{result['status']}" if exception && !ok
    ok
  end
  # Only accept the guest interpreter. Both forms of argv occur in
  # Bundler, depending on whether the executable is found on PATH.
  def exec(*args)
    opts = GuestProcess.output_options(args)
    opts.delete(:close_others) # Guest descriptors are never inherited.
    cwd = File.expand_path(opts.delete(:chdir) || Dir.pwd)
    raise ArgumentError, "unsupported guest exec option" unless opts.empty?
    index = Hash === args.first ? 1 : 0
    command = args[index]
    command = command.first if Array === command && command.length == 2
    raise Errno::ENOENT, command.to_s unless ["ruby", "/usr/local/bin/ruby"].include?(command)
    args[index] = command
    result = GuestProcess.execute(args, $stdin.read.to_s, nil, cwd)
    $stdout.write(result.fetch("stdout"))
    $stderr.write(result.fetch("stderr"))
    exit(result.fetch("status"))
  end
  module_function :spawn, :system, :exec
end

module Process
  # Each reactor owns its process namespace. There is one group, one
  # scheduling priority, and no core dumps. Only idempotent changes are
  # supported. Never forward a guest PID or a signal to the host.
  # CRuby registers zero on targets without waitpid(2).
  remove_const :WNOHANG if const_defined?(:WNOHANG, false) && WNOHANG.zero?
  WNOHANG = 1 unless const_defined?(:WNOHANG, false)
  PRIO_PROCESS = 0 unless const_defined?(:PRIO_PROCESS, false)
  RLIMIT_CORE = 4 unless const_defined?(:RLIMIT_CORE, false)

  class << self
    %i[uid euid gid egid].each do |field|
      define_method(:"#{field}=") do |value|
        id = if (name = String.try_convert(value))
          require "etc"
          %i[uid euid].include?(field) ? Etc.getpwnam(name).uid : Etc.getgrnam(name).gid
        else
          guest_integer(value)
        end
        raise Errno::EPERM unless id == public_send(field)
        # CRuby returns the resolved numeric ID only for the real group.
        field == :gid ? id : value
      end
    end

    def kill(signal, *targets)
      raise ArgumentError, "missing pid" if targets.empty?
      case signal
      when 0
        targets.each { |target| guest_target(target) }
      when :INT, "INT", "SIGINT", 2
        targets.each { |target| GuestProcess.cancel(guest_integer(target), 2) }
      when :TERM, "TERM", "SIGTERM", 15
        targets.each { |target| GuestProcess.cancel(guest_integer(target), 15) }
      when :KILL, "KILL", "SIGKILL", 9
        targets.each { |target| GuestProcess.cancel(guest_integer(target), 9) }
      else
        raise Errno::ENOTSUP
      end
      targets.size
    end

    def getpgrp = pid
    def getpgid(target)
      guest_target(target)
      getpgrp
    end
    def setpgid(target, group)
      target = guest_target(target)
      group = guest_integer(group)
      raise Errno::EPERM unless (group.zero? ? target : group) == getpgrp
      0
    end

    def getpriority(kind, target)
      raise Errno::EINVAL unless guest_integer(kind) == PRIO_PROCESS
      guest_target(target)
      0
    end
    def setpriority(kind, target, priority)
      raise Errno::ENOTSUP unless getpriority(kind, target) == guest_integer(priority)
      0
    end

    def getrlimit(resource)
      unless :CORE == resource || "CORE" == resource || Integer.try_convert(resource) == RLIMIT_CORE
        raise Errno::ENOTSUP
      end
      [0, 0]
    end
    def setrlimit(resource, soft, hard = soft)
      raise Errno::EPERM unless getrlimit(resource) == [guest_integer(soft), guest_integer(hard)]
      nil
    end

    private
    def guest_integer(value)
      Integer.try_convert(value) or raise TypeError, "expected an integer"
    end
    def guest_target(target)
      id = guest_integer(target)
      return pid if id.zero? || id == pid
      raise Errno::ESRCH unless GuestProcess.pending?(id)
      id
    end
  end

  class << self
    def spawn(*args) = GuestProcess.spawn(args)
    def wait2(pid = -1, flags = 0) = GuestProcess.wait(pid, flags)
    def wait(pid = -1, flags = 0) = wait2(pid, flags)&.first
    alias waitpid wait
    alias waitpid2 wait2
  end
  def Status.wait(pid = -1, flags = 0)
    GuestProcess.wait(pid, flags, publish: false)&.last
  end
  def self.detach(pid)
    # Process::Waiter inherits Thread but hides its public constructor.
    Waiter.include GuestProcess::CooperativeThread unless Waiter < GuestProcess::CooperativeThread
    waiter = Waiter.guest_native_new { wait2(pid).last }
    waiter.define_singleton_method(:pid) { pid }
    waiter
  end
end

# Let pending guest tasks notify a waiter without blocking the WASI thread.
# Only tasks created by GuestProcess participate in this cooperative queue.
module GuestProcess::ConditionWait
  def wait(mutex, timeout = nil)
    raise ThreadError, "mutex is not owned" unless mutex.owned?
    deadline = Process.clock_gettime(Process::CLOCK_MONOTONIC) + timeout if timeout
    queue = (@guest_waiters ||= [])
    token = Object.new
    queue << token
    mutex.unlock
    begin
      while queue.include?(token)
        remaining = deadline - Process.clock_gettime(Process::CLOCK_MONOTONIC) if deadline
        break if remaining && remaining <= 0
        if GuestProcess::Task.step
          next
        elsif remaining
          sleep remaining
        else
          raise ThreadError, "no runnable guest task can signal this condition"
        end
      end
    ensure
      queue.delete(token)
      mutex.lock
    end
    self
  end

  def signal
    @guest_waiters&.shift
    self
  end

  def broadcast
    @guest_waiters&.clear
    self
  end
end
Thread::ConditionVariable.prepend(GuestProcess::ConditionWait)

# Let another task make progress between timed retries. Sleep still blocks
# the VM, so a long sleep can delay other tasks beyond their deadlines.
module GuestProcess::SleepWait
  def sleep(...)
    elapsed = super
    if Thread.current[:gruby_guest_task]
      Fiber.yield
    else
      GuestProcess::Task.step
    end
    elapsed
  end
end
Kernel.prepend(GuestProcess::SleepWait.dup.tap { |mod| mod.send(:private, :sleep) })
Kernel.singleton_class.prepend(GuestProcess::SleepWait)

# A guest task waiting for another task must return control to its caller.
# Preserve CRuby's nonblocking, closed-queue and timed pop semantics.
module GuestProcess::QueueWait
  def pop(non_block = false, timeout: nil)
    if !non_block && timeout.nil?
      while empty? && !closed?
        unless GuestProcess::Task.suspend { empty? && !closed? }
          raise ThreadError, "no runnable guest task can fill this queue"
        end
      end
    end
    super
  end
  alias shift pop
  alias deq pop
end
Thread::Queue.prepend(GuestProcess::QueueWait)

module GuestProcess::MutexWait
  def sleep(timeout = nil)
    task = Thread.current[:gruby_guest_task]
    return super unless task
    raise ThreadError, "mutex is not owned" unless owned?
    raise ArgumentError, "time interval must not be negative" if timeout && timeout < 0
    unlock
    begin
      task.sleep_on_mutex(timeout)
    ensure
      lock
    end
  end

  def lock
    while locked? && !owned?
      break unless GuestProcess::Task.suspend { locked? }
    end
    result = super
    Thread.current[:gruby_guest_task]&.held_locks&.store(self, true)
    result
  end

  def try_lock
    acquired = super
    Thread.current[:gruby_guest_task]&.held_locks&.store(self, true) if acquired
    acquired
  end

  def unlock
    result = super
    Thread.current[:gruby_guest_task]&.held_locks&.delete(self)
    result
  end
end
Thread::Mutex.prepend(GuestProcess::MutexWait)

# Load CRuby's aliases before prepending wrappers. Aliasing a prepended
# method emits warnings in verbose child VMs and can bypass ownership tracking.
require "monitor"
module GuestProcess::MonitorOwnership
  def enter
    result = super
    task = Thread.current[:gruby_guest_task]
    task.held_locks[self] = true if task
    result
  end

  def try_enter
    acquired = super
    task = Thread.current[:gruby_guest_task]
    task.held_locks[self] = true if acquired && task
    acquired
  end

  def exit
    result = super
    task = Thread.current[:gruby_guest_task]
    task.held_locks.delete(self) if task && !mon_owned?
    result
  end

  alias mon_enter enter
  alias mon_try_enter try_enter
  alias try_mon_enter try_enter
  alias mon_exit exit
end
Thread::Monitor.prepend(GuestProcess::MonitorOwnership)

class Thread
  # The reactor has a single WASI execution thread. Cooperative tasks
  # share its guest identity while alive, even across fiber switches.
  def native_thread_id
    Process.pid if alive?
  end

  class << self
    alias guest_native_new new
    alias guest_native_kill kill
    alias guest_native_current current
    alias guest_native_list list
    def current
      native = guest_native_current
      native[:gruby_guest_task] || native
    end
    def list = guest_native_list + GuestProcess::Task.live
  end
  alias guest_native_stop? stop?
  def stop? = !!thread_variable_get(:gruby_waiting) || guest_native_stop?
  def self.pass
    if Thread.current[:gruby_guest_task]
      Fiber.yield
    else
      GuestProcess::Task.step
    end
    nil
  end
  def self.new(*args, &block)
    return GuestProcess::Task.new(*args, &block) if equal?(Thread)
    include GuestProcess::CooperativeThread unless self < GuestProcess::CooperativeThread
    guest_native_new(*args, &block)
  end
  def self.start(*args, &block) = new(*args, &block)
  def self.fork(*args, &block) = start(*args, &block)
  def self.kill(thread)
    return thread.kill if GuestProcess::CooperativeThread === thread
    guest_native_kill(thread)
  end
end

# Isolated, one-shot Ractors. Use the source retained by the VM, never
# re-read a potentially replaced file. FFI can also export frozen bindings.
module GuestProcess
  def self.retained_source(iseq)
    lines = iseq.script_lines or raise Ractor::IsolationError, "no retained source"
    first, start, last, finish = iseq.to_a[4][:code_location]
    parts = lines[(first - 1)..(last - 1)]
    parts[-1] = parts.last.byteslice(0, finish)
    parts[0] = parts.first.byteslice(start..)
    parts.join
  end
end

class Ractor
  # Children start on join or when the parent needs a message. A child
  # yielding a message stays suspended in its isolated VM until resumed.
  class Guest
    # CRuby owns the shareable handle and its default port. Keep mutable
    # execution state in the parent heap, outside the shareable object.
    States = ObjectSpace::WeakKeyMap.new
    State = Struct.new(:run, :monitors, :value, :error, :taken)
    Ready = []
    private_constant :States, :State, :Ready

    def self.deliver
      until Ready.empty?
        child = Ready.shift
        child.__send__(:advance)
        if child.alive?
          Ready << child
          return true
        end
      end
      false
    end

    def self.parent?(handle) = handle.equal?(@parent)

    def self.parent
      @parent ||= __guest_handle("main").freeze
    end

    def self.build(name, &run)
      handle = __guest_handle(name)
      States[handle] = State.new(run, [])
      Ready << handle
      handle.freeze
    end

    def alive? = !!States[self]&.run

    def inspect
      alive? ? super.sub(/ terminated>\z/, " running>") : super
    end
    alias to_s inspect

    def send(message, move: false)
      if Guest.parent?(self)
        raise NotImplementedError, "moving guest objects" if move && !Ractor.shareable?(message)
        require "go_services"
        bytes = [Marshal.dump(message)].pack("m0")
        raise ArgumentError, "oversized Ractor message" if bytes.bytesize > 96 * 1024
        GoServices.request(op: "ruby", action: "message", payload: bytes)
        return self
      end
      raise ClosedError unless alive?
      raise NotImplementedError, "moving guest objects" if move && !Ractor.shareable?(message)
      default_port.send(message)
      self
    end
    alias << send

    def monitor(port)
      raise TypeError, "expected Ractor::Port" unless Port === port
      if alive?
        States[self].monitors << port
        true
      else
        notify(port)
        false
      end
    end

    def unmonitor(port)
      raise TypeError, "expected Ractor::Port" unless Port === port
      States[self].monitors&.delete(port)
      self
    end

    private def advance
      state = States[self]
      return unless state.run
      unless Fiber === state.run
        messages = []
        while (pair = Ractor.select(default_port, timeout: 0))
          messages << Marshal.dump(pair.last)
        end
        run = state.run
        state.run = Fiber.new { run.call(messages) }
      end
      begin
        value = state.run.resume
        return if state.run.alive?
        state.value = value
      rescue Exception => error
        state.error = error
      end
      state.run = nil
      default_port.close
      ports, state.monitors = state.monitors, nil
      ports.each { |port| notify(port) }
    end

    def join
      Ready.delete(self)
      advance while alive?
      state = States[self]
      error = state.error
      if RemoteError === error
        remote = error.dup
        remote.instance_variable_set(:@ractor, self)
        raise remote, cause: error.cause
      end
      raise error if error
      self
    end
    def value
      join
      result = States[self]
      raise Error, "The value was already taken" if result.taken
      result.taken = true
      value, result.value = result.value, nil
      value
    end

    private
    def notify(port)
      port.send([self, States[self].error ? :aborted : :exited])
    rescue ClosedError
      nil
    end
  end

  class << self
    def receive(timeout: nil)
      port = current.default_port
      return port.receive(timeout: timeout) unless timeout.nil?
      if (pair = select(port, timeout: 0))
        return pair.last
      end
      raise ThreadError, "no runnable guest Ractor" unless Guest.deliver
      port.receive
    end
    alias recv receive
    alias guest_original_select select
    def select(*ports, **options)
      return guest_original_select(*ports, **options) unless ports.any? { |p| Guest === p }
      unless ports.all? { |p| Guest === p } && options.empty?
        raise NotImplementedError, "mixed or timed guest Ractor selection"
      end
      first = ports.first
      [first, first.value]
    end
  end

  # Import simple top-level Ruby classes from the block's own source.
  # Never reload the defining script, copy native state, or replay class
  # body side effects. Only ordinary def bodies with retained source qualify.
  def self.guest_classes(iseq)
    paths = iseq.to_a.last.filter_map do |insn|
      insn[1] if Array === insn && insn.first == :opt_getconstant_path
    end
    paths.uniq.filter_map do |path|
      next unless path.size == 1
      name = path.first
      next if Object.autoload?(name) || !Object.const_defined?(name, false)
      klass = Object.const_get(name, false)
      next unless Class === klass && klass.superclass == Object && klass.name == name.to_s
      next unless Object.const_source_location(name, false)&.first == iseq.path
      methods = []
      valid = [:public, :protected, :private].all? do |visibility|
        klass.public_send(:"#{visibility}_instance_methods", false).all? do |id|
          code = RubyVM::InstructionSequence.of(klass.instance_method(id))
          next false unless code && code.path == iseq.path && code.script_lines == iseq.script_lines
          body = GuestProcess.retained_source(code)
          next false unless body.start_with?("def ")
          methods << "#{visibility}\n#{body}\n"
          true
        end
      end
      next unless valid && !methods.empty?
      "unless Object.const_defined?(:#{name}, false)\nclass #{name}\n#{methods.join}end\nend\n"
    end.join
  end
  private_class_method :guest_classes

  def self.new(*args, name: nil, &block)
    iseq = RubyVM::InstructionSequence.of(block)
    src = GuestProcess.retained_source(iseq)
    raise IsolationError unless src.start_with?("{", "do")
    setup = +"$LOAD_PATH.replace(#{$LOAD_PATH.inspect})\n"
    if defined?(GRUBY_NATIVE_GEMS)
      GRUBY_NATIVE_GEMS.each_key do |gem|
        lib = {"io-console"=>"io/console", "nio4r"=>"nio"}.fetch(gem, gem)
        setup << "require #{lib.dump}\n" if $".any? { |path| path.end_with?("/#{lib}.rb") }
      end
    end
    setup << guest_classes(iseq)
    payload = if defined?(FFI::RactorBindings)
      FFI::RactorBindings.setup(setup, block, iseq, args)
    else
      args
    end
    immutable = args.each_index.select { |i| shareable?(args[i]) }
    setup << <<~RUBY
      args = Marshal.load(#{Marshal.dump(payload).dump}.b)
      #{immutable.inspect}.each { |i| Ractor.make_shareable(args[i]) }
      def Ractor.main? = false
      def Ractor.main = Ractor::Guest.parent
      value = proc #{src}
      begin
        result = value.call(*args)
      rescue Exception => error
        begin
          output = Marshal.dump([nil, nil, error])
        rescue TypeError
          output = Marshal.dump([nil, nil, RuntimeError.new(error.message)])
        end
      else
        output = Marshal.dump([args, result, nil])
      end
      File.binwrite('/.rack-out', output)
    RUBY
    Guest.build(name) do |messages|
      inbox = messages.map { |bytes| "Ractor.current.send(Marshal.load(#{bytes.dump}.b))\n" }.join
      run_guest(inbox + setup, args)
    end
  end

  def self.run_guest(setup, args)
    reply = GuestProcess.run(setup) do |bytes|
      Ractor.current.send(Marshal.load(bytes))
      Fiber.yield
    end
    $stdout.write(reply["stdout"])
    raise IsolationError, reply["stderr"] unless reply["status"].zero?
    $stderr.write(reply["stderr"])
    copies, value, error = Marshal.load(reply["extra"])
    raise RemoteError, "thrown by remote Ractor.", cause: error if error
    identities = {}.compare_by_identity
    copies.each_with_index { |item, i| identities[item] = args[i] if shareable?(args[i]) }
    seen = {}.compare_by_identity
    restore = lambda do |obj|
      next identities[obj] if identities.key?(obj)
      next obj if seen[obj]
      seen[obj] = true
      obj.map!(&restore) if Array === obj
      obj.transform_values!(&restore) if Hash === obj
      obj
    end
    restore.call(value)
  end
end
