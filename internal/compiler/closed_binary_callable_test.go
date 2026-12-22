package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

type binaryCallableTestImporter map[string]*types.Package

func (m binaryCallableTestImporter) Import(path string) (*types.Package, error) {
	if p := m[path]; p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("unexpected import %q", path)
}

func TestCheckedBinaryCallableReferenceUsesExactInstances(t *testing.T) {
	const provider = `package library
type Order[T any] func(T, T) int
func Compare[T ~int](a, b T) int {
	if a < b { return -1 }
	if a == b { return 0 }
	return 1
}
func Join[T ~int | ~string](a, b T) T { return a + b }
`
	const consumer = `package caller
import "example.invalid/library"
func factory() library.Order[int] { return library.Compare[int] }
func apply[T any](f func(T, T) T, a,b T) T { return f(a,b) }
func calls() {
	_ = apply(library.Join, 1, 2)
	_ = apply(library.Join, "left", "right")
}
func invoke() { _ = factory()(1, 2) }
`
	fs := token.NewFileSet()
	pfile, err := parser.ParseFile(fs, "provider.go", provider, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	provInfo := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	prov, err := new(types.Config).Check("example.invalid/library", fs, []*ast.File{pfile}, provInfo)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(fs, "caller.go", consumer, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: binaryCallableTestImporter{prov.Path(): prov}}
	pkg, err := cfg.Check("example.invalid/caller", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	lp := &Package{GoPackage: GoPackage{ImportPath: prov.Path(), Name: prov.Name()}, Type: prov, Info: provInfo, Files: []*ast.File{pfile}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{prov.Path(): lp, pkg.Path(): p}}
	cmp := prov.Scope().Lookup("Compare").(*types.Func)
	join := prov.Scope().Lookup("Join").(*types.Func)
	bodies := map[*types.Func]bool{cmp: true, join: true}

	factory := file.Decls[1].(*ast.FuncDecl)
	returned := factory.Body.List[0].(*ast.ReturnStmt).Results[0]
	want := info.Defs[factory.Name].Type().(*types.Signature).Results().At(0).Type()
	got := c.checkedBinaryCallableRef(p, returned, want, bodies)
	if got == nil || got.origin != cmp || got.named == nil || got.input.Kind() != types.Int || got.output.Kind() != types.Int {
		t.Fatalf("lost explicitly selected named binary function item: %+v", got)
	}
	if c.checkedBinaryCallableRef(p, returned, want, map[*types.Func]bool{join: true}) != nil {
		t.Fatal("a declared signature cannot replace independent body approval")
	}

	for i, stmt := range file.Decls[3].(*ast.FuncDecl).Body.List {
		outer := stmt.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		context := info.Instances[outer.Fun.(*ast.Ident)].Type.(*types.Signature)
		want := context.Params().At(0).Type()
		got := c.checkedBinaryCallableRef(p, outer.Args[0], want, bodies)
		kind := []types.BasicKind{types.Int, types.String}[i]
		if got == nil || got.origin != join || got.named != nil || got.input.Kind() != kind || got.output.Kind() != kind {
			t.Fatalf("lost inferred binary function item %v: %+v", kind, got)
		}
		if i == 1 && c.checkedBinaryCallableRef(p, outer.Args[0], wantIntBinaryForProof(), bodies) != nil {
			t.Fatal("string instance unexpectedly admitted under integer consumer metadata")
		}
	}

	body := &genericDecl{node: pfile.Decls[1].(*ast.FuncDecl), pkg: lp,
		origin: cmp.Type().(*types.Signature), specs: map[string]*genericSpec{}}
	c.collectClosedBinaryNamedReturns(map[*types.Func]*genericDecl{cmp: body})
	plan := c.closedBinaryNamed
	if plan == nil || len(plan.decls) != 1 || len(plan.referenceIDs) != 1 ||
		len(plan.references) != 1 || len(plan.calls) != 1 || len(body.specs) != 1 {
		t.Fatalf("expected only the directly consumed named return to become a plan: %+v", plan)
	}
	outer := file.Decls[4].(*ast.FuncDecl).Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
	if ref := plan.calls[outer]; ref == nil || ref.origin != cmp {
		t.Fatal("the exact invocation did not resolve to the compared provider")
	}
	typeSpec := pfile.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
	alias := (Emitter{c: c, p: lp}).closedBinaryNamedDecl(typeSpec)
	if !strings.Contains(alias, "<T> = Option<fn(T, T) -> i64>;") {
		t.Fatalf("type emission erased the provider's formal argument: %q", alias)
	}
	emitter := Emitter{c: c, p: p}
	item, ok := emitter.staticFunctionHandle(returned, want)
	for _, spec := range body.specs {
		if !ok || item != "Some(crate::"+packageName(prov.Path())+"::"+spec.Symbol+")" {
			t.Fatalf("emitted item is not the checked specialization: %q", item)
		}
	}
	if typed := emitter.valueType(want, factory); !strings.HasSuffix(typed, "<i64>") {
		t.Fatalf("named function result lost its concrete type argument: %q", typed)
	}
}

func wantIntBinaryForProof() types.Type {
	i := types.Typ[types.Int]
	args := types.NewTuple(types.NewVar(token.NoPos, nil, "", i), types.NewVar(token.NoPos, nil, "", i))
	out := types.NewTuple(types.NewVar(token.NoPos, nil, "", i))
	return types.NewSignatureType(nil, nil, nil, args, out, false)
}
