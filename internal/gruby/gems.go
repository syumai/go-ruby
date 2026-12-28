package gruby

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	ruby "github.com/syumai/go-ruby"
)

var pinLine = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_.-]*) +([0-9][A-Za-z0-9_.-]*) +([a-f0-9]{64})$`)
var lockLine = regexp.MustCompile(`^  ([A-Za-z0-9_][A-Za-z0-9_.-]*) \(([0-9][A-Za-z0-9_.-]*)\) sha256=([a-f0-9]{64})$`)

type gemPin struct{ key, digest string }

func gemPins(data, platform, skip, bundler string) ([]gemPin, bool, error) {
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
	ignored := map[string]bool{}
	for _, s := range strings.Split(skip, ",") {
		ignored[s] = true
	}
	var pins []gemPin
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
		if ignored[name] || locked && strings.Contains(v, "-") && !strings.HasSuffix(v, "-"+platform) {
			continue
		}
		key := name + "-" + v
		if seen[key] {
			return nil, locked, fmt.Errorf("duplicate gem %s", key)
		}
		seen[key] = true
		pins = append(pins, gemPin{key, m[3]})
	}
	if len(pins) == 0 {
		return nil, locked, errors.New("no pinned gems")
	}
	return pins, locked, nil
}

func installGems(ctx context.Context, args []string, out, diag io.Writer) int {
	f := flag.NewFlagSet("gruby gem install", flag.ContinueOnError)
	f.SetOutput(diag)
	dir := f.String("dir", "vendor", "new installation directory")
	cache := f.String("cache", os.Getenv("GRUBY_GEM_CACHE"), "verified .gem download cache")
	offline := f.Bool("offline", os.Getenv("GRUBY_OFFLINE") == "1", "only use cached downloads")
	platform := f.String("platform", "ruby", "additional lockfile platform for Ruby files")
	skip := f.String("exclude", "", "comma-separated gem names to omit")
	bundler := f.String("bundler-sha256", "", "SHA-256 of the lockfile's Bundler gem")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 1 {
		f.Usage()
		return 2
	}
	fail := func(err error) int { fmt.Fprintln(diag, err); return 1 }
	if *cache == "" {
		home, err := os.UserCacheDir()
		if err != nil {
			return fail(err)
		}
		*cache = filepath.Join(home, "gruby", "gems")
	}
	data, err := os.ReadFile(f.Arg(0))
	if err != nil {
		return fail(err)
	}
	pins, locked, err := gemPins(strings.ReplaceAll(string(data), "\r\n", "\n"), *platform, *skip, *bundler)
	if err != nil {
		return fail(err)
	}
	parent := filepath.Dir(*dir)
	if err = os.MkdirAll(parent, 0755); err != nil {
		return fail(err)
	}
	if err = os.MkdirAll(*cache, 0755); err != nil {
		return fail(err)
	}
	tmp, err := os.MkdirTemp(parent, ".install-*")
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(tmp)
	dest := tmp
	if locked {
		dest = filepath.Join(tmp, "gems")
	}
	client := &http.Client{Timeout: 90 * time.Second}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var group sync.WaitGroup
	sem := make(chan struct{}, 6)
	var once sync.Once
	var failure error
	for _, pin := range pins {
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		group.Go(func() {
			defer func() { <-sem }()
			data, e := fetchGem(ctx, client, pin, *cache, *offline)
			if e == nil {
				e = unpackGem(data, dest, pin.key, locked)
			}
			if e != nil {
				once.Do(func() { failure = fmt.Errorf("%s: %w", pin.key, e); cancel() })
			}
		})
	}
	group.Wait()
	if failure != nil {
		return fail(failure)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if locked {
		if err = writeSpecs(ctx, tmp, pins); err != nil {
			return fail(err)
		}
	}
	if err = os.Rename(tmp, *dir); err != nil {
		return fail(err)
	}
	fmt.Fprintf(out, "Installed %d verified gems in %s\n", len(pins), *dir)
	return 0
}

func fetchGem(ctx context.Context, client *http.Client, pin gemPin, cache string, offline bool) ([]byte, error) {
	file := pin.key + ".gem"
	dst := filepath.Join(cache, file)
	data, err := os.ReadFile(dst)
	download := errors.Is(err, os.ErrNotExist)
	if download {
		if offline {
			return nil, fmt.Errorf("offline cache miss: %s", file)
		}
		req, err := http.NewRequestWithContext(ctx, "GET", "https://rubygems.org/downloads/"+file, nil)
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

var notice = regexp.MustCompile(`(?i)^(mit-license|license|licence|notice|copyright|copying|legal|bsdl|ofl)([.-][a-z0-9.-]+)?$`)

func unpackGem(data []byte, dest, key string, locked bool) error {
	outer := tar.NewReader(bytes.NewReader(data))
	found := false
	for {
		h, err := outer.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Name != "data.tar.gz" && !(locked && h.Name == "metadata.gz") {
			continue
		}
		z, err := gzip.NewReader(outer)
		if err != nil {
			return err
		}
		if h.Name == "metadata.gz" {
			err = writeGemFile(filepath.Join(dest, "..", "metadata", key), z)
		} else {
			found = true
			err = extractRubyFiles(filepath.Join(dest, key), z)
		}
		z.Close()
		if err != nil {
			return err
		}
	}
	if !found {
		return errors.New("missing data.tar.gz")
	}
	return nil
}

func extractRubyFiles(dir string, src io.Reader) error {
	files := tar.NewReader(io.LimitReader(src, 512<<20))
	for {
		h, err := files.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		n := strings.TrimPrefix(h.Name, "./")
		if !fs.ValidPath(n) || strings.ContainsAny(n, "\\:") {
			return fmt.Errorf("invalid gem path %q", n)
		}
		// Minitest 5.25.5 distributes its MIT notice at the end of README.rdoc.
		if n == "README.rdoc" && filepath.Base(dir) == "minitest-5.25.5" && h.Size <= 1<<20 {
			readme, err := io.ReadAll(files)
			if err != nil {
				return err
			}
			if start := bytes.Index(readme, []byte("== LICENSE:\n")); start >= 0 {
				if err := writeGemFile(filepath.Join(dir, "LICENSE"), bytes.NewReader(readme[start:])); err != nil {
					return err
				}
			}
			continue
		}
		prefix, _, _ := strings.Cut(n, "/")
		javascript := strings.HasPrefix(n, "app/assets/javascripts/") && strings.HasSuffix(n, ".js")
		if !javascript && prefix != "lib" && prefix != "data" && prefix != "stdlib" && prefix != "core" && !notice.MatchString(n) {
			continue
		}
		switch filepath.Ext(n) {
		case ".so", ".dll", ".bundle", ".dylib":
			continue
		}
		if err = writeGemFile(filepath.Join(dir, n), files); err != nil {
			return err
		}
	}
}
func writeGemFile(name string, src io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	dst, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return errors.Join(err, dst.Close())
}

func writeSpecs(ctx context.Context, tmp string, pins []gemPin) error {
	meta := filepath.Join(tmp, "metadata")
	r, err := ruby.Run(ctx, `
 require "rubygems"
 require "json"
 puts JSON.generate(Dir["/*"].select { |f| File.file?(f) }.to_h do |file|
   spec = Gem::Specification.from_yaml(File.read(file))
   raise "gem name mismatch: #{file}" unless file == "/#{spec.full_name}"
   spec.extensions = []
   [spec.full_name, spec.to_ruby_for_cache]
 end)
 `, ruby.Config{FS: os.DirFS(meta)})
	if err != nil {
		return err
	}
	if r.Status != 0 || r.Exception != "" {
		return errors.New(r.Exception + r.Stderr)
	}
	var specs map[string]string
	if err = json.Unmarshal([]byte(r.Stdout), &specs); err != nil {
		return err
	}
	for _, pin := range pins {
		spec := specs[pin.key]
		if spec == "" {
			return fmt.Errorf("missing gemspec %s", pin.key)
		}
		if err = writeGemFile(filepath.Join(tmp, "specifications", pin.key+".gemspec"), strings.NewReader(spec)); err != nil {
			return err
		}
	}
	return os.RemoveAll(meta)
}
