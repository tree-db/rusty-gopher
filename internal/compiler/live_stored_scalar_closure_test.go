package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestLiveStoredScalarClosureUsesCurrentBinding(t *testing.T) {
	const fixture = `package main
func direct() {
	x, stable := 4, 6
	f := func() int { return x + stable }
	unchanged := func() int { return stable }
	first := f()
	func() { func() { x = 8 }() }()
	second := f()
	_, _, _ = first, second, unchanged()
}
func shadowed() {
	x := 2
	f := func() int { return x }
	x = 6
	{
		x := 9
		_, _ = x, f()
	}
}
func helper(x int) int { return x + 1 }
func reentrantShape() {
	x := 2
	f := func() int { return helper(x) }
	x = 6
	_ = f()
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "closure.go", fixture, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Scopes: map[ast.Node]*types.Scope{},
	}
	const path = "example.invalid/live-stored-closure"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	e := Emitter{c: c, p: p}
	f := file.Decls[0].(*ast.FuncDecl)
	e.closures = e.findClosures(f)
	results := func(fn *ast.FuncDecl, n int) *ast.AssignStmt {
		return fn.Body.List[n].(*ast.AssignStmt)
	}
	x := info.Defs[results(f, 0).Lhs[0].(*ast.Ident)].(*types.Var)
	stable := info.Defs[results(f, 0).Lhs[1].(*ast.Ident)].(*types.Var)
	stored := info.Defs[results(f, 1).Lhs[0].(*ast.Ident)].(*types.Var)
	unchanged := info.Defs[results(f, 2).Lhs[0].(*ast.Ident)].(*types.Var)
	inputs := e.liveStoredClosureInputs[stored]
	if len(inputs) != 2 || inputs[0] != x || inputs[1] != stable || e.liveStoredClosureInputs[unchanged] != nil {
		t.Fatalf("wrong explicit inputs or immutable closure changed: %v", e.liveStoredClosureInputs)
	}
	if code := e.closureDecl(stored, e.closures[stored]); !strings.HasPrefix(code, "let mut g_f = |g_x: i64, g_stable: i64|") {
		t.Fatalf("closure does not take the two exact typed live inputs: %s", code)
	}
	for _, at := range []int{3, 5} {
		if code := e.eval(results(f, at).Rhs[0], nil); code != "g_f(g_x, g_stable)" {
			t.Fatalf("direct call does not read current bindings: %s", code)
		}
	}
	if code := e.closureDecl(unchanged, e.closures[unchanged]); !strings.HasPrefix(code, "let mut g_unchanged = ||") {
		t.Fatalf("ordinary stable closure output changed: %s", code)
	}
	// The ASTs come from valid typed packages; do not emit an unsupported
	// route. Confirm that a legitimate shadow or body call keeps the old
	// admission boundary rather than changing which binding is observed.
	for _, i := range []int{1, 3} {
		d := file.Decls[i].(*ast.FuncDecl)
		capture := info.Defs[results(d, 0).Lhs[0].(*ast.Ident)].(*types.Var)
		binding := results(d, 1)
		slot := info.Defs[binding.Lhs[0].(*ast.Ident)].(*types.Var)
		literal := binding.Rhs[0].(*ast.FuncLit)
		if e.admitLiveStoredScalarClosure(d, slot, literal, []*types.Var{capture}) {
			t.Fatalf("%s unexpectedly gained live capture admission", d.Name.Name)
		}
	}
}
