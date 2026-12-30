package mod

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var specLine = regexp.MustCompile(`^    ([A-Za-z0-9_][A-Za-z0-9_.-]*) \(([0-9][A-Za-z0-9_.-]*)\)$`)

// ProjectPins keeps Bundler's original lock intact. For older locks, only
// use external digests for exact name/version pairs in GEM specs.
func ProjectPins(data, platform, skip, bundler string) ([]Pin, bool, error) {
	if strings.Contains(data, "\nCHECKSUMS\n") {
		pins, locked, err := Parse(data, platform, skip, bundler)
		if err == nil {
			err = routePins(data, pins)
		}
		return pins, locked, err
	}
	if !strings.Contains(data, "\nBUNDLED WITH\n") {
		return Parse(data, platform, skip, bundler)
	}
	path := os.Getenv("GRUBY_LOCK_PINS")
	if path == "" {
		return nil, true, fmt.Errorf("Gemfile.lock without CHECKSUMS needs GRUBY_LOCK_PINS")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, true, err
	}
	pins, err := legacyPins(data, strings.ReplaceAll(string(raw), "\r\n", "\n"), platform, skip, bundler)
	if err == nil {
		err = routePins(data, pins)
	}
	return pins, true, err
}

func legacyPins(lock, manifest, platform, skip, bundler string) ([]Pin, error) {
	type pair struct{ name, version string }
	hashes := map[pair]string{}
	for _, line := range strings.Split(manifest, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := pinLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("invalid external pin %q", line)
		}
		key := pair{m[1], m[2]}
		if _, found := hashes[key]; found {
			return nil, fmt.Errorf("duplicate external pin for %s %s", m[1], m[2])
		}
		hashes[key] = m[3]
	}
	specs, version, _ := strings.Cut(lock, "\nBUNDLED WITH\n")
	version = strings.TrimSpace(version)
	if sum := hashes[pair{"bundler", version}]; sum != "" {
		if bundler != "" && sum != bundler {
			return nil, fmt.Errorf("conflicting Bundler checksums")
		}
		bundler = sum
	}
	if !pinLine.MatchString("bundler " + version + " " + bundler) {
		return nil, fmt.Errorf("invalid BUNDLED WITH or missing Bundler checksum")
	}
	var pins strings.Builder
	section := ""
	remote := false
	for _, line := range strings.Split(specs, "\n") {
		if line != "" && line[0] != ' ' {
			section, remote = line, false
		}
		if section != "GEM" {
			continue
		}
		if strings.HasPrefix(line, "  remote: ") {
			remote = true
		}
		if !strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "      ") {
			continue
		}
		m := specLine.FindStringSubmatch(line)
		if m == nil || !remote {
			return nil, fmt.Errorf("invalid GEM spec or missing registry %q", line)
		}
		name, v := m[1], m[2]
		if excluded(name, skip) || !matchesPlatform(v, platform) {
			continue
		}
		sum := hashes[pair{name, v}]
		if sum == "" {
			return nil, fmt.Errorf("missing external checksum for %s %s", name, v)
		}
		fmt.Fprintln(&pins, name, v, sum)
	}
	fmt.Fprintln(&pins, "bundler", version, bundler)
	result, _, err := Parse(pins.String(), "", "", "")
	return result, err
}
