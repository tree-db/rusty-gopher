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

func TestStockGeneralFloat64DiagnosticsUseExactArgumentLayout(t *testing.T) {
	const source = `package probes
import "testing"
type namedFloat float64
func root(t *testing.T, x float64, y namedFloat, z float32) {
	t.Errorf("got %g / want %g", x, x)
	t.Errorf("%g", y)
	t.Errorf("%g", z)
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "general_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.invalid/probes", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{heapProfileName: heapMode, pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p, test: true}
	f := file.Decls[2].(*ast.FuncDecl)
	d, errText := readFormatDirective("%g", 1, true)
	if errText != "" || d.end != 1 {
		t.Fatalf("bare diagnostics cursor: %v, %q", d, errText)
	}
	for _, format := range []string{"%.3g", "%+g", "%5g", "%G", "%[1]g", "%*g"} {
		if _, why := readFormatDirective(format, 1, true); why == "" {
			t.Fatalf("unproved layout accepted: %q", format)
		}
	}
	if _, why := readFormatDirective("%g", 1, false); why == "" {
		t.Fatal("general fmt route accepted a test-only verb")
	}
	for i, stmt := range f.Body.List {
		n := stmt.(*ast.ExprStmt).X.(*ast.CallExpr)
		if e.stockTestGeneralFloat64(n, d, info.TypeOf(n.Args[1])) != (i == 0) {
			t.Fatalf("wrong native role for diagnostic %d", i)
		}
		if i == 0 {
			rendered := e.formatBytes(n, true)
			if strings.Count(rendered, "append_go_shortest_f64(") != 2 || strings.Count(rendered, "let _g_format_arg_") != 2 ||
				!c.usesGoShortestFloat || !c.usesFloat || c.floatProduction {
				t.Fatalf("wrong exact typed staging: %q", rendered)
			}
		}
	}
	c.collectNumericTestDiagnosticOrder()
	if !c.numericTestDiagOrder {
		t.Fatal("shortest binary64 diagnostics lack existing scalar-order proof")
	}
}
