package compiler

import (
	"bytes"
	"go/ast"
	"go/types"
	"strings"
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
	parserNoEquality *nativeParserRecordNoEquality
	tryErrors *nativeVMTryErrorEmission
	vmNext *nativeVMNextEmission
	vmImports *nativeOriginalVMImports
	vmPrepared *nativeOriginalAppCoreHooks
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
		a.cells.deferCode.source.prefix == nil || a.cells.deferCode.source.prefix.buffer != a.cells.root.buffer ||
		a.cells.deferCode.source.depth != a.cells.depth || a.cells.deferCode.source.mutable == nil ||
		a.cells.deferCode.source.relay == nil || a.cells.deferCode.source.ifOpt == nil || a.cells.deferCode.header == nil {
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
	noEquality := prepareNativeParserRecordNoEquality(a.parser, a.symbols, a.parserStack, a.lexerToken)
	if noEquality == nil {
		return nil
	}
	return &nativeOriginalAppCoreHooks{c:c,init:init,io:io,core:core,cli:cli,parts:a,parserNoEquality:noEquality}
}

// Prepared VM imports share the exact renderer owners and one immutable
// lineage identity. Neither constructing this copy nor its ownership query
// installs any Compiler field. Finishing the original Try/Next renderers
// may copy the aggregate later; it must retain this exact preparation.
func(q *nativeOriginalAppCoreHooks) withPreparedVMImports(r *nativeOriginalVMImports) *nativeOriginalAppCoreHooks {
	if q==nil || q.vmImports!=nil || q.vmPrepared!=nil || r==nil || q.tryErrors!=nil || q.vmNext!=nil ||
		!r.owns(q.c,q.init,q.parts.cells,r.path,r.sort) || r.next.source.p!=q.core {return nil}
	copy:=*q
	copy.vmImports=r
	copy.vmPrepared=&copy
	return &copy
}

func(q *nativeOriginalAppCoreHooks) ownsPreparedVMImports(c *Compiler,init *closedPackageInitPlan,
	path *nativeVMPathIdentityReady,sort *nativeVMFrameSortReady)bool {
	return q!=nil && q.c==c && q.init==init && q.vmPrepared!=nil &&
		q.samePreparedVMImports(q.vmPrepared) && q.vmImports.owns(c,init,q.parts.cells,path,sort)
}

func(q *nativeOriginalAppCoreHooks) samePreparedVMImports(pending *nativeOriginalAppCoreHooks)bool {
	return q!=nil && pending!=nil && pending.vmPrepared==pending && q.vmPrepared==pending &&
		q.c==pending.c && q.init==pending.init && q.io==pending.io && q.core==pending.core && q.cli==pending.cli &&
		q.parts==pending.parts && q.parserNoEquality==pending.parserNoEquality &&
		q.vmImports!=nil && q.vmImports==pending.vmImports
}

func(q *nativeOriginalAppCoreHooks) ownsInstalledVMImports(c *Compiler,init *closedPackageInitPlan,
	path *nativeVMPathIdentityReady,sort *nativeVMFrameSortReady,pending *nativeOriginalAppCoreHooks)bool {
	return q!=nil && c!=nil && c.nativeOriginalAppCore==q && q.samePreparedVMImports(pending) &&
		q.ownsPreparedVMImports(c,init,path,sort) && q.installed(c) &&
		q.vmImports.installed(Emitter{c:c,p:q.core},q.vmNext)
}

// Compose the complete mixed owner immutably. This method does not
// store any compiler field; the actual coordinator still owns the
// one final source/IO/startup transaction.
func (q *nativeOriginalAppCoreHooks) withTryErrors(r *nativeVMTryErrorEmission) *nativeOriginalAppCoreHooks {
	if q==nil || r==nil || r.source==nil || r.family==nil || r.family.boundary==nil ||
		r.family.boundary.core==nil || q.tryErrors!=nil || q.c!=r.c || q.init!=r.init ||
		q.core!=r.source.p || q.cli!=r.source.cli || r.cells!=q.parts.cells ||
		q.parts.parseError==nil || q.parts.moduleQuery==nil || q.parts.moduleJSON==nil ||
		r.family.boundary.core.parse!=q.parts.parseError.source ||
		r.family.boundary.core.moduleQuery!=q.parts.moduleQuery.source ||
		r.family.boundary.core.moduleJSON!=q.parts.moduleJSON.source ||
		!q.installed(q.c) || !r.active(Emitter{c:q.c,p:q.core}) {
		return nil
	}
	if q.vmImports!=nil && (r.family!=q.vmImports.next.mixed.family || r.source!=q.vmImports.next.source.mixed) {return nil}
	copy:=*q
	copy.tryErrors=r
	return &copy
}

// Compose the original saved-live-pc defer and complete restart
// body only after the exact existing mixed error and Cell owner.
// This is an immutable copy, not the startup or compiler setter.
func (q *nativeOriginalAppCoreHooks) withVMNext(r *nativeVMNextEmission) *nativeOriginalAppCoreHooks {
	if q==nil || r==nil || r.source==nil || q.tryErrors==nil || r.mixed!=q.tryErrors ||
		q.vmNext!=nil || q.c!=r.c || q.init!=r.init || q.core!=r.source.p ||
		q.parts.cells!=r.source.cells || !q.installed(q.c) || !r.active(Emitter{c:q.c,p:q.core}) {
		return nil
	}
	if q.vmImports!=nil && r.source!=q.vmImports.next.source {return nil}
	copy:=*q
	copy.vmNext=r
	return &copy
}

func (q *nativeOriginalAppCoreHooks) installed(c *Compiler) bool {
	return q != nil && c != nil && q.c == c && c.closedPackageInit == q.init &&
		q.parserNoEquality != nil && q.parserNoEquality.p == q.core &&
		q.parserNoEquality.parser == q.parts.parser.source && q.parserNoEquality.symbol == q.parts.symbols.q.record &&
		q.parserNoEquality.stack == q.parts.parserStack.source && q.parserNoEquality.owner == q.parts.parser.source.parser &&
		q.parserNoEquality.lexerMethod == q.parts.lexerToken.plan.method &&
		c.liveLogicalInput == q.io.decoder && q.parts.cells.stack.active(c)
}

func (q *nativeOriginalAppCoreHooks) active(e Emitter) bool {
	return q.installed(e.c) && (e.p == q.core || e.p == q.cli) &&
		e.production() && !e.test && e.genericName == ""
}

func (q *nativeOriginalAppCoreHooks) omitsRecordEquality(e Emitter, t types.Type) bool {
	return q.active(e) && q.parserNoEquality.owns(e.p, t)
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
	if r:=q.tryErrors; r!=nil {
		obj,_:=e.p.Info.Defs[site.Name].(*types.TypeName)
		if obj!=nil {
			n,_:=obj.Type().(*types.Named)
			b:=r.source.b
			if n==b.value || n==b.exit || n==b.halt || n==b.end {
				code:=r.typeDecl(e,site)
				if code=="" {
					e.reject(site,"original VM nominal error type lost its complete owner")
				}
				return code
			}
		}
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
	if r:=q.tryErrors; r!=nil {
		if code:=r.expr(e,x,want);code!="" {
			return code
		}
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
	if r:=q.vmImports;r!=nil && e.p==q.core && r.ownsStmt(site) {
		code:=r.stmt(e,q.vmNext,site,ret)
		if code=="" { e.reject(site,"original VM path/iteration site lost its complete owner") }
		return code
	}
	if r:=q.vmNext; r!=nil && r.ownsStatement(e,site) {
		code:=r.stmt(e,site,ret)
		if code=="" {
			e.reject(site,"original VM Next control/result lost its exact owner")
		}
		return code
	}
	if r:=q.tryErrors; r!=nil && site==r.source.switchAt {
		code:=r.stmt(e,site,ret)
		if code=="" {
			e.reject(site,"original mixed VM error switch lost its complete owner")
		}
		return code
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

// Match the physical declaration before generic defer analysis. If local
// rendering later refuses this exact owner, the caller rejects rather than
// accidentally trying a different body policy for the same declaration.
func (q *nativeOriginalAppCoreHooks) ownsFunctionDecl(e Emitter, f *types.Func, d *ast.FuncDecl) bool {
	if !q.active(e) || e.p != q.core || f == nil || d == nil || e.p.Info.Defs[d.Name] != f {
		return false
	}
	if r:=q.vmImports;r!=nil && (f==r.path.source.fn && d==r.path.source.decl ||
		f==r.collect.source.method && d==logicalDecl(e.p,r.collect.source.method)) {
		return true
	}
	if r:=q.vmNext;r!=nil && r.ownsFunction(e,f,d) {
		return true
	}
	if r:=q.tryErrors;r!=nil && r.ownsFunction(e,f,d) {
		return true
	}
	a := q.parts
	return (f == a.control.source.parser.dispatch && d == a.control.source.decl) ||
		(f == a.lexerToken.plan.method && d == a.lexerToken.plan.decl) ||
		f == a.cells.depth.source.fn || f == a.cells.deferCode.source.relay.fn
}

// Only these original methods may replace generic body/defer analysis.
// An empty resultABI keeps the original ordinary result declaration.
func (q *nativeOriginalAppCoreHooks) function(e Emitter, f *types.Func, d *ast.FuncDecl) (nativeOriginalAppFunction, bool) {
	if !q.active(e) || e.p != q.core || f == nil || d == nil || e.p.Info.Defs[d.Name] != f {
		return nativeOriginalAppFunction{}, false
	}
	if r:=q.vmImports;r!=nil {
		if f==r.path.source.fn && d==r.path.source.decl {
			if !r.installed(e,q.vmNext) {return nativeOriginalAppFunction{},false}
			runtime:=r.path.prepareRuntimeEmission(e.c,q.parts.cells.stack,
				r.path.runtime.originalSlice,r.path.runtime.originalMap)
			code:=r.path.body(e,q.parts.cells.stack,f,d,runtime)
			return nativeOriginalAppFunction{body:code},code!=""
		}
		if f==r.collect.source.method && d==logicalDecl(e.p,f) {
			if !r.installed(e,q.vmNext) {return nativeOriginalAppFunction{},false}
			recv:=f.Type().(*types.Signature).Recv()
			if recv==nil || e.slots[recv] || e.ptrElem(recv.Type())==nil {return nativeOriginalAppFunction{},false}
			e.c.usesPtr,e.c.usesSlice=true,true
			code:=r.collect.render(e.p,f,e.object(recv,recv.Name())+".clone()")
			return nativeOriginalAppFunction{body:code},code!=""
		}
	}
	if r:=q.vmNext;r!=nil && r.ownsFunction(e,f,d) {
		code:=r.body(e,f,d)
		return nativeOriginalAppFunction{body:code},code!=""
	}
	if r:=q.tryErrors;r!=nil && r.ownsFunction(e,f,d) {
		code:=r.functionBody(e,f,d)
		return nativeOriginalAppFunction{body:code},code!=""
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
	if !q.installed(c) {
		return
	}
	// All matching frames were prepared before commit from the same
	// physical Go bodies. A conflicting generic owner is not overwritten.
	for _, d := range q.core.Files {
		for _, declaration := range d.Decls {
			f, _ := declaration.(*ast.FuncDecl)
			if f == nil {
				continue
			}
			frame, selected := q.parts.cells.deferCode.frames[f]
			if !selected {
				continue
			}
			old := c.staticDeferFrames[f]
			if old.first != nil && (old.first != frame.first || old.liveReceiver != nil) {
				c.bad(f.Pos(), "unsupported", "conflicting original app defer frame")
			}
			var conflict *ast.DeferStmt
			for site, owned := range old.own {
				if owned && !frame.own[site] && (conflict == nil || site.Pos() < conflict.Pos()) {
					conflict = site
				}
			}
			if conflict != nil {
				c.bad(conflict.Pos(), "unsupported", "competing original app defer site")
			}
		}
	}
	q.parts.cells.installCompilerDefers(c)
}

// Only the already installed same-owner graph can request its existing
// VM and symbol modules. Validate the complete leaf set before appending
// any module; reuse an existing file only if both bytes and declaration
// are exact, without introducing a second Rust module definition.
func (q *nativeOriginalAppCoreHooks) emitRuntime(c *Compiler, top *strings.Builder) []nativeVMStackRuntimeLeaf {
	if q == nil {
		return nil
	}
	if !q.installed(c) || top == nil {
		fail("unsupported", "missing original app runtime owner")
	}
	leaves := q.runtimeLeaves(c)
	if len(leaves) != 3 {
		fail("unsupported", "incomplete original app runtime leaf set")
	}
	paths, declarations := map[string]bool{}, map[string]bool{}
	var add []nativeVMStackRuntimeLeaf
	for i := range leaves {
		leaves[i].data = bytes.Clone(leaves[i].data)
		leaf := leaves[i]
		if leaf.path == "" || leaf.decl == "" || len(leaf.data) == 0 ||
			paths[leaf.path] || declarations[leaf.decl] {
			fail("unsupported", "invalid original app runtime leaf")
		}
		paths[leaf.path], declarations[leaf.decl] = true, true
		count := strings.Count(top.String(), leaf.decl)
		if existing, ok := c.files[leaf.path]; ok {
			if !bytes.Equal(existing, leaf.data) || count != 1 {
				fail("unsupported", "conflicting original app runtime leaf")
			}
			continue
		}
		if count != 0 {
			fail("unsupported", "competing original app module declaration")
		}
		add = append(add, leaf)
	}
	for _, leaf := range add {
		top.WriteString(leaf.decl)
		c.files[leaf.path] = bytes.Clone(leaf.data)
	}
	return leaves
}

// Other native runtimes follow the package emission phase. Their files
// and declarations must not displace any original app leaf.
func (q *nativeOriginalAppCoreHooks) checkRuntime(c *Compiler, top *strings.Builder, leaves []nativeVMStackRuntimeLeaf) {
	if q == nil {
		return
	}
	if !q.installed(c) || top == nil || len(leaves) != 3 {
		fail("unsupported", "missing original app runtime leaf receipt")
	}
	for _, leaf := range leaves {
		if !bytes.Equal(c.files[leaf.path], leaf.data) || strings.Count(top.String(), leaf.decl) != 1 {
			fail("unsupported", "original app runtime leaf changed after emission")
		}
	}
	// Both exact final runtime files must match the separately prepared
	// preimages. Only then replace the same pair together; other native
	// features or a changed heap/slice layout cannot be silently patched.
	if r:=q.vmImports;r!=nil {
		if !r.installed(Emitter{c:c,p:q.core},q.vmNext) {
			fail("unsupported","missing original VM path and frame renderer")
		}
		runtime:=r.path.prepareRuntimeEmission(c,q.parts.cells.stack,
			string(c.files["src/go_slice.rs"]),string(c.files["src/go_map.rs"]))
		if runtime==nil {fail("unsupported","original VM identity runtime preimages changed")}
		s,m,ok:=runtime.sources(c)
		if !ok {fail("unsupported","missing original VM identity runtime pair")}
		c.files["src/go_slice.rs"],c.files["src/go_map.rs"]=[]byte(s),[]byte(m)
		if !runtime.verifiesEmitted(c) {fail("unsupported","original VM identity runtime pair changed")}
	}
}
