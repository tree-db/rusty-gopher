package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const openLiveSliceTestReverse = `
func Mirror[E any, S ~[]E](items S) {
 n := len(items)
 half := n / 2
 for left := 0; left < half; left = left + 1 {
  right := n - 1 - left
  items[left], items[right] = items[right], items[left]
 }
}
`

func TestOpenLiveSliceReversalProof(t *testing.T) {
	for _, tc := range []struct {
		name, source  string
		want          bool
		element, view int
	}{
		{"original shape", openLiveSliceTestReverse, true, 0, 1},
		{"other parameter order", strings.ReplaceAll(openLiveSliceTestReverse, "E any, S ~[]E", "S ~[]E, E any"), true, 1, 0},
		{"typed increment", strings.ReplaceAll(openLiveSliceTestReverse, "left = left + 1", "left++"), true, 0, 1},
		{"different universe constraint", strings.ReplaceAll(openLiveSliceTestReverse, "E any", "E comparable"), false, 0, 0},
		{"non mirror divisor", strings.ReplaceAll(openLiveSliceTestReverse, "n / 2", "n / 3"), false, 0, 0},
		{"partial write", strings.ReplaceAll(openLiveSliceTestReverse, "items[right], items[left]", "items[left], items[right]"), false, 0, 0},
		{"other call replaces len", openLiveSliceTestReverse + "func len(any)int{return 2}\n", false, 0, 0},
		{"other operand evaluated", strings.ReplaceAll(openLiveSliceTestReverse, "right := n - 1 - left", "right := n - 1 - left\n println(right)"), false, 0, 0},
		{"private body", strings.ReplaceAll(openLiveSliceTestReverse, "func Mirror", "func mirror"), false, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "mirror.go", "package mirror\n"+tc.source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			i := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{},
			}
			p, err := (&types.Config{Sizes: types.SizesFor("gc", "amd64")}).Check("example.invalid/mirror", fs, []*ast.File{f}, i)
			if err != nil {
				t.Fatal(err)
			}
			d := f.Decls[0].(*ast.FuncDecl)
			plan := openLiveSliceDecl(&Package{GoPackage: GoPackage{Name: p.Name()}, Type: p, Info: i}, d, i.Defs[d.Name].Type().(*types.Signature))
			if (plan != nil) != tc.want {
				t.Fatalf("typed proof=%+v, want admission %t", plan, tc.want)
			}
			if plan != nil && (plan.elementIndex != tc.element || plan.sliceIndex != tc.view) {
				t.Fatalf("typed constraint indexes=%+v, want %d and %d", plan, tc.element, tc.view)
			}
		})
	}
}
