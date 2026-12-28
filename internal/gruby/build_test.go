package gruby

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildPortable(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.rb"), []byte("puts ARGV.fetch(0)"), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dest, "standalone")
	var log bytes.Buffer
	if buildApp(t.Context(), false, []string{"-root", root, "-o", bin}, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), bin, "portable")
	cmd.Dir = dest
	cmd.Env = []string{"PATH="}
	if data, err := cmd.CombinedOutput(); err != nil || string(data) != "portable\n" {
		t.Fatal(err, string(data))
	}
}

func TestPinSelection(t *testing.T) {
	digest := strings.Repeat("a", 64)
	data := fmt.Sprintf("GEM\n\nCHECKSUMS\n  a (1.0) sha256=%s\n  b (2.0) sha256=%s\n  c (3.0-arm64-darwin) sha256=%s\n\nBUNDLED WITH\n   4.0.9\n", digest, digest, digest)
	pins, locked, err := gemPins(data, "arm64-darwin", "b", digest)
	if err != nil || !locked || len(pins) != 3 || pins[1].key != "c-3.0-arm64-darwin" || pins[2].key != "bundler-4.0.9" {
		t.Fatal(pins, err)
	}
	if _, _, err := gemPins("a 1.0", "", "", ""); err == nil {
		t.Fatal("accepted unpinned version")
	}
}

func TestOfflineVerification(t *testing.T) {
	dir := t.TempDir()
	pin := gemPin{"a-1", fmt.Sprintf("%x", sha256.Sum256([]byte("valid")))}
	for _, value := range []string{"", "invalid", "valid"} {
		if value != "" {
			if err := os.WriteFile(filepath.Join(dir, "a-1.gem"), []byte(value), 0600); err != nil {
				t.Fatal(err)
			}
		}
		_, err := fetchGem(context.Background(), nil, pin, dir, true)
		if (err == nil) != (value == "valid") {
			t.Fatal(value, err)
		}
	}
}

func TestExtractRubyFiles(t *testing.T) {
	for _, name := range []string{"lib/a.rb", "lib/a.so", "app/assets/javascripts/demo.js", "app/assets/javascripts/private.yml", "lib/../../escape.rb"} {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0644, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		dest := t.TempDir()
		err := extractRubyFiles(dest, &b)
		if (err != nil) != strings.Contains(name, "..") {
			t.Fatal(name, err)
		}
		if err == nil {
			_, err = os.Stat(filepath.Join(dest, name))
			if (err == nil) != (name == "lib/a.rb" || name == "app/assets/javascripts/demo.js") {
				t.Fatal(name, err)
			}
		}
	}
}

func TestMinitestNotice(t *testing.T) {
	const notice = "== LICENSE:\n\n(The MIT License)\n"
	data := "description\n" + notice
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "README.rdoc", Typeflag: tar.TypeReg, Size: int64(len(data))}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "minitest-5.25.5")
	if err := extractRubyFiles(dir, &b); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
	if err != nil || string(got) != notice {
		t.Fatal(string(got), err)
	}
}
