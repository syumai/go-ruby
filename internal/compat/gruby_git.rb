# Session-local Git plumbing. Never execute hooks, invoke a transport,
# interpret host configuration, or resolve a guest URL outside the VM.
require "digest/sha1"
require "digest/sha2"
require "fileutils"
require "zlib"

class GuestProcess::Git
  class Error < StandardError; end
  OID = /\A[0-9a-f]{40}\z/
  BRANCH = /\A[\w-]+\z/
  MAX_BYTES = 32 * 1024 * 1024
  MAX_ENTRIES = 8192
  @repos = {}

  def self.run(argv, cwd)
    result = {"stdout"=>"".b, "stderr"=>"".b, "extra"=>"".b, "status"=>0}
    begin
      cwd = File.realpath(cwd)
      repo = @repos[cwd] if File.directory?(File.join(cwd, ".git"))
      config = {}
      while argv.first == "-c"
        argv.shift
        key, sep, value = argv.shift.to_s.partition("=")
        raise Error, "invalid configuration" if sep.empty?
        config[key] = value
      end
      if %w[init clone].include?(argv.first)
        @repos.delete_if { |path, _| !File.directory?(File.join(path, ".git")) }
      end
      if argv == ["init"] || argv == ["init", "-q"]
        @repos[cwd] = new(cwd) unless repo
      elsif argv.first == "clone"
        argv.shift
        argv.shift if argv.first == "--filter=blob:none"
        raise Error, "expected source and destination" unless argv.length == 2 && argv.none? { |v| v.start_with?("-") }
        src, path = argv
        origin = if src.start_with?("https://")
          mirror = "/git-mirrors/#{Digest::SHA256.hexdigest(src)}"
          raise Error, "no guest mirror for #{src}" unless File.file?("#{mirror}/HEAD")
          new(nil, mirror)
        else
          @repos.fetch(File.realpath(File.expand_path(src, cwd))) { raise Error, "unknown origin" }
        end
        target = File.expand_path(path, cwd)
        FileUtils.mkdir_p(target)
        target = File.realpath(target)
        raise Error, "destination not empty" unless Dir.empty?(target)
        copy = new(target)
        copy.fetch(origin)
        copy.checkout(origin.head) if origin.head
        @repos[target] = copy
      else
        raise Error, "not a guest repository" unless repo
        result["stdout"] = repo.command(argv, config)
      end
    rescue Error, SystemCallError, Zlib::Error => e
      result["status"] = 128
      result["stderr"] = "fatal: #{e.message}\n"
    end
    result
  end

  attr_reader :head, :branch, :objects, :mirror

  def initialize(root, mirror = nil)
    @root, @mirror = root, mirror
    @objects, @config, @refs, @tracked = {}, {}, {}, []
    @branch = "main"
    if mirror
      @head = File.binread("#{mirror}/HEAD", 64).to_s.strip
      raise Error, "invalid mirror HEAD" unless OID.match?(@head)
    else
      Dir.mkdir(File.join(root, ".git"))
    end
  end

  def fetch(origin)
    @origin = origin
    @mirror = origin.mirror
    @objects.merge!(origin.objects)
    @refs["refs/remotes/origin/#{origin.branch}"] = origin.head
  end

  def command(args, config)
    case args
    in ["config", "user.name" | "user.email" | "commit.gpgsign" => key, value]
      @config[key] = value
    in ["checkout", "-b", name] if BRANCH.match?(name)
      @branch = name
    in ["add", "."]
      @staged = nil
      @staged_paths = []
      @staged = stage(@root)
    in ["commit", *options, "-m", message] if [[], ["-q"], ["--allow-empty"]].include?(options)
      tree = @staged || @tree || store("tree", "".b)
      raise Error, "nothing to commit" if !args.include?("--allow-empty") && tree == @tree
      settings = @config.merge(config)
      raise Error, "signing unavailable" unless settings.fetch("commit.gpgsign", "false") == "false"
      name = settings.fetch("user.name", "guest")
      email = settings.fetch("user.email", "guest@localhost")
      raise Error, "invalid identity" if /[<>\r\n]/.match?(name + email)
      who = "#{name} <#{email}> #{Time.now.to_i} +0000"
      parent = @head ? "parent #{@head}\n" : ""
      @head = store("commit", "tree #{tree}\n#{parent}author #{who}\ncommitter #{who}\n\n#{message}\n")
      @tracked = @staged_paths if @staged
      @tree, @staged = tree, nil
    in ["fetch", "origin"] if @origin
      fetch(@origin)
    in ["rev-parse", ref]
      return resolve(ref) + "\n"
    in ["cat-file", "-e", rev]
      read(resolve(rev))
    in ["cat-file", "-p", spec]
      rev, sep, path = spec.partition(":")
      return read(resolve(rev)).last if sep.empty?
      entry = lookup(root_tree(rev), path)
      return read(entry, "blob").last
    in ["ls-tree", "--full-tree", "-dr", "--name-only", "-z", rev, prefix]
      return directories(root_tree(rev)).select { |path| path.start_with?(prefix) }.map { |p| p + "\0" }.join
    in ["reset", "--hard", rev]
      checkout(resolve(rev))
    else
      raise Error, "unsupported guest git command"
    end
    "".b
  end

  def resolve(ref)
    oid = case ref
          when "HEAD", @branch then @head
          when OID then ref
          else @refs[ref]
          end
    raise Error, "unknown revision" unless oid
    oid
  end

  def store(type, body)
    raw = "#{type} #{body.bytesize}\0".b + body.b
    oid = Digest::SHA1.hexdigest(raw)
    @objects[oid] = [type, body.b.freeze].freeze
    oid
  end

  def read(oid, expected = nil)
    raise Error, "invalid object id" unless OID.match?(oid)
    type, body = @objects[oid] ||= begin
      raise Error, "missing object" unless @mirror
      raw = "".b
      File.open("#{@mirror}/objects/#{oid[0,2]}/#{oid[2..]}", "rb") do |io|
        stream = Zlib::Inflate.new
        begin
          while chunk = io.read(8192)
            raw << stream.inflate(chunk)
            raise Error, "object too large" if raw.bytesize > MAX_BYTES + 64
          end
          raise Error, "incomplete object" unless stream.finished?
        ensure
          stream.close
        end
      end
      header, sep, data = raw.partition("\0")
      kind, size = header.split(" ")
      unless !sep.empty? && size == data.bytesize.to_s && Digest::SHA1.hexdigest(raw) == oid
        raise Error, "corrupt Git object"
      end
      [kind, data.freeze].freeze
    end
    raise Error, "wrong object type" if expected && type != expected
    [type, body]
  end

  def root_tree(ref)
    read(resolve(ref), "commit").last[/\Atree ([a-f0-9]{40})\n/, 1] or raise Error, "invalid commit"
  end

  def entries(tree)
    data = read(tree, "tree").last
    pos = 0
    result = {}
    while pos < data.bytesize
      stop = data.index("\0", pos)
      raise Error, "invalid tree" unless stop && stop + 21 <= data.bytesize
      mode, _, name = data.byteslice(pos, stop - pos).partition(" ")
      if ["", ".", "..", ".git"].include?(name) || name.include?("/") || result.key?(name)
        raise Error, "invalid tree path"
      end
      result[name] = [mode, data.byteslice(stop + 1, 20).unpack1("H*")]
      pos = stop + 21
    end
    result
  end

  def lookup(tree, path)
    path.split("/").reduce(tree) { |id, name| entries(id).fetch(name) { raise Error, "unknown path" }.last }
  end

  def directories(tree, prefix = "", result = [])
    entries(tree).each do |name, (mode, oid)|
      next unless mode == "40000"
      raise Error, "tree too large" if result.length >= MAX_ENTRIES || prefix.count("/") >= 64
      result << prefix + name
      directories(oid, prefix + name + "/", result)
    end
    result
  end

  def stage(dir, depth = 0)
    @budget, @remaining = MAX_BYTES, MAX_ENTRIES if depth.zero?
    raise Error, "tree too deep" if depth > 64
    items = {}
    Dir.each_child(dir) do |name|
      next if name == ".git"
      raise Error, "too many entries" if (@remaining -= 1) < 0
      path = File.join(dir, name)
      stat = File.lstat(path)
      if stat.directory?
        oid = stage(path, depth + 1)
        items[name + "/"] = ["40000", oid] unless read(oid).last.empty?
      else
        raise Error, "unsupported file" unless stat.file? || stat.symlink?
        raise Error, "tree too large" if (@budget -= stat.size) < 0
        @staged_paths << path.delete_prefix(@root + "/")
        mode = stat.symlink? ? "120000" : (stat.mode & 0o111).zero? ? "100644" : "100755"
        items[name] = [mode, store("blob", stat.symlink? ? File.readlink(path) : File.binread(path))]
      end
    end
    data = items.keys.sort.map do |key|
      mode, id = items[key]
      "#{mode} #{key.delete_suffix('/')}\0".b + [id].pack("H*")
    end.join
    store("tree", data)
  end

  def checkout(oid)
    tree = root_tree(oid)
    raise Error, "unsafe root" unless File.realpath(@root) == @root
    paths = {}
    collect(tree, "", paths)
    # Only remove entries this instance previously checked out. Refuse
    # redirected parents and never follow links when writing file data.
    (@tracked | paths.keys).each do |name|
      dest = File.join(@root, name)
      parent = File.dirname(dest)
      until parent == @root
        raise Error, "unsafe parent" if File.symlink?(parent)
        parent = File.dirname(parent)
      end
      raise Error, "untracked file" if !@tracked.include?(name) && (File.exist?(dest) || File.symlink?(dest))
    end
    @tracked.each do |name|
      path = File.join(@root, name)
      File.unlink(path) if File.file?(path) || File.symlink?(path)
    end
    paths.each do |name, (mode, body)|
      path = File.join(@root, name)
      FileUtils.mkdir_p(File.dirname(path))
      if mode == "120000"
        File.symlink(body, path)
      else
        File.open(path, "wbx") { |io| io.write(body) }
        File.chmod(0o755, path) if mode == "100755"
      end
    end
    @tracked, @head, @tree, @staged = paths.keys, oid, tree, nil
  end

  def collect(tree, prefix, paths)
    @budget, @remaining = MAX_BYTES, MAX_ENTRIES if prefix.empty?
    raise Error, "tree too deep" if prefix.count("/") >= 64
    entries(tree).each do |name, (mode, oid)|
      raise Error, "too many entries" if (@remaining -= 1) < 0
      path = prefix + name
      case mode
      when "40000" then collect(oid, path + "/", paths)
      when "160000" then next # no submodule transport
      when "100644", "100755", "120000"
        body = read(oid, "blob").last
        raise Error, "tree too large" if (@budget -= body.bytesize) < 0
        if mode == "120000" && !File.expand_path(body, File.dirname(File.join(@root, path))).start_with?(@root + "/")
          raise Error, "external symlink"
        end
        paths[path] = [mode, body]
      else raise Error, "unsupported Git mode"
      end
    end
  end
end
