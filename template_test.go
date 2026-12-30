package ruby_test

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	ruby "github.com/syumai/go-ruby"
)

func TestTemplate(t *testing.T) {
	cfg := ruby.Config{Env: []string{"TEST_ENV=boot"}, Args: []string{"hello"}, LoadPaths: []string{"/lib"}, MaxMemoryBytes: 64 << 20, FS: fstest.MapFS{"lib/test_app.rb": {Data: []byte(`
 raise unless ENV.fetch("TEST_ENV")=="boot" && ARGV==["hello"]
 raise if File.exist?("/tmp/seen")
 File.write("/tmp/seen","yes")
 $file=File.open("/tmp/seen")
 at_exit { puts $file.read; $file.close }
 `)}}}
	tpl, err := ruby.NewTemplate(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Env[0] = "TEST_ENV=edited"
	open := func() *ruby.Session {
		s, e := tpl.NewSession(t.Context())
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { s.Close(context.Background()) })
		return s
	}
	a, b := open(), open()
	get := func(s *ruby.Session, code string) string {
		r, e := s.Eval(t.Context(), code)
		if e != nil || r.Exception != "" {
			t.Fatalf("%v %+v", e, r)
		}
		return r.Value
	}
	if get(a, `require "test_app"; rand(1<<128)`) == get(b, `require "test_app"; rand(1<<128)`) {
		t.Fatal("duplicate PRNG state")
	}
	get(a, `ENV['TEST_ENV']='changed'; $file.read; GC.start`)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, e := a.Eval(ctx, "loop{}"); e == nil {
		t.Fatal("missing interrupt")
	}
	if got := get(b, `ENV.fetch('TEST_ENV')`); got != "\"boot\"" {
		t.Fatal(got)
	}
	if r, e := b.Close(t.Context()); e != nil || strings.TrimSpace(r.Stdout) != "yes" {
		t.Fatal(e, r)
	}
	get(open(), `require 'test_app'`)
}
func BenchmarkTemplate(b *testing.B) {
	tpl, e := ruby.NewTemplate(b.Context(), ruby.Config{})
	if e != nil {
		b.Fatal(e)
	}
	for b.Loop() {
		s, e := tpl.NewSession(b.Context())
		if e != nil {
			b.Fatal(e)
		}
		if _, e = s.Close(b.Context()); e != nil {
			b.Fatal(e)
		}
	}
}

func TestTemplateRejectsUnsafeInputs(t *testing.T) {
	for _, c := range []ruby.Config{{Env: []string{"RUBYOPT=-rfoo"}}, {Env: []string{"RUBYLIB=/app"}}, {Stdin: strings.NewReader("shared")}, {MaxMemoryBytes: 1}} {
		if _, e := ruby.NewTemplate(t.Context(), c); e == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
}

func BenchmarkFreshSession(b *testing.B) {
	for b.Loop() {
		s, e := ruby.NewSession(b.Context(), ruby.Config{})
		if e != nil {
			b.Fatal(e)
		}
		if _, e = s.Close(b.Context()); e != nil {
			b.Fatal(e)
		}
	}
}

func TestRackPreloadBoundaries(t *testing.T) {
	const path = "vendor/rack-3.2.9/lib"
	files := fstest.MapFS{}
	for _, f := range []string{"rack.rb", "rack/builder.rb", "rack/urlmap.rb", "rack/constants.rb", "rack/version.rb"} {
		files[path+"/"+f] = &fstest.MapFile{Data: []byte("raise 'must not execute'")}
	}
	cfg := ruby.Config{FS: files, LoadPaths: []string{"/" + path}}
	check := func(c ruby.Config, want string) {
		t.Helper()
		if _, err := ruby.NewRackTemplate(t.Context(), c); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %q, got %v", want, err)
		}
	}
	check(cfg, "unverified")
	files[".gruby-bundle.rb"] = &fstest.MapFile{}
	check(cfg, "Bundler setup")
	cfg.Env = []string{"RUBYGEMS_GEMDEPS=/Gemfile"}
	check(cfg, "overrides")
	cfg.Env = nil
	cfg.DataDir = t.TempDir()
	check(cfg, "data mounts")
	cfg.DataDir = ""
	cfg.LoadPaths = nil
	check(cfg, "requires")
}
