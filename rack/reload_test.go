package rack

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatch(t *testing.T) {
	dir := t.TempDir()
	cfg := fixture()
	if err := os.CopyFS(dir, cfg.FS); err != nil {
		t.Fatal(err)
	}
	cfg.FS = os.DirFS(dir)
	failures := make(chan error, 1)
	h, stop, err := Watch(t.Context(), cfg, "config.ru", Options{Workers: 1}, 25*time.Millisecond, func(err error) {
		select {
		case failures <- err:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	get := func() string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		return w.Body.String()
	}
	if got := get(); got != "1" {
		t.Fatal(got)
	}
	write := func(code string) {
		if e := os.WriteFile(filepath.Join(dir, "config.ru"), []byte(code), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("raise 'bad reload'")
	select {
	case <-failures:
	case <-time.After(10 * time.Second):
		t.Fatal("expected reload failure")
	}
	if got := get(); got != "2" {
		t.Fatal(got)
	}
	write("->(env){[200,{},['new']]}")
	deadline := time.Now().Add(10 * time.Second)
	for get() != "new" {
		if time.Now().After(deadline) {
			t.Fatal("reload timed out")
		}
		time.Sleep(25 * time.Millisecond)
	}
}
