// Package mod reads pinned Ruby dependencies and verifies their archives.
package mod

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var pinLine = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_.-]*) +([0-9][A-Za-z0-9_.-]*) +([a-f0-9]{64})$`)
var lockLine = regexp.MustCompile(`^  ([A-Za-z0-9_][A-Za-z0-9_.-]*) \(([0-9][A-Za-z0-9_.-]*)\) sha256=([a-f0-9]{64})$`)

// Pin identifies one archive selected by Parse.
type Pin struct{ Key, digest, registry string }

func excluded(name, skip string) bool {
	return strings.Contains(","+skip+",", ","+name+",")
}

func matchesPlatform(v, platform string) bool {
	return !strings.Contains(v, "-") || strings.HasSuffix(v, "-"+platform)
}

// Parse selects the requested platform from a pin list or checksummed lockfile.
func Parse(data, platform, skip, bundler string) ([]Pin, bool, error) {
	locked := strings.Contains(data, "\nCHECKSUMS\n")
	if locked {
		_, data, _ = strings.Cut(data, "\nCHECKSUMS\n")
		section, _, _ := strings.Cut(data, "\n\n")
		_, version, ok := strings.Cut(data, "BUNDLED WITH\n")
		if !ok || !pinLine.MatchString("bundler "+strings.TrimSpace(version)+" "+bundler) {
			return nil, true, errors.New("need BUNDLED WITH and -bundler-sha256 for a checksummed lockfile")
		}
		data = section + "\n  bundler (" + strings.TrimSpace(version) + ") sha256=" + bundler
	}
	var pins []Pin
	seen := map[string]bool{}
	for _, line := range strings.Split(data, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := pinLine.FindStringSubmatch(line)
		if locked {
			m = lockLine.FindStringSubmatch(line)
		}
		if m == nil {
			return nil, locked, fmt.Errorf("invalid or missing checksum for %q", line)
		}
		name, v := m[1], m[2]
		if excluded(name, skip) || locked && !matchesPlatform(v, platform) {
			continue
		}
		key := name + "-" + v
		if seen[key] {
			return nil, locked, fmt.Errorf("duplicate gem %s", key)
		}
		seen[key] = true
		pins = append(pins, Pin{Key: key, digest: m[3]})
	}
	if len(pins) == 0 {
		return nil, locked, errors.New("no pinned gems")
	}
	return pins, locked, nil
}

// Fetch checks every digest even on cache hits. An optional consumer runs
// concurrently for distinct gems. A nil consumer only populates the cache.
func Fetch(ctx context.Context, pins []Pin, cache string, offline bool, consume func(string, []byte) error) error {
	if err := os.MkdirAll(cache, 0755); err != nil {
		return err
	}
	client := &http.Client{Timeout: 90 * time.Second}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var group sync.WaitGroup
	sem := make(chan struct{}, 6)
	var once sync.Once
	var failure error
launch:
	for _, pin := range pins {
		select {
		case <-ctx.Done():
			break launch
		case sem <- struct{}{}:
		}
		group.Go(func() {
			defer func() { <-sem }()
			data, e := fetchGem(ctx, client, pin, cache, offline)
			if e == nil && consume != nil {
				e = consume(pin.Key, data)
			}
			if e != nil {
				once.Do(func() { failure = fmt.Errorf("%s: %w", pin.Key, e); cancel() })
			}
		})
	}
	group.Wait()
	if failure != nil {
		return failure
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

func fetchGem(ctx context.Context, client *http.Client, pin Pin, cache string, offline bool) ([]byte, error) {
	file := pin.Key + ".gem"
	endpoint := publicRegistry + "downloads/"
	if pin.registry != "" {
		cache = filepath.Join(cache, fmt.Sprintf("%x", sha256.Sum256([]byte(pin.registry))))
		endpoint = pin.registry + "gems/"
	}
	dst := filepath.Join(cache, file)
	data, err := os.ReadFile(dst)
	download := errors.Is(err, os.ErrNotExist)
	if download {
		if offline {
			return nil, fmt.Errorf("offline cache miss: %s", file)
		}
		if pin.registry != "" {
			if err := os.MkdirAll(cache, 0700); err != nil {
				return nil, err
			}
			local := *client
			local.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
			client = &local
		}
		req, err := http.NewRequestWithContext(ctx, "GET", endpoint+file, nil)
		if err != nil {
			return nil, err
		}
		res, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return nil, errors.New(res.Status)
		}
		data, err = io.ReadAll(io.LimitReader(res.Body, 128<<20))
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != pin.digest {
		return nil, fmt.Errorf("SHA-256 mismatch for %s", dst)
	}
	if download {
		temp, err := os.CreateTemp(cache, ".gem-*")
		if err != nil {
			return nil, err
		}
		defer os.Remove(temp.Name())
		_, err = temp.Write(data)
		if e := temp.Close(); err == nil {
			err = e
		}
		if err != nil {
			return nil, err
		}
		if err = os.Rename(temp.Name(), dst); err != nil {
			return nil, err
		}
	}
	return data, nil
}
