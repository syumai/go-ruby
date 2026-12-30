package gruby

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServe(t *testing.T) {
	root := t.TempDir()
	for name, src := range map[string]string{
		"vendor/demo/lib/rack.rb":         "module Rack; end",
		"vendor/demo/lib/rack/builder.rb": "class Rack::Builder; def self.parse_file(path); eval(File.read(path)); end; end",
		"site/config.ru":                  `->(env){[200,{'content-type'=>'text/plain'},[ENV.fetch('NAME')+env['PATH_INFO']]]}`,
	} {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("NAME", "hello")
	t.Setenv("GRUBY_WORKERS", "0")
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	r, w := io.Pipe()
	defer r.Close()
	var diag bytes.Buffer
	done := make(chan int, 1)
	go func() {
		status := serve(ctx, []string{"-workers", "1", "-root", root, "-I", "/vendor/*/lib", "-env", "NAME", "-addr", "127.0.0.1:0", "/site/config.ru"}, w, &diag)
		w.Close()
		done <- status
	}()
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		t.Fatal(<-done, diag.String())
	}
	client := http.Client{Timeout: 10 * time.Second}
	res, err := client.Get("http://" + scanner.Text() + "/world")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || string(data) != "hello/world" {
		t.Fatal(err, string(data))
	}
	cancel()
	if code := <-done; code != 0 {
		t.Fatal(code, diag.String())
	}
}

func TestRackLimits(t *testing.T) {
	t.Setenv("GRUBY_WORKERS", "3")
	t.Setenv("GRUBY_MAX_MEMORY", "67108864")
	t.Setenv("GRUBY_MAX_REQUESTS", "2")
	if got := strings.Join(rackEnv(), " "); got != "-workers 3 -max-requests 2 -max-memory 67108864" {
		t.Fatal(got)
	}
	for _, args := range [][]string{{"-workers", "0"}, {"-max-requests", "-1"}, {"-max-memory", "-2"}} {
		if serve(t.Context(), args, io.Discard, io.Discard) != 2 {
			t.Fatal(args)
		}
		if buildApp(t.Context(), true, args, io.Discard, io.Discard) != 2 {
			t.Fatal(args)
		}
	}
}

func TestInvalidJobSettings(t *testing.T) {
	t.Setenv("GRUBY_INBOX_TOKEN", "")
	for _, args := range [][]string{
		{"-jobs", "-1"},
		{"-jobs", "100", "-workers", "2"},
		{"-jobs", "100", "-max-requests", "2"},
		{"-inbox-port", "1234"},
		{"-jobs", "100", "-inbox-port", "1234"},
	} {
		var diag bytes.Buffer
		if serve(t.Context(), args, io.Discard, &diag) != 2 || !strings.Contains(diag.String(), "invalid job") {
			t.Errorf("expected invalid job flags for %q: %s", args, diag.String())
		}
	}
}
