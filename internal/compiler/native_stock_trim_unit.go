package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The authentic selected trim root dynamically selects a real function
// item from a checked finite switch. Keep its local nil-initialized
// callable, the original selection and both original report edges.
type nativeStockTrimUnit struct {
	original *nativeStockStringsOriginal
	provider *nativeStockStringTrim
	table    *types.Var
	tableLit *ast.CompositeLit
	rangeUse *ast.RangeStmt
	decl     *ast.DeclStmt
	local    *types.Var
	assign   map[*ast.AssignStmt]*types.Func
	call     *ast.CallExpr
	reports  map[*ast.CallExpr]*types.Func
}

func (c *Compiler) prepareNativeStockTrimUnit(src *nativeStockStringsOriginal) (*nativeStockTrimUnit, error) {
	if c == nil || src == nil || src.pkg == nil || src.pkg.Info == nil || src.pkg.Type == nil ||
		src.pkg.ForTest != "strings" || src.root == nil || src.root.Body == nil ||
		len(src.root.Body.List) != 1 || !goTestSyntax(src.root, "T") || !testingParam(src.pkg, src.root, "T") {
		return nil, fmt.Errorf("requires one authentic external strings callable unit")
	}
	p, root := src.pkg, src.root
	provider := c.prepareNativeStockStringTrim(src.stock)
	if provider == nil {
		return nil, externalMathError(root, "unproved canonical native stock trim provider")
	}
	fn, _ := p.Info.Defs[root.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil, externalMathError(root, "unproved selected external strings test object")
	}
	handle := fn.Type().(*types.Signature).Params().At(0)
	rng, _ := root.Body.List[0].(*ast.RangeStmt)
	if rng == nil || rng.Tok != token.DEFINE || rng.Value == nil || rng.Body == nil || len(rng.Body.List) != 5 {
		return nil, externalMathError(root, "unproved original stock trim table iteration")
	}
	key := nativeOriginalStringsIdent(rng.Key)
	iter := nativeOriginalStringsIdent(rng.Value)
	tableID := nativeOriginalStringsIdent(rng.X)
	if key == nil || key.Name != "_" || iter == nil || tableID == nil {
		return nil, externalMathError(rng, "unproved original trim row or table binding")
	}
	row, _ := p.Info.Defs[iter].(*types.Var)
	table, _ := p.Info.Uses[tableID].(*types.Var)
	if row == nil || table == nil || table.Pkg() != p.Type || table.Parent() != p.Type.Scope() || table.Exported() {
		return nil, externalMathError(rng, "trim table must be a private checked package variable")
	}
	sl, _ := table.Type().(*types.Slice)
	record, _ := row.Type().(*types.Struct)
	if sl == nil || record == nil || !types.Identical(sl.Elem(), record) || record.NumFields() != 4 {
		return nil, externalMathError(rng, "trim table must contain the exact four string fields")
	}
	for i := 0; i < 4; i++ {
		f := record.Field(i)
		if f.Embedded() || f.Name() == "_" || record.Tag(i) != "" || !types.Identical(f.Type(), types.Typ[types.String]) {
			return nil, externalMathError(rng, "unproved scalar field in original trim table")
		}
	}
	field := func(x ast.Expr, i int) bool {
		s, _ := ast.Unparen(x).(*ast.SelectorExpr)
		if s == nil || !nativeReplacerFixtureReads(p, s.X, row) {
			return false
		}
		q := p.Info.Selections[s]
		return q != nil && q.Kind() == types.FieldVal && !q.Indirect() &&
			len(q.Index()) == 1 && q.Index()[0] == i && q.Obj() == record.Field(i)
	}
	body := rng.Body.List
	tag, tagExpr := nativeReplacerFixtureDefinition(p, body[0])
	if tag == nil || !field(tagExpr, 0) {
		return nil, externalMathError(body[0], "trim dispatch must read the actual row tag")
	}
	readTag := func(x ast.Expr) bool { return nativeReplacerFixtureReads(p, x, tag) }
	ds, _ := body[1].(*ast.DeclStmt)
	if ds == nil {
		return nil, externalMathError(body[1], "unproved local trim function declaration")
	}
	g, _ := ds.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil, externalMathError(ds, "unproved local trim function slot")
	}
	spec, _ := g.Specs[0].(*ast.ValueSpec)
	if spec == nil || len(spec.Names) != 1 || len(spec.Values) != 0 {
		return nil, externalMathError(ds, "trim function slot must start as its real nil value")
	}
	slot, _ := p.Info.Defs[spec.Names[0]].(*types.Var)
	if slot == nil {
		return nil, externalMathError(ds, "unbound local trim function")
	}
	sig, _ := slot.Type().(*types.Signature)
	str := types.Typ[types.String]
	if sig == nil || !exactCallSignatureTypes(sig, []types.Type{str,str}, []types.Type{str}) {
		return nil, externalMathError(ds, "unproved original trim function signature")
	}
	sel, _ := body[2].(*ast.SwitchStmt)
	if sel == nil || sel.Init != nil || sel.Body == nil || len(sel.Body.List) < 2 || len(sel.Body.List) > 6 ||
		!readTag(sel.Tag) {
		return nil, externalMathError(body[2], "unproved original trim function selection")
	}
	out := &nativeStockTrimUnit{original: src, provider: provider, table: table, rangeUse: rng, decl: ds, local: slot,
		assign: make(map[*ast.AssignStmt]*types.Func), reports: make(map[*ast.CallExpr]*types.Func)}
	accepted, functions := map[string]bool{}, map[*types.Func]bool{}
	var fallback *ast.CaseClause
	allowedSlot := map[*ast.Ident]bool{}
	allowedT := map[*ast.Ident]bool{}
	report := func(stmt ast.Stmt, verbs string, roles ...func(ast.Expr) bool) bool {
		x, _ := stmt.(*ast.ExprStmt)
		if x == nil {
			return false
		}
		n, _ := ast.Unparen(x.X).(*ast.CallExpr)
		if n == nil || len(n.Args) != len(roles)+1 || len(roles) != len(verbs) ||
			!externalMathLocalCall(p, n, nil, handle) {
			return false
		}
		m, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if m == nil || m.Sel.Name != "Errorf" || !nativeStockTrimDiagnostic(p,n,verbs) {
			return false
		}
		for i, role := range roles {
			if !role(n.Args[i+1]) {
				return false
			}
		}
		allowedT[nativeOriginalStringsIdent(m.X)] = true
		out.reports[n] = p.Info.Selections[m].Obj().(*types.Func)
		return true
	}
	for _, stmt := range sel.Body.List {
		cc, _ := stmt.(*ast.CaseClause)
		if cc == nil || len(cc.List) > 1 || len(cc.Body) != 1 {
			return nil, externalMathError(stmt, "unproved original trim switch arm")
		}
		if len(cc.List) == 0 {
			if fallback != nil || !report(cc.Body[0],"s",readTag) {
				return nil, externalMathError(cc, "must retain the original diagnostic for an undefined trim selector")
			}
			fallback = cc
			continue
		}
		k := p.Info.Types[ast.Unparen(cc.List[0])].Value
		assigned, _ := cc.Body[0].(*ast.AssignStmt)
		if k == nil || k.Kind() != constant.String || assigned == nil || assigned.Tok != token.ASSIGN ||
			len(assigned.Lhs) != 1 || len(assigned.Rhs) != 1 || !nativeReplacerFixtureReads(p,assigned.Lhs[0],slot) {
			return nil, externalMathError(cc, "unproved live stock trim function assignment")
		}
		// These fund the immutable physical original dot-import bindings;
		// a local with a matching name or signature cannot provide the item.
		item := nativeOriginalStringsIdent(assigned.Rhs[0])
		f, _ := p.Info.Uses[item].(*types.Func)
		key := constant.StringVal(k)
		if item == nil || provider.operation(c,f) == "" || !types.Identical(f.Type(), sig) || accepted[key] || functions[f] {
			return nil, externalMathError(cc, "different callable or conflicting typed trim switch arm")
		}
		allowedSlot[nativeOriginalStringsIdent(assigned.Lhs[0])] = true
		accepted[key], functions[f], out.assign[assigned] = true, true, f
	}
	if fallback == nil {
		return nil, externalMathError(sel, "missing original trim switch fallback")
	}
	actual, callExpr := nativeReplacerFixtureDefinition(p, body[3])
	call, _ := ast.Unparen(callExpr).(*ast.CallExpr)
	if actual == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		!nativeReplacerFixtureReads(p,call.Fun,slot) || !field(call.Args[0],1) || !field(call.Args[1],2) {
		return nil, externalMathError(body[3], "unproved actual trim slot consumer and live input bytes")
	}
	out.call = call
	allowedSlot[nativeOriginalStringsIdent(call.Fun)] = true
	check, _ := body[4].(*ast.IfStmt)
	if check == nil || check.Init != nil || check.Else != nil || check.Body == nil || len(check.Body.List) != 1 {
		return nil, externalMathError(body[4], "unproved original trim result check")
	}
	test, _ := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	readActual := func(x ast.Expr) bool { return nativeReplacerFixtureReads(p,x,actual) }
	if test == nil || test.Op != token.NEQ || !readActual(test.X) || !field(test.Y,3) ||
		!report(check.Body.List[0],"sqqqq",readTag,func(x ast.Expr) bool{return field(x,1)},
			func(x ast.Expr) bool{return field(x,2)},readActual,func(x ast.Expr) bool{return field(x,3)}) {
		return nil, externalMathError(check, "unproved final trim observation or Errorf")
	}
	for use, v := range p.Info.Uses {
		switch v {
		case slot:
			if !allowedSlot[use] {
				return nil, externalMathError(use, "native trim function value escapes its local owner")
			}
		case handle:
			if !allowedT[use] {
				return nil, externalMathError(use, "native trim testing handle has another live use")
			}
		case table:
			if root.Pos() <= use.Pos() && use.End() <= root.End() && use != tableID {
				return nil, externalMathError(use, "native trim table has another live use")
			}
		}
	}
	for _, i := range p.Info.InitOrder {
		if len(i.Lhs) != 1 || i.Lhs[0] != table {
			continue
		}
		l, _ := ast.Unparen(i.Rhs).(*ast.CompositeLit)
		if out.tableLit != nil || l == nil || len(l.Elts) == 0 || len(l.Elts) > 256 {
			return nil, externalMathError(i.Rhs, "trim needs a private initialized read-only literal row table")
		}
		out.tableLit = l
	}
	if out.tableLit == nil {
		return nil, externalMathError(tableID, "missing real trim row initialization")
	}
	for _, cell := range out.tableLit.Elts {
		x, _ := ast.Unparen(cell).(*ast.CompositeLit)
		if x == nil || !types.Identical(p.Info.TypeOf(x),record) || len(x.Elts) != 4 {
			return nil, externalMathError(cell, "unproved original trim row")
		}
		for j, field := range x.Elts {
			val := p.Info.Types[ast.Unparen(field)].Value
			if val == nil || val.Kind() != constant.String || j==0 && !accepted[constant.StringVal(val)] {
				return nil, externalMathError(field, "an original trim row could select an unproved operation")
			}
		}
	}
	return out,nil
}

func nativeStockTrimDiagnostic(p *Package, n *ast.CallExpr, verbs string) bool {
	tv := p.Info.Types[ast.Unparen(n.Args[0])].Value
	if tv == nil || tv.Kind() != constant.String {
		return false
	}
	f := constant.StringVal(tv)
	index := 0
	for i:=0; i<len(f); i++ {
		if f[i] != '%' {
			continue
		}
		i++
		if i==len(f) {
			return false
		}
		if f[i]=='%' {
			continue
		}
		if index==len(verbs) || f[i]!=verbs[index] || (f[i]!='s' && f[i]!='q') ||
			!types.Identical(p.Info.TypeOf(n.Args[index+1]),types.Typ[types.String]) {
			return false
		}
		index++
	}
	return index==len(verbs)
}

func (q *nativeStockTrimUnit) ownedEmitter(e Emitter) bool {
	return q != nil && q.original != nil && q.provider != nil && q.provider.compiler == e.c &&
		q.original.pkg == e.p && e.test && !e.example && e.genericName == ""
}
func (q *nativeStockTrimUnit) emitDecl(e Emitter, d *ast.DeclStmt) string {
	if !q.ownedEmitter(e) || d != q.decl {
		return ""
	}
	return "let mut " + e.object(q.local,q.local.Name()) + ": Option<fn(crate::go_string::Str, crate::go_string::Str) -> crate::go_string::Str> = None;\n"
}
func (q *nativeStockTrimUnit) emitAssign(e Emitter, a *ast.AssignStmt) string {
	if !q.ownedEmitter(e) || q.assign[a] == nil {
		return ""
	}
	f := q.provider.provedFunction(e.c,q.assign[a])
	if f == "" {
		e.reject(a, "checked native trim slot lost its stock function binding")
	}
	return e.object(q.local,q.local.Name()) + " = Some(" + f + ");\n"
}

func (q *nativeStockTrimUnit) emitCall(e Emitter, n *ast.CallExpr) string {
	if !q.ownedEmitter(e) || n != q.call {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "stock trim slot arguments mix calls with possible traps")
	str := types.Typ[types.String]
	return "{ let _g_trim_fn = " + e.object(q.local,q.local.Name()) + "; let _g_trim_src = " + e.eval(n.Args[0],str) +
		"; let _g_trim_arg = " + e.eval(n.Args[1],str) +
		"; _g_trim_fn.expect(\"Go call to nil trim function\")(_g_trim_src, _g_trim_arg) }"
}
