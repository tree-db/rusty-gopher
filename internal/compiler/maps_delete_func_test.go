package compiler

import (
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestMapsDeleteFuncClosedTotalAdmission(t *testing.T) {
	const prefix = `package example
import stock "maps"
const positiveDivisor = 3
var global = map[string]int{"one": 1}
func named(k string, v int) bool { return v > 0 }
func run(m map[string]int, limit int) {
	`
	fset := token.NewFileSet()
	cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for _, tc := range []struct {
		name, call string
		want       bool
	}{
		{"stock_remainder", "stock.DeleteFunc(m,func(k string,v int)bool{return v%2!=0})", true},
		{"branch_composition", "stock.DeleteFunc[map[string]int,string,int](m,func(k string,v int)bool{return k!=\"keep\" && (v < -2 || v%3==1)})", true},
		{"constant", "stock.DeleteFunc(m,func(k string,v int)bool{return false})", true},
		{"named_constant_divisor", "stock.DeleteFunc(m,func(k string,v int)bool{return v%positiveDivisor==1})", true},
		{"outer_local", "stock.DeleteFunc(m,func(k string,v int)bool{return v>limit})", false},
		{"call", "stock.DeleteFunc(m,func(k string,v int)bool{return len(k)>0})", false},
		{"named_callback", "stock.DeleteFunc(m,named)", false},
		{"package_header", "stock.DeleteFunc(global,func(k string,v int)bool{return false})", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(fset, tc.name+".go", prefix+tc.call+"\n}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:      map[*ast.Ident]types.Object{},
				Uses:      map[*ast.Ident]types.Object{},
				Types:     map[ast.Expr]types.TypeAndValue{},
				Instances: map[*ast.Ident]types.Instance{},
			}
			typed, err := cfg.Check("example.invalid/map-delete-func-admission", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: typed, Info: info, Files: []*ast.File{f}}
			c := &Compiler{}
			run := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			call := run.Body.List[0].(*ast.ExprStmt).X.(*ast.CallExpr)
			plan := c.exactMapsDeleteFunc(p, call)
			if (plan != nil) != tc.want {
				t.Fatalf("admitted = %v, want %v", plan != nil, tc.want)
			}
			if tc.name == "stock_remainder" {
				checkMapsDeleteFuncDivisorMetadata(t, fset, p, call, plan)
			}
		})
	}
}

func checkMapsDeleteFuncDivisorMetadata(t *testing.T, fset *token.FileSet, p *Package, call *ast.CallExpr, plan *mapDeleteFuncPlan) {
	t.Helper()
	comparison, ok := ast.Unparen(plan.result).(*ast.BinaryExpr)
	if !ok || comparison.Op != token.NEQ {
		t.Fatal("stock predicate is not the expected comparison")
	}
	remainder, ok := ast.Unparen(comparison.X).(*ast.BinaryExpr)
	if !ok || remainder.Op != token.REM {
		t.Fatal("stock predicate has no expected remainder")
	}
	divisor := ast.Unparen(remainder.Y)
	original := p.Info.Types[divisor]
	if original.Value == nil || original.Value.Kind() != constant.Int || constant.Sign(original.Value) <= 0 {
		t.Fatal("stock divisor is not a checked positive integer")
	}

	assertCensus := func(t *testing.T, want bool) {
		t.Helper()
		c := &Compiler{fs: fset, pkgs: map[string]*Package{p.Type.Path(): p}}
		admitted := c.exactMapsDeleteFunc(p, call) != nil
		c.collectMapsDeleteFunc()
		planned := c.mapsDeleteFuncCalls[call] != nil
		if admitted != want || planned != want || c.mapConsumerGraph() != want {
			t.Fatalf("admitted = %v, planned = %v, map consumer = %v; want %v", admitted, planned, c.mapConsumerGraph(), want)
		}
	}
	assertCensus(t, true)
	// Keep the original valid source and AST. Check the guard using only
	// an altered typed constant value, without lowering a predicate.
	for _, tc := range []struct {
		name  string
		value constant.Value
	}{
		{"missing_value", nil},
		{"non_integer_value", constant.MakeBool(true)},
		{"zero_value", constant.MakeInt64(0)},
		{"negative_value", constant.MakeInt64(-1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := original
			changed.Value = tc.value
			p.Info.Types[divisor] = changed
			defer func() { p.Info.Types[divisor] = original }()
			assertCensus(t, false)
		})
	}
	assertCensus(t, true)
}
