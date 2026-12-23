package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestCheckedNativeBigIntProgramRequiresCompleteDirectSiteProof(t *testing.T) {
	base := `package example
import ints "math/big"
func arithmetic(left, right *ints.Int) *ints.Int {
	if right.Sign() == 0 { return nil }
	return new(ints.Int).Rem(left, right)
}
func constructor(x int64) *ints.Int { return ints.NewInt(x) }
`
	fs := token.NewFileSet()
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	for _, row := range []struct {
		name, extra string
	}{
		{"complete", ""},
		{"bare method value", "func saved(x *ints.Int) func(*ints.Int) int { return x.Cmp }"},
		{"bare factory value", "var initInt = ints.NewInt"},
		{"opaque value type", "var value ints.Int"},
	} {
		t.Run(row.name, func(t *testing.T) {
			f, err := parser.ParseFile(fs, "role.go", base+row.extra, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			pkg, err := conf.Check("example.invalid/big-int-complete-role", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
			big := testImportObject(p, f.Imports[0]).Imported()
			c := &Compiler{stockBigInt: true}
			shapes := proposeNativeBigIntShapes([]*Package{p})
			sites := shapes.calls
			if len(shapes.division) != 1 {
				t.Fatal("the original-shaped guarded Rem was not proposed")
			}
			if len(sites) != 4 {
				t.Fatal("fixture must authenticate the four original direct call forms")
			}
			q := checkNativeBigIntProgram(c, []*Package{p}, sites)
			if row.name != "complete" {
				if q != nil {
					t.Fatal("uncovered type or function value received a complete import proof")
				}
				return
			}
			if q == nil || !q.checkedImport(p, f, f.Imports[0]) ||
				q.pointerOrigin(p, stockBigIntPointer(big)) != big.Scope().Lookup("Int") {
				t.Fatal("did not bind the complete typed native package role")
			}
			for call, proof := range sites {
				if proof.target == nil {
					delete(sites, call)
					break
				}
			}
			if checkNativeBigIntProgram(c, []*Package{p}, sites) != nil {
				t.Fatal("missing checked constructor must prevent the whole import contract")
			}
		})
	}
}
