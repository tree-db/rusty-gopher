package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"testing"
)

func effectIIFETypedCommand(t *testing.T, source string) (Emitter, *ast.File) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "main.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/effectful-scalar-iife"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	return Emitter{c: c, p: p}, f
}

func TestEffectIIFEAffectsClosedInitOrder(t *testing.T) {
	e, _ := effectIIFETypedCommand(t, `package main
var _ = func() int { gate = false; return 1 }()
var gate = true
var readback = gate
func main() {}
`)
	rows, err := checkedPackageInitialization(e.p.Type, e.p.Info)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, r := range rows {
		names = append(names, r.destinations[0].Name())
	}
	if !reflect.DeepEqual(names, []string{"gate", "_", "readback"}) {
		t.Fatalf("Go dependency order must include the blank effect: %v", names)
	}
	e.c.planClosedPackageInitialization("omit")
	if len(e.c.closedPackageInit.effectInitializers) != 1 {
		t.Fatal("expected only the original blank IIFE to take the explicit route")
	}
	var code strings.Builder
	for _, row := range rows {
		e.emitClosedPackageInitializer(&code, row)
	}
	emitted := code.String()
	first := strings.Index(emitted, "let _rg_pkg_init_0 = true;")
	effect := strings.Index(emitted, "let _rg_pkg_rhs = false;")
	readback := strings.Index(emitted, ".with(|_rg_pkg_slot| _rg_pkg_slot.borrow().clone())")
	if first < 0 || effect <= first || readback <= effect || strings.Count(emitted, "let _ = { ") != 1 {
		t.Fatalf("initializer effect or subsequent slot read changed order: %s", emitted)
	}
}

func TestEffectIIFEArrayRangeDestinationRunsInLoop(t *testing.T) {
	e, f := effectIIFETypedCommand(t, `package main
func main() {
	var dst [2]int
	q := 0
	for dst[func() int { q++; return 1 }()] = range [3]int{} {
		_ = dst
	}
	for i := range [3]int{} { _ = i }
	for dst[func() int { q++; return 0 }()] = range [0]int{} {}
}
`)
	stmts := f.Decls[0].(*ast.FuncDecl).Body.List
	first := stmts[2].(*ast.RangeStmt)
	p := e.planEffectfulArrayRangeDestination(first)
	if p == nil || p.array.Name() != "dst" {
		t.Fatal("expected the exact locally owned indexed destination plan")
	}
	emitted := e.rangeStmt(first, nil, nil)
	loop := strings.Index(emitted, "for _gri in 0i64..3i64 {")
	step := strings.Index(emitted, "g_q = g_q.wrapping_add(1i64);")
	save := strings.Index(emitted, "g_dst[_rg_range_dst] = _gri;")
	if loop < 0 || step <= loop || save <= step || strings.Count(emitted, "g_q.wrapping_add") != 1 {
		t.Fatalf("write and exactly one index effect must be inside each iteration: %s", emitted)
	}
	if e.planEffectfulArrayRangeDestination(stmts[3].(*ast.RangeStmt)) != nil {
		t.Fatal("ordinary identifier range did not preserve its existing route")
	}
	zero := e.rangeStmt(stmts[4].(*ast.RangeStmt), nil, nil)
	if stop, step := strings.Index(zero, "for _gri in 0i64..0i64 {"), strings.Index(zero, "g_q = g_q.wrapping_add(1i64);"); stop < 0 || step <= stop {
		t.Fatalf("constant zero trip count must guard the index effect: %s", zero)
	}
}
