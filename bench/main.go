// Persistent worker for the cross-runtime comparison.
package main

import (
	"bufio"
	"context"
	"fmt"
	ruby "github.com/syumai/go-ruby"
	"os"
)

func main() {
	ctx := context.Background()
	s, err := ruby.NewSession(ctx, ruby.Config{})
	if err != nil {
		panic(err)
	}
	defer s.Close(ctx)
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		r, err := s.Eval(ctx, in.Text())
		if err != nil || r.Exception != "" || r.Exited || r.Stdout != "" || r.Stderr != "" {
			panic(fmt.Sprint(r, err))
		}
		fmt.Println(r.Value)
	}
	if err := in.Err(); err != nil {
		panic(err)
	}
}
