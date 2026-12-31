package internal

import (
	"archive/zip"
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/syumai/rubywasm2go/base"
)

//go:embed stdlib.zip
var archive []byte

//go:embed compat
var compat embed.FS

var library = sync.OnceValues(loadLibrary)

func loadLibrary() (map[string][]byte, error) {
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
		if name, ok := strings.CutPrefix(f.Name, "gem-data/"); ok {
			libs["usr/local/lib/ruby/"+name] = data
		} else if strings.HasPrefix(f.Name, "specifications/") {
			libs["usr/local/lib/ruby/gems/4.1.0/"+f.Name] = data
		} else {
			name := f.Name
			switch name {
			case "timeout.rb":
				name = "gruby_stdlib_timeout.rb"
			case "sqlite3/resultset.rb":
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
		libs[path] = data
		return nil
	})
	if err != nil {
		return nil, err
	}
	return libs, nil
}

func (r *Reactor) Mount(source fs.FS) error {
	return r.mount(source, true)
}

func (r *Reactor) mount(source fs.FS, application bool) error {
	libs, err := library()
	if err != nil {
		return err
	}
	mem := base.NewMemFS()
	guest := &guestFS{FS: mem, transport: base.NewMemFS()}
	r.files = guest
	if err := mem.MkdirAll("tmp", 0777); err != nil {
		return err
	}
	// Ruby's tmpdir checks the sticky bit on world-writable directories.
	if err := mem.Chmod("tmp", 0777|fs.ModeSticky); err != nil {
		return err
	}
	if err := mem.WriteFile("dev/null", nil, 0666); err != nil {
		return err
	}
	// Provide guest loopback names without consulting the host resolver.
	if err := mem.WriteFile("etc/hosts", []byte("127.0.0.1 localhost\n::1 localhost\n"), 0644); err != nil {
		return err
	}
	if err := mem.WriteFile("etc/resolv.conf", []byte("nameserver 127.0.0.1\n"), 0644); err != nil {
		return err
	}
	for name, data := range libs {
		if err := mem.ShareFile(name, data, 0644); err != nil {
			return err
		}
	}
	// Opening an extension can run host constructors and allocate VM
	// state. Neither modules nor application files belong in a boot image.
	if !application {
		return nil
	}
	wrappers, err := guest.linked.Open()
	if err != nil {
		return err
	}
	for file, data := range wrappers {
		path := "usr/local/lib/ruby/4.1.0/" + file
		if _, ok := libs[path]; ok {
			return fmt.Errorf("extension shadows %s", file)
		}
		if err := mem.WriteFile(path, data, 0644); err != nil {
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
		return mem.ShareFile(name, data, 0644)
	})
}

// ImageEnd distinguishes the packaged image from subsequently created files.
func (r *Reactor) ImageEnd() uint64 {
	return r.files.(*guestFS).FS.(*base.MemFS).LastInode()
}
