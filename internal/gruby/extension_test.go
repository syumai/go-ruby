package gruby

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtensionCLI(t *testing.T) {
	dir := t.TempDir()
	run := func(status int, args ...string) {
		t.Helper()
		var log bytes.Buffer
		got := Run(context.Background(), args, nil, &log, &log)
		if got != status {
			t.Fatalf("%v: status %d: %s", args, got, log.String())
		}
	}
	run(0, "ext", "sdk", dir)
	if _, err := os.Stat(filepath.Join(dir, "include/ruby.h")); err != nil {
		t.Fatal(err)
	}
	run(2, "build", "-ext", "demo", "-purego", "main.rb")
	run(2, "ext", "build", "-plan", "demo.c")
	t.Setenv("GRUBYNATIVE", "invalid")
	dest := filepath.Join(dir, "demo.grubyext")
	run(1, "ext", "build", "-o", dest, "demo.c")
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("left partial output")
	}
	t.Setenv("GRUBYNATIVE", "")
	t.Setenv("WASI_SDK_PATH", "")
	run(1, "ext", "build", "-o", dest, "../../examples/ext/demo.c")
}

func TestExtensionPackage(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "demo")
	if err := os.MkdirAll(filepath.Join(pkg, "_go"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(file, body string) {
		if err := os.WriteFile(filepath.Join(root, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("main.rb", "")
	write("demo/_go/adapter.go", "package extension")
	for _, body := range []string{`{"ABI":2,"Mode":"wasm","Name":"demo"}`, `{"ABI":1,"Mode":"other","Name":"demo"}`, `{"ABI":1,"Mode":"load","Target":"bad","Name":"demo"}`, `{"ABI":1,"Mode":"wasm","Name":"../bad"}`} {
		write("demo/gruby-extension.json", body)
		if _, err := attachExtensions(context.Background(), t.TempDir(), []string{pkg}); err == nil {
			t.Fatal(body)
		}
	}
	write("demo/gruby-extension.json", `{"ABI":1,"Mode":"wasm","Name":"demo"}`)
	dst := t.TempDir()
	if _, err := attachExtensions(context.Background(), dst, []string{pkg, pkg}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "licenses/extensions/demo/REVIEW.txt")); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "app.zip")
	if err := packApp(root, "main.rb", archive, false); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].Name != "main.rb" {
		t.Fatal("extension package exposed to guest")
	}
}
