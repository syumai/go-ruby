// Package rack serves a buffered Rack 3 application on net/http.
package rack

import (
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

	ruby "github.com/syumai/go-ruby"
)

//go:embed bridge.rb
var bridge string

// Handler shares one serialized VM across requests.
type Handler struct{ s *ruby.Session }

func New(ctx context.Context, cfg ruby.Config, entry string) (*Handler, error) {
	s, err := ruby.NewSession(ctx, cfg)
	if err != nil {
		return nil, err
	}
	code := bridge + fmt.Sprintf("\nGoRack.boot(['%x'].pack('H*'))", path.Join("/", entry))
	r, err := s.Exec(ctx, code, "(rack)")
	if err != nil || r.Status != 0 || r.Exited {
		s.Close(ctx)
		if err == nil {
			err = fmt.Errorf("Rack startup: %s%s", r.Exception, r.Stderr)
		}
		return nil, err
	}
	return &Handler{s}, nil
}

func (h *Handler) Close(ctx context.Context) error { _, err := h.s.Close(ctx); return err }

// BridgeSource implements the Rack side of the buffered transport.
func BridgeSource() string { return bridge }

// Transport exchanges a base64 request and response with a Rack process.
type Transport func(context.Context, string) (string, error)

func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	Transport(h.exchange).ServeHTTP(w, req)
}

func (h *Handler) exchange(ctx context.Context, input string) (string, error) {
	r, err := h.s.Eval(ctx, "GoRack.call('"+input+"')")
	if err != nil || r.Exception != "" || r.Exited {
		return "", errors.New("Rack evaluation failed")
	}
	var encoded string
	err = json.Unmarshal([]byte(r.Value), &encoded)
	return encoded, err
}

func (exchange Transport) ServeHTTP(w http.ResponseWriter, req *http.Request) {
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
	env := map[string]string{"REQUEST_METHOD": req.Method, "SCRIPT_NAME": "", "PATH_INFO": req.URL.EscapedPath(), "QUERY_STRING": req.URL.RawQuery, "SERVER_NAME": host, "SERVER_PORT": port, "SERVER_PROTOCOL": req.Proto, "REMOTE_ADDR": ip, "HTTP_HOST": req.Host, "rack.url_scheme": scheme, "body": base64.StdEncoding.EncodeToString(body)}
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
	encoded, err := exchange(req.Context(), base64.StdEncoding.EncodeToString(input))
	if err != nil {
		http.Error(w, "Rack evaluation failed", 500)
		return
	}
	var res struct {
		Status  int
		Headers [][2]string
		Body    []byte
	}
	raw, e := base64.StdEncoding.DecodeString(encoded)
	if err != nil || e != nil || json.Unmarshal(raw, &res) != nil || res.Status < 200 || res.Status > 599 {
		http.Error(w, "invalid Rack response", 502)
		return
	}
	for _, pair := range res.Headers {
		w.Header().Add(pair[0], pair[1])
	}
	w.WriteHeader(res.Status)
	if req.Method != "HEAD" && res.Status != 204 && res.Status != 304 {
		w.Write(res.Body)
	}
}
