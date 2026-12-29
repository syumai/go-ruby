package gruby

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProject(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	write := func(name, code string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(code), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(".env", "secret")
	write("lib/answer.rb", "ANSWER = 42")
	write("demo.rb", "require_relative 'lib/answer'; raise if File.exist?('/.env'); puts [ANSWER, ARGV.first]")
	write("test/answer_test.rb", "require 'answer'; raise unless ANSWER == 42; puts :passed")
	write("test/nested/fail_test.rb", "exit 7")
	for _, tt := range []struct {
		args   []string
		status int
		want   string
	}{
		{[]string{"run", "demo.rb", "-arg"}, 0, "42\n-arg\n"},
		{[]string{"run", "-e", "puts 6*7"}, 0, "42\n"},
		{[]string{"test"}, 7, "passed\n"},
		{[]string{"test", "test/answer_test.rb"}, 0, "passed\n"},
		{[]string{"test", "../private.rb"}, 1, ""},
		{[]string{"build", "-o", "demo.rb", "demo.rb"}, 1, ""},
	} {
		var out, diag bytes.Buffer
		status := Run(t.Context(), tt.args, os.Stdin, &out, &diag)
		if status != tt.status || out.String() != tt.want {
			t.Errorf("%v: status %d stdout %q stderr %s", tt.args, status, out.String(), diag.String())
		}
	}
}

func TestCompiledTests(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("sample.rb", []byte("puts :standalone; exit 5"), 0600); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if Run(t.Context(), []string{"test", "-c", "-o", "checks", "sample.rb"}, os.Stdin, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	if err := os.Remove("sample.rb"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "./checks")
	cmd.Env = []string{"PATH="}
	data, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState.ExitCode() != 5 || strings.TrimSpace(string(data)) != "standalone" {
		t.Fatal(err, string(data))
	}
}

func TestDownloadOnly(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GRUBY_OFFLINE", "1")
	t.Setenv("GRUBY_GEM_CACHE", ".")
	// The cache command verifies bytes, without opening or extracting a tar.
	data := []byte("test archive")
	for name, content := range map[string][]byte{"gems.txt": []byte(fmt.Sprintf("demo 1 %x\n", sha256.Sum256(data))), "demo-1.gem": data} {
		if err := os.WriteFile(name, content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var log bytes.Buffer
	if download(t.Context(), nil, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	if err := os.WriteFile("demo-1.gem", []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if download(t.Context(), nil, &log, &log) == 0 || !strings.Contains(log.String(), "SHA-256 mismatch") {
		t.Fatal(log.String())
	}
}

func TestListInputs(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, src := range map[string]string{"main.rb": "42", ".env": "secret", "old-server": "binary"} {
		if err := os.WriteFile(name, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var out, diag bytes.Buffer
	if code := Run(t.Context(), []string{"build", "-list", "main.rb"}, os.Stdin, &out, &diag); code != 0 {
		t.Fatal(diag.String())
	}
	if !strings.Contains(out.String(), "2\t\"main.rb\"") || strings.Contains(out.String(), ".env") || strings.Contains(out.String(), "old-server") {
		t.Fatal(out.String())
	}
	if _, e := os.Stat("main"); !os.IsNotExist(e) {
		t.Fatal("unexpected executable")
	}
	out.Reset()
	if code := Run(t.Context(), []string{"build", "-list", "-root", ".", "main.rb"}, os.Stdin, &out, &diag); code != 0 || !strings.Contains(diag.String(), ".env") {
		t.Fatal(diag.String())
	}
}

func TestIsolatedExit(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, src := range map[string]string{"a.rb": "A=1; at_exit { exit 7 }", "b.rb": "puts :isolated unless defined?(A)"} {
		if err := os.WriteFile(name, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var out, diag bytes.Buffer
	if code := Run(t.Context(), []string{"test", "-isolate", "a.rb", "b.rb"}, os.Stdin, &out, &diag); code != 7 || out.String() != "isolated\n" {
		t.Fatal(code, out.String(), diag.String())
	}
}
