package ruby_test

import (
	ruby "github.com/syumai/go-ruby"
	"os"
	"testing"
)

func TestGuestNamedPipe(t *testing.T) {
	dir := t.TempDir()
	r, err := ruby.Run(t.Context(), `
 path = "/tmp/pipe"
 begin
   File.mkfifo("/data/no")
   raise "mounted FIFO"
 rescue Errno::ENOTSUP
 end
 raise unless File.mkfifo(path, 0600) == 0
 raise unless File.pipe?(path) && FileTest.pipe?(path) && !File.file?(path)
 raise unless File.stat(path).mode == 0o010600 && File.ftype(path) == "fifo"
 begin
   File.mkfifo(path)
   raise "recreated"
 rescue Errno::EEXIST
 end
 begin
   File.open(path,File::WRONLY | File::NONBLOCK)
   raise "no reader"
 rescue Errno::ENXIO
 end
 File.open(path,File::RDONLY | File::NONBLOCK) do |reader|
   raise unless reader.read_nonblock(2,exception:false) == :wait_readable
   File.open(path,"w") { |writer| writer.write("ok") }
   raise unless reader.read == "ok" && reader.read == ""
 end
 File.rename(path, path + "2")
 File.write(path, "normal")
 raise unless File.file?(path) && !File.pipe?(path) && File.read(path) == "normal"
 path += "2"
 raise unless File.pipe?(path)
 writer = Thread.new { File.binwrite(path,"a\x00b".b) }
 raise unless File.binread(path) == "a\x00b".b
 writer.join
 reader = Thread.new { File.read(path) }
 File.write(path,"two")
 raise unless reader.value == "two"
 File.unlink(path)
 raise if File.pipe?(path)
 Dir.mkdir("/tmp/a/b", parents: true)
 File.write("/tmp/a/b/c", "c")
 File.unlink("/tmp/a", recursive: true)
 raise if File.exist?("/tmp/a")
 `, ruby.Config{GuestProcesses: true, DataDir: dir})
	if err != nil || r.Status != 0 || r.Exception != "" {
		t.Fatal(r, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}
