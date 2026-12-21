package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A Go map step evaluates one map/index pair, reads the current entry
// (zero if absent), then assigns the wrapped value to that same map.
// Reuse the ordinary map's write path, including its nil check.
func (e Emitter) emitIntegerMapStep(n *ast.IncDecStmt) string {
	if e.genericName != "" {
		return ""
	}
	x, ok := ast.Unparen(n.X).(*ast.IndexExpr)
	if !ok || e.globalVar(x.X) != nil {
		return ""
	}
	hostType := e.p.Info.TypeOf(x.X)
	m := e.loweredMapShape(hostType)
	if m == nil || plainBinary64Map(hostType) != nil {
		return ""
	}
	b, ok := types.Unalias(m.Elem()).(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr {
		return ""
	}
	if !e.integerMapStepOperands(x) {
		e.reject(n, "integer map step needs stable local operands or ordered direct calls")
	}
	operands := []ast.Expr{x.X, x.Index}
	e.checkSiblingTrapOrder(operands, "integer map step mixes calls with potentially trapping operands")
	e.checkNamedPanicOperands(operands, "integer map step mixes calls with potentially trapping operands")
	m = e.mapType(hostType, x)
	word := e.basic(b, x)
	op := "wrapping_add"
	if n.Tok == token.DEC {
		op = "wrapping_sub"
	}
	return fmt.Sprintf("{ let _g_map_step_host = %s; let _g_map_step_key = %s; let _g_map_step_value = _g_map_step_host.get(&_g_map_step_key).%s(1%s); _g_map_step_host.put(_g_map_step_key, _g_map_step_value); }\n",
		e.eval(x.X, nil), e.eval(x.Index, m.Key()), op, word)
}

// Keep the checked boundary small: either both operands have no
// effects (including an exact direct field read), or the host is a real
// invocation that Go orders before the key's invocation. A constant
// key also cannot observe how the host invocation changes caller state.
func (e Emitter) integerMapStepOperands(x *ast.IndexExpr) bool {
	constant := e.p.Info.Types[x.Index].Value != nil
	if host, ok := ast.Unparen(x.X).(*ast.CallExpr); ok {
		ordered, _ := e.orderCallKind(host)
		if !ordered {
			return false
		}
		if constant {
			return true
		}
		key, ok := ast.Unparen(x.Index).(*ast.CallExpr)
		if !ok {
			return false
		}
		ordered, _ = e.orderCallKind(key)
		return ordered
	}
	local := func(expr ast.Expr) bool {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := e.p.Info.ObjectOf(id).(*types.Var)
		return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() && e.slotVar(id) == nil
	}
	if !constant && !local(x.Index) {
		return false
	}
	if host, ok := ast.Unparen(x.X).(*ast.SelectorExpr); ok {
		field := e.p.Info.Selections[host]
		return field != nil && field.Kind() == types.FieldVal && len(field.Index()) == 1 && local(host.X)
	}
	return local(x.X)
}
