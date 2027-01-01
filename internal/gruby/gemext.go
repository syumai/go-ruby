package gruby

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func gemSDK() string {
	if dir := os.Getenv("GRUBY_SDK"); dir != "" {
		return dir
	}
	return "../ruby-wasm"
}

func gemTool(ctx context.Context, sdk string, args []string, log io.Writer) error {
	tool := filepath.Join(sdk, "gem_package.py")
	if _, err := os.Stat(tool); err != nil {
		return fmt.Errorf("set GRUBY_SDK to a prepared ruby-wasm checkout containing gem_package.py: %w", err)
	}
	cmd := exec.CommandContext(ctx, "python3", append([]string{tool}, args...)...)
	cmd.Stdout, cmd.Stderr = log, log
	if os.Getenv("GRUBY_GEM_CACHE") == "" {
		if home, err := os.UserCacheDir(); err == nil {
			cmd.Env = append(os.Environ(), "GRUBY_GEM_CACHE="+filepath.Join(home, "gruby/gems"))
		}
	}
	return cmd.Run()
}

type gemBuildOptions struct {
	sdk, lock, pins  string
	resolve, prelink bool
}

func (opts gemBuildOptions) build(ctx context.Context, dest string, sources []string, log io.Writer) error {
	if _, err := nativeMode(); err != nil {
		return err
	} else if opts.prelink && os.Getenv("GRUBYNATIVE") != "" {
		return fmt.Errorf("-prelink builds a Wasm reactor and cannot use GRUBYNATIVE")
	}
	if dest == "" {
		if len(sources) != 1 {
			return fmt.Errorf("specify -o DIR for multiple gems")
		}
		dest = strings.TrimSuffix(filepath.Base(sources[0]), ".gem") + ".grubyext"
	}
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return fmt.Errorf("extension output must be a new directory: %s", dest)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dest), ".gruby-gems-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if !opts.prelink {
		if err := opts.native(ctx, tmp, sources, log); err != nil {
			return err
		}
		return os.Rename(tmp, dest)
	}
	args := []string{"build", tmp}
	if opts.lock != "" {
		args = append(args, "--lock", opts.lock)
	}
	if opts.pins != "" {
		args = append(args, "--pins", opts.pins)
	}
	if opts.prelink {
		args = append(args, "--prelink")
	}
	if opts.resolve {
		args = append(args, "--resolve")
	}
	if err := gemTool(ctx, opts.sdk, append(args, sources...), log); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

// CRuby VALUEs cannot cross Wasm memories. Link all selected archives into
// one reactor and reuse the same bridge preparation as locked SDK builds.
func linkGemPackages(ctx context.Context, dir string, paths []string, log io.Writer) error {
	src, err := sourceDir(ctx)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, "internal/internal/wasm2go")); !os.IsNotExist(err) {
		return fmt.Errorf("gem packages require standard gruby")
	}
	output := filepath.Join(paths[0], "_linked")
	if _, err := os.Stat(output); len(paths) != 1 || os.IsNotExist(err) {
		build := filepath.Join(dir, "_linked")
		if err := gemTool(ctx, gemSDK(), append([]string{"link", build}, paths...), log); err != nil {
			return err
		}
		output = filepath.Join(build, "current")
	} else if err != nil {
		return err
	} else {
		output, err = filepath.Abs(output)
		if err != nil {
			return err
		}
	}
	for _, name := range []string{"memfs.patch", "memfs-cow.patch", "memfs-fork.patch", "memfs-preallocate.patch", "scripts/locals/main.go"} {
		if err := copyGemFile(filepath.Join(src, name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	cmd := exec.CommandContext(ctx, "sh", filepath.Join(src, "scripts/sync.sh"), output)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "LOCAL_RUNTIME=1", "GOWORK=off")
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("prepare linked CRuby: %w", err)
	}
	for _, name := range []string{"native", "go/github.com/syumai/rubywasm2go@*"} {
		matches, err := filepath.Glob(filepath.Join(dir, "licenses", name))
		if err != nil {
			return err
		}
		for _, match := range matches {
			if err := os.RemoveAll(match); err != nil {
				return err
			}
		}
	}
	if err := os.CopyFS(filepath.Join(dir, "licenses/native"), os.DirFS(filepath.Join(output, "licenses/native"))); err != nil {
		return err
	}
	if err := copyGemFile(filepath.Join(output, "extensions.lock"), filepath.Join(dir, "licenses/extensions.lock")); err != nil {
		return err
	}
	return copyGemFile(filepath.Join(output, "DISTRIBUTION.md"), filepath.Join(dir, "licenses/REACTOR.md"))
}

func copyGemFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0600)
}
