package ruby_test

import (
	ruby "github.com/syumai/go-ruby"
	"testing"
)

func BenchmarkStartup(b *testing.B) {
	for b.Loop() {
		r, err := ruby.Run(b.Context(), "puts 42", ruby.Config{})
		if err != nil || r.Stdout != "42\n" {
			b.Fatal(err, r)
		}
	}
}
func BenchmarkEval(b *testing.B) {
	s, err := ruby.NewSession(b.Context(), ruby.Config{})
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close(b.Context())
	for b.Loop() {
		r, err := s.Eval(b.Context(), "(1..100).sum")
		if err != nil || r.Value != "5050" {
			b.Fatal(err, r)
		}
	}
}

func BenchmarkSum(b *testing.B) {
	s, err := ruby.NewSession(b.Context(), ruby.Config{})
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close(b.Context())
	for b.Loop() {
		r, err := s.Eval(b.Context(), "(1..10000).reduce(0){|a,i|a+i*i}")
		if err != nil || r.Value != "333383335000" {
			b.Fatal(r, err)
		}
	}
}
