package ruby_test

import (
	ruby "github.com/syumai/go-ruby"
	"strconv"
	"testing"
)

func TestGuestPathPermissions(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 path = "/tmp/permissions"
 File.write(path,"ok")
 raise unless File.chmod(0, path) == 1
 begin
   File.read(path)
   raise "read denied file"
 rescue Errno::EACCES
 end
 raise if File.readable?(path)
 File.chmod(0400, path)
 snapshot = File.stat(path)
 raise unless File.readable?(path) && !File.writable?(path)
 raise unless File.read(path) == "ok"
 begin
   File.write(path,"bad")
   raise "wrote read-only file"
 rescue Errno::EACCES
 end
 File.chmod(0600,path)
 raise unless snapshot.mode & 0777 == 0400 && !snapshot.writable?
 raise unless File.stat(path).mode & 0777 == 0600
 File.write(path,"new")
 raise unless File.read(path) == "new"
 begin
   File.chmod(0777, "/data")
   raise "changed mounted directory"
 rescue Errno::ENOTSUP
 end`, ruby.Config{DataDir: t.TempDir()})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestFileMetadata(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 path = "/tmp/perms"
 File.write(path, "old")
 converter = Class.new(BasicObject) do
   def initialize(n) = @n = n
   def to_int = @n
 end
 uid = converter.new(Process.uid)
 File.open(path) do |f|
   raise unless f.chmod(converter.new(0640)) == 0
   raise unless f.stat.mode & 0777 == 0640 && File.stat(path).mode & 0777 == 0640
   raise unless f.chown(uid, nil) == 0
   raise unless File.chown(uid, Process.gid, path, path) == 2
   raise unless File.lchown(nil, Process.gid, path) == 1
   begin
     File.chown(Process.uid+1, nil, path)
     raise "changed owner"
   rescue Errno::ENOTSUP, Errno::ENOSYS
   end
   File.rename(path, path + ".old")
   File.write(path, "new")
   File.chmod(0600, path)
   begin
     f.chmod(0777)
     raise "stale descriptor"
   rescue Errno::ENOTSUP, Errno::ENOSYS
   end
   raise unless File.stat(path).mode & 0777 == 0600
 end`, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestDirectoryDescriptor(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 original = Dir.pwd
 Dir.open("/tmp") do |dir|
   fd = dir.fileno
   converted = Object.new
   converted.define_singleton_method(:to_int) { fd }
   value = Dir.fchdir(converted) { |*args| [Dir.pwd, args] }
   raise unless value == ["/tmp", []] && Dir.pwd == original
   begin
     Dir.fchdir(fd) { raise "restore" }
   rescue RuntimeError => e
     raise unless e.message == "restore" && Dir.pwd == original
   end
   raise unless Dir.fchdir(fd) == 0 && Dir.pwd == "/tmp"
   Dir.chdir(original)
   GC.start
   raise unless dir.fileno == fd
 end
 File.open("/tmp/file", "w") do |f|
   begin
     Dir.fchdir(f.fileno)
     raise "accepted a file descriptor for a regular file"
   rescue Errno::ENOTDIR
   end
 end
 raise unless Dir.pwd == original`, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestModeFlags(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 raise unless File.stat("/tmp").sticky? && File.world_writable?("/tmp") == 0777
 path = "/tmp/guest file"
 File.write(path,"ok")
 File.chmod(0644,path)
 before = File::Stat.new(path)
 raise unless system("chmod", "u+s,g+s,+t,a+w", path)
 after = File.stat(path)
 raise after.mode.to_s(8) unless after.mode & 07777 == 07666
 raise unless before.world_readable? == 0644 && !before.world_writable?
 raise unless after.sticky? && after.setuid? && after.setgid?
 io = IO.new(IO.sysopen(path))
 raise unless File.setuid?(io) && File.world_writable?(io) == 0666
 raise unless system("chmod o-rw '#{path}'")
 raise if File.world_readable?(path) || File.world_writable?(path)
 raise if system("chmod", "777", "/data")
 raise unless system("chmod", "0600", path)
 raise if File.setgid?(path) || File.sticky?(io)
 io.close
`, ruby.Config{GuestProcesses: true, DataDir: t.TempDir()})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestStatBeforeRequire(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 before = $LOADED_FEATURES.dup
 file = "/tmp/raw-\xff".b
 File.binwrite(file, "guest")
 raise unless File.stat(file).readable? && File.lstat(file).writable?
 raise unless File::Stat.new(file).mode == File.stat(file).mode
 raise unless $LOADED_FEATURES == before
 require "fileutils"
 FileUtils.cp(file, "/tmp/copy", preserve: true)
 raise unless File.stat("/tmp/copy").mode == File.stat(file).mode
`, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestAtomicWriteBeforeChmod(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 require "tempfile"
 require "rubygems"
 Tempfile.open do |file|
   before = File.stat(file.path)
   raise unless file.stat.mode == before.mode
   raise unless Gem.write_binary(file.path, "abc") == 3
   raise unless File.binread(file.path) == "abc"
   raise unless File.stat(file.path).mode == before.mode
 end
`, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestIdentity(t *testing.T) {
	for _, uid := range []uint32{1001, 0, 1002} {
		r, err := ruby.Run(t.Context(), `
require "etc"
uid = Integer(ARGV.fetch(0))
raise [Process.uid,Process.euid,Process.gid,Process.egid].inspect unless [Process.uid,Process.euid,Process.gid,Process.egid].all? { |id| id == uid }
raise unless Etc.getpwuid.uid == uid && Etc.getgrgid.gid == uid
raise if GrubyExtension.respond_to?(:__guest_identity)
raise unless File.stat("/etc/hosts").uid == 0
File.open("/tmp/new","w") do |f|
  File.link(f.path,"/tmp/linked")
  File.rename(f.path,"/tmp/moved")
  File.symlink("/tmp/moved","/tmp/sym")
  [f.stat,File.stat("/tmp/linked"),File.lstat("/tmp/sym"),File::Stat.new("/tmp/moved")].each do |info|
    raise [info.ino,info.dev,info.uid,info.gid].inspect unless info.uid == uid && info.gid == uid
  end
end
pid = fork { exit(Process.uid == uid && File.stat("/tmp/linked").uid == uid ? 0 : 1) }
raise unless Process.wait2(pid).last.success?
`, ruby.Config{GuestFork: true, GuestUID: uid, Args: []string{strconv.Itoa(int(uid))}})
		if err != nil || r.Status != 0 || r.Exception != "" || r.Stderr != "" {
			t.Fatal(r, err)
		}
	}
	for _, cfg := range []ruby.Config{{GuestUID: 1, DataDir: t.TempDir()}, {GuestUID: 1 << 31}} {
		if s, err := ruby.NewSession(t.Context(), cfg); err == nil {
			s.Close(t.Context())
			t.Fatal("invalid guest identity accepted")
		}
	}
}

func TestAnonymousGuestFile(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 require "tempfile"
 dir = "/tmp/anonymous"
 Dir.mkdir(dir)
 flags = File::RDWR | File::TMPFILE
 File.open(dir, flags, 0600) do |first|
   raise unless first.path == dir && first.stat.nlink.zero? && first.stat.mode & 0777 == 0600
   first.write("private")
   first.rewind
   File.open(dir, mode: flags | File::EXCL) do |second|
     raise unless second.stat.ino != first.stat.ino && second.read.empty?
     raise unless first.read == "private" && Dir.empty?(dir)
   end
 end
 fd = IO.sysopen(dir, File::WRONLY | File::TMPFILE)
 IO.open(fd, "w") { |io| raise unless io.stat.nlink.zero? && io.write("abc") == 3 }
 Tempfile.create("", dir, anonymous: true) do |f|
   raise unless f.path == dir + "/" && f.stat.mode & 0777 == 0600 && f.stat.nlink.zero? && Dir.empty?(dir)
   f.write("abc")
   f.rewind
   raise unless f.read == "abc"
 end
 File.write("/tmp/existing", "untouched")
 File.chmod(0500, dir)
 [[dir, File::RDONLY | File::TMPFILE, Errno::EINVAL],
  [dir, flags | File::CREAT, Errno::EINVAL],
  [dir, flags, Errno::EACCES],
  ["/tmp/existing", flags, Errno::ENOTDIR],
  ["/tmp/missing", flags, Errno::ENOENT],
  ["/data", flags, Errno::ENOTSUP]].each do |path, mode, error|
   begin
     File.open(path, mode) { raise "opened #{path}" }
   rescue error
   end
 end
 raise unless File.read("/tmp/existing") == "untouched" && Dir.empty?("/data")
`, ruby.Config{DataDir: t.TempDir()})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestMemoryOpenFlags(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 path = "/tmp/flags"
 File.open(path, File::DIRECT | File::RDWR | File::CREAT | File::EXCL, 0600) do |f|
   raise unless f.sync && f.path == path && File.identical?(path, f)
   f.write("a")
   raise unless File.read(path) == "a"
 end
 File.open(path, File::WRONLY | File::DIRECT | File::APPEND) do |f|
   f.write("b")
   raise unless File.read(path) == "ab"
 end
 File.utime(100, 100, path)
 before = File.atime(path)
 IO.open(IO.sysopen(path, File::NOATIME | File::RDONLY)) do |io|
   raise unless io.read == "ab"
 end
 raise unless before.to_i == 100 && File.atime(path) == before
 File.open("/tmp", File::TMPFILE | File::DIRECT | File::RDWR, 0600) do |f|
   raise unless f.stat.nlink.zero? && f.sync
 end
 File.chmod(0400, path)
 [File::DIRECT, File::NOATIME].each do |flag|
   [[path, File::WRONLY | File::TRUNC, Errno::EACCES],
    ["/data/new", File::WRONLY | File::CREAT, Errno::ENOTSUP],
    ["/tmp/../data/new", File::RDONLY, Errno::ENOTSUP]].each do |name, mode, error|
     begin
       File.open(name, mode | flag) { raise "unexpected open" }
     rescue error
     end
   end
 end
 raise unless Dir.empty?("/data") && File.read(path) == "ab"
`, ruby.Config{DataDir: t.TempDir()})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestDescriptorDuplication(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 require "fcntl"
 include Fcntl
 IO.pipe do |reader, writer|
   raise if reader.fileno == IO.instance_method(:fileno).bind_call(reader)
   raise unless reader.fcntl(F_SETFD, true) == 0 && reader.close_on_exec?
   raise unless reader.fcntl(F_SETFD, false) == 0 && !reader.close_on_exec?
   raise unless writer.send(:close_on_exec=, 42).nil? && writer.close_on_exec?
   raise unless writer.send(:close_on_exec=, nil).nil? && !writer.close_on_exec?
 end
 File.write("/tmp/source", "abcdefghij")
 File.open("/tmp/source", "r+") do |source|
   source.close_on_exec = true
   raise unless source.fcntl(F_GETFD) == FD_CLOEXEC
   raise unless source.fcntl(F_DUP2FD, 40) == 40
   IO.open(40, "r+") do |copy|
     raise if copy.close_on_exec?
     raise unless copy.sysread(2) == "ab" && source.sysread(2) == "cd"
     copy.fcntl(F_SETFD, true)
     raise unless copy.close_on_exec?
     copy.fcntl(F_SETFD, false)
     raise if copy.close_on_exec?
     raise unless source.close_on_exec?
     fd = source.fcntl(F_DUPFD, 40)
     raise unless fd == 41
     IO.open(fd) { |other| raise unless other.close_on_exec? && other.sysread(2) == "ef" }
   end
   File.open("/tmp/replaced", "w+") do |target|
     fd = target.fileno
     raise unless source.fcntl(F_DUP2FD_CLOEXEC, fd) == fd
     raise unless target.close_on_exec? && target.sysread(2) == "gh"
     raise unless source.fcntl(F_DUP2FD, fd) == fd
     raise if target.close_on_exec?
   end
   raise unless source.sysread(2) == "ij"
   [0, 1, 2, 3].each do |reserved|
     begin
       source.fcntl(F_DUP2FD, reserved)
       raise "overwrote reserved descriptor"
     rescue Errno::EBADF
     end
   end
   begin
     source.fcntl(F_DUPFD, -1)
     raise "accepted negative minimum"
   rescue Errno::EINVAL
   end
 end
 raise unless File.read("/tmp/replaced").empty?
 puts "ok"
`, ruby.Config{GuestProcesses: true})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" {
		t.Fatal(r, err)
	}
}

func TestGuestFilePreallocation(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 require "fcntl"
 include Fcntl
 format = "L<l<q<q<q<"
 request = ->(n, flags = F_ALLOCATEALL, pos = F_PEOFPOSMODE) { [flags, pos, 0, n, -1].pack(format) }
 path = "/tmp/preallocated"
 File.write(path, "abc")
 File.open(path, "r+") do |f|
   f.pos = 1
   before = f.stat
   data = request.call(4096, F_ALLOCATECONTIG | F_ALLOCATEALL | F_ALLOCATEPERSIST)
   raise unless f.fcntl(F_PREALLOCATE, data) == 0 && data.unpack(format).last == 4096
   raise unless f.pos == 1 && f.stat.size == 3 && f.mtime == before.mtime && f.read == "bc"
   [[request.call(0), Errno::EINVAL], [request.call(-1), Errno::EINVAL],
    [request.call(64 << 20), Errno::EFBIG], [request.call(1, 128), Errno::EINVAL],
    [request.call(1, 0, 4), Errno::ENOTSUP], ["short", Errno::EINVAL],
    [request.call(1).freeze, FrozenError]].each do |buf, error|
     begin
       f.fcntl(F_PREALLOCATE, buf)
       raise "invalid reservation"
     rescue error
     end
   end
 end
 File.open(path, "a") { |f| f.write("def") }
 raise unless File.read(path) == "abcdef"
 [[path, "r", Errno::EBADF], ["/data/out", "w", Errno::ENOTSUP]].each do |name, mode, error|
   File.open(name, mode) do |f|
     begin
       f.fcntl(F_PREALLOCATE, request.call(1024))
       raise "unexpected reservation"
     rescue error
     end
   end
 end
 raise unless File.zero?("/data/out")
 puts "ok"
`, ruby.Config{DataDir: t.TempDir()})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" {
		t.Fatal(r, err)
	}
}

func TestGuestPathPredicateRestore(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 [File, FileTest].each do |owner|
   [:exist?, :directory?].each do |name|
     klass = owner.singleton_class
     klass.alias_method(:original_test, name)
     klass.define_method(name) { |_| true }
     raise unless owner.public_send(name, "")
     klass.remove_method(name)
     klass.alias_method(name, :original_test)
     klass.remove_method(:original_test)
     raise unless owner.public_send(name, "/tmp") && !owner.public_send(name, "")
   end
 end
 raise unless system("absent-command --version", 2 => File::NULL).nil?
 raise unless Kernel.system("absent-command", "--version").nil?
 begin
   system("absent-command", exception: true)
   raise "unexpected command success"
 rescue Errno::ENOENT
 end
 puts "ok"
`, ruby.Config{})
	if err != nil || r.Status != 0 || r.Stdout != "ok\n" {
		t.Fatal(r, err)
	}
}
