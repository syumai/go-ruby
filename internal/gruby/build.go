package gruby

import (
	"archive/zip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	ruby "github.com/syumai/go-ruby"
)

//go:embed serve.go
var serverSource []byte

//go:embed licenses.go
var noticesSource []byte

//go:embed program.go.tmpl
var programSource string

// Compile against the exact module that supplied the interpreter, including
// application-specific builds that have no published module version.
func sourceDir(ctx context.Context) (string, error) {
	dir := os.Getenv("GRUBY_SOURCE")
	if dir == "" {
		_, file, _, ok := runtime.Caller(0)
		if ok && filepath.IsAbs(file) {
			dir = filepath.Dir(filepath.Dir(filepath.Dir(file)))
		}
		if _, err := os.Stat(filepath.Join(dir, "ruby.sha256")); dir == "" || err != nil {
			info, ok := debug.ReadBuildInfo()
			if !ok || info.Main.Path != runtimeModule || !moduleVersion.MatchString(info.Main.Version) {
				return "", errors.New("set GRUBY_SOURCE to the matching go-ruby module or install a versioned gruby")
			}
			cmd := exec.CommandContext(ctx, "go", "mod", "download", "-json", runtimeModule+"@"+info.Main.Version)
			cmd.Env = append(os.Environ(), "GOWORK=off")
			data, err := cmd.Output()
			if err != nil {
				return "", fmt.Errorf("download go-ruby sources: %w", err)
			}
			var result struct{ Dir string }
			if err = json.Unmarshal(data, &result); err != nil {
				return "", err
			}
			dir = result.Dir
		}
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	expected, err := fs.ReadFile(ruby.DistributionFiles(), "ruby.sha256")
	if err != nil {
		return "", err
	}
	actual, err := os.ReadFile(filepath.Join(dir, "ruby.sha256"))
	if err != nil {
		return "", err
	}
	if string(expected) != string(actual) {
		return "", errors.New("go-ruby source interpreter does not match this gruby")
	}
	return dir, nil
}

func buildApp(ctx context.Context, server bool, args []string, out, diag io.Writer) int {
	f := flag.NewFlagSet("gruby build", flag.ContinueOnError)
	f.SetOutput(diag)
	extensions := extensionFlags(f)
	pure := f.Bool("purego", false, "replace all external C gems with portable backends")
	root := f.String("root", "", "directory to embed in full")
	output := f.String("o", "app", "output executable, outside the guest root")
	var defaults []string
	if server {
		for _, name := range []string{"I", "env"} {
			f.Func(name, "default gruby serve option (repeatable)", func(s string) error { defaults = append(defaults, "-"+name, s); return nil })
		}
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *pure && len(*extensions) > 0 {
		fmt.Fprintln(diag, "-ext cannot be combined with -purego")
		return 2
	}
	if *root == "" && !server && f.NArg() == 1 {
		if !hasOutput(f) {
			*output = strings.TrimSuffix(filepath.Base(f.Arg(0)), ".rb")
		}
		if *output == "" {
			fmt.Fprintln(diag, "empty output")
			return 2
		}
		return project(ctx, "build", *pure, f.Args(), *output, nil, out, diag, *extensions...)
	}
	if (*root == "" && !server) || f.NArg() > 1 {
		f.Usage()
		return 2
	}
	entry := strings.TrimPrefix(f.Arg(0), "/")
	if entry == "" {
		entry = "main.rb"
		if server {
			entry = "config.ru"
		}
	}
	fail := func(err error) int { fmt.Fprintln(diag, err); return 1 }
	if server && *root == "" {
		file := f.Arg(0)
		if file == "" {
			file = "config.ru"
		}
		dir, err := rackProject(ctx, file, diag)
		if err != nil {
			return fail(err)
		}
		defer os.RemoveAll(dir)
		*root, entry = dir, filepath.Base(file)
		for _, path := range projectPaths {
			defaults = append(defaults, "-I", path)
		}
		if !hasOutput(f) {
			*output = "server"
		}
	}
	dst, err := filepath.Abs(*output)
	if err != nil {
		return fail(err)
	}
	src, err := filepath.Abs(*root)
	if err != nil {
		return fail(err)
	}
	if rel, err := filepath.Rel(src, dst); err == nil && filepath.IsLocal(rel) {
		return fail(errors.New("output must be outside -root"))
	}
	dir, err := sourceDir(ctx)
	if err != nil {
		return fail(err)
	}
	work, err := os.MkdirTemp("", "gruby-build-*")
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(work)
	cgo := "0"
	if len(*extensions) > 0 {
		staged := filepath.Join(work, "runtime")
		if err := copyRuntime(dir, staged, false); err != nil {
			return fail(err)
		}
		cgo, err = attachExtensions(ctx, staged, *extensions, diag)
		if err != nil {
			return fail(err)
		}
		dir = staged
	} else if *pure {
		staged := filepath.Join(work, "runtime")
		if err := stagePureGo(dir, staged); err != nil {
			return fail(err)
		}
		dir = staged
	}
	if err := packApp(src, entry, filepath.Join(work, "app.zip"), *pure); err != nil {
		return fail(err)
	}
	main := strings.NewReplacer("APP_ENTRY", strconv.Quote("/"+entry), "APP_SERVER", strconv.FormatBool(server), "APP_DEFAULTS", fmt.Sprintf("%#v", defaults)).Replace(programSource)
	build := []string{"build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", dst}
	// Match flags.sh without requiring a shell on the build machine.
	prefix := runtimeModule + "/internal/internal/wasm2go"
	generated := filepath.Join(dir, "internal/internal/wasm2go")
	if _, err := os.Stat(generated); os.IsNotExist(err) {
		prefix = "github.com/syumai/rubywasm2go"
		list := exec.CommandContext(ctx, "go", "list", "-mod=readonly", "-f", "{{.Dir}}", prefix)
		list.Dir = dir
		list.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
		list.Stderr = diag
		path, err := list.Output()
		if err != nil {
			return fail(err)
		}
		generated = strings.TrimSpace(string(path))
	}
	chunks, err := filepath.Glob(filepath.Join(generated, "p*/p*_pure.go"))
	if err != nil {
		return fail(err)
	}
	vm := os.Getenv("GRUBY_VM_PACKAGE")
	if vm == "" {
		vm = "p13"
	}
	for _, chunk := range chunks {
		info, err := os.Stat(chunk)
		if err != nil {
			return fail(err)
		}
		pkg := filepath.Base(filepath.Dir(chunk))
		if info.Size() > 1200000 && pkg != vm {
			build = append(build, "-gcflags="+prefix+"/"+pkg+"=-N -l")
		}
	}
	for _, item := range []struct {
		name string
		data []byte
	}{{"main.go", []byte(main)}, {"serve.go", serverSource}, {"licenses.go", noticesSource}} {
		path := filepath.Join(work, item.name)
		source := strings.Replace(string(item.data), "package gruby", "package main", 1)
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			return fail(err)
		}
		build = append(build, path)
	}
	cmd := exec.CommandContext(ctx, "go", build...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED="+cgo, "GOWORK=off")
	cmd.Stdout = out
	cmd.Stderr = diag
	if err := cmd.Run(); err != nil {
		return fail(err)
	}
	fmt.Fprintln(out, "Built", *output)
	return 0
}

func packApp(src, entry, name string, pure bool) error {
	root, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer root.Close()
	st, err := fs.Stat(root.FS(), entry)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("invalid entry %q", entry)
	}
	files := applicationFS{root.FS()}
	if pure {
		if err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".so", ".bundle", ".dylib", ".dll":
				return fmt.Errorf("-purego cannot package shared library %q", path)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	file, err := os.Create(name)
	if err != nil {
		return err
	}
	w := zip.NewWriter(file)
	return errors.Join(w.AddFS(files), w.Close(), file.Close())
}

// Exclude SDK build artifacts from the guest, including custom -o directories.
type applicationFS struct{ fs.FS }

func (f applicationFS) ReadDir(dir string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(f.FS, dir)
	if err != nil {
		return nil, err
	}
	keep := entries[:0]
	for _, e := range entries {
		if e.IsDir() {
			if _, err := fs.Stat(f.FS, path.Join(dir, e.Name(), "gruby-extension.json")); err == nil {
				continue
			} else if !os.IsNotExist(err) {
				return nil, err
			}
		}
		keep = append(keep, e)
	}
	return keep, nil
}
