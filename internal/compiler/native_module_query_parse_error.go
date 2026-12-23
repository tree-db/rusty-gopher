package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type nativeModuleQueryParseBirth struct {
	method *types.Func
	parse  *ast.CallExpr
	path   *types.Var
	raw    *types.Var
	cause  *types.Var
	record *ast.UnaryExpr
}

type nativeModuleQueryParseError struct {
	p      *Package
	core   *nativeCoreParserErrorReady
	named  *types.Named
	fields [3]*types.Var
	view   *types.Func
	method *types.Func
	births [2]nativeModuleQueryParseBirth
}

// The core ModuleLoader has its own QueryParseError wrapper, not the
// CLI diagnostic record and not a numbered JSON/module error. Preserve
// the actual original filename/captured bytes and same raw ParseError.
func prepareNativeModuleQueryParseError(core *nativeCoreParserErrorReady, named *types.Named,
	parseModule, initModules, load, view, method, dir *types.Func) *nativeModuleQueryParseError {
	if core == nil || core.source == nil || named == nil || parseModule == nil || initModules == nil ||
		load == nil || initModules == load || view == nil || method == nil || dir == nil {
		return nil
	}
	p := core.source.parser.p
	if p == nil || p.Info == nil || named.Obj().Pkg() != p.Type || named.Obj().Exported() ||
		dir.Pkg() == nil || dir.Pkg().Path() != "path/filepath" || dir.Pkg().Scope().Lookup("Dir") != dir {
		return nil
	}
	for _, f := range []*types.Func{parseModule, initModules, load, view, method} {
		if f.Pkg() != p.Type || logicalDecl(p, f) == nil {
			return nil
		}
	}
	record, _ := named.Underlying().(*types.Struct)
	if record == nil || record.NumFields() != 3 || named.TypeArgs().Len() != 0 {
		return nil
	}
	q := &nativeModuleQueryParseError{p: p, core: core, named: named, method: method, view: view}
	for i, t := range []types.Type{types.Typ[types.String], types.Typ[types.String], types.Universe.Lookup("error").Type()} {
		f := record.Field(i)
		if f.Embedded() || f.Exported() || !types.Identical(f.Type(), t) {
			return nil
		}
		q.fields[i] = f
	}
	ptr := types.NewPointer(named)
	ms := types.NewMethodSet(ptr)
	a, b := ms.Lookup(nil, "QueryParseError"), ms.Lookup(nil, "Error")
	if ms.Len() != 2 || a == nil || b == nil || a.Obj() != view || b.Obj() != method ||
		len(a.Index()) != 1 || len(b.Index()) != 1 ||
		!types.Implements(ptr, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil
	}
	d := logicalDecl(p, view)
	sig, _ := view.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.Params().Len() != 0 || sig.Results().Len() != 3 ||
		d.Body == nil || len(d.Body.List) != 1 {
		return nil
	}
	r, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 3 {
		return nil
	}
	for i, v := range r.Results {
		if nativeVMEntryDirectField(p, v, sig.Recv()) != q.fields[i] {
			return nil
		}
	}
	if !q.passOriginalParseFailure(parseModule) {
		return nil
	}
	for i, f := range []*types.Func{initModules, load} {
		x := q.birth(f, parseModule, dir)
		if x.record == nil {
			return nil
		}
		q.births[i] = x
	}
	if !q.noOtherBirth() {
		return nil
	}
	return q
}

func (q *nativeModuleQueryParseError) passOriginalParseFailure(f *types.Func) bool {
	p := q.p
	d := logicalDecl(p, f)
	sig, _ := f.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) < 3 || sig == nil || sig.Recv() != nil ||
		sig.Params().Len() != 2 || sig.Results().Len() != 2 || !goError(sig.Results().At(1).Type()) {
		return false
	}
	bind := nativeVMF64Assignment(d.Body.List[0], token.DEFINE, 2, 1)
	g, _ := d.Body.List[1].(*ast.IfStmt)
	if bind == nil || g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
		return false
	}
	call, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	obj := ordinaryKeysDefined(p.Info, bind.Lhs[1])
	ret, _ := g.Body.List[0].(*ast.ReturnStmt)
	guard, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if call == nil || !q.core.ownsParseFailure(p, call, q.core.source.parser.parseRoot) ||
		!nativeVMWireStackRef(p, call.Args[0], sig.Params().At(0)) ||
		obj == nil || !goError(obj.Type()) || ret == nil || len(ret.Results) != 2 || guard == nil ||
		guard.Op != token.NEQ || !nativeVMWireStackRef(p, guard.X, obj) || !p.Info.Types[guard.Y].IsNil() ||
		!p.Info.Types[ret.Results[0]].IsNil() || !nativeVMWireStackRef(p, ret.Results[1], obj) {
		return false
	}
	success, _ := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
	returns := 0
	for n := range ast.Preorder(d.Body) {
		if rr, _ := n.(*ast.ReturnStmt); rr != nil {
			if rr != ret && rr != success {
				return false
			}
			returns++
		}
	}
	return returns == 2 && success != nil && len(success.Results) == 2 && p.Info.Types[success.Results[1]].IsNil()
}

func (q *nativeModuleQueryParseError) birth(f, parse, dir *types.Func) nativeModuleQueryParseBirth {
	p := q.p
	d := logicalDecl(p, f)
	if d == nil || d.Body == nil {
		return nativeModuleQueryParseBirth{}
	}
	par := parentNodes(d.Body)
	var out nativeModuleQueryParseBirth
	for n := range ast.Preorder(d.Body) {
		a, _ := n.(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
			continue
		}
		call := nativeParserDirectCall(p, a.Rhs[0], parse, 2)
		if call == nil {
			continue
		}
		if out.record != nil {
			return nativeModuleQueryParseBirth{}
		}
		raw := nativeModuleQueryBytes(p, call.Args[0])
		dPath, _ := ast.Unparen(call.Args[1]).(*ast.CallExpr)
		if raw == nil || dPath == nil || len(dPath.Args) != 1 || !nativeCLIArgumentImportedCall(p, dPath, dir) {
			return nativeModuleQueryParseBirth{}
		}
		path := ordinaryIteratorVariable(p.Info, dPath.Args[0])
		status := ordinaryIteratorVariable(p.Info, a.Lhs[1])
		block, _ := closedCallableParent(par, a).(*ast.BlockStmt)
		if path == nil || status == nil || block == nil || !goError(status.Type()) {
			return nativeModuleQueryParseBirth{}
		}
		var g *ast.IfStmt
		for i, stmt := range block.List {
			if stmt == a && i+1 < len(block.List) {
				g, _ = block.List[i+1].(*ast.IfStmt)
				break
			}
		}
		if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
			return nativeModuleQueryParseBirth{}
		}
		t, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
		ret, _ := g.Body.List[0].(*ast.ReturnStmt)
		if t == nil || t.Op != token.NEQ || !nativeVMWireStackRef(p, t.X, status) || !p.Info.Types[t.Y].IsNil() ||
			ret == nil || len(ret.Results) != 2 || !p.Info.Types[ret.Results[0]].IsNil() {
			return nativeModuleQueryParseBirth{}
		}
		addr, _ := ast.Unparen(ret.Results[1]).(*ast.UnaryExpr)
		if addr == nil || addr.Op != token.AND || !types.Identical(p.Info.TypeOf(addr), types.NewPointer(q.named)) {
			return nativeModuleQueryParseBirth{}
		}
		lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
		if lit == nil || len(lit.Elts) != 3 || !nativeVMWireStackRef(p, lit.Elts[0], path) ||
			nativeModuleQueryBytes(p, lit.Elts[1]) != raw || !nativeVMWireStackRef(p, lit.Elts[2], status) {
			return nativeModuleQueryParseBirth{}
		}
		out = nativeModuleQueryParseBirth{f, call, path, raw, status, addr}
	}
	return out
}

func nativeModuleQueryBytes(p *Package, x ast.Expr) *types.Var {
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c == nil || len(c.Args) != 1 || c.Ellipsis.IsValid() || !p.Info.Types[c.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(c), types.Typ[types.String]) {
		return nil
	}
	v := ordinaryIteratorVariable(p.Info, c.Args[0])
	if v == nil || !types.Identical(v.Type(), types.NewSlice(types.Universe.Lookup("byte").Type())) {
		return nil
	}
	return v
}

func (q *nativeModuleQueryParseError) noOtherBirth() bool {
	p := q.p
	known := map[*ast.Ident]bool{}
	for _, b := range q.births {
		lit := ast.Unparen(b.record.X).(*ast.CompositeLit)
		id, _ := ast.Unparen(lit.Type).(*ast.Ident)
		if id == nil || p.Info.Uses[id] != q.named.Obj() || known[id] {
			return false
		}
		known[id] = true
	}
	for _, f := range []*types.Func{q.view, q.method} {
		d := logicalDecl(p, f)
		if d == nil || d.Recv == nil || len(d.Recv.List) != 1 {
			return false
		}
		id := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, q.named)
		if id == nil || known[id] {
			return false
		}
		known[id] = true
	}
	for id, o := range p.Info.Uses {
		if o == q.named.Obj() && !known[id] {
			return false
		}
	}
	return true
}

type nativeModuleQueryParseErrorReady struct {
	source *nativeModuleQueryParseError
	c      *Compiler
	init   *closedPackageInitPlan
}

func (q *nativeModuleQueryParseError) finish(c *Compiler, init *closedPackageInitPlan,
	ownsFileParse func(*Package, *types.Func, *ast.CallExpr, *types.Var, *types.Var, *types.Var, *ast.UnaryExpr) bool,
	ownsDisplay func(*Package, *types.Func, *types.Named) bool,
) *nativeModuleQueryParseErrorReady {
	if q == nil || c == nil || init == nil || q.core.parser.c != c || q.core.parser.init != init ||
		ownsFileParse == nil || ownsDisplay == nil || !ownsDisplay(q.p, q.method, q.named) {
		return nil
	}
	for _, x := range q.births {
		if !ownsFileParse(q.p, x.method, x.parse, x.path, x.raw, x.cause, x.record) {
			return nil
		}
	}
	return &nativeModuleQueryParseErrorReady{q, c, init}
}

const nativeModuleQueryParseErrorConstructor = "crate::go_error::new_module_query_parse"
const nativeModuleQueryParseErrorVariant = "ModuleQueryParseRecord"

func (q *nativeModuleQueryParseErrorReady) active(c *Compiler) bool {
	return q != nil && c == q.c && c.closedPackageInit == q.init && q.source.core.active(c)
}

func (q *nativeModuleQueryParseErrorReady) expr(e Emitter, x ast.Expr, want types.Type) string {
	if !q.active(e.c) || e.p != q.source.p || e.test || e.genericName != "" || !goError(want) {
		return ""
	}
	for _, a := range q.source.births {
		if ast.Unparen(x) == a.record {
			lit := ast.Unparen(a.record.X).(*ast.CompositeLit)
			var argv []string
			for i, x := range lit.Elts {
				argv = append(argv, e.eval(x, q.source.fields[i].Type()))
			}
			return nativeModuleQueryParseErrorConstructor + "(" + strings.Join(argv, ", ") + ")"
		}
	}
	return ""
}

func (q *nativeModuleQueryParseErrorReady) rustConstructor(c *Compiler) string {
	s := q.source
	e := Emitter{c: c, p: s.p}
	goType := e.object(s.named.Obj(), s.named.Obj().Name())
	var b strings.Builder
	b.WriteString("\npub(crate) fn new_module_query_parse(f: Str, contents: Str, cause: GoError) -> GoError {\n")
	b.WriteString("    Some(Value::" + nativeModuleQueryParseErrorVariant + "(crate::go_ptr::Ptr::new(" + goType + " {")
	for i, v := range []string{"f", "contents", "cause"} {
		b.WriteString(" " + name(s.fields[i].Name()) + ": " + v + ",")
	}
	b.WriteString(" })))\n}\n")
	return b.String()
}
