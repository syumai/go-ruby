package internal

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/syumai/rubywasm2go/base"
)

type childFilesKey struct{}

type childFiles struct {
	dir string
	mem *base.MemFS
}

// Only capture the child VM's private in-memory working directory. The
// parent compares this with the snapshot taken at spawn, after at_exit.
func (r *Reactor) captureChildFiles(ctx context.Context) {
	if c, ok := ctx.Value(childFilesKey{}).(*childFiles); ok && c.dir != "" {
		c.mem, _ = r.files.(*guestFS).memoryFor(c.dir)
	}
}

type childFile struct {
	Name []byte
	Data []byte // nil denotes a directory
}

func (c childFiles) read() ([]childFile, error) {
	if c.mem == nil || !strings.HasPrefix(c.dir, "/tmp/") || !fs.ValidPath(c.dir[1:]) {
		return nil, os.ErrInvalid
	}
	dir := c.dir[1:]
	for p := dir; p != "."; p = path.Dir(p) {
		info, err := c.mem.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err != nil || !info.IsDir() {
			return nil, os.ErrInvalid
		}
	}
	root, err := c.mem.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var files []childFile
	queue := []string{"."}
	remaining, budget := 512, 512<<10
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		d, err := root.OpenFile(parent, os.O_RDONLY, 0)
		if err != nil {
			return nil, err
		}
		entries, err := d.ReadDir(remaining + 1)
		d.Close()
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		remaining -= len(entries)
		if remaining < 0 {
			return nil, errors.New("too many child files")
		}
		for _, entry := range entries {
			name := path.Join(parent, entry.Name())
			item := childFile{Name: []byte(name)}
			budget -= len(name)
			switch {
			case entry.IsDir():
				queue = append(queue, name)
			case entry.Type().IsRegular():
				f, err := root.OpenFile(name, os.O_RDONLY, 0)
				if err != nil {
					return nil, err
				}
				item.Data, err = io.ReadAll(io.LimitReader(f, (256<<10)+1))
				f.Close()
				if err != nil {
					return nil, err
				}
				if len(item.Data) > 256<<10 {
					return nil, errors.New("child file too large")
				}
				budget -= len(item.Data)
			default:
				continue
			}
			if budget < 0 {
				return nil, errors.New("child snapshot too large")
			}
			files = append(files, item)
		}
	}
	return files, nil
}
