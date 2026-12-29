package rack

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	ruby "github.com/syumai/go-ruby"
)

func fixture() ruby.Config {
	return ruby.Config{LoadPaths: []string{"/lib"}, FS: fstest.MapFS{
		"lib/rack.rb":         {Data: []byte("module Rack;end")},
		"lib/rack/builder.rb": {Data: []byte("class Rack::Builder; def self.parse_file(path);eval(File.read(path));end;end")},
		"config.ru": {Data: []byte(`
count = 0
->(env) {
 next [200, {"set-cookie" => ["a=1","b=2"]}, [env["rack.input"].read]] if env["PATH_INFO"] == "/echo"
 exit 2 if env["PATH_INFO"] == "/exit"
 raise "application error" if env["PATH_INFO"] == "/error"
 if env["PATH_INFO"] == "/large"
   parts = Enumerator.new { |y| 18.times { y << ("a" * 1048576) }; count = 100 }
   [200, {}, parts]
 else
   count += 1
   [200, {}, [count.to_s]]
 end
}`)},
	}}
}

func check(t *testing.T, h *Handler, path string, status int, want string) {
	t.Helper()
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
	if res.Code != status || want != "" && res.Body.String() != want {
		t.Fatalf("%s got %d %.80s", path, res.Code, res.Body.String())
	}
}

func TestWorkers(t *testing.T) {
	h, err := NewPool(t.Context(), fixture(), "config.ru", Options{Workers: 2, MaxRequests: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	for _, want := range []string{"1", "1", "2", "2", "1"} {
		check(t, h, "/", 200, want)
	}
	if err := h.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	check(t, h, "/", 503, "")
}

func TestWorkerRecovery(t *testing.T) {
	h, err := New(t.Context(), fixture(), "config.ru")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	check(t, h, "/", 200, "1")
	payload := []byte{0, 13, 10, 39, 34, 92, 255}
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("POST", "/echo", bytes.NewReader(payload)))
	if !bytes.Equal(res.Body.Bytes(), payload) || len(res.Header().Values("Set-Cookie")) != 2 {
		t.Fatal(res.Body.Bytes(), res.Header())
	}
	check(t, h, "/error", 500, "")
	check(t, h, "/large", 500, "")
	check(t, h, "/", 200, "2")
	check(t, h, "/exit", 500, "")
	check(t, h, "/", 200, "1")
	w := <-h.idle
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = h.eval(ctx, "1")
	h.idle <- w
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	check(t, h, "/", 200, "2")
}

func TestInterruptedWorker(t *testing.T) {
	h, err := NewPool(t.Context(), fixture(), "config.ru", Options{Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := h.eval(ctx, "loop {}"); done <- err }()
	for len(h.idle) == 2 && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	// The other interpreter remains usable before the loop is interrupted.
	check(t, h, "/", 200, "1")
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	check(t, h, "/", 200, "2")
	check(t, h, "/", 200, "1")
}

func BenchmarkRackEcho(b *testing.B) {
	h, err := New(b.Context(), fixture(), "config.ru")
	if err != nil {
		b.Fatal(err)
	}
	defer h.Close(b.Context())
	for _, size := range []int{0, 256 << 10} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			payload := make([]byte, size)
			b.SetBytes(int64(size))
			b.ReportAllocs()
			for b.Loop() {
				res := httptest.NewRecorder()
				h.ServeHTTP(res, httptest.NewRequest("POST", "/echo", bytes.NewReader(payload)))
				if res.Code != 200 || res.Body.Len() != size {
					b.Fatal(res.Code, res.Body.Len())
				}
			}
		})
	}
}
