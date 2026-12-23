package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type nativeCLIQueryParseError struct {
	p       *Package
	core    *nativeCoreParserErrorReady
	module  *nativeModuleQueryParseErrorReady
	fromMod nativeCLIQueryModuleReroute
	named   *types.Named
	fields  [3]*types.Var
	parse   *ast.CallExpr
	birth   *ast.UnaryExpr
	method  *types.Func
	status  *types.Func
	state   *types.Var
	cause   *ast.SelectorExpr
	as      *ast.CallExpr
	target  *ast.UnaryExpr
	decl    *ast.DeclStmt
}

// Only the real CLI query wrapper constructed from the exact immediately
// checked GoJQ Parse result gets this plan. JSON reader errors, ordinary
// FromJSON Error values and wrapped/mixed errors cannot inherit it.
func prepareNativeCLIQueryParseError(p *Package, core *nativeCoreParserErrorReady,
	run, method, status, compileFn *types.Func, named *types.Named, parse, compile *ast.CallExpr,
	module *nativeModuleQueryParseErrorReady) *nativeCLIQueryParseError {
	if p == nil || p.Info == nil || p.Type == nil || core == nil || core.source == nil ||
		run == nil || method == nil || status == nil || named == nil || parse == nil || compileFn == nil ||
		compile == nil || module == nil || module.source == nil || module.source.core != core ||
		compileFn.Pkg() != core.source.parser.p.Type || !nativeCLIArgumentImportedCall(p, compile, compileFn) ||
		run.Pkg() != p.Type || method.Pkg() != p.Type || status.Pkg() != p.Type ||
		named.Obj().Pkg() != p.Type || named.Obj().Exported() ||
		!core.ownsParseFailure(p, parse, core.source.parser.parseRoot) {
		return nil
	}
	st, _ := named.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 3 || named.TypeArgs().Len() != 0 {
		return nil
	}
	q := &nativeCLIQueryParseError{p: p, core: core, module: module, named: named, parse: parse, method: method, status: status}
	for i, t := range []types.Type{types.Typ[types.String], types.Typ[types.String], types.Universe.Lookup("error").Type()} {
		f := st.Field(i)
		if f.Embedded() || f.Exported() || !types.Identical(f.Type(), t) {
			return nil
		}
		q.fields[i] = f
	}
	ptr := types.NewPointer(named)
	ms := types.NewMethodSet(ptr)
	m, x := ms.Lookup(nil, "Error"), ms.Lookup(nil, "ExitCode")
	if ms.Len() != 2 || m == nil || x == nil || m.Obj() != method || x.Obj() != status ||
		len(m.Index()) != 1 || len(x.Index()) != 1 ||
		!types.Implements(ptr, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil
	}
	if !q.originalBirth(run) || !q.originalModuleBirth(run, compile) || !q.originalAs() || !q.noOtherNominalSource() {
		return nil
	}
	return q
}

func (q *nativeCLIQueryParseError) originalBirth(run *types.Func) bool {
	p := q.p
	d := logicalDecl(p, run)
	if d == nil || d.Body == nil {
		return false
	}
	for i, stmt := range d.Body.List {
		a := nativeVMF64Assignment(stmt, token.DEFINE, 2, 1)
		if a == nil || ast.Unparen(a.Rhs[0]) != q.parse {
			continue
		}
		if i+1 >= len(d.Body.List) || q.birth != nil {
			return false
		}
		ok := nativeCLIReusedNamedError(p, run, a.Lhs[1])
		guard, _ := d.Body.List[i+1].(*ast.IfStmt)
		if ok == nil || !goError(ok.Type()) || guard == nil || guard.Init != nil || guard.Else != nil ||
			guard.Body == nil || len(guard.Body.List) != 1 {
			return false
		}
		test, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
		ret := nativeVMWireStackReturn(guard.Body.List[0])
		addr, _ := ast.Unparen(ret).(*ast.UnaryExpr)
		if test == nil || test.Op != token.NEQ || !nativeVMWireStackRef(p, test.X, ok) ||
			!p.Info.Types[test.Y].IsNil() || addr == nil || addr.Op != token.AND ||
			!types.Identical(p.Info.TypeOf(addr), types.NewPointer(q.named)) {
			return false
		}
		lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
		arg := ordinaryIteratorVariable(p.Info, q.parse.Args[0])
		if lit == nil || len(lit.Elts) != 3 || arg == nil || !nativeVMWireStackRef(p, lit.Elts[1], arg) ||
			!nativeVMWireStackRef(p, lit.Elts[2], ok) ||
			!types.Identical(p.Info.TypeOf(lit.Elts[0]), types.Typ[types.String]) {
			return false
		}
		q.birth = addr
	}
	return q.birth != nil
}

func (q *nativeCLIQueryParseError) originalAs() bool {
	p := q.p
	d := logicalDecl(p, q.method)
	sig, _ := q.method.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 6 || sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), types.NewPointer(q.named)) {
		return false
	}
	decl, state := nativeCLIQueryParseZero(p, d.Body.List[1])
	_, offset := nativeCLIQueryParseZero(p, d.Body.List[0])
	g, _ := d.Body.List[2].(*ast.IfStmt)
	if decl == nil || state == nil || offset == nil || !types.Identical(offset.Type(), types.Typ[types.Int]) ||
		!types.Identical(state.Type(), types.NewPointer(q.core.source.named)) || g == nil || g.Init != nil ||
		g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
		return false
	}
	as, _ := ast.Unparen(g.Cond).(*ast.CallExpr)
	if as == nil || as.Ellipsis.IsValid() || len(as.Args) != 2 {
		return false
	}
	sel, _ := ast.Unparen(as.Fun).(*ast.SelectorExpr)
	addr, _ := ast.Unparen(as.Args[1]).(*ast.UnaryExpr)
	cause, _ := ast.Unparen(as.Args[0]).(*ast.SelectorExpr)
	if sel == nil || addr == nil || addr.Op != token.AND || !nativeVMWireStackRef(p, addr.X, state) ||
		cause == nil || nativeVMEntryDirectField(p, cause, sig.Recv()) != q.fields[2] {
		return false
	}
	pkgID, _ := ast.Unparen(sel.X).(*ast.Ident)
	pkg, _ := p.Info.Uses[pkgID].(*types.PkgName)
	if pkg == nil || pkg.Imported().Path() != "errors" || p.Info.Selections[sel] != nil {
		return false
	}
	stock, _ := pkg.Imported().Scope().Lookup("As").(*types.Func)
	if stock == nil || p.Info.Uses[sel.Sel] != stock {
		return false
	}
	ss, _ := stock.Type().(*types.Signature)
	if ss == nil || ss.Recv() != nil || ss.Variadic() || ss.Params().Len() != 2 ||
		!goError(ss.Params().At(0).Type()) || !exactRecursiveEmptyInterface(ss.Params().At(1).Type()) ||
		ss.Results().Len() != 1 || !types.Identical(ss.Results().At(0).Type(), types.Typ[types.Bool]) {
		return false
	}
	set := nativeVMF64Assignment(g.Body.List[0], token.ASSIGN, 1, 1)
	if set == nil || !nativeVMWireStackRef(p, set.Lhs[0], offset) {
		return false
	}
	sum, _ := ast.Unparen(set.Rhs[0]).(*ast.BinaryExpr)
	if sum == nil || sum.Op != token.ADD || !nativeVMEntryInt(p, sum.Y, 1) {
		return false
	}
	sub, _ := ast.Unparen(sum.X).(*ast.BinaryExpr)
	if sub == nil || sub.Op != token.SUB ||
		nativeVMEntryDirectField(p, sub.X, state) != q.core.source.field[0] {
		return false
	}
	length := nativeCLIArgBuiltin(p, sub.Y, "len", 1)
	if length == nil || nativeVMEntryDirectField(p, length.Args[0], state) != q.core.source.field[1] ||
		!nativeParserFormalUses(p, d.Body, state, addr.X,
			ast.Unparen(sub.X).(*ast.SelectorExpr).X, ast.Unparen(length.Args[0]).(*ast.SelectorExpr).X) {
		return false
	}
	q.state, q.cause, q.as, q.target, q.decl = state, cause, as, addr, decl
	return true
}

func nativeCLIQueryParseZero(p *Package, node ast.Stmt) (*ast.DeclStmt, *types.Var) {
	d, _ := node.(*ast.DeclStmt)
	if d == nil {
		return nil, nil
	}
	g, _ := d.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil, nil
	}
	s, _ := g.Specs[0].(*ast.ValueSpec)
	if s == nil || len(s.Names) != 1 || len(s.Values) != 0 {
		return nil, nil
	}
	v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
	return d, v
}

func (q *nativeCLIQueryParseError) noOtherNominalSource() bool {
	p := q.p
	m := logicalDecl(p, q.method)
	x := logicalDecl(p, q.status)
	if m == nil || x == nil || m.Recv == nil || x.Recv == nil || len(m.Recv.List) != 1 || len(x.Recv.List) != 1 {
		return false
	}
	method := nativeVMBreakPointerSyntax(p, m.Recv.List[0].Type, q.named)
	code := nativeVMBreakPointerSyntax(p, x.Recv.List[0].Type, q.named)
	lit, _ := ast.Unparen(q.birth.X).(*ast.CompositeLit)
	if method == nil || code == nil || lit == nil || lit.Type == nil {
		return false
	}
	born, _ := ast.Unparen(lit.Type).(*ast.Ident)
	if born == nil || p.Info.Uses[born] != q.named.Obj() {
		return false
	}
	other, _ := ast.Unparen(q.fromMod.birth.X).(*ast.CompositeLit)
	if other == nil || other.Type == nil {
		return false
	}
	bornModule, _ := ast.Unparen(other.Type).(*ast.Ident)
	if bornModule == nil || bornModule == born || p.Info.Uses[bornModule] != q.named.Obj() {
		return false
	}
	for _, f := range p.Files {
		par := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil {
				continue
			}
			switch p.Info.Uses[id] {
			case q.named.Obj():
				if id != method && id != code && id != born && id != bornModule {
					return false
				}
			case q.fields[2]:
				s, _ := closedCallableParent(par, id).(*ast.SelectorExpr)
				if s == nil || s.Sel != id || ordinaryIteratorEnclosingDecl(par, s) != m {
					return false
				}
				outer, _ := closedCallableParent(par, s).(*ast.CallExpr)
				if outer == nil {
					return false
				}
				// Original direct errors.As and the two fixed formatter
				// argument positions. No post-birth cause assignments.
				if s == q.cause && outer == q.as {
					continue
				}
				fun, _ := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
				if fun == nil {
					return false
				}
				pkgID, _ := ast.Unparen(fun.X).(*ast.Ident)
				pkg, _ := p.Info.Uses[pkgID].(*types.PkgName)
				if pkg == nil || pkg.Imported().Path() != "fmt" || p.Info.Selections[fun] != nil ||
					p.Info.Uses[fun.Sel] != pkg.Imported().Scope().Lookup("Sprintf") ||
					len(outer.Args) == 0 || ast.Unparen(outer.Args[len(outer.Args)-1]) != s {
					return false
				}
			}
		}
	}
	return true
}

type nativeCLIQueryParseErrorReady struct {
	source *nativeCLIQueryParseError
	c      *Compiler
	init   *closedPackageInitPlan
}

func (q *nativeCLIQueryParseError) finish(c *Compiler, init *closedPackageInitPlan,
	formatter func(*Package, *types.Func, *types.Named, *ast.CallExpr) bool) *nativeCLIQueryParseErrorReady {
	if q == nil || c == nil || init == nil || formatter == nil || q.core == nil ||
		q.core.parser.c != c || q.core.parser.init != init || q.module == nil || q.module.c != c || q.module.init != init ||
		!formatter(q.p, q.method, q.named, q.as) {
		return nil
	}
	return &nativeCLIQueryParseErrorReady{q, c, init}
}

const nativeCLIQueryParseErrorConstructor = "crate::go_error::new_cli_query_parse"
const nativeCLIQueryParseErrorVariant = "CliQueryParseRecord"

func (q *nativeCLIQueryParseErrorReady) active(c *Compiler) bool {
	return q != nil && c == q.c && c.closedPackageInit == q.init && q.source.core.active(c) && q.source.module.active(c)
}

func (q *nativeCLIQueryParseErrorReady) consumesAddress(e Emitter, addr *ast.UnaryExpr) bool {
	return q.active(e.c) && e.p == q.source.p && !e.test && e.genericName == "" &&
		addr != nil && addr == q.source.target
}

func (q *nativeCLIQueryParseErrorReady) expr(e Emitter, expr ast.Expr, want types.Type) string {
	if !q.active(e.c) || e.p != q.source.p || e.test || e.genericName != "" {
		return ""
	}
	s := q.source
	switch ast.Unparen(expr) {
	case s.birth, s.fromMod.birth:
		if !goError(want) {
			return ""
		}
		addr := ast.Unparen(expr).(*ast.UnaryExpr)
		lit := ast.Unparen(addr.X).(*ast.CompositeLit)
		var argv []string
		for i, v := range lit.Elts {
			argv = append(argv, e.eval(v, s.fields[i].Type()))
		}
		return nativeCLIQueryParseErrorConstructor + "(" + strings.Join(argv, ", ") + ")"
	case s.as:
		if e.slots[s.state] {
			return ""
		}
		err := e.eval(s.cause, s.fields[2].Type())
		// Same concrete Ptr. A failed assertion leaves the original
		// target untouched. No generic wrapper traversal is inferred.
		return "match " + err + " { Some(crate::go_error::Value::" + nativeCoreParserErrorVariant +
			"(_g_error)) => { " + e.object(s.state, s.state.Name()) + " = _g_error; true }, _ => false }"
	}
	return ""
}

func (q *nativeCLIQueryParseErrorReady) rustConstructor(c *Compiler) string {
	s := q.source
	e := Emitter{c: c, p: s.p}
	goType := e.object(s.named.Obj(), s.named.Obj().Name())
	var b strings.Builder
	b.WriteString("\npub(crate) fn new_cli_query_parse(f: Str, contents: Str, cause: GoError) -> GoError {\n")
	b.WriteString("    Some(Value::" + nativeCLIQueryParseErrorVariant + "(crate::go_ptr::Ptr::new(" + goType + " {")
	for i, v := range []string{"f", "contents", "cause"} {
		b.WriteString(" " + name(s.fields[i].Name()) + ": " + v + ",")
	}
	b.WriteString(" })))\n}\n")
	return b.String()
}

// This second actual constructor takes the original loader interface
// tuple at runInternal's Compile-error branch, not a direct Parse call.
type nativeCLIQueryModuleReroute struct {
	guard  *ast.IfStmt
	assert *ast.TypeAssertExpr
	view   *ast.CallExpr
	tuple  [3]*types.Var
	birth  *ast.UnaryExpr
	ret    *ast.ReturnStmt
}

func (q *nativeCLIQueryParseError) originalModuleBirth(run *types.Func, compile *ast.CallExpr) bool {
	p := q.p
	d := logicalDecl(p, run)
	if d == nil || d.Body == nil {
		return false
	}
	for i, n := range d.Body.List {
		a := nativeVMF64Assignment(n, token.DEFINE, 2, 1)
		if a == nil || ast.Unparen(a.Rhs[0]) != compile {
			continue
		}
		if q.fromMod.guard != nil || i+1 >= len(d.Body.List) {
			return false
		}
		out := nativeCLIReusedNamedError(p, run, a.Lhs[1])
		g, _ := d.Body.List[i+1].(*ast.IfStmt)
		if out == nil || !goError(out.Type()) || g == nil || g.Init != nil || g.Else != nil ||
			g.Body == nil || len(g.Body.List) < 2 {
			return false
		}
		ok, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
		h, _ := g.Body.List[0].(*ast.IfStmt)
		if ok == nil || ok.Op != token.NEQ || !nativeVMWireStackRef(p, ok.X, out) || !p.Info.Types[ok.Y].IsNil() ||
			h == nil || h.Else != nil || h.Body == nil || len(h.Body.List) != 2 {
			return false
		}
		init := nativeVMF64Assignment(h.Init, token.DEFINE, 2, 1)
		take := nativeVMF64Assignment(h.Body.List[0], token.DEFINE, 3, 1)
		ret, _ := h.Body.List[1].(*ast.ReturnStmt)
		if init == nil || take == nil || ret == nil || len(ret.Results) != 1 {
			return false
		}
		cast, _ := ast.Unparen(init.Rhs[0]).(*ast.TypeAssertExpr)
		pick := ordinaryKeysDefined(p.Info, init.Lhs[0])
		has := ordinaryKeysDefined(p.Info, init.Lhs[1])
		if cast == nil || cast.Type == nil || pick == nil || has == nil ||
			!nativeVMWireStackRef(p, cast.X, out) || !nativeVMWireStackRef(p, h.Cond, has) {
			return false
		}
		ifaceType := p.Info.TypeOf(cast.Type)
		if ifaceType == nil {
			return false
		}
		it, _ := ifaceType.Underlying().(*types.Interface)
		if it == nil || !it.IsMethodSet() || it.NumMethods() != 1 || it.NumEmbeddeds() != 0 ||
			it.Method(0).Name() != q.module.source.view.Name() ||
			!types.Identical(it.Method(0).Type(), q.module.source.view.Type()) {
			return false
		}
		call, _ := ast.Unparen(take.Rhs[0]).(*ast.CallExpr)
		if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
			return false
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil || !nativeVMWireStackRef(p, sel.X, pick) {
			return false
		}
		key := p.Info.Selections[sel]
		if key == nil || key.Kind() != types.MethodVal || key.Obj() != it.Method(0) {
			return false
		}
		addr, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
		if addr == nil || addr.Op != token.AND || !types.Identical(p.Info.TypeOf(addr), types.NewPointer(q.named)) {
			return false
		}
		rec, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
		if rec == nil || len(rec.Elts) != 3 {
			return false
		}
		var values [3]*types.Var
		for j := range values {
			values[j] = ordinaryIteratorVariable(p.Info, take.Lhs[j])
			if values[j] == nil || !types.Identical(values[j].Type(), q.fields[j].Type()) ||
				!nativeVMWireStackRef(p, rec.Elts[j], values[j]) {
				return false
			}
		}
		q.fromMod = nativeCLIQueryModuleReroute{h, cast, call, values, addr, ret}
	}
	return q.fromMod.guard != nil
}

func (q *nativeCLIQueryParseErrorReady) stmt(e Emitter, n ast.Stmt, ret types.Type) string {
	if !q.active(e.c) || e.p != q.source.p || e.test || e.genericName != "" || n != q.source.fromMod.guard {
		return ""
	}
	s := q.source
	v := s.fromMod.tuple
	fields := s.module.source.fields
	for _, x := range v {
		if e.slots[x] {
			return ""
		}
	}
	raw := e.eval(s.fromMod.assert.X, types.Universe.Lookup("error").Type())
	body := "if let Some(crate::go_error::Value::" + nativeModuleQueryParseErrorVariant +
		"(_g_mod)) = " + raw + " { let (" + e.object(v[0], v[0].Name()) + ", " +
		e.object(v[1], v[1].Name()) + ", " + e.object(v[2], v[2].Name()) +
		") = _g_mod.with(|p| (p." + name(fields[0].Name()) + ".clone(), p." +
		name(fields[1].Name()) + ".clone(), p." + name(fields[2].Name()) + ".clone())); "
	// Use the normal original return emitter. This branch occurs after
	// the named-result ExitStatus defer has been registered.
	return body + e.stmt(s.fromMod.ret, ret) + " }\n"
}
