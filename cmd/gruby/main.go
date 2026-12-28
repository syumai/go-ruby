// Command gruby runs, tests and builds Ruby programs and Rack applications.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/syumai/go-ruby/internal/gruby"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	status := gruby.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(status)
}
