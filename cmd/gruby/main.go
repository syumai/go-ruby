// Command gruby runs Ruby scripts or a persistent, line-oriented REPL.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	ruby "github.com/syumai/go-ruby"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	status := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	cancel()
	os.Exit(status)
}

func run(ctx context.Context, args []string, in *os.File, out, diagnostics io.Writer) int {
	if len(args) > 1 && args[0] == "gem" && args[1] == "install" {
		return installGems(ctx, args[2:], out, diagnostics)
	}
	if len(args) > 1 && args[0] == "rack" && args[1] == "build" {
		return buildApp(ctx, true, args[2:], out, diagnostics)
	}
	if len(args) > 0 && args[0] == "build" {
		return buildApp(ctx, false, args[1:], out, diagnostics)
	}
	if len(args) > 0 && args[0] == "serve" {
		return serve(ctx, args[1:], out, diagnostics)
	}
	if len(args) > 0 && args[0] == "licenses" {
		return licenses(args[1:], out, diagnostics)
	}
	if len(args) >= 2 && args[0] == "ext" && args[1] == "build" {
		return buildExtensions(ctx, args[2:], out, diagnostics)
	}
	flags := flag.NewFlagSet("gruby", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	root := flags.String("root", "", "copy a directory into the guest filesystem")
	dataDir := flags.String("data-dir", "", "mount an existing writable host directory at /data")
	var paths []string
	flags.Func("I", "guest library path (repeatable)", func(path string) error { paths = append(paths, path); return nil })
	var expr []string
	flags.Func("e", "execute Ruby code (repeatable)", func(s string) error { expr = append(expr, s); return nil })
	repl := flags.Bool("i", false, "read interactive expressions from stdin")
	version := flags.Bool("v", false, "show the embedded Ruby version")
	flags.Usage = func() {
		fmt.Fprintln(diagnostics, "Usage: gruby [-i] [-e code | script.rb | -] [args...]")
		fmt.Fprintln(diagnostics, "       gruby gem install [-dir vendor] pins.txt")
		fmt.Fprintln(diagnostics, "       gruby [rack] build -root app -o executable [entry]")
		fmt.Fprintln(diagnostics, "       gruby serve [-root directory] [-addr host:port] [-I path] [-env NAME=value] [config.ru]")
		fmt.Fprintln(diagnostics, "       gruby licenses [-strict] [-binary executable] [-root app] [-modcache directory]")
		fmt.Fprintln(diagnostics, "       gruby ext build [-sdk ../ruby-wasm] [-lock Gemfile.lock -output DIR [-plan [-resolve]] [-pins FILE] [-wasm-only]]")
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
	cfg := ruby.Config{DataDir: *dataDir, Args: args, LoadPaths: paths}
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
