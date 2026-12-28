// Package ext provides the gruby C extension SDK and module entry table.
package ext

import (
	"embed"
	"os"
	"path/filepath"
)

//go:embed sdk/include/ruby.h sdk/entry.c
var sdk embed.FS

// WriteSDK writes the header and entry adapter used by gruby ext build.
func WriteSDK(dir string) error {
	for _, file := range []string{"include/ruby.h", "entry.c"} {
		b, err := sdk.ReadFile("sdk/" + file)
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0644); err != nil {
			return err
		}
	}
	return nil
}
