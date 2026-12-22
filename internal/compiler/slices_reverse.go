package compiler

import (
	"go/ast"
	"go/types"
)

const sliceReverseAdapter = "slices.Reverse (selected example, live exact []string window)"

// A standalone statement in an example has one operand and no sibling calls.
// Never convert a generic function value or add hidden writes to ordinary callees.
func (c *Compiler) planStockReverse(p *Package, decl ast.Decl, direct map[*ast.Ident]bool) {
	if !c.stdoutExampleSelection || !c.standardOrderedSlices || p.ForTest == "" || c.stdlibCallAudit != nil {
		return
	}
	d, ok := decl.(*ast.FuncDecl)
	if !ok || d.Body == nil {
		return
	}
	fn, _ := p.Info.Defs[d.Name].(*types.Func)
	if _, ok := c.testExamples[fn]; !ok {
		return
	}
	var prints []*ast.ExprStmt
	matched := false
	for _, stmt := range d.Body.List {
		s, ok := stmt.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := ast.Unparen(s.X).(*ast.CallExpr)
		if !ok {
			continue
		}
		// A local []string cannot dispatch a user String or Format method.
		// Reuse the raw-byte formatter already captured by selected Examples.
		if plainPrintlnIdentity(c.standardImportedFunc(p, call)) && c.pkgs["fmt"] == nil && p.rebuiltFmt == nil && !call.Ellipsis.IsValid() && len(call.Args) == 1 {
			id, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
			if id != nil {
				v, _ := p.Info.Uses[id].(*types.Var)
				if v != nil && v.Pkg() == p.Type && v.Parent() != nil && v.Parent() != p.Type.Scope() && types.Identical(v.Type(), types.NewSlice(types.Typ[types.String])) {
					prints = append(prints, s)
				}
			}
		}
		f := c.standardImportedFunc(p, call)
		if f == nil || f.Name() != "Reverse" || f.Pkg().Path() != "slices" || f.Pkg().Scope().Lookup("Reverse") != f {
			continue
		}
		sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		inst, ok := p.Info.Instances[sel.Sel]
		seq := types.NewSlice(types.Typ[types.String])
		if !ok || inst.TypeArgs.Len() != 2 || !types.Identical(inst.TypeArgs.At(0), seq) || !types.Identical(inst.TypeArgs.At(1), types.Typ[types.String]) || len(call.Args) != 1 || call.Ellipsis.IsValid() || !types.Identical(p.Info.TypeOf(call.Args[0]), seq) {
			continue
		}
		sig, ok := inst.Type.(*types.Signature)
		if !ok || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), seq) || sig.Results().Len() != 0 {
			continue
		}
		if c.stockReverseSites == nil {
			c.stockReverseSites = map[*ast.ExprStmt]types.Type{}
		}
		c.stockReverseSites[s] = seq
		direct[sel.Sel] = true
		matched = true
	}
	if matched && len(prints) > 0 {
		if c.stockStringPrints == nil {
			c.stockStringPrints = map[*ast.ExprStmt]bool{}
		}
		for _, s := range prints {
			c.stockStringPrints[s] = true
		}
	}
}
func (e Emitter) stockReverseStatement(s *ast.ExprStmt) string {
	seq := e.c.stockReverseSites[s]
	if !e.example || seq == nil {
		return ""
	}
	call := ast.Unparen(s.X).(*ast.CallExpr)
	// A single outer operand may contain its own sibling evaluations.
	// Refuse unproved Go call/trap order before emitting the argument.
	e.checkSiblingTrapOrder(call.Args, "slices.Reverse operand mixes calls with potentially trapping operands")
	e.c.usesSliceReverse, e.c.usesSlice = true, true
	return "(" + e.eval(call.Args[0], seq) + ").reverse_window();\n"
}

const sliceReverseRuntime = `
impl<T> Slice<T> {
    pub(crate) fn reverse_window(&self) {
        if self.len < 2 { return; }
        self.store.as_ref().unwrap().borrow_mut()[self.off..self.off+self.len].reverse();
    }
}
`
