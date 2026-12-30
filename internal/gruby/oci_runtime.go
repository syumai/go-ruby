package gruby

import (
	"archive/tar"
	"context"
	"debug/elf"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
)

// The runtime directory is a curated flat set of real libraries named by
// SONAME. Include every library to support dependencies of dlopen modules
// embedded in the app, which are invisible in its DT_NEEDED entries.
type runtimeDeps struct {
	machine  elf.Machine
	loader   string
	provided map[string]map[string]bool
	needed   map[string][]string
}

func (d *runtimeDeps) inspect(name string, f *elf.File) error {
	if f.SectionByType(elf.SHT_DYNAMIC) == nil {
		return fmt.Errorf("missing ELF dynamic section for %q", name)
	}
	libs, err := f.ImportedLibraries()
	if err != nil {
		return err
	}
	for _, lib := range libs {
		if _, ok := d.needed[lib]; !ok {
			d.needed[lib] = nil
		}
	}
	if f.SectionByType(elf.SHT_GNU_VERNEED) != nil {
		needs, err := f.DynamicVersionNeeds()
		if err != nil {
			return err
		}
		for _, n := range needs {
			for _, v := range n.Needs {
				d.needed[n.Name] = append(d.needed[n.Name], v.Dep)
			}
		}
	}
	if name == "" {
		return nil
	}
	if f.Machine != d.machine || f.Type != elf.ET_DYN || f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB {
		return fmt.Errorf("incompatible runtime library %s", name)
	}
	sonames, err := f.DynString(elf.DT_SONAME)
	if err != nil {
		return err
	}
	if len(sonames) > 0 && sonames[0] != name && name != path.Base(d.loader) {
		return fmt.Errorf("expected %s to be named %s", name, sonames[0])
	}
	d.provided[name] = map[string]bool{}
	if f.SectionByType(elf.SHT_GNU_VERDEF) != nil {
		versions, err := f.DynamicVersions()
		if err != nil {
			return err
		}
		for _, v := range versions {
			d.provided[name][v.Name] = true
		}
	}
	return nil
}

func (d *runtimeDeps) verify() error {
	for name, needs := range d.needed {
		versions, ok := d.provided[name]
		if !ok {
			return fmt.Errorf("missing runtime library %s", name)
		}
		for _, v := range needs {
			if !versions[v] {
				return fmt.Errorf("runtime library %s lacks %s", name, v)
			}
		}
	}
	return nil
}

var runtimeLibrary = regexp.MustCompile(`^[a-zA-Z0-9_+.-]+[.]so([.][a-zA-Z0-9_+.-]+)?$`)

func writeRuntime(ctx context.Context, tw *tar.Writer, exe *elf.File, dir string) error {
	d := runtimeDeps{machine: exe.Machine, provided: map[string]map[string]bool{}, needed: map[string][]string{}}
	for _, p := range exe.Progs {
		if p.Type != elf.PT_INTERP {
			continue
		}
		if d.loader != "" {
			return fmt.Errorf("multiple ELF interpreters")
		}
		raw, err := io.ReadAll(io.LimitReader(p.Open(), 256))
		if err != nil {
			return err
		}
		d.loader = strings.TrimSuffix(string(raw), "\x00")
		if len(raw) == 256 || !strings.HasSuffix(string(raw), "\x00") || path.Clean(d.loader) != d.loader || (path.Dir(d.loader) != "/lib" && path.Dir(d.loader) != "/lib64") || !runtimeLibrary.MatchString(path.Base(d.loader)) {
			return fmt.Errorf("unsupported ELF interpreter %q", d.loader)
		}
		d.needed[path.Base(d.loader)] = nil
	}
	if d.loader == "" {
		return fmt.Errorf("expected a dynamically linked executable with PT_INTERP")
	}
	if err := d.inspect("", exe); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	err = fs.WalkDir(root.FS(), ".", func(n string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() && (n == "." || n == "licenses") {
			return nil
		}
		notice := path.Dir(n) == "licenses"
		if strings.HasPrefix(path.Base(n), ".wh.") || !entry.Type().IsRegular() || strings.Contains(n, "\\") || (!notice && !runtimeLibrary.MatchString(n)) {
			return fmt.Errorf("unexpected runtime input %q, supply regular libraries and licenses only", n)
		}
		file, err := root.Open(n)
		if err != nil {
			return err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return err
		}
		target, mode := "lib/"+n, int64(0755)
		if notice {
			target, mode = "usr/share/"+n, 0644
		} else {
			lib, err := elf.NewFile(file)
			if err != nil {
				return fmt.Errorf("%s: %w", n, err)
			}
			if err := d.inspect(n, lib); err != nil {
				return err
			}
			if n == path.Base(d.loader) {
				target = strings.TrimPrefix(d.loader, "/")
			}
		}
		if err := tw.WriteHeader(&tar.Header{Name: target, Size: info.Size(), Mode: mode}); err != nil {
			return err
		}
		_, err = io.CopyN(tw, file, info.Size())
		return err
	})
	if err != nil {
		return err
	}
	return d.verify()
}
