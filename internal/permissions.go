package internal

import (
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"

	"github.com/syumai/rubywasm2go/base"
)

// A WASI preview1 guest has no chmod syscall. Limit the service to the
// current VM's MemFS. It cannot change a mounted directory or host file.
func (f *guestFS) chmodGuest(name string, mode int) response {
	if mode < 0 || mode > 07777 || !strings.HasPrefix(name, "/") || strings.ContainsRune(name, 0) {
		return response{"error": "EINVAL"}
	}
	name = strings.TrimPrefix(path.Clean(name), "/")
	mem, ok := f.memoryFor(name)
	if !ok {
		return response{"error": "ENOTSUP"}
	}
	bits := os.FileMode(mode & 0777)
	for _, flag := range guestSpecialBits {
		if mode&flag.unix != 0 {
			bits |= flag.goBit
		}
	}
	if err := mem.Chmod(name, bits); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return response{"error": "ENOENT"}
		}
		return response{"error": "EACCES"}
	}
	f.checkModes = true
	return response{"value": 0}
}

// MemFS stores these as metadata only. They never change the guest identity.
var guestSpecialBits = [...]struct {
	unix  int
	goBit os.FileMode
}{{04000, os.ModeSetuid}, {02000, os.ModeSetgid}, {01000, os.ModeSticky}}

// Preview1 filestat lacks permission bits. Do not consult host metadata
// for mounts or use another VM's state to fill them in.
func (f *guestFS) guestMode(name string) response {
	if strings.HasPrefix(name, "/") {
		name = strings.TrimPrefix(path.Clean(name), "/")
		if mem, ok := f.memoryFor(name); ok {
			if info, err := mem.Stat(name); err == nil {
				bits := int(info.Mode().Perm())
				for _, flag := range guestSpecialBits {
					if info.Mode()&flag.goBit != 0 {
						bits |= flag.unix
					}
				}
				return response{"value": bits}
			}
		}
	}
	return response{}
}

func (f *guestFS) memoryFor(name string) (*base.MemFS, bool) {
	files := f.FS
	if d, ok := files.(*dataFS); ok {
		if _, mounted := dataName(name); mounted {
			return nil, false
		}
		files = d.FS
	}
	mem, ok := files.(*base.MemFS)
	return mem, ok
}

func (f *guestFS) openGuest(name string, flags int, perm os.FileMode) (base.File, error) {
	bits, anonymous := strings.CutPrefix(name, ".service-tmpfile-")
	if !anonymous {
		var special bool
		bits, special = strings.CutPrefix(name, ".service-memfile-")
		if !special {
			return f.openPath(name, flags, perm)
		}
	}
	if len(bits) != 3 {
		return nil, syscall.EINVAL
	}
	mode, err := strconv.ParseUint(bits, 8, 9)
	if err != nil {
		return nil, syscall.EINVAL
	}
	target, err := f.memoryPath()
	if err != nil {
		return nil, err
	}
	if anonymous {
		return f.openAnonymous(target, flags, os.FileMode(mode))
	}
	return f.openPath(target, flags, os.FileMode(mode))
}

// MemFS stores mode bits but does not check them on open. The guest is
// the owner. Keep existing descriptors valid across permission changes.
func (f *guestFS) openPath(name string, flags int, perm os.FileMode) (base.File, error) {
	if f.checkModes {
		if mem, ok := f.memoryFor(name); ok {
			if info, err := mem.Stat(name); err == nil {
				mode := info.Mode()
				if (flags&os.O_WRONLY == 0 && mode&0400 == 0) ||
					(flags&(os.O_WRONLY|os.O_RDWR|os.O_TRUNC) != 0 && mode&0200 == 0) {
					return nil, syscall.EACCES
				}
			} else if flags&os.O_CREATE != 0 {
				if dir, e := mem.Stat(path.Dir(name)); e == nil && dir.Mode()&0300 != 0300 {
					return nil, syscall.EACCES
				}
			}
		}
	}
	return f.FS.OpenFile(name, flags, perm)
}

// Flock implements base.LockFS only for handles owned by the guest's
// memory filesystem. The MemFS checks the handle's origin before locking.
func (f *guestFS) Flock(file base.File, how int) error {
	mem, ok := f.memoryFor(".")
	if !ok {
		return syscall.ENOTSUP
	}
	return mem.Flock(file, how)
}

// Fd_flock returns negative WASI errno values. Never wait in the host or
// pass standard streams and host-backed descriptors to the POSIX extension.
func (r *Reactor) tryFlock(fd int, mode string) response {
	if fd < 3 || fd > 1<<31-1 {
		return response{"error": "ENOTSUP"}
	}
	if _, host := r.wasi.HostDescriptor(int32(fd)); host {
		return response{"error": "ENOTSUP"}
	}
	var lock int32
	switch mode {
	case "unlock":
	case "shared":
		lock = 1
	case "exclusive":
		lock = 2
	default:
		return response{"error": "EINVAL"}
	}
	switch r.wasi.Fd_flock(r.m.g, int32(fd), lock, 0) {
	case 0:
		return response{"value": 0}
	case -6:
		return response{"error": "EAGAIN"}
	case -8:
		return response{"error": "EBADF"}
	default:
		return response{"error": "ENOTSUP"}
	}
}

// Create the directory entry only in guest memory. Stream descriptors
// belong to the guest's IO.pipe pair, never to the mounted data directory.
func (f *guestFS) mkfifoGuest(name string, mode int) response {
	if mode < 0 || mode > 07777 || !strings.HasPrefix(name, "/") || strings.ContainsRune(name, 0) {
		return response{"error": "EINVAL"}
	}
	key := strings.TrimPrefix(path.Clean(name), "/")
	mem, ok := f.memoryFor(key)
	if !ok {
		return response{"error": "ENOTSUP"}
	}
	if key == "" {
		return response{"error": "EEXIST"}
	}
	file, err := f.openGuest(key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		switch {
		case errors.Is(err, fs.ErrExist):
			return response{"error": "EEXIST"}
		case errors.Is(err, fs.ErrNotExist):
			return response{"error": "ENOENT"}
		case errors.Is(err, syscall.ENOTDIR):
			return response{"error": "ENOTDIR"}
		}
		return response{"error": "EACCES"}
	}
	file.Close()
	result := f.chmodGuest(name, mode)
	if result["error"] != nil {
		mem.Unlink(key)
	}
	return result
}

// Both special open operations require private guest memory. MemFS reads
// do not update timestamps and never go through a host disk cache.
func (f *guestFS) memoryPath() (string, error) {
	in, err := f.transport.OpenFile(".service-in", os.O_RDONLY, 0)
	if err != nil {
		return "", err
	}
	defer in.Close()
	data, err := io.ReadAll(io.LimitReader(in, 4097))
	if err != nil {
		return "", err
	}
	if len(data) > 4096 {
		return "", syscall.ENAMETOOLONG
	}
	if len(data) == 0 || data[0] != '/' || strings.IndexByte(string(data), 0) >= 0 {
		return "", syscall.EINVAL
	}
	name := strings.TrimPrefix(path.Clean(string(data)), "/")
	if name == "" {
		name = "."
	}
	if _, ok := f.memoryFor(name); !ok {
		return "", syscall.ENOTSUP
	}
	return name, nil
}

// Create and unlink within a single guest syscall. Never route this
// operation through a host mount, even when the directory is a symlink.
func (f *guestFS) openAnonymous(dir string, flags int, mode os.FileMode) (base.File, error) {
	if flags&(os.O_WRONLY|os.O_RDWR) == 0 {
		return nil, syscall.EINVAL
	}
	mem, ok := f.memoryFor(dir)
	if !ok {
		return nil, syscall.ENOTSUP
	}
	info, err := mem.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, syscall.ENOTDIR
	}
	if info.Mode()&0300 != 0300 {
		return nil, syscall.EACCES
	}
	name := path.Join(dir, ".tmp-"+rand.Text())
	file, err := mem.OpenFile(name, flags|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return nil, err
	}
	if err = mem.Unlink(name); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}
