package gruby

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
)

var revisionID = regexp.MustCompile("^[a-f0-9]{40}$")
var repositoryName = regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_.-]*$")

// Map exact lockfile URLs to user-supplied repositories. No checkout, remote
// transport, or evaluation of the host gemspec is needed.
func (s snapshot) gitSource(ctx context.Context, url, rev string, submodules bool) error {
	var sources map[string]string
	name := strings.TrimSuffix(path.Base(url), ".git")
	if !revisionID.MatchString(rev) || !repositoryName.MatchString(name) {
		return fmt.Errorf("need a full git revision and repository basename")
	}
	if json.Unmarshal([]byte(os.Getenv("GRUBY_GIT_SOURCES")), &sources) != nil || sources[url] == "" {
		return fmt.Errorf("map locked git source %q to a trusted local repository in GRUBY_GIT_SOURCES", name)
	}
	return s.gitTree(ctx, sources, url, rev, "locked/bundler/gems/"+name+"-"+rev[:12]+"/", "", submodules, 0)
}

func (s snapshot) gitTree(ctx context.Context, sources map[string]string, key, rev, dest, prefix string, submodules bool, depth int) error {
	dir := sources[key]
	if dir == "" || !revisionID.MatchString(rev) || depth > 8 {
		return fmt.Errorf("missing or invalid pinned git source for %q", prefix)
	}

	run := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--no-replace-objects", "-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=", "GIT_TERMINAL_PROMPT=0")
		return cmd.Output()
	}
	hash, err := run("rev-parse", "--verify", rev+"^{commit}")
	if err != nil || strings.TrimSpace(string(hash)) != rev {
		return fmt.Errorf("missing pinned git commit %s", rev)
	}
	if submodules {
		entries, e := run("ls-tree", "-rz", rev)
		if e != nil {
			return e
		}
		for _, entry := range strings.Split(string(entries), "\x00") {
			meta, rel, ok := strings.Cut(entry, "\t")
			if !ok || !strings.HasPrefix(meta, "160000 commit ") {
				continue
			}
			if !fs.ValidPath(rel) {
				return fmt.Errorf("invalid gitlink path %q", rel)
			}
			if !strings.HasPrefix(prefix+rel+"/", "lib/") {
				continue
			}
			hash := strings.TrimPrefix(meta, "160000 commit ")
			if err := s.gitTree(ctx, sources, key+"#"+rel, hash, dest, prefix+rel+"/", true, depth+1); err != nil {
				return err
			}
		}
	}
	data, err := run("archive", "--format=tar", rev)
	if err != nil {
		return fmt.Errorf("archive %s: %w", rev, err)
	}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeDir || h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		if h.Typeflag != tar.TypeReg || !fs.ValidPath(h.Name) {
			return fmt.Errorf("invalid git dependency file %q", h.Name)
		}
		h.Name = prefix + h.Name
		if !strings.HasPrefix(h.Name, "lib/") && (strings.Contains(h.Name, "/") || !strings.HasSuffix(h.Name, ".gemspec") && !notice.MatchString(h.Name)) {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if err = s.add(dest+h.Name, b); err != nil {
			return err
		}
	}
}
