package internal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/json"
	"github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	"hash"
	"io"
	"os"
)

// Keep requests private to the current VM and outside the application FS.
// Ruby passes raw bytes via base64 JSON. The response is binary.
type guestFS struct {
	base.FS
	transport *base.MemFS
}

func (f *guestFS) Close() error { f.transport.Close(); return f.FS.Close() }
func (f *guestFS) OpenFile(name string, flags int, perm os.FileMode) (base.File, error) {
	switch name {
	case ".crypto-in":
		return f.transport.OpenFile(name, flags, 0600)
	case ".crypto-out":
		if flags&(os.O_WRONLY|os.O_RDWR) != 0 {
			return nil, os.ErrPermission
		}
		src, err := f.transport.OpenFile(".crypto-in", os.O_RDONLY, 0)
		if err != nil {
			return nil, err
		}
		defer src.Close()
		var req struct {
			Op                 string
			Key, IV, Data, AAD []byte
		}
		if json.NewDecoder(io.LimitReader(src, 16<<20)).Decode(&req) != nil {
			return nil, os.ErrInvalid
		}
		var reply []byte
		if req.Op == "gcm-seal" || req.Op == "gcm-open" {
			if len(req.Key) != 32 || len(req.IV) != 12 {
				return nil, os.ErrInvalid
			}
			block, err := aes.NewCipher(req.Key)
			if err != nil {
				return nil, err
			}
			aead, err := cipher.NewGCM(block)
			if err != nil {
				return nil, err
			}
			if req.Op == "gcm-seal" {
				reply = aead.Seal(nil, req.IV, req.Data, req.AAD)
			} else {
				reply, err = aead.Open(nil, req.IV, req.Data, req.AAD)
				if err != nil {
					return nil, os.ErrInvalid
				}
			}
		} else if req.Op == "aes-256-ctr" {
			if len(req.Key) != 32 || len(req.IV) != aes.BlockSize {
				return nil, os.ErrInvalid
			}
			block, err := aes.NewCipher(req.Key)
			if err != nil {
				return nil, err
			}
			reply = make([]byte, len(req.Data))
			cipher.NewCTR(block, req.IV).XORKeyStream(reply, req.Data)
		} else {
			hf := map[string]func() hash.Hash{"SHA1": sha1.New, "SHA256": sha256.New, "SHA384": sha512.New384, "SHA512": sha512.New}[req.Op]
			if hf == nil {
				return nil, os.ErrInvalid
			}
			mac := hmac.New(hf, req.Key)
			mac.Write(req.Data)
			reply = mac.Sum(nil)
		}
		if err := f.transport.WriteFile(name, reply, 0600); err != nil {
			return nil, err
		}
		return f.transport.OpenFile(name, flags, perm)
	}
	return f.FS.OpenFile(name, flags, perm)
}
