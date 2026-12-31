package gruby

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	ruby "github.com/syumai/go-ruby"
	"github.com/syumai/go-ruby/internal/mod"
)

func installGems(ctx context.Context, args []string, out, diag io.Writer) int {
	return gemCommand(ctx, args, out, diag, false)
}

func download(ctx context.Context, args []string, out, diag io.Writer) int {
	return gemCommand(ctx, args, out, diag, true)
}

func gemCommand(ctx context.Context, args []string, out, diag io.Writer, downloadOnly bool) int {
	command := "gruby gem install"
	if downloadOnly {
		command = "gruby mod download"
	}
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.SetOutput(diag)
	dir := "vendor"
	var gemHome bool
	if !downloadOnly {
		f.BoolVar(&gemHome, "gem-home", false, "install pins with RubyGems specifications and Ruby scripts")
		f.StringVar(&dir, "dir", "vendor", "new installation directory")
	}
	cache := f.String("cache", os.Getenv("GRUBY_GEM_CACHE"), "verified .gem download cache")
	offline := f.Bool("offline", os.Getenv("GRUBY_OFFLINE") == "1", "only use cached downloads")
	platform := f.String("platform", lockedPlatform(), "additional lockfile platform for Ruby files")
	skip := f.String("exclude", "", "comma-separated gem names to omit")
	bundler := f.String("bundler-sha256", os.Getenv("GRUBY_BUNDLER_SHA256"), "SHA-256 of the lockfile's Bundler gem")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	file := f.Arg(0)
	if downloadOnly && f.NArg() == 0 {
		file = "gems.txt"
		if _, e := os.Stat(file); os.IsNotExist(e) {
			file = "Gemfile.lock"
		}
	} else if f.NArg() != 1 {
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
	data, err := os.ReadFile(file)
	if err != nil {
		return fail(err)
	}
	pins, locked, err := mod.ProjectPins(strings.ReplaceAll(string(data), "\r\n", "\n"), *platform, *skip, *bundler)
	if err != nil {
		return fail(err)
	}
	if downloadOnly {
		if err = mod.Fetch(ctx, pins, *cache, *offline, nil); err != nil {
			return fail(err)
		}
		fmt.Fprintln(out, "Verified and cached", file)
		return 0
	}
	parent := filepath.Dir(dir)
	if err = os.MkdirAll(parent, 0755); err != nil {
		return fail(err)
	}
	tmp, err := os.MkdirTemp(parent, ".install-*")
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(tmp)
	dest := tmp
	locked = locked || gemHome
	if locked {
		dest = filepath.Join(tmp, "gems")
	}
	if err = mod.Fetch(ctx, pins, *cache, *offline, func(key string, data []byte) error { return unpackGem(data, dest, key, locked) }); err != nil {
		return fail(err)
	}
	if locked {
		if err = writeSpecs(ctx, tmp, pins); err != nil {
			return fail(err)
		}
	}
	if err = os.Rename(tmp, dir); err != nil {
		return fail(err)
	}
	fmt.Fprintf(out, "Installed %d verified gems in %s\n", len(pins), dir)
	return 0
}

var notice = regexp.MustCompile(`(?i)^(mit-license|license|licence|notice|copyright|copying|legal|bsdl|ofl)([.-][a-z0-9.-]+)?$`)

func unpackGem(data []byte, dest, key string, locked bool) error {
	return readGem(data, dest, key, locked, writeGemFile)
}
func readGem(data []byte, dest, key string, locked bool, write func(string, io.Reader) error) error {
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
			err = write(filepath.Join(dest, "..", "metadata", key), z)
		} else {
			found = true
			err = selectRubyFiles(filepath.Join(dest, key), z, locked, write)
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
	return selectRubyFiles(dir, src, false, writeGemFile)
}

func dependencyFile(name string) bool {
	if nativeLibrary(name) {
		return false
	}
	return strings.HasPrefix(name, "lib/") || engineFile(name) ||
		(!strings.Contains(name, "/") && (strings.HasSuffix(name, ".gemspec") || notice.MatchString(name)))
}

func nativeLibrary(name string) bool {
	switch filepath.Ext(name) {
	case ".so", ".dll", ".bundle", ".dylib":
		return true
	}
	return false
}

// Rails engines load application classes, templates, translations and migrations
// from the installed gem at runtime. Keep credentials and development trees out.
func engineFile(name string) bool {
	ext := filepath.Ext(name)
	switch {
	case strings.HasPrefix(name, "sig/"):
		// RBS locates gem-bundled signatures relative to the installed gemspec.
		return ext == ".rbs" || name == "sig/manifest.yaml"
	case strings.HasPrefix(name, "web/locales/"):
		return ext == ".yml" || ext == ".yaml"
	case strings.HasPrefix(name, "web/views/"):
		return ext == ".erb"
	case strings.HasPrefix(name, "web/assets/"):
		switch ext {
		case ".js", ".css", ".svg", ".png", ".ico", ".gif", ".woff", ".woff2":
			return true
		}
		return false
	case strings.HasPrefix(name, "app/assets/"):
		return strings.HasPrefix(name, "app/assets/javascripts/") && ext == ".js"
	case strings.HasPrefix(name, "app/views/"):
		switch ext {
		case ".erb", ".haml", ".slim", ".builder", ".jbuilder", ".ruby", ".raw", ".html", ".text", ".xml", ".json":
			return true
		}
		return false
	case strings.HasPrefix(name, "app/"), strings.HasPrefix(name, "db/migrate/"),
		strings.HasPrefix(name, "config/initializers/"), strings.HasPrefix(name, "config/routes/"):
		return ext == ".rb"
	case strings.HasPrefix(name, "config/locales/"):
		return ext == ".rb" || ext == ".yml" || ext == ".yaml"
	}
	return name == "config/routes.rb" || name == "VERSION"
}

var rubyScript = regexp.MustCompile(`^#![ \t]*(?:/[^ \t\r\n]*/env[ \t]+|/[^ \t\r\n]*/)ruby(?:[ \t\r\n]|$)`)

func selectRubyFiles(dir string, src io.Reader, scripts bool, write func(string, io.Reader) error) error {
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
				if err := write(filepath.Join(dir, "LICENSE"), bytes.NewReader(readme[start:])); err != nil {
					return err
				}
			}
			continue
		}
		prefix, base, _ := strings.Cut(n, "/")
		// Gem.bin_path returns a guest file. Keep Ruby entry points as data,
		// never as executable host programs.
		if scripts && (prefix == "bin" || prefix == "exe") && !strings.Contains(base, "/") && !nativeLibrary(n) {
			header, err := io.ReadAll(io.LimitReader(files, 256))
			if err != nil {
				return err
			}
			if rubyScript.Match(header) {
				if err := write(filepath.Join(dir, n), io.MultiReader(bytes.NewReader(header), files)); err != nil {
					return err
				}
			}
			continue
		}
		if !engineFile(n) && prefix != "lib" && prefix != "data" && prefix != "stdlib" && prefix != "core" && !notice.MatchString(n) {
			continue
		}
		if nativeLibrary(n) {
			continue
		}
		if err = write(filepath.Join(dir, n), files); err != nil {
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

func writeSpecs(ctx context.Context, tmp string, pins []mod.Pin) error {
	meta := filepath.Join(tmp, "metadata")
	specs, err := specifications(ctx, os.DirFS(meta))
	if err != nil {
		return err
	}
	for _, pin := range pins {
		spec := specs[pin.Key]
		if spec == "" {
			return fmt.Errorf("missing gemspec %s", pin.Key)
		}
		if err = writeGemFile(filepath.Join(tmp, "specifications", pin.Key+".gemspec"), strings.NewReader(spec)); err != nil {
			return err
		}
	}
	return os.RemoveAll(meta)
}

func specifications(ctx context.Context, source fs.FS) (map[string]string, error) {
	r, err := ruby.Run(ctx, `
 require "rubygems"
 require "json"
 puts JSON.generate(Dir["/*"].select { |f| File.file?(f) }.to_h do |file|
   spec = Gem::Specification.from_yaml(File.read(file))
   raise "gem name mismatch: #{file}" unless file == "/#{spec.full_name}"
   spec.extensions = []
   [spec.full_name, spec.to_ruby_for_cache]
 end)
 `, ruby.Config{FS: source})
	if err != nil {
		return nil, err
	}
	if r.Status != 0 || r.Exception != "" {
		return nil, errors.New(r.Exception + r.Stderr)
	}
	var specs map[string]string
	if err = json.Unmarshal([]byte(r.Stdout), &specs); err != nil {
		return nil, err
	}
	return specs, nil
}
