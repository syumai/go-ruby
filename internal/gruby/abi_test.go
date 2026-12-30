package gruby

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNativeVersions(t *testing.T) {
	for _, tt := range []struct {
		have, need string
		old        bool
	}{
		{"2.9", "2.10", true}, {"2.31", "2.31.0", false}, {"2.31", "2.31.1", true},
		{"2.41", "2.9", false}, {"2.41", "PRIVATE", false}, {"14.0.1", "13.5.2", false},
	} {
		if olderVersion(tt.have, tt.need) != tt.old {
			t.Error(tt)
		}
	}
	if packedVersion(0x0f0203) != "15.2.3" {
		t.Fatal("invalid Mach-O version")
	}
}

func TestNativeABI(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native SDK target")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("no C compiler")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "probe.c")
	obj := filepath.Join(dir, "probe.o")
	so := filepath.Join(dir, "probe.so")
	if err := os.WriteFile(src, []byte("#include <stdio.h>\nint probe(void) { return puts(\"ok\"); }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"-fPIC", "-c", src, "-o", obj}, {"-shared", obj, "-o", so}} {
		if data, err := exec.CommandContext(t.Context(), "cc", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(data))
		}
	}
	target := runtime.GOOS + "/" + runtime.GOARCH
	if _, err := inspectNative(obj, target, "link"); err != nil {
		t.Fatal(err)
	}
	abi, err := inspectNative(so, target, "load")
	if err != nil || len(abi.Libraries) == 0 {
		t.Fatal(abi, err)
	}
	t.Logf("shared library requirements: %+v", abi)
	if abi.MinimumOS != "" || strings.Contains(strings.Join(abi.Versions, ","), "@GLIBC_2.") {
		if _, err := inspectNativeForHost(so, target, "load", "1.0"); err == nil {
			t.Fatal("accepted a host below the version requirement")
		}
	}
	for _, tt := range []struct{ file, target, mode string }{
		{so, target, "link"}, {obj, target, "load"}, {src, target, "load"}, {so, runtime.GOOS + "/invalid", "load"},
	} {
		if _, err := inspectNative(tt.file, tt.target, tt.mode); err == nil {
			t.Fatal("accepted incompatible file", tt)
		}
	}
}
