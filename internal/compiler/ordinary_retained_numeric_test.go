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

func TestOrdinaryRetainedNumericSeparatesOriginalSourceFromProviderReadiness(t *testing.T) {
	const src = `package p
import "math"
type record struct { argc int; iter bool; callback func(any, []any) any }
type typeErr struct { name string; datum any }
func (e *typeErr) Error() string { return e.name }
func unary(f func(any)any) record { return record{1,false,func(v any,_ []any)any{return f(v)}} }
func binary(f func(any,any,any)any) record { return record{4,false,func(v any,xs []any)any{return f(v,xs[0],xs[1])}} }
func toFloat(x any) (float64,bool) { y,ok := x.(float64); return y,ok }
func one(name string, f func(float64)float64) record {
	return unary(func(v any) any {
		x, ok := toFloat(v)
		if !ok { return &typeErr{name,v} }
		return f(x)
	})
}
func two(name string, f func(float64,float64)float64) record {
	return binary(func(_, x, y any) any {
		l, ok := toFloat(x)
		if !ok { return &typeErr{name,x} }
		r, ok := toFloat(y)
		if !ok { return &typeErr{name,y} }
		return f(l,r)
	})
}
func local(x float64) float64 { return x }
func options() []record { return []record{one("abs",math.Abs),two("copy",math.Copysign),one("local",local)} }
`
	plan := func(src string) *ordinaryRetainedNumeric {
		t.Helper()
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, "numeric.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			Implicits: map[ast.Node]types.Object{},
		}
		pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.invalid/numeric", fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
		st := pkg.Scope()
		return prepareOrdinaryRetainedNumeric(p, st.Lookup("record").Type().(*types.Named),
			st.Lookup("toFloat").(*types.Func), st.Lookup("typeErr").Type().(*types.Named), pkg.Imports()[0])
	}
	q := plan(src)
	if q == nil || len(q.wrappers) != 2 || len(q.arguments) != 3 || len(q.invokes) != 2 {
		t.Fatalf("expected original-shaped wrappers, two canonical stock items, and one local function: %#v", q)
	}
	stock := 0
	for expr, arg := range q.arguments {
		if s, _ := expr.(*ast.SelectorExpr); q.observesStockValue(q.pkg, s, arg.fn) {
			stock++
		}
	}
	if stock != 2 {
		t.Fatalf("matched %d stock sites instead of two independently typed selectors", stock)
	}
	if q.withVerifiedNumericalProviders(func(*types.Func, int) *ordinaryRetainedNativeFloat { return nil },
		func(*Package, *types.Func) bool { return true },
		func(*Package, *ast.ReturnStmt) bool { return true }) != nil {
		t.Fatal("a typed stock roster is not numerical runtime evidence")
	}
	probe := plan(strings.Replace(src, "math.Abs", "math.Sin", 1))
	if probe == nil {
		t.Fatal("missing real canonical provider probe")
	}
	c := &Compiler{heapGoRoot: "/probe-go", heapProfileName: heapMode, standardMathPredicates: true}
	trig := &preparedNativeStockTrig{compiler: c, root: c.heapGoRoot, stock: probe.stock, used: map[string]bool{}}
	driver := func(fn *types.Func, arity int) *ordinaryRetainedNativeFloat { return trig.retainedFloat(c, fn, arity) }
	file := probe.pkg.Files[0]
	im := file.Imports[0]
	ready := probe.prepareRetainedStockFileSites(c, probe.pkg, file, im, driver)
	if ready == nil || len(ready.native) != 1 {
		t.Fatal("the actual semantically ready Sin site should not grant Copysign")
	}
	if c.usesFloat || len(trig.used) != 0 || c.nativeStockTrig != nil {
		t.Fatal("a pure physical stock site unexpectedly enabled runtime emission")
	}
	for sel, row := range ready.native {
		if row.provider.fn.Name() != "Sin" || !ready.owns(c, probe.pkg, file, im, sel, row.provider.fn) {
			t.Fatal("the accepted ticket is not the exact original Sin expression")
		}
		foreign := &ast.ImportSpec{Path: im.Path}
		if ready.owns(c, probe.pkg, file, foreign, sel, row.provider.fn) ||
			probe.prepareRetainedStockFileSites(c, probe.pkg, file, foreign, driver) != nil {
			t.Fatal("a path lookalike import cannot reuse an actual file ticket")
		}
	}
	if probe.withVerifiedNumericalProviders(driver, func(*Package, *types.Func) bool { return true },
		func(*Package, *ast.ReturnStmt) bool { return true }) != nil {
		t.Fatal("a qualified stock subset must not admit the other real registry values")
	}
	for _, w := range q.wrappers {
		if arity := q.arityExtra().literal(q.pkg, w.intoArity, w.literal.lit, w.literal.sig); arity != w.literal {
			t.Fatal("lost the exact inner literal at the checked arity factory")
		}
	}
	for _, s := range []string{
		strings.Replace(src, "return f(l,r)", "return f(r,l)", 1),
		strings.Replace(src, "&typeErr{name,y}", "&typeErr{name,x}", 1),
		strings.Replace(src, "l, ok := toFloat(x)", "l, ok := toFloat(y)", 1),
		src + "\nvar _ = two\n",
	} {
		if plan(s) != nil {
			t.Fatal("wrong operand order, original error value or unowned function use was admitted")
		}
	}
}
