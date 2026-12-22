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

func TestOrdinaryJSONInt64UsesCheckedErrorSlots(t *testing.T) {
	const src = `package witness

import "encoding/json"

func classify(x any) bool {
	switch x.(type) { case json.Number: return true; default: return false }
}
func use(n json.Number) (int64, bool) {
	i, err := n.Int64()
	return i, err == nil
}
func relay(n json.Number) (int64, error) {
	i, err := n.Int64()
	return i, err
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "numeric.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Types:      map[ast.Expr]types.TypeAndValue{},
		Implicits:  map[ast.Node]types.Object{},
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("witness", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	c.collectOrdinaryAnyPackages()
	c.collectOrdinaryJSONInt64Calls()
	lookup := func(i int) *ast.CallExpr {
		return file.Decls[i].(*ast.FuncDecl).Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
	}
	use, relay := lookup(2), lookup(3)
	if !c.ordinaryJSONInt64Calls[use] || c.ordinaryJSONInt64Calls[relay] {
		t.Fatal("the exact ordinary nil check may consume the opaque numeric error; an escaping error may not")
	}
	e := Emitter{c: c, p: p}
	code := e.emitOrdinaryJSONInt64(use, use.Fun.(*ast.SelectorExpr))
	if !strings.Contains(code, ".int64_result()") || !strings.Contains(code, "None =>") || strings.Contains(code, "f64") {
		t.Fatal(code)
	}
}
