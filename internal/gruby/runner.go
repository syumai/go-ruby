package gruby

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type reuseRunner struct{}

// Fingerprint the final, staged inputs, including the generated Go main,
// selected adapters, runtime sources, Go dependency pins and application ZIP.
func runnerPath(ctx context.Context, work, cgo string) string {
	if ctx.Value(reuseRunner{}) != true || os.Getenv("GRUBY_NOCACHE") == "1" {
		return ""
	}
	home, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	h := sha256.New()
	fmt.Fprintln(h, "runner-v1", runtime.Version(), runtime.GOOS, runtime.GOARCH, cgo)
	cmd := exec.CommandContext(ctx, "go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOFLAGS", "GOEXPERIMENT", "CC", "CGO_CFLAGS", "CGO_LDFLAGS", "GOAMD64", "GOARM64")
	cmd.Env = append(os.Environ(), "CGO_ENABLED="+cgo, "GOWORK=off")
	cmd.Dir = filepath.Join(work, "runtime")
	env, e := cmd.Output()
	if e != nil {
		return ""
	}
	h.Write(env)
	for _, k := range []string{"GRUBY_VM_PACKAGE", "GRUBYNATIVE", "SDKROOT", "MACOSX_DEPLOYMENT_TARGET", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "GOARM", "GOTOOLCHAIN"} {
		fmt.Fprintf(h, "%s=%q\n", k, os.Getenv(k))
	}
	err = fs.WalkDir(os.DirFS(work), ".", func(n string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("uncacheable %s", n)
		}
		f, e := os.Open(filepath.Join(work, n))
		if e != nil {
			return e
		}
		defer f.Close()
		digest := sha256.New()
		if _, e = io.Copy(digest, f); e != nil {
			return e
		}
		fmt.Fprintf(h, "%q %x\n", n, digest.Sum(nil))
		return nil
	})
	if err != nil {
		return ""
	}
	return filepath.Join(home, "gruby", "runners", fmt.Sprintf("%x", h.Sum(nil)))
}

func copyRunner(src, dst string) bool {
	f, e := os.Open(src)
	if e != nil {
		return false
	}
	defer f.Close()
	dir := filepath.Dir(dst)
	if os.MkdirAll(dir, 0700) != nil {
		return false
	}
	tmp, e := os.CreateTemp(dir, ".runner-")
	if e != nil {
		return false
	}
	defer os.Remove(tmp.Name())
	_, e = io.Copy(tmp, f)
	return tmp.Close() == nil && e == nil && os.Chmod(tmp.Name(), 0700) == nil && os.Rename(tmp.Name(), dst) == nil
}

func hostLibc() string {
	if runtime.GOOS == "darwin" {
		return "libSystem"
	}
	if runtime.GOOS == "linux" {
		if _, err := exec.Command("getconf", "GNU_LIBC_VERSION").Output(); err == nil {
			return "glibc"
		}
		if b, _ := exec.Command("ldd", "--version").CombinedOutput(); strings.Contains(string(b), "musl") {
			return "musl"
		}
	}
	return ""
}
