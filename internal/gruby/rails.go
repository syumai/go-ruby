package gruby

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
)

var railsEnvName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Only include Rails runtime inputs. Keys always stay outside the executable.
func stageRails(src fs.FS, s snapshot) error {
	if _, err := fs.Stat(src, "config/application.rb"); err != nil {
		return fmt.Errorf("Rails application: %w", err)
	}
	var credentials string
	if env := os.Getenv("GRUBY_RAILS_CREDENTIALS"); env != "" {
		if !railsEnvName.MatchString(env) {
			return fmt.Errorf("invalid Rails credentials environment")
		}
		credentials = "config/credentials/" + env + ".yml.enc"
		if _, err := fs.Stat(src, credentials); os.IsNotExist(err) {
			credentials = "config/credentials.yml.enc"
		}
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
			if n != credentials && !railsFile(n) {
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
	if credentials != "" {
		if _, ok := s[credentials]; !ok {
			return fmt.Errorf("missing encrypted credentials %s", credentials)
		}
	}
	return nil
}

func railsFile(n string) bool {
	switch n {
	case "config/application.rb", "config/boot.rb", "config/environment.rb", "config/database.yml",
		"config/storage.yml", "config/cable.yml", "config/cache.yml", "config/queue.yml",
		"config/puma.rb", "config/importmap.rb", "config/recurring.yml",
		"db/cache_schema.rb", "db/queue_schema.rb", "db/cable_schema.rb", "db/schema.rb", "db/seeds.rb":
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

// System zoneinfo is absent on WASI. A stock Gemfile limits tzinfo-data
// to Windows and JRuby, so supply it outside the frozen bundle if needed.
const railsZoneData = "tzinfo-data 1.2026.6 fefda3d5a0f26730d7464f2853ceb021cb2eb1f1f504da2108ea1ce5d5309670"

func (s snapshot) railsBundle(ctx context.Context) error {
	var tz, data bool
	for name := range s {
		if strings.HasPrefix(name, "locked/gems/") {
			tz = tz || strings.HasSuffix(name, "/lib/tzinfo.rb")
			data = data || strings.HasSuffix(name, "/lib/tzinfo/data.rb")
		}
	}
	if tz && !data {
		if err := s.vendorGems(ctx, railsZoneData); err != nil {
			return err
		}
	}
	s[".gruby-bundle.rb"] = append(s[".gruby-bundle.rb"], "\nrequire 'gruby_rails'\n"...)
	return nil
}
