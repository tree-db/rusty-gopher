package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestClosedSingleFieldTemplateBoundaries(t *testing.T) {
	const base = "package main\n"
	for _, tc := range []struct {
		name, source string
		want         bool
	}{
		{"renamed", "type Packet[A any] struct { Data A }", true},
		{"methods", "type Packet[A any] struct { Data A }; func (p *Packet[A]) Do() {}", false},
		{"constrained", "type Packet[A ~int] struct { Data A }", false},
		{"tag", "type Packet[A any] struct { Data A `json:\"x\"` }", false},
		{"hidden", "type Packet[A any] struct { data A }", false},
		{"additional", "type Packet[A any] struct { Data A; Extra int }", false},
		{"embedded", "type embedded int; type Packet[A any] struct { embedded }", false},
		{"fixed", "type Packet[A any] struct { Data int }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := checkedZeroFieldTestPackage(t, token.NewFileSet(), "main", []byte(base+tc.source), nil)
			n := p.Type.Scope().Lookup("Packet").Type().(*types.Named)
			for _, closed := range []bool{false, true} {
				c := Compiler{officialRundir: closed}
				if got := c.closedScalarBox(n); got != (closed && tc.want) {
					t.Fatalf("closed %t got %t", closed, got)
				}
			}
		})
	}
}

func TestClosedRecordRenamedAndPanicBoundaries(t *testing.T) {
	const header = `package main
type Packet[V any] struct { Data V }
type Count = Packet[int]
type Label Packet[string]
`
	for _, tc := range []struct {
		name, body, extra string
		admitted          bool
	}{
		{"renamed-assignment", "var a Count; a.Data=-9; panic(a.Data)", "", true},
		{"renamed-definition", "var a Label; a.Data=\"Hi\"; panic(a.Data)", "", true},
		{"unrelated-record", "var q Plain; panic(q.Data)", "type Plain struct { Data int }", false},
		{"different-payload", "x := 0; panic(x)", "", false},
		{"defer", "var x Count; defer panic(x.Data); panic(x.Data)", "", false},
		{"go", "var x Count; go panic(x.Data); panic(x.Data)", "", false},
		{"extra-call", "var x Count; side(); panic(x.Data)", "func side() {}", false},
		{"init", "var x Count; panic(x.Data)", "func init() {}", false},
		{"mixed-payloads", "var x Count; if x.Data>0 { panic(x.Data) }; panic(3)", "", false},
		{"recover", "var x Count; _ = recover(); panic(x.Data)", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			p, f := checkedZeroFieldTestPackage(t, fs, "main", []byte(header+"func main() { "+tc.body+" }\n"+tc.extra), nil)
			p.ImportPath, p.Name, p.Files = "main", "main", []*ast.File{f}
			c := Compiler{fs: fs, officialRundir: true, pkgs: map[string]*Package{"main": p}}
			e := Emitter{p: p, c: &c}
			c.collectRecords()
			for _, d := range f.Decls {
				decl, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, s := range decl.Specs {
					a := s.(*ast.TypeSpec)
					switch a.Name.Name {
					case "Count":
						if out := e.closedBoxDecl(a); !strings.Contains(out, "type g_Count = ") {
							t.Fatalf("not an alias: %s", out)
						}
					case "Label":
						if out := e.closedBoxDecl(a); !strings.Contains(out, "struct g_Label {") {
							t.Fatalf("not a distinct definition: %s", out)
						}
					}
				}
			}
			sites := 0
			ast.Inspect(f, func(node ast.Node) bool {
				n, ok := node.(*ast.CallExpr)
				if !ok || !e.recoverBuiltin(n, "panic", 1) {
					return true
				}
				sites++
				if lowered := e.closedBoxPanic(n); (lowered != "") != tc.admitted {
					t.Fatalf("wrong panic admission: %q", lowered)
				}
				return true
			})
			if sites == 0 {
				t.Fatal("no live panic control")
			}
		})
	}
}
