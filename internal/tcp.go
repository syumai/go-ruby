package internal

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"syscall"
	"time"
)

// The guest addresses connections by session-local IDs, never by host fds.
type tcpState struct {
	ctx     context.Context
	allowed map[string]bool
	streams map[int]*net.TCPConn
	next    int
}

func (r *Reactor) SetTCPAllow(destinations []string) error {
	if len(destinations) == 0 {
		return nil
	}
	allowed := make(map[string]bool)
	for _, addr := range destinations {
		host, port, err := net.SplitHostPort(addr)
		n, e := strconv.Atoi(port)
		if err != nil || host == "" || e != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port || net.JoinHostPort(host, port) != addr {
			return errors.New("invalid TCP destination, expected host:port")
		}
		allowed[addr] = true
	}
	t := &r.files.(*guestFS).tcp
	t.allowed = allowed
	t.streams = make(map[int]*net.TCPConn)
	return nil
}

func (t *tcpState) release() {
	for id, c := range t.streams {
		c.Close()
		delete(t.streams, id)
	}
}

func tcpError(err error) response {
	code := "EIO"
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		code = "ECONNREFUSED"
	case errors.Is(err, syscall.ECONNRESET):
		code = "ECONNRESET"
	case errors.Is(err, syscall.EPIPE):
		code = "EPIPE"
	case errors.Is(err, os.ErrDeadlineExceeded), errors.Is(err, context.DeadlineExceeded):
		code = "ETIMEDOUT"
	case errors.Is(err, os.ErrPermission):
		code = "EACCES"
	}
	return response{"error": code}
}

func (t *tcpState) request(q serviceRequest) response {
	if !t.allowed[q.Payload] && (q.Action == "connect" || q.Action == "allowed") {
		return response{"error": "denied"}
	}
	switch q.Action {
	case "allowed":
		return response{"value": true}
	case "connect":
		if len(t.streams) >= 32 {
			return response{"error": "EMFILE"}
		}
		host, port, _ := net.SplitHostPort(q.Payload)
		ctx, cancel := context.WithTimeout(t.ctx, 10*time.Second)
		defer cancel()
		// Resolve once and dial that numeric address. A DNS grant cannot be
		// redirected to a private address. Literal IPs require an exact grant.
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return tcpError(err)
		}
		_, literalErr := netip.ParseAddr(host)
		err = os.ErrPermission
		for _, ip := range ips {
			ip = ip.Unmap()
			if literalErr != nil && (!ip.IsGlobalUnicast() || ip.IsPrivate()) {
				continue
			}
			var conn net.Conn
			conn, err = (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), port))
			if err != nil {
				continue
			}
			c := conn.(*net.TCPConn)
			t.next++
			t.streams[t.next] = c
			local, remote := c.LocalAddr().(*net.TCPAddr), c.RemoteAddr().(*net.TCPAddr)
			return response{"id": t.next, "host": remote.IP.String(), "local": local.IP.String(), "port": local.Port}
		}
		return tcpError(err)
	}
	c := t.streams[q.ID]
	if c == nil {
		return response{"error": "EBADF"}
	}
	switch q.Action {
	case "read":
		// A short poll cooperates with guest IO.select and TLS memory BIOs.
		if err := c.SetReadDeadline(time.Now().Add(time.Millisecond)); err != nil {
			return tcpError(err)
		}
		var buf [16384]byte
		n, err := c.Read(buf[:])
		if n > 0 {
			return response{"data": buf[:n]}
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return response{"wait": true}
		}
		if err == io.EOF {
			return response{"eof": true}
		}
		return tcpError(err)
	case "write":
		if len(q.Payload) > 22000 {
			return response{"error": "EINVAL"}
		}
		data, err := base64.StdEncoding.DecodeString(q.Payload)
		if err != nil || len(data) > 16384 {
			return response{"error": "EINVAL"}
		}
		if err := c.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
			return tcpError(err)
		}
		stop := context.AfterFunc(t.ctx, func() { c.Close() })
		defer stop()
		n, err := c.Write(data)
		if n == 0 && err != nil {
			return tcpError(err)
		}
		return response{"value": n}
	case "shutdown":
		if err := c.CloseWrite(); err != nil {
			return tcpError(err)
		}
	case "close":
		delete(t.streams, q.ID)
		c.Close()
	default:
		return response{"error": "EINVAL"}
	}
	return response{}
}
