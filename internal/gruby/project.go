package gruby

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func hasOutput(f *flag.FlagSet) bool {
	set := false
	f.Visit(func(opt *flag.Flag) {
		if opt.Name == "o" {
			set = true
		}
	})
	return set
}

func download(ctx context.Context, args []string, out, diag io.Writer) int {
	if len(args) > 1 {
		fmt.Fprintln(diag, "Usage: gruby mod download [gems.txt]")
		return 2
	}
	pins := "gems.txt"
	if len(args) == 1 {
		pins = args[0]
	}
	tmp, err := os.MkdirTemp("", "gruby-download-*")
	if err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	defer os.RemoveAll(tmp)
	status := installGems(ctx, []string{"-dir", filepath.Join(tmp, "vendor"), pins}, io.Discard, diag)
	if status == 0 {
		fmt.Fprintln(out, "Verified and cached", pins)
	}
	return status
}

func testProject(ctx context.Context, args []string, in *os.File, out, diag io.Writer) int {
	f := flag.NewFlagSet("gruby test", flag.ContinueOnError)
	f.SetOutput(diag)
	extensions := extensionFlags(f)
	pure := f.Bool("purego", false, "use the portable extension profile with -c")
	compile := f.Bool("c", false, "build a standalone test executable")
	output := f.String("o", "ruby.test", "test executable (requires -c)")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if !*compile {
		if hasOutput(f) || *pure {
			fmt.Fprintln(diag, "-o and -purego require -c")
			return 2
		}
		*output = ""
	} else if *output == "" {
		fmt.Fprintln(diag, "empty output")
		return 2
	}
	if len(*extensions) > 0 && !*compile {
		return temporaryApp(ctx, nil, in, out, diag, func(exe string) int {
			return project(ctx, "test", false, f.Args(), exe, in, io.Discard, diag, *extensions...)
		})
	}
	return project(ctx, "test", *pure, f.Args(), *output, in, out, diag, *extensions...)
}

// Stage only project inputs. Never package the entire working directory by
// default: it can contain credentials, VCS data and previous build outputs.
func project(ctx context.Context, mode string, pure bool, args []string, output string, in *os.File, out, diag io.Writer, extensions ...string) int {
	fail := func(err error) int { fmt.Fprintln(diag, err); return 1 }
	base := "."
	testing := mode == "test"
	if !testing {
		base = filepath.Dir(args[0])
		if output != "" {
			src, err := os.Stat(args[0])
			if err != nil {
				return fail(err)
			}
			if dst, err := os.Stat(output); err == nil && os.SameFile(src, dst) {
				return fail(fmt.Errorf("output would overwrite script"))
			}
		}
	}
	src, err := os.OpenRoot(base)
	if err != nil {
		return fail(err)
	}
	defer src.Close()
	root, err := os.MkdirTemp("", "gruby-project-*")
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(root)
	files, err := stage(src.FS(), root, testing, args)
	if err != nil {
		return fail(err)
	}
	if err := installProject(ctx, base, root, diag); err != nil {
		return fail(err)
	}
	var boot strings.Builder
	boot.WriteString("$LOAD_PATH.unshift('/lib', '/test', *Dir['/vendor/*/lib'], *Dir['/vendor/concurrent-ruby-*/lib/concurrent-ruby'])\n")
	if testing {
		boot.WriteString("ENV['MT_CPU'] = '0'\n")
	}
	for _, file := range files {
		fmt.Fprintf(&boot, "$0 = ['%x'].pack('H*').force_encoding('UTF-8')\nload $0\n", "/"+file)
	}
	const entry = ".gruby.rb"
	if err := os.WriteFile(filepath.Join(root, entry), []byte(boot.String()), 0600); err != nil {
		return fail(err)
	}
	if output != "" {
		opts := []string{fmt.Sprintf("-purego=%t", pure), "-root", root, "-o", output}
		for _, path := range extensions {
			opts = append(opts, "-ext", path)
		}
		return buildApp(ctx, false, append(opts, entry), out, diag)
	}
	opts := []string{"-root", root, "-e", boot.String(), "--"}
	if !testing {
		opts = append(opts, args[1:]...)
	}
	return evaluate(ctx, opts, in, out, diag)
}

func stage(src fs.FS, root string, testing bool, args []string) ([]string, error) {
	copyFile := func(name string) error {
		if !fs.ValidPath(name) || name == ".gruby.rb" {
			return fmt.Errorf("invalid project file %q", name)
		}
		b, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		dest := filepath.Join(root, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return os.WriteFile(dest, b, 0600)
	}
	for _, name := range []string{"LICENSE", "LICENSE.txt", "LICENSE.md", "NOTICE", "COPYING"} {
		if _, err := fs.Stat(src, name); os.IsNotExist(err) {
			continue
		}
		if err := copyFile(name); err != nil {
			return nil, err
		}
	}
	for _, dir := range []string{"lib", "test"} {
		if dir == "test" && !testing {
			continue
		}
		if _, err := fs.Stat(src, dir); os.IsNotExist(err) {
			continue
		}
		tree, err := fs.Sub(src, dir)
		if err != nil {
			return nil, err
		}
		if err = os.CopyFS(filepath.Join(root, dir), tree); err != nil {
			return nil, err
		}
	}
	if !testing {
		name := filepath.Base(args[0])
		return []string{name}, copyFile(name)
	}
	if len(args) == 0 {
		args = []string{"test"}
	}
	var files []string
	seen := map[string]bool{}
	for _, arg := range args {
		start := filepath.ToSlash(filepath.Clean(arg))
		if !fs.ValidPath(start) {
			return nil, fmt.Errorf("test path must be project-relative: %s", arg)
		}
		err := fs.WalkDir(src, start, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if name != start && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor") {
					return fs.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() || seen[name] || name != start && !strings.HasSuffix(name, "_test.rb") {
				return nil
			}
			if !strings.HasPrefix(name, "test/") {
				if err := copyFile(name); err != nil {
					return err
				}
			}
			files = append(files, name)
			seen[name] = true
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no tests found")
	}
	return files, nil
}

func installProject(ctx context.Context, base, root string, diag io.Writer) error {
	pins := filepath.Join(base, "gems.txt")
	if _, err := os.Stat(pins); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	if installGems(ctx, []string{"-dir", filepath.Join(root, "vendor"), pins}, io.Discard, diag) != 0 {
		return fmt.Errorf("cannot install %s", pins)
	}
	return nil
}

func rackProject(ctx context.Context, entry string, diag io.Writer) (string, error) {
	base := filepath.Dir(entry)
	src, err := os.OpenRoot(base)
	if err != nil {
		return "", err
	}
	defer src.Close()
	dir, err := os.MkdirTemp("", "gruby-rack-*")
	if err != nil {
		return "", err
	}
	if _, err = stage(src.FS(), dir, false, []string{entry}); err == nil && filepath.Base(entry) != "app.rb" {
		if app, e := src.ReadFile("app.rb"); e == nil {
			err = os.WriteFile(filepath.Join(dir, "app.rb"), app, 0600)
		} else if !os.IsNotExist(e) {
			err = e
		}
	}
	if err == nil {
		err = installProject(ctx, base, dir, diag)
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}
