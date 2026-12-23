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

func TestLogfFixedBinary64UsesExactDirectiveAndOrder(t *testing.T) {
	const source = `package probes
import "testing"
type binary64 = float64
type namedFloat float64
func root(t *testing.T, noise, expected float64, aliased binary64, named namedFloat, small float32, count int, dyn string, rest []any) {
	t.Logf("%% given %f, expected %.4f", noise, expected)
	t.Logf("%%f %s %0.2f", "sample", 1.25)
	t.Logf("legacy %d", count)
	t.Logf("%v", noise)
	t.Logf("%g", noise)
	t.Logf("%f %d", noise, expected)
	t.Logf(dyn, noise)
	t.Logf("%f", named)
	t.Logf("%f", aliased)
	t.Logf("%f", small)
	t.Logf("%.*f", count, noise)
	t.Logf("%f", rest...)
	t.Logf("%%f", noise)
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "logf_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/logf"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, heapProfileName: heapMode}
	fn := f.Decls[3].(*ast.FuncDecl)
	handle := info.Defs[fn.Type.Params.List[0].Names[0]].(*types.Var)
	e := Emitter{c: c, p: p, test: true, testHandles: map[*types.Var]bool{handle: true}}
	call := func(i int) *ast.CallExpr { return fn.Body.List[i].(*ast.ExprStmt).X.(*ast.CallExpr) }
	for i, wants := range [][]string{{`"{:.6}"`, `"{:.4}"`}, {`"{:.2}"`}, nil} {
		n := call(i)
		wantOrder := legacyFormat
		if len(wants) != 0 {
			wantOrder = fixedBinary64Format
		}
		if got := e.formatOrderCall(n); got != wantOrder {
			t.Fatalf("call %d: order %v, want %v", i, got, wantOrder)
		}
		got := e.testLogf(n)
		if strings.Count(got, "let v: f64 =") != len(wants) ||
			strings.Count(got, "let _g_format_arg_") != len(n.Args)-1 ||
			!strings.Contains(got, `eprint!("{}", text)`) || strings.Contains(got, "_g_failed") {
			t.Fatalf("call %d: wrong staged non-failing log: %s", i, got)
		}
		if i < 2 && !strings.Contains(got, "_g_error_line.push(37);") {
			t.Fatalf("call %d: lost escaped percent: %s", i, got)
		}
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Fatalf("call %d: missing %s in %s", i, want, got)
			}
		}
	}
	if !c.usesFloat || !c.floatFixedFormat || c.floatProduction {
		t.Fatal("Logf did not use the existing non-production fixed formatter")
	}
	for j, want := range []string{
		"Logf binary64 requires a fixed decimal %f directive",
		"Logf binary64 requires a fixed decimal %f directive",
		"Logf binary64 requires a fixed decimal %f directive",
		"formatted calls require a constant format",
		"Logf requires exact builtin scalars",
		"Logf requires exact builtin scalars",
		"Logf requires exact builtin scalars",
		"fixed binary64 format requires",
		"Logf requires exact builtin scalars",
		"format argument count mismatch",
	} {
		i := j + 3
		n := call(i)
		if got := e.formatOrderCall(n); got != legacyFormat {
			t.Fatalf("call %d: unproved order mode %v", i, got)
		}
		func() {
			defer func() {
				if r, ok := recover().(Reject); !ok || r.Code != "unsupported" || !strings.HasPrefix(r.Detail, want) {
					t.Fatalf("call %d: wanted rejection beginning %q, got %#v", i, want, r)
				}
			}()
			_ = e.testLogf(n)
		}()
	}
}
