package internal

import (
	"encoding/binary"
	"sync/atomic"
	"syscall"

	"github.com/syumai/rubywasm2go/base"
)

// fcntl operates only on guest descriptor slots. Keep standard streams
// and the preopened root out of the set of replaceable descriptors.
func (r *Reactor) fcntl(fd int, command string, arg int) response {
	const reserved = 0x7ffffff0 // first internal WASI descriptor
	if fd < 4 || fd >= reserved {
		return response{"error": "EBADF"}
	}
	if _, host := r.wasi.HostDescriptor(int32(fd)); host {
		return response{"error": "ENOTSUP"}
	}
	if command == "preallocate" {
		mem, ok := r.files.(*guestFS).memoryFor(".")
		if !ok {
			return response{"error": "ENOTSUP"}
		}
		switch r.wasi.PreallocateMemFile(mem, int32(fd), int64(arg)) {
		case nil:
			return response{"value": arg}
		case syscall.EBADF:
			return response{"error": "EBADF"}
		case syscall.EINVAL:
			return response{"error": "EINVAL"}
		case syscall.EFBIG:
			return response{"error": "EFBIG"}
		default:
			return response{"error": "ENOTSUP"}
		}
	}
	// WASI writes the output word at an offset in the supplied module.
	// Give it private scratch space instead of borrowing live Ruby memory.
	scratch := base.Module{Memory: make([]byte, 4), MemSize: new(atomic.Uint64)}
	scratch.MemSize.Store(4)
	src := int32(fd)
	switch command {
	case "getfd", "setfd":
		var set int32
		if command == "setfd" {
			set = 1
		}
		if r.wasi.Fd_cloexec(&scratch, src, set, int32(arg&1), 0) != 0 {
			return response{"error": "EBADF"}
		}
		if set != 0 {
			return response{"value": 0}
		}
		return response{"value": binary.LittleEndian.Uint32(scratch.Memory)}
	case "dupfd", "dup2", "dup2_cloexec":
	default:
		return response{"error": "EINVAL"}
	}
	if arg < 0 || arg >= reserved {
		return response{"error": "EINVAL"}
	}
	dst := int32(arg)
	if command == "dupfd" {
		// CRuby's F_DUPFD duplicates with close-on-exec.
		switch r.wasi.Fd_dupfd(&scratch, src, max(4, dst), 0) {
		case 0:
			dst = int32(binary.LittleEndian.Uint32(scratch.Memory))
		case 8:
			return response{"error": "EBADF"}
		default:
			return response{"error": "EMFILE"}
		}
	} else {
		if dst < 4 {
			return response{"error": "EBADF"}
		}
		if _, host := r.wasi.HostDescriptor(dst); host {
			return response{"error": "ENOTSUP"}
		}
		if r.wasi.Fd_dup2(&scratch, src, dst) != 0 {
			return response{"error": "EBADF"}
		}
	}
	if command != "dup2" && r.wasi.Fd_cloexec(&scratch, dst, 1, 1, 0) != 0 {
		if src != dst {
			r.wasi.Fd_close(&scratch, dst)
		}
		return response{"error": "EBADF"}
	}
	return response{"value": dst}
}
