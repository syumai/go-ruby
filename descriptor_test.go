package ruby_test

import (
	"testing"

	ruby "github.com/syumai/go-ruby"
)

func TestDescriptorDuplication(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
 File.open("/tmp/shared", "w+b") do |io|
   io.write("abcdefgh")
   io.rewind
   copy = io.dup
   raise unless copy.fileno != io.fileno && copy.sysread(3) == "abc"
   raise unless io.sysread(2) == "de"
   io.close
   raise unless copy.sysread(3) == "fgh"
   copy.close
 end
 require "tempfile"
 3.times do
   Tempfile.create("capture") do |capture|
     saved = $stderr.dup
     begin
       $stderr.reopen(capture)
       $stderr.write("captured")
       $stderr.rewind
       raise unless capture.read == "captured"
     ensure
       $stderr.reopen(saved)
       saved.close
     end
   end
 end
 $stderr.write("restored")
 $stdout.write("done")
 `, ruby.Config{})
	if err != nil || r.Status != 0 || r.Stdout != "done" || r.Stderr != "restored" {
		t.Fatal(r, err)
	}
}
