package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Count only bare directives and literal %% escapes; leave all other formats
// to the existing formatter and its normal refusal precedence.
func bareDecimalStringerVerbs(s string, verb byte) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		i++
		if i >= len(s) {
			return -1
		}
		switch s[i] {
		case '%':
		case verb:
			count++
		default:
			return -1
		}
	}
	return count
}

// Prove the real String method is total: a single return of stock Sprintf
// over one builtin int conversion of the value receiver, rendered once by
// ordinary %d. No alternate fmt hook, recursion, or user effect is possible.
func (e Emitter) constDecimalStringer(t *types.Named) *types.Func {
	if t.Obj().Pkg() != e.p.Type || t.Obj().Parent() != e.p.Type.Scope() ||
		!types.Identical(t.Underlying(), types.Typ[types.Int]) || t.TypeParams().Len() != 0 {
		return nil
	}
	set := types.NewMethodSet(t)
	if set.Lookup(nil, "Format") != nil || set.Lookup(nil, "Error") != nil {
		return nil
	}
	sel := set.Lookup(nil, "String")
	if sel == nil || sel.Indirect() || len(sel.Index()) != 1 {
		return nil
	}
	fn := sel.Obj().(*types.Func)
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), t) || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	d, production := e.staticFormatBody(fn, true)
	if !production || d == nil || len(d.Body.List) != 1 {
		return nil
	}
	r, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return nil
	}
	inner, ok := ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if !ok || !workerStockCall(e.c, e.p, inner, "fmt", "Sprintf") || len(inner.Args) != 2 {
		return nil
	}
	fmtVal := e.p.Info.Types[inner.Args[0]].Value
	if fmtVal == nil || fmtVal.Kind() != constant.String || bareDecimalStringerVerbs(constant.StringVal(fmtVal), 'd') != 1 {
		return nil
	}
	con, ok := ast.Unparen(inner.Args[1]).(*ast.CallExpr)
	if !ok || con.Ellipsis.IsValid() || len(con.Args) != 1 || !e.p.Info.Types[con.Fun].IsType() ||
		!types.Identical(e.p.Info.TypeOf(con), types.Typ[types.Int]) || !e.recoverRef(con.Args[0], sig.Recv()) {
		return nil
	}
	return fn
}

// Deliberately accept only complete constant-operand calls. Thus the new
// implicit method calls introduce no extra operand order or trapping surface.
func (e Emitter) constDecimalStringers(n *ast.CallExpr, format string) []*types.Func {
	if !e.production() || e.example || e.genericName != "" || e.c.pkgs["fmt"] != nil || len(n.Args) < 2 ||
		!workerStockCall(e.c, e.p, n, "fmt", "Sprintf") || bareDecimalStringerVerbs(format, 'v') != len(n.Args)-1 {
		return nil
	}
	fs := make([]*types.Func, 0, len(n.Args)-1)
	for _, x := range n.Args[1:] {
		v := e.p.Info.Types[x].Value
		t, ok := types.Unalias(e.p.Info.TypeOf(x)).(*types.Named)
		if !ok || v == nil || v.Kind() != constant.Int {
			return nil
		}
		m := e.constDecimalStringer(t)
		if m == nil {
			return nil
		}
		fs = append(fs, m)
	}
	return fs
}
