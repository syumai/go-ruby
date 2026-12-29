package gruby

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitSubmodule(t *testing.T) {
	if _, e := exec.LookPath("git"); e != nil {
		t.Skip("git unavailable")
	}
	git := func(dir string, args ...string) string {
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "-c", "commit.gpgsign=false"}, args...)...)
		b, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	sub, repo := t.TempDir(), t.TempDir()
	for _, d := range []string{sub, repo} {
		git(d, "init", "-q")
	}
	if e := os.WriteFile(filepath.Join(sub, "feature.rb"), []byte("v1"), 0600); e != nil {
		t.Fatal(e)
	}
	git(sub, "add", "feature.rb")
	git(sub, "commit", "-qm", "one")
	git(repo, "update-index", "--add", "--cacheinfo", "160000,"+git(sub, "rev-parse", "HEAD")+",lib/sub")
	git(repo, "commit", "-qm", "parent")
	rev := git(repo, "rev-parse", "HEAD")
	const url = "https://example.invalid/repo.git"
	b, _ := json.Marshal(map[string]string{url: repo, url + "#lib/sub": sub})
	t.Setenv("GRUBY_GIT_SOURCES", string(b))
	if e := os.WriteFile(filepath.Join(sub, "feature.rb"), []byte("v2"), 0600); e != nil {
		t.Fatal(e)
	}
	git(sub, "commit", "-qam", "two")
	s := snapshot{}
	if e := s.gitSource(t.Context(), url, rev, true); e != nil {
		t.Fatal(e)
	}
	if string(s["locked/bundler/gems/repo-"+rev[:12]+"/lib/sub/feature.rb"]) != "v1" {
		t.Fatal(s)
	}
}
