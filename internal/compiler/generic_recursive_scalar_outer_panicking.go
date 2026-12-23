package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A selected-method ticket includes its exact original object and this
// concrete owner. Rendering a builtin string panic in a producer needs
// the existing Go string-payload runtime at publication; emitting this
// isolated code alone is not permission to admit a caller or recover.
type recursiveOuterStringPanicBody struct {
	owner  *recursiveScalarOuterLayout
	origin *types.Func
	rust   string
}

func recursiveOuterExprCall(stmt ast.Stmt) *ast.CallExpr {
	expr, _ := stmt.(*ast.ExprStmt)
	if expr == nil {
		return nil
	}
	call, _ := ast.Unparen(expr.X).(*ast.CallExpr)
	return call
}

func recursiveOuterSelectedCall(p *Package, call *ast.CallExpr, origin *types.Func, arity int) *ast.SelectorExpr {
	if p == nil || p.Info == nil || call == nil || origin == nil ||
		len(call.Args) != arity || call.Ellipsis.IsValid() {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 ||
		!types.Identical(pick.Recv(), p.Info.TypeOf(sel.X)) {
		return nil
	}
	f, _ := pick.Obj().(*types.Func)
	if f == nil || f.Origin() != origin.Origin() {
		return nil
	}
	return sel
}

func recursiveOuterOwnCall(p *Package, call *ast.CallExpr, origin *types.Func, recv *types.Var, arity int) bool {
	sel := recursiveOuterSelectedCall(p, call, origin, arity)
	return sel != nil && listIdent(p.Info, sel.X) == recv
}

func recursiveOuterBuiltinStringPanic(p *Package, b *ast.BlockStmt) (string, bool) {
	if b == nil || len(b.List) != 1 {
		return "", false
	}
	call := recursiveOuterExprCall(b.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		listIdent(p.Info, call.Fun) != types.Universe.Lookup("panic") {
		return "", false
	}
	v := p.Info.Types[ast.Unparen(call.Args[0])]
	if v.Value == nil || v.Value.Kind() != constant.String ||
		!types.Identical(types.Default(v.Type), types.Typ[types.String]) {
		return "", false
	}
	raw := constant.StringVal(v.Value)
	return raw, len(raw) <= 4096
}

func recursiveOuterPanicExpression(raw string) string {
	// Same nominal builtin string payload already used by the narrow
	// plain-string recovery mode. These bytes are not Rust UTF-8 text.
	return "crate::go_typed_panic::panic_builtin_str(crate::go_string::Str::new(" + rustByteLiteral(raw) + "))"
}

func (q *recursiveScalarOuterLayout) planGuardedScalarRead(p *Package, family *recursiveScalarBodyFamily,
	d, predicate *ast.FuncDecl) *recursiveOuterStringPanicBody {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !types.Identical(s.Results().At(0).Type(), tp) ||
		len(d.Body.List) != 2 || q.rustNodeNilGetter(p, family, predicate) == "" {
		return nil
	}
	ifs, _ := d.Body.List[0].(*ast.IfStmt)
	ret, _ := d.Body.List[1].(*ast.ReturnStmt)
	if ifs == nil || ifs.Init != nil || ifs.Else != nil || ret == nil || len(ret.Results) != 1 ||
		!types.Identical(p.Info.TypeOf(ret.Results[0]), tp) {
		return nil
	}
	check, _ := p.Info.Defs[predicate.Name].(*types.Func)
	cond, _ := ast.Unparen(ifs.Cond).(*ast.CallExpr)
	if !recursiveOuterOwnCall(p, cond, check, s.Recv(), 0) {
		return nil
	}
	msg, ok := recursiveOuterBuiltinStringPanic(p, ifs.Body)
	body := q.walkPlan(p, family, tp)
	if !ok || body == nil {
		return nil
	}
	cell := q.walk(p, body, ret.Results[0], s.Recv(), tp)
	if cell.typ != types.Typ[types.Int] || cell.last == nil {
		return nil
	}
	return &recursiveOuterStringPanicBody{q, f, fmt.Sprintf(
		"impl %s { pub fn %s(_g_owner: %s) -> i64 { if %s::%s(_g_owner.clone()) { %s; } %s } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol),
		q.symbol, name(check.Name()), recursiveOuterPanicExpression(msg), cell.rust)}
}

func (q *recursiveScalarOuterLayout) planGuardedScalarTake(p *Package, family *recursiveScalarBodyFamily,
	d, target, predicate *ast.FuncDecl, remove *recursiveOuterDirectMethod) *recursiveOuterStringPanicBody {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !types.Identical(s.Results().At(0).Type(), tp) ||
		len(d.Body.List) != 3 || q.rustTryTakePair(p, family, target, predicate, remove) == "" {
		return nil
	}
	a, _ := d.Body.List[0].(*ast.AssignStmt)
	ifs, _ := d.Body.List[1].(*ast.IfStmt)
	ret, _ := d.Body.List[2].(*ast.ReturnStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 ||
		ifs == nil || ifs.Init != nil || ifs.Else != nil || ret == nil || len(ret.Results) != 1 {
		return nil
	}
	val, _ := a.Lhs[0].(*ast.Ident)
	flag, _ := a.Lhs[1].(*ast.Ident)
	value, _ := p.Info.Defs[val].(*types.Var)
	okay, _ := p.Info.Defs[flag].(*types.Var)
	if value == nil || okay == nil || value == okay || val.Name == "_" || flag.Name == "_" ||
		!types.Identical(value.Type(), tp) || okay.Type() != types.Typ[types.Bool] ||
		listIdent(p.Info, ret.Results[0]) != value {
		return nil
	}
	call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	source, _ := p.Info.Defs[target.Name].(*types.Func)
	neg, _ := ast.Unparen(ifs.Cond).(*ast.UnaryExpr)
	msg, ok := recursiveOuterBuiltinStringPanic(p, ifs.Body)
	if !recursiveOuterOwnCall(p, call, source, s.Recv(), 0) || neg == nil || neg.Op != token.NOT ||
		listIdent(p.Info, neg.X) != okay || !ok {
		return nil
	}
	return &recursiveOuterStringPanicBody{q, f, fmt.Sprintf(
		"impl %s { pub fn %s(_g_owner: %s) -> i64 { let (_g_value, _g_ok) = %s::%s(_g_owner); if !_g_ok { %s; } _g_value } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol),
		q.symbol, name(source.Name()), recursiveOuterPanicExpression(msg))}
}
