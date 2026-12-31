package ext

import (
	"encoding/binary"
	"strings"
	"testing"
	"time"
)

type fake struct {
	table  string
	closed bool
}

func (m *fake) Invoke(i int32, in, out []byte) int32 {
	if i == -1 {
		return int32(copy(out, m.table))
	}
	if i == 1 {
		panic("budget exceeded")
	}
	return int32(copy(out, append([]byte("s"), in...)))
}
func (m *fake) Close() { m.closed = true }

func TestTable(t *testing.T) {
	m := &fake{table: "Demo.echo/1\x00Demo#boom/0\x00"}
	Register("demo", func() Module { return m })
	defer delete(factories, "demo")
	var s Set
	files, err := s.Open()
	if err != nil || !strings.Contains(string(files["demo.rb"]), "module_function :boom") {
		t.Fatal(files, err)
	}
	got, err := s.Call("demo", 0, []byte("a\x00b"))
	if err != nil || string(got) != "sa\x00b" {
		t.Fatal(got, err)
	}
	for _, i := range []int{-1, 1, 2} {
		if _, err := s.Call("demo", i, nil); err == nil {
			t.Errorf("accepted %d", i)
		}
	}
	if _, err := s.Call("demo", 0, make([]byte, Limit+1)); err == nil {
		t.Error("accepted oversized input")
	}
	s.Close()
	if !m.closed {
		t.Error("module not closed")
	}
	for _, table := range []string{"", "Foo.x/0", "Foo.x/5\x00", "Foo.x/1\x00Foo#x/0\x00", "Foo.x;abort/0\x00", "Bad\nName.x/0\x00"} {
		m.table = table
		if _, err := s.Open(); err == nil {
			t.Errorf("accepted %q", table)
		}
		s.Close()
	}
}

func TestNestedOwnersAndInstanceMethods(t *testing.T) {
	m := &fake{table: "BCrypt::+Engine.salt/2\x00+String@blank?/0\x00"}
	Register("nested", func() Module { return m })
	defer delete(factories, "nested")
	var s Set
	files, err := s.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	body := string(files["nested.rb"])
	for _, part := range []string{"module BCrypt\nclass Engine\ndef self.salt(a,b)", "class String\ndef blank?()", `call("nested",1,[::GrubyExtension.receiver(self)])`} {
		if !strings.Contains(body, part) {
			t.Fatalf("missing %q in %s", part, body)
		}
	}
	for _, bad := range []string{"Foo::bad.echo/1\x00", "Foo::+X;exit.go/1\x00", "Foo::@go/1\x00"} {
		m.table = bad
		var invalid Set
		if _, err := invalid.Open(); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestVersionedTable(t *testing.T) {
	m := &fake{table: "Foo.dist/*\x00!Foo::+Error<+RuntimeError\x00!2\x00"}
	Register("versioned", func() Module { return m })
	defer delete(factories, "versioned")
	var s Set
	files, err := s.Open()
	if err != nil {
		t.Fatal(err)
	}
	body := string(files["versioned.rb"])
	for _, want := range []string{"def self.dist(*args)", "class Foo::Error < RuntimeError", `::GrubyExtension.invoke("versioned",0,[*args])`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in %s", want, body)
		}
	}
	s.Close()
	for _, table := range []string{"!2\x00", "Foo.dist/*\x00!x\x00", "Foo.dist/*\x00!11\x00", "Foo.dist/*\x00!02\x00", "Foo.dist/*\x00!Foo::Error<Error;exit\x00!2\x00", strings.Repeat("Foo.dist/*\x00", 129) + "!2\x00"} {
		m.table = table
		if _, err := s.Open(); err == nil {
			t.Errorf("accepted invalid table %q", table)
		}
		s.Close()
	}
}

type memoryProbe struct{ fake }

func (m *memoryProbe) Invoke(i int32, mem, frame []byte) int32 {
	if i == -1 {
		return m.fake.Invoke(i, mem, frame)
	}
	mem[binary.LittleEndian.Uint32(frame[32:])]++
	return 1
}

func TestLinearFrame(t *testing.T) {
	m := &memoryProbe{fake{table: "Demo.swap!/1\x00!3\x00"}}
	Register("probe", func() Module { return m })
	defer delete(factories, "probe")
	var s Set
	files, err := s.Open()
	if err != nil || !strings.Contains(string(files["probe.rb"]), "::GrubyExtension.linear") {
		t.Fatal(files, err)
	}
	defer s.Close()
	mem := make([]byte, Limit+256)
	copy(mem, "probe")
	frame := mem[32:76]
	for i, word := range []uint32{0, 5, 0, 80, 0, 256, Limit, 1, 128, 1, 0} {
		binary.LittleEndian.PutUint32(frame[4*i:], word)
	}
	if n := s.LinearCall(mem, frame); n != 1 || mem[128] != 1 {
		t.Fatal(n, mem[128])
	}
	if _, err := s.Call("probe", 0, nil); err == nil {
		t.Fatal("accepted legacy input")
	}
	for i := 0; i < len(frame); i++ {
		if s.LinearCall(mem, frame[:i]) >= 0 {
			t.Fatal("short frame", i)
		}
	}
	for i := 0; i < len(frame); i += 4 {
		bad := append([]byte(nil), frame...)
		binary.LittleEndian.PutUint32(bad[i:], ^uint32(0))
		if s.LinearCall(mem, bad) >= 0 {
			t.Fatal("invalid field", i)
		}
	}
	if mem[128] != 1 {
		t.Fatal("invoked extension on malformed frame")
	}
}

func TestObjectTable(t *testing.T) {
	m := &fake{table: "Demo::+Box@read/0\x00Demo::+Box.__gruby_allocate/0\x00!4\x00"}
	Register("box", func() Module { return m })
	defer delete(factories, "box")
	var set Set
	files, err := set.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer set.Close()
	src := string(files["box.rb"])
	if strings.Count(src, "class Box < ::GrubyExtension::Data") != 2 || !strings.Contains(src, `::GrubyExtension.objects("box",0,[::GrubyExtension.receiver(self)])`) {
		t.Fatal(src)
	}
}

type paused struct {
	steps, aborted int
}

func (m *paused) Invoke(i int32, _, _ []byte) int32 {
	switch i {
	case -2:
		m.aborted++
		return 1
	case 1:
		return -3
	}
	m.steps++
	return Limit + 7
}
func (*paused) Close() {}

func TestCallbackOwnership(t *testing.T) {
	var gate Gate
	m := new(paused)
	a, b := gate.Wrap(m), gate.Wrap(m)
	if a.Invoke(0, nil, nil) != 7 || a.Invoke(1, nil, nil) >= 0 ||
		b.Invoke(0, nil, nil) >= 0 || b.Invoke(-1, nil, nil) >= 0 || m.steps != 1 {
		t.Fatal("shared pending callback", m)
	}
	a.Close()
	if m.aborted != 1 || b.Invoke(0, nil, nil) != 7 {
		t.Fatal("pending callback not released", m)
	}
	b.Close()
	if m.aborted != 2 {
		t.Fatal("missing abort", m)
	}
}

type interruptible struct {
	started, stop chan struct{}
}

func (m *interruptible) Invoke(int32, []byte, []byte) int32 {
	close(m.started)
	<-m.stop
	return -1
}
func (m *interruptible) Interrupt() { close(m.stop) }
func (*interruptible) Close()       {}

func TestInterruptWhileExecuting(t *testing.T) {
	var gate Gate
	a := &interruptible{make(chan struct{}), make(chan struct{})}
	b := &interruptible{make(chan struct{}), make(chan struct{})}
	first := Set{"module": {module: gate.Wrap(a)}}
	second := Set{"module": {module: gate.Wrap(b)}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		first["module"].module.Invoke(0, nil, nil)
	}()
	<-a.started
	interrupted := make(chan struct{})
	go func() {
		defer close(interrupted)
		first.Interrupt()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("interrupt blocked behind native call")
	}
	select {
	case <-b.stop:
		t.Fatal("interrupted another VM")
	default:
	}
	// Match Reactor.call, which joins the context callback before release.
	<-interrupted
	first.Close()
	second.Close()
}

func TestCallbackBlocks(t *testing.T) {
	m := new(fake)
	Register("callbacks", func() Module { return m })
	defer delete(factories, "callbacks")
	for _, v := range []string{"8", "9", "10"} {
		m.table = "Foo~empty/0\x00Foo~many/*\x00Foo~one/1\x00!" + v + "\x00"
		var s Set
		files, err := s.Open()
		if err != nil {
			t.Fatal(err)
		}
		body := string(files["callbacks.rb"])
		s.Close()
		if v == "8" {
			if strings.Contains(body, "&block") {
				t.Fatal(body)
			}
			continue
		}
		for _, want := range []string{"def self.empty(&block)", "def self.many(*args,&block)", "def self.one(a,&block)", `::GrubyExtension.resumable("callbacks",2,[a],&block)`} {
			if !strings.Contains(body, want) {
				t.Errorf("missing %q in %s", want, body)
			}
		}
	}
}

func TestSQLiteScalarSignatures(t *testing.T) {
	m := &fake{table: "SQLite3::NativeMemory.step/1\x00SQLite3::NativeMemory.bind/3\x00SQLite3::NativeMemory~callback_step/3\x00!10\x00"}
	Register("db", func() Module { return m })
	defer delete(factories, "db")
	var set Set
	files, err := set.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer set.Close()
	src := string(files["db.rb"])
	for _, want := range []string{
		`__native_scalar("db".freeze,0,a)`,
		`__native_scalar("db".freeze,1,a,b,c)`,
		`identity("db",1,[a,b,c])`,
		`resumable("db",2,[a,b,c],&block)`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %s in %s", want, src)
		}
	}
}
