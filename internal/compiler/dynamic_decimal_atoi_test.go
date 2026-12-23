package compiler

import (
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"testing"
)

func TestDynamicDecimalAtoiTypedPresence(t *testing.T) {
	const source = `package example
import decimal "strconv"
func parse(s string) (int, bool) {
	n, err := decimal.Atoi(s)
	return n, nil == err
}
func discard(s string) int {
	n, _ := decimal.Atoi(s)
	return n
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "parse.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check(
		"example.invalid/live-decimal", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, standardLiteralStrconv: true}
	binding := f.Decls[1].(*ast.FuncDecl).Body.List[0].(*ast.AssignStmt)
	first := binding.Rhs[0].(*ast.CallExpr)
	got := c.planDynamicDecimalAtoi(p)
	if len(got) != 2 || !got[first] {
		t.Fatalf("expected only the exact stock nil-check and discard calls: %v", got)
	}
	c.dynamicDecimalAtoiCalls = got
	e := Emitter{c: c, p: p}
	code := e.emitDynamicDecimalAtoiCall(first)
	if !c.usesDynamicDecimalAtoi || strings.Count(code, "g_s") != 1 ||
		!strings.Contains(code, "crate::go_atoi::parse(") ||
		!strings.Contains(code, "match _rg_atoi_error") {
		t.Fatalf("live source argument must be evaluated once and both results preserved: %s", code)
	}
	// Change checked use metadata only. Do not lower or run an outside use.
	outside := ast.NewIdent("outside")
	info.Uses[outside] = info.Defs[binding.Lhs[1].(*ast.Ident)]
	refused := c.planDynamicDecimalAtoi(p)
	delete(info.Uses, outside)
	if len(refused) != 1 || refused[first] {
		t.Fatalf("uncensused error use changed the independent discard route: %v", refused)
	}
}

func TestDynamicDecimalAtoiGoReference(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Skip("Go Atoi oracle is pinned to 64-bit int")
	}
	for _, tc := range []struct {
		source string
		value  int64
		kind   error
	}{
		{"+00000042", 42, nil},
		{"-9223372036854775808", -9223372036854775808, nil},
		{"9223372036854775807", 9223372036854775807, nil},
		{strings.Repeat("0", 70) + "42", 42, nil},
		{"9223372036854775808", 9223372036854775807, strconv.ErrRange},
		{"-9223372036854775809", -9223372036854775808, strconv.ErrRange},
		{"9223372036854775808x", 0, strconv.ErrSyntax},
		{"18446744073709551616x", 9223372036854775807, strconv.ErrRange},
		{"1844674407370955161x", 0, strconv.ErrSyntax},
		{"-", 0, strconv.ErrSyntax},
		{"12\xff", 0, strconv.ErrSyntax},
	} {
		n, err := strconv.Atoi(tc.source)
		if int64(n) != tc.value || !errors.Is(err, tc.kind) {
			t.Errorf("actual Go Atoi(%q) = %d, %v; want %d, %v", tc.source, n, err, tc.value, tc.kind)
		}
	}
}
