package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A closed binary dispatcher has typed, capture-free function items in
// positional callback slots. Only named direct tail calls of those exact
// formals may consume them. This does not model a general Go function value,
// nil function calls, a deferred callable, or storage in any.
type ordinaryBinaryAnyPlan struct {
	pkg    *Package
	fn     *types.Func
	slots  map[*types.Var]*types.Signature
	tails  map[*ast.CallExpr]*types.Var
	calls  map[*ast.CallExpr][]ordinaryBinaryAnyArg
	result map[*ast.TypeAssertExpr]string
	keySort *ast.CallExpr
}

type ordinaryBinaryAnyArg struct {
	fn  *types.Func
	lit *ast.FuncLit
}

func ordinaryBinaryAnySignature(t types.Type, roles ordinaryAnyPayloadRoles) *types.Signature {
	if t == nil {
		return nil
	}
	sig, _ := types.Unalias(t).(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	first := types.Unalias(sig.Params().At(0).Type())
	if !types.Identical(first, sig.Params().At(1).Type()) {
		return nil
	}
	if exactRecursiveEmptyInterface(first) || recursiveAnyScalarTag(first) != "" ||
		ordinaryAnyCollectionTag(first) != "" || roles.tag(first) != "" {
		return sig
	}
	return nil
}

// Preparation checks original live declarations and every owning invocation.
// No result or import adapter is enabled simply because these callable
// shapes matched; the app coordinator still proves all external producers.
func (c *Compiler) prepareOrdinaryBinaryAny(p *Package, decl *ast.FuncDecl, roles ordinaryAnyPayloadRoles) *ordinaryBinaryAnyPlan {
	if !c.eligibleOrdinaryAnyDataPackage(p) || p.Info == nil || decl == nil || decl.Recv != nil ||
		decl.Body == nil || decl.Name == nil || decl.Name.IsExported() {
		return nil
	}
	info := p.Info
	fn, _ := info.Defs[decl.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) ||
		sig.Params().Len() < 3 || sig.Params().Len() > 12 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
		!exactRecursiveEmptyInterface(sig.Params().At(1).Type()) {
		return nil
	}
	q := &ordinaryBinaryAnyPlan{
		pkg: p, fn: fn, slots: map[*types.Var]*types.Signature{}, tails: map[*ast.CallExpr]*types.Var{},
		calls: map[*ast.CallExpr][]ordinaryBinaryAnyArg{}, result: map[*ast.TypeAssertExpr]string{},
	}
	for i := 2; i < sig.Params().Len(); i++ {
		slot := sig.Params().At(i)
		shape := ordinaryBinaryAnySignature(slot.Type(), roles)
		if shape == nil || slot.Name() == "" || slot.Name() == "_" {
			return nil
		}
		q.slots[slot] = shape
	}
	usedSlots, checkedCalls := map[*types.Var]bool{}, map[*ast.Ident]bool{}
	ok := true
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			ok = false
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				ok = false // no dispatcher-local address can escape to the sibling
			}
		case *ast.ReturnStmt:
			if len(x.Results) != 1 {
				ok = false
				break
			}
			call, _ := ast.Unparen(x.Results[0]).(*ast.CallExpr)
			if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
				ok = false
				break
			}
			id, _ := ast.Unparen(call.Fun).(*ast.Ident)
			if id == nil {
				ok = false
				break
			}
			slot, _ := info.Uses[id].(*types.Var)
			// At most one operand can be a computation. A plain lexical
			// value/header's binding cannot be changed by that computation:
			// the dispatcher has no address-taken locals or nested captures.
			plain := func(x ast.Expr) bool {
				v := ordinaryBinaryAnyLocal(info, x)
				return v != nil && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() &&
					v.Pos() >= decl.Pos() && v.Pos() < decl.End()
			}
			if q.slots[slot] == nil || !plain(call.Args[0]) && !plain(call.Args[1]) {
				ok = false
				break
			}
			checkedCalls[id], usedSlots[slot], q.tails[call] = true, true, slot
		case *ast.Ident:
			if v, _ := info.Uses[x].(*types.Var); q.slots[v] != nil && !checkedCalls[x] {
				ok = false
			}
		}
		return ok
	})
	if !ok || len(usedSlots) != len(q.slots) {
		return nil
	}

	declarations := make(map[*types.Func]*ast.FuncDecl)
	for _, file := range p.Files {
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && f.Body != nil {
				if of, _ := info.Defs[f.Name].(*types.Func); of != nil {
					declarations[of] = f
				}
			}
		}
	}
	if declarations[fn] != decl {
		return nil
	}
	for _, file := range p.Files {
		parents := closedCallableParents(file)
		ast.Inspect(file, func(n ast.Node) bool {
			id, _ := n.(*ast.Ident)
			if id == nil || info.Uses[id] != fn {
				return ok
			}
			call, _ := closedCallableParent(parents, id).(*ast.CallExpr)
			if call == nil || ast.Unparen(call.Fun) != id || call.Ellipsis.IsValid() ||
				len(call.Args) != sig.Params().Len() || !ordinaryBinaryAnySyncCall(parents, call) {
				ok = false
				return false
			}
			for _, data := range call.Args[:2] {
				obj := ordinaryBinaryAnyLocal(info, data)
				if obj == nil || obj.Pkg() != p.Type || obj.Parent() == nil || obj.Parent() == p.Type.Scope() ||
					!exactRecursiveEmptyInterface(obj.Type()) {
					ok = false
					return false
				}
			}
			args := make([]ordinaryBinaryAnyArg, 0, len(q.slots))
			for i := 2; i < len(call.Args); i++ {
				arg, passed := checkedOrdinaryBinaryAnyArg(p, declarations, call.Args[i], q.slots[sig.Params().At(i)])
				if !passed {
					ok = false
					return false
				}
				args = append(args, arg)
			}
			q.calls[call] = args
			if a, _ := closedCallableParent(parents, call).(*ast.TypeAssertExpr); a != nil && a.Type != nil &&
				a.X != nil && ast.Unparen(a.X) == call {
				want := info.TypeOf(a.Type)
				tag := recursiveAnyScalarTag(want)
				if tag != "" && types.Identical(want, info.TypeOf(a)) &&
					ordinaryBinaryAnyResultTag(p, declarations, args, want) {
					q.result[a] = tag
				}
			}
			return ok
		})
		if !ok {
			return nil
		}
	}
	if len(q.calls) == 0 {
		return nil
	}
	return q
}

func ordinaryBinaryAnySyncCall(parents map[ast.Node]ast.Node, n ast.Node) bool {
	for n = parents[n]; n != nil; n = parents[n] {
		switch n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			return false
		case *ast.FuncDecl:
			return true
		}
	}
	return false
}

func ordinaryBinaryAnyLocal(info *types.Info, x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := info.ObjectOf(id).(*types.Var)
	return v
}

func checkedOrdinaryBinaryAnyArg(p *Package, declarations map[*types.Func]*ast.FuncDecl, expr ast.Expr, want *types.Signature) (ordinaryBinaryAnyArg, bool) {
	none := ordinaryBinaryAnyArg{}
	actual := p.Info.TypeOf(expr)
	if want == nil || actual == nil || !types.Identical(actual, want) {
		return none, false
	}
	declared, _ := types.Unalias(actual).(*types.Signature)
	if declared == nil || declared.Results().Len() != 1 || declared.Results().At(0).Name() != "" {
		return none, false // a named result has additional publication and defer rules
	}
	synchronous := func(body *ast.BlockStmt, literal *ast.FuncLit) bool {
		ok := true
		ast.Inspect(body, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
				ok = false
			case *ast.Ident:
				obj, _ := p.Info.Uses[v].(*types.Var)
				if literal != nil && obj != nil && !obj.IsField() &&
					(obj.Pos() < literal.Pos() || obj.Pos() >= literal.End()) {
					ok = false // no borrowing/snapshot or global mutable capture
				}
			}
			return ok
		})
		return ok
	}
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		f, _ := p.Info.Uses[x].(*types.Func)
		if f != nil && declarations[f] != nil && f.Pkg() == p.Type && f.Parent() == p.Type.Scope() &&
			synchronous(declarations[f].Body, nil) {
			return ordinaryBinaryAnyArg{fn: f}, true
		}
	case *ast.FuncLit:
		if synchronous(x.Body, x) {
			return ordinaryBinaryAnyArg{lit: x}, true
		}
	}
	return none, false
}

// A direct caller may assert one builtin result only if every possible
// callback returns that dynamic type. The closed dispatcher forwards only
// callback results, never a reconstructed value. A same-package result
// helper may be inspected recursively, but no indirect call or cycle is
// assumed to have a particular dynamic result.
func ordinaryBinaryAnyResultTag(p *Package, declarations map[*types.Func]*ast.FuncDecl, args []ordinaryBinaryAnyArg, want types.Type) bool {
	state := map[*types.Func]uint8{}
	var bodyOK func(*ast.BlockStmt) bool
	var namedOK func(*types.Func) bool
	namedOK = func(fn *types.Func) bool {
		if fn == nil || declarations[fn] == nil {
			return false
		}
		sig := fn.Type().(*types.Signature)
		if sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
			!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
			return false
		}
		switch state[fn] {
		case 1, 3:
			return false
		case 2:
			return true
		}
		state[fn] = 1
		if bodyOK(declarations[fn].Body) {
			state[fn] = 2
			return true
		}
		state[fn] = 3
		return false
	}
	bodyOK = func(body *ast.BlockStmt) bool {
		ok, count := true, 0
		ast.Inspect(body, func(n ast.Node) bool {
			if !ok {
				return false
			}
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.GoStmt, *ast.DeferStmt:
				ok = false
			case *ast.ReturnStmt:
				count++
				if len(x.Results) != 1 {
					ok = false
					break
				}
				expr := ast.Unparen(x.Results[0])
				t := p.Info.TypeOf(expr)
				if t != nil && types.Identical(types.Default(t), want) {
					break
				}
				call, _ := expr.(*ast.CallExpr)
				if t == nil || !exactRecursiveEmptyInterface(t) || call == nil {
					ok = false
					break
				}
				id, _ := ast.Unparen(call.Fun).(*ast.Ident)
				if id == nil {
					ok = false
					break
				}
				f, _ := p.Info.Uses[id].(*types.Func)
				ok = namedOK(f)
			}
			return ok
		})
		return ok && count != 0
	}
	for _, a := range args {
		if a.lit != nil {
			if !bodyOK(a.lit.Body) {
				return false
			}
		} else if !namedOK(a.fn) {
			return false
		}
	}
	return len(args) != 0
}

func (c *Compiler) commitOrdinaryBinaryAny(plan *ordinaryBinaryAnyPlan) {
	if c.ordinaryBinaryAnyPlans == nil {
		c.ordinaryBinaryAnyPlans = make(map[*types.Package]*ordinaryBinaryAnyPlan)
	}
	c.ordinaryBinaryAnyPlans[plan.pkg.Type] = plan
}

func (e Emitter) ordinaryBinaryAnySitePlan() *ordinaryBinaryAnyPlan {
	if !e.ordinaryAnyCollections() || !e.production() {
		return nil
	}
	return e.c.ordinaryBinaryAnyPlans[e.p.Type]
}

func (e Emitter) ordinaryBinaryAnyParam(v *types.Var, n ast.Node) string {
	if q := e.ordinaryBinaryAnySitePlan(); q != nil {
		if sig := q.slots[v]; sig != nil {
			return e.ordinaryBinaryAnyRustType(sig, n)
		}
	}
	return ""
}

func (e Emitter) ordinaryBinaryAnyRustType(sig *types.Signature, n ast.Node) string {
	param := e.valueType(sig.Params().At(0).Type(), n)
	return "fn(" + param + ", " + param + ") -> " + ordinaryAnyRustType
}

func (e Emitter) ordinaryBinaryAnyCall(n *ast.CallExpr) string {
	q := e.ordinaryBinaryAnySitePlan()
	if q == nil {
		return ""
	}
	if n == q.keySort {
		str := types.Typ[types.String]
		return e.emitExactOrderedSliceSort(n, types.NewSlice(str), str)
	}
	if slot := q.tails[n]; slot != nil {
		sig := q.slots[slot]
		e.checkSiblingTrapOrder(n.Args, "closed binary callback arguments mix calls with potentially trapping operands")
		e.checkNamedPanicOperands(n.Args, "closed binary callback arguments mix calls with potentially trapping operands")
		left := e.eval(n.Args[0], sig.Params().At(0).Type())
		right := e.eval(n.Args[1], sig.Params().At(1).Type())
		return "{ let _g_callback_l = " + left + "; let _g_callback_r = " + right + "; " +
			e.object(slot, slot.Name()) + "(_g_callback_l, _g_callback_r) }"
	}
	if args := q.calls[n]; args != nil {
		sig := q.fn.Type().(*types.Signature)
		values := make([]string, 0, len(n.Args))
		for i := 0; i < 2; i++ {
			values = append(values, e.eval(n.Args[i], sig.Params().At(i).Type()))
		}
		for i, a := range args {
			ty := q.slots[sig.Params().At(i+2)]
			if a.fn != nil {
				values = append(values, e.object(a.fn, a.fn.Name())+" as "+e.ordinaryBinaryAnyRustType(ty, n))
			} else {
				values = append(values, e.ordinaryBinaryAnyLiteral(a.lit, ty))
			}
		}
		return e.ordinaryDirectCallee(n) + "(" + strings.Join(values, ", ") + ")"
	}
	return ""
}

func (e Emitter) ordinaryBinaryAnyLiteral(lit *ast.FuncLit, want *types.Signature) string {
	sig := e.p.Info.TypeOf(lit).(*types.Signature)
	params := make([]string, 0, 2)
	for i := 0; i < 2; i++ {
		v := sig.Params().At(i)
		label := fmt.Sprintf("_g_unused_binary_callback_arg_%d", i)
		if v.Name() != "" && v.Name() != "_" {
			label = "mut " + e.object(v, v.Name())
			if e.slots[v] || e.arraySlots[v] {
				e.reject(lit, "closed binary callback parameters must not be address-taken")
			}
		}
		params = append(params, label+": "+e.valueType(v.Type(), lit))
	}
	child := e
	child.naked, child.loopExit, child.loopNext, child.recursiveResume = "", "", "", ""
	child.loopLabels, child.forLabelUses = nil, nil
	child.staticDefers, child.typedRecover = false, nil
	child.checkMapOrder(lit.Body)
	ret := sig.Results().At(0).Type()
	return "(|" + strings.Join(params, ", ") + "| -> " + ordinaryAnyRustType + " {\n" +
		child.seq(lit.Body.List, ret) + terminalSwitchTail(lit.Body, true) +
		"}) as " + e.ordinaryBinaryAnyRustType(want, lit)
}

func (e Emitter) ordinaryBinaryAnyAssert(n *ast.TypeAssertExpr) string {
	if q := e.ordinaryBinaryAnySitePlan(); q != nil {
		if tag := q.result[n]; tag != "" {
			return "match " + e.eval(n.X, nil) + " { " + ordinaryAnyRustType + "::" + tag +
				"(_g_binary_value) => _g_binary_value, _ => unreachable!(\"checked closed callback result\") }"
		}
	}
	return ""
}
