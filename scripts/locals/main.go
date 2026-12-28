// Command locals packs the largest wasm2go functions' numeric temporaries
// into stack arrays. This avoids quadratic SSA phi construction on a plain
// go install, which cannot use the package-specific flags in flags.sh.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// wasm2go groups up to 16 temporaries on each declaration line.
const minLocals = 48000

func main() {
	if len(os.Args) != 2 {
		log.Fatal("expected generated runtime directory")
	}
	paths, err := filepath.Glob(filepath.Join(os.Args[1], "p*/p*_pure.go"))
	if err != nil || len(paths) == 0 {
		log.Fatal("no wasm2go sources found")
	}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		if bytes.Count(src, []byte("\n\tvar ")) < minLocals/16 {
			continue
		}
		dst, err := pack(src, minLocals)
		if err != nil {
			log.Fatalf("%s: %v", path, err)
		}
		if !bytes.Equal(src, dst) {
			if err := os.WriteFile(path, dst, 0644); err != nil {
				log.Fatal(err)
			}
		}
	}
}

// Only transform a single contiguous block of uninitialized scalar locals.
// The parser binds references to declarations so labels, selectors and
// shadowing identifiers cannot accidentally be rewritten.
func pack(src []byte, minimum int) ([]byte, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "", src, 0)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	cursor := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		slots := map[*ast.Object]string{}
		counts := map[string]int{}
		var start, end token.Pos
		for _, stmt := range fn.Body.List {
			d, ok := stmt.(*ast.DeclStmt)
			if !ok {
				if start.IsValid() {
					break
				}
				continue
			}
			g := d.Decl.(*ast.GenDecl)
			if g.Tok != token.VAR || len(g.Specs) != 1 {
				break
			}
			spec := g.Specs[0].(*ast.ValueSpec)
			typ, ok := spec.Type.(*ast.Ident)
			if !ok || len(spec.Values) != 0 {
				break
			}
			switch typ.Name {
			case "int32", "int64", "float32", "float64":
			default:
				return nil, fmt.Errorf("unexpected local type %s", typ.Name)
			}
			if !start.IsValid() {
				start = stmt.Pos()
			}
			end = stmt.End()
			for _, name := range spec.Names {
				if name.Obj == nil {
					return nil, fmt.Errorf("unbound temporary %s", name.Name)
				}
				slots[name.Obj] = fmt.Sprintf("_%s[%d]", typ.Name, counts[typ.Name])
				counts[typ.Name]++
			}
		}
		if len(slots) < minimum {
			continue
		}
		for typ := range counts {
			if bytes.Contains(src, []byte("_"+typ)) {
				return nil, fmt.Errorf("reserved name _%s", typ)
			}
		}
		offset := func(p token.Pos) int { return set.File(p).Offset(p) }
		out.Write(src[cursor:offset(start)])
		var vars []string
		for _, typ := range []string{"int32", "int64", "float32", "float64"} {
			if n := counts[typ]; n != 0 {
				vars = append(vars, fmt.Sprintf("var _%s [%d]%s", typ, n, typ))
			}
		}
		out.WriteString(strings.Join(vars, "\n\t"))
		cursor = offset(end)
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			id, ok := node.(*ast.Ident)
			if !ok || id.Pos() < end {
				return true
			}
			if slot, ok := slots[id.Obj]; ok {
				out.Write(src[cursor:offset(id.Pos())])
				out.WriteString(slot)
				cursor = offset(id.End())
			}
			return true
		})
	}
	out.Write(src[cursor:])
	return out.Bytes(), nil
}
