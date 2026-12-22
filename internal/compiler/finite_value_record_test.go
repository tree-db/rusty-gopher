package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const finiteValueRecordExample = `package testpkg
import label "fmt"
type Ticket[V any] struct { ready bool; payload V }

func Filled[V any](v V) Ticket[V] { return Ticket[V]{ready: true, payload: v} }
func Empty[V any]() Ticket[V] { return Ticket[V]{} }
func FromError[V any](v V, err error) Ticket[V] {
	if err == nil { return Filled(v) }
	return Ticket[V]{}
}
func FromPointer[V any](p *V) Ticket[V] {
	if p == nil { return Ticket[V]{} }
	return Filled(*p)
}
func (r Ticket[U]) Ready() bool { return r.ready }
func (r Ticket[U]) Data() U { return r.payload }
func (r Ticket[U]) Both() (U, bool) { return r.payload, r.ready }
func (r Ticket[U]) Fallback(v U) Ticket[U] {
	if r.ready { return r }
	return Filled(v)
}
func (r Ticket[U]) Address() *U {
	if r.ready { return &r.payload }
	return nil
}
func (r Ticket[U]) Text() string {
	if r.ready { return label.Sprint(r.payload) }
	return label.Sprintf("missing(%T)", r.payload)
}
`

func TestFiniteValueRecordDecls(t *testing.T) {
	const path = "example.com/finite"
	for _, tc := range []struct {
		label string
		extra string
		want bool
	}{
		{"by-value", "", true},
		{"whole-method-set", "func (r Ticket[V]) Other() bool { b := r.ready; return b }", false},
		{"pointer-receiver-not-this-plan", "func (r *Ticket[V]) Other() bool { return r.ready }", false},
	}{
		t.Run(tc.label, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "finite.go", finiteValueRecordExample+tc.extra, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Sizes: types.SizesFor("gc", "amd64")}
			pkg, err := cfg.Check(path, fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: path, Name: "testpkg"}, Type: pkg, Files: []*ast.File{f}, Info: info}
			c := Compiler{fs: fset, pkgs: map[string]*Package{path: p}, genericContext: types.NewContext()}
			c.collectMutableRecords()
			origin := pkg.Scope().Lookup("Ticket").Type().(*types.Named)
			m := c.mutableRecordNames[origin]
			if got := m != nil; got != tc.want {
				t.Fatalf("admitted=%t; want %t", got, tc.want)
			}
			if m == nil {
				return
			}
			if m.value.flag != 0 || m.value.payload != 1 || len(m.ctors) != 4 || len(m.methods) != 6 {
				t.Fatal("incomplete typed value-record plan")
			}
			e := Emitter{c: &c, p: p}
			for _, k := range mutableRecordABI {
				arg := types.Typ[k]
				record, _ := e.mutableRecordRust(m, arg)
				if !strings.Contains(record, "Default, PartialEq, Eq") {
					t.Fatalf("value-record comparison not emitted: %s", record)
				}
				for fn, decl := range m.methods {
					code, export := e.mutableFunctionRust(decl, m, arg)
					if export != "" || !strings.Contains(code, "impl crate::") {
						t.Fatalf("expected associated method %s: %s", fn.Name(), code)
					}
					switch m.value.bodies[fn].op {
					case fvrPtr:
						if !strings.Contains(code, "::new(_g_value.g_payload)") {
							t.Fatalf("value-receiver address didn't allocate a fresh copy: %s", code)
						}
					case fvrText:
						if arg.Kind() == types.Int && (!strings.Contains(code, "crate::go_string::display(_g_value.g_payload)") ||
							!strings.Contains(goStringRuntime, "pub fn display(") || c.usesFormatInt10 || c.usesItoa) {
							t.Fatalf("finite int text requires the unconditional signed decimal formatter: %s", code)
						}
						// Check the literal's emitted bytes, independently of the
						// source renderer and its type-name substitution.
						switch arg.Kind() {
						case types.Int:
							if !strings.Contains(code, "Str::new(&[109,105,115,115,105,110,103,40,105,110,116,41,])") {
								t.Fatalf("incorrect concrete Go %%T for int: %s", code)
							}
						case types.String:
							if !strings.Contains(code, "Str::new(&[109,105,115,115,105,110,103,40,115,116,114,105,110,103,41,])") {
								t.Fatalf("incorrect concrete Go %%T for string: %s", code)
							}
						default:
							t.Fatalf("unexpected finite ABI: %s", arg)
						}
					}
				}
			}
		})
	}
}
