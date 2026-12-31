package internal

import (
	"testing"

	"github.com/syumai/rubywasm2go/base"
)

func TestChildSnapshotBounds(t *testing.T) {
	mem := base.NewMemFS()
	if err := mem.WriteFile("tmp/run/empty", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := mem.Symlink("run", "tmp/link"); err != nil {
		t.Fatal(err)
	}
	if err := mem.Symlink("../link", "tmp/run/cycle"); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"/tmp", "/tmp/", "/data/run", "/tmp/../data", "/tmp/link"} {
		if files, err := (childFiles{dir: dir, mem: mem}).read(); err == nil || len(files) != 0 {
			t.Fatalf("unexpected files for %q: %v", dir, files)
		}
	}
	c := childFiles{dir: "/tmp/run", mem: mem}
	files, err := c.read()
	if err != nil || len(files) != 1 || string(files[0].Name) != "empty" || files[0].Data == nil {
		t.Fatal(files, err)
	}
	if err := mem.WriteFile("tmp/run/large", make([]byte, (256<<10)+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.read(); err == nil {
		t.Fatal("oversized file accepted")
	}
}
