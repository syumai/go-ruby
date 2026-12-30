package mod

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinSelection(t *testing.T) {
	digest := strings.Repeat("a", 64)
	data := fmt.Sprintf("GEM\n\nCHECKSUMS\n  a (1.0) sha256=%s\n  b (2.0) sha256=%s\n  c (3.0-arm64-darwin) sha256=%s\n\nBUNDLED WITH\n   4.0.9\n", digest, digest, digest)
	pins, locked, err := Parse(data, "arm64-darwin", "b", digest)
	if err != nil || !locked || len(pins) != 3 || pins[1].Key != "c-3.0-arm64-darwin" || pins[2].Key != "bundler-4.0.9" {
		t.Fatal(pins, err)
	}
	if _, _, err := Parse("a 1.0", "", "", ""); err == nil {
		t.Fatal("accepted unpinned version")
	}
}

func TestOfflineVerification(t *testing.T) {
	dir := t.TempDir()
	pin := Pin{Key: "a-1", digest: fmt.Sprintf("%x", sha256.Sum256([]byte("valid")))}
	for _, value := range []string{"", "invalid", "valid"} {
		if value != "" {
			if err := os.WriteFile(filepath.Join(dir, "a-1.gem"), []byte(value), 0600); err != nil {
				t.Fatal(err)
			}
		}
		_, err := fetchGem(context.Background(), nil, pin, dir, true)
		if (err == nil) != (value == "valid") {
			t.Fatal(value, err)
		}
	}
}
