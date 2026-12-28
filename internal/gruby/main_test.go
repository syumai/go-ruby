package gruby

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	script := filepath.Join(t.TempDir(), "hello.rb")
	if err := os.WriteFile(script, []byte("puts [$0, __FILE__, ARGV.first]"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name                    string
		args                    []string
		input, want, diagnostic string
		status                  int
	}{
		{"file", []string{script, "hello"}, "", script + "\n" + script + "\nhello\n", "", 0},
		{"stdin", nil, "puts 42", "42\n", "", 0},
		{"inline", []string{"-e", "x=20", "-e", "puts x+22; exit 3"}, "", "42\n", "", 3},
		{"exception", []string{"-e", "raise 'bad'"}, "", "", "RuntimeError", 1},
		{"repl", []string{"-i"}, "x=21\nraise 'recover'\ndef twice(n)\nn*2\nend\ntwice(x)\n:q\n", "=> 21\n=> :twice\n=> 42\n", "recover", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in, err := os.CreateTemp(t.TempDir(), "input")
			if err != nil {
				t.Fatal(err)
			}
			defer in.Close()
			if _, err = in.WriteString(tt.input); err != nil {
				t.Fatal(err)
			}
			if _, err = in.Seek(0, 0); err != nil {
				t.Fatal(err)
			}
			var out, diag bytes.Buffer
			got := Run(t.Context(), tt.args, in, &out, &diag)
			if got != tt.status || out.String() != tt.want || !strings.Contains(diag.String(), tt.diagnostic) || tt.diagnostic == "" && diag.Len() > 0 {
				t.Fatalf("status=%d stdout=%q stderr=%q", got, out.String(), diag.String())
			}
		})
	}
}
