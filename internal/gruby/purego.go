package gruby

import (
	"archive/zip"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Stage a separate Go module so the linker cannot pull the default reactor
// or a lockfile-specific reactor into a purego executable.
func stagePureGo(src, dst string) error {
	if _, err := os.Stat(filepath.Join(src, "internal/internal/wasm2go")); !os.IsNotExist(err) {
		return fmt.Errorf("-purego requires standard gruby, custom extension builds are unsupported")
	}
	manifest, err := os.ReadFile(filepath.Join(src, "licenses/extensions.lock"))
	if err != nil {
		return err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		gem, _, _ := strings.Cut(line, " ")
		switch gem {
		case "bcrypt", "msgpack", "sqlite3", "racc":
		default:
			return fmt.Errorf("-purego has no replacement for extension %q", gem)
		}
	}
	profile := filepath.Join(src, "_purego")
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	if err := os.CopyFS(dst, os.DirFS(profile)); err != nil {
		return fmt.Errorf("stage purego profile: %w", err)
	}
	for _, ext := range []string{"mod", "sum"} {
		if err := os.Rename(filepath.Join(dst, "profile."+ext), filepath.Join(dst, "go."+ext)); err != nil {
			return err
		}
	}
	if err := copyRuntime(src, dst, true); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dst, "licenses/extensions.lock"), nil, 0600); err != nil {
		return err
	}
	boot, err := os.ReadFile(filepath.Join(profile, "internal/bootstrap.rb"))
	if err != nil {
		return err
	}
	session := filepath.Join(dst, "internal/compat/session.rb")
	data, err := os.ReadFile(session)
	if err != nil {
		return err
	}
	if err = os.WriteFile(session, append(data, boot...), 0600); err != nil {
		return err
	}
	return portableLibrary(src, dst)
}

func portableLibrary(src, dst string) error {
	library, err := zip.OpenReader(filepath.Join(src, "internal/stdlib.zip"))
	if err != nil {
		return err
	}
	defer library.Close()
	f, err := os.Create(filepath.Join(dst, "internal/stdlib.zip"))
	if err != nil {
		return err
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for _, file := range library.File {
		name, _, _ := strings.Cut(file.Name, "/")
		switch strings.TrimSuffix(name, ".rb") {
		case "bcrypt", "msgpack", "sqlite3", "specifications":
			continue
		}
		if err := w.Copy(file); err != nil {
			return err
		}
	}
	return w.Close()
}

func copyRuntime(src, dst string, pure bool) error {
	for _, root := range []string{".", "internal", "rack", "ext", "licenses"} {
		err := fs.WalkDir(os.DirFS(src), root, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if pure {
				// The portable profile supplies its own copies or omits these.
				switch name {
				case "internal/compat/sqlite3", "licenses/native", "licenses/sqlite3", "licenses/msgpack", "licenses/go/github.com/syumai":
					return fs.SkipDir
				case "internal/stdlib.zip", "internal/extensions.go", "licenses/REACTOR.md", "licenses/extensions.lock", "go.mod", "go.sum", "ruby.sha256":
					return nil
				}
			}
			if d.IsDir() {
				if name == "internal/gruby" || (root == "." && name != ".") {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(name, "_test.go") {
				return nil
			}
			if root == "." && !strings.HasSuffix(name, ".go") && !strings.HasPrefix(name, "LICENSE") {
				switch name {
				case "go.mod", "go.sum", "ruby.sha256", "DISTRIBUTION.md":
				default:
					return nil
				}
			}
			target := filepath.Join(dst, name)
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				return err
			}
			data, err := os.ReadFile(filepath.Join(src, name))
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, 0600)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
