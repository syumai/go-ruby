package ext

import (
	"encoding/binary"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Module is one SDK extension. Index -1 returns the method table.
// For protocols !3 through !10, Invoke borrows (linear memory, call frame) and returns
// the number of bytes written at the frame's result offset. Older modules
// receive (encoded input, output buffer). Neither slice may be retained.
type Module interface {
	Invoke(index int32, input, output []byte) int32
	Close()
}

var factories = map[string]func() Module{}

// Registered reports whether the executable includes extension modules.
func Registered() bool { return len(factories) > 0 }

// Register is called during init by the generated application.
func Register(name string, open func() Module) {
	if factories[name] != nil {
		panic("duplicate extension: " + name)
	}
	factories[name] = open
}

const Limit = 65536

type instance struct {
	module Module
	count  int
	linear bool
}

// Set owns the modules for a single reactor.
type Set map[string]instance

var method = regexp.MustCompile(`^(\+?[A-Z][A-Za-z0-9_]*(?:::\+?[A-Z][A-Za-z0-9_]*)*)([.#@~^])([A-Za-z_][A-Za-z0-9_]*[!?=]?|\[\]=?|<<)/([0-4*])$`)

var subclass = regexp.MustCompile(`^!([A-Z][A-Za-z0-9_]*(?:::[A-Z][A-Za-z0-9_]*)*)<([A-Z][A-Za-z0-9_]*(?:::[A-Z][A-Za-z0-9_]*)*)$`)

func trap(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("extension trap: %v", r)
	}
}

// Open creates the wrappers for one reactor. Only validated names
// from the extension table are interpolated into Ruby source.
func (s *Set) Open() (files map[string][]byte, err error) {
	if len(factories) == 0 {
		return nil, nil
	}
	defer func() {
		if err != nil {
			s.Close()
		}
	}()
	defer trap(&err)
	*s = Set{}
	files = map[string][]byte{}
	seen := map[string]bool{}
	for name, open := range factories {
		m := open()
		(*s)[name] = instance{module: m}
		buf := make([]byte, Limit)
		n := m.Invoke(-1, nil, buf)
		if n < 1 || n > Limit || buf[n-1] != 0 {
			return nil, fmt.Errorf("%s: invalid method table", name)
		}
		entries := strings.Split(string(buf[:n-1]), "\x00")
		invoke := "call"
		var classes strings.Builder
		version := 1
		if tag, ok := strings.CutPrefix(entries[len(entries)-1], "!"); ok {
			version, err = strconv.Atoi(tag)
			if err != nil || version < 2 || version > 10 || strconv.Itoa(version) != tag {
				return nil, fmt.Errorf("%s: unsupported SDK protocol %q", name, tag)
			}
			switch version {
			case 2:
				invoke = "invoke"
			case 3:
				invoke = "linear"
			default:
				invoke = "objects"
			}
			entries = entries[:len(entries)-1]
			for i, e := range entries {
				if !strings.HasPrefix(e, "!") {
					continue
				}
				for _, decl := range entries[i:] {
					m := subclass.FindStringSubmatch(strings.ReplaceAll(decl, "+", ""))
					if m == nil {
						return nil, fmt.Errorf("invalid extension class %q", decl)
					}
					owner, _, _ := strings.Cut(m[1], "::")
					if !strings.Contains(m[1], "::") {
						return nil, fmt.Errorf("invalid extension class %q", decl)
					}
					fmt.Fprintf(&classes, "module %s; end unless defined?(%s)\nclass %s < %s; end\n", owner, owner, m[1], m[2])
				}
				entries = entries[:i]
				break
			}
		}
		if len(entries) == 0 || len(entries) > 128 {
			return nil, fmt.Errorf("%s: too many methods", name)
		}
		typed := map[string]bool{}
		if invoke == "objects" {
			for _, entry := range entries {
				if owner, ok := strings.CutSuffix(entry, ".__gruby_allocate/0"); ok {
					typed[owner] = true
				}
			}
		}
		var b strings.Builder
		b.WriteString("require 'gruby_extension'\n")
		b.WriteString(classes.String())
		for i, e := range entries {
			match := method.FindStringSubmatch(e)
			key, _, _ := strings.Cut(strings.NewReplacer("#", ".", "~", ".", "^", "@").Replace(e), "/")
			if match == nil || seen[key] {
				return nil, fmt.Errorf("%s: invalid or duplicate method %q", name, e)
			}
			seen[key] = true
			args := "*args"
			if match[4] != "*" {
				args = strings.Join([]string{"a", "b", "c", "d"}[:match[4][0]-'0'], ",")
			}
			receiver := "self."
			callback := match[2] == "~" || match[2] == "^"
			if callback && version < 5 {
				return nil, fmt.Errorf("invalid callback protocol")
			}
			if match[2] != "." && match[2] != "~" {
				receiver = ""
			}
			parts := strings.Split(match[1], "::")
			for depth, part := range parts {
				if cls, ok := strings.CutPrefix(part, "+"); ok {
					fmt.Fprintf(&b, "class %s", cls)
					if typed[strings.Join(parts[:depth+1], "::")] {
						b.WriteString(" < ::GrubyExtension::Data")
					}
					b.WriteByte('\n')
				} else {
					fmt.Fprintf(&b, "module %s\n", part)
				}
			}
			signature, forward := args, ""
			if callback && version >= 9 {
				signature = strings.TrimPrefix(args+",&block", ",")
				forward = ",&block"
			}
			// Libprism consumes the option buffer serialized by its Ruby binding.
			prism := match[1] == "Prism" && args == "a" && (match[3] == "dump" || match[3] == "parse_success?" || match[3] == "parse_failure?")
			if prism {
				signature += ",**options"
			}
			fmt.Fprintf(&b, "def %s%s(%s)\n", receiver, match[3], signature)
			if prism {
				fmt.Fprintf(&b, " return __with_options(:%s, a, options) unless options.empty?\n", match[3])
			}
			if match[2] == "^" {
				args = strings.TrimSuffix("self,"+args, ",")
			} else if match[2] == "@" {
				args = strings.TrimSuffix("::GrubyExtension.receiver(self),"+args, ",")
			}
			// Run coercions before the bridge borrows any Wasm string. In
			// particular, b.to_str can replace a or run a nested extension.
			if match[1] == "OpenSSL" && match[3] == "fixed_length_secure_compare" && args == "a,b" {
				b.WriteString(" a = ::String.try_convert(a) || raise(::TypeError, 'expected a string')\n b = ::String.try_convert(b) || raise(::TypeError, 'expected a string')\n")
			}
			if match[1] == "OpenSSL::Random" && match[3] == "random_bytes" && args == "a" {
				b.WriteString(" a = ::Integer.try_convert(a) || raise(::TypeError, 'expected an integer')\n raise ::RangeError, 'length out of range' unless (-2147483648..2147483647).cover?(a)\n")
			}
			// ERB converts in Ruby before passing ASCII-compatible bytes into C.
			html := match[1] == "+ERB::Escape" && match[3] == "html_escape" && args == "a"
			if html {
				b.WriteString(" a = a.to_s unless ::String === a\n return ::CGI.escapeHTML(a) unless a.encoding.ascii_compatible?\n result = ")
			}
			call := invoke
			if version >= 5 {
				call = "managed"
				if version >= 10 {
					call = "identity"
				} else if version >= 8 {
					call = "packed"
				} else if version >= 6 {
					call = "graph"
				}
				if callback {
					call = "resumable"
				}
			}
			if prism && match[3] == "dump" {
				b.WriteString(" result = ")
			}
			// These calls have no callbacks or mutable result graphs. Let the
			// reactor build scalar records directly for the hot signatures.
			if call == "identity" && match[1] == "SQLite3::NativeMemory" &&
				((match[3] == "step" && args == "a") || (match[3] == "bind" && args == "a,b,c")) {
				fmt.Fprintf(&b, " return ::GrubyExtension.__native_scalar(%q.freeze,%d,%s) if ::GrubyExtension.respond_to?(:__native_scalar)\n", name, i, args)
			}
			fmt.Fprintf(&b, " ::GrubyExtension.%s(%q,%d,[%s]%s)\n", call, name, i, args, forward)
			if prism && match[3] == "dump" {
				b.WriteString(" __receive(result)\n")
			}
			if html {
				b.WriteString(" result.equal?(a) ? a : result.force_encoding(a.encoding)\n")
			}
			b.WriteString("end\n")
			if match[2] == "^" {
				fmt.Fprintf(&b, " private :%s\n", match[3])
			}
			if match[2] == "#" {
				fmt.Fprintf(&b, " module_function :%s\n", match[3])
			}
			b.WriteString(strings.Repeat("end\n", len(parts)))
		}
		(*s)[name] = instance{m, len(entries), invoke == "linear" || invoke == "objects"}
		files[name+".rb"] = []byte(b.String())
	}
	return files, nil
}

func (s Set) Call(name string, index int, input []byte) (result []byte, err error) {
	defer trap(&err)
	inst := s[name]
	if inst.linear || index < 0 || index >= inst.count || len(input) > Limit {
		return nil, fmt.Errorf("invalid extension request")
	}
	out := make([]byte, Limit)
	n := inst.module.Invoke(int32(index), input, out)
	if n <= 0 || n > Limit {
		return nil, fmt.Errorf("%s: extension call failed", name)
	}
	return out[:n], nil
}

func (s Set) Close() {
	for k, v := range s {
		v.module.Close()
		delete(s, k)
	}
}

// LinearCall receives a wasm32 frame from CRuby. Borrow both slices only
// while the guest is stopped in fd_write. No VM reentry or memory growth.
func (s Set) LinearCall(memory, frame []byte) (n int32) {
	defer func() {
		if recover() != nil {
			n = -1
		}
	}()
	if len(frame) < 32 {
		return -1
	}
	// Eight little-endian wasm32 words from ruby-wasm/reactor.c:
	// name, name length, index, input, input length, result, capacity, count.
	// Each subsequent string descriptor holds offset, length and frozen flag.
	word := func(i int) uint64 { return uint64(binary.LittleEndian.Uint32(frame[i:])) }
	valid := func(i int, extra uint64) bool { return word(i)+word(i+4)+extra <= uint64(len(memory)) }
	count := word(28)
	if count > 4096 || 32+12*count != uint64(len(frame)) ||
		!valid(0, 0) || word(4) > Limit || !valid(12, 0) || word(16) > Limit ||
		!valid(20, 0) || word(24) != Limit {
		return -1
	}
	for i := 32; i < len(frame); i += 12 {
		if !valid(i, 1) || word(i+8) > 1 || memory[word(i)+word(i+4)] != 0 {
			return -1
		}
	}
	inst := s[string(memory[word(0):word(0)+word(4)])]
	index := word(8)
	if !inst.linear || index >= uint64(inst.count) {
		return -1
	}
	n = inst.module.Invoke(int32(index), memory, frame)
	if n <= 0 || n > Limit {
		return -1
	}
	return n
}
