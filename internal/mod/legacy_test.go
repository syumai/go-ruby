package mod

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyProjectPins(t *testing.T) {
	const lock = "PATH\n  remote: vendor/path/local\n  specs:\n    local (1.0)\n\nGEM\n  remote: https://rubygems.org/\n  specs:\n    rack (3.2.9)\n      dep (~> 1)\n    dep (1.0)\n    dep (1.0-arm64-darwin)\n\nBUNDLED WITH\n   4.0.9\n"
	sum := strings.Repeat("a", 64)
	good := "rack 3.2.9 " + sum + "\ndep 1.0 " + sum + "\nbundler 4.0.9 " + sum + "\nrack 3.2.7 " + sum + "\n"
	file := filepath.Join(t.TempDir(), "pins")
	t.Setenv("GRUBY_LOCK_PINS", file)
	if err := os.WriteFile(file, []byte(good), 0600); err != nil {
		t.Fatal(err)
	}
	pins, locked, err := ProjectPins(lock, "ruby", "", "")
	if err != nil || !locked || len(pins) != 3 || pins[0].Key != "rack-3.2.9" || pins[1].Key != "dep-1.0" || pins[2].Key != "bundler-4.0.9" {
		t.Fatal(pins, locked, err)
	}
	for _, bad := range []string{
		strings.Replace(lock, "3.2.9", "3.2.8", 1),
		strings.Replace(lock, "4.0.9", "4.1.0", 1),
		strings.Replace(lock, "rubygems.org", "example.invalid", 1),
		strings.Replace(lock, "BUNDLED WITH", "CHECKSUMS\n  rack (3.2.9)\n\nBUNDLED WITH", 1),
	} {
		if _, _, err := ProjectPins(bad, "ruby", "", ""); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, _, err := ProjectPins(lock, "ruby", "", strings.Repeat("b", 64)); err == nil {
		t.Fatal("conflicting checksum accepted")
	}
	if _, err := legacyPins(lock, good+good, "ruby", "", ""); err == nil {
		t.Fatal("duplicate pins accepted")
	}
}
