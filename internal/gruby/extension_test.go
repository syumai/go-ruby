package gruby

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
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
	run(2, "build", "-purego", "main.rb")
	run(2, "ext", "build", "-plan", "demo.c")
	t.Setenv("GRUBYNATIVE", "wasm")
	dest := filepath.Join(dir, "demo.grubyext")
	run(1, "ext", "build", "-o", dest, "demo.c")
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("left partial output")
	}
	t.Setenv("GRUBYNATIVE", "")
	t.Setenv("WASI_SDK_PATH", "")
	if mode, err := nativeMode(); err != nil || mode != "link" {
		t.Fatal(mode, err)
	}
}

func TestExtensionPackage(t *testing.T) {
	t.Setenv("GRUBYNATIVE", "")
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
		if _, err := attachExtensions(context.Background(), t.TempDir(), []string{pkg}, os.Stderr); err == nil {
			t.Fatal(body)
		}
	}
	write("demo/gruby-extension.json", `{"ABI":1,"Mode":"wasm","Name":"demo"}`)
	// A native setting must never promote a prebuilt Wasm package.
	t.Setenv("GRUBYNATIVE", "load")
	wasm := t.TempDir()
	if cgo, err := attachExtensions(t.Context(), wasm, []string{pkg}, os.Stderr); err != nil || cgo != "0" {
		t.Fatal(cgo, err)
	}
	data, err := os.ReadFile(filepath.Join(wasm, "licenses/extensions/demo/gruby-extension.json"))
	if err != nil || !bytes.Contains(data, []byte(`"Mode":"wasm"`)) {
		t.Fatal(string(data), err)
	}
	t.Setenv("GRUBYNATIVE", "")
	dst := t.TempDir()
	if _, err := attachExtensions(context.Background(), dst, []string{pkg, pkg}, os.Stderr); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "licenses/extensions/demo/REVIEW.txt")); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "app.zip")
	if err := packApp(root, "main.rb", archive); err != nil {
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

func TestGemPackageCLI(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "packed")
	t.Setenv("GRUBYNATIVE", "load")
	var log bytes.Buffer
	if Run(t.Context(), []string{"ext", "build", "-prelink", "-o", dest, "-lock", "Gemfile.lock"}, nil, &log, &log) != 1 || !strings.Contains(log.String(), "cannot use GRUBYNATIVE") {
		t.Fatal(log.String())
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("left partial output")
	}
	t.Setenv("GRUBYNATIVE", "")
	t.Setenv("GRUBY_SDK", t.TempDir())
	for _, args := range [][]string{
		{"ext", "build", "-prelink", "-o", dest, "-lock", "Gemfile.lock", "msgpack"},
		{"ext", "build", "-o", dest, "-I", "include", "bcrypt"},
		{"ext", "build", "-o", dest, "-prelink", "demo.c"},
		{"ext", "build", "-o", dest, "-plan", "-lock", "Gemfile.lock"},
	} {
		var log bytes.Buffer
		if Run(context.Background(), args, nil, &log, &log) != 2 {
			t.Fatal(args, log.String())
		}
	}
}

func TestRejectHostInterpreterPackage(t *testing.T) {
	pkg := t.TempDir()
	if err := os.WriteFile(filepath.Join(pkg, "gruby-extension.json"), []byte(`{"ABI":1,"Mode":"cruby-native"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"link", "load"} {
		t.Setenv("GRUBYNATIVE", mode)
		if _, err := attachExtensions(t.Context(), t.TempDir(), []string{pkg}, os.Stderr); err == nil || !strings.Contains(err.Error(), "Rebuild") {
			t.Fatalf("%s: %v", mode, err)
		}
	}
}

func TestRunnerKey(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GRUBY_NOCACHE", "")
	if err := os.Mkdir(filepath.Join(dir, "runtime"), 0700); err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), reuseRunner{}, true)
	address := func() string { return runnerPath(ctx, dir, "0") }
	a := address()
	if a == "" || address() != a {
		t.Fatal("unstable key")
	}
	if err := os.WriteFile(filepath.Join(dir, "app.zip"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	b := address()
	if a == b {
		t.Fatal("ignored application")
	}
	t.Setenv("GRUBY_VM_PACKAGE", "changed")
	if address() == b {
		t.Fatal("ignored VM package")
	}
	t.Setenv("GRUBY_NOCACHE", "1")
	if address() != "" {
		t.Fatal("cache enabled")
	}
}

func TestCrossTarget(t *testing.T) {
	arch := "arm64"
	if runtime.GOARCH == arch {
		arch = "amd64"
	}
	t.Setenv("GOOS", "linux")
	t.Setenv("GOARCH", arch)
	t.Setenv("CC", "")
	t.Setenv("GRUBY_TARGET_LIBC", "")
	if _, err := targetLibc(); err == nil {
		t.Fatal("assumed a cross libc")
	}
	t.Setenv("GRUBY_TARGET_LIBC", "glibc")
	if libc, err := targetLibc(); err != nil || libc != "glibc" {
		t.Fatal(libc, err)
	}
	if targetPlatform() != "linux/"+arch {
		t.Fatal(targetPlatform())
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "demo.c")
	if err := os.WriteFile(src, []byte("#include <ruby.h>\nvoid Init_demo(void){}"), 0600); err != nil {
		t.Fatal(err)
	}
	pkg := filepath.Join(dir, "demo.grubyext")
	if err := buildPackage(t.Context(), []string{src}, pkg, nil); err == nil || !strings.Contains(err.Error(), "set CC") {
		t.Fatal(err)
	}
	t.Setenv("CC", "cc")
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		if err := buildPackage(t.Context(), []string{src}, pkg, nil); err == nil || !strings.Contains(err.Error(), "incompatible object") {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(pkg); !os.IsNotExist(err) {
		t.Fatal("published a mismatched SDK package")
	}
}
