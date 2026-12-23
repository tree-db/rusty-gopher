package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// This is the physical source roster, not admission of package math. Each
// stock function value needs the same genuinely ready numerical provider
// as its direct-call form. A function name or a valid binary64 signature
// is not evidence for Go/Rust host numerical equivalence.
type ordinaryRetainedNumeric struct {
	pkg       *Package
	stock     *types.Package
	convert   *types.Func
	raw       [4]*types.Signature
	wrappers  map[*types.Func]*ordinaryRetainedNumericWrapper
	literals  map[*ast.FuncLit]*ordinaryRetainedNumericWrapper
	arguments map[ast.Expr]ordinaryRetainedNumericArgument
	invokes   map[*ast.CallExpr]int
}

type ordinaryRetainedNumericWrapper struct {
	fn       *types.Func
	layout   *types.Named
	arity    int
	raw      *types.Signature
	intoArity *ast.CallExpr
	literal  *ordinaryRetainedLiteral
	invoke   *ast.CallExpr
	fails    []*ast.ReturnStmt
}

type ordinaryRetainedNumericArgument struct {
	fn    *types.Func
	arity int
	stock bool
}

type ordinaryRetainedNumericReady struct {
	source *ordinaryRetainedNumeric
	native map[*types.Func]*ordinaryRetainedNativeFloat
}

func ordinaryFloat64Callable(t types.Type) (*types.Signature, int) {
	s, _ := types.Unalias(t).(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() < 1 || s.Params().Len() > 3 || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return nil, 0
	}
	for i := 0; i < s.Params().Len(); i++ {
		if !types.Identical(s.Params().At(i).Type(), types.Typ[types.Float64]) {
			return nil, 0
		}
	}
	return s, s.Params().Len()
}

func prepareOrdinaryRetainedNumeric(p *Package, layout *types.Named,
	toFloat *types.Func, typeError *types.Named, stock *types.Package,
) *ordinaryRetainedNumeric {
	if p == nil || p.Type == nil || p.Info == nil || layout == nil || layout.Obj().Pkg() != p.Type ||
		toFloat == nil || toFloat.Pkg() != p.Type || typeError == nil || typeError.Obj().Pkg() != p.Type ||
		stock == nil || stock.Path() != "math" {
		return nil
	}
	if !types.Implements(types.NewPointer(typeError), types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil
	}
	foundStock := false
	for _, imp := range p.Type.Imports() {
		foundStock = foundStock || imp == stock
	}
	if !foundStock {
		return nil
	}
	convert := toFloat.Type().(*types.Signature)
	if convert.Recv() != nil || convert.TypeParams().Len() != 0 || convert.Variadic() ||
		convert.Params().Len() != 1 || !exactRecursiveEmptyInterface(convert.Params().At(0).Type()) ||
		convert.Results().Len() != 2 || !types.Identical(convert.Results().At(0).Type(), types.Typ[types.Float64]) ||
		!types.Identical(convert.Results().At(1).Type(), types.Typ[types.Bool]) {
		return nil
	}
	q := &ordinaryRetainedNumeric{
		pkg: p, stock: stock, convert: toFloat, wrappers: map[*types.Func]*ordinaryRetainedNumericWrapper{},
		literals: map[*ast.FuncLit]*ordinaryRetainedNumericWrapper{},
		arguments: map[ast.Expr]ordinaryRetainedNumericArgument{}, invokes: map[*ast.CallExpr]int{},
	}
	declared := map[*types.Func]bool{}
	for _, f := range p.Files {
		for _, n := range f.Decls {
			d, _ := n.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv != nil {
				continue
			}
			fn, _ := p.Info.Defs[d.Name].(*types.Func)
			if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
				continue
			}
			declared[fn] = true
			s := fn.Type().(*types.Signature)
			if s.Params().Len() != 2 || s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), layout) ||
				!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) {
				continue
			}
			raw, n := ordinaryFloat64Callable(s.Params().At(1).Type())
			if raw == nil {
				continue
			}
			w := ordinaryRetainedNumericFactory(p, d, fn, layout, raw, n, toFloat, typeError)
			if w == nil || q.raw[n] != nil {
				return nil
			}
			q.raw[n], q.wrappers[fn], q.literals[w.literal.lit], q.invokes[w.invoke] = raw, w, w, n
		}
	}
	if !declared[toFloat] || len(q.wrappers) == 0 {
		return nil
	}
	active := map[*types.Func]bool{}
	for _, f := range p.Files {
		parents := closedCallableParents(f)
		for raw := range ast.Preorder(f) {
			id, _ := raw.(*ast.Ident)
			if id == nil {
				continue
			}
			fn, _ := p.Info.Uses[id].(*types.Func)
			w := q.wrappers[fn]
			if w == nil {
				continue
			}
			n, _ := closedCallableParent(parents, id).(*ast.CallExpr)
			if n == nil || ast.Unparen(n.Fun) != id || n.Ellipsis.IsValid() || len(n.Args) != 2 {
				return nil
			}
			arg := ast.Unparen(n.Args[1])
			if !types.Identical(p.Info.TypeOf(arg), w.raw) {
				return nil
			}
			var a ordinaryRetainedNumericArgument
			switch target := arg.(type) {
			case *ast.Ident:
				inner, _ := p.Info.Uses[target].(*types.Func)
				if !declared[inner] || inner.Origin() != inner {
					return nil
				}
				a = ordinaryRetainedNumericArgument{inner, w.arity, false}
			case *ast.SelectorExpr:
				qualifier, _ := ast.Unparen(target.X).(*ast.Ident)
				if qualifier == nil {
					return nil
				}
				pkg, _ := p.Info.Uses[qualifier].(*types.PkgName)
				inner, _ := p.Info.Uses[target.Sel].(*types.Func)
				if pkg == nil || pkg.Imported() != stock || inner == nil ||
					inner.Pkg() != stock || inner != stock.Scope().Lookup(inner.Name()) || p.Info.Selections[target] != nil {
					return nil
				}
				a = ordinaryRetainedNumericArgument{inner, w.arity, true}
			default:
				return nil
			}
			q.arguments[arg], active[fn] = a, true
		}
	}
	if len(active) != len(q.wrappers) {
		return nil
	}
	return q
}

func ordinaryRetainedNumericFactory(p *Package, d *ast.FuncDecl, fn *types.Func, layout *types.Named,
	raw *types.Signature, count int, toFloat *types.Func, typeError *types.Named,
) *ordinaryRetainedNumericWrapper {
	sig := fn.Type().(*types.Signature)
	if d.Body == nil || len(d.Body.List) != 1 || fn.Exported() || sig.Variadic() || sig.TypeParams().Len() != 0 {
		return nil
	}
	info := p.Info
	name, original := sig.Params().At(0), sig.Params().At(1)
	n := ordinaryRetainedReturnCall(d.Body.List[0])
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return nil
	}
	direct, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if direct == nil {
		return nil
	}
	intoArity, _ := info.Uses[direct].(*types.Func)
	if intoArity == nil || intoArity.Pkg() != p.Type {
		return nil
	}
	lit, _ := ast.Unparen(n.Args[0]).(*ast.FuncLit)
	if lit == nil || len(lit.Body.List) != 2*count+1 {
		return nil
	}
	plan := planOrdinaryRetainedLiteral(p, d, lit, map[*types.Var]ordinaryRetainedCaptureKind{original: ordinaryRetainedCallable})
	offset := 0
	if count > 1 {
		offset = 1 // the binary and ternary conventions ignore the original pipeline input
	}
	if plan == nil || len(plan.captures) != 2 || plan.sig.Params().Len() != count+offset ||
		plan.sig.Results().Len() != 1 || !exactRecursiveEmptyInterface(plan.sig.Results().At(0).Type()) {
		return nil
	}
	for _, capture := range plan.captures {
		if capture.object != name && capture.object != original {
			return nil
		}
	}
	lower := make([]*types.Var, count)
	fails := make([]*ast.ReturnStmt, count)
	var previousOK *types.Var
	for i := range lower {
		arg := plan.sig.Params().At(i + offset)
		a, _ := lit.Body.List[2*i].(*ast.AssignStmt)
		stop, _ := lit.Body.List[2*i+1].(*ast.IfStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 || stop == nil ||
			stop.Init != nil || stop.Else != nil || len(stop.Body.List) != 1 {
			return nil
		}
		call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !ordinaryRetainedBinding(info, call.Args[0], arg) {
			return nil
		}
		callee, _ := ast.Unparen(call.Fun).(*ast.Ident)
		v, _ := a.Lhs[0].(*ast.Ident)
		ok, _ := a.Lhs[1].(*ast.Ident)
		if callee == nil || info.Uses[callee] != toFloat || v == nil || ok == nil {
			return nil
		}
		lower[i], _ = info.Defs[v].(*types.Var)
		okVar, _ := info.Defs[ok].(*types.Var)
		// In r, ok := toFloat(y), r is newly declared while ok can
		// be the same typed binding already written and checked above.
		if okVar == nil && previousOK != nil && info.Uses[ok] == previousOK {
			okVar = previousOK
		}
		test, _ := ast.Unparen(stop.Cond).(*ast.UnaryExpr)
		fail, _ := stop.Body.List[0].(*ast.ReturnStmt)
		if lower[i] == nil || !types.Identical(lower[i].Type(), types.Typ[types.Float64]) ||
			okVar == nil || !types.Identical(okVar.Type(), types.Typ[types.Bool]) || test == nil || test.Op != token.NOT ||
			!ordinaryRetainedBinding(info, test.X, okVar) || !ordinaryNumericErrorOperand(info, fail, typeError, name, arg) {
			return nil
		}
		previousOK, fails[i] = okVar, fail
	}
	invoke := ordinaryRetainedReturnCall(lit.Body.List[len(lit.Body.List)-1])
	if invoke == nil || invoke.Ellipsis.IsValid() || len(invoke.Args) != count ||
		!ordinaryRetainedBinding(info, invoke.Fun, original) {
		return nil
	}
	for i, a := range invoke.Args {
		if !ordinaryRetainedBinding(info, a, lower[i]) {
			return nil
		}
	}
	return &ordinaryRetainedNumericWrapper{fn, layout, count, raw, n, plan, invoke, fails}
}

func ordinaryNumericErrorOperand(info *types.Info, ret *ast.ReturnStmt, typ *types.Named, name, arg *types.Var) bool {
	if ret == nil || len(ret.Results) != 1 {
		return false
	}
	x, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if x == nil || x.Op != token.AND || !types.Identical(info.TypeOf(x), types.NewPointer(typ)) {
		return false
	}
	init, _ := ast.Unparen(x.X).(*ast.CompositeLit)
	return init != nil && len(init.Elts) == 2 && ordinaryRetainedBinding(info, init.Elts[0], name) &&
		ordinaryRetainedBinding(info, init.Elts[1], arg)
}

func (q *ordinaryRetainedNumeric) arityExtra() *ordinaryRetainedArityExtra {
	if q == nil {
		return nil
	}
	return &ordinaryRetainedArityExtra{
		literal: func(p *Package, call *ast.CallExpr, lit *ast.FuncLit, raw *types.Signature) *ordinaryRetainedLiteral {
			w := q.literals[lit]
			if q.pkg != p || w == nil || w.intoArity != call || !types.Identical(w.literal.sig, raw) {
				return nil
			}
			return w.literal
		},
	}
}

// Read-only identity for physical import diagnostics. Unlike the Ready
// method, this does not claim that the numerical provider is implemented.
func (q *ordinaryRetainedNumeric) observesStockValue(p *Package, n *ast.SelectorExpr, fn *types.Func) bool {
	if q == nil || q.pkg != p || n == nil || fn == nil {
		return false
	}
	a := q.arguments[n]
	return a.stock && a.fn == fn && fn.Pkg() == q.stock
}

func (q *ordinaryRetainedNumeric) withVerifiedNumericalProviders(
	provider func(*types.Func, int) *ordinaryRetainedNativeFloat,
	floatReady func(*Package, *types.Func) bool,
	errorReady func(*Package, *ast.ReturnStmt) bool,
) *ordinaryRetainedNumericReady {
	if q == nil || provider == nil || floatReady == nil || errorReady == nil ||
		!floatReady(q.pkg, q.convert) {
		return nil
	}
	native := map[*types.Func]*ordinaryRetainedNativeFloat{}
	var compiler *Compiler
	for _, a := range q.arguments {
		if !a.stock || native[a.fn] != nil {
			continue
		}
		r := provider(a.fn, a.arity)
		args := make([]string, a.arity)
		for i := range args {
			args[i] = fmt.Sprintf("_rg_numeric_arg_%d", i)
		}
		if r.preview(a.fn, args) == "" || (compiler != nil && compiler != r.compiler) {
			return nil
		}
		compiler, native[a.fn] = r.compiler, r
	}
	for _, w := range q.wrappers {
		for _, fail := range w.fails {
			if !errorReady(q.pkg, fail) {
				return nil
			}
		}
	}
	return &ordinaryRetainedNumericReady{q, native}
}

func (q *ordinaryRetainedNumericReady) ownsStockValue(p *Package, n *ast.SelectorExpr, fn *types.Func) bool {
	return q != nil && q.source.observesStockValue(p, n, fn)
}

func (e Emitter) retainedNumeric() *ordinaryRetainedNumericReady {
	if e.retainedArity() == nil {
		return nil
	}
	return e.c.ordinaryRetainedOptions[e.p.Type].numeric
}

func (e Emitter) retainedNumericType(t types.Type) string {
	s, n := ordinaryFloat64Callable(t)
	if q := e.retainedNumeric(); q != nil && n != 0 && q.source.raw[n] == s {
		return fmt.Sprintf("crate::go_retained_callback::Numeric%d", n)
	}
	return ""
}

func (e Emitter) retainedNumericValue(x ast.Expr, want types.Type) string {
	rt := e.retainedNumericType(want)
	if rt == "" {
		return ""
	}
	q := e.retainedNumeric()
	v := q.source.arguments[ast.Unparen(x)]
	if v.fn == nil {
		return "" // checked capture or ordinary typed read of the same handle
	}
	e.markFloat()
	ctor := fmt.Sprintf("crate::go_retained_callback::numeric%d", v.arity)
	if !v.stock {
		return ctor + "(" + e.object(v.fn, v.fn.Name()) + ")"
	}
	args := make([]string, v.arity)
	for i := range args {
		args[i] = fmt.Sprintf("_rg_numeric_arg_%d", i)
	}
	body := q.native[v.fn].emit(e, v.fn, args)
	if body == "" {
		e.reject(x, "the retained stock value lost its exact numerical provider")
	}
	return ctor + "(|" + strings.Join(args, ", ") + "| { " + body + " })"
}

func (e Emitter) invokeRetainedNumeric(n *ast.CallExpr) string {
	q := e.retainedNumeric()
	if q == nil || q.source.invokes[n] == 0 {
		return ""
	}
	if len(n.Args) != q.source.invokes[n] || n.Ellipsis.IsValid() {
		e.reject(n, "retained numerical call lost its original operand count")
	}
	e.checkSiblingTrapOrder(append([]ast.Expr{n.Fun}, n.Args...), "retained numerical call mixes calls with potentially trapping operands")
	var out strings.Builder
	out.WriteString("{ let _rg_numeric_callee = " + e.eval(n.Fun, nil) + "; ")
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = fmt.Sprintf("_rg_numeric_arg_%d", i)
		fmt.Fprintf(&out, "let %s = %s; ", args[i], e.eval(a, types.Typ[types.Float64]))
	}
	out.WriteString("_rg_numeric_callee(" + strings.Join(args, ", ") + ") }")
	return out.String()
}

func ordinaryRetainedNumericRuntime() string {
	var out strings.Builder
	for n := 1; n <= 3; n++ {
		args := strings.TrimSuffix(strings.Repeat("f64, ", n), ", ")
		fmt.Fprintf(&out, "\npub(crate) type Numeric%d = Rc<dyn Fn(%s) -> f64>;\n", n, args)
		fmt.Fprintf(&out, "pub(crate) fn numeric%d(f: impl Fn(%s) -> f64 + 'static) -> Numeric%d { Rc::new(f) }\n", n, args, n)
	}
	return out.String()
}
