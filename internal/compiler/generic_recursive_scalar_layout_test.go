package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestConcreteRecursiveScalarLayoutKeepsTypedEdgesAndInstances(t *testing.T) {
	const source = `package probe
type Chain[V any] struct {
	Value V
	Prev, Next *Chain[V]
	Stamp int
}
type Foreign[V any] struct { Value V; Next *Chain[V] }
type SlicePayload[V any] struct { Value []V; Next *SlicePayload[V] }
type NoParamPayload[V any] struct { Value int; Next *NoParamPayload[V] }
type Roots[V any] struct { First, Last *Chain[V]; checkpoints int }
type FixedArg[V any] struct { First *Chain[int] }
type WrongOrigin[V any] struct { First *Foreign[V] }
var list Roots[int]
var wrongPayload Roots[string]
var fixedOwner FixedArg[int]
var wrongOrigin WrongOrigin[int]
var ints Chain[int]
var labels Chain[string]
var notBasic Chain[float32]
var foreign Foreign[int]
var withSlice SlicePayload[int]
var noParamValue NoParamPayload[int]
func edges(s *Chain[int]) (int, *Chain[int], *Chain[int]) { return s.Value, s.Prev, (*s).Next }
func wrongInstance(s *Chain[string]) *Chain[string] { return s.Next }
func wrongOwner(s *Foreign[int]) *Chain[int] { return s.Next }
func (n *Chain[V]) Visit(fn func(V)) { fn(n.Value) }
func (n *Chain[V]) VisitNode(fn func(*Chain[V])) { fn(n) }
func (l *Roots[V]) FirstNode() *Chain[V] { return l.First }
func (l *Roots[V]) Foreign(n *Foreign[V]) {}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "node.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}}
	const path = "example.invalid/scalar-component"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	named := func(name string) *types.Named { return pkg.Scope().Lookup(name).Type().(*types.Named) }
	node := checkedConcreteRecursiveScalarLayout(named("ints"))
	if node == nil || len(node.runtime.edge) != 2 {
		t.Fatal("one concrete scalar payload and both recursive arrows should be admitted")
	}
	label := checkedConcreteRecursiveScalarLayout(named("labels"))
	if label == nil || types.Identical(node.runtime.named, label.runtime.named) {
		t.Fatal("another exact scalar specialization must keep a different nominal layout")
	}
	for _, name := range []string{"Chain", "notBasic", "foreign", "withSlice", "noParamValue"} {
		if checkedConcreteRecursiveScalarLayout(named(name)) != nil {
			t.Fatalf("invalid or open recursive node %q admitted", name)
		}
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}
		for _, x := range fn.Body.List[0].(*ast.ReturnStmt).Results {
			sel := info.Selections[x.(*ast.SelectorExpr)]
			field := node.field(sel)
			if fn.Name.Name != "edges" {
				if field != nil {
					t.Fatalf("foreign selection crossed the exact node layout: %s", fn.Name.Name)
				}
				continue
			}
			if field == nil || node.runtime.edge[field] != (field.Name() != "Value") {
				t.Fatalf("wrong identity or scalar/edge role for %s", sel.Obj())
			}
		}
	}
	typeDecl := f.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
	owner := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: owner}}
	e := Emitter{c: c, p: owner}
	code := e.recursiveRecordRustSymbol(typeDecl, node.runtime, "_g_component_i64")
	if !strings.Contains(code, "pub struct _g_component_i64") ||
		strings.Count(code, "crate::go_recursive_record::Edge<_g_component_i64>") != 2 ||
		!strings.Contains(code, "pub g_Value: i64,") || !strings.Contains(code, "pub g_Stamp: i64,") {
		t.Fatalf("wrong source-driven native arena struct:\n%s", code)
	}
	list := checkedConcreteRecursiveScalarOwnerLayout(named("list"), node)
	if list == nil || len(list.targets) != 2 {
		t.Fatal("outside holders must retain both exact node handles")
	}
	ownerCode := e.recursiveScalarOwnerDecl(typeDecl, list, "_g_owner_i64", "_g_component_i64")
	if strings.Contains(ownerCode, "::Edge<") ||
		strings.Count(ownerCode, "crate::go_recursive_record::RecursivePtr<_g_component_i64>") != 2 ||
		!strings.Contains(ownerCode, "pub(crate) g_checkpoints: i64,") {
		t.Fatalf("wrong strong owner representation:\n%s", ownerCode)
	}
	for _, name := range []string{"wrongPayload", "fixedOwner", "wrongOrigin", "ints"} {
		if checkedConcreteRecursiveScalarOwnerLayout(named(name), node) != nil {
			t.Fatalf("holder %q bound the wrong typed graph", name)
		}
	}
	methods := map[string]*types.Func{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
			methods[fn.Name.Name] = info.Defs[fn.Name].(*types.Func)
		}
	}
	component := []*types.Named{named("ints"), named("list")}
	for name, receiver := range map[string]*types.Named{
		"Visit": named("ints"), "VisitNode": named("ints"), "FirstNode": named("list"),
	} {
		bind := bindRecursiveScalarMethod(receiver, methods[name], component)
		if bind == nil || bind.original != methods[name] ||
			bind.resolved.Origin() != methods[name] || len(bind.actual) != 1 {
			t.Fatalf("wrong resolved method binding for %s", name)
		}
		for _, arg := range bind.actual {
			if !types.Identical(arg, types.Typ[types.Int]) {
				t.Fatalf("method %s substituted %s, not the exact scalar", name, arg)
			}
		}
	}
	if bindRecursiveScalarMethod(named("ints"), methods["FirstNode"], component) != nil ||
		bindRecursiveScalarMethod(named("labels"), methods["Visit"], component) != nil ||
		bindRecursiveScalarMethod(named("list"), methods["Foreign"], component) != nil {
		t.Fatal("foreign receiver, unplanned instance or foreign pointer crossed the exact component")
	}
}
