package gruby

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// Only include Rails runtime inputs. Database contents, credentials and
// writable directories stay outside the executable.
func stageRails(src fs.FS, s snapshot) error {
	if _, err := fs.Stat(src, "config/application.rb"); err != nil {
		return fmt.Errorf("Rails application: %w", err)
	}
	for _, dir := range []string{"app", "config", "db", "public"} {
		if _, err := fs.Stat(src, dir); os.IsNotExist(err) {
			continue
		}
		err := fs.WalkDir(src, dir, func(n string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && !d.Type().IsRegular() {
				return fmt.Errorf("invalid Rails input %q", n)
			}
			if strings.HasPrefix(d.Name(), ".") && n != "public/assets/.manifest.json" && !strings.HasPrefix(n, "public/assets/.sprockets-manifest-") {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			if !railsFile(n) {
				return nil
			}
			data, err := fs.ReadFile(src, n)
			if err != nil {
				return err
			}
			return s.add(n, data)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func railsFile(n string) bool {
	switch n {
	case "config/application.rb", "config/boot.rb", "config/environment.rb", "config/database.yml",
		"config/storage.yml", "config/cable.yml", "config/cache.yml", "config/queue.yml",
		"config/puma.rb", "db/schema.rb", "db/seeds.rb":
		return true
	}
	if strings.HasPrefix(n, "config/environments/") && path.Ext(n) == ".rb" {
		return true
	}
	if strings.HasPrefix(n, "public/") || strings.HasPrefix(n, "app/assets/") || strings.HasPrefix(n, "app/javascript/") {
		switch path.Ext(n) {
		case ".css", ".js", ".mjs", ".png", ".webp", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".woff", ".woff2", ".ttf", ".html", ".webmanifest":
			return true
		case ".json":
			return n == "public/assets/.manifest.json" || strings.HasPrefix(n, "public/assets/.sprockets-manifest-")
		}
		return n == "public/robots.txt"
	}
	return engineFile(n)
}
