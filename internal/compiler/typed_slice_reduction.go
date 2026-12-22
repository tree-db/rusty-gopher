package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type sliceReductionKind uint8

const (
	sliceFoldLeft sliceReductionKind = iota + 1
	sliceFoldRight
	sliceFilterFresh
)

type typedSliceReduction struct {
	kind                  sliceReductionKind
	input, callback, seed int
}

type typedSliceReductionCall struct {
	plan    *typedSliceReduction
	elem    types.Type
	formals []*types.Var
	value   ast.Expr
	fn      *types.Func
}

func reductionVar(p *Package, x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := p.Info.Defs[id].(*types.Var)
	if v == nil || v.Name() == "_" {
		return nil
	}
	return v
}

func reductionCall(p *Package, x ast.Expr, callee types.Object, arity int) *ast.CallExpr {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != arity ||
		!pushLocalID(p, call.Fun, callee) {
		return nil
	}
	return call
}

func reductionAppendOrAssign(p *Package, raw ast.Stmt, dst *types.Var, callee types.Object) *ast.CallExpr {
	a, ok := raw.(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		!pushLocalID(p, a.Lhs[0], dst) {
		return nil
	}
	return reductionCall(p, a.Rhs[0], callee, 2)
}

func reductionRangeValue(p *Package, raw ast.Stmt, input *types.Var) (*ast.RangeStmt, *types.Var) {
	r, ok := raw.(*ast.RangeStmt)
	if !ok || r.Tok != token.DEFINE || r.Value == nil || len(r.Body.List) != 1 ||
		!pushLocalID(p, r.X, input) {
		return nil, nil
	}
	k, _ := r.Key.(*ast.Ident)
	v := reductionVar(p, r.Value)
	if k == nil || k.Name != "_" || v == nil {
		return nil, nil
	}
	return r, v
}

func foldDownIndex(p *Package, loop *ast.ForStmt, input *types.Var) *types.Var {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return nil
	}
	id := reductionVar(p, init.Lhs[0])
	start, ok := ast.Unparen(init.Rhs[0]).(*ast.BinaryExpr)
	if id == nil || !types.Identical(id.Type(), types.Typ[types.Int]) ||
		!ok || start.Op != token.SUB || !liveSliceIntConstant(p, start.Y, 1) {
		return nil
	}
	lenOf := reductionCall(p, start.X, types.Universe.Lookup("len"), 1)
	if lenOf == nil || !pushLocalID(p, lenOf.Args[0], input) {
		return nil
	}
	test, un := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	update, steps := loop.Post.(*ast.IncDecStmt)
	if !un || test.Op != token.GEQ || !pushLocalID(p, test.X, id) || !liveSliceIntConstant(p, test.Y, 0) ||
		!steps || update.Tok != token.DEC || !pushLocalID(p, update.X, id) {
		return nil
	}
	return id
}

// Recognize three complete generic bodies. A match retains no dynamic
// callable value: only a checked direct scalar caller binds the callback.
func typedSliceReductionDecl(p *Package, d *ast.FuncDecl, sig *types.Signature) *typedSliceReduction {
	if d.Body == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 1 ||
		sig.Params().Len() < 2 || sig.Params().Len() > 3 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" {
		return nil
	}
	t := sig.TypeParams().At(0)
	if !types.Identical(t.Constraint(), types.Universe.Lookup("any").Type()) {
		return nil
	}
	r := &typedSliceReduction{input: -1, callback: -1, seed: -1}
	for i := 0; i < sig.Params().Len(); i++ {
		switch a := sig.Params().At(i).Type().(type) {
		case *types.Slice:
			if r.input >= 0 || a.Elem() != t {
				return nil
			}
			r.input = i
		case *types.TypeParam:
			if r.seed >= 0 || a != t {
				return nil
			}
			r.seed = i
		case *types.Signature:
			if r.callback >= 0 {
				return nil
			}
			r.callback = i
		default:
			return nil
		}
	}
	if r.input < 0 || r.callback < 0 {
		return nil
	}
	input, callback := sig.Params().At(r.input), sig.Params().At(r.callback)
	cb := callback.Type().(*types.Signature)
	if cb.Variadic() || cb.Results().Len() != 1 {
		return nil
	}
	code := d.Body.List
	if r.seed < 0 {
		// make([]T, 0), keep the original item if the predicate holds,
		// return the same evolving header. Unlike Collect, empty is nonnil.
		if len(code) != 3 || !types.Identical(sig.Results().At(0).Type(), input.Type()) ||
			!pushUnary(cb, t, types.Typ[types.Bool]) {
			return nil
		}
		out, init := eagerPushDefine(p, code[0])
		if out == nil || init == nil || !types.Identical(out.Type(), input.Type()) ||
			len(init.Args) != 2 || init.Ellipsis.IsValid() || !pushLocalID(p, init.Fun, types.Universe.Lookup("make")) ||
			!p.Info.Types[init.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(init.Args[0]), input.Type()) ||
			!liveSliceIntConstant(p, init.Args[1], 0) {
			return nil
		}
		loop, item := reductionRangeValue(p, code[1], input)
		if loop == nil {
			return nil
		}
		ifStmt, ok := loop.Body.List[0].(*ast.IfStmt)
		if !ok || ifStmt.Init != nil || ifStmt.Else != nil || len(ifStmt.Body.List) != 1 {
			return nil
		}
		pred := reductionCall(p, ifStmt.Cond, callback, 1)
		grow := reductionAppendOrAssign(p, ifStmt.Body.List[0], out, types.Universe.Lookup("append"))
		tail, done := code[2].(*ast.ReturnStmt)
		if pred == nil || !pushLocalID(p, pred.Args[0], item) || grow == nil ||
			!pushLocalID(p, grow.Args[0], out) || !pushLocalID(p, grow.Args[1], item) ||
			!done || len(tail.Results) != 1 || !pushLocalID(p, tail.Results[0], out) {
			return nil
		}
		r.kind = sliceFilterFresh
		return r
	}

	if len(code) != 2 || cb.Params().Len() != 2 || cb.Params().At(0).Type() != t ||
		cb.Params().At(1).Type() != t || cb.Results().At(0).Type() != t ||
		sig.Results().At(0).Type() != t {
		return nil
	}
	state := sig.Params().At(r.seed)
	tail, ret := code[1].(*ast.ReturnStmt)
	if !ret || len(tail.Results) != 1 || !pushLocalID(p, tail.Results[0], state) {
		return nil
	}
	if loop, item := reductionRangeValue(p, code[0], input); loop != nil {
		call := reductionAppendOrAssign(p, loop.Body.List[0], state, callback)
		if call == nil || !pushLocalID(p, call.Args[0], state) || !pushLocalID(p, call.Args[1], item) {
			return nil
		}
		r.kind = sliceFoldLeft
		return r
	}
	loop, ok := code[0].(*ast.ForStmt)
	if !ok || len(loop.Body.List) != 1 {
		return nil
	}
	index := foldDownIndex(p, loop, input)
	call := reductionAppendOrAssign(p, loop.Body.List[0], state, callback)
	if index == nil || call == nil || !pushLocalID(p, call.Args[0], state) {
		return nil
	}
	item, ok := ast.Unparen(call.Args[1]).(*ast.IndexExpr)
	if !ok || !pushLocalID(p, item.X, input) || !pushLocalID(p, item.Index, index) {
		return nil
	}
	r.kind = sliceFoldRight
	return r
}

// Result and input reads in the first surface cannot race an evaluated
// sibling call. This does not constrain effects inside a checked visitor.
func reductionLocalRead(p *Package, x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	return ok && v.Pkg() == p.Type && !v.IsField() && v.Parent() != p.Type.Scope() &&
		types.Identical(v.Type(), p.Info.TypeOf(x))
}

func reductionInput(p *Package, x ast.Expr, want *types.Slice) bool {
	if !types.Identical(want, p.Info.TypeOf(x)) {
		return false
	}
	if reductionLocalRead(p, x) {
		return true
	}
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok {
		return false
	}
	for _, element := range lit.Elts {
		if p.Info.Types[element].Value == nil {
			return false
		}
	}
	return true
}

func exactSliceReductionElement(t types.Type) bool {
	return types.Identical(t, types.Typ[types.Int]) ||
		types.Identical(t, types.Typ[types.String])
}

func (c *Compiler) sliceReductionRef(p *Package, x ast.Expr, want *types.Signature) *types.Func {
	if !types.Identical(p.Info.TypeOf(x), want) {
		return nil
	}
	var f *types.Func
	switch ref := ast.Unparen(x).(type) {
	case *ast.Ident:
		f, _ = p.Info.ObjectOf(ref).(*types.Func)
	case *ast.SelectorExpr:
		id, ok := ast.Unparen(ref.X).(*ast.Ident)
		if !ok || p.Info.Selections[ref] != nil {
			return nil
		}
		pn, _ := p.Info.ObjectOf(id).(*types.PkgName)
		f, _ = p.Info.ObjectOf(ref.Sel).(*types.Func)
		if f == nil || pn == nil || f.Pkg() != pn.Imported() {
			return nil
		}
	}
	if f == nil || f.Pkg() == nil || c.pkgs[f.Pkg().Path()] == nil ||
		f.Parent() != f.Pkg().Scope() || !types.Identical(f.Type(), want) {
		return nil
	}
	return f
}

func (c *Compiler) bindSliceReduction(p *Package, call *ast.CallExpr, decl *genericDecl, inst types.Instance) {
	plan := decl.sliceReduction
	s, ok := inst.Type.(*types.Signature)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != s.Params().Len() {
		c.bad(call.Pos(), "unsupported", "typed slice reduction requires complete direct arguments")
	}
	input, ok := s.Params().At(plan.input).Type().(*types.Slice)
	if !ok || !exactSliceReductionElement(input.Elem()) || !reductionInput(p, call.Args[plan.input], input) {
		c.bad(call.Pos(), "unsupported", "typed slice reduction requires a plain int or string slice local or constant-element literal")
	}
	if plan.kind == sliceFilterFresh && (c.heapProfileName != heapMode || c.heapClasses == "") {
		c.bad(call.Pos(), "unsupported", "typed fresh slice filter requires the explicit Go heap append profile")
	}
	if plan.seed >= 0 {
		seed := call.Args[plan.seed]
		if p.Info.Types[seed].Value == nil && !reductionLocalRead(p, seed) ||
			!types.AssignableTo(p.Info.TypeOf(seed), input.Elem()) {
			c.bad(seed.Pos(), "unsupported", "typed slice fold requires an exact scalar local or constant initial value")
		}
	}
	pred := call.Args[plan.callback]
	want := s.Params().At(plan.callback).Type().(*types.Signature)
	site := &typedSliceReductionCall{plan: plan, elem: input.Elem()}
	if literal, ok := ast.Unparen(pred).(*ast.FuncLit); ok && types.Identical(p.Info.TypeOf(literal), want) {
		site.formals, site.value = exactSliceCallbackLiteral(p, literal, want.Params().Len())
	} else {
		site.fn = c.sliceReductionRef(p, pred, want)
	}
	if site.value == nil && site.fn == nil {
		c.bad(pred.Pos(), "unsupported", "typed slice reduction requires a direct function or an address-free noncapturing scalar callback")
	}
	c.mappedCallbackOrder = true
	c.typedSliceReductionOrder = true
	c.genericCalls[call] = &genericSpec{
		Package: decl.pkg.ImportPath, Symbol: name(decl.node.Name.Name),
		signature: s, sliceReduction: site,
	}
}

func (e Emitter) emitSliceReduction(n *ast.CallExpr, s *genericSpec) string {
	q := s.sliceReduction
	args := make([]string, len(n.Args))
	for i, x := range n.Args {
		if i != q.plan.callback {
			args[i] = e.eval(x, s.signature.Params().At(i).Type())
		}
	}
	var callback string
	if q.fn != nil {
		callback = e.object(q.fn, q.fn.Name())
	} else {
		parameters := make([]string, len(q.formals))
		for i, v := range q.formals {
			parameters[i] = e.object(v, v.Name()) + ": " + e.valueType(v.Type(), n)
		}
		want := q.elem
		if q.plan.kind == sliceFilterFresh {
			want = types.Typ[types.Bool]
		}
		e.checkSiblingTrapOrder([]ast.Expr{q.value}, "typed slice reduction callback mixes calls with potentially trapping operands")
		callback = "|" + strings.Join(parameters, ", ") + "| " + e.eval(q.value, want)
	}
	args[q.plan.callback] = callback
	symbol := s.Symbol
	if q.plan.kind == sliceFilterFresh {
		// These are the Go AMD64 allocation facts for the two admitted
		// element types, never sizeof(T) of the generated Rust value.
		width := types.SizesFor("gc", "amd64").Sizeof(q.elem)
		scan := types.Identical(q.elem, types.Typ[types.String])
		symbol += fmt.Sprintf("::<%s, %d, %t>", e.valueType(q.elem, n), width, scan)
	}
	return "crate::" + packageName(s.Package) + "::" + symbol + "(" + strings.Join(args, ", ") + ")"
}

func typedSliceReductionRust(symbol string, p *typedSliceReduction) string {
	if p.kind == sliceFilterFresh {
		args := [2]string{}
		args[p.input] = "input: crate::go_slice::Slice<T>"
		args[p.callback] = "mut keep: impl FnMut(T) -> bool"
		return fmt.Sprintf("pub fn %s<T: Clone+Default, const WIDTH: usize, const SCAN: bool>(%s, %s) -> crate::go_slice::Slice<T> {\n"+
			"    let mut out=crate::go_slice::Slice::make(0,None);\n"+
			"    for i in 0..input.len() as usize { let item=input.get(i); if keep(item.clone()) { out=out.append_values(vec![item],WIDTH,SCAN); } }\n"+
			"    out\n}\n", symbol, args[0], args[1])
	}
	args := [3]string{}
	args[p.input] = "input: crate::go_slice::Slice<T>"
	args[p.callback] = "mut reduce: impl FnMut(T,T) -> T"
	args[p.seed] = "mut seed: T"
	indices := "0..input.len() as usize"
	if p.kind == sliceFoldRight {
		indices = "(" + indices + ").rev()"
	}
	return fmt.Sprintf("pub fn %s<T: Clone+Default>(%s, %s, %s) -> T {\n"+
		"    for i in %s { let item=input.get(i); seed=reduce(seed,item); }\n"+
		"    seed\n}\n", symbol, args[0], args[1], args[2], indices)
}
