package gruby

import (
	"bytes"
	"debug/buildinfo"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"

	ruby "github.com/syumai/go-ruby"
)

const runtimeModule = "github.com/syumai/go-ruby"

func licenses(args []string, out, diagnostics io.Writer) int {
	return licensesFS(args, out, diagnostics, nil)
}

func licensesFS(args []string, out, diagnostics io.Writer, app fs.FS) int {
	f := flag.NewFlagSet("licenses", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	binary := f.String("binary", "", "inspect Go module metadata without running the executable")
	strict := f.Bool("strict", false, "return failure after reporting unresolved items")
	root := f.String("root", "", "also scan an unpacked application and installed gems")
	cache := f.String("modcache", "", "Go module cache for additional modules")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 {
		f.Usage()
		return 2
	}
	fail := func(err error) int { fmt.Fprintln(diagnostics, err); return 1 }
	exe, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	own := true
	if *binary != "" {
		a, e := os.Stat(exe)
		if e != nil {
			return fail(e)
		}
		b, e := os.Stat(*binary)
		if e != nil {
			return fail(e)
		}
		own = os.SameFile(a, b)
		exe = *binary
	}
	info, err := buildinfo.ReadFile(exe)
	if err != nil {
		return fail(err)
	}
	var r noticeReport
	if err = r.runtime(info, own, *cache); err != nil {
		return fail(err)
	}
	if app != nil {
		if err := r.application(app); err != nil {
			return fail(err)
		}
	}
	if *root != "" {
		dir, e := os.OpenRoot(*root)
		if e != nil {
			return fail(e)
		}
		defer dir.Close()
		if err = r.application(dir.FS()); err != nil {
			return fail(err)
		}
	}
	fmt.Fprintln(&r, "\nReview application assets, nested dependencies, modifications and source availability separately.")
	sort.Strings(r.issues)
	for _, s := range r.issues {
		fmt.Fprintln(&r, "REVIEW", s)
	}
	if _, err = r.WriteTo(out); err != nil {
		return fail(err)
	}
	if *strict && len(r.issues) > 0 {
		return fail(fmt.Errorf("%d unresolved items", len(r.issues)))
	}
	return 0
}

type noticeReport struct {
	bytes.Buffer
	issues []string
	total  int64
}

func (r *noticeReport) review(s string) { r.issues = append(r.issues, s) }

func (r *noticeReport) runtime(info *debug.BuildInfo, own bool, cache string) error {
	files := ruby.DistributionFiles()
	fmt.Fprintf(r, "go-ruby distribution notices\nGo executable %q (%s)\n", info.Path, info.GoVersion)
	project, err := fs.ReadFile(files, "LICENSE")
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(project)) == 0 {
		return fmt.Errorf("empty go-ruby LICENSE")
	}
	fmt.Fprintf(r, "\n===== %s (original code, MIT) =====\n===== LICENSE =====\n%s\n", runtimeModule, project)
	fmt.Fprintln(r, "===== Runtime and dependency notices =====")
	if !own {
		r.review("runtime texts come from this gruby. Verify the target uses the same reactor and notices.")
	}
	found := false
	modules := info.Deps
	// A generated main.go has no main module. Its linked modules are in Deps.
	if info.Main.Path != "" || info.Path != "command-line-arguments" {
		modules = append([]*debug.Module{&info.Main}, modules...)
	}
	for _, m := range modules {
		fmt.Fprintf(r, "Module %q %q\n", m.Path, m.Version)
		if m.Path == runtimeModule {
			found = true
			continue
		}
		if m.Replace != nil {
			m = m.Replace
			fmt.Fprintf(r, "Replacement %q %q\n", m.Path, m.Version)
		}
		if err := r.module(files, cache, m); err != nil {
			return err
		}
	}
	if !found {
		return fmt.Errorf("no go-ruby module found in build information")
	}
	if _, err := fs.Stat(files, "licenses/go/"+info.GoVersion+"/LICENSE"); err != nil {
		r.review("check Go toolchain license for " + info.GoVersion)
	}
	manifest, err := fs.ReadFile(files, "licenses/extensions.lock")
	if err != nil {
		return err
	}
	for _, row := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		if row == "" {
			continue
		}
		parts := strings.Fields(row)
		if len(parts) != 5 {
			return fmt.Errorf("invalid extensions.lock")
		}
		fmt.Fprintf(r, "Native gem %s %s (%s)\n", parts[0], parts[1], parts[4])
		dir := "licenses/native/" + parts[0] + "-" + parts[1]
		if _, err := fs.Stat(files, dir); err != nil {
			if !(parts[0] == "sqlite3" && parts[1] == "2.12.0" || parts[0] == "msgpack" && parts[1] == "1.8.8") {
				r.review("missing native notices for " + dir)
			}
		}
	}
	aliases := map[string]string{"licenses/BSDL": "LICENSE-BSDL", "licenses/COPYING": "LICENSE-RUBY"}
	return fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || name == "LICENSE" {
			return err
		}
		data, e := fs.ReadFile(files, name)
		if e != nil {
			return e
		}
		// Root copies carry the same upstream text as the original filenames.
		if alias := aliases[name]; alias != "" {
			original, err := fs.ReadFile(files, alias)
			if err != nil {
				return err
			}
			if !bytes.Equal(data, original) {
				return fmt.Errorf("license mismatch: %s and %s", name, alias)
			}
			fmt.Fprintf(r, "\n===== %s (see %s) =====\n", name, alias)
			return nil
		}
		if path.Base(name) == "REVIEW.txt" || len(bytes.TrimSpace(data)) == 0 && name != "licenses/extensions.lock" {
			r.review(name)
		}
		fmt.Fprintf(r, "\n===== %s =====\n%s\n", name, data)
		return nil
	})
}

func (r *noticeReport) readNotice(source fs.FS, name, kind string) (bool, error) {
	f, err := source.Open(name)
	if err != nil {
		return false, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, (16<<20)-r.total+1))
	if err != nil {
		return false, err
	}
	r.total += int64(len(b))
	if r.total > 16<<20 {
		return false, fmt.Errorf("notice limit exceeded")
	}
	fmt.Fprintf(r, "\n===== %s %q =====\n%s\n", kind, name, b)
	return licenseText(name) && len(bytes.TrimSpace(b)) > 0, nil
}

func (r *noticeReport) application(source fs.FS) error {
	notices := map[string]bool{}
	dirs := map[string]bool{".": true}
	err := fs.WalkDir(source, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			if parent := path.Base(path.Dir(name)); parent == "gems" || parent == "vendor" {
				dirs[name] = true
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if strings.HasSuffix(name, ".gemspec") && path.Base(path.Dir(name)) == "specifications" {
			dir := path.Join(path.Dir(path.Dir(name)), "gems", strings.TrimSuffix(d.Name(), ".gemspec"))
			dirs[dir] = true
		}
		if !isNotice(name) {
			return nil
		}
		ok, e := r.readNotice(source, name, "Application")
		if ok {
			notices[path.Dir(name)] = true
		}
		return e
	})
	if err != nil {
		return err
	}
	for name := range dirs {
		if !notices[name] {
			r.review(fmt.Sprintf("missing application or gem license in %q", name))
		}
	}
	return nil
}

func (r *noticeReport) module(files fs.FS, cache string, m *debug.Module) error {
	key := m.Path + "@" + m.Version
	if fs.ValidPath(m.Path) && moduleName.MatchString(m.Path) && moduleVersion.MatchString(m.Version) {
		if _, err := fs.Stat(files, "licenses/go/"+key+"/LICENSE"); err == nil {
			return nil
		}
		if _, err := fs.Stat(files, "licenses/go/"+key+"/LICENSE.md"); err == nil {
			return nil
		}
		if cache == "" {
			out, _ := exec.Command("go", "env", "GOMODCACHE").Output()
			cache = strings.TrimSpace(string(out))
		}
		if cache != "" {
			root, e := os.OpenRoot(cache)
			if e == nil {
				defer root.Close()
				dir := escapeModule(key)
				items, _ := fs.ReadDir(root.FS(), dir)
				found := false
				for _, item := range items {
					if !item.Type().IsRegular() || !isNotice(item.Name()) {
						continue
					}
					ok, e := r.readNotice(root.FS(), path.Join(dir, item.Name()), "Go module")
					if e != nil {
						return e
					}
					found = found || ok
				}
				if found {
					return nil
				}
			}
		}
	}
	r.review(fmt.Sprintf("supply terms for Go module %q", key))
	return nil
}
func licenseText(name string) bool {
	base := strings.ToUpper(path.Base(name))
	if strings.HasPrefix(base, "MIT-LICENSE.") || base == "MIT-LICENSE" || base == "BSDL" {
		return true
	}
	return strings.HasPrefix(base, "LICEN") || strings.HasPrefix(base, "COPYING") || strings.HasPrefix(base, "OFL")
}

func isNotice(name string) bool {
	base := strings.ToUpper(path.Base(name))
	if base == "BSDL" || base == "LEGAL" {
		return true
	}
	switch path.Ext(base) {
	case ".RB", ".GEMSPEC", ".SO", ".PHP", ".GO", ".JS", ".TS", ".JSON", ".PY", ".SH", ".EXE", ".DLL", ".WASM":
		return false
	}
	for _, prefix := range []string{"MIT-LICENSE", "LICENSE", "LICENCE", "COPYING", "COPYRIGHT", "NOTICE", "OFL", "THIRD_PARTY_NOTICES"} {
		if base == prefix || strings.HasPrefix(base, prefix+".") || strings.HasPrefix(base, prefix+"-") {
			return true
		}
	}
	return false
}

var moduleName = regexp.MustCompile(`^[a-zA-Z0-9._~+-]+(/[a-zA-Z0-9._~+-]+)*$`)
var moduleVersion = regexp.MustCompile(`^v[0-9][a-zA-Z0-9.+-]*$`)

func escapeModule(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			b.WriteByte('!')
			c += 'a' - 'A'
		}
		b.WriteRune(c)
	}
	return b.String()
}
