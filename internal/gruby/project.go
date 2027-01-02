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

func testProject(ctx context.Context, args []string, in *os.File, out, diag io.Writer) int {
	f := flag.NewFlagSet("gruby test", flag.ContinueOnError)
	f.SetOutput(diag)
	extensions := extensionFlags(f)
	isolated := f.Bool("isolate", false, "run each test file in a fresh interpreter")
	compile := f.Bool("c", false, "build a standalone test executable")
	output := f.String("o", "ruby.test", "test executable (requires -c)")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if !*compile {
		if hasOutput(f) {
			fmt.Fprintln(diag, "-o requires -c")
			return 2
		}
		*output = ""
	} else if *output == "" {
		fmt.Fprintln(diag, "empty output")
		return 2
	}
	mode := "test"
	if *isolated {
		mode = "isolated-test"
	}
	if len(*extensions) > 0 && !*compile {
		return temporaryApp(ctx, nil, in, out, diag, func(exe string) int {
			return project(ctx, mode, f.Args(), exe, in, io.Discard, diag, *extensions...)
		})
	}
	return project(ctx, mode, f.Args(), *output, in, out, diag, *extensions...)
}

// Stage only project inputs. Never package the entire working directory by
// default: it can contain credentials, VCS data and previous build outputs.
func project(ctx context.Context, mode string, args []string, output string, in *os.File, out, diag io.Writer, extensions ...string) int {
	fail := func(err error) int { fmt.Fprintln(diag, err); return 1 }
	base := "."
	isolated := mode == "isolated-test"
	testing := mode == "test" || isolated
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
	root := snapshot{}
	files, err := stage(src.FS(), root, testing, args)
	if err != nil {
		return fail(err)
	}
	if err := root.dependencies(ctx, base); err != nil {
		return fail(err)
	}
	var boot strings.Builder
	boot.WriteString(projectSetup(testing))
	if _, ok := root[".gruby-bundle.rb"]; ok {
		boot.WriteString("require '/.gruby-bundle.rb'\n")
	}
	if testing {
		boot.WriteString("ENV['MT_CPU'] = '0'\n")
	}
	var tests []string
	if isolated {
		tests = files
	} else {
		for _, file := range files {
			fmt.Fprintf(&boot, "$0 = ['%x'].pack('H*').force_encoding('UTF-8')\nload $0\n", "/"+file)
		}
	}
	const entry = ".gruby.rb"
	if err := root.add(entry, []byte(boot.String())); err != nil {
		return fail(err)
	}
	tree, err := root.filesystem()
	if err != nil {
		return fail(err)
	}
	if output != "" {
		opts := []string{"-o", output}
		for _, path := range extensions {
			opts = append(opts, "-ext", path)
		}
		return buildProgram(ctx, tree, false, append(opts, entry), out, diag, tests)
	}
	if isolated {
		status := 0
		for _, file := range tests {
			if ctx.Err() != nil {
				return 1
			}
			fmt.Fprintln(diag, "==>", file)
			script := boot.String() + fmt.Sprintf("$0 = ['%x'].pack('H*').force_encoding('UTF-8')\nload $0\n", "/"+file)
			if code := evaluateFS(ctx, tree, []string{"-e", script, "--"}, in, out, diag); code != 0 && status == 0 {
				status = code
			}
		}
		return status
	}
	opts := []string{"-e", boot.String(), "--"}
	if !testing {
		opts = append(opts, args[1:]...)
	}
	return evaluateFS(ctx, tree, opts, in, out, diag)
}

func stage(src fs.FS, root snapshot, testing bool, args []string) ([]string, error) {
	copyFile := func(name string) error {
		if !fs.ValidPath(name) || name == ".gruby.rb" {
			return fmt.Errorf("invalid project file %q", name)
		}
		b, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		return root.add(name, b)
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
		if err := fs.WalkDir(src, dir, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("invalid project input %s", name)
			}
			return copyFile(name)
		}); err != nil {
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
			if _, copied := root[name]; !copied {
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

func rackProject(ctx context.Context, entry string, rails bool) (fs.FS, error) {
	base := filepath.Dir(entry)
	src, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	s := snapshot{}
	if _, err := stage(src.FS(), s, false, []string{entry}); err != nil {
		return nil, err
	}
	if rails {
		if err := stageRails(src.FS(), s); err != nil {
			return nil, err
		}
	}
	if !rails && filepath.Base(entry) != "app.rb" {
		if app, e := src.ReadFile("app.rb"); e == nil {
			s["app.rb"] = app
		} else if !os.IsNotExist(e) {
			return nil, e
		}
	}
	if err := s.dependencies(ctx, base); err != nil {
		return nil, err
	}
	if rails && s[".gruby-bundle.rb"] != nil {
		if err := s.railsBundle(ctx); err != nil {
			return nil, err
		}
	}
	return s.filesystem()
}
