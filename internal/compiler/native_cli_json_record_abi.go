package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// This is one concrete producer for the existing tagged Go error ABI.
// The CLI Next record and the original compile-error cause have the
// same Go dynamic type, with no formatted-string stand-in or duplicate
// allocation on the stored iterator return.
type nativeCLIJSONRecordSource struct {
	p      *Package
	named  *types.Named
	method *types.Func
	field  [4]*types.Var
	birth  *ast.UnaryExpr
	assign *ast.AssignStmt
	ret    *ast.ReturnStmt
	saved  *ast.SelectorExpr
	wrap   *ast.UnaryExpr
}

func prepareNativeCLIJSONRecordSource(p *Package, addr *ast.UnaryExpr, named *types.Named,
	assign *ast.AssignStmt, ret *ast.ReturnStmt, method *types.Func) *nativeCLIJSONRecordSource {
	if p == nil || p.Info == nil || p.Type == nil || addr == nil || named == nil || method == nil ||
		assign == nil || ret == nil || named.Obj().Pkg() != p.Type || named.Obj().Exported() ||
		named.TypeArgs().Len() != 0 || method.Pkg() != p.Type {
		return nil
	}
	st, _ := named.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 4 {
		return nil
	}
	r := &nativeCLIJSONRecordSource{p: p, named: named, method: method, birth: addr, assign: assign, ret: ret}
	for i, t := range []types.Type{types.Typ[types.String], types.Typ[types.String],
		types.Typ[types.Int], types.Universe.Lookup("error").Type()} {
		field := st.Field(i)
		if field.Embedded() || field.Exported() || !types.Identical(field.Type(), t) {
			return nil
		}
		r.field[i] = field
	}
	ptr := types.NewPointer(named)
	ms := types.NewMethodSet(ptr)
	pick := ms.Lookup(nil, "Error")
	if ms.Len() != 1 || pick == nil || len(pick.Index()) != 1 || pick.Obj() != method ||
		!types.Implements(ptr, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil
	}
	d := logicalDecl(p, method)
	if d == nil || d.Body == nil || d.Recv == nil || len(d.Recv.List) != 1 {
		return nil
	}
	typeRef := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, named)
	birthType := r.literal(addr)
	if typeRef == nil || birthType == nil || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 ||
		len(assign.Rhs) != 1 || ast.Unparen(assign.Rhs[0]) != addr ||
		len(ret.Results) != 2 || !nativeRetainedInputBool(p, ret.Results[1], true) {
		return nil
	}
	left, _ := ast.Unparen(assign.Lhs[0]).(*ast.SelectorExpr)
	saved, _ := ast.Unparen(ret.Results[0]).(*ast.SelectorExpr)
	if left == nil || saved == nil || !goError(p.Info.TypeOf(left)) || !goError(p.Info.TypeOf(saved)) {
		return nil
	}
	host := ordinaryIteratorVariable(p.Info, left.X)
	slot := nativeVMEntryDirectField(p, left, host)
	if host == nil || slot == nil || nativeVMEntryDirectField(p, saved, host) != slot {
		return nil
	}
	r.saved = saved
	refs := map[*ast.Ident]bool{typeRef: true, birthType: true}
	paired := false
	for _, file := range p.Files {
		parents := parentNodes(file)
		if block, _ := parents[assign].(*ast.BlockStmt); block != nil && len(block.List) > 1 && parents[ret] == block {
			for i, s := range block.List[:len(block.List)-1] {
				if s == assign && block.List[i+1] == ret {
					fn := ordinaryIteratorEnclosingDecl(parents, assign)
					if fn == nil {
						return nil
					}
					next, _ := p.Info.Defs[fn.Name].(*types.Func)
					if next == nil || !ordinaryOwnedPullResult(next.Type().(*types.Signature)) ||
						next.Type().(*types.Signature).Recv() != host {
						return nil
					}
					paired = true
				}
			}
		}
		for n := range ast.Preorder(file) {
			id, _ := n.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != named.Obj() || refs[id] {
				continue
			}
			lit, _ := closedCallableParent(parents, id).(*ast.CompositeLit)
			if lit == nil || ast.Unparen(lit.Type) != id {
				return nil
			}
			a, _ := closedCallableParent(parents, lit).(*ast.UnaryExpr)
			if r.literal(a) != id || r.wrap != nil {
				return nil
			}
			outer, _ := closedCallableParent(parents, a).(*ast.CompositeLit)
			if !goError(nativeVMIndexErrorWrapField(p, outer, a)) {
				return nil
			}
			r.wrap = a
		}
	}
	if !paired || r.wrap == nil {
		return nil
	}
	return r
}

func (q *nativeCLIJSONRecordSource) literal(a *ast.UnaryExpr) *ast.Ident {
	if a == nil || a.Op != token.AND || !types.Identical(q.p.Info.TypeOf(a), types.NewPointer(q.named)) {
		return nil
	}
	lit, _ := ast.Unparen(a.X).(*ast.CompositeLit)
	if lit == nil || lit.Type == nil || len(lit.Elts) != len(q.field) {
		return nil
	}
	id, _ := ast.Unparen(lit.Type).(*ast.Ident)
	if id == nil || q.p.Info.Uses[id] != q.named.Obj() {
		return nil
	}
	for i, x := range lit.Elts {
		if _, keyed := x.(*ast.KeyValueExpr); keyed || q.p.Info.TypeOf(x) == nil ||
			!types.AssignableTo(q.p.Info.TypeOf(x), q.field[i].Type()) {
			return nil
		}
	}
	return id
}

type nativeCLIJSONRecordReady struct {
	source *nativeCLIJSONRecordSource
	live   *liveLogicalInputRuntime
	c      *Compiler
	init   *closedPackageInitPlan
}

func (q *nativeCLIJSONRecordSource) finish(c *Compiler, init *closedPackageInitPlan, live *liveLogicalInputRuntime,
	ownsObservation func(*Package, *types.Named, *types.Func, *ast.UnaryExpr) bool) *nativeCLIJSONRecordReady {
	if q == nil || c == nil || init == nil || live == nil || live.pkg != q.p ||
		!live.matchesStartup(c, init, live.files) || ownsObservation == nil ||
		!ownsObservation(q.p, q.named, q.method, q.wrap) {
		return nil
	}
	return &nativeCLIJSONRecordReady{q, live, c, init}
}

const nativeCLIJSONRecordConstructor = "crate::go_error::new_cli_json_parse_record"
const nativeCLIJSONRecordVariant = "CliJSONParseRecord"

// This is the D cursor-ordered constructor authority. It points to a
// factory returning the existing tagged GoError, not a formatted text.
func (q *nativeCLIJSONRecordReady) record(p *Package, addr *ast.UnaryExpr, named *types.Named,
	assign *ast.AssignStmt, ret *ast.ReturnStmt, method *types.Func) string {
	if q == nil || p != q.source.p || addr != q.source.birth || named != q.source.named ||
		assign != q.source.assign || ret != q.source.ret || method != q.source.method {
		return ""
	}
	return nativeCLIJSONRecordConstructor
}

func (q *nativeCLIJSONRecordReady) active(c *Compiler) bool {
	return q != nil && c == q.c && c.closedPackageInit == q.init && c.liveLogicalInput == q.live &&
		c.hasOrdinaryAnyDataRole(q.source.p) && c.usesErrorValues()
}

func (q *nativeCLIJSONRecordReady) savedResult(e Emitter, expr ast.Expr, want types.Type) string {
	if !q.active(e.c) || e.p != q.source.p || e.test || e.genericName != "" ||
		ast.Unparen(expr) != q.source.saved || !e.ordinaryAnyType(want) {
		return ""
	}
	raw := e.eval(expr, types.Universe.Lookup("error").Type())
	e.c.usesOrdinaryIteratorErrors = true
	return "match " + raw + " { Some(_g_record) => " + ordinaryAnyRustType +
		"::Error(_g_record), None => " + ordinaryAnyRustType + "::Nil }"
}

func (q *nativeCLIJSONRecordReady) wrapCause(e Emitter, expr ast.Expr, want types.Type) string {
	if !q.active(e.c) || e.p != q.source.p || e.test || e.genericName != "" ||
		ast.Unparen(expr) != q.source.wrap || !goError(want) {
		return ""
	}
	lit, _ := ast.Unparen(q.source.wrap.X).(*ast.CompositeLit)
	if lit == nil {
		return ""
	}
	var args []string
	for i, elem := range lit.Elts {
		args = append(args, e.eval(elem, q.source.field[i].Type()))
	}
	return nativeCLIJSONRecordConstructor + "(" + strings.Join(args, ", ") + ")"
}

// Build both scoped records in the one existing RecordError runtime
// registration. Calling two wrapper installers would duplicate variants,
// formatting arms and imports in the generated crate.
func (q *nativeCLIJSONRecordReady) recordRuntime(c *Compiler, base string) string {
	return emitNativeParserRecordErrors(c, base, q, nil)
}

func emitNativeParserRecordErrors(c *Compiler, base string, json *nativeCLIJSONRecordReady,
	query *nativeCoreParserErrorReady, wrappers ...*nativeCLIQueryParseErrorReady) string {
	return emitNativeParserRecordErrorsWithModuleJSON(c, base, json, query, nil, wrappers...)
}

func emitNativeParserRecordErrorsWithModuleJSON(c *Compiler, base string, json *nativeCLIJSONRecordReady,
	query *nativeCoreParserErrorReady, moduleJSON *nativeCoreModuleJSONErrorReady,
	wrappers ...*nativeCLIQueryParseErrorReady,
) string {
	return emitNativeParserRecordSet(c, base, json, query, moduleJSON, nil, wrappers...)
}

func emitNativeParserRecordSet(c *Compiler, base string, json *nativeCLIJSONRecordReady,
	query *nativeCoreParserErrorReady, moduleJSON *nativeCoreModuleJSONErrorReady,
	compile *nativeCLICompileErrorReady, wrappers ...*nativeCLIQueryParseErrorReady,
) string {
	if len(wrappers) > 1 {
		return base
	}
	var wrapper *nativeCLIQueryParseErrorReady
	if len(wrappers) == 1 {
		wrapper = wrappers[0]
	}
	if wrapper.active(c) && wrapper.source.core != query {
		c.bad(wrapper.source.birth.Pos(), "unsupported", "CLI query error requires the same core ParseError owner")
		return base
	}
	if !json.active(c) && !query.active(c) && !wrapper.active(c) && !moduleJSON.active(c) && !compile.active(c) {
		return c.withClosedRecordErrors(base)
	}
	records := make(map[*types.Named]string, len(c.recordErrorVariants)+6)
	for n, tag := range c.recordErrorVariants {
		records[n] = tag
	}
	var constructor string
	if json.active(c) {
		if records[json.source.named] != "" {
			c.bad(json.source.birth.Pos(), "unsupported", "competing CLI jsonParseError owners")
			return base
		}
		records[json.source.named] = nativeCLIJSONRecordVariant
		constructor += json.rustConstructor(c)
	}
	if query.active(c) {
		if records[query.source.named] != "" {
			c.bad(query.source.birth.Pos(), "unsupported", "competing core query ParseError owners")
			return base
		}
		records[query.source.named] = nativeCoreParserErrorVariant
		constructor += query.rustConstructor(c)
	}
	if wrapper.active(c) {
		module := wrapper.source.module
		if module == nil || !module.active(c) || records[module.source.named] != "" {
			c.bad(wrapper.source.birth.Pos(), "unsupported", "CLI query rewrap requires the same core module error owner")
			return base
		}
		records[module.source.named] = nativeModuleQueryParseErrorVariant
		constructor += module.rustConstructor(c)
		if records[wrapper.source.named] != "" {
			c.bad(wrapper.source.birth.Pos(), "unsupported", "competing CLI queryParseError owners")
			return base
		}
		records[wrapper.source.named] = nativeCLIQueryParseErrorVariant
		constructor += wrapper.rustConstructor(c)
	}
	if moduleJSON.active(c) {
		if records[moduleJSON.source.named] != "" {
			c.bad(moduleJSON.source.record.Pos(), "unsupported", "competing core module JSON error owners")
			return base
		}
		records[moduleJSON.source.named] = nativeCoreModuleJSONErrorVariant
		constructor += moduleJSON.rustConstructor(c)
	}
	if compile.active(c) {
		m := compile.source.module
		if m.input != moduleJSON || m.query != wrapper || m.json != json || records[compile.source.named] != "" {
			c.bad(compile.source.plain.Pos(), "unsupported", "CLI compileError requires the same actual module/error owners")
			return base
		}
		records[compile.source.named] = nativeCLICompileErrorVariant
		constructor += compile.rustConstructor(c)
	}
	return c.withClosedRecordErrorVariants(base, records) + constructor
}

func (q *nativeCLIJSONRecordReady) rustConstructor(c *Compiler) string {
	e := Emitter{c: c, p: q.source.p}
	goType := e.object(q.source.named.Obj(), q.source.named.Obj().Name())
	var b strings.Builder
	b.WriteString("\npub(crate) fn new_cli_json_parse_record(f: Str, contents: Str, line: i64, cause: GoError) -> GoError {\n")
	b.WriteString("    Some(Value::" + nativeCLIJSONRecordVariant + "(crate::go_ptr::Ptr::new(" + goType + " {")
	for i, v := range []string{"f", "contents", "line", "cause"} {
		b.WriteString(" " + name(q.source.field[i].Name()) + ": " + v + ",")
	}
	b.WriteString(" })))\n}\n")
	return b.String()
}
