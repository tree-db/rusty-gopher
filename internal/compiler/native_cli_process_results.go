package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The consumer of a command input and compiled filter is distinct from both
// iterators. This is the original outer loop, including the error that survives
// across later successful inputs and the Halt branch that stops input pulls.
type nativeCLIProcessOperations struct {
	next, run, print, haltValue, marshal, write, format *types.Func
	args, stderr *types.Var
	halt, printed *types.Named
}
type nativeCLIProcessSource struct {
	pkg *Package
	decl *ast.FuncDecl
	loop *ast.ForStmt
	ops nativeCLIProcessOperations
	next, run, print, haltValue, marshal *ast.CallExpr
	formats [2]*ast.CallExpr
	writes [3]*ast.CallExpr
	inputError, haltError, stringValue *ast.TypeAssertExpr
	printedError *ast.UnaryExpr
}

func nativeCLIProcessError(t types.Type) bool {
	return t != nil && types.Identical(t, types.Universe.Lookup("error").Type())
}

func nativeCLIProcessBuiltin(p *Package, x ast.Expr, name string) bool {
	id := nativeInputIdent(x)
	return id != nil && p.Info.Uses[id] == types.Universe.Lookup(name)
}

func nativeCLIProcessMethod(p *Package, x ast.Expr, receiver *types.Var, fn *types.Func, argc int) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || fn == nil || receiver == nil || len(call.Args) != argc {
		return nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || nativeInputUse(p, s.X) != receiver {
		return nil
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || m.Obj() != fn || !types.Identical(m.Recv(), receiver.Type()) {
		return nil
	}
	return call
}

func nativeCLIProcessField(p *Package, x ast.Expr, recv, field *types.Var) bool {
	n, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if n == nil || recv == nil || field == nil || nativeInputUse(p, n.X) != recv {
		return false
	}
	s := p.Info.Selections[n]
	return s != nil && s.Kind() == types.FieldVal && s.Indirect() && len(s.Index()) == 1 &&
		s.Obj() == field && types.Identical(s.Recv(), recv.Type())
}

func nativeCLIProcessOutput(p *Package, x ast.Expr, recv, field *types.Var, fn *types.Func) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || fn == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	y, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if y == nil || !nativeCLIProcessField(p, y.X, recv, field) {
		return nil
	}
	s := p.Info.Selections[y]
	if s == nil || s.Kind() != types.MethodVal || s.Obj() != fn || !types.Identical(s.Recv(), field.Type()) {
		return nil
	}
	return call
}

func nativeCLIProcessNotNil(p *Package, test ast.Expr, x *types.Var) bool {
	b, _ := ast.Unparen(test).(*ast.BinaryExpr)
	return b != nil && b.Op == token.NEQ && nativeInputUse(p, b.X) == x && nativeCLIProcessBuiltin(p, b.Y, "nil")
}

func nativeCLIProcessBytes(t types.Type) bool {
	s, _ := t.(*types.Slice)
	return s != nil && types.Identical(s.Elem(), types.Typ[types.Uint8])
}

func nativeCLIProcessExpr(s ast.Stmt) ast.Expr {
	x, _ := s.(*ast.ExprStmt)
	if x == nil {
		return nil
	}
	return x.X
}

func nativeCLIProcessSimpleBranch(s ast.Stmt, op token.Token) bool {
	b, _ := s.(*ast.BranchStmt)
	return b != nil && b.Tok == op && b.Label == nil
}

func nativeCLIProcessShort(s ast.Stmt, lhs int) *ast.AssignStmt {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != lhs || len(a.Rhs) != 1 {
		return nil
	}
	return a
}

func nativeCLIProcessAssertion(p *Package, s *ast.IfStmt, old *types.Var, want types.Type) (*ast.TypeAssertExpr, *types.Var) {
	if s == nil || s.Else != nil || want == nil {
		return nil, nil
	}
	a := nativeCLIProcessShort(s.Init, 2)
	if a == nil {
		return nil, nil
	}
	n, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	v, ok := nativeInputDef(p, a.Lhs[0]), nativeInputDef(p, a.Lhs[1])
	if n == nil || n.Type == nil || old == nil || nativeInputUse(p, n.X) != old ||
		v == nil || ok == nil || !types.Identical(p.Info.TypeOf(n.Type), want) ||
		!types.Identical(v.Type(), want) || !types.Identical(ok.Type(), types.Typ[types.Bool]) ||
		nativeInputUse(p, s.Cond) != ok {
		return nil, nil
	}
	return n, v
}

func nativeCLIProcessAssign(p *Package, s ast.Stmt, to, from *types.Var) bool {
	a, _ := s.(*ast.AssignStmt)
	return a != nil && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 &&
		to != nil && from != nil && nativeInputUse(p, a.Lhs[0]) == to && nativeInputUse(p, a.Rhs[0]) == from
}

func nativeCLIProcessImportFunction(p *Package, call *ast.CallExpr, fn *types.Func, arity int) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Scope().Lookup(fn.Name()) != fn || call == nil ||
		len(call.Args) != arity || call.Ellipsis.IsValid() {
		return false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || p.Info.Selections[s] != nil || p.Info.Uses[s.Sel] != fn {
		return false
	}
	b, _ := p.Info.Uses[nativeInputIdent(s.X)].(*types.PkgName)
	return b != nil && b.Imported() == fn.Pkg()
}

func nativeCLIProcessFormat(p *Package, s ast.Stmt, recv, field, err *types.Var, fn *types.Func) (*ast.CallExpr, *types.Const) {
	call, _ := ast.Unparen(nativeCLIProcessExpr(s)).(*ast.CallExpr)
	if !nativeCLIProcessImportFunction(p, call, fn, 4) || !nativeCLIProcessField(p, call.Args[0], recv, field) ||
		nativeInputUse(p, call.Args[3]) != err {
		return nil, nil
	}
	format := p.Info.Types[call.Args[1]].Value
	if format == nil || format.Kind() != constant.String || constant.StringVal(format) != "%s: %s\n" {
		return nil, nil
	}
	id := nativeInputIdent(call.Args[2])
	label, _ := p.Info.Uses[id].(*types.Const)
	if label == nil || label.Pkg() != p.Type || label.Parent() != p.Type.Scope() ||
		!types.Identical(types.Default(label.Type()), types.Typ[types.String]) {
		return nil, nil
	}
	return call, label
}

func nativeCLIProcessPlainReturn(s ast.Stmt) ast.Expr {
	r, _ := s.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	return r.Results[0]
}

func prepareNativeCLIProcessSource(p *Package, d *ast.FuncDecl, o nativeCLIProcessOperations) *nativeCLIProcessSource {
	sig, recv := nativeInputOwner(p, d)
	if sig == nil || recv == nil || sig.Params().Len() != 2 || sig.Variadic() || sig.Results().Len() != 1 ||
		!nativeCLIProcessError(sig.Results().At(0).Type()) || sig.Results().At(0).Name() != "" ||
		o.next == nil || o.run == nil || o.print == nil || o.haltValue == nil || o.marshal == nil ||
		o.write == nil || o.format == nil || o.args == nil || o.stderr == nil || o.halt == nil || o.printed == nil ||
		o.format.Pkg() == nil || o.format.Pkg().Path() != "fmt" || o.format.Name() != "Fprintf" ||
		nativeInputCanonical(o.stderr.Type(), "io", "Writer") == nil ||
		o.halt.Obj().Pkg() == nil || o.halt.Obj().Pkg() == p.Type || o.printed.Obj().Pkg() != p.Type ||
		o.marshal.Pkg() != o.halt.Obj().Pkg() || o.run.Pkg() != o.halt.Obj().Pkg() || o.print.Pkg() != p.Type ||
		o.halt.Obj().Parent() != o.halt.Obj().Pkg().Scope() || o.printed.Obj().Parent() != p.Type.Scope() ||
		len(d.Body.List) != 4 {
		return nil
	}
	iter, code := sig.Params().At(0), sig.Params().At(1)
	if _, ok := iter.Type().Underlying().(*types.Interface); !ok {
		return nil
	}
	a, _ := o.args.Type().(*types.Slice)
	if a == nil || !exactRecursiveEmptyInterface(a.Elem()) {
		return nil
	}

	decl, _ := d.Body.List[0].(*ast.DeclStmt)
	if decl == nil {
		return nil
	}
	gen, _ := decl.Decl.(*ast.GenDecl)
	if gen == nil || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	zero, _ := gen.Specs[0].(*ast.ValueSpec)
	if zero == nil || len(zero.Names) != 1 || len(zero.Values) != 0 {
		return nil
	}
	errLocal, _ := p.Info.Defs[zero.Names[0]].(*types.Var)
	loop, _ := d.Body.List[1].(*ast.ForStmt)
	if errLocal == nil || !nativeCLIProcessError(errLocal.Type()) || loop == nil || loop.Init != nil ||
		loop.Cond != nil || loop.Post != nil || len(loop.Body.List) != 4 {
		return nil
	}
	q := &nativeCLIProcessSource{pkg: p, decl: d, loop: loop, ops: o}
	l := loop.Body.List
	pull := nativeCLIProcessShort(l[0], 2)
	if pull == nil {
		return nil
	}
	v, ok := nativeInputDef(p, pull.Lhs[0]), nativeInputDef(p, pull.Lhs[1])
	q.next = nativeCLIProcessMethod(p, pull.Rhs[0], iter, o.next, 0)
	if v == nil || ok == nil || !exactRecursiveEmptyInterface(v.Type()) ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) || q.next == nil || q.next.Ellipsis.IsValid() {
		return nil
	}
	end, _ := l[1].(*ast.IfStmt)
	if end == nil || end.Init != nil || end.Else != nil || len(end.Body.List) != 1 ||
		!nativeCLIProcessSimpleBranch(end.Body.List[0], token.BREAK) {
		return nil
	}
	notOK, _ := ast.Unparen(end.Cond).(*ast.UnaryExpr)
	if notOK == nil || notOK.Op != token.NOT || nativeInputUse(p, notOK.X) != ok {
		return nil
	}
	inputFailure, _ := l[2].(*ast.IfStmt)
	var failed *types.Var
	q.inputError, failed = nativeCLIProcessAssertion(p, inputFailure, v, types.Universe.Lookup("error").Type())
	if failed == nil || len(inputFailure.Body.List) != 3 ||
		!nativeCLIProcessAssign(p, inputFailure.Body.List[1], errLocal, failed) ||
		!nativeCLIProcessSimpleBranch(inputFailure.Body.List[2], token.CONTINUE) {
		return nil
	}
	var label *types.Const
	q.formats[0], label = nativeCLIProcessFormat(p, inputFailure.Body.List[0], recv, o.stderr, failed, o.format)
	if label == nil {
		return nil
	}
	out, _ := l[3].(*ast.IfStmt)
	if out == nil || out.Else != nil || len(out.Body.List) != 3 {
		return nil
	}
	print := nativeCLIProcessShort(out.Init, 1)
	if print == nil {
		return nil
	}
	problem := nativeInputDef(p, print.Lhs[0])
	if problem == nil || !nativeCLIProcessError(problem.Type()) || !nativeCLIProcessNotNil(p, out.Cond, problem) {
		return nil
	}
	q.print = nativeCLIProcessMethod(p, print.Rhs[0], recv, o.print, 1)
	if q.print == nil || q.print.Ellipsis.IsValid() {
		return nil
	}
	q.run = nativeCLIProcessMethod(p, q.print.Args[0], code, o.run, 2)
	if q.run == nil || !q.run.Ellipsis.IsValid() || nativeInputUse(p, q.run.Args[0]) != v ||
		!nativeCLIProcessField(p, q.run.Args[1], recv, o.args) {
		return nil
	}
	halt, _ := out.Body.List[0].(*ast.IfStmt)
	var stop *types.Var
	q.haltError, stop = nativeCLIProcessAssertion(p, halt, problem, types.NewPointer(o.halt))
	if stop == nil || len(halt.Body.List) != 3 || !nativeCLIProcessAssign(p, halt.Body.List[1], errLocal, stop) ||
		!nativeCLIProcessSimpleBranch(halt.Body.List[2], token.BREAK) ||
		!nativeCLIProcessAssign(p, out.Body.List[2], errLocal, problem) {
		return nil
	}
	var again *types.Const
	q.formats[1], again = nativeCLIProcessFormat(p, out.Body.List[1], recv, o.stderr, problem, o.format)
	if again != label {
		return nil
	}

	value, _ := halt.Body.List[0].(*ast.IfStmt)
	if value == nil || value.Else != nil || len(value.Body.List) != 1 {
		return nil
	}
	get := nativeCLIProcessShort(value.Init, 1)
	if get == nil {
		return nil
	}
	haltPayload := nativeInputDef(p, get.Lhs[0])
	q.haltValue = nativeCLIProcessMethod(p, get.Rhs[0], stop, o.haltValue, 0)
	if haltPayload == nil || !exactRecursiveEmptyInterface(haltPayload.Type()) ||
		!nativeCLIProcessNotNil(p, value.Cond, haltPayload) || q.haltValue == nil || q.haltValue.Ellipsis.IsValid() {
		return nil
	}

	asText, _ := value.Body.List[0].(*ast.IfStmt)
	if asText == nil || asText.Else == nil {
		return nil
	}
	// Only the short declaration and test are inspected here; both
	// branch bodies are still the original physical nodes.
	textOnly := *asText
	textOnly.Else = nil
	var str *types.Var
	q.stringValue, str = nativeCLIProcessAssertion(p, &textOnly, haltPayload, types.Typ[types.String])
	other, _ := asText.Else.(*ast.BlockStmt)
	if str == nil || len(asText.Body.List) != 1 || other == nil || len(other.List) != 3 {
		return nil
	}
	q.writes[0] = nativeCLIProcessOutput(p, nativeCLIProcessExpr(asText.Body.List[0]), recv, o.stderr, o.write)
	if q.writes[0] == nil {
		return nil
	}
	cast, _ := ast.Unparen(q.writes[0].Args[0]).(*ast.CallExpr)
	if cast == nil || cast.Ellipsis.IsValid() || len(cast.Args) != 1 || !p.Info.Types[cast.Fun].IsType() ||
		!nativeCLIProcessBytes(p.Info.TypeOf(cast)) || nativeInputUse(p, cast.Args[0]) != str {
		return nil
	}
	makeBytes := nativeCLIProcessShort(other.List[0], 2)
	if makeBytes == nil {
		return nil
	}
	discard := nativeInputIdent(makeBytes.Lhs[1])
	data := nativeInputDef(p, makeBytes.Lhs[0])
	q.marshal, _ = ast.Unparen(makeBytes.Rhs[0]).(*ast.CallExpr)
	if data == nil || !nativeCLIProcessBytes(data.Type()) || discard == nil || discard.Name != "_" ||
		!nativeCLIProcessImportFunction(p, q.marshal, o.marshal, 1) || nativeInputUse(p, q.marshal.Args[0]) != haltPayload {
		return nil
	}
	for i := 1; i < 3; i++ {
		q.writes[i] = nativeCLIProcessOutput(p, nativeCLIProcessExpr(other.List[i]), recv, o.stderr, o.write)
		if q.writes[i] == nil {
			return nil
		}
	}
	if nativeInputUse(p, q.writes[1].Args[0]) != data {
		return nil
	}
	nl, _ := ast.Unparen(q.writes[2].Args[0]).(*ast.CompositeLit)
	if nl == nil || nl.Type == nil || len(nl.Elts) != 1 || !nativeCLIProcessBytes(p.Info.TypeOf(nl)) {
		return nil
	}
	nlValue := p.Info.Types[nl.Elts[0]].Value
	if nlValue == nil || nlValue.Kind() != constant.Int || constant.Compare(nlValue, token.NEQ, constant.MakeInt64(10)) {
		return nil
	}

	prev, _ := d.Body.List[2].(*ast.IfStmt)
	if prev == nil || prev.Init != nil || prev.Else != nil || len(prev.Body.List) != 1 ||
		!nativeCLIProcessNotNil(p, prev.Cond, errLocal) ||
		!nativeCLIProcessBuiltin(p, nativeCLIProcessPlainReturn(d.Body.List[3]), "nil") {
		return nil
	}
	q.printedError, _ = ast.Unparen(nativeCLIProcessPlainReturn(prev.Body.List[0])).(*ast.UnaryExpr)
	if q.printedError == nil || q.printedError.Op != token.AND {
		return nil
	}
	r, _ := ast.Unparen(q.printedError.X).(*ast.CompositeLit)
	record, _ := o.printed.Underlying().(*types.Struct)
	if r == nil || !types.Identical(p.Info.TypeOf(r), o.printed) || len(r.Elts) != 1 || record == nil ||
		record.NumFields() != 1 || !nativeCLIProcessError(record.Field(0).Type()) ||
		nativeInputUse(p, r.Elts[0]) != errLocal {
		return nil
	}
	return q
}

// These callbacks take exact physical nodes, not operation names. A renderer
// must obtain all of them from the same original command startup transaction.
type nativeCLIProcessAuthorities struct {
	input, run, print, halt, marshal, write, format func(*Package, *ast.CallExpr, *types.Func) bool
	assertion func(*Package, *ast.TypeAssertExpr, types.Type) bool
	wrapPrintedError func(*Package, *ast.UnaryExpr, *types.Named) bool
}

func (q *nativeCLIProcessSource) ready(c *Compiler, start *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	a nativeCLIProcessAuthorities,
) bool {
	if q == nil || c == nil || start == nil || c.closedPackageInit != start || io == nil || io.init != start || io.prepare == nil ||
		io.prepare.compiler != c || io.prepare.aux == nil || io.prepare.aux.pkg != q.pkg ||
		io.process == nil || io.process.argv == nil || io.process.argv != io.prepare.argv ||
		io.decoder == nil || c.liveLogicalInput != io.decoder || c.pkgs[q.pkg.ImportPath] != q.pkg ||
		c.processInput == nil || c.processInput != io.process.argv.input ||
		a.input == nil || a.run == nil || a.print == nil || a.halt == nil || a.marshal == nil ||
		a.write == nil || a.format == nil || a.assertion == nil || a.wrapPrintedError == nil ||
		!a.input(q.pkg, q.next, q.ops.next) || !a.run(q.pkg, q.run, q.ops.run) ||
		!a.print(q.pkg, q.print, q.ops.print) || !a.halt(q.pkg, q.haltValue, q.ops.haltValue) ||
		!a.marshal(q.pkg, q.marshal, q.ops.marshal) ||
		!a.assertion(q.pkg, q.inputError, types.Universe.Lookup("error").Type()) ||
		!a.assertion(q.pkg, q.haltError, types.NewPointer(q.ops.halt)) ||
		!a.assertion(q.pkg, q.stringValue, types.Typ[types.String]) ||
		!a.wrapPrintedError(q.pkg, q.printedError, q.ops.printed) {
		return false
	}
	for _, w := range q.writes {
		if !a.write(q.pkg, w, q.ops.write) {
			return false
		}
	}
	for _, f := range q.formats {
		if !a.format(q.pkg, f, q.ops.format) {
			return false
		}
	}
	return true
}
