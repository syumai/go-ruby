package gruby

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
)

// ext build operates on a trusted ruby-wasm build tree. Each locked gem
// executes its own extconf.rb on the host against the target CRuby SDK.
func buildExtensions(ctx context.Context, args []string, out, diagnostics io.Writer) int {
	fs := flag.NewFlagSet("gruby ext build", flag.ContinueOnError)
	fs.SetOutput(diagnostics)
	sdk := fs.String("sdk", "../ruby-wasm", "prepared ruby-wasm checkout containing extensions.lock")
	lock := fs.String("lock", "", "trusted application Gemfile.lock")
	output := fs.String("output", "", "isolated build directory for -lock")
	plan := fs.Bool("plan", false, "write extensions.lock without executing gem build scripts")
	resolve := fs.Bool("resolve", false, "look up missing source hashes on RubyGems with -plan")
	pins := fs.String("pins", "", "reviewed extensions.lock for missing source hashes")
	wasmOnly := fs.Bool("wasm-only", false, "skip Go source generation")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 || (*lock == "") != (*output == "") ||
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
