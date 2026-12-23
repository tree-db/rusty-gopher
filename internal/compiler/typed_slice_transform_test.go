package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestMappedCallbackChecksOrdinaryBindings(t *testing.T) {
	const source = `package sample
func project[F, T any](xs []F, f func(F) T) []T {
  out := make([]T, len(xs))
  for i, x := range xs { out[i] = f(x) }
  return out
}
func addOne(n int) int { return n + 1 }
func use(xs []int) {
  _ = project(xs, addOne)
  _ = project(xs, func(n int) int { return n*2 + 1 })
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "sample.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("sample", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	decl := file.Decls[0].(*ast.FuncDecl)
	sig := info.Defs[decl.Name].Type().(*types.Signature)
	if !mappedCallbackDecl(p, decl, sig) {
		t.Fatal("did not recognize checked fresh-slice transform")
	}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, genericCalls: map[*ast.CallExpr]*genericSpec{}}
	gotNamed, gotLiteral := 0, 0
	caller := file.Decls[2].(*ast.FuncDecl)
	ast.Inspect(caller.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			id := genericCallee(call.Fun)
			instance, known := info.Instances[id]
			if !known {
				t.Fatal("missing checked instantiation")
			}
			c.bindMappedCallback(p, call, id, &genericDecl{node: decl, pkg: p}, instance)
			plan := c.genericCalls[call].mappedCallback
			if plan.target != nil {
				gotNamed++
			}
			if plan.formal != nil && plan.body != nil {
				gotLiteral++
			}
		}
		return true
	})
	if !c.mappedCallbackOrder || gotNamed != 1 || gotLiteral != 1 {
		t.Fatalf("typed mapper bound named=%d literal=%d with ordering=%t", gotNamed, gotLiteral, c.mappedCallbackOrder)
	}
}

func TestMappedCallbackAcceptsCallbackBeforeSlice(t *testing.T) {
	const source = `package sample
func project[F, T any](fn func(F) T, values []F) []T {
	out := make([]T, len(values))
	for i, value := range values { out[i] = fn(value) }
	return out
}
func values() []int { return []int{3, 5} }
func addOne(n int) int { return n + 1 }
func use() {
	_ = project(addOne, values())
	_ = project(func(n int) int { return n + 2 }, values())
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "reverse.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("sample", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	decl := file.Decls[0].(*ast.FuncDecl)
	sig := info.Defs[decl.Name].Type().(*types.Signature)
	if !mappedCallbackDecl(p, decl, sig) {
		t.Fatal("did not recognize callback-first fresh-slice transform")
	}
	header := "pub fn g_project<A: Clone+Default, B: Clone+Default>(mut transform: impl FnMut(A)->B, input: crate::go_slice::Slice<A>)"
	if !strings.HasPrefix(mappedCallbackRust("g_project", sig), header) {
		t.Fatal("Rust declaration does not preserve the checked parameter order")
	}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, genericCalls: map[*ast.CallExpr]*genericSpec{}}
	gotNamed, gotLiteral := 0, 0
	for _, stmt := range file.Decls[3].(*ast.FuncDecl).Body.List {
		call := stmt.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		id := genericCallee(call.Fun)
		instance, ok := info.Instances[id]
		if !ok {
			t.Fatal("missing callback-first instantiation")
		}
		c.bindMappedCallback(p, call, id, &genericDecl{node: decl, pkg: p}, instance)
		resolved := c.genericCalls[call]
		plan := resolved.mappedCallback
		inputAt, callbackAt := mappedCallbackParamOrder(resolved.signature)
		if inputAt != 1 || callbackAt != 0 || !types.Identical(plan.input, info.TypeOf(call.Args[1])) {
			t.Fatal("actual operand roles disagree with the typed declaration")
		}
		if plan.target == pkg.Scope().Lookup("addOne") {
			gotNamed++
		}
		if plan.body != nil && plan.formal != nil {
			gotLiteral++
		}
	}
	if !c.mappedCallbackOrder || gotNamed != 1 || gotLiteral != 1 {
		t.Fatalf("callback-first mapper bound named=%d literal=%d with ordering=%t", gotNamed, gotLiteral, c.mappedCallbackOrder)
	}
}
