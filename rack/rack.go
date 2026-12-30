// Package rack serves a Rack 3 application on net/http.
package rack

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path"
	"strings"
	"sync/atomic"
	"time"

	ruby "github.com/syumai/go-ruby"
	"github.com/syumai/go-ruby/internal"
)

//go:embed bridge.rb
var bridge string

func boot(ctx context.Context, open func(context.Context) (*ruby.Session, error), entry string) (*ruby.Session, error) {
	s, err := open(ctx)
	if err != nil {
		return nil, err
	}
	code := bridge + "\n" + cableBridge + fmt.Sprintf("\nGoRack.boot(['%x'].pack('H*'))", path.Join("/", entry))
	r, err := s.Exec(ctx, code, "(rack)")
	if err != nil || r.Status != 0 || r.Exited {
		s.Close(ctx)
		if err == nil {
			err = fmt.Errorf("Rack startup: %s%s", r.Exception, r.Stderr)
		}
		return nil, err
	}
	return s, nil
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if h.slots != nil {
		select {
		case h.slots <- struct{}{}:
			defer func() { <-h.slots }()
		default:
			http.Error(w, "Rack capacity exceeded", http.StatusServiceUnavailable)
			return
		}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 8<<20))
	if err != nil {
		http.Error(w, "invalid or oversized request", 413)
		return
	}
	scheme, port := "http", "80"
	if req.TLS != nil {
		scheme, port = "https", "443"
	}
	host := req.Host
	if name, p, e := net.SplitHostPort(host); e == nil {
		host, port = name, p
	}
	ip, _, _ := net.SplitHostPort(req.RemoteAddr)
	env := map[string]string{"REQUEST_METHOD": req.Method, "SCRIPT_NAME": "", "PATH_INFO": req.URL.EscapedPath(), "QUERY_STRING": req.URL.RawQuery, "SERVER_NAME": host, "SERVER_PORT": port, "SERVER_PROTOCOL": req.Proto, "REMOTE_ADDR": ip, "HTTP_HOST": req.Host, "rack.url_scheme": scheme}
	for key, v := range req.Header {
		k := strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
		if k != "CONTENT_TYPE" && k != "CONTENT_LENGTH" {
			k = "HTTP_" + k
		}
		env[k] = strings.Join(v, ", ")
	}
	if len(body) > 0 || req.ContentLength > 0 {
		env["CONTENT_LENGTH"] = fmt.Sprint(len(body))
	}
	input, _ := json.Marshal(env)
	if h.cable && strings.EqualFold(req.Header.Get("Upgrade"), "websocket") {
		h.serveCable(w, req, input)
		return
	}
	response := &responseWriter{w: w, head: req.Method == "HEAD", stream: h.stream}
	ctx := req.Context()
	if h.stream {
		response.client = ctx
		var release func()
		ctx, release = response.withCleanup(ctx)
		defer release()
	}
	ctx = internal.WithExchange(ctx, body, response)
	r, err := h.eval(ctx, fmt.Sprintf("GoRack.call('%s',%t)", base64.StdEncoding.EncodeToString(input), h.stream))
	if errors.Is(err, ruby.ErrClosed) {
		http.Error(w, "Rack server closed", 503)
		return
	}
	if err != nil || r.Exception != "" || r.Exited || response.failed || response.status == 0 {
		if response.committed {
			panic(http.ErrAbortHandler)
		}
		http.Error(w, "Rack evaluation failed", 500)
		return
	}
	if !response.committed {
		response.commit()
		if !response.head {
			w.Write(response.body.Bytes())
		}
	}
}

// Once streaming has started, first let Ruby unwind a failed write through
// its ensure block. Interrupt the VM if it does not yield within the grace
// period. Queued requests and non-streaming work still cancel immediately.
func (r *responseWriter) withCleanup(parent context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(parent))
	stop := context.AfterFunc(parent, func() {
		if r.sending.Load() {
			timer := time.NewTimer(250 * time.Millisecond)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
		}
		cancel()
	})
	if parent.Err() != nil {
		cancel()
	}
	return ctx, func() { stop(); cancel() }
}

type responseWriter struct {
	client                          context.Context
	sending                         atomic.Bool
	w                               http.ResponseWriter
	head, stream, committed, failed bool
	status                          int
	headers                         [][2]string
	meta, body                      bytes.Buffer
}

func (r *responseWriter) commit() {
	for _, pair := range r.headers {
		r.w.Header().Add(pair[0], pair[1])
	}
	r.w.WriteHeader(r.status)
	r.committed = true
}
func (r *responseWriter) Write(p []byte) (n int, err error) {
	if r.failed {
		return 0, io.ErrClosedPipe
	}
	defer func() {
		if err != nil {
			r.failed = true
		}
	}()
	total := len(p)
	if r.status == 0 {
		line, rest, found := bytes.Cut(p, []byte{'\n'})
		if r.meta.Len()+len(line) > 1<<20 {
			return 0, errors.New("oversized Rack headers")
		}
		r.meta.Write(line)
		if !found {
			return total, nil
		}
		var res struct {
			Status  int
			Headers [][2]string
		}
		if json.Unmarshal(r.meta.Bytes(), &res) != nil || res.Status < 200 || res.Status > 599 {
			return 0, errors.New("invalid Rack headers")
		}
		r.status, r.headers = res.Status, res.Headers
		r.head = r.head || r.status == 204 || r.status == 304
		p = rest
	}
	if len(p) == 0 || r.head {
		return total, nil
	}
	if !r.stream {
		if len(p) > 16<<20-r.body.Len() {
			return 0, errors.New("oversized Rack response")
		}
		r.body.Write(p)
	} else {
		if r.client != nil && r.client.Err() != nil {
			return 0, io.ErrClosedPipe
		}
		if !r.committed {
			r.sending.Store(true)
			r.commit()
		}
		if _, err = r.w.Write(p); err != nil {
			return 0, err
		}
		if f, ok := r.w.(http.Flusher); ok {
			f.Flush()
		}
		if r.client != nil && r.client.Err() != nil {
			return 0, io.ErrClosedPipe
		}
	}
	return total, nil
}
