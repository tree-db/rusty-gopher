package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// Keep the inner nullable function separate from the nonnil retained
// outer callback, including when the actual Go factory receives nil.
type ordinaryRetainedArity struct {
	raw     [5]*types.Signature
	outer   map[*ast.FuncLit]*ordinaryRetainedLiteral
	leaves  map[*ast.FuncLit]*ordinaryRetainedLiteral
	values  map[ast.Expr]int
	invokes map[*ast.CallExpr]int
	statics map[*types.Func]int
}

type ordinaryRetainedArityFactory struct {
	sig   *types.Signature
	inner *ast.CallExpr
	plan  *ordinaryRetainedLiteral
	n     int
}

type ordinaryRetainedArityExtra struct {
	literal func(*Package, *ast.CallExpr, *ast.FuncLit, *types.Signature) *ordinaryRetainedLiteral
}

func ordinaryAnyArity(t types.Type) (*types.Signature, int) {
	s, _ := types.Unalias(t).(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() < 1 || s.Params().Len() > 4 || s.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(s.Results().At(0).Type()) {
		return nil, 0
	}
	for i := 0; i < s.Params().Len(); i++ {
		if !exactRecursiveEmptyInterface(s.Params().At(i).Type()) {
			return nil, 0
		}
	}
	return s, s.Params().Len()
}

func ordinaryRetainedArityFactorySite(p *Package, record *types.Named, member *types.Var,
	d *ast.FuncDecl, f *types.Func,
) *ordinaryRetainedArityFactory {
	info := p.Info
	sig, _ := f.Type().(*types.Signature)
	if d.Body == nil || len(d.Body.List) != 1 || sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 ||
		sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), record) {
		return nil
	}
	param := sig.Params().At(0)
	raw, n := ordinaryAnyArity(param.Type())
	if raw == nil {
		return nil
	}
	r, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	box, _ := ast.Unparen(r.Results[0]).(*ast.CompositeLit)
	layout, _ := record.Underlying().(*types.Struct)
	if layout == nil || box == nil || !types.Identical(info.TypeOf(box), record) || layout.NumFields() != 3 {
		return nil
	}
	fields := ordinaryRetainedTableFields(info, layout, box)
	lit, _ := ast.Unparen(fields[member]).(*ast.FuncLit)
	if len(fields) != 3 || lit == nil {
		return nil
	}
	masks, flags := 0, 0
	for v, expr := range fields {
		switch {
		case v == member:
		case types.Identical(v.Type(), types.Typ[types.Int]):
			if !ordinaryRetainedIntConstant(info, expr, 1<<uint(n-1)) {
				return nil
			}
			masks++
		case types.Identical(v.Type(), types.Typ[types.Bool]):
			b := info.Types[expr].Value
			if b == nil || b.Kind() != constant.Bool || constant.BoolVal(b) {
				return nil
			}
			flags++
		default:
			return nil
		}
	}
	if masks != 1 || flags != 1 {
		return nil
	}
	plan := planOrdinaryRetainedLiteral(p, d, lit, map[*types.Var]ordinaryRetainedCaptureKind{param: ordinaryRetainedCallable})
	if plan == nil || !ordinaryRetainedAnyCallback(plan.sig) || len(plan.captures) != 1 ||
		plan.captures[0].object != param || len(lit.Body.List) != 1 {
		return nil
	}
	call := ordinaryRetainedReturnCall(lit.Body.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != n ||
		!ordinaryRetainedBinding(info, call.Fun, param) ||
		!ordinaryRetainedBinding(info, call.Args[0], plan.sig.Params().At(0)) {
		return nil
	}
	for i, a := range call.Args[1:] {
		index, _ := ast.Unparen(a).(*ast.IndexExpr)
		if index == nil || !ordinaryRetainedBinding(info, index.X, plan.sig.Params().At(1)) ||
			!ordinaryRetainedIntConstant(info, index.Index, int64(i)) {
			return nil
		}
	}
	return &ordinaryRetainedArityFactory{sig: raw, inner: call, plan: plan, n: n}
}

// Accept local static items only with actual checked bodies. The remaining
// literals require their own exact capture proof (the stock numeric-provider
// owner for the original math wrappers). No function value qualifies from
// stock package name, spelling, or compatible Go signature alone.
func prepareOrdinaryRetainedArity(p *Package, record *types.Named, member *types.Var,
	extra *ordinaryRetainedArityExtra,
) *ordinaryRetainedArity {
	if p == nil || p.Info == nil || p.Type == nil || record == nil || member == nil || record.Obj().Pkg() != p.Type ||
		!ordinaryRetainedAnyCallback(member.Type()) || extra == nil {
		return nil
	}
	q := &ordinaryRetainedArity{outer: map[*ast.FuncLit]*ordinaryRetainedLiteral{},
		leaves: map[*ast.FuncLit]*ordinaryRetainedLiteral{}, values: map[ast.Expr]int{}, invokes: map[*ast.CallExpr]int{},
		statics: map[*types.Func]int{}}
	factories := map[*types.Func]*ordinaryRetainedArityFactory{}
	defined := map[*types.Func]bool{}
	for _, f := range p.Files {
		for _, x := range f.Decls {
			d, _ := x.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv != nil {
				continue
			}
			fn, _ := p.Info.Defs[d.Name].(*types.Func)
			if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
				continue
			}
			defined[fn] = true
			sig := fn.Type().(*types.Signature)
			if sig.Params().Len() != 1 || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), record) {
				continue
			}
			if raw, _ := ordinaryAnyArity(sig.Params().At(0).Type()); raw == nil {
				continue
			}
			if fn.Exported() {
				return nil // the selected local package cannot close an exported wrapper's uses
			}
			a := ordinaryRetainedArityFactorySite(p, record, member, d, fn)
			if a == nil {
				return nil
			}
			if q.raw[a.n] != nil {
				return nil
			}
			factories[fn], q.raw[a.n] = a, a.sig
			q.outer[a.plan.lit], q.invokes[a.inner] = a.plan, a.n
		}
	}
	if len(factories) == 0 {
		return nil
	}
	seen := map[*types.Func]bool{}
	for _, f := range p.Files {
		parents := closedCallableParents(f)
		for raw := range ast.Preorder(f) {
			id, _ := raw.(*ast.Ident)
			if id == nil {
				continue
			}
			fn, _ := p.Info.Uses[id].(*types.Func)
			a := factories[fn]
			if a == nil {
				continue
			}
			call, _ := closedCallableParent(parents, id).(*ast.CallExpr)
			if call == nil || ast.Unparen(call.Fun) != id || call.Ellipsis.IsValid() || len(call.Args) != 1 {
				return nil
			}
			leaf := ast.Unparen(call.Args[0])
			if !p.Info.Types[leaf].IsNil() && !types.Identical(p.Info.TypeOf(leaf), a.sig) {
				return nil
			}
			switch expr := leaf.(type) {
			case *ast.Ident:
				if !p.Info.Types[leaf].IsNil() {
					target, _ := p.Info.Uses[expr].(*types.Func)
					if target == nil || !defined[target] || target.Origin() != target {
						return nil
					}
					q.statics[target] = a.n
				}
			case *ast.FuncLit:
				if extra.literal == nil {
					return nil
				}
				ready := extra.literal(p, call, expr, a.sig)
				if ready == nil || ready.lit != expr || !types.Identical(ready.sig, a.sig) {
					return nil
				}
				q.leaves[expr] = ready
			default:
				return nil
			}
			seen[fn], q.values[leaf] = true, a.n
		}
	}
	if len(seen) != len(factories) {
		return nil
	}
	return q
}

func (e Emitter) retainedArity() *ordinaryRetainedArity {
	if e.c == nil || e.p == nil || e.c.closedPackageInit == nil || e.c.closedPackageInit.stockTestOnly ||
		e.genericName != "" || !e.production() || !e.ordinaryAnyCollections() {
		return nil
	}
	if q := e.c.ordinaryRetainedOptions[e.p.Type]; q != nil {
		return q.arity
	}
	return nil
}

func (e Emitter) retainedArityType(t types.Type) string {
	q := e.retainedArity()
	s, n := ordinaryAnyArity(t)
	if q == nil || n == 0 || q.raw[n] != s {
		return ""
	}
	return fmt.Sprintf("crate::go_retained_callback::Arity%d", n)
}

func (e Emitter) retainedArityValue(x ast.Expr, want types.Type) string {
	rt := e.retainedArityType(want)
	if rt == "" {
		return ""
	}
	q := e.retainedArity()
	leaf := ast.Unparen(x)
	n := q.values[leaf]
	if n == 0 {
		return "" // typed copies of the same snapshotted handle
	}
	if e.nilLiteral(x) {
		return "None"
	}
	make := fmt.Sprintf("crate::go_retained_callback::arity%d", n)
	if lit, _ := leaf.(*ast.FuncLit); q.leaves[lit] != nil {
		return e.emitOrdinaryRetainedLiteralAs(q.leaves[lit], rt, make, ")")
	}
	if id, _ := leaf.(*ast.Ident); id != nil {
		if f, _ := e.p.Info.Uses[id].(*types.Func); f != nil {
			return make + "(" + e.object(f, f.Name()) + ")"
		}
	}
	e.reject(x, "retained arity argument lost its exact callable owner")
	return ""
}

// An actual static inner leaf can intentionally discard an operand. Go
// still evaluates it; the normal binding needs a typed Rust placeholder,
// not a dropped argument or package-wide unnamed-parameter permission.
func (e Emitter) retainedArityDiscardedParameter(f *types.Func, v *types.Var, node ast.Node) string {
	q := e.retainedArity()
	if q == nil || q.statics[f] == 0 || v.Name() != "" && v.Name() != "_" {
		return ""
	}
	s, n := ordinaryAnyArity(f.Type())
	if s == nil || n != q.statics[f] {
		return ""
	}
	for i := 0; i < n; i++ {
		if s.Params().At(i) == v {
			return fmt.Sprintf("_rg_retained_unused_%d: %s", i, e.valueType(v.Type(), node))
		}
	}
	return ""
}

func (e Emitter) invokeRetainedArity(n *ast.CallExpr) string {
	q := e.retainedArity()
	if q == nil || q.invokes[n] == 0 {
		return ""
	}
	s, width := ordinaryAnyArity(e.p.Info.TypeOf(n.Fun))
	if s == nil || width != q.invokes[n] || len(n.Args) != width || n.Ellipsis.IsValid() {
		e.reject(n, "retained arity call lost its checked argument width")
	}
	e.checkSiblingTrapOrder(append([]ast.Expr{n.Fun}, n.Args...), "retained callback arguments mix calls with potentially trapping operands")
	out := "{ let _rg_arity_callee = " + e.eval(n.Fun, nil) + "; "
	args := make([]string, width)
	for i, a := range n.Args {
		args[i] = fmt.Sprintf("_rg_arity_arg%d", i)
		out += "let " + args[i] + " = " + e.eval(a, s.Params().At(i).Type()) + "; "
	}
	// Go evaluates the call operands before the nil function traps.
	e.c.usesTerminalTextPanic = true
	out += "let _rg_arity_fn = match _rg_arity_callee { Some(f) => f, None => crate::go_terminal_text_panic::raise(b\"runtime error: invalid memory address or nil pointer dereference\"), }; "
	return out + "_rg_arity_fn(" + strings.Join(args, ", ") + ") }"
}

func ordinaryRetainedArityRuntime() string {
	var out strings.Builder
	for n := 1; n <= 4; n++ {
		args := strings.TrimSuffix(strings.Repeat("Value, ", n), ", ")
		fmt.Fprintf(&out, "\npub(crate) type Arity%d = Option<Rc<dyn Fn(%s) -> Value>>;\n", n, args)
		fmt.Fprintf(&out, "pub(crate) fn arity%d(f: impl Fn(%s) -> Value + 'static) -> Arity%d { Some(Rc::new(f)) }\n", n, args, n)
	}
	return out.String()
}
