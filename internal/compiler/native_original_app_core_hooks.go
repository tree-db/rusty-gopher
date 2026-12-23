package compiler

import (
	"go/ast"
	"go/types"
)

// One installed app's exact emission adapters. Construction never
// licenses a package or broad AST shape, and is not the coordinator's
// whole-program readiness check. Every role below was separately
// prepared from the same real parser, command and VM owners.
type nativeOriginalAppCoreParts struct {
	parser       *nativeParserInterfaceEmission
	symbols      *nativeParserSymbolEmission
	control      *nativeParserCFGReady
	parserStack  *nativeParserStackReady
	lexerToken   *nativeLexerTokenDeferReady
	parseError   *nativeCoreParserErrorReady
	cells        *nativeVMCellEmitBundle
	moduleQuery  *nativeModuleQueryParseErrorReady
	moduleSearch *nativeModuleSearchPathReady
	cliQuery     *nativeCLIQueryParseErrorReady
	cliJSON      *nativeCLIJSONRecordReady
	moduleJSON   *nativeCoreModuleJSONErrorReady
	rerouteJSON  *nativeCLIModuleJSONReroute
	compileError *nativeCLICompileErrorReady
}

type nativeOriginalAppCoreHooks struct {
	c     *Compiler
	init  *closedPackageInitPlan
	io    *preparedNativeCommandIOCommit
	core  *Package
	cli   *Package
	parts nativeOriginalAppCoreParts
}

func prepareNativeOriginalAppCoreHooks(c *Compiler, init *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit, a nativeOriginalAppCoreParts) *nativeOriginalAppCoreHooks {
	if c == nil || init == nil || io == nil || io.init != init || io.prepare == nil || io.prepare.compiler != c ||
		io.decoder == nil || io.retained == nil || io.process == nil ||
		a.parser == nil || a.parser.source == nil || a.parser.c != c || a.parser.init != init ||
		a.symbols == nil || a.symbols.parser != a.parser || a.symbols.q == nil ||
		a.control == nil || a.control.source == nil || a.control.parser != a.parser ||
		a.parserStack == nil || a.parserStack.source == nil || a.parserStack.parser != a.parser ||
		a.parserStack.symbols != a.symbols || a.parserStack.cfg != a.control ||
		a.lexerToken == nil || a.lexerToken.plan == nil || a.lexerToken.parser != a.parser ||
		a.parseError == nil || a.parseError.source == nil || a.parseError.parser != a.parser ||
		a.parseError.token != a.lexerToken {
		return nil
	}
	if a.cells == nil || a.cells.stack == nil || a.cells.stack.entry == nil || a.cells.stack.entry.owner == nil ||
		a.cells.stack.entry.owner.source == nil || a.cells.stack.entry.io != io || a.cells.stack.entry.c != c ||
		a.cells.stack.entry.init != init || a.cells.root == nil || a.cells.root.owner == nil ||
		a.cells.root.c != c || a.cells.root.init != init || a.cells.root.buffer == nil ||
		a.cells.root.owner.vars == nil || a.cells.root.owner.vars.source == nil ||
		a.cells.patch == nil || a.cells.depth == nil || a.cells.deferCode == nil ||
		a.cells.root.buffer.entry != a.cells.stack.entry.owner || a.cells.moves == nil ||
		a.cells.moves.stack != a.cells.stack || a.cells.moves.addr != a.cells.root.addr ||
		a.cells.patch.buffer != a.cells.root.buffer || a.cells.depth.source == nil ||
		a.cells.depth.source.buffer != a.cells.root.buffer || a.cells.deferCode.source == nil ||
		a.cells.deferCode.source.prefix.buffer != a.cells.root.buffer {
		return nil
	}
	core := a.parser.source.p
	if core == nil || a.cells.stack.entry.owner.source.p != core || a.cells.root.owner.p != core ||
		a.moduleQuery == nil || a.moduleQuery.source == nil || a.moduleQuery.source.p != core ||
		a.moduleQuery.source.core != a.parseError || a.moduleQuery.c != c || a.moduleQuery.init != init ||
		a.moduleSearch == nil || a.moduleSearch.source == nil || a.moduleSearch.source.p != core ||
		a.moduleSearch.source.core != a.parseError || a.moduleSearch.c != c || a.moduleSearch.init != init ||
		a.moduleJSON == nil || a.moduleJSON.source == nil || a.moduleJSON.source.p != core ||
		a.moduleJSON.c != c || a.moduleJSON.init != init {
		return nil
	}
	if a.cliQuery == nil || a.cliQuery.source == nil || a.cliQuery.source.core != a.parseError ||
		a.cliQuery.source.module != a.moduleQuery || a.cliQuery.c != c || a.cliQuery.init != init ||
		a.cliJSON == nil || a.cliJSON.source == nil || a.cliJSON.c != c || a.cliJSON.init != init ||
		a.cliJSON.live != io.decoder || a.cliJSON.source.p != a.cliQuery.source.p ||
		a.rerouteJSON == nil || a.rerouteJSON.query != a.cliQuery ||
		a.rerouteJSON.input != a.moduleJSON || a.rerouteJSON.json != a.cliJSON ||
		a.compileError == nil || a.compileError.source == nil || a.compileError.source.module != a.rerouteJSON ||
		a.compileError.c != c || a.compileError.init != init {
		return nil
	}
	cli := a.cliQuery.source.p
	if cli == nil || cli == core || a.cells.root.owner.vars.source.p != cli {
		return nil
	}
	return &nativeOriginalAppCoreHooks{c, init, io, core, cli, a}
}

func (q *nativeOriginalAppCoreHooks) installed(c *Compiler) bool {
	return q != nil && c != nil && q.c == c && c.closedPackageInit == q.init &&
		c.liveLogicalInput == q.io.decoder && q.parts.cells.stack.active(c)
}

func (q *nativeOriginalAppCoreHooks) active(e Emitter) bool {
	return q.installed(e.c) && (e.p == q.core || e.p == q.cli) &&
		e.production() && !e.test && e.genericName == ""
}

func (q *nativeOriginalAppCoreHooks) field(e Emitter, site *ast.Field) string {
	if !q.active(e) || e.p != q.core || site == nil {
		return ""
	}
	a := q.parts
	if r := a.symbols.fieldType(e, site); r != "" {
		return r
	}
	if r := a.parserStack.field(e, site); r != "" {
		return r
	}
	return a.cells.field(e, site)
}

func (q *nativeOriginalAppCoreHooks) typeDecl(e Emitter, site *ast.TypeSpec) string {
	if !q.active(e) || e.p != q.core || site == nil {
		return ""
	}
	return q.parts.parser.typeDecl(e, site)
}

func (q *nativeOriginalAppCoreHooks) valueType(e Emitter, t types.Type, site ast.Node) string {
	if !q.active(e) || e.p != q.core {
		return ""
	}
	return q.parts.parser.valueType(e, t, site)
}

func (q *nativeOriginalAppCoreHooks) expr(e Emitter, x ast.Expr, want types.Type) string {
	if !q.active(e) || x == nil {
		return ""
	}
	a := q.parts
	if e.p == q.cli {
		if s := a.cliQuery.expr(e, x, want); s != "" {
			return s
		}
		if s := a.cliJSON.savedResult(e, x, want); s != "" {
			return s
		}
		if s := a.cliJSON.wrapCause(e, x, want); s != "" {
			return s
		}
		return a.compileError.expr(e, x, want)
	}
	if s := a.parseError.birthRust(e, x, want); s != "" {
		return s
	}
	if s := a.moduleQuery.expr(e, x, want); s != "" {
		return s
	}
	if s := a.parserStack.expr(e, x); s != "" {
		return s
	}
	if s := a.parser.expr(e, x); s != "" {
		return s
	}
	if n, _ := ast.Unparen(x).(*ast.TypeAssertExpr); n != nil {
		if s := a.symbols.assert(e, n); s != "" {
			return s
		}
	}
	return a.cells.expr(e, x)
}

func (q *nativeOriginalAppCoreHooks) stmt(e Emitter, site ast.Stmt, ret types.Type) string {
	if !q.active(e) || site == nil {
		return ""
	}
	a := q.parts
	if e.p == q.cli {
		if s := a.cliQuery.stmt(e, site, ret); s != "" {
			return s
		}
		return a.rerouteJSON.stmt(e, site, ret)
	}
	if n, _ := site.(*ast.BranchStmt); n != nil {
		if s := a.control.branch(e, n); s != "" {
			return s
		}
	}
	if s := a.parserStack.stmt(e, site); s != "" {
		return s
	}
	if n, _ := site.(*ast.AssignStmt); n != nil {
		if s := a.symbols.stmt(e, n); s != "" {
			return s
		}
		if s := a.moduleSearch.stmt(e, n); s != "" {
			return s
		}
	}
	return a.cells.stmt(e, site, ret)
}

func (q *nativeOriginalAppCoreHooks) consumesAddress(e Emitter, a *ast.UnaryExpr) bool {
	return q.active(e) && e.p == q.cli && q.parts.cliQuery.consumesAddress(e, a)
}

func (q *nativeOriginalAppCoreHooks) condition(e Emitter, g *ast.IfStmt) string {
	if !q.active(e) || e.p != q.core || g == nil || q.parts.cells.br == nil {
		return ""
	}
	return q.parts.cells.br.labelCondition(e, g)
}

func (q *nativeOriginalAppCoreHooks) casePattern(e Emitter, g *ast.CaseClause) string {
	if !q.active(e) || e.p != q.core || g == nil || q.parts.cells.br == nil {
		return ""
	}
	return q.parts.cells.br.tryPattern(e, g)
}

type nativeOriginalAppFunction struct {
	body      string
	resultABI string
}

// Only these original methods may replace generic body/defer analysis.
// An empty resultABI keeps the original ordinary result declaration.
func (q *nativeOriginalAppCoreHooks) function(e Emitter, f *types.Func, d *ast.FuncDecl) (nativeOriginalAppFunction, bool) {
	if !q.active(e) || e.p != q.core || f == nil || d == nil || e.p.Info.Defs[d.Name] != f {
		return nativeOriginalAppFunction{}, false
	}
	a := q.parts
	if a.control.ownsFunction(e, f) && a.control.source.decl == d {
		return nativeOriginalAppFunction{body: a.control.body(e, f)}, true
	}
	if f == a.lexerToken.plan.method && d == a.lexerToken.plan.decl {
		if code, ok := a.lexerToken.body(e, d); ok {
			return nativeOriginalAppFunction{body: code}, true
		}
	}
	if result, body := a.cells.compilerDepthFactory(e, f); result != "" && body != "" {
		return nativeOriginalAppFunction{body, result}, true
	}
	if result, body := a.cells.compilerRelayFactory(e, f); result != "" && body != "" {
		return nativeOriginalAppFunction{body, result}, true
	}
	return nativeOriginalAppFunction{}, false
}

func (q *nativeOriginalAppCoreHooks) runtimeLeaves(c *Compiler) []nativeVMStackRuntimeLeaf {
	if !q.installed(c) {
		return nil
	}
	existing := q.parts.cells.runtimeLeaves(c)
	e := Emitter{c: c, p: q.core}
	path, decl, source := q.parts.symbols.runtime(e)
	if path == "" || decl == "" || len(source) == 0 || len(existing) == 0 {
		return nil
	}
	for _, x := range existing {
		if x.path == path {
			c.bad(q.parts.parser.source.dispatch.Pos(), "unsupported", "duplicate original app runtime leaf")
			return nil
		}
	}
	return append(existing, nativeVMStackRuntimeLeaf{path, decl, source})
}

func (q *nativeOriginalAppCoreHooks) errorRuntime(c *Compiler, base string) string {
	if c == nil {
		return base
	}
	if !q.installed(c) {
		return c.withClosedRecordErrors(base)
	}
	a := q.parts
	return emitNativeParserRecordSet(c, base, a.cliJSON, a.parseError, a.moduleJSON, a.compileError, a.cliQuery)
}

func (q *nativeOriginalAppCoreHooks) installDefers(c *Compiler) {
	if q.installed(c) {
		q.parts.cells.installCompilerDefers(c)
	}
}
