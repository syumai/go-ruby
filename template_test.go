package ruby_test

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	ruby "github.com/syumai/go-ruby"
	"github.com/syumai/go-ruby/ext"
)

func TestTemplate(t *testing.T) {
	cfg := ruby.Config{Env: []string{"TEST_ENV=boot"}, Args: []string{"hello"}, LoadPaths: []string{"/lib"}, MaxMemoryBytes: 128 << 20, FS: fstest.MapFS{"lib/test_app.rb": {Data: []byte(`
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

// A restored heap must see live wall time and a new WASI monotonic
// epoch. Bound the guest measurements with host samples, not fixed timeouts.
func TestTemplateClocks(t *testing.T) {
	tpl, err := ruby.NewTemplate(t.Context(), ruby.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		start := time.Now()
		s, err := tpl.NewSession(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		read := func(expr string) int64 {
			t.Helper()
			r, err := s.Eval(t.Context(), expr)
			if err != nil || r.Exception != "" {
				t.Fatalf("%v %+v", err, r)
			}
			n, err := strconv.ParseInt(r.Value, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
		wall := read("Process.clock_gettime(Process::CLOCK_REALTIME, :nanosecond)")
		if wall < start.UnixNano() || wall > time.Now().UnixNano() {
			t.Errorf("stale wall time %d", wall)
		}
		const mono = "Process.clock_gettime(Process::CLOCK_MONOTONIC, :nanosecond)"
		first, second := read(mono), read(mono)
		if first < 0 || second < first || second > time.Since(start).Nanoseconds() {
			t.Errorf("unexpected monotonic samples %d, %d", first, second)
		}
		if _, err := s.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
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
	files["lib/rack/builder.rb"] = &fstest.MapFile{Data: []byte("raise 'must not execute'")}
	cfg.LoadPaths = []string{"/lib", "/" + path}
	check(cfg, "shadows")
	cfg.LoadPaths = []string{"/" + path, "/lib"}
	check(cfg, "unverified")
	files[".gruby-bundle.rb"] = &fstest.MapFile{}
	check(cfg, "Bundler setup")
	cfg.Env = []string{"RUBYGEMS_GEMDEPS=/Gemfile"}
	check(cfg, "overrides")
	cfg.Env = nil
	cfg.DataDir = t.TempDir()
	check(cfg, "Bundler setup")
	cfg.DataDir = ""
	cfg.LoadPaths = nil
	check(cfg, "requires")
}

type templateProbe struct{ closed bool }

func (p *templateProbe) Invoke(i int32, in, out []byte) int32 {
	if i == -1 {
		return int32(copy(out, "TemplateProbe.ping/0\x00"))
	}
	return -1
}
func (p *templateProbe) Close() { p.closed = true }

func TestTemplateNativeBoundary(t *testing.T) {
	// Factories are registered for the lifetime of a generated program.
	// Keep this registration out of other tests in the same executable.
	if os.Getenv("GRUBY_TEMPLATE_PROBE") != "1" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestTemplateNativeBoundary$")
		cmd.Env = append(os.Environ(), "GRUBY_TEMPLATE_PROBE=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return
	}
	var modules []*templateProbe
	ext.Register("template_probe", func() ext.Module {
		p := new(templateProbe)
		modules = append(modules, p)
		return p
	})
	tpl, err := ruby.NewTemplate(t.Context(), ruby.Config{})
	if err != nil || len(modules) != 0 {
		t.Fatal("boot opened a module", err, len(modules))
	}
	first, err := tpl.NewSession(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	second, err := tpl.NewSession(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(modules) != 2 || modules[0] == modules[1] {
		t.Fatal("expected two separate modules")
	}
	if _, err := first.Close(t.Context()); err != nil || !modules[0].closed || modules[1].closed {
		t.Fatal("first close", err)
	}
	if _, err := second.Close(t.Context()); err != nil || !modules[1].closed {
		t.Fatal("second close", err)
	}
}
