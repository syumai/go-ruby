package rack

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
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

func TestPrewarmAdmission(t *testing.T) {
	h, err := NewPool(t.Context(), fixture(), "config.ru", Options{Workers: 1, MaxRequests: 1, Prewarm: true, MaxInflight: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	h.slots <- struct{}{}
	check(t, h, "/", 503, "")
	<-h.slots
	check(t, h, "/", 200, "1")
	select {
	case w := <-h.idle:
		h.idle <- w
		if w.session == nil || w.calls != 0 {
			t.Fatal("no replacement")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("replacement timed out")
	}
	check(t, h, "/", 200, "1")
}

func TestStream(t *testing.T) {
	cfg := fixture()
	cfg.FS.(fstest.MapFS)["config.ru"].Data = []byte(`
class Parts
 def each
  yield "first"
  raise 'after write' if @bad
  yield "last"
 end
 def initialize(bad); @bad=bad; end
 def close; $closed=true; end
end
->(env){[200,{},env["PATH_INFO"]=="/closed" ? [$closed.to_s] : Parts.new(env["PATH_INFO"]=="/fail")]}
`)
	h, e := NewPool(t.Context(), cfg, "config.ru", Options{Workers: 1, Stream: true})
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close(t.Context())
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", "/", nil))
	if !res.Flushed || res.Body.String() != "firstlast" {
		t.Fatal(res)
	}
	func() {
		defer func() {
			if recover() != http.ErrAbortHandler {
				t.Fatal("expected aborted connection")
			}
		}()
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/fail", nil))
	}()
	check(t, h, "/closed", 200, "true")
}

func TestSnapshotWorkers(t *testing.T) {
	h, e := NewPool(t.Context(), fixture(), "config.ru", Options{Workers: 2, Snapshot: true, MaxRequests: 2})
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close(t.Context())
	for _, want := range []string{"1", "1", "2", "2", "1"} {
		check(t, h, "/", 200, want)
	}
}

func TestCooperativeJobs(t *testing.T) {
	ctx := t.Context()
	h, err := NewPool(ctx, fixture(), "config.ru", Options{Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(ctx)
	r, err := h.eval(ctx, `require "wasi/jobs"
 WASI::Jobs.enqueue(at: Time.now.to_f+3600) { raise "too early" }
 WASI::Jobs.enqueue { raise "failure" }
 WASI::Jobs.enqueue { WASI::Jobs::Delivery.new("こんにちは\n") }
 WASI::Jobs.enqueue { "not a delivery" }`)
	if err != nil || r.Exception != "" {
		t.Fatal(err, r.Exception)
	}
	if _, err = h.Tick(ctx); err == nil {
		t.Fatal("expected job failure")
	}
	for _, want := range []string{"こんにちは\n", "", ""} {
		got, err := h.Tick(ctx)
		if err != nil || string(got) != want {
			t.Fatalf("tick = %q, %v", got, err)
		}
	}
}
