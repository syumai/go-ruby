package gruby

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	ruby "github.com/syumai/go-ruby"
	"github.com/syumai/go-ruby/internal/mod"
)

func projectSetup(test bool) string {
	var paths []string
	for _, p := range projectPaths {
		if strings.Contains(p, "*") {
			paths = append(paths, "*Dir['"+p+"']")
		} else {
			paths = append(paths, "'"+p+"'")
		}
		if p == "/lib" && test {
			paths = append(paths, "'/test'")
		}
	}
	return "$LOAD_PATH.unshift(" + strings.Join(paths, ",") + ")\n"
}

const bundleEnv = `
ENV['GEM_HOME'] = ENV['GEM_PATH'] = '/locked'
ENV['BUNDLE_GEMFILE'] = '/Gemfile'
$LOAD_PATH.unshift(*Dir['/locked/gems/bundler-[0-9]*/lib'])
require 'rubygems'
Gem.clear_paths
`

func lockedPlatform() string {
	if platform := os.Getenv("GRUBY_GEM_PLATFORM"); platform != "" {
		return platform
	}
	return "ruby"
}

const bundleSetup = `
ENV["BUNDLE_FROZEN"]="true"
require 'bundler/setup'
abort 'Bundler version mismatch' unless Bundler.locked_gems.bundler_version.to_s == Bundler::VERSION
`

func (s snapshot) locked(ctx context.Context, base string) error {
	root, err := os.OpenRoot(base)
	if err != nil {
		return err
	}
	defer root.Close()
	data, err := root.ReadFile("Gemfile.lock")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, e := root.Stat("Gemfile"); os.IsNotExist(e) {
		return nil
	} else if e != nil {
		return e
	}
	lock := strings.ReplaceAll(string(data), "\r\n", "\n")
	lock, err = s.localSources(ctx, root, lock)
	if err != nil {
		return err
	}
	sum := os.Getenv("GRUBY_BUNDLER_SHA256")
	platform := lockedPlatform()
	pins, _, err := mod.ProjectPins(lock, platform, "", sum)
	if err != nil {
		return err
	}
	gemfile, err := root.ReadFile("Gemfile")
	if err != nil {
		return err
	}
	if err = s.add("Gemfile", gemfile); err != nil {
		return err
	}
	if err = s.add("Gemfile.lock", data); err != nil {
		return err
	}
	if err := s.repository(ctx, pins); err != nil {
		return err
	}
	var groups strings.Builder
	// Let the bundled Bundler evaluate group membership and transitive
	// dependencies. Only explicit group defaults cross the host boundary.
	for _, key := range []string{"BUNDLE_WITH", "BUNDLE_WITHOUT"} {
		if value := os.Getenv("GRUBY_" + key); value != "" {
			fmt.Fprintf(&groups, "ENV['%s'] ||= ['%x'].pack('H*').force_encoding('UTF-8')\n", key, value)
		}
	}
	groups.WriteString(bundleEnv)
	if platform != "ruby" {
		// Only the selected archive's Ruby files are installed. Keep
		// RUBY_PLATFORM and the guest native ABI unchanged.
		fmt.Fprintf(&groups, `
require "bundler"
platform = Gem::Platform.new(['%x'].pack('H*').force_encoding('UTF-8'))
Gem.platforms = [Gem::Platform::RUBY, platform]
Bundler.define_singleton_method(:local_platform) { platform }
`, platform)
	}
	setup := groups.String() + bundleSetup
	if os.Getenv("GRUBY_BUNDLE_PRUNE") == "1" {
		if err := s.pruneBundle(ctx, setup, pins); err != nil {
			return err
		}
	}
	return s.add(".gruby-bundle.rb", []byte(setup))
}

// Let the exact locked Bundler select the transitive closure. Only remove
// files belonging to downloaded pins. Local sources may also be app inputs.
func (s snapshot) pruneBundle(ctx context.Context, setup string, pins []mod.Pin) error {
	resolve := func() (string, error) {
		tree, err := s.filesystem()
		if err != nil {
			return "", err
		}
		result, err := ruby.Run(ctx, setup+`
STDOUT.write("\nGRUBY_SPECS\n", (Bundler.load.specs.map(&:full_name) | ["bundler-#{Bundler::VERSION}"]).sort.join("\n"), "\nEND_SPECS\n")
`, ruby.Config{FS: tree})
		if err != nil {
			return "", err
		}
		_, tail, ok := strings.Cut(result.Stdout, "\nGRUBY_SPECS\n")
		names, _, end := strings.Cut(tail, "\nEND_SPECS\n")
		if result.Status != 0 || result.Exception != "" || !ok || !end || names == "" {
			return "", fmt.Errorf("Bundler group selection failed: %s%s", result.Stderr, result.Exception)
		}
		return names, nil
	}
	names, err := resolve()
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	for _, key := range strings.Split(names, "\n") {
		keep[key] = true
	}
	omit := map[string]bool{}
	for _, pin := range pins {
		if keep[pin.Key] {
			continue
		}
		omit[pin.Key] = true
		delete(s, "locked/specifications/"+pin.Key+".gemspec")
	}
	if len(omit) == 0 {
		return nil
	}
	for file := range s {
		if rest, ok := strings.CutPrefix(file, "locked/gems/"); ok {
			key, _, _ := strings.Cut(rest, "/")
			if omit[key] {
				delete(s, file)
			}
		}
	}
	actual, err := resolve()
	if err != nil {
		return err
	}
	if actual != names {
		return fmt.Errorf("Bundler selection changed after pruning")
	}
	return nil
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
	meta := snapshot{}
	var mu sync.Mutex
	err := mod.Fetch(ctx, pins, cache, os.Getenv("GRUBY_OFFLINE") == "1", func(key string, b []byte) error {
		return readGem(b, "locked/gems", key, true, func(n string, r io.Reader) error {
			data, err := io.ReadAll(r)
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			n = filepath.ToSlash(n)
			if n == "locked/metadata/"+key {
				return meta.add(key, data)
			}
			return s.add(n, data)
		})
	})
	if err != nil {
		return err
	}
	tree, err := meta.filesystem()
	if err != nil {
		return err
	}
	specs, err := specifications(ctx, tree)
	if err != nil {
		return err
	}
	for _, p := range pins {
		spec := specs[p.Key]
		if spec == "" {
			return fmt.Errorf("missing gemspec %s", p.Key)
		}
		if err = s.add("locked/specifications/"+p.Key+".gemspec", []byte(spec)); err != nil {
			return err
		}
	}
	return nil
}

// Only explicitly vendored inputs are eligible. A lockfile must never
// grant access to unrelated host paths.
var localName = regexp.MustCompile(`^vendor/path/[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
var localSpec = regexp.MustCompile(`^    ([a-zA-Z0-9_.-]+ \([a-zA-Z0-9_.-]+\))$`)

func (s snapshot) localSources(ctx context.Context, root *os.Root, lock string) (string, error) {
	local := map[string]bool{}
	section, gitURL, revision := "", "", ""
	submodules := false
	var lines []string
	for _, line := range strings.Split(lock, "\n") {
		if line != "" && line[0] != ' ' {
			section = line
			gitURL, revision, submodules = "", "", false
		}
		if section == "GIT" {
			if rev, ok := strings.CutPrefix(line, "  revision: "); ok {
				revision = rev
			}
			if line == "  submodules: true" {
				submodules = true
			}
			if line == "  specs:" {
				if err := s.gitSource(ctx, gitURL, revision, submodules); err != nil {
					return "", err
				}
			}
		}
		if remote, ok := strings.CutPrefix(line, "  remote: "); ok {
			switch {
			case section == "GIT":
				gitURL = remote
			case section == "GEM" && remote == "https://rubygems.org/":
			case section == "PATH" && localName.MatchString(remote):
				if err := s.localTree(root.FS(), remote); err != nil {
					return "", err
				}
			default:
				return "", fmt.Errorf("unsupported dependency source %q", remote)
			}
		}
		if section == "PATH" || section == "GIT" {
			if match := localSpec.FindStringSubmatch(line); match != nil {
				local["  "+match[1]] = true
			}
		}
		if section == "CHECKSUMS" && local[line] {
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}
func (s snapshot) localTree(src fs.FS, dir string) error {
	return fs.WalkDir(src, dir, func(n string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n != dir && n != dir+"/lib" && !strings.HasPrefix(n, dir+"/lib/") {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported local input %q", n)
		}
		if !strings.HasPrefix(n, dir+"/lib/") && !strings.HasSuffix(n, ".gemspec") && !notice.MatchString(d.Name()) {
			return nil
		}
		data, err := fs.ReadFile(src, n)
		if err != nil {
			return err
		}
		return s.add(n, data)
	})
}

// Resolve offline inside guest Bundler. The host supplies a finite set of
// checksummed candidates. Nothing is written to the source directory.
func resolve(ctx context.Context, args []string, out, diag io.Writer) int {
	f := flag.NewFlagSet("gruby mod lock", flag.ContinueOnError)
	f.SetOutput(diag)
	update := f.String("update", "", "comma-separated gems to unlock conservatively")
	if err := f.Parse(args); err != nil || f.NArg() != 1 {
		f.Usage()
		return 2
	}
	file := f.Arg(0)
	fail := func(e error) int { fmt.Fprintln(diag, e); return 1 }
	candidates, err := os.ReadFile(file)
	if err != nil {
		return fail(err)
	}
	pins, locked, err := mod.Parse(string(candidates), "ruby", "", "")
	if err != nil {
		return fail(err)
	}
	if locked {
		return fail(fmt.Errorf("provide candidate pins, not a lockfile"))
	}
	gemfile, err := os.ReadFile("Gemfile")
	if err != nil {
		return fail(err)
	}
	s := snapshot{"Gemfile": gemfile, ".pins": candidates}
	if *update != "" {
		lock, err := os.ReadFile("Gemfile.lock")
		if err != nil {
			return fail(err)
		}
		s["Gemfile.lock"] = lock
		s[".update"] = []byte(*update)
	}
	if err = s.repository(ctx, pins); err != nil {
		return fail(err)
	}
	tree, err := s.filesystem()
	if err != nil {
		return fail(err)
	}
	result, err := ruby.Run(ctx, bundleEnv+`
 raise 'pin exactly one Bundler' unless Dir['/locked/gems/bundler-[0-9]*/lib'].size == 1
 require 'bundler'
 require 'bundler/ui/silent'
 Bundler.ui=Bundler::UI::Silent.new
 update=File.file?('/.update') ? {gems: File.read('/.update').split(','), conservative: true} : nil
 definition=Bundler.definition(update,Bundler.default_lockfile)
 lock=definition.to_lock
 pins=File.readlines('/.pins').map(&:split).select{|row| row.size==3}.to_h{|n,v,h| ["#{n} (#{v})",h]}
 sums=lock.lines.filter_map do |line|
   spec=line[/\A    (\S+ \(\S+\))$/,1]
   "  #{spec} sha256=#{pins.fetch(spec)}" if spec
 end
 lock.sub!(/^CHECKSUMS\n.*?\n\n/m,'')
 lock.sub!(/^BUNDLED WITH/,"CHECKSUMS\n#{sums.sort.join("\n")}\n\nBUNDLED WITH")
 puts lock
 `, ruby.Config{FS: tree})
	if err != nil {
		return fail(err)
	}
	if result.Status != 0 || result.Exception != "" {
		return fail(fmt.Errorf("%s%s", result.Stderr, result.Exception))
	}
	if _, _, err = mod.Parse(result.Stdout, "ruby", "", strings.Repeat("0", 64)); err != nil {
		return fail(err)
	}
	fmt.Fprint(out, result.Stdout)
	return 0
}
