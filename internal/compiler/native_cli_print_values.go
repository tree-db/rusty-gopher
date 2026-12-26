package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type nativeCLIPrintOperations struct {
	next, create, write                  *types.Func
	out, yaml, separator, raw0, join     *types.Var
	status                               *types.Var
	falsy, success                       *types.Const
}

type nativeCLIPrintSource struct {
	pkg     *Package
	method  *types.Func
	decl    *ast.FuncDecl
	recv    *types.Var
	plan    *privateMarshalPlan
	ops     nativeCLIPrintOperations
	next, create, dispatch *ast.CallExpr
	errorValue *ast.TypeAssertExpr
	writes [3]*ast.CallExpr
	outputs [4]ast.Expr
	flags [6]*ast.SelectorExpr // read separator, write separator, read YAML twice, raw0, join
	statusRead *ast.SelectorExpr
	exitAssign [2]*ast.AssignStmt
	exitValues [2]*ast.UnaryExpr
}

func nativeCLIPrintNegated(x ast.Expr) ast.Expr {
	n, _ := ast.Unparen(x).(*ast.UnaryExpr)
	if n == nil || n.Op != token.NOT {
		return nil
	}
	return n.X
}

func nativeCLIPrintBlock(s ast.Stmt) ast.Stmt {
	b, _ := s.(*ast.BlockStmt)
	if b == nil || len(b.List) != 1 {
		return nil
	}
	return b.List[0]
}

func nativeCLIPrintField(p *Package, x ast.Expr, recv, field *types.Var) *ast.SelectorExpr {
	if !nativeCLIProcessField(p, x, recv, field) {
		return nil
	}
	return ast.Unparen(x).(*ast.SelectorExpr)
}

func nativeCLIPrintByteArgument(p *Package, x ast.Expr, value string) bool {
	if x == nil || !nativeCLIProcessBytes(p.Info.TypeOf(x)) {
		return false
	}
	if len(value) == 1 {
		lit, _ := ast.Unparen(x).(*ast.CompositeLit)
		if lit == nil || len(lit.Elts) != 1 {
			return false
		}
		k := p.Info.Types[lit.Elts[0]].Value
		if k == nil || k.Kind() != constant.Int {
			return false
		}
		n, ok := constant.Uint64Val(k)
		return ok && n == uint64(value[0])
	}
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || 
		!p.Info.Types[call.Fun].IsType() || !nativeCLIProcessBytes(p.Info.TypeOf(call.Fun)) {
		return false
	}
	v := p.Info.Types[call.Args[0]].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == value
}

func nativeCLIPrintWrite(p *Package, s ast.Stmt, recv *types.Var, o nativeCLIPrintOperations, value string) (*ast.CallExpr, ast.Expr) {
	call := nativeCLIProcessOutput(p, nativeCLIProcessExpr(s), recv, o.out, o.write)
	if call == nil || !nativeCLIPrintByteArgument(p, call.Args[0], value) {
		return nil, nil
	}
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return call, sel.X
}

func nativeCLIPrintExitResult(p *Package, s ast.Stmt, recv, status *types.Var, k *types.Const) (*ast.AssignStmt, *ast.UnaryExpr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || k == nil || 
		k.Pkg() != p.Type || k.Parent() != p.Type.Scope() || !nativeCLIProcessField(p, a.Lhs[0], recv, status) {
		return nil, nil
	}
	addr, _ := ast.Unparen(a.Rhs[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND || !goError(status.Type()) {
		return nil, nil
	}
	lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	ptr, _ := p.Info.TypeOf(addr).(*types.Pointer)
	if lit == nil || ptr == nil || !types.AssignableTo(ptr, status.Type()) || 
		!types.Identical(p.Info.TypeOf(lit), ptr.Elem()) || len(lit.Elts) != 1 {
		return nil, nil
	}
	nominal, _ := ptr.Elem().(*types.Named)
	if nominal == nil || nominal.Obj().Pkg() != p.Type || nominal.Obj().Parent() != p.Type.Scope() {
		return nil, nil
	}
	record, _ := nominal.Underlying().(*types.Struct)
	id := nativeInputIdent(lit.Elts[0])
	if record == nil || record.NumFields() != 1 || id == nil || p.Info.Uses[id] != k || 
		!types.AssignableTo(k.Type(), record.Field(0).Type()) {
		return nil, nil
	}
	return a, addr
}

// Match the complete original loop before a private body can be rendered.
// In particular, the mode flags remain live fields of this receiver; a
// result may change the outcome state only after its own Marshal succeeds.
func prepareNativeCLIPrintValues(p *Package, d *ast.FuncDecl, owner *nativeCLIProcessSource,
	m *privateMarshalPlan, o nativeCLIPrintOperations,
) *nativeCLIPrintSource {
	if p == nil || p.Type == nil || p.Info == nil || d == nil || d.Name == nil || d.Recv == nil || 
		d.Type == nil || d.Type.Params == nil || len(d.Recv.List) != 1 || len(d.Recv.List[0].Names) != 1 || 
		len(d.Type.Params.List) != 1 || len(d.Type.Params.List[0].Names) != 1 || d.Body == nil || len(d.Body.List) != 3 || 
		owner == nil || owner.pkg != p || owner.ops.halt == nil || m == nil || m.pkg != p || 
		o.next == nil || o.create == nil || o.write == nil || o.out == nil || !privateMarshalWriter(o.out.Type()) || 
		o.status == nil || o.falsy == nil || o.success == nil || o.falsy == o.success {
		return nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	recv := nativeInputDef(p, d.Recv.List[0].Names[0])
	iter := nativeInputDef(p, d.Type.Params.List[0].Names[0])
	core := owner.ops.halt.Obj().Pkg()
	if f == nil || f != owner.ops.print || f.Pkg() != p.Type || core == nil || recv == nil || iter == nil || 
		!nativeCLIProcessPlainIter(core, iter.Type(), o.next) || privateMarshalDirectPtr(recv.Type(), p.Type) == nil {
		return nil
	}
	sig, _ := f.Type().(*types.Signature)
	methodSet := types.NewMethodSet(o.out.Type()).Lookup(nil, "Write")
	if sig == nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Params().At(0) != iter || 
		sig.Recv() != recv || sig.Results().Len() != 1 || !goError(sig.Results().At(0).Type()) || 
		methodSet == nil || methodSet.Obj() != o.write || m.factories[o.create] == nil {
		return nil
	}
	seen := map[*types.Var]bool{o.out: true, o.status: true}
	for _, k := range []*types.Var{o.yaml, o.separator, o.raw0, o.join} {
		if k == nil || seen[k] || !types.Identical(k.Type(), types.Typ[types.Bool]) {
			return nil
		}
		seen[k] = true
	}
	b := d.Body.List
	start := nativeCLIProcessShort(b[0], 1)
	loop, _ := b[1].(*ast.ForStmt)
	if start == nil || loop == nil || loop.Init != nil || loop.Cond != nil || loop.Post != nil || 
		len(loop.Body.List) != 7 || !nativeCLIProcessBuiltin(p, nativeCLIProcessPlainReturn(b[2]), "nil") {
		return nil
	}
	marshal := nativeInputDef(p, start.Lhs[0])
	create := nativeCLIProcessMethod(p, start.Rhs[0], recv, o.create, 0)
	if marshal == nil || !m.typeIs(marshal.Type()) || create == nil || create.Ellipsis.IsValid() {
		return nil
	}
	q := &nativeCLIPrintSource{pkg:p, method:f, decl:d, recv:recv, plan:m, ops:o, create:create}
	x := loop.Body.List
	pull := nativeCLIProcessShort(x[0], 2)
	if pull == nil {
		return nil
	}
	v, ok := nativeInputDef(p, pull.Lhs[0]), nativeInputDef(p, pull.Lhs[1])
	q.next = nativeCLIProcessMethod(p, pull.Rhs[0], iter, o.next, 0)
	end, _ := x[1].(*ast.IfStmt)
	if v == nil || ok == nil || !exactRecursiveEmptyInterface(v.Type()) || !types.Identical(ok.Type(), types.Typ[types.Bool]) || 
		q.next == nil || q.next.Ellipsis.IsValid() || end == nil || end.Init != nil || end.Else != nil || 
		nativeInputUse(p, nativeCLIPrintNegated(end.Cond)) != ok || len(end.Body.List) != 1 || 
		!nativeCLIProcessSimpleBranch(end.Body.List[0], token.BREAK) {
		return nil
	}
	failed, _ := x[2].(*ast.IfStmt)
	assert, err := nativeCLIProcessAssertion(p, failed, v, types.Universe.Lookup("error").Type())
	if assert == nil || err == nil || len(failed.Body.List) != 1 || 
		nativeInputUse(p, nativeCLIProcessPlainReturn(failed.Body.List[0])) != err {
		return nil
	}
	q.errorValue = assert
	sep, _ := x[3].(*ast.IfStmt)
	if sep == nil || sep.Init != nil || len(sep.Body.List) != 1 {
		return nil
	}
	q.flags[0] = nativeCLIPrintField(p, sep.Cond, recv, o.separator)
	q.writes[0], q.outputs[0] = nativeCLIPrintWrite(p, sep.Body.List[0], recv, o, "---\n")
	update, _ := nativeCLIPrintBlock(sep.Else).(*ast.AssignStmt)
	if q.flags[0] == nil || q.writes[0] == nil || update == nil || update.Tok != token.ASSIGN || 
		len(update.Lhs) != 1 || len(update.Rhs) != 1 {
		return nil
	}
	q.flags[1] = nativeCLIPrintField(p, update.Lhs[0], recv, o.separator)
	q.flags[2] = nativeCLIPrintField(p, update.Rhs[0], recv, o.yaml)
	if q.flags[1] == nil || q.flags[2] == nil {
		return nil
	}
	encoded, _ := x[4].(*ast.IfStmt)
	if encoded == nil || encoded.Else != nil || len(encoded.Body.List) != 1 {
		return nil
	}
	result := nativeCLIProcessShort(encoded.Init, 1)
	if result == nil {
		return nil
	}
	cause := nativeInputDef(p, result.Lhs[0])
	q.dispatch = nativeCLIProcessMethod(p, result.Rhs[0], marshal, m.method, 2)
	if cause == nil || !goError(cause.Type()) || q.dispatch == nil || q.dispatch.Ellipsis.IsValid() || 
		m.calls[q.dispatch] == nil || nativeInputUse(p, q.dispatch.Args[0]) != v || 
		!nativeCLIProcessNotNil(p, encoded.Cond, cause) || 
		nativeInputUse(p, nativeCLIProcessPlainReturn(encoded.Body.List[0])) != cause {
		return nil
	}
	q.outputs[1] = nativeCLIPrintField(p, q.dispatch.Args[1], recv, o.out)
	exit, _ := x[5].(*ast.IfStmt)
	if q.outputs[1] == nil || exit == nil || exit.Init != nil || exit.Else != nil || len(exit.Body.List) != 1 {
		return nil
	}
	neq, _ := ast.Unparen(exit.Cond).(*ast.BinaryExpr)
	if neq == nil || neq.Op != token.NEQ || !nativeCLIProcessBuiltin(p, neq.Y, "nil") {
		return nil
	}
	q.statusRead = nativeCLIPrintField(p, neq.X, recv, o.status)
	resultClass, _ := exit.Body.List[0].(*ast.IfStmt)
	if q.statusRead == nil || resultClass == nil || resultClass.Init != nil || len(resultClass.Body.List) != 1 {
		return nil
	}
	either, _ := ast.Unparen(resultClass.Cond).(*ast.BinaryExpr)
	if either == nil || either.Op != token.LOR || 
		!nativeCLIPrintEquals(p, either.X, v, "nil") || !nativeCLIPrintEquals(p, either.Y, v, "false") {
		return nil
	}
	q.exitAssign[0], q.exitValues[0] = nativeCLIPrintExitResult(p, resultClass.Body.List[0], recv, o.status, o.falsy)
	q.exitAssign[1], q.exitValues[1] = nativeCLIPrintExitResult(p, nativeCLIPrintBlock(resultClass.Else), recv, o.status, o.success)
	last, _ := x[6].(*ast.IfStmt)
	if q.exitAssign[0] == nil || q.exitAssign[1] == nil || 
		!types.Identical(p.Info.TypeOf(q.exitValues[0]), p.Info.TypeOf(q.exitValues[1])) || 
		last == nil || last.Init != nil || last.Else != nil || len(last.Body.List) != 1 {
		return nil
	}
	q.flags[3] = nativeCLIPrintField(p, nativeCLIPrintNegated(last.Cond), recv, o.yaml)
	raw, _ := last.Body.List[0].(*ast.IfStmt)
	if q.flags[3] == nil || raw == nil || raw.Init != nil || len(raw.Body.List) != 1 {
		return nil
	}
	q.flags[4] = nativeCLIPrintField(p, raw.Cond, recv, o.raw0)
	q.writes[1], q.outputs[2] = nativeCLIPrintWrite(p, raw.Body.List[0], recv, o, "\x00")
	join, _ := raw.Else.(*ast.IfStmt)
	if q.flags[4] == nil || q.writes[1] == nil || join == nil || join.Init != nil || join.Else != nil || len(join.Body.List) != 1 {
		return nil
	}
	q.flags[5] = nativeCLIPrintField(p, nativeCLIPrintNegated(join.Cond), recv, o.join)
	q.writes[2], q.outputs[3] = nativeCLIPrintWrite(p, join.Body.List[0], recv, o, "\n")
	if q.flags[5] == nil || q.writes[2] == nil {
		return nil
	}
	return q
}

func nativeCLIPrintEquals(p *Package, x ast.Expr, v *types.Var, literal string) bool {
	e, _ := ast.Unparen(x).(*ast.BinaryExpr)
	return e != nil && e.Op == token.EQL && nativeInputUse(p, e.X) == v && nativeCLIProcessBuiltin(p, e.Y, literal)
}

func nativeCLIProcessPlainIter(core *types.Package, t types.Type, next *types.Func) bool {
	obj := core.Scope().Lookup("Iter")
	if obj == nil || !types.Identical(obj.Type(), t) {
		return false
	}
	m := types.NewMethodSet(t).Lookup(nil, "Next")
	sig, _ := next.Type().(*types.Signature)
	return m != nil && m.Obj() == next && sig != nil && !sig.Variadic() && sig.Params().Len() == 0 && 
		sig.Results().Len() == 2 && exactRecursiveEmptyInterface(sig.Results().At(0).Type()) && 
		types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool])
}

// Each authority is an actual free-standing output, iterator, flag, or
// nominal-error provider for these exact physical sites, not an ABI name.
type nativeCLIPrintAuthorities struct {
	next func(*Package, *ast.CallExpr, *types.Func) bool
	errorValue func(*Package, *ast.TypeAssertExpr) bool
	mode func(*Package, *ast.SelectorExpr, bool) bool
	status func(*Package, *ast.SelectorExpr, [2]*ast.AssignStmt, [2]*ast.UnaryExpr) bool
}

type preparedNativeCLIPrint struct {
	compiler *Compiler
	init *closedPackageInitPlan
	io *preparedNativeCommandIOCommit
	out *preparedNativeProcessOutputFields
	writers *preparedNativeCLIMarshalWriterBodies
	source *nativeCLIPrintSource
	call *ast.CallExpr
}

func (q *nativeCLIPrintSource) finish(c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	out *preparedNativeProcessOutputFields, owner *nativeCLIProcessSource,
	writers *preparedNativeCLIMarshalWriterBodies, a nativeCLIPrintAuthorities,
) *preparedNativeCLIPrint {
	return q.finishWithWriterOrigin(c,init,io,out,owner,writers,a,false)
}

// Readiness for the same live origin before any command startup flag
// or Writer is installed. renderBody and ownsCall remain installed-only.
func (q *nativeCLIPrintSource) finishPrepared(c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	out *preparedNativeProcessOutputFields, owner *nativeCLIProcessSource,
	writers *preparedNativeCLIMarshalWriterBodies, a nativeCLIPrintAuthorities,
) *preparedNativeCLIPrint {
	return q.finishWithWriterOrigin(c,init,io,out,owner,writers,a,true)
}

func (q *nativeCLIPrintSource) finishWithWriterOrigin(c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	out *preparedNativeProcessOutputFields, owner *nativeCLIProcessSource,
	writers *preparedNativeCLIMarshalWriterBodies, a nativeCLIPrintAuthorities, precommit bool,
) *preparedNativeCLIPrint {
	if q == nil || q.pkg == nil || c == nil || init == nil || init.stockTestOnly || owner == nil || owner.pkg != q.pkg || owner.print == nil ||
		owner.ops.print != q.method || c.pkgs[q.pkg.ImportPath] != q.pkg ||
		io == nil || io.init != init || io.prepare == nil || io.prepare.compiler != c ||
		io.process == nil || out == nil || out.process != io.process || writers == nil || writers.origin == nil ||
		writers.origin.io != io || writers.origin.source == nil || writers.origin.source.process != out ||
		writers.origin.print != q || a.next == nil || a.errorValue == nil || a.mode == nil || a.status == nil {
		return nil
	}
	if precommit {
		if !out.samePrepared(c,init,io) || !writers.matchesPrepared(c,init,q.pkg) { return nil }
	} else if c.closedPackageInit != init || !out.sameInstalled(c,init) || !writers.matches(c,init,q.pkg) {
		return nil
	}
	if !a.next(q.pkg, q.next, q.ops.next) || !a.errorValue(q.pkg, q.errorValue) ||
		!writers.origin.ownsDispatch(q.pkg, q.plan, q.create, q.dispatch) || !a.status(q.pkg,q.statusRead,q.exitAssign,q.exitValues) {
		return nil
	}
	for i, flag := range q.flags {
		if !a.mode(q.pkg, flag, i == 1) {
			return nil
		}
	}
	for _, v := range q.outputs {
		if !out.ownsOutputRead(q.pkg, v, q.recv, borrowedProcessStdout) {
			return nil
		}
	}
	for _, v := range q.writes {
		if !writers.origin.ownsPrintDiscard(q.pkg, v, q.ops.write) {
			return nil
		}
	}
	return &preparedNativeCLIPrint{c, init, io, out, writers, q, owner.print}
}

func (p *preparedNativeCLIPrint) ownsCall(c *Compiler, init *closedPackageInitPlan, pkg *Package,
	call *ast.CallExpr, method *types.Func,
) bool {
	return p != nil && p.compiler == c && p.init == init && p.out.sameInstalled(c, init) && 
		p.source.pkg == pkg && p.writers.matches(c, init, pkg) &&
		p.call == call && p.source.method == method
}

func (p *preparedNativeCLIPrint) ownsPreparedCall(c *Compiler, init *closedPackageInitPlan, pkg *Package,
	call *ast.CallExpr, method *types.Func,
) bool {
	return p != nil && p.compiler == c && p.init == init && p.source != nil && p.source.pkg == pkg &&
		p.out != nil && p.out.samePrepared(c,init,p.io) && p.writers.matchesPrepared(c,init,pkg) &&
		p.call == call && p.source.method == method
}

type nativeCLIRawMarshalSource struct {
	pkg *Package
	decl *ast.FuncDecl
	method *types.Func
	owner *types.Named
	plan *privateMarshalPlan
	recv, writer *types.Var
	stringValue *ast.TypeAssertExpr
	checkNul *ast.SelectorExpr
	nul, problem, write, forward *ast.CallExpr
	fallback *ast.SelectorExpr
}

func prepareNativeCLIRawMarshal(p *Package, d *ast.FuncDecl, m *privateMarshalPlan,
	owner *types.Named, mode, field *types.Var, contains, format, write *types.Func,
) *nativeCLIRawMarshalSource {
	if p == nil || p.Info == nil || p.Type == nil || m == nil || m.pkg != p || owner == nil || 
		mode == nil || !types.Identical(mode.Type(), types.Typ[types.Bool]) || 
		field == nil || m.fields[field] != owner || !m.typeIs(field.Type()) || 
		d == nil || d.Name == nil || d.Recv == nil || len(d.Recv.List) != 1 || len(d.Recv.List[0].Names) != 1 || 
		d.Type == nil || d.Type.Params == nil || len(d.Type.Params.List) != 2 || 
		len(d.Type.Params.List[0].Names) != 1 || len(d.Type.Params.List[1].Names) != 1 || 
		d.Body == nil || len(d.Body.List) != 2 || contains == nil || contains.Pkg() == nil || 
		contains.Pkg().Path() != "strings" || contains.Name() != "ContainsRune" || 
		format == nil || format.Pkg() == nil || format.Pkg().Path() != "fmt" || format.Name() != "Errorf" || write == nil {
		return nil
	}
	method, _ := p.Info.Defs[d.Name].(*types.Func)
	recv := nativeInputDef(p, d.Recv.List[0].Names[0])
	value := nativeInputDef(p, d.Type.Params.List[0].Names[0])
	out := nativeInputDef(p, d.Type.Params.List[1].Names[0])
	if method == nil || m.receivers[owner] != method || recv == nil || !types.Identical(recv.Type(), types.NewPointer(owner)) || 
		value == nil || !exactRecursiveEmptyInterface(value.Type()) || out == nil || !privateMarshalWriter(out.Type()) {
		return nil
	}
	writeDef := types.NewMethodSet(out.Type()).Lookup(nil, "Write")
	if writeDef == nil || writeDef.Obj() != write {
		return nil
	}
	head, _ := d.Body.List[0].(*ast.IfStmt)
	cast, text := nativeCLIProcessAssertion(p, head, value, types.Typ[types.String])
	if cast == nil || text == nil || len(head.Body.List) != 3 {
		return nil
	}
	reject, _ := head.Body.List[0].(*ast.IfStmt)
	if reject == nil || reject.Init != nil || reject.Else != nil || len(reject.Body.List) != 1 {
		return nil
	}
	and, _ := ast.Unparen(reject.Cond).(*ast.BinaryExpr)
	if and == nil || and.Op != token.LAND {
		return nil
	}
	q := &nativeCLIRawMarshalSource{pkg:p, decl:d, method:method, owner:owner, plan:m, recv:recv, writer:out, stringValue:cast}
	q.checkNul = nativeCLIPrintField(p, and.X, recv, mode)
	q.nul, _ = ast.Unparen(and.Y).(*ast.CallExpr)
	q.problem, _ = ast.Unparen(nativeCLIProcessPlainReturn(reject.Body.List[0])).(*ast.CallExpr)
	if q.checkNul == nil || !nativeCLIProcessImportFunction(p, q.nul, contains, 2) || 
		nativeInputUse(p, q.nul.Args[0]) != text || !nativeCLIProcessImportFunction(p, q.problem, format, 2) || 
		nativeInputUse(p, q.problem.Args[1]) != text {
		return nil
	}
	ch, message := p.Info.Types[q.nul.Args[1]].Value, p.Info.Types[q.problem.Args[0]].Value
	if ch == nil || ch.Kind() != constant.Int || constant.Sign(ch) != 0 || 
		message == nil || message.Kind() != constant.String || 
		constant.StringVal(message) != "cannot output a string containing NUL character: %q" {
		return nil
	}
	result := nativeCLIProcessShort(head.Body.List[1], 2)
	if result == nil {
		return nil
	}
	blank := nativeInputIdent(result.Lhs[0])
	err := nativeInputDef(p, result.Lhs[1])
	q.write = nativeCLIProcessMethod(p, result.Rhs[0], out, write, 1)
	if blank == nil || blank.Name != "_" || err == nil || !goError(err.Type()) || 
		nativeInputUse(p, nativeCLIProcessPlainReturn(head.Body.List[2])) != err || 
		q.write == nil || q.write.Ellipsis.IsValid() {
		return nil
	}
	bytes, _ := ast.Unparen(q.write.Args[0]).(*ast.CallExpr)
	if bytes == nil || bytes.Ellipsis.IsValid() || len(bytes.Args) != 1 || !p.Info.Types[bytes.Fun].IsType() || 
		!nativeCLIProcessBytes(p.Info.TypeOf(bytes.Fun)) || nativeInputUse(p, bytes.Args[0]) != text {
		return nil
	}
	q.forward, _ = ast.Unparen(nativeCLIProcessPlainReturn(d.Body.List[1])).(*ast.CallExpr)
	sel := m.calls[q.forward]
	if q.forward == nil || sel == nil || q.forward.Ellipsis.IsValid() || len(q.forward.Args) != 2 || 
		nativeInputUse(p, q.forward.Args[0]) != value || nativeInputUse(p, q.forward.Args[1]) != out {
		return nil
	}
	q.fallback = nativeCLIPrintField(p, sel.X, recv, field)
	if q.fallback == nil {
		return nil
	}
	return q
}

type nativeCLIRawMarshalAuthorities struct {
	value func(*Package, *ast.TypeAssertExpr) bool
	readMode func(*Package, *ast.SelectorExpr) bool
	nul func(*Package, *ast.CallExpr) bool
	freshError func(*Package, *ast.CallExpr) bool
}

// Validate the original Raw body against its actual installed Writer
// origins, before closing the whole concrete body roster. This does not
// authorize emitting the body or assuming YAML is available.
func (q *nativeCLIRawMarshalSource) bodyReady(c *Compiler, init *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit, p *Package, owner *types.Named, method *types.Func,
	origins *installedNativeCLIMarshalWriterOrigins, a nativeCLIRawMarshalAuthorities,
) bool {
	if q == nil || c == nil || init == nil || init.stockTestOnly || p == nil || p != q.pkg || owner != q.owner || method != q.method ||
		c.pkgs[p.ImportPath] != p || io == nil || io.init != init || io.prepare == nil || 
		io.prepare.compiler != c || io.prepare.aux == nil || io.prepare.aux.pkg != p || io.process == nil || 
		!origins.matches(p) || origins.compiler != c || origins.init != init ||
		origins.io != io || origins.raw != q ||
		a.value == nil || a.readMode == nil || a.nul == nil || a.freshError == nil {
		return false
	}
	return a.value(p, q.stringValue) && a.readMode(p, q.checkNul) && a.nul(p, q.nul) && 
		a.freshError(p, q.problem) && origins.ownsWrite(p, q.writer, q.write) &&
		origins.ownsFallback(p, q.plan, q.fallback, q.forward, q.writer)
}

// Native emitters must lower these physical field and call sites after the
// readiness transaction. A rendered fragment may name only the provided
// closure argument, globals, and its own local bindings. In particular the
// discarded-result writer expressions must still call the original Write.
type nativeCLIPrintRenderers struct {
	next func(*ast.CallExpr, string) string
	create func(*ast.CallExpr, string) string
	writer func(ast.Expr, string) string
	discarded func(*ast.CallExpr, string) string
	boolean func(*ast.SelectorExpr, string) string
	setSeparator func(*ast.SelectorExpr, string, string) string
	hasStatus func(*ast.SelectorExpr, string) string
	setStatus func(*ast.AssignStmt, string) string
}

func (p *preparedNativeCLIPrint) renderBody(e Emitter, decl *ast.FuncDecl, cli, iter string,
	r nativeCLIPrintRenderers,
) string {
	if p == nil || e.c != p.compiler || e.p != p.source.pkg || decl != p.source.decl || cli == "" || iter == "" || 
		!p.out.sameInstalled(e.c, p.init) || !p.writers.matches(e.c, p.init, e.p) || r.next == nil || r.create == nil || r.writer == nil || 
		r.discarded == nil || r.boolean == nil || r.setSeparator == nil || r.hasStatus == nil || r.setStatus == nil {
		return ""
	}
	const receiver = "_g_live_print_cli"
	const cursor = "_g_live_print_iter"
	q := p.source
	type port struct {label, arg, body string}
	calls := []port{
		{"next", cursor, r.next(q.next, cursor)},
		{"create_marshaler", receiver, r.create(q.create, receiver)},
		{"stdout_at_marshal", receiver, r.writer(q.outputs[1], receiver)},
		{"write_separator", receiver, r.discarded(q.writes[0], receiver)},
		{"write_nul", receiver, r.discarded(q.writes[1], receiver)},
		{"write_lf", receiver, r.discarded(q.writes[2], receiver)},
		{"separator", receiver, r.boolean(q.flags[0], receiver)},
		{"set_separator", receiver+", _g_yaml", r.setSeparator(q.flags[1], receiver, "_g_yaml")},
		{"yaml_at_separator", receiver, r.boolean(q.flags[2], receiver)},
		{"yaml_at_terminator", receiver, r.boolean(q.flags[3], receiver)},
		{"raw0", receiver, r.boolean(q.flags[4], receiver)},
		{"join", receiver, r.boolean(q.flags[5], receiver)},
		{"tracks_exit_status", receiver, r.hasStatus(q.statusRead, receiver)},
		{"set_falsy_exit", receiver, r.setStatus(q.exitAssign[0], receiver)},
		{"set_success_exit", receiver, r.setStatus(q.exitAssign[1], receiver)},
	}
	var b strings.Builder
	b.WriteString("crate::go_cli_output::print_values(&("+cli+"), &("+iter+"), crate::go_cli_output::PrintPorts { ")
	for _, port := range calls {
		if port.body == "" {
			return ""
		}
		b.WriteString(port.label+": |"+port.arg+"| { "+port.body+" }, ")
	}
	b.WriteString("})")
	return b.String()
}

type nativeCLIRawMarshalRenderers struct {
	mode func(*ast.SelectorExpr, string) string
	nulError func(*ast.CallExpr, string) string
	fallback func(*ast.SelectorExpr, string) string
}

func (q *nativeCLIRawMarshalSource) renderBody(e Emitter, init *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit, decl *ast.FuncDecl, receiver, value, writer string,
	writers *preparedNativeCLIMarshalWriterBodies, r nativeCLIRawMarshalRenderers,
) string {
	if q == nil || decl != q.decl || receiver == "" || value == "" || writer == "" || 
		r.mode == nil || r.nulError == nil || r.fallback == nil || 
		!writers.matches(e.c, init, e.p) || writers.origin.raw != q || writers.origin.io != io {
		return ""
	}
	const owner = "_g_live_raw_owner"
	const str = "_g_live_raw_string"
	m := r.mode(q.checkNul, owner)
	problem := r.nulError(q.problem, str)
	fallback := r.fallback(q.fallback, owner)
	if m == "" || problem == "" || fallback == "" {
		return ""
	}
	return "crate::go_cli_output::raw_marshal(&("+receiver+"), ("+value+"), ("+writer+
		"), crate::go_cli_output::RawMarshalPorts { check_nul: |"+owner+"| { "+m+
		" }, actual_nul_error: |"+str+"| { "+problem+
		" }, retained_fallback: |"+owner+"| { "+fallback+" } })"
}
