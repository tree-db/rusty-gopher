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

func TestStockExternalFMAKeepsDirectAndPortableTestLanesSeparate(t *testing.T) {
	const source = `package math_test
import . "math"
import "testing"
var retained = FMA
var values = []struct{x,y,z,w float64}{
	{5e-324,0.5000000000000001,-5e-324,Copysign(0,-1)},
	{1,1,-1,0},
}
func classAndSign(x,y float64) bool {
	switch {
	case IsNaN(x) && IsNaN(y):
		return true
	case x == y:
		return Signbit(x) == Signbit(y)
	}
	return false
}
func TestNeutral(t *testing.T) {
	for _, c := range values {
		got := FMA(c.x,c.y,c.z)
		if !classAndSign(got,c.w) { t.Errorf("direct %g %g %g got %g want %g", c.x,c.y,c.z,got,c.w) }
		got = retained(c.x,c.y,c.z)
		if !classAndSign(got,c.w) { t.Errorf("retained %g %g %g got %g want %g", c.x,c.y,c.z,got,c.w) }
	}
}
`
	plan := func(src string) *stockExternalMathPlan {
		t.Helper()
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "table.go", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			Implicits: map[ast.Node]types.Object{},
		}
		pkg, err := (&types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}).Check("math_test", fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
		p.ForTest = "math"
		var math *types.Package
		for _, dep := range pkg.Imports() {
			if dep.Path() == "math" {
				math = dep
			}
		}
		var root *ast.FuncDecl
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == "TestNeutral" {
				root = f
			}
		}
		c := &Compiler{heapProfileName: heapMode, standardMathPredicates: true, fs: fs}
		got, _ := c.planStockExternalMath(p, math, root)
		return got
	}
	q := plan(source)
	if q == nil || q.fma == nil || q.fma.direct == q.fma.portable || !q.fma.aliasFirst ||
		q.fma.used || len(q.order) != 1 || len(q.order[0].literal.Elts) != 2 || len(q.ranges) != 1 {
		t.Fatal("original-shaped numerical comparator did not keep a separate pure function slot and range")
	}
	for _, bad := range []string{
		strings.Replace(source, "retained(c.x,c.y,c.z)", "retained(c.y,c.x,c.z)", 1),
		strings.Replace(source, "return Signbit(x) == Signbit(y)", "return Float64bits(x) == Float64bits(y)", 1),
		strings.Replace(source, `"direct %g %g %g got %g want %g"`, `"direct %g %g %g got %x want %g"`, 1),
		source + "\nfunc escape() { _ = retained }\n",
		source + "\nfunc mutate() { values = values[:0] }\n",
	} {
		if bad == source || plan(bad) != nil {
			t.Fatal("alternate operands, raw-bit observation or mutable/escaped state gained a selected test lease")
		}
	}
}
