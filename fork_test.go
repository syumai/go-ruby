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
