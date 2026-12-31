package internal

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/syumai/rubywasm2go/base"
)

// dataFS reserves /data for one explicitly authorized, writable host directory.
// All other paths, including the Ruby installation, stay in memory.
type dataFS struct {
	base.FS
	disk base.FS
}

func (r *Reactor) MountData(dir string) error {
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	if root == filepath.Dir(root) {
		return errors.New("data directory cannot be a filesystem root")
	}
	guest := r.files.(*guestFS)
	if err = guest.FS.Mkdir("data", 0700); err != nil {
		return errors.New("guest path /data already in use")
	}
	disk, err := base.HostFS(root)
	if err != nil {
		return err
	}
	guest.FS = &dataFS{FS: guest.FS, disk: disk}
	return nil
}

func (d *dataFS) Close() error { return errors.Join(d.FS.Close(), d.disk.Close()) }

func dataName(name string) (string, bool) {
	clean := path.Clean("/" + name)
	if clean == "/data" {
		return ".", true
	}
	return strings.CutPrefix(clean, "/data/")
}

func (d *dataFS) OpenFile(name string, flags int, mode os.FileMode) (base.File, error) {
	if n, ok := dataName(name); ok {
		return d.disk.OpenFile(n, flags, mode&0600)
	}
	return d.FS.OpenFile(name, flags, mode)
}
func (d *dataFS) Stat(name string) (os.FileInfo, error) {
	if n, ok := dataName(name); ok {
		return d.disk.Stat(n)
	}
	return d.FS.Stat(name)
}
func (d *dataFS) Lstat(name string) (os.FileInfo, error) {
	if n, ok := dataName(name); ok {
		return d.disk.Lstat(n)
	}
	return d.FS.Lstat(name)
}
func (d *dataFS) Readlink(name string) (string, error) {
	if n, ok := dataName(name); ok {
		return d.disk.Readlink(n)
	}
	return d.FS.Readlink(name)
}
func (d *dataFS) Mkdir(name string, mode os.FileMode) error {
	if n, ok := dataName(name); ok {
		return d.disk.Mkdir(n, mode&0700)
	}
	return d.FS.Mkdir(name, mode)
}
func (d *dataFS) Unlink(name string) error {
	if n, ok := dataName(name); ok {
		if n == "." {
			return fs.ErrPermission
		}
		return d.disk.Unlink(n)
	}
	return d.FS.Unlink(name)
}
func (d *dataFS) Rmdir(name string) error {
	if n, ok := dataName(name); ok {
		if n == "." {
			return fs.ErrPermission
		}
		return d.disk.Rmdir(n)
	}
	return d.FS.Rmdir(name)
}
func (d *dataFS) Rename(old, new string) error {
	a, src := dataName(old)
	b, dest := dataName(new)
	if src != dest || a == "." || b == "." {
		return fs.ErrPermission
	}
	if src {
		return d.disk.Rename(a, b)
	}
	return d.FS.Rename(old, new)
}
func (d *dataFS) Symlink(target, name string) error {
	if _, ok := dataName(name); ok {
		return fs.ErrPermission
	}
	return d.FS.Symlink(target, name)
}
func (d *dataFS) Link(old, new string) error {
	_, src := dataName(old)
	_, dest := dataName(new)
	if src || dest {
		return fs.ErrPermission
	}
	return d.FS.Link(old, new)
}
func (d *dataFS) Chmod(name string, mode os.FileMode) error {
	if _, ok := dataName(name); ok {
		return fs.ErrPermission
	}
	return d.FS.Chmod(name, mode)
}
func (d *dataFS) Chown(name string, uid, gid int) error {
	if _, ok := dataName(name); ok {
		return fs.ErrPermission
	}
	return d.FS.Chown(name, uid, gid)
}
func (d *dataFS) Lchown(name string, uid, gid int) error {
	if _, ok := dataName(name); ok {
		return fs.ErrPermission
	}
	return d.FS.Lchown(name, uid, gid)
}
func (d *dataFS) Chtimes(name string, a, m time.Time) error {
	if n, ok := dataName(name); ok {
		return d.disk.Chtimes(n, a, m)
	}
	return d.FS.Chtimes(name, a, m)
}
func (d *dataFS) Lchtimes(name string, a, m time.Time) error {
	if n, ok := dataName(name); ok {
		return d.disk.Lchtimes(n, a, m)
	}
	return d.FS.Lchtimes(name, a, m)
}
