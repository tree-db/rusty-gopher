package compiler

import (
	"go/ast"
	"go/types"
)

// Application-owned typed lowering of the metadata ops, exact prefix
// append, and original same process-aware resolvePath, not blanket Any
// authority. In particular nil maps and mismatch of the string assertion
// must miss the optional prefix instead of degrading to an empty string.
type nativeModuleLookupAuthorities struct {
	search func(*Package, *ast.IndexExpr, *ast.TypeAssertExpr) bool
	prepend func(*Package, *ast.CallExpr) bool
	resolve func(*Package, *ast.CallExpr, *types.Func) bool
}

type nativeModuleLookupReady struct {
	source *nativeModuleLookupSource
	files *nativeModuleInitEffects
	init *closedPackageInitPlan
	io *preparedNativeCommandIOCommit
}

func (q *nativeModuleLookupSource) afterStartup(c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	files *nativeModuleInitEffects, a nativeModuleLookupAuthorities,
) *nativeModuleLookupReady {
	if q == nil || files == nil || files.path == nil || files.path.path != q.path ||
		!files.filesInstalled(c, init, io) || a.search == nil || a.prepend == nil || a.resolve == nil ||
		c.lexicalPaths.calls[q.join[0]] != lexJoin || c.lexicalPaths.calls[q.join[1]] != lexJoin ||
		c.lexicalPaths.calls[q.base] != lexBase {
		return nil
	}
	p := q.path.pkg
	resolve, _ := p.Info.Defs[q.path.resolver.Name].(*types.Func)
	if resolve == nil || !a.resolve(p, q.resolve, resolve) || !a.prepend(p, q.prepend) ||
		!a.search(p, q.index, q.assert) {
		return nil
	}
	return &nativeModuleLookupReady{q, files, init, io}
}

func (r *nativeModuleLookupReady) active(c *Compiler) bool {
	return r != nil && r.source != nil && r.files != nil &&
		r.files.path.installed(c, r.init, r.io) && c.usesErrorValues()
}

// Satisfies the independently owned JSON and code module call edges,
// with no additional callable or whole package ownership.
func (r *nativeModuleLookupReady) owns(p *Package, n *ast.CallExpr, f *types.Func) bool {
	return r != nil && r.files != nil && r.active(r.files.c) &&
		r.source.path.pkg == p && f == r.source.fn && n != nil &&
		(n == r.source.json || n == r.source.code)
}

func (r *nativeModuleLookupReady) accepts(e Emitter, d *ast.FuncDecl) bool {
	return r.active(e.c) && r.source.path.pkg == e.p && d == r.source.decl &&
		e.production() && e.genericName == ""
}

func (r *nativeModuleLookupReady) probe(e Emitter, d *ast.FuncDecl, x *ast.IfStmt) string {
	if x == nil || !r.accepts(e, d) {
		return ""
	}
	for _, p := range r.source.probe {
		if p.guard != x {
			continue
		}
		// At this exact point both Go FileInfo and the nonnil error
		// variant are discarded. Existing exact Stat handles raw byte
		// paths, symlinks, NUL and EINTR. Success includes directories:
		// the later true ReadFile is where they can fail.
		path := e.eval(p.call.Args[0], types.Typ[types.String])
		value := e.eval(p.ret.Results[0], types.Typ[types.String])
		r.files.used = true // the same runtime leaf already emitted for init
		return "if crate::go_native_module_init_probe::directory(" + path + ").is_ok() { return (" +
			value + ", None); }\n"
	}
	return ""
}

func (r *nativeModuleLookupReady) missing(e Emitter, d *ast.FuncDecl, n *ast.CallExpr) string {
	if n == nil || !r.accepts(e, d) || n != r.source.missing {
		return ""
	}
	name := e.eval(n.Args[1], types.Typ[types.String])
	return "{ let mut _g_module_text = b\"module not found: \".to_vec(); " +
		"_g_module_text.extend(crate::go_string::go_quote(&(" + name + "))); " +
		e.newTextError("crate::go_string::Str::new(&_g_module_text)") + " }"
}

// Native stock-file readiness used by the E nominal query-error factory.
// This does not feed back its own nominal-error proof as an input during
// preparation and never invokes any hypothetical file or parser.
type nativeModuleFileParseInputs struct {
	lookup *nativeModuleLookupReady
	code *nativeModuleCodeSource
	initial *nativeModuleInitSource
	initialMethod *types.Func
	initialPath, initialBytes *types.Var
}

func (r *nativeModuleLookupReady) fileParseInputs(q *nativeModuleCodeSource,
	parse func(*Package, *ast.CallExpr, *types.Func) bool,
) *nativeModuleFileParseInputs {
	if r == nil || r.files == nil || !r.active(r.files.c) || q == nil || q.lookup != r.source || parse == nil {
		return nil
	}
	c, init := r.files.c, r.files.source
	p := r.source.path.pkg
	initMethod, _ := p.Info.Defs[init.decl.Name].(*types.Func)
	initPath := nativeInputUse(p, init.stat.Args[0])
	initBytes := nativeInputDef(p, init.readSet.Lhs[0])
	if initMethod == nil || initPath == nil || initBytes == nil ||
		c.lexicalPaths.calls[init.base] != lexBase || c.lexicalPaths.calls[init.dir] != lexDir ||
		c.lexicalPaths.calls[q.dir] != lexDir || !parse(p, q.parse, q.parseFn) ||
		!parse(p, init.parse, init.fn[init.parse]) {
		return nil
	}
	return &nativeModuleFileParseInputs{r, q, init, initMethod, initPath, initBytes}
}

func (s *nativeModuleFileParseInputs) owns(p *Package, method *types.Func, call *ast.CallExpr,
	path, bytes, status *types.Var, literal *ast.UnaryExpr,
) bool {
	return s != nil && s.lookup != nil && s.lookup.active(s.lookup.files.c) &&
		s.initial.path.pkg == p && (s.code.ownsFileParse(p, method, call, path, bytes, status, literal) ||
			(method == s.initialMethod && call == s.initial.parse && path == s.initialPath &&
				bytes == s.initialBytes && status == s.initial.status && literal == s.initial.wrapped))
}

type nativeModuleCodeReady struct {
	source *nativeModuleCodeSource
	lookup *nativeModuleLookupReady
}

func (r *nativeModuleLookupReady) withCode(inputs *nativeModuleFileParseInputs,
	parseError func(*Package, *ast.UnaryExpr) bool,
) *nativeModuleCodeReady {
	if r == nil || r.files == nil || !r.active(r.files.c) || inputs == nil || inputs.lookup != r ||
		inputs.code == nil || inputs.code.lookup != r.source || parseError == nil ||
		!parseError(r.source.path.pkg, inputs.code.wrapped) {
		return nil
	}
	return &nativeModuleCodeReady{inputs.code, r}
}

func (r *nativeModuleCodeReady) matches(e Emitter, d *ast.FuncDecl) bool {
	return r != nil && r.source != nil && r.lookup.active(e.c) && r.source.lookup.path.pkg == e.p &&
		r.source.decl == d && e.production() && e.genericName == ""
}

func (r *nativeModuleCodeReady) read(e Emitter, d *ast.FuncDecl, stmts []ast.Stmt) string {
	if !r.matches(e, d) || len(stmts) != 2 || stmts[0] != r.source.readSet || stmts[1] != r.source.readGuard {
		return ""
	}
	q := r.source
	ret := nativeModuleInitReturn(e.p, q.readGuard.Body.List[0], true, q.status)
	if ret == nil {
		return ""
	}
	want := q.method.Type().(*types.Signature).Results().At(0).Type()
	path := e.eval(q.read.Args[0], types.Typ[types.String])
	nilResult := e.eval(ret.Results[0], want)
	e.c.usesSlice, e.c.usesSlicesGrow = true, true
	return "let " + e.object(q.bytes, q.bytes.Name()) +
		" = match crate::go_live_input_file::read_text_after_proved_contents_use(" + path +
		") { Ok(v) => v, Err(e) => return (" + nilResult + ", crate::go_error::new_os_path(e)), };\n" +
		e.object(q.status, q.status.Name()) + " = None;\n"
}

func (r *nativeModuleCodeReady) text(e Emitter, d *ast.FuncDecl, n *ast.CallExpr) string {
	if !r.matches(e, d) || n == nil || (n != r.source.texts[0] && n != r.source.texts[1]) {
		return ""
	}
	return e.object(r.source.bytes, r.source.bytes.Name()) + ".clone()"
}
