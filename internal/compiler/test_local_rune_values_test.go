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

func TestExactLocalRuneSliceTestValues(t *testing.T) {
	const source = `package probe
import ("reflect"; "testing")
type Named []rune
var global []rune
func run(t *testing.T) {
	var nilRunes []rune
	empty := []rune{}
	a, b := []rune{'é', '猫'}, []int32{'é', '猫'}
	box := struct { runes []rune }{a}
	named := Named(a)
	_ = reflect.DeepEqual(nilRunes, empty)
	_ = reflect.DeepEqual(a, b)
	_ = reflect.DeepEqual(a, global)
	_ = reflect.DeepEqual(a, box.runes)
	_ = reflect.DeepEqual(a, named)
	if !reflect.DeepEqual(a, b) { t.Fatalf("%q %q", a, b) }
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "runes_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.test/runes", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{"example.test/runes": p}}
	h := pkg.Scope().Lookup("run").Type().(*types.Signature).Params().At(0)
	e := Emitter{c: c, p: p, test: true, testHandles: map[*types.Var]bool{h: true}}
	var deeps []*ast.CallExpr
	var formatted *ast.CallExpr
	ast.Inspect(f, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if workerStockCall(c, p, call, "reflect", "DeepEqual") {
			deeps = append(deeps, call)
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Fatalf" {
			formatted = call
		}
		return true
	})
	if len(deeps) != 6 || formatted == nil {
		t.Fatalf("missing exact typed source sites")
	}
	for i, call := range deeps {
		want := i == 0 || i == 1 || i == 5
		if got := e.localTestRuneSliceRead(call.Args[0]) && e.localTestRuneSliceRead(call.Args[1]); got != want {
			t.Errorf("ordinary exact rune operand admission %d: %v", i, got)
		}
		if want {
			out := e.equalTestValues(call)
			if !strings.Contains(out, ".is_nil() == ") || strings.Count(out, ".with_values(") != 2 {
				t.Fatalf("comparison lost nil distinction or frozen slice reads: %q", out)
			}
		}
	}
	got := e.formatBytes(formatted, true)
	if !c.usesConcreteIntDeepEqual || !c.usesRuneCtorQuote ||
		strings.Count(got, "crate::go_string::append_rune_fixture_quote(") != 2 {
		t.Fatalf("typed quoted rune-slice diagnostics not emitted: %q", got)
	}
	noTest := e
	noTest.testHandles = nil
	if noTest.localTestRuneSliceRead(deeps[0].Args[0]) {
		t.Fatal("test rune-slice admission escaped the active test")
	}
}
