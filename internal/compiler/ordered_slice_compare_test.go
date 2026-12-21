package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrderedSliceCompareTypedAdmission(t *testing.T) {
	fset := token.NewFileSet()
	cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for _, tc := range []struct {
		name, call string
		admit      bool
	}{
		{"exact_int", "stock.Compare(xs, ys)", true},
		{"exact_bytestring", "stock.Compare(ss, []string{\"z\"})", true},
		{"exact_explicit_nil", "stock.Compare[[]int, int](nil, ys)", true},
		{"slice_alias", "stock.Compare(alias(xs), ys)", true},
		{"named_actual", "stock.Compare[[]int, int](named(xs), ys)", false},
		{"named_element", "stock.Compare([]element{1}, []element{2})", false},
		{"other_width", "stock.Compare([]int64{1}, []int64{2})", false},
		{"float", "stock.Compare([]float64{1}, []float64{2})", false},
		{"same_spelling_method", "local{}.Compare(xs, ys)", false},
		{"function_value_use", "compare(xs, ys)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The preceding ordered read must not mask Compare's separate
			// preflight, and the following valid Go is only type-checked.
			const prefix = `package proof
import stock "slices"

type named []int
type alias = []int
type element int
type local struct{}
func (local) Compare(a, b []int) int { return len(a) - len(b) }

func run(xs, ys []int, ss []string, compare func([]int, []int) int) {
	stock.IsSorted(xs)
	`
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
			typed, err := cfg.Check("example.invalid/compare-admission", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			stmt := f.Decls[len(f.Decls)-1].(*ast.FuncDecl).Body.List[1].(*ast.ExprStmt)
			call := stmt.X.(*ast.CallExpr)
			p := &Package{Type: typed, Files: []*ast.File{f}, Info: info}
			c := &Compiler{fs: fset, pkgs: map[string]*Package{typed.Path(): p}, standardOrderedSlices: true}
			if got := c.standardOrderedSliceRead(p, call) != nil; got != tc.admit {
				t.Fatalf("Compare direct admission = %v, want %v", got, tc.admit)
			}
			c.collectOrderedSliceReadOrder()
			if !c.orderedSliceReadOrder || c.orderedSliceCompareOrder != tc.admit {
				t.Fatalf("ordered slice preflight: known %v, Compare %v, want Compare %v",
					c.orderedSliceReadOrder, c.orderedSliceCompareOrder, tc.admit)
			}
		})
	}
}

// The program below is the ordinary two-call alias witness, not an
// unsupported program. Never run its Go source or the translator here;
// the second probe only toggles the existing compiler's typed metadata.
func TestOrderedSliceCompareChecksStableEffectfulInputs(t *testing.T) {
	const positive = `package proof
import stock "slices"
func left(data, trace []int) []int {
	trace[0] = trace[0]*10 + 1
	return data[1:3]
}
func right(data, trace []int) []int {
	trace[0] = trace[0]*10 + 2
	data[1] = 7
	return data[1:3]
}
func run() int {
	data := []int{100, 1, 9, 777}
	trace := []int{0}
	return stock.Compare(left(data, trace), right(data, trace))
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "compare-positive.go", positive, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Types:      map[ast.Expr]types.TypeAndValue{},
		Instances:  map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	typed, err := cfg.Check("example.invalid/compare-stable-inputs", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: typed, Files: []*ast.File{file}, Info: info}
	c := &Compiler{fs: fset, pkgs: map[string]*Package{typed.Path(): p}, standardOrderedSlices: true}
	c.collectOrderedSliceReadOrder()
	c.collectOpenScalarUnstable()
	e := Emitter{c: c, p: p}
	fn := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
	ret := fn.Body.List[len(fn.Body.List)-1].(*ast.ReturnStmt)
	call := ret.Results[0].(*ast.CallExpr)
	if c.standardOrderedSliceRead(p, call) == nil || !c.orderedSliceReadOrder || !c.orderedSliceCompareOrder {
		t.Fatal("positive Compare did not reach ordered-slice preflight")
	}
	for _, arg := range call.Args {
		if status := e.goOperandOrder(arg); !status.call || status.unorderedEffect {
			t.Fatal("the probe must exercise an ordinary effectful lexical argument")
		}
	}
	e.checkSiblingTrapOrder(call.Args, "ordinary Compare alias test")
	e.checkOrderedSliceCompareSnapshots(call)
	if got := e.orderedSliceCompareUnstableInput(call); got != nil {
		t.Fatal("stable lexical inputs should not produce a snapshot blocker")
	}

	first := call.Args[0].(*ast.CallExpr)
	traceUse := first.Args[1].(*ast.Ident)
	trace := p.Info.ObjectOf(traceUse).(*types.Var)
	c.openScalarUnstable[trace] = true
	if got := e.orderedSliceCompareUnstableInput(call); got != traceUse {
		t.Fatalf("synthetic instability should be attributed to the earliest bound trace input, got %T", got)
	}
	delete(c.openScalarUnstable, trace)
	e.checkOrderedSliceCompareSnapshots(call)
}
