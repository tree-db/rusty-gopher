package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The real Compile call receives the normal library-path header (or the
// original runtime-selected default header) and a lazy Environ function.
// Keeping the header and the callback separate avoids hiding file probes
// behind a fixed query or sampling an environment at option construction.
type nativeCLICompileModuleSource struct {
	flags *preparedNativeCLIFlagSelection
	module *nativeModulePathSource
	environ *preparedProcessEnvironValue
	run *ast.FuncDecl
	compile, createInput, loader, moduleOption, envOption *ast.CallExpr
	compileFn, loaderFn, moduleFn, envFn *types.Func
	iterClose *ast.DeferStmt
	envRead *ast.SelectorExpr
	pathsRead *ast.SelectorExpr
	defaultPaths *ast.CompositeLit
	defaultGate *types.Var
}

func nativeCLIModulePathField(p *Package, raw ast.Expr, opts *types.Var) *ast.SelectorExpr {
	s, _ := ast.Unparen(raw).(*ast.SelectorExpr)
	fields, _ := opts.Type().Underlying().(*types.Struct)
	if s == nil || fields == nil || nativeInputUse(p, s.X) != opts {
		return nil
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || m.Indirect() || len(m.Index()) != 1 ||
		!types.Identical(m.Recv(), opts.Type()) {
		return nil
	}
	i := m.Index()[0]
	if i < 0 || i >= fields.NumFields() || m.Obj() != fields.Field(i) ||
		!ordinaryRetainedStringHeader(m.Obj().Type()) {
		return nil
	}
	return s
}

func nativeCLIModuleDefault(p *Package, x ast.Expr, path *types.Var) *types.Var {
	b := terminalBinary(x, token.LAND)
	if b == nil {
		return nil
	}
	e := terminalBinary(b.X, token.EQL)
	if e == nil {
		return nil
	}
	c, _ := ast.Unparen(e.X).(*ast.CallExpr)
	k := p.Info.Types[e.Y].Value
	if k == nil || k.Kind() != constant.Int || constant.Sign(k) != 0 || c == nil ||
		c.Ellipsis.IsValid() || len(c.Args) != 1 || !nativeCLIProcessBuiltin(p, c.Fun, "len") ||
		nativeInputUse(p, c.Args[0]) != path {
		return nil
	}
	v := nativeInputUse(p, b.Y)
	if v == nil || v.Exported() || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() ||
		!types.Identical(v.Type(), types.Typ[types.Bool]) {
		return nil
	}
	// Do not use a test package's possibly overwritten flag as the
	// ordinary default. And do not replace the real live read by true.
	for id, other := range p.Info.Uses {
		if other == v && id != nativeInputIdent(b.Y) {
			return nil
		}
	}
	return v
}

func prepareNativeCLICompileModule(flags *preparedNativeCLIFlagSelection, module *nativeModulePathSource,
	environ *preparedProcessEnvironValue, compile, createInput *ast.CallExpr, close *ast.DeferStmt,
	compileFn, moduleFn, envFn, inputFn, closeFn *types.Func,
) *nativeCLICompileModuleSource {
	if flags == nil || flags.position == nil || flags.position.source == nil ||
		module == nil || module.pkg == nil || module.pkg.Info == nil || module.newDecl == nil ||
		environ == nil || compileFn == nil || moduleFn == nil || envFn == nil || inputFn == nil || closeFn == nil ||
		compile == nil || createInput == nil || close == nil || close.Call == nil {
		return nil
	}
	src := flags.position.source
	p, core := src.pkg, module.pkg
	if p == nil || p.Info == nil || p.Type == nil || core.Type == nil || p.ForTest != "" || environ.pkg != p ||
		src.options == nil || src.run == nil || compileFn.Pkg() != core.Type ||
		moduleFn.Pkg() != core.Type || envFn.Pkg() != core.Type ||
		environ.target != envFn {
		return nil
	}
	run := logicalDecl(p, src.run)
	sig, recv := nativeInputOwner(p, run)
	if run == nil || run.Body == nil || sig == nil || recv == nil ||
		!nativeCLIProcessImportFunction(p, compile, compileFn, len(compile.Args)) || len(compile.Args) < 3 ||
		nativeCLIProcessMethod(p, createInput, recv, inputFn, 1) != createInput || createInput.Ellipsis.IsValid() {
		return nil
	}
	moduleOption, _ := ast.Unparen(compile.Args[1]).(*ast.CallExpr)
	envOption, _ := ast.Unparen(compile.Args[2]).(*ast.CallExpr)
	if !nativeCLIProcessImportFunction(p, moduleOption, moduleFn, 1) ||
		!nativeCLIProcessImportFunction(p, envOption, envFn, 1) || envOption != environ.call ||
		ast.Unparen(envOption.Args[0]) != environ.selector {
		return nil
	}
	loader, _ := ast.Unparen(moduleOption.Args[0]).(*ast.CallExpr)
	loaderFn, _ := core.Info.Defs[module.newDecl.Name].(*types.Func)
	if !nativeCLIProcessImportFunction(p, loader, loaderFn, 1) || loaderFn.Pkg() != core.Type {
		return nil
	}

	body := run.Body.List
	slot := -1
	for i, stmt := range body {
		if stmt == close {
			slot = i
			break
		}
	}
	if slot < 3 || slot+1 >= len(body) {
		return nil
	}
	compileAssign := nativeCLIProcessShort(body[slot+1], 2)
	iter := nativeCLIProcessShort(body[slot-1], 1)
	paths := nativeCLIProcessShort(body[slot-3], 1)
	def, _ := body[slot-2].(*ast.IfStmt)
	if compileAssign == nil || ast.Unparen(compileAssign.Rhs[0]) != compile ||
		iter == nil || ast.Unparen(iter.Rhs[0]) != createInput || paths == nil ||
		def == nil || def.Init != nil || def.Else != nil || len(def.Body.List) != 1 {
		return nil
	}
	handle := nativeInputDef(p, iter.Lhs[0])
	path := nativeInputDef(p, paths.Lhs[0])
	read := nativeCLIModulePathField(p, paths.Rhs[0], src.options)
	if handle == nil || close.Call.Ellipsis.IsValid() || nativeCLIProcessMethod(p, close.Call, handle, closeFn, 0) != close.Call ||
		!nativeCLIProcessError(p.Info.TypeOf(close.Call)) ||
		path == nil || !ordinaryRetainedStringHeader(path.Type()) || read == nil || nativeInputUse(p, loader.Args[0]) != path {
		return nil
	}
	gate := nativeCLIModuleDefault(p, def.Cond, path)
	lit, _ := ast.Unparen(nativeModulePathStore(p, def.Body.List[0], path)).(*ast.CompositeLit)
	if gate == nil || lit == nil || lit.Type == nil || !types.Identical(p.Info.TypeOf(lit), path.Type()) {
		return nil
	}
	for _, item := range lit.Elts {
		val := p.Info.Types[item].Value
		if val == nil || val.Kind() != constant.String {
			return nil
		}
	}
	// No other observers or copies may make this a deliberately
	// simplified view of an independently mutable header.
	lenCompare := terminalBinary(terminalBinary(def.Cond, token.LAND).X, token.EQL)
	length, _ := ast.Unparen(lenCompare.X).(*ast.CallExpr)
	change, _ := def.Body.List[0].(*ast.AssignStmt)
	if length == nil || change == nil {
		return nil
	}
	possible := map[*ast.Ident]bool{
		nativeInputIdent(length.Args[0]): true, nativeInputIdent(change.Lhs[0]): true,
		nativeInputIdent(loader.Args[0]): true,
	}
	seen := 0
	for id, use := range p.Info.Uses {
		if use != path {
			continue
		}
		if !possible[id] {
			return nil
		}
		seen++
	}
	if seen != 3 {
		return nil
	}
	return &nativeCLICompileModuleSource{flags: flags, module: module, environ: environ,
		run: run, compile: compile, createInput: createInput, loader: loader,
		moduleOption: moduleOption, envOption: envOption, compileFn: compileFn, loaderFn: loaderFn,
		moduleFn: moduleFn, envFn: envFn, iterClose: close, envRead: environ.selector,
		pathsRead: read, defaultPaths: lit, defaultGate: gate}
}

type nativeCLICompileModuleOwners struct {
	module func(*Package, *ast.CallExpr, *types.Func, *ast.CallExpr, *types.Func) bool
	close func(*Package, *ast.CallExpr, *ast.DeferStmt) bool
	header func(*Package, *ast.SelectorExpr, *ast.CompositeLit) bool
}

// Before releasing these port nodes, prove that the path resolution, real
// defer and installed retained environment are the same selected operation
// suppliers. This is not permission for the other Compile options or file
// import bindings.
func (q *nativeCLICompileModuleSource) ready(e Emitter, flags *nativeCLIFlagSelectionRender,
	path *preparedNativeModuleEffects, a nativeCLICompileModuleOwners,
) bool {
	if q == nil || flags == nil || !flags.matches(e) || flags.source != q.flags ||
		path == nil || path.path != q.module || !path.installed(e.c, flags.start, flags.io) ||
		!e.c.closedInitGlobal(q.defaultGate) || flags.io.retained == nil || flags.io.retained.env == nil ||
		flags.io.retained.env.constructor != q.envFn || flags.io.retained.env.pkg != q.module.pkg ||
		flags.io.prepare == nil || flags.io.prepare.aux == nil || flags.io.prepare.aux.observer == nil ||
		flags.io.prepare.aux.observer.option != flags.io.retained.env ||
		e.c.processInput.environ[q.envRead] != q.environ ||
		a.module == nil || a.close == nil || a.header == nil {
		return false
	}
	return a.module(e.p, q.moduleOption, q.moduleFn, q.loader, q.loaderFn) &&
		a.close(e.p, q.createInput, q.iterClose) && a.header(e.p, q.pathsRead, q.defaultPaths)
}
