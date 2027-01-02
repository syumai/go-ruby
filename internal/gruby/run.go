// Package gruby implements the gruby command.
package gruby

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	ruby "github.com/syumai/go-ruby"
	"github.com/syumai/go-ruby/ext"
)

func Run(ctx context.Context, args []string, in *os.File, out, diagnostics io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "run":
			args = args[1:]
			if hasExtensions(args) {
				return runExtended(ctx, false, args, in, out, diagnostics)
			}
			if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
				return project(ctx, "run", args, "", in, out, diagnostics)
			}
			return evaluate(ctx, args, in, out, diagnostics)
		case "test":
			return testProject(ctx, args[1:], in, out, diagnostics)
		case "oci":
			return oci(ctx, args[1:], out, diagnostics)
		case "mod":
			if len(args) >= 2 && args[1] == "lock" {
				return resolve(ctx, args[2:], out, diagnostics)
			}
			if len(args) >= 2 && args[1] == "download" {
				return download(ctx, args[2:], out, diagnostics)
			}
			fmt.Fprintln(diagnostics, "Usage: gruby mod download [gems.txt] | gruby mod lock candidates.txt")
			return 2
		case "rack":
			if len(args) >= 2 && args[1] == "run" {
				if hasExtensions(args[2:]) {
					return runExtended(ctx, true, args[2:], in, out, diagnostics)
				}
				return serveFS(ctx, args[2:], out, diagnostics, nil, func(entry string, rails bool) (fs.FS, error) {
					return rackProject(ctx, entry, rails)
				})
			}
			if len(args) >= 2 && args[1] == "build" {
				return buildApp(ctx, true, args[2:], out, diagnostics)
			}
			fmt.Fprintln(diagnostics, "Usage: gruby rack run|build [-ext DIR ...] [options] [config.ru]")
			return 2
		case "build":
			return buildApp(ctx, false, args[1:], out, diagnostics)
		case "serve":
			return serve(ctx, args[1:], out, diagnostics)
		case "licenses":
			return licenses(args[1:], out, diagnostics)
		case "gem":
			if len(args) >= 2 && args[1] == "install" {
				return installGems(ctx, args[2:], out, diagnostics)
			}
			fmt.Fprintln(diagnostics, "Usage: gruby gem install [options] pins.txt")
			return 2
		case "ext":
			if len(args) == 3 && args[1] == "sdk" {
				if err := ext.WriteSDK(args[2]); err != nil {
					fmt.Fprintln(diagnostics, err)
					return 1
				}
				return 0
			}
			if len(args) >= 2 && args[1] == "build" {
				return buildExtensions(ctx, args[2:], out, diagnostics)
			}
			fmt.Fprintln(diagnostics, "Usage: gruby ext sdk DIR | ext build [options]")
			return 2
		case "help":
			args = []string{"-h"}
		case "version", "--version":
			args = []string{"-v"}
		}
	}
	return evaluate(ctx, args, in, out, diagnostics)
}

func evaluate(ctx context.Context, args []string, in *os.File, out, diagnostics io.Writer) int {
	return evaluateFS(ctx, nil, args, in, out, diagnostics)
}
func evaluateFS(ctx context.Context, tree fs.FS, args []string, in *os.File, out, diagnostics io.Writer) int {
	flags := flag.NewFlagSet("gruby", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	root := flags.String("root", "", "copy a directory into the guest filesystem")
	memory := flags.Uint64("max-memory", 0, "Wasm linear memory limit in bytes (0 uses 256 MiB, maximum set by linked reactor)")
	dataDir := flags.String("data-dir", "", "mount an existing writable host directory at /data")
	var paths []string
	flags.Func("I", "guest library path (repeatable)", func(path string) error { paths = append(paths, path); return nil })
	var expr []string
	flags.Func("e", "execute Ruby code (repeatable)", func(s string) error { expr = append(expr, s); return nil })
	repl := flags.Bool("i", false, "read interactive expressions from stdin")
	version := flags.Bool("v", false, "show the embedded Ruby version")
	flags.Usage = func() {
		fmt.Fprintln(diagnostics, "Usage: gruby [run] [-i] [-e code | script.rb | -] [args...]")
		fmt.Fprintln(diagnostics, "       gruby run -ext DIR [-ext DIR ...] script.rb [args...]")
		fmt.Fprintln(diagnostics, "       gruby build [-ext DIR ...] [-o executable] script.rb")
		fmt.Fprintln(diagnostics, "       gruby test [-isolate] [-ext DIR ...] [-c [-o executable]] [files or directories]")
		fmt.Fprintln(diagnostics, "       gruby oci [-runtime dir] [-o image.tar] [-tag name:tag] linux-binary")
		fmt.Fprintln(diagnostics, "       gruby rack run|build [-ext DIR ...] [options] [config.ru]")
		fmt.Fprintln(diagnostics, "       gruby mod download [gems.txt] | gruby mod lock [-update names] candidates.txt")
		fmt.Fprintln(diagnostics, "       gruby gem install [-gem-home] [-dir vendor] pins.txt")
		fmt.Fprintln(diagnostics, "       gruby [rack] build [-ext DIR ...] -root app -o executable [entry]")
		fmt.Fprintln(diagnostics, "       gruby serve [-root directory] [-addr host:port] [-I path] [-env NAME=value] [config.ru]")
		fmt.Fprintln(diagnostics, "       gruby licenses [-strict] [-binary executable] [-root app] [-modcache directory]")
		fmt.Fprintln(diagnostics, "       gruby ext sdk DIR | ext build [-I DIR] [-o DIR] file.c [library.a ...]")
		fmt.Fprintln(diagnostics, "       gruby ext build [-prelink] [-o DIR] name@version | file.gem ...")
		fmt.Fprintln(diagnostics, "       gruby ext build [-prelink] -o DIR -lock Gemfile.lock [-pins FILE | -resolve]")
		fmt.Fprintln(diagnostics, "       gruby ext build [-sdk ../ruby-wasm] [-lock Gemfile.lock -output DIR [-plan [-resolve]] [-pins FILE] [-wasm-only]]")
		fmt.Fprintln(diagnostics, "Native extensions require trusted code. GRUBYNATIVE=link (default) or load. Only extensions run natively.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	args = flags.Args()
	filename := "-e"
	code := strings.Join(expr, "\n")
	info, _ := in.Stat()
	terminal := info != nil && info.Mode()&os.ModeCharDevice != 0
	fail := func(err error) int { fmt.Fprintln(diagnostics, err); return 1 }
	if *version {
		code = "puts RUBY_DESCRIPTION"
	} else if len(expr) == 0 && !*repl {
		if len(args) == 0 && terminal {
			*repl = true
		} else {
			filename = "-"
			if len(args) > 0 {
				filename, args = args[0], args[1:]
			}
			var data []byte
			var err error
			if filename == "-" {
				data, err = io.ReadAll(in)
			} else {
				data, err = os.ReadFile(filename)
			}
			if err != nil {
				return fail(err)
			}
			code = string(data)
		}
	}
	cfg := ruby.Config{FS: tree, MaxMemoryBytes: *memory, DataDir: *dataDir, Args: args, LoadPaths: paths}
	if *root != "" {
		dir, err := os.OpenRoot(*root)
		if err != nil {
			return fail(err)
		}
		defer dir.Close()
		cfg.FS = dir.FS()
	}
	if !*repl {
		cfg.Stdin = in
	}
	s, err := ruby.NewSession(ctx, cfg)
	if err != nil {
		return fail(err)
	}
	printResult := func(r ruby.Result) {
		fmt.Fprint(out, r.Stdout)
		fmt.Fprint(diagnostics, r.Stderr)
		if r.Exception != "" {
			fmt.Fprintln(diagnostics, strings.TrimRight(r.Exception, "\n"))
		}
	}
	status := 0
	if code != "" {
		r, err := s.Exec(ctx, code, filename)
		printResult(r)
		if err != nil {
			status = fail(err)
		} else {
			status = r.Status
		}
		if r.Exited || status != 0 {
			*repl = false
		}
	}
	if *repl {
		lines := bufio.NewScanner(in)
		lines.Buffer(nil, 16<<20)
		var pending string
		for {
			if terminal {
				if pending == "" {
					fmt.Fprint(out, "gruby> ")
				} else {
					fmt.Fprint(out, "....> ")
				}
			}
			if !lines.Scan() {
				break
			}
			line := lines.Text()
			if pending == "" && (line == ":q" || line == ":quit") {
				break
			}
			pending += line + "\n"
			r, err := s.EvalFile(ctx, pending, "(gruby)")
			if err != nil {
				status = fail(err)
				break
			}
			if strings.Contains(r.Exception, "SyntaxError") && (strings.Contains(r.Exception, "unexpected end-of-input") || strings.Contains(r.Exception, "unterminated string")) {
				continue
			}
			pending = ""
			printResult(r)
			if r.Exited {
				status = r.Status
				break
			}
			if r.Exception == "" {
				fmt.Fprintln(out, "=>", r.Value)
			}
		}
		if err := lines.Err(); err != nil {
			status = fail(err)
		}
		if pending != "" && status == 0 {
			status = fail(fmt.Errorf("incomplete Ruby expression"))
		}
	}
	end, err := s.Close(ctx)
	printResult(end)
	if err != nil {
		return fail(err)
	}
	if end.Status != 0 {
		return end.Status
	}
	return status
}
