package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalIntMatrixTestEqualPlan(t *testing.T) {
	// Type-check only. Unplanned operands are never emitted or executed.
	const input = `package proof
import (
	r "reflect"
	"testing"
)
type distinct [][]int
var shared [][]int
func TestSelected(t *testing.T) {
	var a, b [][]int
	_ = r.DeepEqual(a, (b)) // admitted
	_ = r.DeepEqual(b, a) // admitted
	_ = r.DeepEqual(a, [][]int{})
	_ = r.DeepEqual(a, shared)
	_ = r.DeepEqual(a, nil)
	_ = r.DeepEqual([]int{}, []int{})
	var named distinct
	_ = r.DeepEqual(named, named)
	var record struct { field [][]int }
	_ = r.DeepEqual(a, record.field)
	_ = func() { _ = r.DeepEqual(a, b) }
}
func TestOther(t *testing.T) {
	var a, b [][]int
	_ = r.DeepEqual(a, b)
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "matrix_test.go", input, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check("proof", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{pkgs: map[string]*Package{"proof": p}, testRoots: map[*types.Func]bool{
		pkg.Scope().Lookup("TestSelected").(*types.Func): true,
	}}
	c.collectLocalIntMatrixTestEqual()
	if got := len(c.localIntMatrixTestEqual); got != 2 {
		t.Fatalf("planned %d comparisons, want two", got)
	}
	for call := range c.localIntMatrixTestEqual {
		line := fs.Position(call.Pos()).Line
		isExpected := false
		for _, group := range f.Comments {
			isExpected = isExpected || fs.Position(group.Pos()).Line == line && group.Text() == "admitted\n"
		}
		if !isExpected {
			t.Fatalf("unexpected planned comparison on line %d", line)
		}
	}
	for _, check := range []plannedFrontendCheck{plannedBuiltinFallback, plannedNativeOrder, plannedByteCapacity} {
		feature := c.plannedFrontendFeatureFor(check, p)
		if feature == nil || feature.label != localIntMatrixTestEqualFeature {
			t.Fatalf("frontend check %v did not see the typed plan", check)
		}
	}
	if c.usesLocalIntMatrixTestEqual {
		t.Fatal("planning alone must not emit the Rust helper")
	}
}
