package compiler

import (
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestFixedFloatMatrixNamedOwnerRetainsLiveRowAndSwapPhases(t *testing.T) {
	const input = `package matrix

type cells struct {
	values [514][2]float64
	tag [514]int32
	more [514]float64
}

func exchange(row *[2]float64) {
	row[0], row[1] = row[1], row[0]
}
func next() float64 { return 3 }
func wrap(i, j int32) *cells {
	var p cells
	p.values[i][j] = next()
	p.tag[i], p.more[j] = p.tag[j], p.more[i]
	exchange(&p.values[i])
	return &p
}
`
	fs := token.NewFileSet()
	p := typedRandSourcePackage(t, fs, importer.Default(), "example.invalid/matrix", input)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.collectFixedFloatRows()
	leaf := p.Type.Scope().Lookup("exchange").(*types.Func)
	planned := c.fixedFloatRowFuncs[leaf]
	if planned == nil || planned.width != 2 || len(c.fixedFloatRowSites) != 1 {
		t.Fatal("one real row handle must reach one closed pointer-formal helper")
	}
	var f *ast.FuncDecl
	for _, d := range p.Files[0].Decls {
		if f0, ok := d.(*ast.FuncDecl); ok && f0.Name.Name == "wrap" {
			f = f0
		}
	}
	if f == nil {
		t.Fatal("missing wrapper")
	}
	sig := p.Info.Defs[f.Name].Type().(*types.Signature)
	e := Emitter{p: p, c: c, fixedFloatMatrixBody: f.Body, fixedFloatMatrixSignature: sig}
	e.slots = e.findSlots(f, sig)
	store := f.Body.List[1].(*ast.AssignStmt)
	plan := e.fixedFloatMatrixStoreSite(store)
	if plan == nil {
		t.Fatal("matrix cell is not an intermediate row value copy")
	}
	target := e.emitFixedFloatMatrixStore(store, plan)
	rhs, address := strings.Index(target, "g_next()"), strings.Index(target, ".shared_view()")
	if rhs < 0 || address <= rhs || !strings.Contains(target, ".set(_g_matrix_row, _g_matrix_values)") {
		t.Fatalf("expected RHS before the live backing write: %s", target)
	}
	swap := e.parallelFixedMatrixOwnerFields(f.Body.List[2].(*ast.AssignStmt))
	if strings.Count(swap, ".set(") != 2 ||
		strings.Index(swap, "let (_g_matrix_multi_rhs0, _g_matrix_multi_rhs1)") >= strings.Index(swap, ".set(") {
		t.Fatalf("expected both real RHS reads before the ordered stores: %s", swap)
	}
	call := f.Body.List[3].(*ast.ExprStmt).X.(*ast.CallExpr)
	arg := e.emitFixedFloatRowArgument(call)
	if !strings.Contains(arg, ".float_row_address(") || strings.Contains(arg, ".get(") || !c.usesFixedFloatRows {
		t.Fatalf("expected a shared backing offset without a row snapshot: %s", arg)
	}
	var swapRow string
	for _, d := range p.Files[0].Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "exchange" {
			swapRow = e.parallelFixedFloatRowCells(fn.Body.List[0].(*ast.AssignStmt))
		}
	}
	if strings.Count(swapRow, ".get(") != 2 || strings.Count(swapRow, ".set(") != 2 ||
		strings.LastIndex(swapRow, ".get(") >= strings.Index(swapRow, ".set(") {
		t.Fatalf("both reads must observe the old aliased row before either write: %s", swapRow)
	}
}

func TestFixedFloatRowProofRejectsValidEscapeAndAlternatePointerCall(t *testing.T) {
	const input = `package matrix
type cells struct { values [12][2]float64 }
func observe(r *[2]float64) { r[0] = r[1] }
func wrap(i int) {
	var p cells
	observe(&p.values[i])
}
`
	for _, tc := range []struct {
		label, source string
	}{
		{"whole pointer also passed", input + "func local() { var r [2]float64; observe(&r) }\n"},
		{"callable escapes", input + "var saved = observe\n"},
		{"cell address escapes", strings.Replace(input, "r[0] = r[1]", "_ = &r[0]; r[0] = r[1]", 1)},
		{"row index not statically fixed", strings.Replace(input, "r[0] = r[1]", "i := 1; r[0] = r[i]", 1)},
		{"capture", strings.Replace(input, "r[0] = r[1]", "func(){ r[0] = r[1] }()", 1)},
	} {
		t.Run(tc.label, func(t *testing.T) {
			fs := token.NewFileSet()
			p := typedRandSourcePackage(t, fs, importer.Default(), "example.invalid/matrix", tc.source)
			c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
			c.collectFixedFloatRows()
			if len(c.fixedFloatRowFuncs) != 0 || len(c.fixedFloatRowSites) != 0 {
				t.Fatal("the private row ABI must stay unadmitted")
			}
		})
	}
}
