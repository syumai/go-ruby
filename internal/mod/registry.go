package mod

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"
)

const publicRegistry = "https://rubygems.org/"

// Never use a network destination from an application without host approval.
// Each additional registry needs its own GEM section with an unambiguous remote.
func routePins(lock string, pins []Pin) error {
	allowed := map[string]bool{publicRegistry: true}
	for _, base := range strings.Fields(os.Getenv("GRUBY_GEM_REGISTRIES")) {
		u, err := url.Parse(base)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || strings.ContainsAny(base, "#%") || !strings.HasSuffix(base, "/") || (u.Path != "/" && path.Clean(u.Path)+"/" != u.Path) {
			return fmt.Errorf("GRUBY_GEM_REGISTRIES needs HTTPS base URLs ending in / without credentials, queries or fragments")
		}
		allowed[base] = true
	}
	sources := map[string]string{}
	inGem := false
	base := ""
	for _, line := range strings.Split(lock, "\n") {
		if line != "" && line[0] != ' ' {
			inGem = line == "GEM"
			base = ""
		}
		if !inGem {
			continue
		}
		if remote, ok := strings.CutPrefix(line, "  remote: "); ok {
			if !allowed[remote] {
				return fmt.Errorf("unapproved GEM remote, check GRUBY_GEM_REGISTRIES")
			}
			if base != "" {
				return fmt.Errorf("ambiguous GEM section with multiple remotes")
			}
			base = remote
		}
		if m := specLine.FindStringSubmatch(line); m != nil {
			key := m[1] + "-" + m[2]
			if base == "" || sources[key] != "" {
				return fmt.Errorf("missing or ambiguous registry for %s", key)
			}
			sources[key] = base
		}
	}
	_, version, _ := strings.Cut(lock, "BUNDLED WITH\n")
	bundler := "bundler-" + strings.TrimSpace(version)
	for i, p := range pins {
		base := sources[p.Key]
		if base == "" && p.Key != bundler {
			return fmt.Errorf("no GEM source for %s", p.Key)
		}
		if base != "" && base != publicRegistry {
			pins[i].registry = base
		}
	}
	return nil
}
