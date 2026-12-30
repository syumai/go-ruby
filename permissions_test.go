package ruby_test

import (
	ruby "github.com/syumai/go-ruby"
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
