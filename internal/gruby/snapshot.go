package gruby

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/syumai/go-ruby/internal/mod"
)

// A snapshot owns only selected application inputs. Collisions are errors.
type snapshot map[string][]byte

func (s snapshot) add(name string, data []byte) error {
	if !fs.ValidPath(name) || name == "." {
		return fmt.Errorf("invalid project path %q", name)
	}
	if _, ok := s[name]; ok {
		return fmt.Errorf("duplicate project path %q", name)
	}
	s[name] = data
	return nil
}

func (s snapshot) archive() ([]byte, error) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	names := make([]string, 0, len(s))
	for n := range s {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		for p := path.Dir(n); p != "."; p = path.Dir(p) {
			if _, ok := s[p]; ok {
				return nil, fmt.Errorf("file shadows directory %q", p)
			}
		}
		f, err := w.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Store})
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(s[n]); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (s snapshot) filesystem() (fs.FS, error) {
	b, err := s.archive()
	if err != nil {
		return nil, err
	}
	return zip.NewReader(bytes.NewReader(b), int64(len(b)))
}

func cachedFiles(name, key string) snapshot {
	b, err := os.ReadFile(name)
	if err != nil || len(b) < 32 {
		return nil
	}
	h := sha256.Sum256(b[32:])
	if !bytes.Equal(h[:], b[:32]) {
		return nil
	}
	b = b[32:]
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil
	}
	files := snapshot{}
	for _, f := range z.File {
		off, e := f.DataOffset()
		if e != nil || off < 0 || off > int64(len(b)) || f.Method != zip.Store || f.UncompressedSize64 > uint64(len(b))-uint64(off) || !strings.HasPrefix(f.Name, key+"/") {
			return nil
		}
		end := off + int64(f.UncompressedSize64)
		if files.add(f.Name, b[off:end:end]) != nil {
			return nil
		}
	}
	return files
}

// A cache miss or unwritable cache must not prevent running a verified gem.
func storeFiles(name string, files snapshot) {
	if os.MkdirAll(filepath.Dir(name), 0700) != nil {
		return
	}
	b, err := files.archive()
	if err != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(name), ".expand-")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	h := sha256.Sum256(b)
	_, err = f.Write(h[:])
	if err == nil {
		_, err = f.Write(b)
	}
	if f.Close() == nil && err == nil {
		_ = os.Rename(f.Name(), name)
	}
}

// Always verify the original .gem via mod.Fetch. Keep derived executable
// content in the user's private cache, separate from shared download mirrors.
func expandedGem(dir, key string, data []byte) (snapshot, error) {
	id := fmt.Sprintf("%x-%x", sha256.Sum256([]byte(key)), sha256.Sum256(data))
	name := filepath.Join(dir, id)
	if dir != "" {
		if cached := cachedFiles(name, key); cached != nil {
			return cached, nil
		}
	}
	files := snapshot{}
	err := readGem(data, "", key, false, func(n string, r io.Reader) error {
		b, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		return files.add(filepath.ToSlash(n), b)
	})
	if err != nil {
		return nil, err
	}
	if dir != "" {
		storeFiles(name, files)
	}
	return files, nil
}

func (s snapshot) dependencies(ctx context.Context, base string) error {
	data, err := os.ReadFile(filepath.Join(base, "gems.txt"))
	if os.IsNotExist(err) {
		return s.locked(ctx, base)
	}
	if err != nil {
		return err
	}
	return s.vendorGems(ctx, string(data))
}

func (s snapshot) vendorGems(ctx context.Context, manifest string) error {
	pins, locked, err := mod.Parse(strings.ReplaceAll(manifest, "\r\n", "\n"), "ruby", "", "")
	if err != nil {
		return err
	}
	if locked {
		return fmt.Errorf("use gem install for a lockfile")
	}
	home, err := os.UserCacheDir()
	cache := os.Getenv("GRUBY_GEM_CACHE")
	if cache == "" {
		if err != nil {
			return err
		}
		cache = filepath.Join(home, "gruby", "gems")
	}
	dir := ""
	if home != "" {
		dir = filepath.Join(home, "gruby", "expanded-v3")
	}
	var mu sync.Mutex
	return mod.Fetch(ctx, pins, cache, os.Getenv("GRUBY_OFFLINE") == "1", func(key string, data []byte) error {
		files, err := expandedGem(dir, key, data)
		if err != nil {
			return err
		}
		mu.Lock()
		defer mu.Unlock()
		for n, b := range files {
			if err := s.add("vendor/"+n, b); err != nil {
				return err
			}
		}
		return nil
	})
}
