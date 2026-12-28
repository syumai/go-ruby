package gruby

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"testing/fstest"

	ruby "github.com/syumai/go-ruby"
)

func TestLicenses(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("application terms"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if status := licenses([]string{"-root", dir}, &out, &diag); status != 0 {
		t.Fatal(status, diag.String())
	}
	for _, s := range []string{"===== LICENSE-BSDL =====", "===== LICENSE-RUBY =====", "licenses/BSDL", "ruby.sha256", "LICENSE.wasmify", "LICENSE.wasm2go", "application terms", "licenses/extensions.lock"} {
		if !strings.Contains(out.String(), s) {
			t.Fatal("missing", s)
		}
	}
	out.Reset()
	if status := licenses([]string{"-strict", "-root", t.TempDir()}, &out, &diag); status != 1 || !strings.Contains(out.String(), "REVIEW missing application") {
		t.Fatal(status, diag.String())
	}
}

func TestGemNotices(t *testing.T) {
	files := fstest.MapFS{
		"LICENSE":                                 {Data: []byte("owner")},
		"vendor/demo-1/MIT-LICENSE.txt":           {Data: []byte("demo terms")},
		"vendor/demo-1/NOTICE":                    {Data: []byte("attribution")},
		"vendor/demo-1/lib/license.rb":            {Data: []byte("source code")},
		"locked/specifications/missing-1.gemspec": {Data: []byte("never execute")},
	}
	var r noticeReport
	if err := r.application(files); err != nil {
		t.Fatal(err)
	}
	if len(r.issues) != 1 || !strings.Contains(r.issues[0], "missing-1") || !strings.Contains(r.String(), "demo terms") || !strings.Contains(r.String(), "attribution") || strings.Contains(r.String(), "source code") {
		t.Fatal(r.issues, r.String())
	}
}

func TestModuleCache(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "example.org", "!test@v1.0.0")
	if err := os.MkdirAll(p, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "LICENSE"), []byte("terms"), 0600); err != nil {
		t.Fatal(err)
	}
	var r noticeReport
	for _, name := range []string{"example.org/Test", "../private"} {
		if err := r.module(ruby.DistributionFiles(), dir, &debug.Module{Path: name, Version: "v1.0.0"}); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.issues) != 1 || !strings.Contains(r.String(), "terms") {
		t.Fatal(r.issues)
	}
}
