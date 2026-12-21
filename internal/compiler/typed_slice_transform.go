package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Recognize a checked unary transform: allocate a fresh slice the length
// of the input, assign cb(value) in source order, return that new slice.
// All bindings below use go/types identities; names and import paths aren't witnesses.
func mappedCallbackDecl(p *Package, d *ast.FuncDecl, sig *types.Signature) bool {
	if d.Body == nil || len(d.Body.List) != 3 || sig.Recv() != nil || sig.Variadic() ||
		sig.TypeParams().Len() != 2 || sig.Params().Len() != 2 || sig.Results().Len() != 1 {
		return false
	}
	seq, cb := sig.Params().At(0), sig.Params().At(1)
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

// A direct package function (including a different compiled package) or a
// noncapturing scalar literal. No nil, dynamic function values or captures yet.
func (e Emitter) mappedCallbackValue(x ast.Expr, sig *types.Signature) (string, bool) {
	if !types.Identical(e.p.Info.TypeOf(x), sig) {
		return "", false
	}
	if lit, ok := ast.Unparen(x).(*ast.FuncLit); ok {
		body := pushOneReturn(lit.Body)
		lsig, ok := e.p.Info.TypeOf(lit).(*types.Signature)
		if !ok || body == nil || lsig.Params().At(0).Name() == "" || lsig.Params().At(0).Name() == "_" {
			return "", false
		}
		arg := lsig.Params().At(0)
		good := true
		ast.Inspect(body, func(n ast.Node) bool {
			if _, nested := n.(*ast.FuncLit); nested {
				good = false
				return false
			}
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := e.p.Info.Uses[id].(*types.Var); ok && v != arg {
					good = false
				}
			}
			return good
		})
		if !good {
			return "", false
		}
		return "|" + e.object(arg, arg.Name()) + ": " + e.valueType(arg.Type(), lit) + "| " + e.eval(body, sig.Results().At(0).Type()), true
	}
	var f *types.Func
	switch ref := ast.Unparen(x).(type) {
	case *ast.Ident:
		f, _ = e.p.Info.ObjectOf(ref).(*types.Func)
	case *ast.SelectorExpr:
		id, ok := ast.Unparen(ref.X).(*ast.Ident)
		if !ok {
			return "", false
		}
		pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
		if !ok || e.p.Info.Selections[ref] != nil {
			return "", false
		}
		f, _ = e.p.Info.ObjectOf(ref.Sel).(*types.Func)
		if f == nil || f.Pkg() != pkg.Imported() {
			return "", false
		}
		if f.Pkg().Path() == "strconv" && e.c.pkgs["strconv"] == nil && f == f.Pkg().Scope().Lookup("Itoa") &&
			types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
			e.c.usesItoa = true
			return "crate::go_string::format_i64_decimal", true
		}
	}
	if f == nil || f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] == nil || f.Parent() != f.Pkg().Scope() || !types.Identical(f.Type(), sig) {
		return "", false
	}
	return e.object(f, f.Name()), true
}

func (e Emitter) emitMappedCallback(n *ast.CallExpr, s *genericSpec) string {
	sig := s.signature
	if sig == nil || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		e.reject(n, "typed slice transform requires two direct operands")
	}
	in, ok1 := sig.Params().At(0).Type().(*types.Slice)
	out, ok2 := sig.Results().At(0).Type().(*types.Slice)
	cb, ok3 := sig.Params().At(1).Type().(*types.Signature)
	if !ok1 || !ok2 || !ok3 || !mappedCallbackScalar(in.Elem()) || !mappedCallbackScalar(out.Elem()) ||
		!types.Identical(e.p.Info.TypeOf(n.Args[0]), in) || !types.Identical(cb.Params().At(0).Type(), in.Elem()) || !types.Identical(cb.Results().At(0).Type(), out.Elem()) {
		e.reject(n, "typed slice transform requires an unnamed slice of supported scalars")
	}
	ref, ok := e.mappedCallbackValue(n.Args[1], cb)
	if !ok {
		e.reject(n.Args[1], "typed slice transform requires a direct package function or a noncapturing scalar callback")
	}
	// A static function or a noncapturing literal cannot run user work on
	// creation. The input evaluates exactly once, before any callback runs.
	return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(" + e.eval(n.Args[0], in) + ", " + ref + ")"
}

func mappedCallbackRust(symbol string) string {
	return fmt.Sprintf("pub fn %s<A: Clone+Default, B: Clone+Default>(input: crate::go_slice::Slice<A>, mut transform: impl FnMut(A)->B) -> crate::go_slice::Slice<B> {\n    let count=input.len() as usize;\n    let result=crate::go_slice::Slice::make(count,None);\n    for i in 0..count { let elt=input.get(i); let value=transform(elt); result.set(i,value); }\n    result\n}\n", symbol)
}
