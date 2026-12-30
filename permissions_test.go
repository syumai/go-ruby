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
