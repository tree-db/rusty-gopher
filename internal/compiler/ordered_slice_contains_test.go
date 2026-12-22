package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrderedSliceContainsTypedAdmission(t *testing.T) {
	// These are all valid Go calls. Check the typed selector and the real
	// read-order scan without translating or executing a rejected case.
	const source = `package admission
import stock "slices"
type definedSlice []int
type aliasSlice = []int
type definedElement string
type definedStringHeader []string
type row struct { needle string; header []string; named definedStringHeader; namedNeedle definedElement }
type embedded struct { row }
var globalRow row
func newRow() row { return row{} }
type checker struct{}
func (checker) Contains([]int, int) bool { return false }
var globalSlice []int
var globalTarget, ticks int
func fetchSlice() []int { ticks++; return []int{ticks} }
func fetchTarget() int { ticks++; return ticks }
func intLocal(s []int, x int) bool { return stock.Contains(s, x) }
func stringLocal(s []string, x string) bool { return stock.Contains(s, x) }
func valueNeedle(s []string, r row) bool { return stock.Contains(s, r.needle) }
func pointerHeader(r *row) bool { return stock.Contains(r.header, "name") }
func pointerNeedle(s []string, r *row) bool { return stock.Contains(s, r.needle) }
func valueHeader(r row) bool { return stock.Contains(r.header, "name") }
func promotedNeedle(s []string, r embedded) bool { return stock.Contains(s, r.needle) }
func promotedHeader(r *embedded) bool { return stock.Contains(r.header, "name") }
func globalFieldNeedle(s []string) bool { return stock.Contains(s, globalRow.needle) }
func effectfulFieldNeedle(s []string) bool { return stock.Contains(s, newRow().needle) }
func definedFieldHeader(r *row) bool { return stock.Contains[[]string, string](r.named, "name") }
func definedFieldNeedle(s []definedElement, r row) bool { return stock.Contains(s, r.namedNeedle) }
func aliasLocal(s aliasSlice) bool { return stock.Contains(s, 2) }
func builtinNil() bool { return stock.Contains[[]int, int](nil, 2) }
func definedHeader(s definedSlice) bool { return stock.Contains[[]int, int](s, 2) }
func namedElement(s []definedElement, x definedElement) bool { return stock.Contains(s, x) }
func int64Width(s []int64, x int64) bool { return stock.Contains(s, x) }
func byteWidth(s []byte, x byte) bool { return stock.Contains(s, x) }
func packageHeader() bool { return stock.Contains(globalSlice, 1) }
func packageTarget(s []int) bool { return stock.Contains(s, globalTarget) }
func effectfulHeader() bool { return stock.Contains(fetchSlice(), 1) }
func effectfulTarget(s []int) bool { return stock.Contains(s, fetchTarget()) }
func methodLookalike(c checker, s []int) bool { return c.Contains(s, 1) }
func afterOrderedSupported(s []int, x int) bool {
	_ = stock.IsSorted(s)
	return stock.Contains(s, x)
}
func afterOrderedRejected(s []int, other definedSlice) bool {
	_ = stock.IsSorted(s)
	return stock.Contains[[]int, int](other, 1)
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "contains-admission.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Instances:  make(map[*ast.Ident]types.Instance),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := cfg.Check("example.invalid/contains-admission", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	funcs := make(map[string]*ast.FuncDecl)
	for _, decl := range file.Decls {
		if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil {
			funcs[f.Name.Name] = f
		}
	}
	for _, tc := range []struct {
		name        string
		want        bool
		orderedRead bool
	}{
		{name: "intLocal", want: true},
		{name: "stringLocal", want: true},
		{name: "valueNeedle", want: true},
		{name: "pointerHeader", want: true},
		{name: "pointerNeedle"},
		{name: "valueHeader"},
		{name: "promotedNeedle"},
		{name: "promotedHeader"},
		{name: "globalFieldNeedle"},
		{name: "effectfulFieldNeedle"},
		{name: "definedFieldHeader"},
		{name: "definedFieldNeedle"},
		{name: "aliasLocal", want: true},
		{name: "builtinNil", want: true},
		{name: "definedHeader"},
		{name: "namedElement"},
		{name: "int64Width"},
		{name: "byteWidth"},
		{name: "packageHeader"},
		{name: "packageTarget"},
		{name: "effectfulHeader"},
		{name: "effectfulTarget"},
		{name: "methodLookalike"},
		{name: "afterOrderedSupported", want: true, orderedRead: true},
		{name: "afterOrderedRejected", orderedRead: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := funcs[tc.name]
			root := *file
			root.Decls = []ast.Decl{f}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{&root}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, standardOrderedSlices: true}
			ret := f.Body.List[len(f.Body.List)-1].(*ast.ReturnStmt)
			call := ret.Results[0].(*ast.CallExpr)
			if id := c.standardOrderedSliceRead(p, call); (id != nil) != tc.want || id != nil && id.Name != "Contains" {
				t.Errorf("stock Contains selector = %v; want admitted %v", id, tc.want)
			}
			c.collectOrderedSliceReadOrder()
			if c.orderedSliceContainsOrder != tc.want || c.orderedSliceReadOrder != (tc.want || tc.orderedRead) ||
				c.usesOrderedSliceContains {
				t.Errorf("scan Contains/read/emitted = %v/%v/%v; want %v/%v/false", c.orderedSliceContainsOrder,
					c.orderedSliceReadOrder, c.usesOrderedSliceContains, tc.want, tc.want || tc.orderedRead)
			}
		})
	}
}
