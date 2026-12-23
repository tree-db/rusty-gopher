package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type nativeJSONModuleOps struct {
	lookup, open, close, decoder, useNumber, decode, seek, readAll *types.Func
	eof *types.Var
	seekStart *types.Const
	parseError *types.Named
}

type nativeJSONModuleSource struct {
	pkg *Package
	body *ast.FuncDecl
	method *types.Func
	ops nativeJSONModuleOps
	file, decoder, value, vals *types.Var
	lookup, open, newDecoder, useNumber, decode, reset, readAll, append *ast.CallExpr
	deferClose *ast.DeferStmt
	eofCompare *ast.BinaryExpr
	root *ast.CompositeLit
	cause *ast.UnaryExpr
}

func nativeJSONModuleResult(p *Package, s ast.Stmt, to types.Object) bool {
	ret, _ := s.(*ast.ReturnStmt)
	return ret != nil && len(ret.Results) == 2 && nativeCLIProcessBuiltin(p, ret.Results[0], "nil") && 
		nativeInputUse(p, ret.Results[1]) == to
}

func nativeJSONModuleReturnError(p *Package, s ast.Stmt, err *types.Var) bool {
	i, _ := s.(*ast.IfStmt)
	return err != nil && goError(err.Type()) && i != nil && i.Init == nil && i.Else == nil && 
		nativeCLIProcessNotNil(p, i.Cond, err) && len(i.Body.List) == 1 && 
		nativeJSONModuleResult(p, i.Body.List[0], err)
}

func nativeJSONModuleStockPkg(p *Package, x ast.Expr, o types.Object, path, name string) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || o == nil || o.Pkg() == nil || o.Name() != name || o.Pkg().Path() != path || 
		o.Parent() != o.Pkg().Scope() || p.Info.Selections[s] != nil || p.Info.Uses[s.Sel] != o {
		return false
	}
	n, _ := p.Info.Uses[nativeInputIdent(s.X)].(*types.PkgName)
	return n != nil && n.Imported() == o.Pkg()
}

// Preserve the actual operating-system file lifetime, numbered Decode,
// error identity, Seek/ReadAll diagnostic fallback, and boxed nonnil empty
// []any. This is the core ModuleLoader method, not the CLI jsonParseError
// or slurpFile window, and does not change how the module path is chosen.
func prepareNativeJSONModuleSource(p *Package, d *ast.FuncDecl, o nativeJSONModuleOps) *nativeJSONModuleSource {
	if p == nil || p.Type == nil || p.Info == nil || d == nil || d.Name == nil || d.Recv == nil || 
		len(d.Recv.List) != 1 || len(d.Recv.List[0].Names) != 1 || d.Type == nil || d.Type.Params == nil || 
		len(d.Type.Params.List) != 2 || len(d.Type.Params.List[0].Names) != 1 || len(d.Type.Params.List[1].Names) != 1 || 
		d.Body == nil || len(d.Body.List) != 10 || o.lookup == nil || o.open == nil || o.close == nil || o.decoder == nil || 
		o.useNumber == nil || o.decode == nil || o.seek == nil || o.readAll == nil || o.eof == nil || 
		o.seekStart == nil || o.parseError == nil || o.parseError.Obj().Pkg() != p.Type {
		return nil
	}
	m, _ := p.Info.Defs[d.Name].(*types.Func)
	recv := nativeInputDef(p, d.Recv.List[0].Names[0])
	name := nativeInputDef(p, d.Type.Params.List[0].Names[0])
	meta := nativeInputDef(p, d.Type.Params.List[1].Names[0])
	if m == nil || m.Pkg() != p.Type || recv == nil || !nativeJSONModuleLocalOwner(recv.Type(), p.Type) || 
		name == nil || !types.Identical(name.Type(), types.Typ[types.String]) || meta == nil {
		return nil
	}
	opts, _ := meta.Type().(*types.Map)
	if opts == nil || !types.Identical(opts.Key(), types.Typ[types.String]) || !exactRecursiveEmptyInterface(opts.Elem()) {
		return nil
	}
	q := &nativeJSONModuleSource{pkg:p, body:d, method:m, ops:o}
	b := d.Body.List
	l := nativeCLIProcessShort(b[0], 2)
	open := nativeCLIProcessShort(b[2], 2)
	if l == nil || open == nil {
		return nil
	}
	path, le := nativeInputDef(p, l.Lhs[0]), nativeInputDef(p, l.Lhs[1])
	q.lookup = nativeCLIProcessMethod(p, l.Rhs[0], recv, o.lookup, 3)
	if path == nil || q.lookup == nil || q.lookup.Ellipsis.IsValid() || 
		nativeInputUse(p, q.lookup.Args[0]) != name || !nativeJSONModuleString(p, q.lookup.Args[1], ".json") || 
		nativeInputUse(p, q.lookup.Args[2]) != meta || !nativeJSONModuleReturnError(p, b[1], le) {
		return nil
	}
	q.file = nativeInputDef(p, open.Lhs[0])
	q.open, _ = ast.Unparen(open.Rhs[0]).(*ast.CallExpr)
	if q.file == nil || q.open == nil || !nativeCLIProcessImportFunction(p, q.open, o.open, 1) || 
		!nativeJSONModuleStockPkg(p, q.open.Fun, o.open, "os", "Open") || nativeInputUse(p, q.open.Args[0]) != path || 
		nativeInputUse(p, open.Lhs[1]) != le || !nativeJSONModuleReturnError(p, b[3], le) {
		return nil
	}
	q.deferClose, _ = b[4].(*ast.DeferStmt)
	if q.deferClose == nil || nativeCLIProcessMethod(p, q.deferClose.Call, q.file, o.close, 0) == nil || 
		!nativeJSONModuleMethod(q.file, o.close, "os", "File", "Close") || q.deferClose.Call.Ellipsis.IsValid() {
		return nil
	}
	a := nativeCLIProcessShort(b[5], 1)
	x := nativeCLIProcessShort(b[6], 1)
	if a == nil || x == nil {
		return nil
	}
	q.vals = nativeInputDef(p, a.Lhs[0])
	q.root, _ = ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
	q.decoder = nativeInputDef(p, x.Lhs[0])
	q.newDecoder, _ = ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
	if q.vals == nil || !types.Identical(q.vals.Type(), types.NewSlice(types.Universe.Lookup("any").Type())) || 
		q.root == nil || len(q.root.Elts) != 0 || !types.Identical(p.Info.TypeOf(q.root), q.vals.Type()) || 
		q.decoder == nil || !nativeCLIProcessImportFunction(p, q.newDecoder, o.decoder, 1) || 
		!nativeJSONModuleStockPkg(p, q.newDecoder.Fun, o.decoder, "encoding/json", "NewDecoder") || 
		nativeInputUse(p, q.newDecoder.Args[0]) != q.file {
		return nil
	}
	q.useNumber = nativeCLIProcessMethod(p, nativeCLIProcessExpr(b[7]), q.decoder, o.useNumber, 0)
	loop, _ := b[8].(*ast.ForStmt)
	ret, _ := b[9].(*ast.ReturnStmt)
	if q.useNumber == nil || !nativeJSONModuleMethod(q.decoder, o.useNumber, "encoding/json", "Decoder", "UseNumber") || q.useNumber.Ellipsis.IsValid() || 
		loop == nil || loop.Init != nil || loop.Cond != nil || loop.Post != nil || len(loop.Body.List) != 3 || 
		ret == nil || len(ret.Results) != 2 || nativeInputUse(p, ret.Results[0]) != q.vals || 
		!nativeCLIProcessBuiltin(p, ret.Results[1], "nil") {
		return nil
	}
	body := loop.Body.List
	dcl, _ := body[0].(*ast.DeclStmt)
	if dcl == nil {
		return nil
	}
	decl, _ := dcl.Decl.(*ast.GenDecl)
	if decl == nil || decl.Tok != token.VAR || len(decl.Specs) != 1 {
		return nil
	}
	val, _ := decl.Specs[0].(*ast.ValueSpec)
	if val == nil || len(val.Names) != 1 || len(val.Values) != 0 || val.Type == nil {
		return nil
	}
	q.value = nativeInputDef(p, val.Names[0])
	problem, _ := body[1].(*ast.IfStmt)
	if q.value == nil || !exactRecursiveEmptyInterface(q.value.Type()) || problem == nil || 
		problem.Else != nil || len(problem.Body.List) != 5 {
		return nil
	}
	trial := nativeCLIProcessShort(problem.Init, 1)
	if trial == nil {
		return nil
	}
	parseErr := nativeInputDef(p, trial.Lhs[0])
	q.decode = nativeCLIProcessMethod(p, trial.Rhs[0], q.decoder, o.decode, 1)
	if parseErr == nil || !goError(parseErr.Type()) || !nativeCLIProcessNotNil(p, problem.Cond, parseErr) || 
		q.decode == nil || !nativeJSONModuleMethod(q.decoder, o.decode, "encoding/json", "Decoder", "Decode") || q.decode.Ellipsis.IsValid() {
		return nil
	}
	addr, _ := ast.Unparen(q.decode.Args[0]).(*ast.UnaryExpr)
	steps := problem.Body.List
	end, _ := steps[0].(*ast.IfStmt)
	if addr == nil || addr.Op != token.AND || nativeInputUse(p, addr.X) != q.value || 
		end == nil || end.Init != nil || end.Else != nil || len(end.Body.List) != 1 || 
		!nativeCLIProcessSimpleBranch(end.Body.List[0], token.BREAK) {
		return nil
	}
	q.eofCompare, _ = ast.Unparen(end.Cond).(*ast.BinaryExpr)
	if q.eofCompare == nil || q.eofCompare.Op != token.EQL || nativeInputUse(p, q.eofCompare.X) != parseErr || 
		!nativeJSONModuleStockPkg(p, q.eofCompare.Y, o.eof, "io", "EOF") {
		return nil
	}
	rewind, _ := steps[1].(*ast.IfStmt)
	snapshot := nativeCLIProcessShort(steps[2], 2)
	if rewind == nil || rewind.Else != nil || len(rewind.Body.List) != 1 || snapshot == nil {
		return nil
	}
	assign := nativeCLIProcessShort(rewind.Init, 2)
	if assign == nil {
		return nil
	}
	blank := nativeInputIdent(assign.Lhs[0])
	seekErr := nativeInputDef(p, assign.Lhs[1])
	q.reset = nativeCLIProcessMethod(p, assign.Rhs[0], q.file, o.seek, 2)
	if blank == nil || blank.Name != "_" || seekErr == nil || !goError(seekErr.Type()) || q.reset == nil || 
		!nativeJSONModuleMethod(q.file, o.seek, "os", "File", "Seek") || q.reset.Ellipsis.IsValid() || 
		!nativeJSONModuleZero(p, q.reset.Args[0]) || !nativeJSONModuleStockPkg(p, q.reset.Args[1], o.seekStart, "io", "SeekStart") || 
		!nativeCLIProcessNotNil(p, rewind.Cond, seekErr) || !nativeJSONModuleResult(p, rewind.Body.List[0], seekErr) {
		return nil
	}
	bytes := nativeInputDef(p, snapshot.Lhs[0])
	q.readAll, _ = ast.Unparen(snapshot.Rhs[0]).(*ast.CallExpr)
	if bytes == nil || !goBytes(bytes.Type()) || !nativeCLIProcessImportFunction(p, q.readAll, o.readAll, 1) || 
		!nativeJSONModuleStockPkg(p, q.readAll.Fun, o.readAll, "io", "ReadAll") || 
		nativeInputUse(p, q.readAll.Args[0]) != q.file || !nativeJSONModuleReturnError(p, steps[3], nativeInputDef(p, snapshot.Lhs[1])) {
		return nil
	}
	bad, _ := steps[4].(*ast.ReturnStmt)
	if bad == nil || len(bad.Results) != 2 || !nativeCLIProcessBuiltin(p, bad.Results[0], "nil") {
		return nil
	}
	q.cause, _ = ast.Unparen(bad.Results[1]).(*ast.UnaryExpr)
	if q.cause == nil || q.cause.Op != token.AND || !types.Identical(p.Info.TypeOf(q.cause), types.NewPointer(o.parseError)) {
		return nil
	}
	wrap, _ := ast.Unparen(q.cause.X).(*ast.CompositeLit)
	if wrap == nil || len(wrap.Elts) != 3 || nativeInputUse(p, wrap.Elts[0]) != path || nativeInputUse(p, wrap.Elts[2]) != parseErr {
		return nil
	}
	text, _ := ast.Unparen(wrap.Elts[1]).(*ast.CallExpr)
	if text == nil || text.Ellipsis.IsValid() || len(text.Args) != 1 || 
		!p.Info.Types[text.Fun].IsType() || !types.Identical(p.Info.TypeOf(text), types.Typ[types.String]) || 
		nativeInputUse(p, text.Args[0]) != bytes {
		return nil
	}
	push, _ := body[2].(*ast.AssignStmt)
	if push == nil || push.Tok != token.ASSIGN || len(push.Lhs) != 1 || len(push.Rhs) != 1 || 
		nativeInputUse(p, push.Lhs[0]) != q.vals {
		return nil
	}
	q.append, _ = ast.Unparen(push.Rhs[0]).(*ast.CallExpr)
	if q.append == nil || q.append.Ellipsis.IsValid() || len(q.append.Args) != 2 || 
		!nativeCLIProcessBuiltin(p, q.append.Fun, "append") || nativeInputUse(p, q.append.Args[0]) != q.vals || 
		nativeInputUse(p, q.append.Args[1]) != q.value {
		return nil
	}
	return q
}

func nativeJSONModuleLocalOwner(t types.Type, p *types.Package) bool {
	ptr, _ := types.Unalias(t).(*types.Pointer)
	if ptr == nil { return false }
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() != p || n.Obj().Parent() != p.Scope() || n.Obj().Exported() { return false }
	_, record := n.Underlying().(*types.Struct)
	return record
}

func nativeJSONModuleZero(p *Package, x ast.Expr) bool {
	v := p.Info.Types[x].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
}

func nativeJSONModuleString(p *Package, x ast.Expr, want string) bool {
	v := p.Info.Types[x].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == want
}

func nativeJSONModuleMethod(v *types.Var, fn *types.Func, path, owner, name string) bool {
	p := fn.Pkg()
	if p == nil || p.Path() != path || fn.Name() != name {
		return false
	}
	ty := p.Scope().Lookup(owner)
	if ty == nil || !types.Identical(v.Type(), types.NewPointer(ty.Type())) {
		return false
	}
	m := types.NewMethodSet(v.Type()).Lookup(nil, name)
	return m != nil && m.Obj() == fn && len(m.Index()) == 1
}

type nativeJSONModuleAuthorities struct {
	lookup func(*Package, *ast.CallExpr, *types.Func) bool
	lease func(*Package, *types.Var, *ast.CallExpr, *ast.DeferStmt, *ast.CallExpr, *ast.CallExpr) bool
	numbered func(*Package, *types.Var, *types.Var, *types.Var, *ast.CallExpr, *ast.CallExpr, *ast.CallExpr) bool
	eof func(*Package, *ast.BinaryExpr, *types.Var) bool
	array func(*Package, *types.Var, *ast.CompositeLit, *ast.CallExpr) bool
	cause func(*Package, *ast.UnaryExpr, *types.Named) bool
}

type preparedNativeJSONModule struct {
	compiler *Compiler
	start *closedPackageInitPlan
	io *preparedNativeCommandIOCommit
	source *nativeJSONModuleSource
}

func (q *nativeJSONModuleSource) finish(e Emitter, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	a nativeJSONModuleAuthorities,
) *preparedNativeJSONModule {
	c := e.c
	if q == nil || c == nil || init == nil || c.closedPackageInit != init || init.stockTestOnly || 
		c.pkgs[q.pkg.ImportPath] != q.pkg || e.p != q.pkg || !e.production() || e.genericName != "" || 
		io == nil || io.init != init || io.prepare == nil || io.prepare.compiler != c || 
		io.decoder == nil || c.liveLogicalInput != io.decoder || io.process == nil || 
		a.lookup == nil || a.lease == nil || a.numbered == nil || a.eof == nil || a.array == nil || a.cause == nil || 
		!a.lookup(q.pkg, q.lookup, q.ops.lookup) || 
		!a.lease(q.pkg, q.file, q.open, q.deferClose, q.reset, q.readAll) || 
		!a.numbered(q.pkg, q.file, q.decoder, q.value, q.newDecoder, q.useNumber, q.decode) || 
		!a.eof(q.pkg, q.eofCompare, q.ops.eof) || 
		!a.array(q.pkg, q.vals, q.root, q.append) || !a.cause(q.pkg, q.cause, q.ops.parseError) {
		return nil
	}
	return &preparedNativeJSONModule{c, init, io, q}
}

type nativeJSONModuleRenderers struct {
	lookup func(*ast.CallExpr, string, string, string) string
	open func(*ast.CallExpr, string) string
	close func(*ast.DeferStmt, string) string
	decoder func(*ast.CallExpr, string) string
	useNumber func(*ast.CallExpr, string) string
	decode func(*ast.CallExpr, string) string
	eof func(*ast.BinaryExpr, string) string
	seek func(*ast.CallExpr, string) string
	load func(*ast.CallExpr, string) string
	append func(*ast.CallExpr, string, string) string
	cause func(*ast.UnaryExpr, string, string, string) string
}

func (q *preparedNativeJSONModule) renderBody(e Emitter, d *ast.FuncDecl, loader, name, meta string,
	r nativeJSONModuleRenderers,
) string {
	if q == nil || e.c != q.compiler || e.p != q.source.pkg || e.c.closedPackageInit != q.start || 
		e.c.liveLogicalInput != q.io.decoder || !e.production() || e.genericName != "" || d != q.source.body || 
		loader == "" || name == "" || meta == "" || r.lookup == nil || r.open == nil || r.close == nil || 
		r.decoder == nil || r.useNumber == nil || r.decode == nil || r.eof == nil || r.seek == nil || 
		r.load == nil || r.append == nil || r.cause == nil {
		return ""
	}
	s := q.source
	const (
		l = "_g_module_loader"
		n = "_g_module_name"
		m = "_g_module_meta"
		p = "_g_module_path"
		f = "_g_module_file"
		j = "_g_module_decoder"
		x = "_g_module_decode_error"
		t = "_g_module_text"
		a = "_g_module_values"
		v = "_g_module_decoded"
	)
	qrender := []struct{k, arg, body string}{
		{"lookup", l+", "+n+", "+m, r.lookup(s.lookup, l, n, m)},
		{"open", p, r.open(s.open, p)},
		{"close", f, r.close(s.deferClose, f)},
		{"decoder", f, r.decoder(s.newDecoder, f)},
		{"use_number", j, r.useNumber(s.useNumber, j)},
		{"decode", j, r.decode(s.decode, j)},
		{"is_eof", x, r.eof(s.eofCompare, x)},
		{"seek_start", f, r.seek(s.reset, f)},
		{"read_all", f, r.load(s.readAll, f)},
		{"append", a+", "+v, r.append(s.append, a, v)},
		{"parse_error", p+", "+t+", "+x, r.cause(s.cause, p, t, x)},
	}
	var b strings.Builder
	b.WriteString("crate::go_json_module_loading::load(&("+loader+"), ("+name+"), ("+meta+
		"), crate::go_json_module_loading::ModuleJSONPorts { ")
	for _, x := range qrender {
		if x.body == "" {
			return ""
		}
		b.WriteString(x.k+": |"+x.arg+"| { "+x.body+" }, ")
	}
	b.WriteString("})")
	return b.String()
}
