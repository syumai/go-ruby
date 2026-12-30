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

//go:embed smtp.go
var smtpSource []byte

//go:embed jobs.go
var jobsSource []byte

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

type listInputs struct{}

func buildApp(ctx context.Context, server bool, args []string, out, diag io.Writer) int {
	return buildFS(ctx, nil, server, args, out, diag)
}
func buildFS(ctx context.Context, tree fs.FS, server bool, args []string, out, diag io.Writer) int {
	return buildProgram(ctx, tree, server, args, out, diag, nil)
}

func buildProgram(ctx context.Context, tree fs.FS, server bool, args []string, out, diag io.Writer, tests []string) int {
	f := flag.NewFlagSet("gruby build", flag.ContinueOnError)
	f.SetOutput(diag)
	extensions := extensionFlags(f)
	list := f.Bool("list", false, "print guest file sizes and paths without building")
	root := f.String("root", "", "directory to embed in full")
	output := f.String("o", "app", "output executable, outside the guest root")
	var defaults []string
	var rails bool
	if server {
		f.BoolVar(&rails, "rails", false, "include Rails application, config, schema and public assets")
		for _, name := range rackLimits {
			f.Func(name, "default Rack worker setting", func(value string) error {
				n, err := strconv.Atoi(value)
				if err != nil || n < 0 || name == "workers" && n == 0 || name == "max-memory" && n > 256<<20 || name == "snapshot" && n > 2 || (name == "prewarm" || name == "stream" || name == "cable") && n > 1 || name == "shutdown-timeout" && n > 86400 || name == "jobs" && n > 60000 {
					return fmt.Errorf("invalid %s", name)
				}
				defaults = append(defaults, "-"+name, value)
				return nil
			})
		}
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
	if *list {
		ctx = context.WithValue(ctx, listInputs{}, true)
	}
	if tree == nil && *root == "" && !server && f.NArg() == 1 {
		if !hasOutput(f) {
			*output = strings.TrimSuffix(filepath.Base(f.Arg(0)), ".rb")
		}
		if *output == "" {
			fmt.Fprintln(diag, "empty output")
			return 2
		}
		return project(ctx, "build", f.Args(), *output, nil, out, diag, *extensions...)
	}
	if (tree == nil && *root == "" && !server) || f.NArg() > 1 {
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
	if rails && *root != "" {
		return fail(errors.New("-rails and -root are mutually exclusive"))
	}
	if server && *root == "" {
		file := f.Arg(0)
		if file == "" {
			file = "config.ru"
		}
		dir, err := rackProject(ctx, file, rails)
		if err != nil {
			return fail(err)
		}
		tree, entry = dir, filepath.Base(file)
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
	if tree == nil {
		src, err := filepath.Abs(*root)
		if err != nil {
			return fail(err)
		}
		if rel, err := filepath.Rel(src, dst); !*list && err == nil && filepath.IsLocal(rel) {
			return fail(errors.New("output must be outside -root"))
		}
		r, err := os.OpenRoot(src)
		if err != nil {
			return fail(err)
		}
		defer r.Close()
		tree = r.FS()
	}
	if ctx.Value(listInputs{}) == true {
		if _, err := fs.Stat(tree, entry); err != nil {
			return fail(err)
		}
		err := fs.WalkDir(applicationFS{tree}, ".", func(n string, d fs.DirEntry, e error) error {
			if e != nil || d.IsDir() {
				return e
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("invalid input %q", n)
			}
			base := strings.ToLower(d.Name())
			if strings.HasPrefix(base, ".env") || strings.HasPrefix(n, ".git/") || strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") || base == "master.key" || info.Mode()&0111 != 0 || info.Size() > 32<<20 {
				fmt.Fprintf(diag, "review before packaging %q\n", n)
			}
			_, e = fmt.Fprintf(out, "%d\t%q\n", info.Size(), n)
			return e
		})
		if err != nil {
			return fail(err)
		}
		return 0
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
		if err := copyRuntime(dir, staged); err != nil {
			return fail(err)
		}
		cgo, err = attachExtensions(ctx, staged, *extensions, diag)
		if err != nil {
			return fail(err)
		}
		dir = staged
	}
	if err := packFS(tree, entry, filepath.Join(work, "app.zip")); err != nil {
		return fail(err)
	}
	main := strings.NewReplacer("APP_TESTS", fmt.Sprintf("%#v", tests), "APP_ENTRY", strconv.Quote("/"+entry), "APP_SERVER", strconv.FormatBool(server), "APP_DEFAULTS", fmt.Sprintf("%#v", defaults)).Replace(programSource)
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
		// The first chunks contain large parser switches. SSA optimization
		// of the two generated yy_symbol_value_print copies takes minutes.
		if (info.Size() > 1200000 || pkg == "p7" || pkg == "p8") && pkg != vm {
			build = append(build, "-gcflags="+prefix+"/"+pkg+"=-N -l")
		}
	}
	for _, item := range []struct {
		name string
		data []byte
	}{{"main.go", []byte(main)}, {"serve.go", serverSource}, {"jobs.go", jobsSource}, {"smtp.go", smtpSource}, {"licenses.go", noticesSource}} {
		path := filepath.Join(work, item.name)
		source := strings.Replace(string(item.data), "package gruby", "package main", 1)
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			return fail(err)
		}
		build = append(build, path)
	}
	cache := runnerPath(ctx, work, cgo)
	if cache != "" && copyRunner(cache, dst) {
		return 0
	}
	cmd := exec.CommandContext(ctx, "go", build...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED="+cgo, "GOWORK=off")
	cmd.Stdout = out
	cmd.Stderr = diag
	if err := cmd.Run(); err != nil {
		return fail(err)
	}
	if cache != "" {
		copyRunner(dst, cache)
	}
	fmt.Fprintln(out, "Built", *output)
	return 0
}

func packApp(src, entry, name string) error {
	root, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer root.Close()
	return packFS(root.FS(), entry, name)
}
func packFS(tree fs.FS, entry, name string) error {
	st, err := fs.Stat(tree, entry)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("invalid entry %q", entry)
	}
	files := applicationFS{tree}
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
