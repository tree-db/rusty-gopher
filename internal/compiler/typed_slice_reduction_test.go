package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestTypedSliceReductionRolesAndOrder(t *testing.T) {
	const source = `package p
func forwards[A any](start A, input []A, visitor func(A,A) A) A {
	for _, item := range input { start = visitor(start, item) }
	return start
}
func backwards[A any](visitor func(A,A) A, start A, input []A) A {
	for i := len(input) - 1; i >= 0; i-- { start = visitor(start, input[i]) }
	return start
}
func selectValues[A any](input []A, ok func(A) bool) []A {
	out := make([]A, 0)
	for _, item := range input {
		if ok(item) { out = append(out, item) }
	}
	return out
}
func digit(a int, b int) int { return a*10+b }
func use() {
	var empty []int
	_ = forwards(0, []int{1,2,3}, digit)
	_ = backwards(func(a,b int) int { return a*10+b }, 0, []int{1,2,3})
	_ = selectValues(empty, func(item int) bool { return item > 0 })
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "reducers.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("example.invalid/reducers", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{
		fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, genericCalls: map[*ast.CallExpr]*genericSpec{},
		heapProfileName: heapMode, heapClasses: "8,16",
	}
	wants := []typedSliceReduction{
		{kind: sliceFoldLeft, input: 1, callback: 2, seed: 0},
		{kind: sliceFoldRight, input: 2, callback: 0, seed: 1},
		{kind: sliceFilterFresh, input: 0, callback: 1, seed: -1},
	}
	specs := make(map[*types.Func]*genericDecl)
	for i, want := range wants {
		f := f.Decls[i].(*ast.FuncDecl)
		fn := info.Defs[f.Name].(*types.Func)
		sig := fn.Type().(*types.Signature)
		got := typedSliceReductionDecl(p, f, sig)
		if got == nil || *got != want {
			t.Fatalf("operator %s: got %+v, want %+v", f.Name, got, want)
		}
		specs[fn] = &genericDecl{node: f, pkg: p, origin: sig, sliceReduction: got}
		rust := typedSliceReductionRust(fn.Name(), got)
		if strings.Contains(rust, ".rev()") != (want.kind == sliceFoldRight) {
			t.Errorf("wrong direction in %s: %s", fn.Name(), rust)
		}
		if want.kind == sliceFilterFresh &&
			(!strings.Contains(rust, "Slice::make(0,None)") || !strings.Contains(rust, ".append_values(vec![item],WIDTH,SCAN)")) {
			t.Errorf("filter lost its fresh nonnil header or exact growth: %s", rust)
		}
	}
	sites := 0
	ast.Inspect(f.Decls[4], func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		id := genericCallee(call.Fun)
		fn, _ := info.Uses[id].(*types.Func)
		d := specs[fn]
		if d == nil {
			return true
		}
		inst, ok := info.Instances[id]
		if !ok {
			t.Fatal("missing concrete callback call")
		}
		c.bindSliceReduction(p, call, d, inst)
		s := c.genericCalls[call].sliceReduction
		if s.plan != d.sliceReduction || !types.Identical(s.elem, types.Typ[types.Int]) ||
			(s.fn != nil) != (s.plan.kind == sliceFoldLeft) {
			t.Fatalf("wrong concrete callback roles: %+v", s)
		}
		if s.fn == nil && (s.value == nil || len(s.formals) != c.genericCalls[call].signature.Params().At(s.plan.callback).Type().(*types.Signature).Params().Len()) {
			t.Fatal("inline callback lost the original formal identities")
		}
		sites++
		return true
	})
	if sites != 3 || !c.mappedCallbackOrder || !c.typedSliceReductionOrder {
		t.Fatalf("wanted three transient call sites and existing order preflight; got %d", sites)
	}
}
