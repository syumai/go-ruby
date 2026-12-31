package ruby_test

import (
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	ruby "github.com/syumai/go-ruby"
)

func TestTCPAllow(t *testing.T) {
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	l.SetDeadline(time.Now().Add(15 * time.Second))
	port := l.Addr().(*net.TCPAddr).Port
	grant := l.Addr().String()
	denied := func(cfg ruby.Config, addr string) {
		t.Helper()
		r, err := ruby.Run(t.Context(), fmt.Sprintf(`require "go_services"
     abort "unexpected permission" unless GoServices.request(op:"tcp",action:"connect",payload:%q)["error"] == "denied"`, addr), cfg)
		if err != nil || r.Status != 0 || r.Exception != "" {
			t.Fatal(r, err)
		}
	}
	denied(ruby.Config{Env: []string{"GRUBY_TCP_ALLOW=" + grant}}, grant)
	denied(ruby.Config{TCPAllow: []string{grant}}, "127.0.0.1:1")
	result := make(chan error, 1)
	go func() {
		c, err := l.AcceptTCP()
		if err == nil {
			defer c.Close()
			c.SetDeadline(time.Now().Add(10 * time.Second))
			var b [4]byte
			if _, err = io.ReadFull(c, b[:]); err == nil {
				if _, err = c.Write(b[:]); err == nil {
					_, err = c.Read(b[:])
					if err == nil {
						err = fmt.Errorf("expected session close")
					}
					if err == io.EOF {
						err = nil
					}
				}
			}
		}
		result <- err
	}()
	r, err := ruby.Run(t.Context(), fmt.Sprintf(`require "socket"
   sock=TCPSocket.new("127.0.0.1",%d)
   sock.write("ping")
   print sock.read(4)`, port), ruby.Config{TCPAllow: []string{grant}})
	if err != nil || r.Exception != "" || r.Stdout != "ping" {
		t.Fatal(r, err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}
