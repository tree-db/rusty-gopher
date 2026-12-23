package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Callers only use this helper after checking the exact arity. A mapper
// may put its fresh-slice input or its unary callable first. The typed
// declaration matcher still checks both complete operand roles.
func mappedCallbackParamOrder(sig *types.Signature) (input, callback int) {
	if _, ok := sig.Params().At(0).Type().(*types.Slice); ok {
		return 0, 1
	}
	return 1, 0
}

// Recognize a checked unary transform: allocate a fresh slice the length
// of the input, assign cb(value) in source order, return that new slice.
// All bindings below use go/types identities; names and import paths aren't witnesses.
func mappedCallbackDecl(p *Package, d *ast.FuncDecl, sig *types.Signature) bool {
	if d.Body == nil || len(d.Body.List) != 3 || sig.Recv() != nil || sig.Variadic() ||
		sig.TypeParams().Len() != 2 || sig.Params().Len() != 2 || sig.Results().Len() != 1 {
		return false
	}
	inputAt, callbackAt := mappedCallbackParamOrder(sig)
	seq, cb := sig.Params().At(inputAt), sig.Params().At(callbackAt)
	input, a := seq.Type().(*types.Slice)
	output, b := sig.Results().At(0).Type().(*types.Slice)
	fn, c := cb.Type().(*types.Signature)
	if !a || !b || !c || fn.Variadic() || fn.Params().Len() != 1 || fn.Results().Len() != 1 {
		return false
	}
	k, a := input.Elem().(*types.TypeParam)
	v, b := output.Elem().(*types.TypeParam)
	if !a || !b || k == v || k != sig.TypeParams().At(k.Index()) || v != sig.TypeParams().At(v.Index()) ||
		!types.Identical(k.Constraint(), types.Universe.Lookup("any").Type()) ||
		!types.Identical(v.Constraint(), types.Universe.Lookup("any").Type()) ||
		fn.Params().At(0).Type() != k || fn.Results().At(0).Type() != v {
		return false
	}
	binding := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		o, _ := p.Info.Defs[id].(*types.Var)
		return o
	}
	builtin := func(x ast.Expr, name string, arity int) *ast.CallExpr {
		call, ok := ast.Unparen(x).(*ast.CallExpr)
		if !ok || call.Ellipsis.IsValid() || len(call.Args) != arity {
			return nil
		}
		id, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if !ok || p.Info.ObjectOf(id) != types.Universe.Lookup(name) {
			return nil
		}
		return call
	}
	init, ok := d.Body.List[0].(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return false
	}
	r := binding(init.Lhs[0])
	mk := builtin(init.Rhs[0], "make", 2)
	if r == nil || mk == nil || !types.Identical(r.Type(), output) || !p.Info.Types[mk.Args[0]].IsType() ||
		!types.Identical(p.Info.TypeOf(mk.Args[0]), output) {
		return false
	}
	ln := builtin(mk.Args[1], "len", 1)
	if ln == nil || !sameSliceIndexObject(p, ln.Args[0], seq) {
		return false
	}
	loop, ok := d.Body.List[1].(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || loop.Key == nil || loop.Value == nil || !sameSliceIndexObject(p, loop.X, seq) || len(loop.Body.List) != 1 {
		return false
	}
	i, elt := binding(loop.Key), binding(loop.Value)
	if i == nil || elt == nil {
		return false
	}
	store, ok := loop.Body.List[0].(*ast.AssignStmt)
	if !ok || store.Tok != token.ASSIGN || len(store.Lhs) != 1 || len(store.Rhs) != 1 {
		return false
	}
	dst, ok := ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
	if !ok || !sameSliceIndexObject(p, dst.X, r) || !sameSliceIndexObject(p, dst.Index, i) {
		return false
	}
	call, ok := ast.Unparen(store.Rhs[0]).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() || !sameSliceIndexObject(p, call.Fun, cb) || !sameSliceIndexObject(p, call.Args[0], elt) {
		return false
	}
	ret, ok := d.Body.List[2].(*ast.ReturnStmt)
	return ok && len(ret.Results) == 1 && sameSliceIndexObject(p, ret.Results[0], r)
}

func mappedCallbackScalar(t types.Type) bool {
	return types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.Float64]) ||
		types.Identical(t, types.Typ[types.String]) || types.Identical(t, types.Typ[types.Bool])
}

type mappedCallbackCall struct {
	input   *types.Slice
	result  types.Type
	formal  *types.Var
	body    ast.Expr
	target  *types.Func
	itoa    bool
}

// Noncapturing is not by itself enough: a plain Rust scalar parameter
// is not a Go addressable storage slot. This subset never takes addresses.
func mappedCallbackLiteral(p *Package, lit *ast.FuncLit) (*types.Var, ast.Expr) {
	arguments, body := exactSliceCallbackLiteral(p, lit, 1)
	if len(arguments) != 1 {
		return nil, nil
	}
	return arguments[0], body
}

func exactSliceCallbackLiteral(p *Package, lit *ast.FuncLit, arity int) ([]*types.Var, ast.Expr) {
	body := pushOneReturn(lit.Body)
	sig, _ := p.Info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != arity || sig.Results().Len() != 1 || body == nil {
		return nil, nil
	}
	args := make([]*types.Var, arity)
	local := map[*types.Var]bool{}
	for i := range args {
		v := sig.Params().At(i)
		if v.Name() == "" || v.Name() == "_" {
			return nil, nil
		}
		args[i], local[v] = v, true
	}
	good := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !good {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			good = false
		case *ast.UnaryExpr:
			good = x.Op != token.AND
		case *ast.Ident:
			if v, ok := p.Info.Uses[x].(*types.Var); ok && !local[v] {
				good = false
			}
		}
		return good
	})
	if !good {
		return nil, nil
	}
	return args, body
}

func (c *Compiler) planMappedCallback(p *Package, x ast.Expr, sig *types.Signature, plan *mappedCallbackCall) bool {
	if !types.Identical(p.Info.TypeOf(x), sig) {
		return false
	}
	if lit, ok := ast.Unparen(x).(*ast.FuncLit); ok {
		plan.formal, plan.body = mappedCallbackLiteral(p, lit)
		return plan.formal != nil
	}
	var fn *types.Func
	switch ref := ast.Unparen(x).(type) {
	case *ast.Ident:
		fn, _ = p.Info.ObjectOf(ref).(*types.Func)
	case *ast.SelectorExpr:
		id, ok := ast.Unparen(ref.X).(*ast.Ident)
		if !ok || p.Info.Selections[ref] != nil {
			return false
		}
		pkg, _ := p.Info.ObjectOf(id).(*types.PkgName)
		fn, _ = p.Info.ObjectOf(ref.Sel).(*types.Func)
		if pkg == nil || fn == nil || fn.Pkg() != pkg.Imported() {
			return false
		}
		if fn.Pkg().Path() == "strconv" && c.pkgs["strconv"] == nil &&
			fn == fn.Pkg().Scope().Lookup("Itoa") &&
			types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) &&
			types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
			plan.itoa = true
			return true
		}
	}
	if fn == nil || fn.Pkg() == nil || c.pkgs[fn.Pkg().Path()] == nil ||
		fn.Parent() != fn.Pkg().Scope() || !types.Identical(fn.Type(), sig) {
		return false
	}
	plan.target = fn
	return true
}

func (c *Compiler) bindMappedCallback(p *Package, call *ast.CallExpr, id *ast.Ident, d *genericDecl, ins types.Instance) {
	sig, ok := ins.Type.(*types.Signature)
	if !ok || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		len(call.Args) != 2 || call.Ellipsis.IsValid() {
		c.bad(id.Pos(), "unsupported", "typed slice transform requires two direct operands")
	}
	inputAt, callbackAt := mappedCallbackParamOrder(sig)
	input, i := sig.Params().At(inputAt).Type().(*types.Slice)
	output, o := sig.Results().At(0).Type().(*types.Slice)
	cb, f := sig.Params().At(callbackAt).Type().(*types.Signature)
	if !i || !o || !f || !mappedCallbackScalar(input.Elem()) || !mappedCallbackScalar(output.Elem()) ||
		cb.Variadic() || cb.Params().Len() != 1 || cb.Results().Len() != 1 ||
		!types.Identical(p.Info.TypeOf(call.Args[inputAt]), input) ||
		!types.Identical(cb.Params().At(0).Type(), input.Elem()) ||
		!types.Identical(cb.Results().At(0).Type(), output.Elem()) {
		c.bad(call.Pos(), "unsupported", "typed slice transform requires unnamed slices of supported scalar types")
	}
	plan := &mappedCallbackCall{input: input, result: output.Elem()}
	if !c.planMappedCallback(p, call.Args[callbackAt], cb, plan) {
		c.bad(call.Args[callbackAt].Pos(), "unsupported", "typed slice transform requires a direct function or an address-free noncapturing scalar callback")
	}
	c.genericCalls[call] = &genericSpec{
		Package: d.pkg.ImportPath, Symbol: name(d.node.Name.Name),
		signature: sig, mappedCallback: plan,
	}
	// A caller may encounter the mapper indirectly through an ordinary
	// helper, so activate the existing order fence on the selected graph.
	c.mappedCallbackOrder = true
}

func (e Emitter) emitMappedCallback(n *ast.CallExpr, s *genericSpec) string {
	p := s.mappedCallback
	var ref string
	switch {
	case p.formal != nil:
		e.checkSiblingTrapOrder([]ast.Expr{p.body}, "typed slice transform callback mixes calls with potentially trapping operands")
		ref = "|" + e.object(p.formal, p.formal.Name()) + ": " + e.valueType(p.formal.Type(), n) + "| " + e.eval(p.body, p.result)
	case p.itoa:
		e.c.usesItoa = true
		ref = "crate::go_string::format_i64_decimal"
	default:
		ref = e.object(p.target, p.target.Name())
	}
	// Creating the already-checked callable does not execute it. Keep
	// both source positions and evaluate the slice expression only once.
	inputAt, callbackAt := mappedCallbackParamOrder(s.signature)
	args := [2]string{}
	args[inputAt], args[callbackAt] = e.eval(n.Args[inputAt], p.input), ref
	return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(" + args[0] + ", " + args[1] + ")"
}

func mappedCallbackRust(symbol string, signature *types.Signature) string {
	inputAt, callbackAt := mappedCallbackParamOrder(signature)
	args := [2]string{}
	args[inputAt] = "input: crate::go_slice::Slice<A>"
	args[callbackAt] = "mut transform: impl FnMut(A)->B"
	return fmt.Sprintf("pub fn %s<A: Clone+Default, B: Clone+Default>(%s, %s) -> crate::go_slice::Slice<B> {\n    let count=input.len() as usize;\n    let result=crate::go_slice::Slice::make(count,None);\n    for i in 0..count { let elt=input.get(i); let value=transform(elt); result.set(i,value); }\n    result\n}\n", symbol, args[0], args[1])
}
