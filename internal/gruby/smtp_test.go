package gruby

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestRelayRequiresTLSForCredentials(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	lines := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			lines <- err.Error()
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(5 * time.Second))
		fmt.Fprint(c, "220 local\r\n")
		reader := bufio.NewReader(c)
		reader.ReadString('\n')
		fmt.Fprint(c, "250 local\r\n")
		next, _ := reader.ReadString('\n')
		lines <- next
	}()
	send, err := smtpRelay("smtp://demo:temporary@" + l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err = send("a@example.org", []string{"b@example.org"}, []byte("mail")); err == nil || !strings.Contains(err.Error(), "requires TLS") {
		t.Fatal(err)
	}
	if line := <-lines; line != "" {
		t.Fatal("unexpected SMTP command")
	}
}
