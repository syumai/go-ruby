package ruby

import (
	"context"
	"testing"
	"time"
)

func TestGuestBlockFork(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	for _, tc := range []struct{ code, want string }{
		{`value = [42]
 parent = Process.pid
 pid = Process.fork { value << 1; exit(value.length == 2 && Process.pid != parent && Process.ppid == parent ? 7 : 1) }
 p value, Process.wait2(pid).last.exitstatus`, "[42]\n7\n"},
		{`mod = Module.new
 mod.define_singleton_method(:answer) { 42 }
 fun = proc { mod.answer }
 pid = fork { GC.start; exit! fun.call }
 p Process.wait2(pid).last.exitstatus
 IO.popen("-") { |io| io ? p(io.read.bytes) : $stdout.write([0,255,1].pack("C*")) }
 p $?.exitstatus`, "42\n[0, 255, 1]\n0\n"},
		{`at_exit do
   reader, writer = IO.pipe
   pid = fork do
     writer.close
     value = Marshal.load(reader)
     File.write("/tmp/fork-output", value)
     exit! 17
   end
   reader.close
   writer.write_nonblock(Marshal.dump("from parent"))
   writer.close
   p Process.wait2(pid).last.exitstatus, File.read("/tmp/fork-output")
 end`, "17\n\"from parent\"\n"},
		{`at_exit do
   reader, writer = IO.pipe
   pid = fork do
     $stdout.reopen(writer)
     reader.close
     puts "child output"
     exit 0
   end
   writer.close
   p Process.wait2(pid).last.exitstatus, reader.read
 end`, "0\n\"child output\\n\"\n"},
		{`module ForkHooks
   def _fork
     super.tap { |pid| puts(pid == 0 ? "child" : "parent") }
   end
 end
 Process.singleton_class.prepend(ForkHooks)
 Process.wait(fork { puts "block" })`, "child\nblock\nparent\n"},
		{`class Listener
   def start
     server = TCPServer.new("127.0.0.1", 0)
     @reader, writer = IO.pipe
     @pid = Process.fork do
       @reader.close
       writer.sync = true
       loop do
         client = server.accept
         writer.write(".")
         client.write(client.gets.upcase)
         client.close
       end
     end
     writer.close
     port = server.addr[1]
     server.close
     port
   end
   def stop
     Process.kill(:TERM, @pid)
     p Process.wait2(@pid).last.termsig, @reader.read
     @reader.close
   end
 end
 l = Listener.new
 l.start
 l.stop
 port = l.start
 2.times { TCPSocket.open("127.0.0.1",port) { |c| c.write("ok\n"); print c.read } }
 l.stop
 TCPServer.new("127.0.0.1", port).close`, "15\n\"\"\nOK\nOK\n15\n\"..\"\n"},
	} {
		r, err := Run(ctx, tc.code, Config{GuestFork: true})
		if err != nil || r.Status != 0 || r.Stdout != tc.want || r.Stderr != "" || r.Exception != "" {
			t.Fatalf("%+v %v", r, err)
		}
	}
}
