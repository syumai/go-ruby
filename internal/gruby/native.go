package gruby

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

//go:embed native/package.rb
var nativePackage string

//go:embed native/defaults.lock
var nativePins string

//go:embed native/link.rb
var nativeLink string

//go:embed native/program.go.tmpl
var nativeProgram string

//go:embed native/boot.rb
var nativeBoot []byte

func hostRuby(ctx context.Context, log io.Writer, script string, args ...string) error {
	ruby := os.Getenv("GRUBY_RUBY")
	if ruby == "" {
		ruby = "ruby"
	}
	cmd := exec.CommandContext(ctx, ruby, append([]string{"-e", script, "--"}, args...)...)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("native CRuby build (set GRUBY_RUBY to a CRuby 4.1+ development installation): %w", err)
	}
	return nil
}

func (opts gemBuildOptions) native(ctx context.Context, dest string, sources []string, log io.Writer) error {
	cache := os.Getenv("GRUBY_GEM_CACHE")
	if cache == "" {
		home, err := os.UserCacheDir()
		if err != nil {
			return err
		}
		cache = filepath.Join(home, "gruby/gems")
	}
	dest, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	script := "DEFAULT_PINS=" + strconv.Quote(nativePins) + "\n" + nativePackage
	args := []string{dest, opts.lock, opts.pins, strconv.FormatBool(opts.resolve), cache}
	return hostRuby(ctx, log, script, append(args, sources...)...)
}

func linkNativeGems(ctx context.Context, dir string, paths []string, mode string, log io.Writer) error {
	for key, want := range map[string]string{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH} {
		if got := os.Getenv(key); got != "" && got != want {
			return fmt.Errorf("native CRuby requires %s=%s", key, want)
		}
	}
	work := filepath.Dir(dir)
	host := filepath.Join(work, "host")
	licenses := filepath.Join(dir, "licenses")
	for _, remove := range []string{"native", "go/github.com/syumai/rubywasm2go@*"} {
		matches, err := filepath.Glob(filepath.Join(licenses, remove))
		if err != nil {
			return err
		}
		for _, m := range matches {
			if err := os.RemoveAll(m); err != nil {
				return err
			}
		}
	}
	if err := hostRuby(ctx, log, nativeLink, append([]string{host, licenses, mode}, paths...)...); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(host, "boot.rb"), nativeBoot, 0600); err != nil {
		return err
	}
	return packApp(host, "bin/ruby", filepath.Join(work, "host.zip"))
}

func nativeMain(entry string, server bool, defaults []string) string {
	opts, _ := json.Marshal(defaults)
	return strings.NewReplacer("APP_ENTRY", strconv.Quote(entry), "APP_SERVER", strconv.FormatBool(server), "APP_DEFAULTS", strconv.Quote(string(opts))).Replace(nativeProgram)
}
