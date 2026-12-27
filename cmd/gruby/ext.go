package main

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
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	dir, err := filepath.Abs(*sdk)
	if err == nil {
		cmd := exec.CommandContext(ctx, "python3", "build_gems.py")
		cmd.Dir = dir
		cmd.Stdout = out
		cmd.Stderr = diagnostics
		err = cmd.Run()
	}
	if err != nil {
		fmt.Fprintln(diagnostics, "gruby ext build:", err)
		return 1
	}
	fmt.Fprintln(out, "Built static extensions in", dir)
	fmt.Fprintln(out, "Run make relink in ruby-wasm, then make generate gruby in go-ruby.")
	return 0
}
