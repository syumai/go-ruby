package internal

import (
	"io/fs"
	"os"
	"testing"
)

func BenchmarkStartupStages(b *testing.B) {
	b.Run("UnzipStdlib", func(b *testing.B) {
		for b.Loop() {
			if _, err := loadLibrary(); err != nil {
				b.Fatal(err)
			}
		}
	})
	if _, err := library(); err != nil {
		b.Fatal(err)
	}
	mount := func(b *testing.B, src fs.FS) {
		for b.Loop() {
			var r Reactor
			if err := r.Mount(src); err != nil {
				b.Fatal(err)
			}
			r.Release()
		}
	}
	b.Run("MountStdlib", func(b *testing.B) { mount(b, nil) })
	if root := os.Getenv("GRUBY_BENCH_ROOT"); root != "" {
		dir, err := os.OpenRoot(root)
		if err != nil {
			b.Fatal(err)
		}
		defer dir.Close()
		b.Run("MountWithApp", func(b *testing.B) { mount(b, dir.FS()) })
	}
	b.Run("OpenCRuby", func(b *testing.B) {
		for b.Loop() {
			b.StopTimer()
			var r Reactor
			if err := r.Mount(nil); err != nil {
				b.Fatal(err)
			}
			b.StartTimer()
			if err := r.Open(b.Context(), Config{}, 0); err != nil {
				b.Fatal(err)
			}
			b.StopTimer()
			if _, err := r.Close(b.Context()); err != nil {
				b.Fatal(err)
			}
			r.Release()
			b.StartTimer()
		}
	})
}
