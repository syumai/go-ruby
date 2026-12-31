package gruby

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/syumai/go-ruby/ext"
)

//go:embed native/package.rb
var nativePackage string

//go:embed native/defaults.lock
var nativePins string

func hostRuby(ctx context.Context, log io.Writer, script string, args ...string) error {
	ruby := os.Getenv("GRUBY_RUBY")
	if ruby == "" {
		ruby = "ruby"
	}
	cmd := exec.CommandContext(ctx, ruby, append([]string{"-e", script, "--"}, args...)...)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build gem against gruby SDK (GRUBY_RUBY selects the build Ruby): %w", err)
	}
	return nil
}

func (opts gemBuildOptions) native(ctx context.Context, dest string, sources []string, log io.Writer) error {
	if targetPlatform() != runtime.GOOS+"/"+runtime.GOARCH {
		return fmt.Errorf("build native gems on %s with gruby ext build, then pass the package to -ext", targetPlatform())
	}
	cache := os.Getenv("GRUBY_GEM_CACHE")
	if cache == "" {
		home, err := os.UserCacheDir()
		if err != nil {
			return err
		}
		cache = filepath.Join(home, "gruby/gems")
	}
	dest, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	sdk, err := os.MkdirTemp("", "gruby-headers-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(sdk)
	if err = ext.WriteSDK(sdk); err != nil {
		return err
	}
	script := "SDK_DIGEST=" + strconv.Quote(ext.SDKDigest()) + "\nSDK_LIBC=" + strconv.Quote(hostLibc()) + "\nSDK_TARGET=" + strconv.Quote(runtime.GOOS+"/"+runtime.GOARCH) + "\nDEFAULT_PINS=" + strconv.Quote(nativePins) + "\n" + nativePackage
	args := []string{sdk, dest, opts.lock, opts.pins, strconv.FormatBool(opts.resolve), cache}
	return hostRuby(ctx, log, script, append(args, sources...)...)
}

type gemModule struct {
	Feature string
	Entry   string
}
type sdkGem struct {
	XMLLZMA  bool
	Version  string
	Sha      string
	Features []gemModule
}
type sdkPackage struct {
	Ruby, RubyArch, Compiler string
	Gems                     map[string]sdkGem
	Target                   string
}

// Use only known link directives. A package manifest cannot inject cgo flags.
var sdkLibraries = map[string]struct{ feature, library, directive string }{
	"sqlite3":  {"sqlite3/sqlite3_native", "libm", "LDFLAGS: -lm"},
	"nokogiri": {"nokogiri/nokogiri", "zlib, libm and Darwin iconv", "LDFLAGS: -lz -lm\n// #cgo darwin LDFLAGS: -liconv"},
	"ffi":      {"ffi_c", "libffi", "pkg-config: libffi"},
	"openssl":  {"openssl", "openssl", "pkg-config: openssl"},
}

// Load partial profiles alongside the built-in Wasm features and Ruby wrappers.
var sdkLoaders = map[string]string{
	"date/date_core":                 "gruby_date",
	"bigdecimal/bigdecimal":          "gruby_bigdecimal",
	"msgpack/msgpack/msgpack":        "gruby_msgpack",
	"json/json/ext/generator":        "gruby_json",
	"json/json/ext/parser":           "gruby_json_parser",
	"sqlite3/sqlite3/sqlite3_native": "gruby_sqlite3",
	"ffi/ffi_c":                      "gruby_ffi",
	"nokogiri/nokogiri/nokogiri":     "gruby_nokogiri",
	"openssl/openssl":                "gruby_openssl",
}

func stageGems(dir, pkg, mode string, data []byte, seen map[string]bool) ([]string, error) {
	var info sdkPackage
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}
	if info.Target != targetPlatform() || len(info.Gems) == 0 {
		return nil, fmt.Errorf("incompatible gem SDK package %s", pkg)
	}
	var modules []string
	for name, g := range info.Gems {
		id := name + "-" + g.Version
		if !gemID.MatchString(id) || len(g.Features) == 0 || seen[name] {
			return nil, fmt.Errorf("invalid or duplicate SDK gem %q", name)
		}
		seen[name] = true
		target := filepath.Join(dir, "internal/compat/gruby_gems", id)
		if err := os.CopyFS(target, os.DirFS(filepath.Join(pkg, "gems", id))); err != nil {
			return nil, err
		}
		notices := filepath.Join(dir, "licenses/native-sdk", id)
		if err := os.CopyFS(notices, os.DirFS(filepath.Join(pkg, "licenses", id))); err != nil {
			return nil, err
		}
		report := fmt.Sprintf("Native gem %s %s\nSHA256 %s\nGRUBYNATIVE=%s\n", name, g.Version, g.Sha, mode)
		dep, ok := sdkLibraries[name]
		if name == "nokogiri" && g.XMLLZMA {
			dep.library += ", liblzma"
			dep.directive += "\n// #cgo LDFLAGS: -llzma"
		}
		if ok {
			report += fmt.Sprintf("System library %s (review separately if redistributed)\n", dep.library)
		}
		if info.Ruby != "" {
			report += fmt.Sprintf("Build Ruby %s\nRuby architecture %s\nBuild compiler %s\nTarget %s\n", info.Ruby, info.RubyArch, info.Compiler, info.Target)
		}
		if err := os.WriteFile(filepath.Join(notices, "BUILD.txt"), []byte(report), 0600); err != nil {
			return nil, err
		}
		for _, f := range g.Features {
			if !sdkFeature.MatchString(f.Feature) || !featureName.MatchString(f.Entry) || seen["/"+f.Feature] {
				return nil, fmt.Errorf("invalid or duplicate SDK feature %q", f.Feature)
			}
			seen["/"+f.Feature] = true
			tmp := filepath.Join(dir, "_sdk", f.Entry)
			adapter := filepath.Join(tmp, "_go")
			if err := os.MkdirAll(adapter, 0700); err != nil {
				return nil, err
			}
			if err := writeAdapter(adapter, mode, f.Entry); err != nil {
				return nil, err
			}
			if mode == "link" && dep.feature == f.Feature {
				src := "package extension\n// #cgo " + dep.directive + "\nimport \"C\"\n"
				if err := os.WriteFile(filepath.Join(adapter, "library.go"), []byte(src), 0600); err != nil {
					return nil, err
				}
			}
			object := map[string]string{"link": "module.o", "load": "module.so"}[mode]
			if err := copyGemFile(filepath.Join(pkg, "modules", f.Entry, object), filepath.Join(adapter, object)); err != nil {
				return nil, err
			}
			b, err := json.Marshal(extensionInfo{ABI: 1, Name: f.Entry, Mode: mode, Target: info.Target})
			if err != nil {
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(tmp, "gruby-extension.json"), b, 0600); err != nil {
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(tmp, "LICENSE"), []byte("See licenses/native-sdk/"+id), 0600); err != nil {
				return nil, err
			}
			modules = append(modules, tmp)
			// A foo.rb loader may itself require foo.so. Register the native
			// feature before evaluating the original loader, without hooking Kernel.
			body := fmt.Sprintf("require %q\n", f.Entry)
			if _, err := os.Stat(filepath.Join(target, "lib", f.Feature+".rb")); err == nil {
				body += fmt.Sprintf("$LOADED_FEATURES << %q\nrequire_relative %q\n", f.Feature+".so", strings.Repeat("../", 1+strings.Count(f.Feature, "/"))+id+"/lib/"+f.Feature+".rb")
			} else if !os.IsNotExist(err) {
				return nil, err
			}
			loader := f.Feature
			if alias := sdkLoaders[name+"/"+f.Feature]; alias != "" {
				loader = alias
				body = fmt.Sprintf("require %q\n", f.Entry)
			}
			wrapper := filepath.Join(dir, "internal/compat/gruby_gems/features", loader+".rb")
			if err := os.MkdirAll(filepath.Dir(wrapper), 0700); err != nil {
				return nil, err
			}
			if err := os.WriteFile(wrapper, []byte(body), 0600); err != nil {
				return nil, err
			}
		}
	}
	return modules, nil
}

var gemID = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*-[0-9][a-zA-Z0-9_.-]*$`)
var sdkFeature = regexp.MustCompile(`^([a-zA-Z0-9_-]+/)*[a-zA-Z0-9_]+$`)

func enableSDKGems(dir, mode string) error {
	root := filepath.Join(dir, "internal/compat/gruby_gems")
	names, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	var boot strings.Builder
	boot.WriteString("sdk_versions = GRUBY_NATIVE_GEMS.dup\n")
	for _, id := range names {
		if id.Name() == "features" {
			continue
		}
		i := strings.LastIndex(id.Name(), "-")
		name, version := id.Name()[:i], id.Name()[i+1:]
		fmt.Fprintf(&boot, "sdk_versions[%q] = %q.freeze\n", name, version)
	}
	fmt.Fprintf(&boot, `Object.send(:remove_const, :GRUBY_NATIVE_GEMS)
GRUBY_NATIVE_GEMS = sdk_versions.freeze
GRUBY_NATIVE_MODE = %q.freeze
sdk_root = File.join(__dir__, 'gruby_gems')
$LOAD_PATH.unshift(File.join(sdk_root, 'features'), *Dir[File.join(sdk_root,'*/lib')])
`, mode)
	path := filepath.Join(dir, "internal/compat/session.rb")
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append([]byte(boot.String()), src...), 0600)
}
