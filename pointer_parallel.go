package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Only the base pointer expression is evaluated in phase one. The
// enclosing field selections and direct indirection are part of the
// staged address and must not count as eager, possibly nil dereferences.
func (e Emitter) pointerFieldBase(x ast.Expr) ast.Expr {
	switch a := ast.Unparen(x).(type) {
	case *ast.SelectorExpr:
		if e.ptrElem(e.p.Info.TypeOf(a.X)) != nil {
			return a.X
		}
		return e.pointerFieldBase(a.X)
	case *ast.StarExpr:
		return a.X
	default:
		return x
	}
}

func (e Emitter) checkPointerFieldOrder(operands []ast.Expr) {
	var earlierCall bool
	var earlierTrap ast.Node
	for _, expr := range operands {
		call, trap := e.orderEffects(expr)
		if call && earlierTrap != nil {
			e.reject(earlierTrap, "parallel pointer-field assignment mixes calls with potentially trapping operands")
		}
		if earlierCall && trap != nil {
			e.reject(trap, "parallel pointer-field assignment mixes calls with potentially trapping operands")
		}
		earlierCall = earlierCall || call
		if earlierTrap == nil {
			earlierTrap = trap
		}
	}
}

// A parallel Go assignment resolves its pointer-field destinations and
// evaluates all RHS values before committing stores from left to right.
// Capturing a Ptr does not dereference it; a nil field destination traps
// during its store, after RHS effects and any earlier stores.
func (e Emitter) parallelPointerFields(n *ast.AssignStmt) (string, bool) {
	type destination struct{ ptr, path, local string }
	dsts := make([]destination, len(n.Lhs))
	found := false
	staged := make([]ast.Expr, 0, len(n.Lhs)+len(n.Rhs))
	for i, x := range n.Lhs {
		s, ok := ast.Unparen(x).(*ast.SelectorExpr)
		if !ok {
			continue
		}
		if ptr, path, ok := e.pointerPlace(s); ok && path != "" {
			dsts[i] = destination{ptr: ptr, path: path}
			staged = append(staged, e.pointerFieldBase(s))
			found = true
		}
	}
	if !found {
		return "", false
	}
	if n.Tok != token.ASSIGN {
		e.reject(n, "parallel pointer fields require ordinary assignment")
	}
	// A tuple-producing call is one operand. Its own arguments still
	// precede that call, including any slice bounds (as in ASCII85).
	e.checkPointerFieldOrder(append(staged, n.Rhs...))
	var b strings.Builder
	targets := make([]types.Type, len(n.Lhs))
	temps := make([]string, len(n.Lhs))
	b.WriteString("{\n")
	for i, x := range n.Lhs {
		temps[i] = fmt.Sprintf("_g_pf_value%d", i)
		if d := dsts[i]; d.ptr != "" {
			targets[i] = e.p.Info.TypeOf(x)
			if e.arrayType(targets[i], x) != nil {
				e.reject(x, "parallel array field assignment is not lowered")
			}
			fmt.Fprintf(&b, "let _g_pf_ptr%d = %s;\n", i, d.ptr)
			continue
		}
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			e.reject(x, "parallel pointer fields can only mix with local identifiers or blanks")
		}
		if id.Name == "_" {
			continue
		}
		v, ok := e.p.Info.Uses[id].(*types.Var)
		if !ok || v.Parent() == e.p.Type.Scope() || e.slotVar(id) != nil || e.arraySlotVar(id) != nil {
			e.reject(id, "parallel pointer fields require plain local identifier targets")
		}
		targets[i] = e.p.Info.TypeOf(id)
		dsts[i].local = e.lhs(id)
	}
	fmt.Fprintf(&b, "let (%s) = %s;\n", strings.Join(temps, ", "), e.tupleValues(n.Rhs, targets, n))
	for i, d := range dsts {
		if d.ptr != "" {
			fmt.Fprintf(&b, "_g_pf_ptr%d.with_mut(|_g_pf_dst| { _g_pf_dst%s = %s; });\n", i, d.path, temps[i])
		} else if d.local != "" {
			fmt.Fprintf(&b, "%s = %s;\n", d.local, temps[i])
		}
	}
	b.WriteString("}\n")
	return b.String(), true
}
