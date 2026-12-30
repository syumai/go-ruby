package gruby

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/syumai/go-ruby/internal/mod"
)

// A generated gemspec depends on the guest RubyGems implementation.
// Skip reuse for unversioned runtime replacements.
func lockedCacheDir() string {
	home, err := os.UserCacheDir()
	info, ok := debug.ReadBuildInfo()
	if err != nil || !ok || os.Getenv("GRUBY_NOCACHE") == "1" {
		return ""
	}
	for _, dep := range info.Deps {
		if dep.Path == "github.com/syumai/rubywasm2go" && dep.Replace == nil && dep.Sum != "" {
			return filepath.Join(home, "gruby", "locked-v1", fmt.Sprintf("%x", sha256.Sum256([]byte(dep.Sum))))
		}
	}
	return ""
}

type stagedGem struct {
	name  string
	files snapshot
}

func stageLockedGem(dir, key string, b []byte) (stagedGem, error) {
	g := stagedGem{files: snapshot{}}
	if dir != "" {
		g.name = filepath.Join(dir, fmt.Sprintf("%x-%x", sha256.Sum256([]byte(key)), sha256.Sum256(b)))
		if hit := cachedFiles(g.name, key); len(hit[key+"/spec"]) > 0 {
			g.files = hit
			return g, nil
		}
	}
	err := readGem(b, key+"/files", key, true, func(n string, r io.Reader) error {
		data, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		n = filepath.ToSlash(n)
		if n == key+"/metadata/"+key {
			n = key + "/metadata"
		}
		return g.files.add(n, data)
	})
	return g, err
}

func (s snapshot) repository(ctx context.Context, pins []mod.Pin) error {
	cache := os.Getenv("GRUBY_GEM_CACHE")
	if cache == "" {
		home, e := os.UserCacheDir()
		if e != nil {
			return e
		}
		cache = filepath.Join(home, "gruby", "gems")
	}
	dir := lockedCacheDir()
	gems := map[string]stagedGem{}
	var mu sync.Mutex
	err := mod.Fetch(ctx, pins, cache, os.Getenv("GRUBY_OFFLINE") == "1", func(key string, b []byte) error {
		g, err := stageLockedGem(dir, key, b)
		if err != nil {
			return err
		}
		mu.Lock()
		gems[key] = g
		mu.Unlock()
		return nil
	})
	if err != nil {
		return err
	}
	meta := snapshot{}
	for key, g := range gems {
		if len(g.files[key+"/spec"]) == 0 {
			meta[key] = g.files[key+"/metadata"]
			delete(g.files, key+"/metadata")
		}
	}
	if len(meta) > 0 {
		tree, err := meta.filesystem()
		if err != nil {
			return err
		}
		specs, err := specifications(ctx, tree)
		if err != nil {
			return err
		}
		var writes sync.WaitGroup
		defer writes.Wait()
		slots := make(chan struct{}, 4)
		for key := range meta {
			if specs[key] == "" {
				return fmt.Errorf("missing gemspec %s", key)
			}
			g := gems[key]
			g.files[key+"/spec"] = []byte(specs[key])
			if g.name != "" {
				slots <- struct{}{}
				writes.Go(func() {
					defer func() { <-slots }()
					storeFiles(g.name, g.files)
				})
			}
		}
	}
	for key, g := range gems {
		if err := s.add("locked/specifications/"+key+".gemspec", g.files[key+"/spec"]); err != nil {
			return err
		}
		for n, b := range g.files {
			if tail, ok := strings.CutPrefix(n, key+"/files/"); ok {
				if !strings.HasPrefix(tail, key+"/") {
					return fmt.Errorf("unexpected cached gem path %q", n)
				}
				if err := s.add("locked/gems/"+tail, b); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
