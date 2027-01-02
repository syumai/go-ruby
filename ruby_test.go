package ruby_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	ruby "github.com/syumai/go-ruby"
)

func session(t *testing.T) *ruby.Session {
	t.Helper()
	s, err := ruby.NewSession(t.Context(), ruby.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(context.Background()) })
	return s
}

func TestSession(t *testing.T) {
	s, other := session(t), session(t)
	ctx := t.Context()
	r, err := s.Eval(ctx, `x = 40; puts "こんにちは"; warn "err"; x`)
	if err != nil || r.Value != "40" || r.Stdout != "こんにちは\n" || r.Stderr != "err\n" {
		t.Fatal(r, err)
	}
	for _, code := range []string{"if", `raise "oops"`} {
		r, err = s.Eval(ctx, code)
		if err != nil || r.Exception == "" || r.Stdout != "" || r.Stderr != "" {
			t.Fatal(r, err)
		}
	}
	r, err = other.Eval(ctx, "defined?(x)")
	if err != nil || r.Value != "nil" {
		t.Fatal(r, err)
	}
	r, err = s.Eval(ctx, `GC.start; require 'json'; JSON.parse(JSON.generate([x,2])).sum`)
	if err != nil || r.Value != "42" {
		t.Fatal(r, err)
	}
	r, err = s.Eval(ctx, `at_exit {puts "done"}; exit 7`)
	if err != nil || !r.Exited || r.Status != 7 {
		t.Fatal(r, err)
	}
	r, err = s.Close(ctx)
	if err != nil || r.Stdout != "done\n" {
		t.Fatal(r, err)
	}
	if _, err = s.Eval(ctx, "1"); !errors.Is(err, ruby.ErrClosed) {
		t.Fatal(err)
	}
}

func TestRun(t *testing.T) {
	r, err := ruby.Run(t.Context(), `puts [ARGV.first,ENV["A"],STDIN.gets.chomp].join(":"); o=Object.new; def o.inspect; raise; end; o`, ruby.Config{Args: []string{"#{1}"}, Stdin: strings.NewReader("hello\n"), Env: []string{"A=JP"}})
	if err != nil || r.Status != 0 || r.Stdout != "#{1}:JP:hello\n" {
		t.Fatal(r, err)
	}
}

func TestConcurrentEval(t *testing.T) {
	s := session(t)
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			r, err := s.Eval(t.Context(), "x ||= 0; x += 1")
			if err != nil || r.Exception != "" {
				t.Error(r, err)
			}
		})
	}
	group.Wait()
	if r, err := s.Eval(t.Context(), "x"); err != nil || r.Value != "8" {
		t.Fatal(r, err)
	}
}

func TestDeadline(t *testing.T) {
	s := session(t)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := s.Eval(ctx, "loop {}"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if _, err := s.Eval(t.Context(), "1"); !errors.Is(err, ruby.ErrClosed) {
		t.Fatal(err)
	}
}

func TestGuestLinks(t *testing.T) {
	s := session(t)
	r, err := s.Eval(t.Context(), `
		checks = Object.new.extend(FileTest)
		raise if checks.respond_to?(:exist?) || checks.respond_to?(:directory?)
		raise if checks.send(:exist?, "") || checks.send(:directory?, "")
		[File, FileTest].each do |api|
			raise if api.exist?("") || api.directory?("")
			raise unless api.exist?(".") && api.directory?(".")
		end
		File.symlink("dest", "/tmp/link")
		raise unless File.symlink?("/tmp/link") && !File.exist?("/tmp/link")
		raise unless File.readlink("/tmp/link") == "dest"
		File.write("/tmp/dest", "hello")
		raise unless File.read("/tmp/link") == "hello"
		File.unlink("/tmp/link")
		File.read("/tmp/dest")
	`)
	if err != nil || r.Exception != "" || r.Value != `"hello"` {
		t.Fatal(r, err)
	}
}

func TestWASIFileOperations(t *testing.T) {
	r, err := session(t).Eval(t.Context(), `
File.open("/tmp/metadata", "w") do |file|
  before = file.stat
  raise unless file.chown(before.uid, before.gid) == 0
  raise unless file.chmod(before.mode) == 0
  begin
    file.chown(before.uid + 1, before.gid)
    raise "owner change silently accepted"
  rescue Errno::ENOTSUP, Errno::ENOSYS
  end
  begin
    file.chmod(before.mode ^ 0o100)
    raise "mode change silently accepted"
  rescue Errno::ENOTSUP, Errno::ENOSYS
  end
  File.link(file.path, "/tmp/metadata-link")
  File.open("/tmp/metadata-link") do |other|
    raise unless file.flock(File::LOCK_EX | File::LOCK_NB) == 0
    raise unless other.flock(File::LOCK_SH | File::LOCK_NB) == false
    raise unless file.flock(File::LOCK_UN) == 0
    lock = Object.new
    def lock.to_int = File::LOCK_SH
    raise unless other.flock(lock) == 0
    raise unless file.flock(File::LOCK_SH | File::LOCK_NB) == 0
    raise unless file.flock(File::LOCK_EX | File::LOCK_NB) == false
  end
  raise unless file.flock(File::LOCK_EX | File::LOCK_NB) == 0
  begin
    file.flock(123)
    raise "invalid lock accepted"
  rescue Errno::EINVAL
  end
end
:ok`)
	if err != nil || r.Exception != "" || r.Value != ":ok" {
		t.Fatal(r, err)
	}
}

func TestMemoryLimit(t *testing.T) {
	for _, n := range []uint64{1, (3 << 30) + 1} {
		if _, err := ruby.NewSession(t.Context(), ruby.Config{MaxMemoryBytes: n}); err == nil || !strings.Contains(err.Error(), "linear memory limit") {
			t.Fatal(n, err)
		}
	}
	for _, limit := range []uint64{128 << 20, 1 << 30, 3 << 30} {
		r, err := ruby.Run(t.Context(), "puts 42", ruby.Config{MaxMemoryBytes: limit})
		if err != nil || r.Stdout != "42\n" {
			t.Fatal(r, err)
		}
	}
}

func TestStaticExtensions(t *testing.T) {
	s := session(t)
	r, err := s.Eval(t.Context(), `
		require "dbm"
		require "fcntl"
		require "digest/bubblebabble"
		require "io/nonblock"
		raise unless Fcntl::O_ACCMODE.is_a?(Integer) && IO.method_defined?(:nonblock?)
		DBM.open("/tmp/db", 0666, DBM::WRCREAT) { |db| db["key"] = Digest.bubblebabble("") }
	`)
	if err != nil || r.Exception != "" {
		t.Fatal(r, err)
	}
	r, err = s.Eval(t.Context(), `DBM.open("/tmp/db", nil, DBM::READER) { |db| db.fetch("key") }`)
	if err != nil || r.Value != `"xexax"` {
		t.Fatal(r, err)
	}
	r, err = session(t).Eval(t.Context(), `Dir.glob("/tmp/db.*")`)
	if err != nil || r.Value != "[]" {
		t.Fatal(r, err)
	}
}

func TestGuestHome(t *testing.T) {
	t.Setenv("HOME", "/host-private")
	for _, tc := range []struct {
		env  []string
		want string
	}{
		{nil, "/tmp"},
		{[]string{"HOME=/custom"}, "/custom"},
	} {
		r, err := ruby.Run(t.Context(), `puts Dir.home, File.expand_path("~/.rdoc")`, ruby.Config{Env: tc.env})
		if err != nil || r.Stdout != tc.want+"\n"+tc.want+"/.rdoc\n" {
			t.Fatal(r, err)
		}
	}
}

func TestGuestPortDeadline(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
		port = Ractor::Port.new
		port << nil
		port << 42
		p port.receive(timeout: 1), port.receive(timeout: 1), port.receive(timeout: 0.01)
	`, ruby.Config{})
	if err != nil || r.Status != 0 || r.Stdout != "nil\n42\nnil\n" {
		t.Fatal(r, err)
	}
}

func TestGuestPipeCapacity(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
		require "fcntl"
		get, set = Fcntl::F_GETPIPE_SZ, Fcntl::F_SETPIPE_SZ
		IO.pipe do |r, w|
		  raise unless r.fcntl(get) == 65536 && Integer === w.fcntl(Fcntl::F_GETFL)
		  raise unless w.fcntl(set, 4097) == 8192 && r.fcntl(get) == 8192
		  raise unless w.write_nonblock("a" * 9000) == 8192
		  raise unless w.write_nonblock("b", exception: false) == :wait_writable
		  begin
		    r.fcntl(set, 4096)
		    raise "shrank below unread data"
		  rescue Errno::EBUSY
		  end
		  raise unless r.read(4096) == "a" * 4096
		  raise unless r.fcntl(set, 1) == 4096 && w.fcntl(get) == 4096
		  raise unless w.write_nonblock("b", exception: false) == :wait_writable
		  raise unless r.fcntl(set, 8192) == 8192
		  raise unless w.write_nonblock("b" * 4096) == 4096
		  [-1, 1048577].zip([Errno::EINVAL, Errno::EPERM]).each do |n, error|
		    begin
		      w.fcntl(set, n)
		      raise "resize succeeded"
		    rescue error
		    end
		  end
		  w.close
		  raise unless r.fcntl(get) == 8192 && r.read == ("a" * 4096 + "b" * 4096)
		end
	`, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestPipeAtomicWrites(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
		require "etc"
		IO.pipe do |reader, writer|
		  limit = writer.pathconf(Etc::PC_PIPE_BUF)
		  raise unless limit == 4096 && reader.pathconf(Etc::PC_PIPE_BUF) == limit
		  writer.write("x" * (65536 - limit + 1))
		  chunk = "y" * limit
		  raise unless writer.write_nonblock(chunk, exception: false) == :wait_writable
		  begin
		    writer.write_nonblock(chunk)
		    raise "expected back pressure"
		  rescue IO::WaitWritable
		  end
		  raise unless reader.read(1) == "x"
		  raise unless writer.write_nonblock(chunk) == limit
		  writer.close
		  raise unless reader.read == ("x" * (65536 - limit)) + chunk
		  begin
		    writer.pathconf(Etc::PC_PIPE_BUF)
		    raise "closed pipe"
		  rescue IOError
		  end
		end
	`, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestGuestPipe(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
		require "io/nonblock"
		old = Dir.children("/tmp")
		IO.pipe do |ends|
		  r, w = ends
		  raise unless r.is_a?(IO) && w.is_a?(IO)
		  raise unless Dir.children("/tmp") == old
		  raise unless r.read_nonblock(1, exception: false) == :wait_readable
		  original = r.nonblock?
		  raise unless r.nonblock { r.nonblock? } && r.nonblock? == original
		  w.write("a")
		  raise unless r.read(1) == "a"
		  w.write("b")
		  w.close
		  raise unless r.read == "b" && r.read(1).nil?
		end
	`, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}

func TestBigDecimalExponentLimits(t *testing.T) {
	s := session(t)
	r, err := s.Eval(t.Context(), `
		require "bigdecimal"
		require "rbconfig/sizeof"
		limits = RbConfig::LIMITS
		min = limits.fetch("INTPTR_MIN")
		max = limits.fetch("INTPTR_MAX").div(9) * 9
		BigDecimal.save_exception_mode do
		  BigDecimal.mode(BigDecimal::EXCEPTION_UNDERFLOW, false)
		  BigDecimal.mode(BigDecimal::EXCEPTION_OVERFLOW, false)
		  [RbConfig::SIZEOF["void*"], BigDecimal("0.1e#{min}").exponent,
		   BigDecimal("0.1e#{max}").exponent, BigDecimal("0.1e#{min-1}").zero?,
		   BigDecimal("0.1e#{max+1}").infinite?]
		end
	`)
	if err != nil || r.Exception != "" || r.Value != "[8, -9223372036854775808, 9223372036854775800, true, 1]" {
		t.Fatal(r, err)
	}
}

func TestGCStressWasmLocals(t *testing.T) {
	s := session(t)
	r, err := s.Eval(t.Context(), `
		require "bigdecimal"
		begin
		  GC.stress = true
		  10.upto(20) do |i|
		    raise unless BigDecimal("1" + "0" * i).split == [1, "1", 10, i + 1]
		  end
		ensure
		  GC.stress = false
		end
		:ok
	`)
	if err != nil || r.Exception != "" || r.Value != ":ok" {
		t.Fatal(r, err)
	}
}
