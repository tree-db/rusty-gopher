package compiler

import (
	"go/ast"
	"go/types"
	"testing"
)

const mixedBorrowedProcessFields = `package command
import (
	"io"
	proc "os"
)

type command struct {
	input io.Reader
	output io.Writer
	diagnostic io.Writer
}

func (c *command) run(args []string) int { return len(args) }
func start() int {
	return (&command{input: proc.Stdin, output: proc.Stdout, diagnostic: proc.Stderr}).run(proc.Args[1:])
}
`

func TestBorrowedProcessBindingRequiresEveryIndividualRoleProof(t *testing.T) {
	c, p, file, _ := checkedLocalContextTest(t, mixedBorrowedProcessFields)
	c.stockProcessOS = true
	var spec *ast.ImportSpec
	for _, s := range file.Imports {
		if s.Name != nil && s.Name.Name == "proc" {
			spec = s
		}
	}
	if spec == nil {
		t.Fatal("alias's exact physical import required")
	}
	owner, valid := closedArgvMetadata(p)
	if !valid {
		t.Fatal("the typed source is not within the local argv proof boundary")
	}
	checkedArgv := func(args *ast.SelectorExpr) bool {
		q := &closedArgvProof{
			functions: map[*types.Func]closedArgvFunction{},
			active:    map[closedArgvParameter]bool{},
			approved:  map[closedArgvParameter]bool{},
		}
		return q.registerArgvFunctions(owner, file) && q.argvUse(owner, args, true)
	}
	var args *ast.SelectorExpr
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Args" {
			args = sel
		}
		return true
	})
	if args == nil || !checkedArgv(args) {
		t.Fatal("no independently verified capacity-invisible argv role")
	}
	if c.planBorrowedProcessBinding(p, file, spec, nil) != nil {
		t.Fatal("the three D roles cannot authorize F's argv use")
	}
	proof := c.planBorrowedProcessBinding(p, file, spec, []processOSClaim{{selector: args, role: processOSArgs}})
	if proof == nil || len(proof.fields) != 3 || len(proof.binding.sites) != 4 ||
		proof.binding.sites[args] != processOSArgs {
		t.Fatal("one fully covered physical import must keep both distinct owners")
	}

	// This ordinary valid Go body and its AST are never modified or run.
	// If the method metadata observes capacity rather than length, F can
	// no longer make the provisional claim, no matter which streams fit.
	var measured *ast.Ident
	for id, obj := range p.Info.Uses {
		if obj == types.Universe.Lookup("len") {
			measured = id
			break
		}
	}
	if measured == nil {
		t.Fatal("the positive fixture lost its original length")
	}
	p.Info.Uses[measured] = types.Universe.Lookup("cap")
	if checkedArgv(args) || c.planBorrowedProcessBinding(p, file, spec, nil) != nil {
		t.Fatal("the borrowed stream census cannot discharge an unproved capacity observation")
	}
	p.Info.Uses[measured] = types.Universe.Lookup("len")
}
