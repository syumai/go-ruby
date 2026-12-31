package gruby

import (
	"archive/tar"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildPortable(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.rb"), []byte("puts ARGV.fetch(0)"), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dest, "standalone")
	var log bytes.Buffer
	if buildApp(t.Context(), false, []string{"-root", root, "-o", bin}, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), bin, "portable")
	cmd.Dir = dest
	cmd.Env = []string{"PATH="}
	if data, err := cmd.CombinedOutput(); err != nil || string(data) != "portable\n" {
		t.Fatal(err, string(data))
	}
}

func TestExtractRubyFiles(t *testing.T) {
	for _, name := range []string{"lib/a.rb", "lib/a.so", "app/assets/javascripts/demo.js", "app/assets/javascripts/private.yml", "lib/../../escape.rb"} {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0644, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		dest := t.TempDir()
		err := extractRubyFiles(dest, &b)
		if (err != nil) != strings.Contains(name, "..") {
			t.Fatal(name, err)
		}
		if err == nil {
			_, err = os.Stat(filepath.Join(dest, name))
			if (err == nil) != (name == "lib/a.rb" || name == "app/assets/javascripts/demo.js") {
				t.Fatal(name, err)
			}
		}
	}
}

func TestMinitestNotice(t *testing.T) {
	const notice = "== LICENSE:\n\n(The MIT License)\n"
	data := "description\n" + notice
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	if err := w.WriteHeader(&tar.Header{Name: "README.rdoc", Typeflag: tar.TypeReg, Size: int64(len(data))}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "minitest-5.25.5")
	if err := extractRubyFiles(dir, &b); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
	if err != nil || string(got) != notice {
		t.Fatal(string(got), err)
	}
}

func TestRailsEngineFiles(t *testing.T) {
	for name, want := range map[string]bool{
		"sig/types/user.rbs": true, "sig/manifest.yaml": true,
		"sig/credentials.yml": false, "sig/helper.rb": false,
		"app/models/article.rb": true, "app/jobs/export_job.rb": true,
		"app/views/posts/show.html.erb": true, "app/controllers/posts_controller.rb": true,
		"config/routes.rb": true, "config/locales/ja.yml": true,
		"db/migrate/01_posts.rb": true, "config/master.key": false,
		"config/database.yml": false, "config/credentials.yml.enc": false,
		"app/views/.env": false, "app/assets/javascripts/private.yml": false,
		"app/controllers/helper.so": false, "lib/private.bundle": false,
	} {
		if dependencyFile(name) != want {
			t.Errorf("unexpected packaging decision for %q", name)
		}
	}
}

func TestGemHomeScripts(t *testing.T) {
	var archive bytes.Buffer
	w := tar.NewWriter(&archive)
	scripts := map[string]string{
		"exe/rake":     "#!/usr/bin/env ruby\n" + strings.Repeat("puts :hello\n", 60),
		"bin/direct":   "#!/usr/bin/ruby -w\n",
		"exe/shell":    "#!/bin/sh\n",
		"bin/native":   "\x7fELF",
		"bin/tool.so":  "#!/usr/bin/ruby\n",
		"exe/sub/tool": "#!/usr/bin/ruby\n",
	}
	for name, body := range scripts {
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0755, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	for _, home := range []bool{false, true} {
		dir := t.TempDir()
		if err := selectRubyFiles(dir, bytes.NewReader(archive.Bytes()), home, writeGemFile); err != nil {
			t.Fatal(err)
		}
		for name, body := range scripts {
			file := filepath.Join(dir, name)
			info, err := os.Stat(file)
			if !home || (name != "exe/rake" && name != "bin/direct") {
				if !os.IsNotExist(err) {
					t.Errorf("unexpected script %s, gem home %t: %v", name, home, err)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(file)
			if err != nil || string(data) != body || info.Mode()&0111 != 0 {
				t.Errorf("script %s: mode %v, error %v", name, info.Mode(), err)
			}
		}
	}
}
