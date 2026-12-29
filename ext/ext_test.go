package ext

import (
	"strings"
	"testing"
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
	for _, table := range []string{"!2\x00", "Foo.dist/*\x00!3\x00", "Foo.dist/*\x00!Foo::Error<Error;exit\x00!2\x00", strings.Repeat("Foo.dist/*\x00", 129) + "!2\x00"} {
		m.table = table
		if _, err := s.Open(); err == nil {
			t.Errorf("accepted invalid table %q", table)
		}
		s.Close()
	}
}
