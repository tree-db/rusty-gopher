package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func fixedFieldBitwise(n *ast.AssignStmt) bool {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return false
	}
	switch n.Tok {
	case token.OR_ASSIGN, token.AND_ASSIGN, token.XOR_ASSIGN, token.AND_NOT_ASSIGN:
		_, ok := ast.Unparen(n.Lhs[0]).(*ast.SelectorExpr)
		return ok
	}
	return false
}
func (c *Compiler) collectFixedFieldBitwiseOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if a, ok := n.(*ast.AssignStmt); ok && fixedFieldBitwise(a) {
					c.fixedFieldBitwiseOrder = true
				}
				return !c.fixedFieldBitwiseOrder
			})
			if c.fixedFieldBitwiseOrder {
				return
			}
		}
	}
}
func (e Emitter) acceptsFixedFieldBitwise(n *ast.AssignStmt) bool {
	if !fixedFieldBitwise(n) || e.typedRecover != nil {
		return false
	}
	f := ast.Unparen(n.Lhs[0]).(*ast.SelectorExpr)
	s := e.p.Info.Selections[f]
	if s == nil || s.Kind() != types.FieldVal || s.Indirect() || len(s.Index()) != 1 {
		return false
	}
	id, ok := ast.Unparen(f.X).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() ||
		e.slots[v] || !e.plainNamedValueRecord(v.Type()) {
		return false
	}
	// A bare scalar value or checked constant cannot invoke a user
	// callback or mutate the saved destination while it is evaluated.
	r := ast.Unparen(n.Rhs[0])
	if e.p.Info.Types[r].Value == nil {
		rid, ok := r.(*ast.Ident)
		if !ok {
			return false
		}
		arg, ok := e.p.Info.ObjectOf(rid).(*types.Var)
		if !ok || arg.Pkg() != e.p.Type || arg.Parent() == nil || arg.Parent() == e.p.Type.Scope() || e.slots[arg] {
			return false
		}
	}
	t, ok := types.Unalias(e.p.Info.TypeOf(f)).(*types.Basic)
	if !ok || t.Info()&types.IsInteger == 0 || t.Kind() == types.Uintptr {
		return false
	}
	e.c.usesFixedFieldBitwise = true
	return true
}
