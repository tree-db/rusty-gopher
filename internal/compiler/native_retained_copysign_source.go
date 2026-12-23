package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

// This is only a typed source/transfer receipt. In particular, keeping the
// same float64 payload across a successful conversion does not identify who
// produced it or prove that a Go and Rust NaN have the same sign.
type retainedCopysignSource struct {
	pkg       *Package
	file      *ast.File
	spec      *ast.ImportSpec
	selector  *ast.SelectorExpr
	stock     *types.Func
	wrapper   *ordinaryRetainedNumericWrapper
	convert   *ast.FuncDecl
	big       *ast.FuncDecl
	right     *types.Var
	converted *types.Var
	project   *ast.CallExpr
	f64copy   *ast.ReturnStmt
}

// Bind the actual higher-order operand and its second dynamic input. The
// registry's normal retained-value and dynamic VM provenance checks still
// own its activation; this pass installs no renderer or import permission.
func (q *ordinaryRetainedNumeric) inspectRetainedCopysignSource(p *Package, file *ast.File, im *ast.ImportSpec) *retainedCopysignSource {
	if q == nil || p == nil || q.pkg != p || p.Info == nil || p.Type == nil || q.stock == nil ||
		q.stock.Path() != "math" || file == nil || im == nil || !slices.Contains(p.Files, file) ||
		!slices.Contains(file.Imports, im) || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	alias := checkedInitImport(p, im)
	fn, _ := q.stock.Scope().Lookup("Copysign").(*types.Func)
	if alias == nil || alias.Imported() != q.stock || !externalMathGoSignature(fn,
		[]types.BasicKind{types.Float64, types.Float64}, types.Float64) {
		return nil
	}
	var selector *ast.SelectorExpr
	var w *ordinaryRetainedNumericWrapper
	for node := range ast.Preorder(file) {
		call, _ := node.(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
			continue
		}
		sel, _ := ast.Unparen(call.Args[1]).(*ast.SelectorExpr)
		if sel == nil || !q.observesStockValue(p, sel, fn) {
			continue
		}
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		id, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if base == nil || p.Info.Uses[base] != alias || id == nil {
			continue
		}
		owner, _ := p.Info.Uses[id].(*types.Func)
		got := q.wrappers[owner]
		if selector != nil || got == nil || got.arity != 2 {
			return nil
		}
		selector, w = sel, got
	}
	if w == nil || w.literal == nil || w.literal.lit == nil || w.literal.lit.Body == nil ||
		len(w.literal.lit.Body.List) != 5 || w.literal.sig.Params().Len() != 3 ||
		w.invoke == nil || len(w.invoke.Args) != 2 {
		return nil
	}
	second, _ := w.literal.lit.Body.List[2].(*ast.AssignStmt)
	if second == nil || second.Tok != token.DEFINE || len(second.Lhs) != 2 || len(second.Rhs) != 1 {
		return nil
	}
	proj, _ := ast.Unparen(second.Rhs[0]).(*ast.CallExpr)
	id, _ := second.Lhs[0].(*ast.Ident)
	if proj == nil || proj.Ellipsis.IsValid() || len(proj.Args) != 1 ||
		!retainedSignBinding(p.Info, proj.Fun, q.convert) || id == nil {
		return nil
	}
	converted, _ := p.Info.Defs[id].(*types.Var)
	right := w.literal.sig.Params().At(2)
	if converted == nil || !types.Identical(converted.Type(), types.Typ[types.Float64]) ||
		!retainedSignBinding(p.Info, proj.Args[0], right) || !retainedSignBinding(p.Info, w.invoke.Args[1], converted) {
		return nil
	}
	convert, big, copy := checkRetainedFloatSignConversion(p, q.convert)
	if convert == nil {
		return nil
	}
	return &retainedCopysignSource{pkg: p, file: file, spec: im, selector: selector, stock: fn,
		wrapper: w, convert: convert, big: big, right: right, converted: converted, project: proj, f64copy: copy}
}

// describeStockCopysignKernel establishes the exact bit-mask operation on
// two already evaluated f64 operands. This does not claim that all original
// VM producers delivered the same sign, or mark the kernel for emission.
func (s *retainedCopysignSource) describeStockCopysignKernel(c *Compiler, q *preparedNativeStockIEEE,
	p *Package, file *ast.File, spec *ast.ImportSpec, selector *ast.SelectorExpr, stock *types.Func,
	left, right string,
) string {
	if s == nil || c == nil || p == nil || s.pkg != p || s.file != file || s.spec != spec || s.selector != selector ||
		s.stock != stock || c.pkgs[p.ImportPath] != p || q.operation(c, stock) != "copysign" ||
		left == "" || right == "" {
		return ""
	}
	return "crate::go_ieee_scalar::copysign(" + left + ", " + right + ")"
}

func retainedSignBinding(info *types.Info, expr ast.Expr, object types.Object) bool {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	return id != nil && object != nil && info.Uses[id] == object
}

func retainedSignFunctionDecl(p *Package, fn *types.Func) *ast.FuncDecl {
	if p == nil || p.Info == nil || p.Type == nil || fn == nil || fn.Pkg() != p.Type ||
		fn.Parent() != p.Type.Scope() || fn.Origin() != fn {
		return nil
	}
	for _, f := range p.Files {
		for _, raw := range f.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if d != nil && p.Info.Defs[d.Name] == fn && d.Recv == nil && d.Body != nil {
				return d
			}
		}
	}
	return nil
}

func retainedSignBool(p *Package, expr ast.Expr, name string) bool {
	return retainedSignBinding(p.Info, expr, types.Universe.Lookup(name))
}

func retainedSignFloatConversion(p *Package, expr ast.Expr) *ast.CallExpr {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !p.Info.Types[call.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(call), types.Typ[types.Float64]) {
		return nil
	}
	return call
}

// Read all four original typed arms. The binary64 arm is not a numeric
// operation: it returns exactly the concrete dynamic payload. The integer
// and big.Int paths require their own installed data/runtime receipts.
func checkRetainedFloatSignConversion(p *Package, fn *types.Func) (*ast.FuncDecl, *ast.FuncDecl, *ast.ReturnStmt) {
	d := retainedSignFunctionDecl(p, fn)
	if d == nil || len(d.Body.List) != 1 {
		return nil, nil, nil
	}
	sig := fn.Type().(*types.Signature)
	s, _ := d.Body.List[0].(*ast.TypeSwitchStmt)
	if s == nil || s.Init != nil || s.Body == nil || len(s.Body.List) != 4 || sig.Params().Len() != 1 {
		return nil, nil, nil
	}
	a, _ := s.Assign.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil, nil
	}
	t, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	if t == nil || t.Type != nil || !retainedSignBinding(p.Info, t.X, sig.Params().At(0)) {
		return nil, nil, nil
	}
	var floatCopy *ast.ReturnStmt
	var big *ast.FuncDecl
	var seenInt, seenDefault bool
	for _, raw := range s.Body.List {
		cs, _ := raw.(*ast.CaseClause)
		if cs == nil || len(cs.Body) != 1 || len(cs.List) > 1 {
			return nil, nil, nil
		}
		ret, _ := cs.Body[0].(*ast.ReturnStmt)
		if ret == nil || len(ret.Results) != 2 {
			return nil, nil, nil
		}
		if len(cs.List) == 0 {
			zero := p.Info.Types[ret.Results[0]].Value
			if seenDefault || zero == nil || (zero.Kind() != constant.Int && zero.Kind() != constant.Float) ||
				constant.Sign(zero) != 0 || !retainedSignBool(p, ret.Results[1], "false") {
				return nil, nil, nil
			}
			seenDefault = true
			continue
		}
		v, _ := p.Info.Implicits[cs].(*types.Var)
		t := p.Info.TypeOf(cs.List[0])
		if v == nil || t == nil || !types.Identical(v.Type(), t) || !retainedSignBool(p, ret.Results[1], "true") {
			return nil, nil, nil
		}
		switch {
		case types.Identical(t, types.Typ[types.Int]):
			cast := retainedSignFloatConversion(p, ret.Results[0])
			if seenInt || cast == nil || !retainedSignBinding(p.Info, cast.Args[0], v) {
				return nil, nil, nil
			}
			seenInt = true
		case types.Identical(t, types.Typ[types.Float64]):
			if floatCopy != nil || !retainedSignBinding(p.Info, ret.Results[0], v) {
				return nil, nil, nil
			}
			floatCopy = ret
		default:
			ptr, _ := types.Unalias(t).(*types.Pointer)
			if big != nil || ptr == nil {
				return nil, nil, nil
			}
			named, _ := types.Unalias(ptr.Elem()).(*types.Named)
			call, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
			if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "math/big" ||
				named.Obj().Pkg().Scope().Lookup("Int") != named.Obj() || call == nil ||
				call.Ellipsis.IsValid() || len(call.Args) != 1 || !retainedSignBinding(p.Info, call.Args[0], v) {
				return nil, nil, nil
			}
			id, _ := ast.Unparen(call.Fun).(*ast.Ident)
			if id == nil {
				return nil, nil, nil
			}
			f, _ := p.Info.Uses[id].(*types.Func)
			big = retainedSignFunctionDecl(p, f)
			if !checkRetainedBigFloatSource(p, big, f, ptr) {
				return nil, nil, nil
			}
		}
	}
	if !seenInt || !seenDefault || floatCopy == nil || big == nil {
		return nil, nil, nil
	}
	return d, big, floatCopy
}

func retainedSignBigMethod(p *Package, expr ast.Expr, receiver *types.Var, name string, want types.Type) bool {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 || !types.Identical(p.Info.TypeOf(call), want) {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || sel.Sel.Name != name || !retainedSignBinding(p.Info, sel.X, receiver) {
		return false
	}
	s := p.Info.Selections[sel]
	m := types.NewMethodSet(receiver.Type()).Lookup(nil, name)
	return s != nil && m != nil && s.Kind() == types.MethodVal && len(s.Index()) == 1 &&
		types.Identical(s.Recv(), receiver.Type()) && s.Obj() == m.Obj() && p.Info.Uses[sel.Sel] == m.Obj()
}

func retainedSignStockCall(p *Package, call *ast.CallExpr, path, name string, n int) *types.Func {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != n {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || p.Info.Selections[sel] != nil {
		return nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	b, _ := p.Info.Uses[id].(*types.PkgName)
	f, _ := p.Info.Uses[sel.Sel].(*types.Func)
	if b == nil || b.Imported().Path() != path || f == nil || f.Pkg() != b.Imported() ||
		f != f.Pkg().Scope().Lookup(name) {
		return nil
	}
	return f
}

func retainedSignSingleReturn(b *ast.BlockStmt) ast.Expr {
	if b == nil || len(b.List) != 1 {
		return nil
	}
	ret, _ := b.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	return ret.Results[0]
}

// The exact original big-number route has no arbitrary f64 input: it uses
// a canonical Int64 conversion, a precision-64 parse of its decimal String,
// or Inf of its sign when the parse fails. This identifies those operands;
// an exact native BigInt and decimal parser are still required before use.
func checkRetainedBigFloatSource(p *Package, d *ast.FuncDecl, f *types.Func, ptr *types.Pointer) bool {
	if d == nil || f == nil || len(d.Body.List) != 3 {
		return false
	}
	sig := f.Type().(*types.Signature)
	f64 := types.Typ[types.Float64]
	if sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), ptr) || !types.Identical(sig.Results().At(0).Type(), f64) ||
		sig.Variadic() || sig.TypeParams().Len() != 0 {
		return false
	}
	receiver := sig.Params().At(0)
	fast, _ := d.Body.List[0].(*ast.IfStmt)
	reparse, _ := d.Body.List[1].(*ast.IfStmt)
	last, _ := d.Body.List[2].(*ast.ReturnStmt)
	if fast == nil || fast.Init != nil || fast.Else != nil || reparse == nil || reparse.Else != nil ||
		last == nil || len(last.Results) != 1 || !retainedSignBigMethod(p, fast.Cond, receiver, "IsInt64", types.Typ[types.Bool]) {
		return false
	}
	cast := retainedSignFloatConversion(p, retainedSignSingleReturn(fast.Body))
	a, _ := reparse.Init.(*ast.AssignStmt)
	if cast == nil || !retainedSignBigMethod(p, cast.Args[0], receiver, "Int64", types.Typ[types.Int64]) ||
		a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return false
	}
	n, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	pf := retainedSignStockCall(p, n, "strconv", "ParseFloat", 2)
	if pf == nil {
		return false
	}
	ps, _ := pf.Type().(*types.Signature)
	errorType := types.Universe.Lookup("error").Type()
	if ps == nil || ps.Recv() != nil || !exactCallSignatureTypes(ps,
		[]types.Type{types.Typ[types.String], types.Typ[types.Int]}, []types.Type{f64, errorType}) ||
		!retainedSignBigMethod(p, n.Args[0], receiver, "String", types.Typ[types.String]) {
		return false
	}
	bits := p.Info.Types[n.Args[1]].Value
	if bits == nil || bits.Kind() != constant.Int {
		return false
	}
	precision, exact := constant.Int64Val(bits)
	if !exact || precision != 64 {
		return false
	}
	left, _ := a.Lhs[0].(*ast.Ident)
	right, _ := a.Lhs[1].(*ast.Ident)
	eq, _ := ast.Unparen(reparse.Cond).(*ast.BinaryExpr)
	if left == nil || right == nil || p.Info.Defs[left] == nil || p.Info.Defs[right] == nil ||
		eq == nil || eq.Op != token.EQL || !retainedSignBinding(p.Info, eq.X, p.Info.Defs[right]) ||
		!retainedSignBinding(p.Info, eq.Y, types.Universe.Lookup("nil")) ||
		!retainedSignBinding(p.Info, retainedSignSingleReturn(reparse.Body), p.Info.Defs[left]) {
		return false
	}
	inf, _ := ast.Unparen(last.Results[0]).(*ast.CallExpr)
	op := retainedSignStockCall(p, inf, "math", "Inf", 1)
	return externalMathGoSignature(op, []types.BasicKind{types.Int}, types.Float64) &&
		retainedSignBigMethod(p, inf.Args[0], receiver, "Sign", types.Typ[types.Int])
}
