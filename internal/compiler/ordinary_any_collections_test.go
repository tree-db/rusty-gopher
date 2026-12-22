package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryAnyCollectionTypesAndDistinctNil(t *testing.T) {
	const source = `package example

func size(v any) int {
	switch v := v.(type) {
	case []any:
		return len(v)
	case map[string]any:
		return len(v)
	case nil:
		return -1
	default:
		return -2
	}
}

func view(v any) ([]any, bool) {
	result, ok := v.([]any)
	return result, ok
}

func box(s []any) any {
	return s
}

func object(m map[string]any) any {
	return m
}

func isFalse(v any) bool {
	return v == false
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "value.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
	}
	const path = "example.invalid/recursive-values"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	c.collectOrdinaryAnyPackages()
	if !c.ordinaryAnyCollectionPackages[pkg] || !c.ordinaryAnyPackages[pkg] {
		t.Fatal("closed typed slice and map arms should qualify the recursive data runtime")
	}
	e := Emitter{c: c, p: p}
	body := f.Decls[0].(*ast.FuncDecl).Body.List[0].(*ast.TypeSwitchStmt)
	code := e.ordinaryAnyTypeSwitch(body, types.Typ[types.Int])
	if !strings.Contains(code, "::Array(") || !strings.Contains(code, "::Object(") ||
		!strings.Contains(code, "::Nil") || !strings.Contains(code, "_g_case_value).clone()") {
		t.Fatalf("map, slice and nil tags must stay distinct while retaining live backing: %s", code)
	}
	assertion := f.Decls[1].(*ast.FuncDecl).Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.TypeAssertExpr)
	rust := e.ordinaryCollectionAssertion(assertion)
	if !strings.Contains(rust, "::Array(_g_any_value) => (_g_any_value, true)") ||
		!strings.Contains(rust, "::default(), false") || strings.Count(rust, "g_v") != 1 {
		t.Fatalf("comma-ok array assertion must evaluate once with the typed nil default: %s", rust)
	}
	for i, tag := range []string{"Array", "Object"} {
		x := f.Decls[i+2].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0]
		emitted := e.ordinaryAnyBox(x, types.Universe.Lookup("any").Type())
		if !strings.HasPrefix(emitted, ordinaryAnyRustType+"::"+tag+"(") {
			t.Fatalf("boxing a concrete header must keep its tag even if nil: %s", emitted)
		}
	}
	binary := f.Decls[4].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
	flagCheck := e.ordinaryCollectionBoolComparison(binary)
	if !strings.Contains(flagCheck, "::Bool(_g_v) if _g_v == _g_cmp_r") || strings.Count(flagCheck, "g_v") != 3 {
		t.Fatalf("a concrete false comparison must not compare collection values: %s", flagCheck)
	}
	fixed := types.NewArray(types.Universe.Lookup("any").Type(), 3)
	fn := types.NewSignatureType(nil, nil, nil, types.NewTuple(), types.NewTuple(), false)
	if ordinaryAnyCollectionTag(fixed) != "" || ordinaryAnyCollectionTag(fn) != "" {
		t.Fatal("bytecode operand tuples and executable handles must not be collection tags")
	}
}
