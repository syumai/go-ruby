package internal

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/json"
	"github.com/syumai/go-ruby/ext"
	"github.com/syumai/rubywasm2go/base"
	"hash"
	"io"
	"os"
	"strings"
)

// Keep requests private to the current VM and outside the application FS.
// Ruby passes raw bytes via base64 JSON. The response is binary.
type guestFS struct {
	base.FS
	x         *exchange
	linked    ext.Set
	transport *base.MemFS
	db        dbState
	tcp       tcpState
	sendMail  func(string, []string, []byte) error

	// Relay IDs must not be reused if a suspended Fiber outlives an Eval.
	childSerial int
	checkModes  bool
	tryFlock    func(int, string) response
	fcntl       func(int, string, int) response
}

func (f *guestFS) Close() error {

	f.linked.Close()
	f.db.release()
	f.tcp.release()
	f.transport.Close()
	return f.FS.Close()
}
func (f *guestFS) OpenFile(name string, flags int, perm os.FileMode) (base.File, error) {
	switch name {
	case ".rack-in", ".rack-out":
		return f.exchangeFile(name, flags)
	case ".service-out":
		return f.service(name, flags)
	case ".crypto-in", ".service-in":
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
			Iterations, Length int
		}
		if json.NewDecoder(io.LimitReader(src, 16<<20)).Decode(&req) != nil {
			return nil, os.ErrInvalid
		}
		var reply []byte
		if req.Op == "compare" {
			reply = []byte{byte(subtle.ConstantTimeCompare(req.Key, req.Data))}
		} else if req.Op == "gcm-seal" || req.Op == "gcm-open" {
			if (len(req.Key) != 16 && len(req.Key) != 32) || len(req.IV) != 12 {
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
		} else if req.Op == "aes-256-ctr" || req.Op == "cbc-encrypt" || req.Op == "cbc-decrypt" {
			if len(req.Key) != 32 || len(req.IV) != aes.BlockSize {
				return nil, os.ErrInvalid
			}
			block, err := aes.NewCipher(req.Key)
			if err != nil {
				return nil, err
			}
			switch req.Op {
			case "aes-256-ctr":
				reply = make([]byte, len(req.Data))
				cipher.NewCTR(block, req.IV).XORKeyStream(reply, req.Data)
			case "cbc-encrypt":
				pad := aes.BlockSize - len(req.Data)%aes.BlockSize
				reply = append(req.Data, bytes.Repeat([]byte{byte(pad)}, pad)...)
				cipher.NewCBCEncrypter(block, req.IV).CryptBlocks(reply, reply)
			case "cbc-decrypt":
				if len(req.Data) == 0 || len(req.Data)%aes.BlockSize != 0 {
					return nil, os.ErrInvalid
				}
				reply = req.Data
				cipher.NewCBCDecrypter(block, req.IV).CryptBlocks(reply, reply)
				n := int(reply[len(reply)-1])
				valid := subtle.ConstantTimeLessOrEq(1, n) & subtle.ConstantTimeLessOrEq(n, aes.BlockSize)
				for i := 1; i <= aes.BlockSize; i++ {
					valid &= subtle.ConstantTimeSelect(subtle.ConstantTimeLessOrEq(i, n), subtle.ConstantTimeByteEq(reply[len(reply)-i], byte(n)), 1)
				}
				if valid != 1 {
					return nil, os.ErrInvalid
				}
				reply = reply[:len(reply)-n]
			}
		} else {
			hf := map[string]func() hash.Hash{"SHA1": sha1.New, "SHA256": sha256.New, "SHA384": sha512.New384, "SHA512": sha512.New}[strings.TrimPrefix(strings.TrimPrefix(req.Op, "pbkdf2-"), "hkdf-")]
			if hf == nil {
				return nil, os.ErrInvalid
			}
			if strings.HasPrefix(req.Op, "hkdf-") {
				if req.Length < 1 || req.Length > 255*hf().Size() {
					return nil, os.ErrInvalid
				}
				reply, err = hkdf.Key(hf, req.Key, req.IV, string(req.Data), req.Length)
				if err != nil {
					return nil, os.ErrInvalid
				}
			} else if strings.HasPrefix(req.Op, "pbkdf2-") {
				if req.Iterations < 1 || req.Iterations > 1000000 || req.Length < 1 || req.Length > 128 {
					return nil, os.ErrInvalid
				}
				reply, err = pbkdf2.Key(hf, string(req.Key), req.IV, req.Iterations, req.Length)
				if err != nil {
					return nil, err
				}
			} else {
				mac := hmac.New(hf, req.Key)
				mac.Write(req.Data)
				reply = mac.Sum(nil)
			}
		}
		if err := f.transport.WriteFile(name, reply, 0600); err != nil {
			return nil, err
		}
		return f.transport.OpenFile(name, flags, perm)
	}
	return f.openGuest(name, flags, perm)
}
