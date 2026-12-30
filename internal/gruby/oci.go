package gruby

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type descriptor struct {
	Type        string            `json:"mediaType"`
	Digest      string            `json:"digest"`
	Size        int64             `json:"size"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Platform    map[string]string `json:"platform,omitempty"`
}

func (d descriptor) path() string { return "blobs/" + strings.Replace(d.Digest, ":", "/", 1) }

func oci(ctx context.Context, args []string, out, diag io.Writer) int {
	f := flag.NewFlagSet("gruby oci", flag.ContinueOnError)
	f.SetOutput(diag)
	runtimeDir := f.String("runtime", "", "directory of Linux shared libraries and licenses")
	tag := f.String("tag", "gruby:latest", "local image name:tag")
	dst := f.String("o", "image.tar", "new OCI image archive")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 1 || !regexp.MustCompile(`^[a-z0-9][a-z0-9._/-]*:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`).MatchString(*tag) {
		fmt.Fprintln(diag, "usage: gruby oci [-runtime dir] [-o image.tar] [-tag name:tag] linux-binary")
		return 2
	}
	if err := writeImage(ctx, f.Arg(0), *dst, *tag, *runtimeDir); err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	fmt.Fprintln(out, "Built", *dst, *tag)
	return 0
}

// Both the OCI index and
// Docker load manifest reference the same uncompressed content-addressed layer.
func writeImage(ctx context.Context, src, dst, tag, runtimeDir string) error {
	exe, err := os.Open(src)
	if err != nil {
		return err
	}
	defer exe.Close()
	info, err := exe.Stat()
	if err != nil {
		return err
	}
	e, err := elf.NewFile(exe)
	if err != nil {
		return fmt.Errorf("build with GOOS=linux: %w", err)
	}
	arch := map[elf.Machine]string{elf.EM_X86_64: "amd64", elf.EM_AARCH64: "arm64"}[e.Machine]
	if arch == "" || (e.Type != elf.ET_EXEC && e.Type != elf.ET_DYN) || e.Data != elf.ELFDATA2LSB || e.Class != elf.ELFCLASS64 {
		return fmt.Errorf("expected a Linux amd64 or arm64 executable")
	}
	dynamic := e.Type == elf.ET_DYN
	for _, p := range e.Progs {
		if p.Type == elf.PT_INTERP || p.Type == elf.PT_DYNAMIC {
			dynamic = true
		}
	}
	if dynamic && runtimeDir == "" {
		return fmt.Errorf("dynamic executable needs -runtime with its loader and shared libraries")
	}
	if !dynamic && runtimeDir != "" {
		return fmt.Errorf("-runtime requires a dynamic executable")
	}
	layer, err := os.CreateTemp(filepath.Dir(dst), ".layer-*")
	if err != nil {
		return err
	}
	defer os.Remove(layer.Name())
	defer layer.Close()
	h := sha256.New()
	lw := tar.NewWriter(io.MultiWriter(layer, h))
	if err = lw.WriteHeader(&tar.Header{Name: "tmp/", Typeflag: tar.TypeDir, Mode: 01777}); err != nil {
		return err
	}
	if err = lw.WriteHeader(&tar.Header{Name: "app", Mode: 0755, Size: info.Size()}); err != nil {
		return err
	}
	if _, err = io.CopyN(lw, exe, info.Size()); err != nil {
		return err
	}
	if dynamic {
		if err := writeRuntime(ctx, lw, e, runtimeDir); err != nil {
			return err
		}
	}
	if err = lw.Close(); err != nil {
		return err
	}
	size, err := layer.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	if _, err = layer.Seek(0, 0); err != nil {
		return err
	}
	const media = "application/vnd.oci.image."
	blob := descriptor{Type: media + "layer.v1.tar", Size: size, Digest: fmt.Sprintf("sha256:%x", h.Sum(nil))}
	file, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		file.Close()
		if !ok {
			os.Remove(dst)
		}
	}()
	tw := tar.NewWriter(file)
	put := func(n string, size int64, r io.Reader) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: n, Size: size, Mode: 0644}); err != nil {
			return err
		}
		_, err := io.CopyN(tw, r, size)
		return err
	}
	if err = put(blob.path(), size, layer); err != nil {
		return err
	}
	type obj = map[string]any
	write := func(name, typ string, v any) (descriptor, error) {
		b, err := json.Marshal(v)
		if err != nil {
			return descriptor{}, err
		}
		d := descriptor{Type: typ, Size: int64(len(b)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(b))}
		if name == "" {
			name = d.path()
		}
		return d, put(name, d.Size, strings.NewReader(string(b)))
	}
	env := []string{"ADDR=0.0.0.0:9292"}
	if dynamic {
		env = append(env, "LD_LIBRARY_PATH=/lib:/lib64")
	}
	config, err := write("", media+"config.v1+json", obj{"architecture": arch, "os": "linux", "config": obj{"User": "65532:65532", "Entrypoint": []string{"/app"}, "Env": env}, "rootfs": obj{"type": "layers", "diff_ids": []string{blob.Digest}}})
	if err != nil {
		return err
	}
	manifest, err := write("", media+"manifest.v1+json", obj{"schemaVersion": 2, "mediaType": media + "manifest.v1+json", "config": config, "layers": []descriptor{blob}})
	if err != nil {
		return err
	}
	manifest.Platform = map[string]string{"os": "linux", "architecture": arch}
	canonical := tag
	first, _, slash := strings.Cut(tag, "/")
	if !slash {
		canonical = "docker.io/library/" + tag
	} else if first != "localhost" && !strings.Contains(first, ".") {
		canonical = "docker.io/" + tag
	}
	_, ref, _ := strings.Cut(tag, ":")
	manifest.Annotations = map[string]string{"org.opencontainers.image.ref.name": ref, "io.containerd.image.name": canonical}
	if _, err = write("index.json", "", obj{"schemaVersion": 2, "mediaType": media + "index.v1+json", "manifests": []descriptor{manifest}}); err != nil {
		return err
	}
	if _, err = write("oci-layout", "", obj{"imageLayoutVersion": "1.0.0"}); err != nil {
		return err
	}
	if _, err = write("manifest.json", "", []obj{{"Config": config.path(), "RepoTags": []string{tag}, "Layers": []string{blob.path()}}}); err != nil {
		return err
	}
	if err = tw.Close(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	ok = true
	return nil
}
