package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

//go:embed runtime/cli_files_input.rs
var nativeCLIFilesInputRuntime []byte

const nativeCLIFilesInputRustFactory = "crate::go_cli_files_input::new_input"

// The owned iterator state is separate from F's physical os.Open,
// io.Closer assertion and Reader identity. Those provider sites may
// not be replaced by a path string, eager file open, or Rust destructor.
type nativeCLIFilesInput struct {
	src       *nativeCLIInputIterSource
	factory   *closedInputNameFactory
	port      nativeCLIInputPorts
	io        *nativeInputFileBinding
	make      *types.Var
	names     *types.Var
	in        *types.Var
	current   *types.Var
	child     *types.Var
	status    *types.Var
	used      map[*ast.Ident]bool
	eof       *types.Var
	eofs      [2]*ast.SelectorExpr
	closes    [2]*nativeInputFileCloseSite
	childEnds [2]*ast.CallExpr
	next      *ast.CallExpr
	create    *ast.CallExpr
	openErr   *ast.ReturnStmt
}

func prepareNativeCLIFilesInput(src *nativeCLIInputIterSource, fn *types.Func,
	files *nativeInputFileBinding,
) *nativeCLIFilesInput {
	if src == nil || src.cli == nil || src.roster == nil || src.roster.names == nil || src.roster.names.p != src.cli ||
		fn == nil || files == nil || files.open == nil || files.open.field == nil || len(files.closes) != 2 {
		return nil
	}
	p := src.cli
	f := src.roster.factories[fn]
	d := logicalDecl(p, fn)
	if f == nil || f.fn != fn || f.owner == nil || f.record == nil || f.address == nil ||
		src.box[f.address] != f || d == nil || d.Body == nil || len(d.Body.List) != 1 || d.Body.List[0] != f.ret {
		return nil
	}
	port := src.ports[f.owner]
	sig, _ := fn.Type().(*types.Signature)
	st, _ := f.owner.Underlying().(*types.Struct)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 3 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), src.carrier) ||
		st == nil || st.NumFields() != 6 || port.owner != f.owner || port.nameBody == nil ||
		port.nameBody != f.name || f.name.kind != closedInputNameCurrentOrEmpty ||
		f.name.field == nil || f.name.read == nil || f.name.forward == nil {
		return nil
	}
	q := &nativeCLIFilesInput{src: src, factory: f, port: port, io: files,
		make: st.Field(0), names: st.Field(1), in: st.Field(2), child: st.Field(3), current: st.Field(4), status: st.Field(5),
		used: map[*ast.Ident]bool{}}
	for i := 0; i < st.NumFields(); i++ {
		field := st.Field(i)
		if field.Exported() || field.Embedded() {
			return nil
		}
	}
	call, _ := types.Unalias(q.make.Type()).(*types.Signature)
	names, _ := types.Unalias(q.names.Type()).(*types.Slice)
	reader := nativeInputCanonical(q.in.Type(), "io", "Reader")
	if call == nil || call.Recv() != nil || call.Variadic() || call.Params().Len() != 2 || call.Results().Len() != 1 ||
		reader == nil || !types.Identical(reader, q.current.Type()) || !types.Identical(call.Params().At(0).Type(), reader) ||
		!types.Identical(call.Params().At(1).Type(), types.Typ[types.String]) || !types.Identical(call.Results().At(0).Type(), src.carrier) ||
		names == nil || !types.Identical(names.Elem(), types.Typ[types.String]) || q.current != files.open.field ||
		q.child != f.name.field || !types.Identical(q.child.Type(), src.carrier) || !goError(q.status.Type()) {
		return nil
	}
	if !q.matchFactory(sig) || !q.matchNext() || !q.matchClose() {
		return nil
	}
	// The complete concrete roster owns the record allocation. Seal every
	// source use of every retained field, including D's actual Name body.
	q.markFields(f.name.decl)
	fields := map[*types.Var]bool{q.make: true, q.names: true, q.in: true, q.child: true, q.current: true, q.status: true}
	n := 0
	for _, file := range p.Files {
		for x := range ast.Preorder(file) {
			if id, _ := x.(*ast.Ident); id != nil {
				field, _ := p.Info.Uses[id].(*types.Var)
				if fields[field] {
					if !q.used[id] {
						return nil
					}
					n++
				}
			}
		}
	}
	if n != len(q.used) {
		return nil
	}
	return q
}

func (q *nativeCLIFilesInput) matchFactory(sig *types.Signature) bool {
	info := q.src.cli.Info
	fields := []*types.Var{q.make, q.names, q.in}
	elts := q.factory.record.Elts
	if len(elts) != len(fields) {
		return false
	}
	for i, field := range fields {
		kv, _ := elts[i].(*ast.KeyValueExpr)
		if kv == nil || !types.Identical(sig.Params().At(i).Type(), field.Type()) ||
			ordinaryIteratorVariable(info, kv.Value) != sig.Params().At(i) {
			return false
		}
		id, _ := ast.Unparen(kv.Key).(*ast.Ident)
		if id == nil || info.Uses[id] != field {
			return false
		}
		q.used[id] = true
	}
	return true
}

func (q *nativeCLIFilesInput) markFields(n ast.Node) {
	p := q.src.cli
	for node := range ast.Preorder(n) {
		s, _ := node.(*ast.SelectorExpr)
		if s == nil {
			continue
		}
		if sel := p.Info.Selections[s]; sel != nil && sel.Kind() == types.FieldVal {
			v := sel.Obj()
			if v == q.make || v == q.names || v == q.in || v == q.child || v == q.current || v == q.status {
				q.used[s.Sel] = true
			}
		}
	}
}

func (q *nativeCLIFilesInput) field(x ast.Expr, recv, want *types.Var) bool {
	s, sel := logicalSelector(q.src.cli.Info, x, types.FieldVal, recv)
	if s == nil || sel == nil || len(sel.Index()) != 1 || sel.Obj() != want {
		return false
	}
	q.used[s.Sel] = true
	return true
}

func (q *nativeCLIFilesInput) nilGuard(e ast.Expr, recv, field *types.Var, op token.Token) bool {
	b, _ := ast.Unparen(e).(*ast.BinaryExpr)
	return b != nil && b.Op == op && nativeCLINullIsNil(q.src.cli.Info, b.Y) && q.field(b.X, recv, field)
}

func (q *nativeCLIFilesInput) storeNil(s ast.Stmt, recv, field *types.Var) bool {
	a := nativeCLISlurpAssign(s, 1)
	return a != nil && q.field(a.Lhs[0], recv, field) && nativeCLINullIsNil(q.src.cli.Info, a.Rhs[0])
}

func (q *nativeCLIFilesInput) storeEOF(s ast.Stmt, recv *types.Var, idx int) bool {
	info := q.src.cli.Info
	x, v := nativeCLINullEOFStore(info, s, recv, q.status)
	if x == nil || v == nil {
		return false
	}
	eof, _ := info.Uses[v.Sel].(*types.Var)
	if eof == nil || q.eof != nil && q.eof != eof {
		return false
	}
	q.used[x.Sel], q.eof, q.eofs[idx] = true, eof, v
	return true
}

func (q *nativeCLIFilesInput) childMethod(e ast.Expr, recv *types.Var, fn *types.Func) *ast.CallExpr {
	p := q.src.cli
	c, _ := ast.Unparen(e).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 0 {
		return nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil || !q.field(s.X, recv, q.child) {
		return nil
	}
	sel := p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.MethodVal || sel.Obj() != fn ||
		!types.Identical(sel.Recv(), q.src.carrier) {
		return nil
	}
	return c
}

func (q *nativeCLIFilesInput) childClose(s ast.Stmt, recv *types.Var, drop bool) *ast.CallExpr {
	count := 1
	if drop {
		count++
	}
	g := nativeCLISlurpGuard(s, count)
	if g == nil || g.Init != nil || !q.nilGuard(g.Cond, recv, q.child, token.NEQ) ||
		drop && !q.storeNil(g.Body.List[1], recv, q.child) {
		return nil
	}
	call, _ := g.Body.List[0].(*ast.ExprStmt)
	if call == nil {
		return nil
	}
	return q.childMethod(call.X, recv, q.src.close)
}

func (q *nativeCLIFilesInput) closeLease(s ast.Stmt, recv *types.Var, idx int) bool {
	a, _ := s.(*ast.IfStmt)
	f := q.io.closes[a]
	if f == nil || f.statement != a || f.owner != recv || f.file != q.current || f.stdin != q.in || f.call == nil {
		return false
	}
	q.closes[idx] = f
	q.markFields(a)
	return true
}

func nativeCLIFilesAssign(stmt ast.Stmt, tok token.Token, left, right int) *ast.AssignStmt {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != tok || len(a.Lhs) != left || len(a.Rhs) != right {
		return nil
	}
	return a
}

func nativeCLIFilesInt(p *Package, e ast.Expr, want int64) bool {
	v := p.Info.Types[ast.Unparen(e)].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	n, ok := constant.Int64Val(v)
	return ok && n == want
}

func nativeCLIFilesString(p *Package, e ast.Expr, want string) bool {
	v := p.Info.Types[ast.Unparen(e)].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == want
}

func (q *nativeCLIFilesInput) emptyNames(s ast.Stmt, recv *types.Var) bool {
	p := q.src.cli
	g := nativeCLISlurpGuard(s, 3)
	if g == nil || g.Init != nil {
		return false
	}
	b, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if b == nil || b.Op != token.EQL || !nativeCLIFilesInt(p, b.Y, 0) {
		return false
	}
	lenCall, _ := ast.Unparen(b.X).(*ast.CallExpr)
	if lenCall == nil || len(lenCall.Args) != 1 || lenCall.Ellipsis.IsValid() ||
		logicalID(p.Info, lenCall.Fun, false) != types.Universe.Lookup("len") ||
		!q.field(lenCall.Args[0], recv, q.names) || !q.storeEOF(g.Body.List[0], recv, 0) ||
		!nativeCLINullPair(p.Info, g.Body.List[2], false) {
		return false
	}
	q.childEnds[0] = q.childClose(g.Body.List[1], recv, true)
	return q.childEnds[0] != nil
}

func (q *nativeCLIFilesInput) consumeName(one, suffix ast.Stmt, recv *types.Var) *types.Var {
	p := q.src.cli
	a := nativeCLIFilesAssign(one, token.DEFINE, 1, 1)
	b := nativeCLISlurpAssign(suffix, 1)
	if a == nil || b == nil {
		return nil
	}
	v := nativeInputDef(p, a.Lhs[0])
	i, _ := ast.Unparen(a.Rhs[0]).(*ast.IndexExpr)
	s, _ := ast.Unparen(b.Rhs[0]).(*ast.SliceExpr)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) || i == nil ||
		!q.field(i.X, recv, q.names) || !nativeCLIFilesInt(p, i.Index, 0) || s == nil ||
		s.Slice3 || s.High != nil || s.Max != nil || !nativeCLIFilesInt(p, s.Low, 1) ||
		!q.field(s.X, recv, q.names) || !q.field(b.Lhs[0], recv, q.names) {
		return nil
	}
	return v
}

func (q *nativeCLIFilesInput) openOrBorrow(s ast.Stmt, recv, name *types.Var) bool {
	p, open := q.src.cli, q.io.open
	g, _ := s.(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Body == nil || len(g.Body.List) != 1 {
		return false
	}
	b, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if b == nil || b.Op != token.LAND || !q.nilGuard(b.Y, recv, q.in, token.NEQ) {
		return false
	}
	minus, _ := ast.Unparen(b.X).(*ast.BinaryExpr)
	a := nativeCLIFilesAssign(g.Body.List[0], token.ASSIGN, 2, 2)
	if minus == nil || minus.Op != token.EQL || nativeInputUse(p, minus.X) != name ||
		!nativeCLIFilesString(p, minus.Y, "-") || a == nil || !q.field(a.Lhs[0], recv, q.current) ||
		nativeInputUse(p, a.Lhs[1]) != name || !q.field(a.Rhs[0], recv, q.in) ||
		!nativeCLIFilesString(p, a.Rhs[1], "<stdin>") {
		return false
	}
	other, _ := g.Else.(*ast.BlockStmt)
	if other == nil || len(other.List) != 3 || open.owner != recv || open.field != q.current ||
		open.path == nil || p.Info.Uses[open.path] != name || other.List[1] != open.guard || other.List[2] != open.store {
		return false
	}
	call := nativeCLIFilesAssign(other.List[0], token.DEFINE, 2, 1)
	if call == nil || ast.Unparen(call.Rhs[0]) != open.call || open.guard.Body == nil ||
		len(open.guard.Body.List) != 1 {
		return false
	}
	q.openErr, _ = open.guard.Body.List[0].(*ast.ReturnStmt)
	q.markFields(other)
	return q.openErr != nil
}

func (q *nativeCLIFilesInput) setChild(s ast.Stmt, recv, name *types.Var) bool {
	p := q.src.cli
	a := nativeCLISlurpAssign(s, 1)
	if a == nil || !q.field(a.Lhs[0], recv, q.child) {
		return false
	}
	c, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 2 || !q.field(c.Fun, recv, q.make) ||
		!q.field(c.Args[0], recv, q.current) || nativeInputUse(p, c.Args[1]) != name ||
		!types.Identical(p.Info.TypeOf(c), q.src.carrier) {
		return false
	}
	q.create = c
	return true
}

func (q *nativeCLIFilesInput) forwardValue(s ast.Stmt, recv *types.Var) bool {
	p := q.src.cli
	g := nativeCLISlurpGuard(s, 1)
	if g == nil {
		return false
	}
	a := nativeCLIFilesAssign(g.Init, token.DEFINE, 2, 1)
	r, _ := g.Body.List[0].(*ast.ReturnStmt)
	if a == nil || r == nil || len(r.Results) != 2 {
		return false
	}
	v, ok := nativeInputDef(p, a.Lhs[0]), nativeInputDef(p, a.Lhs[1])
	q.next = q.childMethod(a.Rhs[0], recv, q.src.next)
	return q.next != nil && v != nil && ok != nil && nativeInputUse(p, g.Cond) == ok &&
		nativeInputUse(p, r.Results[0]) == v && nativeInputUse(p, r.Results[1]) == ok
}

func (q *nativeCLIFilesInput) matchNext() bool {
	p, d := q.src.cli, q.port.nextBody
	_, recv := nativeInputOwner(p, d)
	if recv == nil || len(d.Body.List) != 2 {
		return false
	}
	outer := nativeCLISlurpGuard(d.Body.List[0], 1)
	loop, _ := d.Body.List[1].(*ast.ForStmt)
	if outer == nil || outer.Init != nil || !q.nilGuard(outer.Cond, recv, q.status, token.NEQ) ||
		!nativeCLINullPair(p.Info, outer.Body.List[0], false) || loop == nil || loop.Body == nil ||
		loop.Init != nil || loop.Cond != nil || loop.Post != nil || len(loop.Body.List) != 4 {
		return false
	}
	b := loop.Body.List
	fill := nativeCLISlurpGuard(b[0], 6)
	if fill == nil || fill.Init != nil || !q.nilGuard(fill.Cond, recv, q.current, token.EQL) {
		return false
	}
	list := fill.Body.List
	name := q.consumeName(list[1], list[2], recv)
	if !q.emptyNames(list[0], recv) || name == nil || !q.openOrBorrow(list[3], recv, name) {
		return false
	}
	q.childEnds[1] = q.childClose(list[4], recv, false)
	return q.childEnds[1] != nil && q.setChild(list[5], recv, name) && q.forwardValue(b[1], recv) &&
		q.closeLease(b[2], recv, 0) && q.storeNil(b[3], recv, q.current)
}

func (q *nativeCLIFilesInput) matchClose() bool {
	p, d := q.src.cli, q.port.closeBody
	_, recv := nativeInputOwner(p, d)
	if recv == nil || len(d.Body.List) != 2 || !nativeCLINullIsNil(p.Info, inputNameTerminal(d.Body.List[1])) {
		return false
	}
	g := nativeCLISlurpGuard(d.Body.List[0], 3)
	return g != nil && g.Init == nil && q.nilGuard(g.Cond, recv, q.current, token.NEQ) &&
		q.closeLease(g.Body.List[0], recv, 1) && q.storeNil(g.Body.List[1], recv, q.current) &&
		q.storeEOF(g.Body.List[2], recv, 1)
}

type nativeCLIFilesProviders struct {
	lease  func(*Package, *nativeInputFileBinding, *nativeInputFileOpenSite, [2]*nativeInputFileCloseSite) bool
	err    func(*Package, *nativeInputFileOpenSite, *ast.ReturnStmt) bool
	child  func(*Package, *types.Var, *ast.CallExpr, *types.Func) bool
	create func(*Package, *types.Var, *ast.CallExpr) bool
	header func(*Package, *types.Var) bool
	eof    func(*Package, *ast.SelectorExpr, *types.Var) bool
}

// Final assembly must own the real stdin and file dynamic types and
// physical separation, actual filename header, and each selected
// same-live child port. This cannot authorize even a different Close.
func (q *nativeCLIFilesInput) ready(src *nativeCLIInputIterSource, fn *types.Func, roles nativeCLIFilesProviders) bool {
	if q == nil || src == nil || q.src != src || q.factory == nil || q.factory.fn != fn ||
		roles.lease == nil || roles.err == nil || roles.child == nil || roles.create == nil ||
		roles.header == nil || roles.eof == nil {
		return false
	}
	p := src.cli
	return roles.lease(p, q.io, q.io.open, q.closes) && roles.err(p, q.io.open, q.openErr) &&
		roles.header(p, q.names) && roles.create(p, q.make, q.create) &&
		roles.child(p, q.child, q.next, src.next) && roles.child(p, q.child, q.childEnds[0], src.close) &&
		roles.child(p, q.child, q.childEnds[1], src.close) &&
		roles.child(p, q.child, q.port.nameBody.forward, src.name) &&
		roles.eof(p, q.eofs[0], q.eof) && roles.eof(p, q.eofs[1], q.eof)
}
