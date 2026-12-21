package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestParallelIntSliceRowPlan(t *testing.T) {
	const preamble = `package proof
type Matrix [][]int
type Row []int
var global [][]int
func values() (int, int) { return 3, 4 }
func run(m, other [][]int, named Matrix, namedRows []Row, i, j, col, a, b int) {
`
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"plain", "m[i][0], m[i][col] = a, b", true},
		{"same column", "m[i][col], m[i][col] = a, b", true},
		{"row alias", "z := m; (z[0])[1], z[0][0] = 7, 8", true},
		{"typed constant", "const r int = 0; m[r][0], m[0][1] = a, b", true},
		{"different base", "m[i][0], other[i][1] = a, b", false},
		{"different row", "m[i][0], m[j][1] = a, b", false},
		{"constant versus local row", "m[0][0], m[i][1] = a, b", false},
		{"defined outer", "named[i][0], named[i][1] = a, b", false},
		{"defined inner", "namedRows[i][0], namedRows[i][1] = a, b", false},
		{"global", "global[i][0], global[i][1] = a, b", false},
		{"computed column", "m[i][0], m[i][col+1] = a, b", false},
		{"read RHS column", "m[i][0], m[i][1] = m[i][1], m[i][0]", false},
		{"tuple call", "m[i][0], m[i][1] = values()", false},
		{"address taken", "_ = &i; m[i][0], m[i][1] = a, b", false},
		{"closure present", "_ = func() int { return i }; m[i][0], m[i][1] = a, b", false},
		{"flat pair", "v := m[i]; v[0], v[1] = a, b", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "p.go", preamble+tc.body+"\n}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			pkg, err := new(types.Config).Check("proof", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: "proof"}, Type: pkg, Info: info, Files: []*ast.File{f}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{"proof": p}}
			c.collectParallelIntSliceRows()
			got := len(c.parallelIntSliceRows)
			if (got == 1) != tc.want || got > 1 {
				t.Fatalf("planned %d sites, want one = %t", got, tc.want)
			}
			for _, guard := range []plannedFrontendCheck{plannedNativeOrder, plannedByteCapacity, plannedBuiltinFallback} {
				active := c.plannedFrontendFeatureFor(guard, nil)
				if (active != nil && active.label == parallelIntSliceRowFeature) != tc.want {
					t.Fatalf("planning checked site did not agree with activation of guard %d", guard)
				}
			}
			if !tc.want {
				return
			}
			for site := range c.parallelIntSliceRows {
				e := Emitter{c: c, p: p}
				code := e.parallelSliceStores(site)
				// The old flat emitter's commit phase still owns the actual stores.
				wantOrder := []string{"let _g_pshost0", "let _g_psix0", "let _g_pshost1", "let _g_psix1",
					"let (_g_psv0, _g_psv1)", "_g_pshost0.set(", "_g_pshost1.set("}
				for _, item := range wantOrder {
					before, after, ok := strings.Cut(code, item)
					if !ok {
						t.Fatalf("missing staged fragment %q after %q in %q", item, before, code)
					}
					code = after
				}
			}
		})
	}
}
