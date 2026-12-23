package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func (q *recursiveScalarOuterLayout) rustResetCounterThenFactory(p *Package, d *ast.FuncDecl, factory *recursiveScalarFactoryBinding) string {
	f, sig, formal := q.originalMethod(p, d)
	if f == nil || sig.Params().Len() != 0 || sig.Results().Len() != 0 || len(d.Body.List) != 2 {
		return ""
	}
	count, value := listAssign(d.Body.List[0], token.ASSIGN)
	inner, initializer := listAssign(d.Body.List[1], token.ASSIGN)
	ctr, ok := ast.Unparen(count).(*ast.SelectorExpr)
	dest, dst := ast.Unparen(inner).(*ast.SelectorExpr)
	if !ok || !dst || listIdent(p.Info, ctr.X) != sig.Recv() || listIdent(p.Info, dest.X) != sig.Recv() ||
		!q.factoryCall(p, initializer, formal, factory) {
		return ""
	}
	counter := q.field(p.Info.Selections[ctr], sig.Recv().Type(), formal)
	owner := q.field(p.Info.Selections[dest], sig.Recv().Type(), formal)
	v := p.Info.Types[value]
	if counter == nil || counter.Type() != types.Typ[types.Int] || owner == nil || !q.strong[owner] ||
		v.Value == nil || v.Value.Kind() != constant.Int ||
		v.Type != types.Typ[types.Int] && v.Type != types.Typ[types.UntypedInt] {
		return ""
	}
	n, ok := constant.Int64Val(v.Value)
	if !ok {
		return ""
	}
	// The old inner List is still live while an outside handle exists.
	// Do not clear its contents, repoint it, or hold a borrow while the
	// source producer allocates the replacement handle.
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s) { _g_owner.with_mut(|v| v.%s = %di64); let _g_replacement = %s(); _g_owner.with_mut(|v| v.%s = _g_replacement); } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), name(counter.Name()), n, factory.qualified, name(owner.Name()))
}

type recursiveScalarCallableMethod struct {
	origin       *types.Func
	concrete     *types.Named
	receiverRust string
}

// Scope the forwarded function to the one typed native callback method
// already lowered from the producer source. Its body owns the loop, link
// reads and nil-call point; this is not a Rust sequence implementation.
func preparedRecursiveScalarCallableMethod(p *Package, family *recursiveScalarBodyFamily, ctor *ast.FuncDecl,
	ctorSymbol string, target *types.Func, receiverRust string) *recursiveScalarCallableMethod {
	if family == nil || p == nil || target == nil || receiverRust == "" {
		return nil
	}
	rendered, at := family.prepareRecursiveScalarBodies(p, ctor, ctorSymbol)
	if at != nil || rendered == nil {
		return nil
	}
	for decl := range rendered {
		f, _ := p.Info.Defs[decl.Name].(*types.Func)
		if decl.Recv == nil || f == nil || f.Origin() != target.Origin() {
			continue
		}
		match := bindRecursiveScalarMethod(family.node.runtime.named, f, []*types.Named{family.node.runtime.named, family.owner.named})
		if match == nil {
			return nil
		}
		sig := match.resolved.Type().(*types.Signature)
		if sig.Params().Len() != 1 || sig.Results().Len() != 0 {
			return nil
		}
		callback, ok := sig.Params().At(0).Type().(*types.Signature)
		if !ok || callback.Recv() != nil || callback.Variadic() || callback.TypeParams().Len() != 0 ||
			callback.Params().Len() != 1 || callback.Params().At(0).Type() != types.Typ[types.Int] ||
			callback.Results().Len() != 0 {
			return nil
		}
		return &recursiveScalarCallableMethod{f.Origin(), family.node.runtime.named, receiverRust}
	}
	return nil
}

func (q *recursiveScalarOuterLayout) rustDirectCallableForward(p *Package, family *recursiveScalarBodyFamily,
	d *ast.FuncDecl, target *recursiveScalarCallableMethod) string {
	f, sig, formal := q.originalMethod(p, d)
	if f == nil || family == nil || family.node == nil || family.node.runtime == nil ||
		target == nil || !types.Identical(target.concrete, family.node.runtime.named) ||
		sig.Params().Len() != 1 || sig.Results().Len() != 0 || len(d.Body.List) != 1 {
		return ""
	}
	fun := sig.Params().At(0)
	cb, ok := fun.Type().(*types.Signature)
	if !ok || cb.Recv() != nil || cb.Variadic() || cb.TypeParams().Len() != 0 ||
		cb.Params().Len() != 1 || !types.Identical(cb.Params().At(0).Type(), formal) || cb.Results().Len() != 0 {
		return ""
	}
	stmt, _ := d.Body.List[0].(*ast.ExprStmt)
	if stmt == nil {
		return ""
	}
	call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || listIdent(p.Info, call.Args[0]) != fun {
		return ""
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return ""
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
		return ""
	}
	method, _ := pick.Obj().(*types.Func)
	bound := q.walkPlan(p, family, formal)
	if method == nil || method.Origin() != target.origin || bound == nil {
		return ""
	}
	node := q.walk(p, bound, sel.X, sig.Recv(), formal)
	if !types.Identical(node.typ, types.NewPointer(target.concrete)) {
		return ""
	}
	// The receiver's short borrow ends before supplying the very same
	// nullable callable to the real traversal. Nothing is captured here.
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s, _g_fn: Option<&mut dyn FnMut(i64)>) { let _g_receiver = %s; %s::%s(_g_receiver, _g_fn); } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), node.rust, target.receiverRust, name(method.Name()))
}
