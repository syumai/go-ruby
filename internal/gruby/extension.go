package gruby

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/syumai/go-ruby/ext"
)

//go:embed adapters/*.txt
var adapters embed.FS

type extensionInfo struct {
	Native             *nativeABI `json:",omitempty"`
	ABI                int
	Name, Mode, Target string
	SDK, Libc          string `json:",omitempty"`
}

var featureName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func buildPackage(ctx context.Context, sources []string, out string, include []string) error {
	if out == "" {
		out = strings.TrimSuffix(filepath.Base(sources[0]), ".c") + ".grubyext"
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		return fmt.Errorf("extension output must be a new directory: %s", out)
	}
	dir, err := os.MkdirTemp(filepath.Dir(out), ".gruby-ext-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := compileExtension(ctx, sources, dir, include...); err != nil {
		return err
	}
	return os.Rename(dir, out)
}

func runTool(ctx context.Context, dir, tool string, args ...string) error {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", tool, err)
	}
	return nil
}

// Like gperl, default to linking native extensions.
// A native package may select its adapter when the application is built.
func nativeMode() (string, error) {
	mode := os.Getenv("GRUBYNATIVE")
	switch mode {
	case "":
		return "link", nil
	case "link", "load":
		return mode, nil
	default:
		return "", fmt.Errorf("GRUBYNATIVE=%q: use link or load for trusted native code, or leave it unset", mode)
	}
}

func writeAdapter(dst, mode, symbol string) error {
	adapter, err := adapters.ReadFile("adapters/" + mode + ".txt")
	if err != nil {
		return err
	}
	b, err := format.Source([]byte(strings.ReplaceAll(string(adapter), "GRUBY_ENTRY", symbol)))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dst, "adapter.go"), b, 0644)
}

func targetPlatform() string {
	target, arch := os.Getenv("GOOS"), os.Getenv("GOARCH")
	if target == "" {
		target = runtime.GOOS
	}
	if arch == "" {
		arch = runtime.GOARCH
	}
	return target + "/" + arch
}

func targetLibc() (string, error) {
	target := targetPlatform()
	if target == runtime.GOOS+"/"+runtime.GOARCH {
		return hostLibc(), nil
	}
	if strings.HasPrefix(target, "darwin/") {
		return "libSystem", nil
	}
	if strings.HasPrefix(target, "linux/") {
		switch libc := os.Getenv("GRUBY_TARGET_LIBC"); libc {
		case "glibc", "musl":
			return libc, nil
		default:
			return "", fmt.Errorf("cross-building for %s requires GRUBY_TARGET_LIBC=glibc or musl", target)
		}
	}
	return "", fmt.Errorf("unsupported native extension target %s", target)
}

func nativeTool(env, fallback string) string {
	if path := os.Getenv(env); path != "" {
		return path
	}
	return fallback
}

func compileExtension(ctx context.Context, sources []string, dst string, include ...string) error {
	mode, err := nativeMode()
	if err != nil {
		return err
	}
	src, err := filepath.Abs(sources[0])
	if err != nil {
		return err
	}
	if filepath.Ext(src) != ".c" {
		return fmt.Errorf("expected a .c extension source")
	}
	name := strings.TrimSuffix(filepath.Base(src), ".c")
	if !featureName.MatchString(name) {
		return fmt.Errorf("invalid extension name %q", name)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "gruby-sdk-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := ext.WriteSDK(work); err != nil {
		return err
	}
	symbol := fmt.Sprintf("gruby_entry_%x", sha256.Sum256(append([]byte(name+"\x00"), data...)))
	code := append(data, []byte("\n#include \"entry.c\"\n")...)
	if err := os.WriteFile(filepath.Join(work, "unit.c"), code, 0600); err != nil {
		return err
	}
	args := []string{"-O2", "-Iinclude", "-iquote", filepath.Dir(src), "-DGRUBY_INIT=Init_" + name, "-DGRUBY_ENTRY=" + symbol, "-DGRUBY_MODULE=" + symbol + "_state", "unit.c"}
	for _, inc := range include {
		args = append(args, "-I", inc)
	}
	var archives []string
	for _, lib := range sources[1:] {
		path, err := filepath.Abs(lib)
		if err != nil {
			return err
		}
		if filepath.Ext(path) != ".a" {
			return fmt.Errorf("expected static archive %s", lib)
		}
		archives = append(archives, path)
	}
	dst, err = filepath.Abs(dst)
	if err != nil {
		return err
	}
	packageDir := dst
	dst = filepath.Join(dst, "_go")
	if err := os.Mkdir(dst, 0700); err != nil {
		return err
	}
	libc, err := targetLibc()
	if err != nil {
		return err
	}
	info := extensionInfo{ABI: 1, Name: name, Mode: mode, SDK: ext.SDKDigest(), Libc: libc, Target: targetPlatform()}
	platform, _, _ := strings.Cut(info.Target, "/")
	if platform != "darwin" && platform != "linux" {
		return fmt.Errorf("unsupported native extension target %s", info.Target)
	}
	if info.Target != runtime.GOOS+"/"+runtime.GOARCH && os.Getenv("CC") == "" {
		return fmt.Errorf("set CC to the target compiler for %s", info.Target)
	}
	cc := nativeTool("CC", "cc")
	ld := nativeTool("GRUBY_LD", "ld")
	// Compile once. Only the adapter selected by the application will
	// be imported. _go remains the default for older gruby versions.
	args = append(args, "-fPIC", "-fvisibility=hidden", "-c", "-o", "raw.o")
	if err := runTool(ctx, work, cc, args...); err != nil {
		return err
	}
	if _, err := inspectNative(filepath.Join(work, "raw.o"), info.Target, "link"); err != nil {
		return fmt.Errorf("CC produced an incompatible object for %s: %w", info.Target, err)
	}
	linkDir, loadDir := dst, filepath.Join(packageDir, "_load")
	other, alt := loadDir, "load"
	if mode == "load" {
		linkDir, loadDir = filepath.Join(packageDir, "_link"), dst
		other, alt = linkDir, "link"
	}
	if err := os.Mkdir(other, 0700); err != nil {
		return err
	}
	if err := writeAdapter(other, alt, symbol); err != nil {
		return err
	}
	obj := "module.o"
	if platform == "darwin" {
		err = runTool(ctx, work, ld, append([]string{"-r", "-exported_symbol", "_" + symbol, "-o", obj, "raw.o"}, archives...)...)
	} else {
		if err := runTool(ctx, work, ld, append([]string{"-r", "-o", "merged.o", "raw.o"}, archives...)...); err != nil {
			return err
		}
		err = runTool(ctx, work, nativeTool("GRUBY_OBJCOPY", "objcopy"), "--keep-global-symbol="+symbol, "merged.o", obj)
	}
	if err != nil {
		return err
	}
	shared := []string{"-shared", obj, "-o", "module.so"}
	if platform == "linux" {
		shared = append(shared, "-pthread", "-Wl,-z,defs")
	}
	if err := runTool(ctx, work, cc, shared...); err != nil {
		return err
	}
	for _, file := range []struct{ name, dest, mode string }{
		{"module.o", linkDir, "link"},
		{"module.so", loadDir, "load"},
	} {
		source := filepath.Join(work, file.name)
		abi, err := inspectNative(source, info.Target, file.mode)
		if err != nil {
			return err
		}
		if file.mode == "load" && platform == "linux" {
			for _, lib := range abi.Libraries {
				if libc == "musl" && lib == "libc.so.6" || libc == "glibc" && strings.Contains(lib, "musl") {
					return fmt.Errorf("target libc %s conflicts with %s", libc, lib)
				}
			}
		}
		if err := copyGemFile(source, filepath.Join(file.dest, file.name)); err != nil {
			return err
		}
	}
	if err := writeAdapter(dst, info.Mode, symbol); err != nil {
		return err
	}
	license, err := os.ReadFile(filepath.Join(filepath.Dir(src), "LICENSE"))
	if err == nil {
		if err = os.WriteFile(filepath.Join(packageDir, "LICENSE"), license, 0644); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	manifest, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(packageDir, "gruby-extension.json"), manifest, 0644)
}

func extensionFlags(f *flag.FlagSet) *[]string {
	var paths []string
	f.Func("ext", "extension package, source gem or C file (repeatable)", func(path string) error {
		if path == "" {
			return fmt.Errorf("empty extension path")
		}
		paths = append(paths, path)
		return nil
	})
	return &paths
}

// Packages are trusted build inputs. The guest cannot add imports at runtime.
func attachExtensions(ctx context.Context, dir string, paths []string, log io.Writer) (string, error) {
	selected, err := nativeMode()
	if err != nil {
		return "", err
	}
	var packages []string
	gems := map[string]bool{}
	cgo := "0"
	load := false
	var imports, init strings.Builder
	fmt.Fprintf(&imports, "package internal\nimport (\n%q\n", runtimeModule+"/ext")
	seen := map[string]bool{}
	for i := 0; i < len(paths); i++ {
		src := paths[i]
		alias := fmt.Sprintf("ext%d", i)
		dest := filepath.Join(dir, "internal/grubybuild", alias)
		pkg := src
		if filepath.Ext(src) == ".gem" {
			opts := gemBuildOptions{sdk: gemSDK()}
			pkg = filepath.Join(dir, "_"+alias+".grubyext")
			if err := opts.build(ctx, pkg, []string{src}, log); err != nil {
				return "", err
			}
		} else if filepath.Ext(src) == ".c" {
			pkg = filepath.Join(dir, "_sources", alias)
			if err := os.MkdirAll(pkg, 0700); err != nil {
				return "", err
			}
			if err := compileExtension(ctx, []string{src}, pkg); err != nil {
				return "", err
			}
		}
		data, err := os.ReadFile(filepath.Join(pkg, "gruby-extension.json"))
		if err != nil {
			return "", err
		}
		var info extensionInfo
		if json.Unmarshal(data, &info) != nil || info.ABI != 1 {
			return "", fmt.Errorf("invalid gruby extension %s", src)
		}
		if info.SDK != "" && info.SDK != ext.SDKDigest() {
			return "", fmt.Errorf("%s was built against different SDK headers, rebuild it with gruby ext build", src)
		}
		if info.Libc != "" {
			libc, err := targetLibc()
			if err != nil {
				return "", err
			}
			if info.Libc != libc {
				return "", fmt.Errorf("%s requires %s", src, info.Libc)
			}
		}
		if info.Mode == "cruby-native" {
			return "", fmt.Errorf("%s bundles a host CRuby extension. Rebuild it with gruby ext build for the Wasm interpreter", src)
		}
		if info.Mode != "cruby-wasm" && info.Mode != "gem-sdk" && !featureName.MatchString(info.Name) {
			return "", fmt.Errorf("invalid gruby extension %s", src)
		}
		if info.Mode == "gem-sdk" {
			modules, err := stageGems(dir, pkg, selected, data, gems)
			if err != nil {
				return "", err
			}
			paths = append(paths, modules...)
			continue
		}
		if info.Mode == "cruby-wasm" {
			packages = append(packages, pkg)
			continue
		}
		if seen[info.Name] {
			return "", fmt.Errorf("duplicate extension %q", info.Name)
		}
		seen[info.Name] = true
		adapterDir := filepath.Join(pkg, "_go")
		if (info.Mode == "link" || info.Mode == "load") && selected != info.Mode {
			adapterDir = filepath.Join(pkg, "_"+selected)
			if _, err := os.Stat(filepath.Join(adapterDir, "adapter.go")); err != nil {
				return "", fmt.Errorf("%s: rebuild the native package to use GRUBYNATIVE=%s: %w", src, selected, err)
			}
			info.Mode = selected
			data, err = json.Marshal(info)
			if err != nil {
				return "", err
			}
		}
		switch info.Mode {
		case "link":
			cgo = "1"
		case "load":
			load = true
		case "wasm":
		default:
			return "", fmt.Errorf("invalid extension backend %q", info.Mode)
		}
		if info.Mode != "wasm" && info.Target != targetPlatform() {
			return "", fmt.Errorf("%s requires %s, building for %s", src, info.Target, targetPlatform())
		}
		if err := os.CopyFS(dest, os.DirFS(adapterDir)); err != nil {
			return "", err
		}
		if info.Mode == "link" || info.Mode == "load" {
			object := "module.o"
			if info.Mode == "load" {
				object = "module.so"
			}
			info.Native, err = inspectNative(filepath.Join(dest, object), info.Target, info.Mode)
			if err != nil {
				return "", fmt.Errorf("%s: incompatible native object: %w", src, err)
			}
			data, err = json.Marshal(info)
			if err != nil {
				return "", err
			}
		}
		notice := filepath.Join(dir, "licenses/extensions", info.Name)
		if err := os.MkdirAll(notice, 0700); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(notice, "gruby-extension.json"), data, 0600); err != nil {
			return "", err
		}
		license, err := os.ReadFile(filepath.Join(pkg, "LICENSE"))
		file := "LICENSE"
		if os.IsNotExist(err) {
			license = []byte("Missing license for " + info.Name)
			file = "REVIEW.txt"
		} else if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(notice, file), license, 0600); err != nil {
			return "", err
		}
		fmt.Fprintf(&imports, "%s %q\n", alias, runtimeModule+"/internal/grubybuild/"+alias)
		fmt.Fprintf(&init, "ext.Register(%q,%s.Open)\n", info.Name, alias)
	}
	if len(gems) > 0 {
		if err := enableSDKGems(dir, selected); err != nil {
			return "", err
		}
	}
	if len(packages) > 0 {
		if err := linkGemPackages(ctx, dir, packages, log); err != nil {
			return "", err
		}
		if len(seen) == 0 {
			return cgo, nil
		}
	}
	if load {
		if err := addLoader(dir); err != nil {
			return "", err
		}
	}
	return cgo, os.WriteFile(filepath.Join(dir, "internal/static.go"), []byte(imports.String()+")\nfunc init(){\n"+init.String()+"}\n"), 0600)
}

func addLoader(dir string) error {
	for file, suffix := range map[string]string{
		"go.mod": "\nrequire github.com/ebitengine/purego v0.11.3\n",
		"go.sum": "\ngithub.com/ebitengine/purego v0.11.3 h1:OB+JLpdm7ioymhyA+6s5kbb/uOuYycAgL8NNTFc5MLg=\ngithub.com/ebitengine/purego v0.11.3/go.mod h1:DCHPP08djqhNSoTfImcnHYQRZmd0qhakvrozqaEYhGQ=\n",
	} {
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, append(data, suffix...), 0600); err != nil {
			return err
		}
	}
	notice := filepath.Join(dir, "licenses/go/github.com/ebitengine/purego@v0.11.3")
	if err := os.MkdirAll(notice, 0700); err != nil {
		return err
	}
	data, err := adapters.ReadFile("adapters/purego-license.txt")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(notice, "LICENSE"), data, 0600)
}

// The run form accepts leading -ext options, leaving script arguments intact.
func hasExtensions(args []string) bool {
	return len(args) > 0 && (args[0] == "-ext" || strings.HasPrefix(args[0], "-ext=") || args[0] == "--ext" || strings.HasPrefix(args[0], "--ext="))
}

func runExtended(ctx context.Context, server bool, args []string, in *os.File, out, diag io.Writer) int {
	f := flag.NewFlagSet("run", flag.ContinueOnError)
	f.SetOutput(diag)
	paths := extensionFlags(f)
	var runtimeArgs []string
	var rails bool
	if server {
		f.BoolVar(&rails, "rails", false, "include Rails application inputs")
		for _, name := range append([]string{"addr", "data-dir", "env", "I", "db"}, rackLimits...) {
			f.Func(name, "Rack option", func(v string) error { runtimeArgs = append(runtimeArgs, "-"+name, v); return nil })
		}
	}
	if err := f.Parse(args); err != nil {
		return 2
	}
	var build []string
	if rails {
		build = append(build, "-rails")
	}
	for _, path := range *paths {
		build = append(build, "-ext", path)
	}
	args = f.Args()
	if !server {
		if len(args) == 0 {
			fmt.Fprintln(diag, "expected script after -ext")
			return 2
		}
		runtimeArgs = args[1:]
		args = args[:1]
	}
	return temporaryApp(ctx, runtimeArgs, in, out, diag, func(exe string) int {
		return buildApp(context.WithValue(ctx, reuseRunner{}, true), server, append(append(build, "-o", exe), args...), io.Discard, diag)
	})
}

func temporaryApp(ctx context.Context, args []string, in *os.File, out, diag io.Writer, build func(string) int) int {
	dir, err := os.MkdirTemp("", "gruby-run-")
	if err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	defer os.RemoveAll(dir)
	exe := filepath.Join(dir, "run")
	if status := build(exe); status != 0 {
		return status
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, diag
	if err := cmd.Run(); err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return e.ExitCode()
		}
		fmt.Fprintln(diag, err)
		return 1
	}
	return 0
}
