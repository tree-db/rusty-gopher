package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Post-parse module "search" metadata stays on the original Config
// pointers. ResolvePath receives only the checked string and dir; this
// role neither defers a filesystem read nor replaces the returned Query.
type nativeModuleSearchPath struct {
	p       *Package
	core    *nativeCoreParserErrorReady
	parse   *types.Func
	resolve *types.Func
	toText  *types.Func
	call    *ast.CallExpr
	str     *types.Var
	null    *types.Var
	yes     *ast.AssignStmt
	no      *ast.AssignStmt
}

func prepareNativeModuleSearchPath(core *nativeCoreParserErrorReady,
	parse, resolve, toText *types.Func) *nativeModuleSearchPath {
	if core == nil || core.source == nil || parse == nil || resolve == nil || toText == nil {
		return nil
	}
	p := core.source.parser.p
	if p == nil || p.Info == nil || parse.Pkg() != p.Type || resolve.Pkg() != p.Type || toText.Pkg() != p.Type {
		return nil
	}
	d := logicalDecl(p, parse)
	sig, _ := parse.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 4 || sig == nil ||
		sig.Params().Len() != 2 || sig.Results().Len() != 2 {
		return nil
	}
	bind := nativeVMF64Assignment(d.Body.List[0], token.DEFINE, 2, 1)
	guard, _ := d.Body.List[1].(*ast.IfStmt)
	iter, _ := d.Body.List[2].(*ast.RangeStmt)
	ret, _ := d.Body.List[3].(*ast.ReturnStmt)
	if bind == nil || guard == nil || guard.Body == nil || len(guard.Body.List) != 1 ||
		iter == nil || iter.Body == nil || len(iter.Body.List) != 1 || ret == nil || len(ret.Results) != 2 ||
		!p.Info.Types[ret.Results[1]].IsNil() {
		return nil
	}
	root := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	call, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	if root == nil || call == nil || !core.ownsParseFailure(p, call, core.source.parser.parseRoot) ||
		!nativeVMWireStackRef(p, call.Args[0], sig.Params().At(0)) ||
		!nativeVMWireStackRef(p, ret.Results[0], root) ||
		nativeVMEntryDirectField(p, iter.X, root) == nil || iter.Tok != token.DEFINE {
		return nil
	}
	owner := ordinaryKeysDefined(p.Info, iter.Value)
	meta, _ := iter.Body.List[0].(*ast.IfStmt)
	if owner == nil || meta == nil || meta.Init != nil || meta.Else != nil ||
		meta.Body == nil || len(meta.Body.List) != 1 {
		return nil
	}
	test, _ := ast.Unparen(meta.Cond).(*ast.BinaryExpr)
	keys, _ := meta.Body.List[0].(*ast.RangeStmt)
	if test == nil || test.Op != token.NEQ || !p.Info.Types[test.Y].IsNil() ||
		keys == nil || keys.Tok != token.DEFINE || keys.Body == nil || len(keys.Body.List) != 1 {
		return nil
	}
	originalMeta := nativeVMEntryDirectField(p, test.X, owner)
	keyList, _ := ast.Unparen(keys.X).(*ast.SelectorExpr)
	keyItem := ordinaryKeysDefined(p.Info, keys.Value)
	match, _ := keys.Body.List[0].(*ast.IfStmt)
	if keyList == nil || keyItem == nil || originalMeta == nil ||
		nativeVMEntryDirectField(p, keyList.X, owner) != originalMeta ||
		match == nil || match.Init != nil || match.Else != nil ||
		match.Body == nil || len(match.Body.List) != 1 {
		return nil
	}
	anyKey, _ := ast.Unparen(match.Cond).(*ast.BinaryExpr)
	check, _ := match.Body.List[0].(*ast.IfStmt)
	if anyKey == nil || anyKey.Op != token.LOR || check == nil || check.Else != nil ||
		check.Body == nil || len(check.Body.List) != 1 {
		return nil
	}
	a, b := nativeModuleSearchTest(p, anyKey.X, keyItem), nativeModuleSearchTest(p, anyKey.Y, keyItem)
	read := nativeVMF64Assignment(check.Init, token.DEFINE, 2, 1)
	route, _ := check.Body.List[0].(*ast.IfStmt)
	if a == nil || b == nil || a == b || read == nil || route == nil || route.Else == nil ||
		route.Body == nil || len(route.Body.List) != 1 {
		return nil
	}
	raw := ordinaryKeysDefined(p.Info, read.Lhs[0])
	ok := ordinaryKeysDefined(p.Info, read.Lhs[1])
	parseText, sel, method := ordinaryNormalizeBoundCall(p, read.Rhs[0])
	next := nativeVMF64Assignment(route.Init, token.ASSIGN, 1, 1)
	if raw == nil || ok == nil || !nativeVMWireStackRef(p, check.Cond, ok) || parseText == nil || sel == nil ||
		method != toText || len(parseText.Args) != 0 || parseText.Ellipsis.IsValid() ||
		next == nil || !nativeVMWireStackRef(p, next.Lhs[0], raw) {
		return nil
	}
	value := nativeVMEntryDirectField(p, sel.X, keyItem)
	res := nativeParserDirectCall(p, next.Rhs[0], resolve, 2)
	guardPath, _ := ast.Unparen(route.Cond).(*ast.BinaryExpr)
	other, _ := route.Else.(*ast.BlockStmt)
	if value == nil || res == nil || !nativeVMWireStackRef(p, res.Args[0], raw) ||
		!nativeVMWireStackRef(p, res.Args[1], sig.Params().At(1)) ||
		guardPath == nil || guardPath.Op != token.NEQ || !nativeVMWireStackRef(p, guardPath.X, raw) ||
		!nativeModuleSearchString(p, guardPath.Y, "") || other == nil || len(other.List) != 1 {
		return nil
	}
	yes := nativeVMF64Assignment(route.Body.List[0], token.ASSIGN, 1, 1)
	no := nativeVMF64Assignment(other.List[0], token.ASSIGN, 1, 1)
	if yes == nil || no == nil || !nativeVMWireStackRef(p, yes.Rhs[0], raw) ||
		!nativeModuleSearchBool(p, no.Rhs[0], true) {
		return nil
	}
	ss, _ := ast.Unparen(yes.Lhs[0]).(*ast.SelectorExpr)
	ns, _ := ast.Unparen(no.Lhs[0]).(*ast.SelectorExpr)
	if ss == nil || ns == nil || nativeVMEntryDirectField(p, ss.X, keyItem) != value ||
		nativeVMEntryDirectField(p, ns.X, keyItem) != value {
		return nil
	}
	fText, _ := p.Info.Uses[ss.Sel].(*types.Var)
	fNull, _ := p.Info.Uses[ns.Sel].(*types.Var)
	if fText == nil || fNull == nil || !types.Identical(fText.Type(), types.Typ[types.String]) ||
		!types.Identical(fNull.Type(), types.Typ[types.Bool]) ||
		!nativeModuleSearchToText(p, toText, fText, fNull) {
		return nil
	}
	return &nativeModuleSearchPath{p, core, parse, resolve, toText, res, fText, fNull, yes, no}
}

func nativeModuleSearchTest(p *Package, x ast.Expr, owner *types.Var) *types.Var {
	b, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if b == nil || b.Op != token.EQL || !nativeModuleSearchString(p, b.Y, "search") {
		return nil
	}
	v := nativeVMEntryDirectField(p, b.X, owner)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) {
		return nil
	}
	return v
}

func nativeModuleSearchString(p *Package, x ast.Expr, want string) bool {
	v := p.Info.Types[ast.Unparen(x)].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == want
}

func nativeModuleSearchBool(p *Package, x ast.Expr, want bool) bool {
	v := p.Info.Types[ast.Unparen(x)].Value
	return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v) == want
}

func nativeModuleSearchToText(p *Package, f *types.Func, str, null *types.Var) bool {
	d := logicalDecl(p, f)
	sig, _ := f.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 2 || sig == nil || sig.Recv() == nil ||
		sig.Params().Len() != 0 || sig.Results().Len() != 2 {
		return false
	}
	g, _ := d.Body.List[0].(*ast.IfStmt)
	yes, _ := d.Body.List[1].(*ast.ReturnStmt)
	owner := sig.Recv()
	if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 ||
		yes == nil || len(yes.Results) != 2 || nativeVMEntryDirectField(p, yes.Results[0], owner) != str ||
		!nativeModuleSearchBool(p, yes.Results[1], true) {
		return false
	}
	no, _ := g.Body.List[0].(*ast.ReturnStmt)
	if no == nil || len(no.Results) != 2 || !nativeModuleSearchString(p, no.Results[0], "") ||
		!nativeModuleSearchBool(p, no.Results[1], false) {
		return false
	}
	var leaves []ast.Expr
	var split func(ast.Expr)
	split = func(x ast.Expr) {
		if b, _ := ast.Unparen(x).(*ast.BinaryExpr); b != nil && b.Op == token.LOR {
			split(b.X)
			split(b.Y)
		} else {
			leaves = append(leaves, x)
		}
	}
	split(g.Cond)
	if len(leaves) != 6 {
		return false
	}
	seen := map[*types.Var]bool{}
	for i, x := range leaves {
		var v *types.Var
		if i < 3 {
			b, _ := ast.Unparen(x).(*ast.BinaryExpr)
			if b == nil || b.Op != token.NEQ ||
				(i < 2 && !p.Info.Types[b.Y].IsNil()) || (i == 2 && !nativeModuleSearchString(p, b.Y, "")) {
				return false
			}
			v = nativeVMEntryDirectField(p, b.X, owner)
		} else {
			v = nativeVMEntryDirectField(p, x, owner)
			if v == nil || !types.Identical(v.Type(), types.Typ[types.Bool]) || i == 3 && v != null {
				return false
			}
		}
		if v == nil || v == str || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

type nativeModuleSearchPathReady struct {
	source *nativeModuleSearchPath
	c      *Compiler
	init   *closedPackageInitPlan
}

func (q *nativeModuleSearchPath) finish(c *Compiler, init *closedPackageInitPlan,
	ownsResolve func(*Package, *ast.CallExpr, *types.Func) bool,
) *nativeModuleSearchPathReady {
	if q == nil || c == nil || init == nil || q.core.parser.c != c || q.core.parser.init != init ||
		ownsResolve == nil || !ownsResolve(q.p, q.call, q.resolve) {
		return nil
	}
	return &nativeModuleSearchPathReady{q, c, init}
}

func (q *nativeModuleSearchPathReady) stmt(e Emitter, stmt *ast.AssignStmt) string {
	if q == nil || e.c != q.c || e.p != q.source.p || e.c.closedPackageInit != q.init ||
		!q.source.core.active(e.c) || e.test || e.genericName != "" || stmt == nil {
		return ""
	}
	var dest *types.Var
	switch stmt {
	case q.source.yes:
		dest = q.source.str
	case q.source.no:
		dest = q.source.null
	default:
		return ""
	}
	at := ast.Unparen(stmt.Lhs[0]).(*ast.SelectorExpr)
	if e.ptrElem(e.p.Info.TypeOf(at.X)) == nil {
		return ""
	}
	// Start after the actual original ResolvePath returns; don't
	// retain the metadata's pointer/borrow across a provider call.
	node := e.eval(at.X, e.p.Info.TypeOf(at.X))
	value := e.eval(stmt.Rhs[0], dest.Type())
	e.c.usesPtr = true
	return "{ let _g_val = " + node + "; let _g_new = " + value +
		"; _g_val.with_mut(|v| v." + name(dest.Name()) + " = _g_new); }\n"
}
