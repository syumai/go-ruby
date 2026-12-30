package gruby

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
)

// C sources and gems use the bundled SDK. Only -prelink and custom
// interpreter builds require a ruby-wasm checkout.
func buildExtensions(ctx context.Context, args []string, out, diagnostics io.Writer) int {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(diagnostics, "Use trusted sources only. GRUBYNATIVE=link (default) or load selects native code at app build time.")
		fmt.Fprintln(diagnostics, "GRUBY_RUBY selects the build Ruby for extconf.rb. Applications keep the Wasm interpreter.")
		fmt.Fprintln(diagnostics, "gruby ext build [-sdk DIR] [-prelink] [-o DIR] name@version | file.gem ...")
		fmt.Fprintln(diagnostics, "gruby ext build [-sdk DIR] [-prelink] -o DIR -lock Gemfile.lock [-pins FILE | -resolve] [gem-name ...]")
		fmt.Fprintln(diagnostics, "gruby ext build [-I DIR] [-o DIR] file.c [library.a ...]")
	}
	fs := flag.NewFlagSet("gruby ext build", flag.ContinueOnError)
	fs.SetOutput(diagnostics)
	var include []string
	fs.Func("I", "additional header directory (repeatable)", func(s string) error {
		dir, err := filepath.Abs(s)
		if err != nil {
			return err
		}
		include = append(include, dir)
		return nil
	})
	dest := fs.String("o", "", "new directory for the extension package")
	sdk := fs.String("sdk", gemSDK(), "prepared ruby-wasm checkout containing extensions.lock")
	lock := fs.String("lock", "", "trusted application Gemfile.lock")
	output := fs.String("output", "", "isolated build directory for -lock")
	prelink := fs.Bool("prelink", false, "include the generated CRuby reactor with a gem package")
	plan := fs.Bool("plan", false, "write extensions.lock without executing gem build scripts")
	resolve := fs.Bool("resolve", false, "look up missing source hashes on RubyGems with -plan or -o")
	pins := fs.String("pins", "", "reviewed extensions.lock for missing source hashes")
	wasmOnly := fs.Bool("wasm-only", false, "skip Go source generation")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if (*lock != "" && *dest != "") || (fs.NArg() > 0 && !strings.HasSuffix(fs.Arg(0), ".c")) {
		if *plan || *wasmOnly || *output != "" || len(include) > 0 || (*lock != "" && fs.NArg() > 0 && (*prelink || *dest == "")) || (*lock == "" && (*resolve || *pins != "")) {
			fs.Usage()
			return 2
		}
		opts := gemBuildOptions{sdk: *sdk, lock: *lock, pins: *pins, resolve: *resolve, prelink: *prelink}
		if err := opts.build(ctx, *dest, fs.Args(), diagnostics); err != nil {
			fmt.Fprintln(diagnostics, err)
			return 1
		}
		return 0
	}
	if *prelink {
		fs.Usage()
		return 2
	}
	if fs.NArg() > 0 || *dest != "" || len(include) > 0 {
		legacy := false
		fs.Visit(func(v *flag.Flag) {
			if v.Name != "o" && v.Name != "I" {
				legacy = true
			}
		})
		if legacy || fs.NArg() == 0 {
			fs.Usage()
			return 2
		}
		if err := buildPackage(ctx, fs.Args(), *dest, include); err != nil {
			fmt.Fprintln(diagnostics, err)
			return 1
		}
		return 0
	}
	if (*lock == "") != (*output == "") ||
		(*lock == "" && (*plan || *resolve || *pins != "" || *wasmOnly)) ||
		(*resolve && !*plan) || (*wasmOnly && *plan) {
		fs.Usage()
		return 2
	}
	dir, err := filepath.Abs(*sdk)
	if err == nil {
		args := []string{"build_gems.py"}
		if *lock != "" {
			src, e := filepath.Abs(*lock)
			if e != nil {
				fmt.Fprintln(diagnostics, e)
				return 1
			}
			dst, e := filepath.Abs(*output)
			if e != nil {
				fmt.Fprintln(diagnostics, e)
				return 1
			}
			args = []string{"bundle.py", src, dst}
			if *plan {
				args = append(args, "--plan")
			}
			if *resolve {
				args = append(args, "--resolve")
			}
			if *wasmOnly {
				args = append(args, "--wasm-only")
			}
			if *pins != "" {
				path, err := filepath.Abs(*pins)
				if err != nil {
					fmt.Fprintln(diagnostics, err)
					return 1
				}
				args = append(args, "--pins", path)
			}
		}
		cmd := exec.CommandContext(ctx, "python3", args...)
		cmd.Dir = dir
		cmd.Stdout = out
		cmd.Stderr = diagnostics
		err = cmd.Run()
	}
	if err != nil {
		fmt.Fprintln(diagnostics, "gruby ext build:", err)
		return 1
	}
	if *plan {
		return 0
	}
	if *wasmOnly {
		fmt.Fprintln(out, "Generated locked reactor in", filepath.Join(*output, "current"))
		return 0
	}
	if *lock != "" {
		fmt.Fprintln(out, "Generated locked reactor and Go sources in", filepath.Join(*output, "current"))
		return 0
	}
	fmt.Fprintln(out, "Built static extensions in", dir)
	fmt.Fprintln(out, "Run make relink in ruby-wasm, then make generate gruby in go-ruby.")
	return 0
}
