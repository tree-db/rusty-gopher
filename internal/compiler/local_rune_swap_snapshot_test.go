package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestLocalRuneSwapSnapshotUseCensus(t *testing.T) {
	const fixture = `package proof
func countRunes(r []rune) int { return len(r) }
func swap(s string) string {
	r := []rune(s)
	%s
	if len(r) >= 2 {
		i, j := 0, len(r)-1
		%s
	}
	return string(r)
}
`
	for _, tc := range []struct {
		name, before, exchange string
		admit                  bool
	}{
		{"mirrored exchange", "", "r[i], r[j] = r[j], r[i]", true},
		{"same-spelled string in an inner scope", "{ r := \"elsewhere\"; _ = len(r) }", "r[i], r[j] = r[j], r[i]", true},
		{"ordinary header alias", "alias := r; _ = len(alias)", "r[i], r[j] = r[j], r[i]", false},
		{"read-only helper receives slice", "_ = countRunes(r)", "r[i], r[j] = r[j], r[i]", false},
		{"nonpermutation duplicates rhs", "", "r[i], r[j] = r[j], r[j]", false},
		{"exchanges with another fresh slice", "other := []rune(s)", "r[i], other[j] = other[j], r[i]", false},
		{"snapshot before exchanging", "_ = string(r)", "r[i], r[j] = r[j], r[i]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "proof.go", fmt.Sprintf(fixture, tc.before, tc.exchange), 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:  map[*ast.Ident]types.Object{},
				Uses:  map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{},
			}
			conf := &types.Config{}
			pkg, err := conf.Check("example.invalid/proof", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatalf("fixture must be valid Go: %v", err)
			}
			fun := f.Decls[1].(*ast.FuncDecl)
			conv, input := localRuneSwapSnapshot(&Package{Info: info, Type: pkg}, fun.Body)
			if (conv != nil) != tc.admit || (input != nil) != tc.admit {
				t.Fatalf("admitted decoder/input = %t/%t; want %t", conv != nil, input != nil, tc.admit)
			}
			if tc.admit {
				seed := fun.Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
				if conv != seed || input != seed.Args[0] {
					t.Fatal("certificate must name the fresh owner conversion")
				}
			}
		})
	}
}
