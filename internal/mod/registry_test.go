package mod

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryRouting(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/team/gems/private-1.gem":
			fmt.Fprint(w, "valid")
		case "/team/gems/moved-1.gem":
			http.Redirect(w, r, "/team/gems/private-1.gem", 302)
		default:
			t.Errorf("unexpected URL %s", r.URL)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	base := server.URL + "/team/"
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("valid")))
	lock := fmt.Sprintf("GEM\n  remote: %s\n  specs:\n    private (1)\n\nGEM\n  remote: https://rubygems.org/\n  specs:\n    public (1)\n\nCHECKSUMS\n  private (1) sha256=%s\n  public (1) sha256=%s\n\nBUNDLED WITH\n   4.0.9\n", base, hash, hash)
	for _, bad := range []string{"", server.URL + "/", "http://localhost/", "https://user:pass@example.org/", "https://example.org/x/../", "https://example.org/?x=/"} {
		t.Setenv("GRUBY_GEM_REGISTRIES", bad)
		if _, _, err := ProjectPins(lock, "ruby", "", hash); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	t.Setenv("GRUBY_GEM_REGISTRIES", base)
	for _, bad := range []string{strings.Replace(lock, base, base+"\n  remote: "+publicRegistry, 1), strings.Replace(lock, "    public", "    private", 1), strings.Replace(lock, "    private", "    missing", 1)} {
		if _, _, err := ProjectPins(bad, "ruby", "", hash); err == nil {
			t.Fatal("ambiguous source")
		}
	}
	pins, _, err := ProjectPins(lock, "ruby", "", hash)
	if err != nil || len(pins) != 3 || pins[0].registry != base || pins[1].registry != "" || pins[2].registry != "" {
		t.Fatal(pins, err)
	}
	cache := t.TempDir()
	if err := os.WriteFile(filepath.Join(cache, "private-1.gem"), []byte("unrelated"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, offline := range []bool{false, true} {
		if _, err := fetchGem(t.Context(), server.Client(), pins[0], cache, offline); err != nil {
			t.Fatal(err)
		}
	}
	moved := pins[0]
	moved.Key = "moved-1"
	if _, err := fetchGem(t.Context(), server.Client(), moved, cache, false); err == nil {
		t.Fatal("followed redirect")
	}
	legacy, _, _ := strings.Cut(lock, "CHECKSUMS")
	file := filepath.Join(cache, "pins")
	if err := os.WriteFile(file, []byte("private 1 "+hash+"\npublic 1 "+hash+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GRUBY_LOCK_PINS", file)
	pins, _, err = ProjectPins(legacy+"BUNDLED WITH\n   4.0.9\n", "ruby", "", hash)
	if err != nil || len(pins) != 3 || pins[0].registry != base || pins[1].registry != "" {
		t.Fatal(pins, err)
	}
}
