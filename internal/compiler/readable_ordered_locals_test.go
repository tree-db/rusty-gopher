package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

const readableOrderedLocalExample = `package main
import ("fmt"; order "slices")
func printOrder(first, last int) {
	group := []int{first, last, first - 1}
	initial := order.IsSorted(group)
	fmt.Println(initial, group)
	order.Sort(group)
	sorted := order.IsSorted(group)
	fmt.Println(sorted, len(group), group)
	names := []string{"peach", "apple", "pear"}
	order.Sort(names)
	fmt.Println(names)
}
func main() { printOrder(4, 2) }
`

func TestReadableOrderedLocalsConsumeOnlyExactTypedUses(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "ordering.go", readableOrderedLocalExample, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
		Implicits: map[ast.Node]types.Object{},
	}
	conf := types.Config{Importer: importer.Default()}
	files := []*ast.File{f}
	checked, err := conf.Check("example.invalid/ordered-locals", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: checked, Info: info, Files: files}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{}, standardFmtErrors: true, standardOrderedSlices: true}
	plan := c.planReadableOrderedLocals(p, f)
	if len(plan.bindings) != 2 || len(plan.literals) != 2 || len(plan.calls) != 5 || !plan.imports[f.Imports[1]] {
		t.Fatalf("wrong closed ledger: bindings=%d literals=%d calls=%d adapter=%v",
			len(plan.bindings), len(plan.literals), len(plan.calls), plan.imports[f.Imports[1]])
	}
	// Probe the ledger's ownership of all typed references without
	// producing, translating or running another Go program.
	unknown := ast.NewIdent("untracked")
	for id := range plan.bindings {
		info.Uses[unknown] = info.Defs[id]
		break
	}
	if extra := c.planReadableOrderedLocals(p, f); len(extra.bindings) != 0 || len(extra.imports) != 0 {
		t.Fatal("an unowned typed reference kept a readable admission")
	}
	delete(info.Uses, unknown)
	c.standardOrderedSlices = false
	if extra := c.planReadableOrderedLocals(p, f); len(extra.calls) != 0 || len(extra.imports) != 0 {
		t.Fatal("unverified standard origin kept a readable admission")
	}
}
