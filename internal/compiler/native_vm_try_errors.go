package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// These are the exact checked objects from the same original command
// load. A known name is not a substitute for the source role below.
type nativeVMTryErrorBindings struct {
	value, exit, halt, end, badType *types.Named
	exitError, exitValue, exitCode *types.Func
	haltError, haltValue, haltCode *types.Func
	endError, badError            *types.Func
	errorFn, haltFn, haltErrorFn   *types.Func
	toInt, marshal, cliProcess    *types.Func
	beginOp, endOp                 *types.Const
}

type nativeVMTryErrorBirth struct {
	ret           *ast.ReturnStmt
	address       *ast.UnaryExpr
	payload, code ast.Expr
	nominal       *types.Named
}

// This is only a physical source receipt. It does not authorize a
// dynamic ValueError family or activate any runtime. Native external
// error producers, actual packet/stack owners and the original
// jsonMarshal Writer must still be closed by the final command.
type nativeVMTryErrorSource struct {
	p, cli           *Package
	order            []*Package
	breakRole        *nativeVMLabeledBreak
	b                nativeVMTryErrorBindings
	value, code      *types.Var
	cause            *types.Var
	valueMethod      *types.Func
	errorMethod      *types.Func
	prefix, haltText string
	typesUsed        map[*ast.Ident]bool
	fieldsUsed       map[*ast.Ident]bool
	haltConversions  map[*ast.CallExpr]*types.Func
	births           [3]nativeVMTryErrorBirth
	toIntCall        *ast.CallExpr
	marshalCall      *ast.CallExpr
	badReturn        *ast.ReturnStmt
	badAddress       *ast.UnaryExpr
	execute          *ast.FuncDecl
	switchAt         *ast.TypeSwitchStmt
	tryEndArm        *ast.CaseClause
	mixedArm         *ast.CaseClause
	valueArm         *ast.CaseClause
	defaultArm       *ast.CaseClause
	unwrap           *ast.AssignStmt
	wrap             *ast.AssignStmt
	wrapAt           *ast.UnaryExpr
	valuePop, valuePush, valueCall *ast.CallExpr
	textPop, textPush, textCall    *ast.CallExpr
	cliAssert        *ast.TypeAssertExpr
	cliValueCall     *ast.CallExpr
	cliBind          *types.Var
	cliRebox         *ast.AssignStmt
}

func nativeVMTryNamed(p *Package, n *types.Named) bool {
	return p != nil && p.Type != nil && n != nil && n.Obj().Pkg() == p.Type &&
		n.Obj().Parent() == p.Type.Scope() && n.TypeParams().Len() == 0 && n.TypeArgs().Len() == 0
}

func nativeVMTryPointer(t types.Type, n *types.Named) bool {
	return t != nil && n != nil && types.Identical(types.Unalias(t), types.NewPointer(n))
}

func nativeVMTrySignature(f *types.Func, params, results []types.Type) bool {
	if f == nil {
		return false
	}
	s, _ := f.Type().(*types.Signature)
	return nativeParserSignature(s, params, results)
}

func nativeVMTryFunc(p *Package, f *types.Func, params, results []types.Type) *ast.FuncDecl {
	if f == nil || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() ||
		p.Type.Scope().Lookup(f.Name()) != f || !nativeVMTrySignature(f, params, results) ||
		f.Type().(*types.Signature).Recv() != nil {
		return nil
	}
	return nativeCallAddressDecl(p, f)
}

func (q *nativeVMTryErrorSource) typeExpr(p *Package, x ast.Expr, n *types.Named, pointer bool) bool {
	if x == nil || n == nil {
		return false
	}
	t := p.Info.TypeOf(x)
	if t == nil {
		return false
	}
	if pointer && !nativeVMTryPointer(t, n) || !pointer && !types.Identical(t, n) {
		return false
	}
	x = ast.Unparen(x)
	if pointer {
		s, _ := x.(*ast.StarExpr)
		if s == nil {
			return false
		}
		x = ast.Unparen(s.X)
	}
	var id *ast.Ident
	switch s := x.(type) {
	case *ast.Ident:
		id = s
	case *ast.SelectorExpr:
		id = s.Sel
	}
	if id == nil || p.Info.Uses[id] != n.Obj() || q.typesUsed[id] {
		return false
	}
	if n != q.b.badType {
		q.typesUsed[id] = true
	}
	return true
}

func (q *nativeVMTryErrorSource) typeDecl(n *types.Named) *ast.TypeSpec {
	var hit *ast.TypeSpec
	for _, f := range q.p.Files {
		for _, d := range f.Decls {
			g, _ := d.(*ast.GenDecl)
			if g == nil || g.Tok != token.TYPE {
				continue
			}
			for _, s := range g.Specs {
				t, _ := s.(*ast.TypeSpec)
				if t != nil && q.p.Info.Defs[t.Name] == n.Obj() {
					if hit != nil || t.Assign.IsValid() || t.TypeParams != nil {
						return nil
					}
					hit = t
				}
			}
		}
	}
	return hit
}

func nativeVMTryPrivateFields(t *types.Named, fields []types.Type) *types.Struct {
	if t == nil {
		return nil
	}
	s, _ := t.Underlying().(*types.Struct)
	if s == nil || s.NumFields() != len(fields) {
		return nil
	}
	for i, ty := range fields {
		v := s.Field(i)
		if v.Exported() || v.Embedded() || s.Tag(i) != "" || !types.Identical(v.Type(), ty) {
			return nil
		}
	}
	return s
}

func (q *nativeVMTryErrorSource) method(owner *types.Named, f *types.Func, name string,
	result types.Type) (*ast.FuncDecl, *types.Var) {
	if f == nil || f.Pkg() != q.p.Type || f.Name() != name || !nativeVMTrySignature(f, nil, []types.Type{result}) {
		return nil, nil
	}
	selection := types.NewMethodSet(types.NewPointer(owner)).Lookup(nil, name)
	if selection == nil || selection.Obj() != f || len(selection.Index()) != 1 {
		return nil, nil
	}
	d := nativeCallAddressDecl(q.p, f)
	r := nativeCallAddressReceiver(q.p, d)
	if r == nil || !nativeVMTryPointer(r.Type(), owner) || d == nil ||
		!q.typeExpr(q.p, d.Recv.List[0].Type, owner, true) {
		return nil, nil
	}
	return d, r
}

func (q *nativeVMTryErrorSource) field(x ast.Expr, receiver, field *types.Var) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if !nativeCallAddressField(q.p, s, field) || !nativeCallAddressRef(q.p, s.X, receiver) ||
		q.fieldsUsed[s.Sel] {
		return false
	}
	q.fieldsUsed[s.Sel] = true
	return true
}

func nativeVMTryConstInt(p *Package, x ast.Expr, want int64) bool {
	tv := p.Info.Types[ast.Unparen(x)]
	if tv.Value == nil || tv.Value.Kind() != constant.Int || tv.Type == nil ||
		!types.Identical(types.Default(tv.Type), types.Typ[types.Int]) {
		return false
	}
	v, ok := constant.Int64Val(tv.Value)
	return ok && v == want
}

func nativeVMTryConstString(p *Package, x ast.Expr) (string, bool) {
	tv := p.Info.Types[ast.Unparen(x)]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

func nativeVMTryAddPrefix(p *Package, e ast.Expr, prefix string) ast.Expr {
	x, _ := ast.Unparen(e).(*ast.BinaryExpr)
	if x == nil || x.Op != token.ADD {
		return nil
	}
	v, ok := nativeVMTryConstString(p, x.X)
	if !ok || v != prefix {
		return nil
	}
	return x.Y
}

func nativeVMTryOneReturn(stmt ast.Stmt) ast.Expr {
	r := nativeBuiltinIterReturn(stmt, 1)
	if r == nil {
		return nil
	}
	return r.Results[0]
}

func nativeVMTryExactCall(p *Package, e ast.Expr, fn *types.Func, argc int) *ast.CallExpr {
	x, _ := ast.Unparen(e).(*ast.CallExpr)
	if x == nil || x.Ellipsis.IsValid() || len(x.Args) != argc {
		return nil
	}
	id, _ := ast.Unparen(x.Fun).(*ast.Ident)
	if id == nil || p.Info.Uses[id] != fn {
		return nil
	}
	return x
}

func (q *nativeVMTryErrorSource) errorMethods() bool {
	p, b := q.p, q.b
	str, integer, any := types.Typ[types.String], types.Typ[types.Int], types.Universe.Lookup("any").Type()
	d, recv := q.method(b.exit, b.exitError, "Error", str)
	if d == nil || len(d.Body.List) != 2 {
		return false
	}
	g, _ := d.Body.List[0].(*ast.IfStmt)
	if g == nil || g.Else != nil || len(g.Body.List) != 1 {
		return false
	}
	a := nativeVMF64Assignment(g.Init, token.DEFINE, 2, 1)
	if a == nil {
		return false
	}
	s := ordinaryKeysDefined(p.Info, a.Lhs[0])
	ok := ordinaryKeysDefined(p.Info, a.Lhs[1])
	x, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	if s == nil || ok == nil || x == nil || x.Type == nil ||
		!types.Identical(s.Type(), str) || !types.Identical(ok.Type(), types.Typ[types.Bool]) ||
		!types.Identical(p.Info.TypeOf(x.Type), str) || !q.field(x.X, recv, q.value) ||
		!nativeCallAddressRef(p, g.Cond, ok) {
		return false
	}
	first, _ := ast.Unparen(nativeVMTryOneReturn(g.Body.List[0])).(*ast.BinaryExpr)
	if first == nil || first.Op != token.ADD || !nativeCallAddressRef(p, first.Y, s) {
		return false
	}
	prefix, valid := nativeVMTryConstString(p, first.X)
	if !valid || prefix != "error: " {
		return false
	}
	q.prefix = prefix
	call := nativeVMTryExactCall(p, nativeVMTryAddPrefix(p, nativeVMTryOneReturn(d.Body.List[1]), prefix), b.marshal, 1)
	if call == nil || !q.field(call.Args[0], recv, q.value) {
		return false
	}
	q.marshalCall = call
	for _, method := range []struct {
		fn *types.Func
		name string
		t types.Type
		field *types.Var
	}{{b.exitValue, "Value", any, q.value}, {b.exitCode, "ExitCode", integer, q.code}} {
		d, r := q.method(b.exit, method.fn, method.name, method.t)
		if d == nil || len(d.Body.List) != 1 || !q.field(nativeVMTryOneReturn(d.Body.List[0]), r, method.field) {
			return false
		}
	}

	// Halt is a distinct nominal dynamic type, but the original three
	// methods perform only their exact pointer-view conversion to exit.
	// That view does not allocate, retag, copy the payload or escape.
	for _, method := range []struct {
		fn, target *types.Func
		name string
		t types.Type
	}{{b.haltError, b.exitError, "Error", str}, {b.haltValue, b.exitValue, "Value", any}, {b.haltCode, b.exitCode, "ExitCode", integer}} {
		d, r := q.method(b.halt, method.fn, method.name, method.t)
		if d == nil || len(d.Body.List) != 1 {
			return false
		}
		x := nativeVMTryOneReturn(d.Body.List[0])
		if method.fn == b.haltError {
			q.haltText = "halt "
			x = nativeVMTryAddPrefix(p, x, q.haltText)
		}
		c, sel := nativeCallAddressCall(p, x, method.target, 0)
		if c == nil || sel == nil {
			return false
		}
		convert, _ := ast.Unparen(sel.X).(*ast.CallExpr)
		if convert == nil || len(convert.Args) != 1 || convert.Ellipsis.IsValid() ||
			!p.Info.Types[convert.Fun].IsType() || !nativeVMTryPointer(p.Info.TypeOf(convert), b.exit) ||
			!q.typeExpr(p, convert.Fun, b.exit, true) ||
			!nativeCallAddressRef(p, convert.Args[0], r) || q.haltConversions[convert] != nil {
			return false
		}
		q.haltConversions[convert] = method.target
	}
	d, recv = q.method(b.end, b.endError, "Error", str)
	if d == nil || len(d.Body.List) != 1 {
		return false
	}
	_, sel := nativeVMTryMethodCall(p, nativeVMTryOneReturn(d.Body.List[0]), q.errorMethod, 0)
	return sel != nil && q.field(sel.X, recv, q.cause)
}

func (q *nativeVMTryErrorSource) literal(p *Package, e ast.Expr, n *types.Named, arity int) (*ast.UnaryExpr, *ast.CompositeLit) {
	a, _ := ast.Unparen(e).(*ast.UnaryExpr)
	if a == nil || a.Op != token.AND || !nativeVMTryPointer(p.Info.TypeOf(a), n) {
		return nil, nil
	}
	lit, _ := ast.Unparen(a.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != arity || !types.Identical(p.Info.TypeOf(lit), n) ||
		!q.typeExpr(p, lit.Type, n, false) {
		return nil, nil
	}
	for _, x := range lit.Elts {
		if _, keyed := x.(*ast.KeyValueExpr); keyed {
			return nil, nil
		}
	}
	return a, lit
}

func nativeVMTryArgZero(p *Package, e ast.Expr, args *types.Var) bool {
	x, _ := ast.Unparen(e).(*ast.IndexExpr)
	return x != nil && nativeCallAddressRef(p, x.X, args) && nativeVMTryConstInt(p, x.Index, 0) &&
		exactRecursiveEmptyInterface(p.Info.TypeOf(x))
}

func nativeVMTryArgsGuard(p *Package, s ast.Stmt, args *types.Var) *ast.IfStmt {
	g, _ := s.(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Else != nil {
		return nil
	}
	cmp, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.GTR || !nativeVMTryConstInt(p, cmp.Y, 0) {
		return nil
	}
	x := nativeCallAddressBuiltin(p, cmp.X, "len", 1)
	if x == nil || !nativeCallAddressRef(p, x.Args[0], args) {
		return nil
	}
	return g
}

func (q *nativeVMTryErrorSource) birth(s ast.Stmt, n *types.Named) (nativeVMTryErrorBirth, *ast.CompositeLit) {
	ret := nativeBuiltinIterReturn(s, 1)
	if ret == nil {
		return nativeVMTryErrorBirth{}, nil
	}
	addr, lit := q.literal(q.p, ret.Results[0], n, 2)
	if addr == nil {
		return nativeVMTryErrorBirth{}, nil
	}
	return nativeVMTryErrorBirth{ret: ret, address: addr, payload: lit.Elts[0], code: lit.Elts[1], nominal: n}, lit
}

func (q *nativeVMTryErrorSource) factoryBirths() bool {
	p, b := q.p, q.b
	any := types.Universe.Lookup("any").Type()
	argsType := types.NewSlice(any)
	params, result := []types.Type{any, argsType}, []types.Type{any}
	errorDecl := nativeVMTryFunc(p, b.errorFn, params, result)
	haltDecl := nativeVMTryFunc(p, b.haltFn, []types.Type{any}, result)
	withCode := nativeVMTryFunc(p, b.haltErrorFn, params, result)
	if errorDecl == nil || haltDecl == nil || withCode == nil ||
		nativeVMTryFunc(p, b.toInt, []types.Type{any}, []types.Type{types.Typ[types.Int], types.Typ[types.Bool]}) == nil ||
		nativeVMTryFunc(p, b.marshal, []types.Type{any}, []types.Type{types.Typ[types.String]}) == nil ||
		len(errorDecl.Body.List) != 2 || len(haltDecl.Body.List) != 1 || len(withCode.Body.List) != 3 {
		return false
	}

	// error(v,args) reads the original optional argument before boxing
	// the same shallow value descriptor with exit code 5.
	sig := b.errorFn.Type().(*types.Signature)
	v, args := sig.Params().At(0), sig.Params().At(1)
	g := nativeVMTryArgsGuard(p, errorDecl.Body.List[0], args)
	if g == nil || len(g.Body.List) != 1 {
		return false
	}
	a := nativeCallAddressSingleAssign(g.Body.List[0], token.ASSIGN)
	if a == nil || !nativeCallAddressRef(p, a.Lhs[0], v) || !nativeVMTryArgZero(p, a.Rhs[0], args) {
		return false
	}
	first, lit := q.birth(errorDecl.Body.List[1], b.exit)
	if lit == nil || !nativeCallAddressRef(p, first.payload, v) || !nativeVMTryConstInt(p, first.code, 5) {
		return false
	}
	q.births[0] = first

	// halt's nil payload is not a nil error interface; the nominal
	// allocated Halt pointer survives to the CLI status observer.
	haltArg := b.haltFn.Type().(*types.Signature).Params().At(0)
	second, lit := q.birth(haltDecl.Body.List[0], b.halt)
	if lit == nil || haltArg.Name() != "" && haltArg.Name() != "_" ||
		!p.Info.Types[ast.Unparen(second.payload)].IsNil() || !nativeVMTryConstInt(p, second.code, 0) {
		return false
	}
	q.births[1] = second

	// halt_error keeps the original toInt conversion and failure
	// arm. Code is a real mutable Go int local initialized to five.
	sig = b.haltErrorFn.Type().(*types.Signature)
	v, args = sig.Params().At(0), sig.Params().At(1)
	a = nativeCallAddressSingleAssign(withCode.Body.List[0], token.DEFINE)
	if a == nil || !nativeVMTryConstInt(p, a.Rhs[0], 5) {
		return false
	}
	code := ordinaryKeysDefined(p.Info, a.Lhs[0])
	g = nativeVMTryArgsGuard(p, withCode.Body.List[1], args)
	if code == nil || !nativeCallAddressInt(code.Type()) || g == nil || len(g.Body.List) != 2 {
		return false
	}
	decl, _ := g.Body.List[0].(*ast.DeclStmt)
	if decl == nil {
		return false
	}
	gen, _ := decl.Decl.(*ast.GenDecl)
	if gen == nil || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return false
	}
	vs, _ := gen.Specs[0].(*ast.ValueSpec)
	if vs == nil || len(vs.Names) != 1 || len(vs.Values) != 0 || vs.Type == nil ||
		!types.Identical(p.Info.TypeOf(vs.Type), types.Typ[types.Bool]) {
		return false
	}
	ok, _ := p.Info.Defs[vs.Names[0]].(*types.Var)
	guard, _ := g.Body.List[1].(*ast.IfStmt)
	if ok == nil || guard == nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return false
	}
	bind := nativeVMF64Assignment(guard.Init, token.ASSIGN, 2, 1)
	cond, _ := ast.Unparen(guard.Cond).(*ast.UnaryExpr)
	if bind == nil || cond == nil || cond.Op != token.NOT || !nativeCallAddressRef(p, cond.X, ok) ||
		!nativeCallAddressRef(p, bind.Lhs[0], code) || !nativeCallAddressRef(p, bind.Lhs[1], ok) {
		return false
	}
	call := nativeVMTryExactCall(p, bind.Rhs[0], b.toInt, 1)
	if call == nil || !nativeVMTryArgZero(p, call.Args[0], args) {
		return false
	}
	ret := nativeBuiltinIterReturn(guard.Body.List[0], 1)
	if ret == nil {
		return false
	}
	addr, bad := q.literal(p, ret.Results[0], b.badType, 2)
	if addr == nil || !nativeVMTryArgZero(p, bad.Elts[1], args) {
		return false
	}
	what, valid := nativeVMTryConstString(p, bad.Elts[0])
	if !valid || what != "halt_error" {
		return false
	}
	q.toIntCall, q.badReturn, q.badAddress = call, ret, addr
	third, lit := q.birth(withCode.Body.List[2], b.halt)
	if lit == nil || !nativeCallAddressRef(p, third.payload, v) || !nativeCallAddressRef(p, third.code, code) {
		return false
	}
	q.births[2] = third
	return true
}

func nativeVMTryMethodCall(p *Package, e ast.Expr, f *types.Func, argc int) (*ast.CallExpr, *ast.SelectorExpr) {
	x, _ := ast.Unparen(e).(*ast.CallExpr)
	if x == nil || x.Ellipsis.IsValid() || len(x.Args) != argc {
		return nil, nil
	}
	sel, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
	s := p.Info.Selections[sel]
	if sel == nil || s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || s.Obj() != f ||
		!types.Identical(s.Recv(), p.Info.TypeOf(sel.X)) {
		return nil, nil
	}
	return x, sel
}

func nativeVMTryAncestorCase(parents map[ast.Node]ast.Node, n ast.Node) *ast.CaseClause {
	for n = parents[n]; n != nil; n = parents[n] {
		if cc, ok := n.(*ast.CaseClause); ok {
			return cc
		}
	}
	return nil
}

func nativeVMTryOpcode(p *Package, cc *ast.CaseClause, op *types.Const) bool {
	if cc == nil || op == nil || len(cc.List) != 1 || op.Pkg() != p.Type ||
		op.Parent() != p.Type.Scope() || op.Exported() {
		return false
	}
	id, _ := ast.Unparen(cc.List[0]).(*ast.Ident)
	return id != nil && p.Info.Uses[id] == op
}

func nativeVMTryBranch(p *Package, s ast.Stmt) *types.Label {
	b, _ := s.(*ast.BranchStmt)
	if b == nil || b.Tok != token.BREAK || b.Label == nil {
		return nil
	}
	label, _ := p.Info.Uses[b.Label].(*types.Label)
	return label
}

func nativeVMTryErrGuard(p *Package, stmt ast.Stmt, err *types.Var, op token.Token) *ast.IfStmt {
	g, _ := stmt.(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Else != nil || len(g.Body.List) != 1 {
		return nil
	}
	x, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if x == nil || x.Op != op || !nativeCallAddressRef(p, x.X, err) || !p.Info.Types[ast.Unparen(x.Y)].IsNil() {
		return nil
	}
	return g
}

func (q *nativeVMTryErrorSource) dispatch() bool {
	p, b, br := q.p, q.b, q.breakRole
	w := br.values.wire
	var pars map[ast.Node]ast.Node
	for _, file := range p.Files {
		parents := parentNodes(file)
		if parents[br.tryArm] == nil {
			continue
		}
		if pars != nil {
			return false
		}
		pars = parents
	}
	if pars == nil || br.err == nil || !goError(br.err.Type()) {
		return false
	}
	block, _ := pars[br.tryArm].(*ast.BlockStmt)
	sw, _ := pars[block].(*ast.TypeSwitchStmt)
	if block == nil || sw == nil || sw.Body != block || sw.Init != nil || len(block.List) != 4 ||
		!nativeVMTryOpcode(p, nativeVMTryAncestorCase(pars, sw), b.beginOp) {
		return false
	}
	d := ordinaryIteratorEnclosingDecl(pars, sw)
	if d == nil {
		return false
	}
	bind := nativeVMF64Assignment(sw.Assign, token.DEFINE, 1, 1)
	if bind == nil {
		return false
	}
	assert, _ := ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if assert == nil || assert.Type != nil || !nativeCallAddressRef(p, assert.X, br.err) {
		return false
	}
	first, _ := block.List[0].(*ast.CaseClause)
	mixed, _ := block.List[1].(*ast.CaseClause)
	value, _ := block.List[2].(*ast.CaseClause)
	fallback, _ := block.List[3].(*ast.CaseClause)
	if first == nil || mixed != br.tryArm || value == nil || fallback == nil ||
		len(first.List) != 1 || len(first.Body) != 2 || len(mixed.List) != 2 || len(mixed.Body) != 1 ||
		len(value.List) != 1 || len(value.Body) != 2 || len(fallback.List) != 0 || len(fallback.Body) != 2 ||
		!q.typeExpr(p, first.List[0], b.end, true) ||
		!nativeVMTryPointer(p.Info.TypeOf(mixed.List[0]), br.nominal) ||
		!q.typeExpr(p, mixed.List[1], b.halt, true) || !q.typeExpr(p, value.List[0], b.value, false) {
		return false
	}
	label := nativeVMTryBranch(p, mixed.Body[0])
	if label == nil || nativeVMTryBranch(p, first.Body[1]) != label {
		return false
	}
	// The source switch itself is reached only after the actual nil
	// error check, never an Error() call on a nil interface.
	outer, _ := pars[sw].(*ast.BlockStmt)
	if outer == nil {
		return false
	}
	foundNil := false
	for i, s := range outer.List {
		if s == sw && i > 0 {
			g := nativeVMTryErrGuard(p, outer.List[i-1], br.err, token.EQL)
			foundNil = g != nil && nativeVMTryBranch(p, g.Body.List[0]) == label
		}
	}
	if !foundNil {
		return false
	}
	boundEnd, _ := p.Info.Implicits[first].(*types.Var)
	boundValue, _ := p.Info.Implicits[value].(*types.Var)
	if boundEnd == nil || !nativeVMTryPointer(boundEnd.Type(), b.end) || boundValue == nil ||
		!types.Identical(boundValue.Type(), b.value) {
		return false
	}
	unwrap := nativeCallAddressSingleAssign(first.Body[0], token.ASSIGN)
	if unwrap == nil || !nativeCallAddressRef(p, unwrap.Lhs[0], br.err) ||
		!q.field(unwrap.Rhs[0], boundEnd, q.cause) {
		return false
	}

	_, vp := nativeVMEntryMethodStatement(p, value.Body[0], w.env, w.pop, 0)
	_, vu := nativeVMEntryMethodStatement(p, value.Body[1], w.env, w.push, 1)
	_, tp := nativeVMEntryMethodStatement(p, fallback.Body[0], w.env, w.pop, 0)
	_, tu := nativeVMEntryMethodStatement(p, fallback.Body[1], w.env, w.push, 1)
	if vp == nil || vu == nil || tp == nil || tu == nil {
		return false
	}
	vc, vs := nativeVMTryMethodCall(p, vu.Args[0], q.valueMethod, 0)
	tc, ts := nativeVMTryMethodCall(p, tu.Args[0], q.errorMethod, 0)
	if vc == nil || tc == nil || !nativeCallAddressRef(p, vs.X, boundValue) ||
		!nativeCallAddressRef(p, ts.X, br.err) {
		return false
	}
	q.execute, q.switchAt = d, sw
	q.tryEndArm, q.mixedArm, q.valueArm, q.defaultArm = first, mixed, value, fallback
	q.unwrap = unwrap
	q.valuePop, q.valuePush, q.valueCall = vp, vu, vc
	q.textPop, q.textPush, q.textCall = tp, tu, tc

	// The sole try-end birth is inside the distinct opcode arm and
	// existing nonnil guard. It stores a fresh nominal pointer, not
	// a string or an implicit general-purpose error wrapper.
	for n := range ast.Preorder(d.Body) {
		addr, _ := n.(*ast.UnaryExpr)
		if addr == nil || addr.Op != token.AND || !nativeVMTryPointer(p.Info.TypeOf(addr), b.end) {
			continue
		}
		if q.wrapAt != nil {
			return false
		}
		a, lit := q.literal(p, addr, b.end, 1)
		if a == nil || !nativeCallAddressRef(p, lit.Elts[0], br.err) {
			return false
		}
		statement, _ := closedCallableParent(pars, addr).(*ast.AssignStmt)
		s := nativeCallAddressSingleAssign(statement, token.ASSIGN)
		if s == nil || ast.Unparen(s.Rhs[0]) != addr || !nativeCallAddressRef(p, s.Lhs[0], br.err) {
			return false
		}
		own, _ := pars[s].(*ast.BlockStmt)
		guardAt, _ := pars[own].(*ast.IfStmt)
		guard := nativeVMTryErrGuard(p, guardAt, br.err, token.NEQ)
		if own == nil || guard == nil || guard.Body != own || guard.Body.List[0] != s ||
			!nativeVMTryOpcode(p, nativeVMTryAncestorCase(pars, guard), b.endOp) {
			return false
		}
		q.wrap, q.wrapAt = s, addr
	}
	return q.wrapAt != nil
}

// Join only the real CLI's comma-ok Halt pointer assertion, its one
// later Value method invocation and its reboxing of the same pointer
// into the outer error slot. The existing CLI owner keeps the branch,
// output writes, nil guard/Marshal, and termination order.
func (q *nativeVMTryErrorSource) cliUses() bool {
	p, b := q.cli, q.b
	if p == nil || p.Info == nil || b.cliProcess == nil || b.cliProcess.Pkg() != p.Type ||
		b.cliProcess.Type().(*types.Signature).Recv() == nil {
		return false
	}
	d := nativeCallAddressDecl(p, b.cliProcess)
	if d == nil {
		return false
	}
	parents := parentNodes(d.Body)
	var guard *ast.IfStmt
	for n := range ast.Preorder(d.Body) {
		a, _ := n.(*ast.TypeAssertExpr)
		if a == nil || a.Type == nil || !nativeVMTryPointer(p.Info.TypeOf(a.Type), b.halt) {
			continue
		}
		if q.cliAssert != nil || !goError(p.Info.TypeOf(a.X)) || !q.typeExpr(p, a.Type, b.halt, true) {
			return false
		}
		assign, _ := closedCallableParent(parents, a).(*ast.AssignStmt)
		if nativeVMF64Assignment(assign, token.DEFINE, 2, 1) == nil || ast.Unparen(assign.Rhs[0]) != a {
			return false
		}
		g, _ := parents[assign].(*ast.IfStmt)
		v := ordinaryKeysDefined(p.Info, assign.Lhs[0])
		ok := ordinaryKeysDefined(p.Info, assign.Lhs[1])
		if g == nil || g.Init != assign || g.Else != nil || v == nil || !nativeVMTryPointer(v.Type(), b.halt) ||
			ok == nil || !types.Identical(ok.Type(), types.Typ[types.Bool]) || !nativeCallAddressRef(p, g.Cond, ok) {
			return false
		}
		q.cliAssert, q.cliBind, guard = a, v, g
	}
	if guard == nil {
		return false
	}
	seen := 0
	for n := range ast.Preorder(d.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != q.cliBind {
			continue
		}
		if id.Pos() < guard.Body.Pos() || id.Pos() >= guard.Body.End() {
			return false
		}
		switch x := closedCallableParent(parents, id).(type) {
		case *ast.SelectorExpr:
			call, _ := closedCallableParent(parents, x).(*ast.CallExpr)
			if call == nil || q.cliValueCall != nil || ast.Unparen(x.X) != id ||
				ast.Unparen(call.Fun) != x {
				return false
			}
			c, sel := nativeVMTryMethodCall(p, call, b.haltValue, 0)
			if c == nil || sel != x || !exactRecursiveEmptyInterface(p.Info.TypeOf(c)) {
				return false
			}
			q.cliValueCall = c
		case *ast.AssignStmt:
			if q.cliRebox != nil || nativeCallAddressSingleAssign(x, token.ASSIGN) == nil ||
				ast.Unparen(x.Rhs[0]) != id || !goError(p.Info.TypeOf(x.Lhs[0])) {
				return false
			}
			q.cliRebox = x
		default:
			return false
		}
		seen++
	}
	return seen == 2 && q.cliValueCall != nil && q.cliRebox != nil
}

func (q *nativeVMTryErrorSource) completeSourceUses(fields map[*types.Var]bool) bool {
	b := q.b
	tracked := map[types.Object]bool{b.exit.Obj(): true, b.halt.Obj(): true, b.end.Obj(): true, b.value.Obj(): true}
	seenTypes, seenFields := map[*ast.Ident]bool{}, map[*ast.Ident]bool{}
	packages := map[string]*types.Package{}
	for _, p := range q.order {
		if p == nil || p.Info == nil || p.Type == nil || packages[p.Type.Path()] != nil {
			return false
		}
		packages[p.Type.Path()] = p.Type
	}
	if packages[q.p.Type.Path()] != q.p.Type || packages[q.cli.Type.Path()] != q.cli.Type {
		return false
	}
	iface := b.value.Underlying().(*types.Interface)
	var member func(types.Type) bool
	member = func(t types.Type) bool {
		if t == nil {
			return true
		}
		t = types.Unalias(t)
		if _, ok := t.Underlying().(*types.Interface); ok {
			return true
		}
		if _, ok := t.(*types.TypeParam); ok {
			return true
		}
		if tuple, _ := t.(*types.Tuple); tuple != nil {
			for i := 0; i < tuple.Len(); i++ {
				if !member(tuple.At(i).Type()) {
					return false
				}
			}
			return true
		}
		if !types.Implements(t, iface) {
			return true
		}
		return nativeVMTryPointer(t, b.exit) || nativeVMTryPointer(t, b.halt)
	}
	for _, p := range q.order {
		for _, imp := range p.Type.Imports() {
			if selected := packages[imp.Path()]; selected != nil && imp != selected {
				return false
			}
		}
		for _, n := range p.Type.Scope().Names() {
			t, _ := p.Type.Scope().Lookup(n).(*types.TypeName)
			if t == nil {
				continue
			}
			ty := types.Unalias(t.Type())
			if !member(ty) {
				return false
			}
			if no, _ := ty.(*types.Named); no != nil && !member(types.NewPointer(no)) {
				return false
			}
		}
		for _, tv := range p.Info.Types {
			if !member(tv.Type) {
				return false
			}
		}
		for _, file := range p.Files {
			for node := range ast.Preorder(file) {
				id, _ := node.(*ast.Ident)
				if id == nil {
					continue
				}
				obj := p.Info.Uses[id]
				if tracked[obj] {
					if !q.typesUsed[id] || seenTypes[id] {
						return false
					}
					seenTypes[id] = true
				}
				f, _ := obj.(*types.Var)
				if fields[f] {
					if !q.fieldsUsed[id] || seenFields[id] {
						return false
					}
					seenFields[id] = true
				}
			}
		}
	}
	// This closes physical source uses and statically visible concrete
	// method sets only. An external native provider returning an error
	// interface may still hide its dynamic type; that separate complete
	// runtime domain must be proved, not inferred from this count.
	return len(seenTypes) == len(q.typesUsed) && len(seenFields) == len(q.fieldsUsed)
}

func prepareNativeVMTryErrorSource(br *nativeVMLabeledBreak, cli *Package, order []*Package,
	b nativeVMTryErrorBindings) *nativeVMTryErrorSource {
	if br == nil || br.values == nil || br.values.wire == nil || br.values.wire.pkg == nil ||
		br.tryArm == nil || br.nominal == nil || cli == nil || len(order) == 0 {
		return nil
	}
	p := br.values.wire.pkg
	if cli == p || p.Info == nil || p.Type == nil || cli.Info == nil || cli.Type == nil {
		return nil
	}
	seen := map[*types.Named]bool{br.nominal: true}
	for _, n := range []*types.Named{b.value, b.exit, b.halt, b.end, b.badType} {
		if !nativeVMTryNamed(p, n) || seen[n] {
			return nil
		}
		seen[n] = true
	}
	if !b.value.Obj().Exported() || !b.halt.Obj().Exported() || b.exit.Obj().Exported() || b.end.Obj().Exported() ||
		b.beginOp == nil || b.endOp == nil || b.beginOp == b.endOp ||
		!types.Identical(b.beginOp.Type(), b.endOp.Type()) {
		return nil
	}
	any := types.Universe.Lookup("any").Type()
	errorType := types.Universe.Lookup("error").Type()
	valueIface, _ := b.value.Underlying().(*types.Interface)
	if valueIface == nil || !valueIface.IsMethodSet() || valueIface.NumEmbeddeds() != 1 ||
		valueIface.NumExplicitMethods() != 1 || valueIface.NumMethods() != 2 ||
		!types.Identical(valueIface.EmbeddedType(0), errorType) {
		return nil
	}
	valueMethod := valueIface.ExplicitMethod(0)
	errorSel := types.NewMethodSet(errorType).Lookup(nil, "Error")
	if valueMethod.Name() != "Value" || !nativeVMTrySignature(valueMethod, nil, []types.Type{any}) ||
		errorSel == nil {
		return nil
	}
	errorMethod, _ := errorSel.Obj().(*types.Func)
	if errorMethod == nil ||
		types.NewMethodSet(types.NewPointer(b.exit)).Len() != 3 ||
		types.NewMethodSet(types.NewPointer(b.halt)).Len() != 3 ||
		types.NewMethodSet(types.NewPointer(b.end)).Len() != 1 ||
		!types.Implements(types.NewPointer(b.exit), valueIface) ||
		!types.Implements(types.NewPointer(b.halt), valueIface) ||
		types.Implements(types.NewPointer(b.end), valueIface) ||
		types.Implements(types.NewPointer(br.nominal), valueIface) {
		return nil
	}
	fieldTypes := []types.Type{any, types.Typ[types.Int]}
	exit := nativeVMTryPrivateFields(b.exit, fieldTypes)
	halt := nativeVMTryPrivateFields(b.halt, fieldTypes)
	end := nativeVMTryPrivateFields(b.end, []types.Type{errorType})
	if exit == nil || halt == nil || end == nil || !types.Identical(exit, halt) ||
		b.badError == nil || !nativeVMTrySignature(b.badError, nil, []types.Type{types.Typ[types.String]}) {
		return nil
	}
	badMethod := types.NewMethodSet(types.NewPointer(b.badType)).Lookup(nil, "Error")
	if badMethod == nil || badMethod.Obj() != b.badError {
		return nil
	}
	q := &nativeVMTryErrorSource{p: p, cli: cli, order: append([]*Package(nil), order...), breakRole: br, b: b,
		value: exit.Field(0), code: exit.Field(1), cause: end.Field(0), valueMethod: valueMethod, errorMethod: errorMethod,
		typesUsed: map[*ast.Ident]bool{}, fieldsUsed: map[*ast.Ident]bool{}, haltConversions: map[*ast.CallExpr]*types.Func{}}
	// The nominal wrapper is precisely the Go defined type with the
	// exit record's underlying field layout, not a type alias or new
	// independent representation. Other conversions are counted below.
	for _, n := range []*types.Named{b.exit, b.end, b.value, b.halt} {
		decl := q.typeDecl(n)
		if decl == nil {
			return nil
		}
		switch n {
		case b.exit, b.end:
			if _, ok := decl.Type.(*ast.StructType); !ok {
				return nil
			}
		case b.value:
			if _, ok := decl.Type.(*ast.InterfaceType); !ok {
				return nil
			}
		case b.halt:
			if !q.typeExpr(p, decl.Type, b.exit, false) {
				return nil
			}
		}
	}
	fields := map[*types.Var]bool{q.value: true, q.code: true, q.cause: true, halt.Field(0): true, halt.Field(1): true}
	if !q.errorMethods() || !q.factoryBirths() || !q.dispatch() || !q.cliUses() || !q.completeSourceUses(fields) {
		return nil
	}
	return q
}

// These physical handoffs are checked again by the future common
// emission transaction; none independently grants an error runtime.
func (q *nativeVMTryErrorSource) ownsHaltAssertion(p *Package, a *ast.TypeAssertExpr, t types.Type) bool {
	return q != nil && p == q.cli && a == q.cliAssert && a != nil && nativeVMTryPointer(t, q.b.halt)
}

func (q *nativeVMTryErrorSource) ownsHaltValue(p *Package, a *ast.CallExpr, f *types.Func) bool {
	return q != nil && p == q.cli && a != nil && a == q.cliValueCall && f == q.b.haltValue
}

func (q *nativeVMTryErrorSource) ownsHaltRebox(p *Package, a *ast.AssignStmt) bool {
	return q != nil && p == q.cli && a != nil && a == q.cliRebox
}

//go:embed runtime/native_vm_try_errors.rs
var nativeVMTryErrorRust string

// Pure candidate bytes, not an install. Mixed variants point to the
// actual generated Go record types via the existing Ptr runtime.
// The same original Break/record fmt owners must already be present;
// real methods are rendered through the same canonical symbol policy.
func (q *nativeVMTryErrorSource) runtimeText(c *Compiler, base string, br *nativeVMLabeledBreakRuntime) (string, bool) {
	if q == nil || c==nil || br == nil || br.source != q.breakRole || !br.active(c) ||
		!c.usesPtr || !c.usesScalarPointerIdentity {
		return "", false
	}
	const variant = "pub enum Value {\n"
	const display = "pub fn text(&self) -> Str {\n        match self {\n"
	const fmtDisplay = "pub fn fmt_text(&self) -> Str { match self {"
	const intRow = "pub fn int_payload(&self) -> Option<(&'static str, i64)> {\n        match self {\n"
	const same = "pub fn same(&self, other: &Self) -> bool {\n        match (self, other) {\n"
	for _, anchor := range []string{variant, display, fmtDisplay, intRow, same, "VMBreak(Rc<VMNamedBreak>),"} {
		if strings.Count(base, anchor) != 1 {
			return "", false
		}
	}
	for _, tag := range []string{"VMExit(", "VMHalt(", "VMTryEnd("} {
		if strings.Contains(base, tag) {
			return "", false
		}
	}
	e:=Emitter{c:c,p:q.p}
	ty:=func(n *types.Named)string {return e.object(n.Obj(),n.Obj().Name())}
	method:=func(f *types.Func)string {return c.readableName(f,f.Name())}
	exit,halt,end:=ty(q.b.exit),ty(q.b.halt),ty(q.b.end)
	decl:=func(t string)string {return "crate::go_ptr::Ptr<"+t+">"}
	expanded := strings.NewReplacer(
		variant, variant+"    VMExit("+decl(exit)+"),\n    VMHalt("+decl(halt)+"),\n    VMTryEnd("+decl(end)+"),\n",
		display, display+"            Self::VMExit(v) => "+exit+"::"+method(q.b.exitError)+"(v.clone()),\n"+
			"            Self::VMHalt(v) => "+halt+"::"+method(q.b.haltError)+"(v.clone()),\n"+
			"            Self::VMTryEnd(v) => "+end+"::"+method(q.b.endError)+"(v.clone()),\n",
		fmtDisplay,fmtDisplay+"\n            Self::VMExit(v) if v.is_nil() => Str::new(b\"<nil>\"),\n"+
			"            Self::VMHalt(v) if v.is_nil() => Str::new(b\"<nil>\"),\n"+
			"            Self::VMTryEnd(v) if v.is_nil() => Str::new(b\"<nil>\"),",
		intRow, intRow+"            Self::VMExit(_) | Self::VMHalt(_) | Self::VMTryEnd(_) => None,\n",
		same, same+"            (Self::VMExit(l), Self::VMExit(r)) => l.same_scalar_slot(r),\n"+
			"            (Self::VMHalt(l), Self::VMHalt(r)) => l.same_scalar_slot(r),\n"+
			"            (Self::VMTryEnd(l), Self::VMTryEnd(r)) => l.same_scalar_slot(r),\n",
	).Replace(base)
	role := strings.NewReplacer("@exit_type@",exit,"@halt_type@",halt,"@end_type@",end,
		"@value_field@",name(q.value.Name()),"@code_field@",name(q.code.Name()),"@cause_field@",name(q.cause.Name()),
		"@exit_value@",method(q.b.exitValue),"@halt_value@",method(q.b.haltValue),
		"@exit_code@",method(q.b.exitCode),"@halt_code@",method(q.b.haltCode)).Replace(nativeVMTryErrorRust)
	return expanded + role, true
}

// Explicit physical links for the independently verified converter,
// lazy type-error record, and real Builder-backed jsonMarshal. These
// source checks do not certify any of those deferred provider effects.
func (q *nativeVMTryErrorSource) ownsToInt(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	return q != nil && p == q.p && call != nil && call == q.toIntCall && fn == q.b.toInt
}
func (q *nativeVMTryErrorSource) ownsBadReturn(p *Package, ret *ast.ReturnStmt, addr *ast.UnaryExpr,
	method *types.Func, nominal *types.Named) bool {
	return q != nil && p == q.p && ret == q.badReturn && addr == q.badAddress && ret != nil &&
		method == q.b.badError && nominal == q.b.badType
}
func (q *nativeVMTryErrorSource) ownsMarshal(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	return q != nil && p == q.p && call != nil && call == q.marshalCall && fn == q.b.marshal
}
func (q *nativeVMTryErrorSource) ownsSwitch(p *Package, site *ast.TypeSwitchStmt, br *nativeVMLabeledBreak) bool {
	return q != nil && p == q.p && site != nil && site == q.switchAt && br == q.breakRole &&
		q.tryEndArm != nil && q.mixedArm != nil && q.valueArm != nil && q.defaultArm != nil
}

func (q *nativeVMTryErrorSource) matchesOrder(order []*Package) bool {
	if q == nil || len(order) != len(q.order) {
		return false
	}
	for i, p := range order {
		if p != q.order[i] || p == nil || p.Type == nil {
			return false
		}
	}
	return true
}

// Discover only candidate names from the already authenticated command
// load; prepareNativeVMTryErrorSource checks their full typed identities
// and physical source/consumer census. No package name grants permission.
func prepareOriginalVMTryErrors(br *nativeVMLabeledBreak, cli *Package, order []*Package,
	cliProcess *types.Func) *nativeVMTryErrorSource {
	if br == nil || br.values == nil || br.values.wire == nil || br.values.wire.pkg == nil ||
		br.values.wire.pkg.Type == nil || cliProcess == nil {
		return nil
	}
	scope := br.values.wire.pkg.Type.Scope()
	named := func(name string) *types.Named {
		o, _ := scope.Lookup(name).(*types.TypeName)
		if o == nil {
			return nil
		}
		n, _ := types.Unalias(o.Type()).(*types.Named)
		return n
	}
	function := func(name string) *types.Func {
		f, _ := scope.Lookup(name).(*types.Func)
		return f
	}
	op := func(name string) *types.Const {
		c, _ := scope.Lookup(name).(*types.Const)
		return c
	}
	method := func(n *types.Named, name string) *types.Func {
		if n == nil {
			return nil
		}
		s := types.NewMethodSet(types.NewPointer(n)).Lookup(nil, name)
		if s == nil {
			return nil
		}
		f, _ := s.Obj().(*types.Func)
		return f
	}
	b := nativeVMTryErrorBindings{value: named("ValueError"), exit: named("exitCodeError"),
		halt: named("HaltError"), end: named("tryEndError"), badType: named("func0TypeError"),
		errorFn: function("funcError"), haltFn: function("funcHalt"), haltErrorFn: function("funcHaltError"),
		toInt: function("toInt"), marshal: function("jsonMarshal"), cliProcess: cliProcess,
		beginOp: op("opforktrybegin"), endOp: op("opforktryend")}
	b.exitError, b.exitValue, b.exitCode = method(b.exit, "Error"), method(b.exit, "Value"), method(b.exit, "ExitCode")
	b.haltError, b.haltValue, b.haltCode = method(b.halt, "Error"), method(b.halt, "Value"), method(b.halt, "ExitCode")
	b.endError, b.badError = method(b.end, "Error"), method(b.badType, "Error")
	return prepareNativeVMTryErrorSource(br, cli, order, b)
}
