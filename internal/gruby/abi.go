package gruby

import (
	"debug/elf"
	"debug/macho"
	"fmt"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Native requirements come from the actual staged file, including when
// the builder switches a package from link to load.
type nativeABI struct {
	Format    string
	Libraries []string `json:",omitempty"`
	Versions  []string `json:",omitempty"`
	MinimumOS string   `json:",omitempty"`
}

// Process-wide host probes avoid running getconf or sw_vers for every
// feature in a multi-gem application.
var hostSystemVersion = sync.OnceValue(func() string {
	switch runtime.GOOS {
	case "linux":
		data, err := exec.Command("getconf", "GNU_LIBC_VERSION").Output()
		if err == nil {
			if v, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "glibc "); ok {
				return v
			}
		}
	case "darwin":
		data, err := exec.Command("/usr/bin/sw_vers", "-productVersion").Output()
		if err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	return ""
})

func inspectNative(file, target, mode string) (*nativeABI, error) {
	installed := ""
	if strings.HasPrefix(target, runtime.GOOS+"/") {
		installed = hostSystemVersion()
	}
	return inspectNativeForHost(file, target, mode, installed)
}

func inspectNativeForHost(file, target, mode, installed string) (*nativeABI, error) {
	platform, arch, _ := strings.Cut(target, "/")
	switch platform {
	case "linux":
		f, err := elf.Open(file)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		machine := map[string]elf.Machine{
			"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64, "386": elf.EM_386, "arm": elf.EM_ARM,
			"riscv64": elf.EM_RISCV, "ppc64le": elf.EM_PPC64, "ppc64": elf.EM_PPC64,
			"s390x": elf.EM_S390, "loong64": elf.EM_LOONGARCH,
			"mips": elf.EM_MIPS, "mipsle": elf.EM_MIPS, "mips64": elf.EM_MIPS, "mips64le": elf.EM_MIPS,
		}[arch]
		class, order := elf.ELFCLASS64, elf.ELFDATA2LSB
		switch arch {
		case "386", "arm", "mips", "mipsle":
			class = elf.ELFCLASS32
		}
		switch arch {
		case "mips", "mips64", "ppc64", "s390x":
			order = elf.ELFDATA2MSB
		}
		kind := elf.ET_REL
		if mode == "load" {
			kind = elf.ET_DYN
		}
		if machine == 0 || f.Machine != machine || f.Type != kind || f.Data != order || f.Class != class {
			return nil, fmt.Errorf("expected %s %s, found %s %s %s %s", target, kind, f.Machine, f.Type, f.Class, f.Data)
		}
		a := &nativeABI{Format: "ELF"}
		if mode == "link" {
			return a, nil
		}
		a.Libraries, err = f.ImportedLibraries()
		if err != nil {
			return nil, err
		}
		if f.SectionByType(elf.SHT_GNU_VERNEED) != nil {
			needs, err := f.DynamicVersionNeeds()
			if err != nil {
				return nil, err
			}
			for _, lib := range needs {
				for _, sym := range lib.Needs {
					a.Versions = append(a.Versions, lib.Name+"@"+sym.Dep)
					if required, ok := strings.CutPrefix(sym.Dep, "GLIBC_"); ok && installed != "" && olderVersion(installed, required) {
						return nil, fmt.Errorf("%s needs %s, host has glibc %s", lib.Name, sym.Dep, installed)
					}
				}
			}
			sort.Strings(a.Versions)
		}
		return a, nil
	case "darwin":
		f, err := macho.Open(file)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		cpu := map[string]macho.Cpu{"amd64": macho.CpuAmd64, "arm64": macho.CpuArm64}[arch]
		kind := macho.TypeObj
		if mode == "load" {
			kind = macho.TypeDylib
		}
		if cpu == 0 || f.Cpu != cpu || f.Type != kind {
			return nil, fmt.Errorf("expected %s %s, found %s %s", target, kind, f.Cpu, f.Type)
		}
		a := &nativeABI{Format: "Mach-O"}
		for _, load := range f.Loads {
			if lib, ok := load.(*macho.Dylib); ok {
				a.Libraries = append(a.Libraries, lib.Name)
				a.Versions = append(a.Versions, lib.Name+"@"+packedVersion(lib.CompatVersion))
			}
			raw := load.Raw()
			if len(raw) < 16 {
				continue
			}
			word := f.ByteOrder.Uint32
			switch word(raw) {
			case 0x24: // LC_VERSION_MIN_MACOSX
				a.MinimumOS = packedVersion(word(raw[8:]))
			case 0x32: // LC_BUILD_VERSION
				if word(raw[8:]) != 1 {
					return nil, fmt.Errorf("not a macOS binary")
				}
				a.MinimumOS = packedVersion(word(raw[12:]))
			}
		}
		if a.MinimumOS != "" && installed != "" && olderVersion(installed, a.MinimumOS) {
			return nil, fmt.Errorf("requires macOS %s, host has %s", a.MinimumOS, installed)
		}
		return a, nil
	}
	return nil, fmt.Errorf("unsupported native target %s", target)
}

func packedVersion(v uint32) string { return fmt.Sprintf("%d.%d.%d", v>>16, v>>8&255, v&255) }

// Only compare numeric release versions. ELF also uses named version
// nodes such as GLIBC_PRIVATE which are resolved by the dynamic loader.
func olderVersion(have, need string) bool {
	parse := func(s string) ([3]int, bool) {
		var out [3]int
		for i, part := range strings.Split(s, ".") {
			n, err := strconv.Atoi(part)
			if i >= len(out) || err != nil || n < 0 {
				return out, false
			}
			out[i] = n
		}
		return out, true
	}
	a, ok := parse(have)
	b, valid := parse(need)
	if !ok || !valid {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
