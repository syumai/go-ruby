package gruby

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func copyRuntime(src, dst string) error {
	for _, root := range []string{".", "internal", "rack", "ext", "licenses"} {
		err := fs.WalkDir(os.DirFS(src), root, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if name == "internal/gruby" || name == "internal/mod" || (root == "." && name != ".") {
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
