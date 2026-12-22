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

func TestOrdinaryJSONNumberTagRetainsExactSpelling(t *testing.T) {
	const src = `package witness

import "encoding/json"
type Number string
func see(v any) string {
	switch n := v.(type) {
	case json.Number: return n.String()
	case string: return n
	default: return "-"
	}
}
func box() any { return json.Number("9007199254740993") }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "json_number.go", src, parser.SkipObjectResolution)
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
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("witness", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p}
	c.collectOrdinaryAnyPackages()
	if !e.ordinaryAnyCollections() || exactOrdinaryJSONNumber(pkg.Scope().Lookup("Number").Type()) {
		t.Fatal("the real standard identity and its typed use are required")
	}
	branch := f.Decls[2].(*ast.FuncDecl).Body.List[0].(*ast.TypeSwitchStmt)
	render := e.ordinaryAnyTypeSwitch(branch, types.Typ[types.String])
	if !strings.Contains(render, "::JsonNumber(_g_case_value)") ||
		!strings.Contains(render, "::Str(_g_case_value)") ||
		!strings.Contains(render, ".into_text()") {
		t.Fatal(render)
	}
	box := f.Decls[3].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0]
	target := types.Universe.Lookup("any").Type()
	render = e.ordinaryAnyBox(box, target)
	if !strings.HasPrefix(render, ordinaryAnyRustType+"::JsonNumber("+ordinaryJSONNumberRustType+"(") ||
		strings.Contains(render, "f64") {
		t.Fatal(render)
	}
	rt := string(c.ordinaryAnyRuntime())
	if !strings.Contains(rt, "JsonNumber(JsonNumber)") || !strings.Contains(rt, "pub struct JsonNumber(") {
		t.Fatal(rt)
	}
}
