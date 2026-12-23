package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestLiveReceiverDeferReadsFinalScalarAfterReturnOperands(t *testing.T) {
	// Positive ordinary frame whose goto restarts a real for, then whose
	// deferred stores see the updated local after either return is chosen.
	const source = `package witness

type Reader struct { next int; visited bool }

func (r *Reader) advance(early bool) (int, bool) {
	pc := r.next
	defer func() { r.next, r.visited = pc, true }()
loop:
	for ; pc < 4; pc++ {
		if pc == 0 {
			pc = 1
			goto loop
		}
		if early {
			pc += 2
			return pc, true
		}
	}
	return pc, false
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "live_defer.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}, Types: map[ast.Expr]types.TypeAndValue{}}
	const path = "example.invalid/live-receiver-defer"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	c.collectStaticDeferOrder()
	fn := f.Decls[1].(*ast.FuncDecl)
	e := Emitter{c: c, p: p}
	plan := e.liveReceiverDeferPlan(fn)
	if plan == nil || plan.at != 1 || plan.fields[0].Name() != "next" || plan.fields[1].Name() != "visited" {
		t.Fatal("typed receiver cleanup and its existing operand-order frame should be retained")
	}
	result := info.Defs[fn.Name].Type().(*types.Signature).Results()
	out := e.emitLiveReceiverDefer(fn.Body, plan, result)
	wrap, jump, stores := strings.Index(out, "std::panic::catch_unwind"), strings.Index(out, "continue 'go_restart_"), strings.Index(out, "let (_rg_defer_v0, _rg_defer_v1) = (g_pc, true)")
	before := strings.Index(out, "let mut g_pc")
	if before < 0 || wrap <= before || jump <= wrap || stores <= jump ||
		!strings.Contains(out, "r.g_next = _rg_defer_v0; r.g_visited = _rg_defer_v1") ||
		!strings.Contains(out, "Err(panic) => std::panic::resume_unwind(panic)") || !c.usesStaticDefers {
		t.Fatalf("return operands and restart must finish before reading the live cleanup value: %s", out)
	}
	// Exercise the actual admission fence by withholding metadata for
	// the initial nonnil read, without lowering or executing a bad case.
	field := fn.Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.SelectorExpr)
	selected := info.Selections[field]
	delete(info.Selections, field)
	if planLiveReceiverDefer(p, fn) != nil {
		t.Fatal("receiver without its checked prior dereference was accepted")
	}
	info.Selections[field] = selected
}
