package internal

import (
	"context"
	"io"
	"os"
	"syscall"

	"github.com/syumai/rubywasm2go/base"
)

type exchangeKey struct{}
type exchange struct {
	in  []byte
	out io.Writer
}

// WithExchange lends the interpreter binary data for one synchronous Eval.
func WithExchange(ctx context.Context, in []byte, out io.Writer) context.Context {
	return context.WithValue(ctx, exchangeKey{}, &exchange{in, out})
}

type outputFile struct {
	base.File
	x *exchange
}

func (o *outputFile) Write(b []byte) (int, error) {
	if o.x.out == nil {
		return 0, os.ErrClosed
	}
	n, err := o.x.out.Write(b)
	// Broken pipe triggers WASI SIGPIPE and bypasses Ruby ensure blocks.
	// Report a file I/O failure so the application can close its body.
	if err != nil {
		return 0, syscall.EIO
	}
	return n, nil
}

func (f *guestFS) exchangeFile(name string, flags int) (base.File, error) {
	if f.x == nil {
		return nil, os.ErrNotExist
	}
	if name == ".rack-in" {
		if flags&(os.O_WRONLY|os.O_RDWR|os.O_TRUNC) != 0 {
			return nil, os.ErrPermission
		}
		if err := f.transport.ShareFile(name, f.x.in, 0400); err != nil {
			return nil, err
		}
		file, err := f.transport.OpenFile(name, os.O_RDONLY, 0)
		f.transport.Unlink(name)
		return file, err
	}
	if flags&os.O_WRONLY == 0 {
		return nil, os.ErrPermission
	}
	file, err := f.transport.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return nil, err
	}
	f.transport.Unlink(name)
	return &outputFile{file, f.x}, nil
}
