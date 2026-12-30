package internal

import (
	"errors"
	"io/fs"
	"os"
	"path"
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

// MemFS stores mode bits but does not check them on open. The guest is
// the owner. Keep existing descriptors valid across permission changes.
func (f *guestFS) openGuest(name string, flags int, perm os.FileMode) (base.File, error) {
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
