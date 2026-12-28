// Package ext provides the gruby C extension SDK and module entry table.
package ext

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed sdk/include sdk/entry.c
var sdk embed.FS

// WriteSDK writes headers and the entry adapter used by gruby ext build.
func WriteSDK(dir string) error {
	return fs.WalkDir(sdk, "sdk", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := sdk.ReadFile(name)
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, name[len("sdk/"):])
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0644)
	})
}
