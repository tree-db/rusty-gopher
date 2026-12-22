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
		label, extra, from, to string
		want                   bool
	}{
		{label: "by-value", want: true},
		{label: "whole-method-set", extra: "func (r Ticket[V]) Other() bool { b := r.ready; return b }"},
		{label: "pointer-receiver-not-this-plan", extra: "func (r *Ticket[V]) Other() bool { return r.ready }"},
		{label: "boxed-payload", from: "Data() U {", to: "Data() any {"},
		{label: "boxed-flag", from: "Ready() bool {", to: "Ready() any {"},
		{label: "boxed-first-pair-result", from: "Both() (U, bool) {", to: "Both() (any, bool) {"},
		{label: "boxed-second-pair-result", from: "Both() (U, bool) {", to: "Both() (U, any) {"},
		{label: "boxed-fallback-result", from: "Fallback(v U) Ticket[U] {", to: "Fallback(v U) any {"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			fset := token.NewFileSet()
			src := finiteValueRecordExample + tc.extra
			if tc.from != "" {
				if strings.Count(src, tc.from) != 1 {
					t.Fatalf("missing unique result-type witness: %q", tc.from)
				}
				src = strings.Replace(src, tc.from, tc.to, 1)
			}
			f, err := parser.ParseFile(fset, "finite.go", src, parser.SkipObjectResolution)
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

func TestFiniteValueCopyKeepsArgumentEffects(t *testing.T) {
	const path = "example.com/finite_order"
	const body = `
func AtValue[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

var ticks int
func nextText() string { ticks++; return "changed" }

func ordinaryCompare() bool {
	got := Filled("stored")
	row := struct{ want string }{"expected"}
	return got != Filled(row.want)
}

func compareWithCall() bool {
	got := Filled("stored")
	return got != Filled(nextText())
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "finite_order.go", finiteValueRecordExample+body, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}, Scopes: map[ast.Node]*types.Scope{},
		Implicits: map[ast.Node]types.Object{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil), Sizes: types.SizesFor("gc", "amd64")}
	owner, err := cfg.Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: "testpkg"}, Type: owner, Files: []*ast.File{f}, Info: info}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, genericContext: types.NewContext()}
	c.collectMutableRecords()
	c.collectGenericCalls()
	if !c.scalarPointerHelperOrder {
		t.Fatal("fixture did not exercise the inherited scalar-pointer sibling guard")
	}
	e := Emitter{c: c, p: p}
	seen := 0
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || (fn.Name.Name != "ordinaryCompare" && fn.Name.Name != "compareWithCall") {
			continue
		}
		seen++
		ret := fn.Body.List[len(fn.Body.List)-1].(*ast.ReturnStmt)
		comparison := ret.Results[0].(*ast.BinaryExpr)
		call := comparison.Y.(*ast.CallExpr)
		if lexical, effect := e.orderCallKind(call); !lexical || effect {
			t.Fatal("copy constructor body must be a lexical, effect-free invocation")
		}
		withCall := fn.Name.Name == "compareWithCall"
		if e.goOperandOrder(call).call != withCall {
			t.Fatalf("constructor masked or fabricated its argument effect in %s", fn.Name.Name)
		}
		if !withCall {
			e.checkMapOrder(fn.Body)
		}
	}
	if seen != 2 {
		t.Fatal("both ordinary comparisons must be inspected")
	}
}
