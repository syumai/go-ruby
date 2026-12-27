package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBundleArguments(t *testing.T) {
	var log bytes.Buffer
	for _, args := range [][]string{{"-lock", "Gemfile.lock"}, {"-output", "tmp"}} {
		if status := buildExtensions(t.Context(), args, &log, &log); status != 2 {
			t.Fatal(status, log.String())
		}
	}
	dir := t.TempDir()
	script := `import sys, pathlib
assert all(pathlib.Path(p).is_absolute() for p in sys.argv[1:])
assert pathlib.Path(sys.argv[1]).name == "Gemfile.lock"
assert pathlib.Path(sys.argv[2]).name == "app-build"
`
	if err := os.WriteFile(filepath.Join(dir, "bundle.py"), []byte(script), 0600); err != nil {
		t.Fatal(err)
	}
	if status := buildExtensions(t.Context(), []string{"-sdk", dir, "-lock", "Gemfile.lock", "-output", "app-build"}, &log, &log); status != 0 {
		t.Fatal(status, log.String())
	}
}
