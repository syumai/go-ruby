package rack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

type disconnect struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (d disconnect) Flush() { d.ResponseRecorder.Flush(); d.cancel() }

func TestDisconnectRunsClose(t *testing.T) {
	cfg := fixture()
	cfg.DataDir = t.TempDir()
	cfg.FS.(fstest.MapFS)["config.ru"].Data = []byte(`
->(env) {
 b=Enumerator.new { |y| 128.times { y << "x"*65536 } }
 b.define_singleton_method(:close){File.write('/data/closed','done')}
 [200,{},b]
}`)
	h, err := NewPool(t.Context(), cfg, "config.ru", Options{Workers: 1, Stream: true})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	d := disconnect{httptest.NewRecorder(), cancel}
	func() {
		defer func() {
			if r := recover(); r != http.ErrAbortHandler {
				t.Fatalf("expected abort, got %v", r)
			}
		}()
		h.ServeHTTP(d, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
	}()
	if b, err := os.ReadFile(filepath.Join(cfg.DataDir, "closed")); err != nil || string(b) != "done" {
		t.Fatalf("body.close: %s %v", b, err)
	}
	if d.Body.Len() > 65536 {
		t.Fatalf("continued sending after cancel: %d", d.Body.Len())
	}
}
