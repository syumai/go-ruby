package internal

import (
	"archive/zip"
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/syumai/go-ruby/internal/internal/wasm2go/base"
)

//go:embed stdlib.zip
var archive []byte

//go:embed compat
var compat embed.FS

var library = sync.OnceValues(func() (map[string][]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	libs := map[string][]byte{}
	for _, f := range z.File {
		data, err := fs.ReadFile(z, f.Name)
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(f.Name, "specifications/") {
			libs["usr/local/lib/ruby/gems/4.1.0/"+f.Name] = data
		} else {
			name := f.Name
			if name == "sqlite3/resultset.rb" {
				// The compatibility wrapper delegates to the original gem.
				name = "sqlite3/native_resultset.rb"
			}
			libs["usr/local/lib/ruby/4.1.0/"+name] = data
		}
	}
	err = fs.WalkDir(compat, "compat", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := compat.ReadFile(name)
		if err != nil {
			return err
		}
		path := "usr/local/lib/ruby/4.1.0/" + name[len("compat/"):]
		if name == "compat/bcrypt.rb" && libs[path] != nil {
			return nil // The locked build supplies the gem and bcrypt_ext.
		}
		libs[path] = data
		return nil
	})
	if err != nil {
		return nil, err
	}
	return libs, nil
})

func (r *Reactor) Mount(source fs.FS) error {
	libs, err := library()
	if err != nil {
		return err
	}
	mem := base.NewMemFS()
	r.files = &guestFS{FS: mem, transport: base.NewMemFS()}
	if err := mem.MkdirAll("tmp", 0777); err != nil {
		return err
	}
	if err := mem.WriteFile("dev/null", nil, 0666); err != nil {
		return err
	}
	for name, data := range libs {
		if err := mem.WriteFile(name, data, 0644); err != nil {
			return err
		}
	}
	if source == nil {
		return nil
	}
	return fs.WalkDir(source, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if !fs.ValidPath(name) {
			return fmt.Errorf("invalid application path %q", name)
		}
		if d.IsDir() {
			return mem.MkdirAll(name, 0755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := fs.ReadFile(source, name)
		if err != nil {
			return err
		}
		return mem.WriteFile(name, data, 0644)
	})
}
