package gruby

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestExpandedGem(t *testing.T) {
	dir := t.TempDir()
	archive := func(name string, b []byte) []byte {
		var buf bytes.Buffer
		w := tar.NewWriter(&buf)
		if err := w.WriteHeader(&tar.Header{Name: name, Size: int64(len(b)), Mode: 0644}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	gem := func(code string) []byte {
		var buf bytes.Buffer
		z := gzip.NewWriter(&buf)
		z.Write(archive("lib/x.rb", []byte(code)))
		z.Close()
		return archive("data.tar.gz", buf.Bytes())
	}
	first := gem("old")
	check := func(data []byte, want string) {
		s, e := expandedGem(dir, "a-1", data)
		if e != nil || string(s["a-1/lib/x.rb"]) != want {
			t.Errorf("expanded %v %v", s, e)
		}
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { check(first, "old") })
	}
	wg.Wait()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	name := filepath.Join(dir, entries[0].Name())
	if cachedFiles(name, "a-1") == nil {
		t.Fatal("not cached")
	}
	if e := os.WriteFile(name, bytes.Repeat([]byte("a"), 50), 0600); e != nil {
		t.Fatal(e)
	}
	check(first, "old")
	if cachedFiles(name, "a-1") == nil {
		t.Fatal("not repaired")
	}
	check(gem("new"), "new")
	check(first, "old")
}
func TestSnapshotCollision(t *testing.T) {
	s := snapshot{"lib/x": []byte("first")}
	if s.add("lib/x", nil) == nil {
		t.Fatal("duplicate")
	}
	tree, err := s.filesystem()
	if err != nil {
		t.Fatal(err)
	}
	b, e := fs.ReadFile(tree, "lib/x")
	if e != nil || string(b) != "first" {
		t.Fatal(b, e)
	}
	s["lib"] = nil
	if _, err = s.filesystem(); err == nil {
		t.Fatal("shadow")
	}
}
