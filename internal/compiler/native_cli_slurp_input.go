package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

//go:embed runtime/cli_slurp_input.rs
var nativeCLISlurpInputRuntime []byte

const nativeCLISlurpInputRustFactory = "crate::go_cli_slurp_input::new_input"

// One owned wrapper; not a structural implementation for interface
// methods. The child is a live handle and its real methods can fail or
// have effects. The parent never holds a Rust owner borrow across them.
type nativeCLISlurpInput struct {
	source    *nativeCLIInputIterSource
	factory   *closedInputNameFactory
	port      nativeCLIInputPorts
	child     *types.Var
	err       *types.Var
	childNext *ast.CallExpr
	childStop *ast.CallExpr
	childName *ast.CallExpr
	assertion *ast.TypeAssertExpr
	failure   *ast.ReturnStmt
	finish    *ast.ReturnStmt
	append    *ast.CallExpr
	slice     types.Type
	eof       *types.Var
	stores    [2]*ast.SelectorExpr
	used      map[*ast.Ident]bool
}

func prepareNativeCLISlurpInput(src *nativeCLIInputIterSource, fn *types.Func) *nativeCLISlurpInput {
	if src == nil || src.cli == nil || src.roster == nil || src.roster.names == nil ||
		src.roster.names.p != src.cli || fn == nil {
		return nil
	}
	p := src.cli
	f := src.roster.factories[fn]
	d := nativeCallAddressDecl(p, fn)
	if f == nil || f.fn != fn || f.owner == nil || f.address == nil || src.box[f.address] != f ||
		f.record == nil || len(f.record.Elts) != 1 || f.parameter == nil ||
		d == nil || d.Body == nil || len(d.Body.List) != 1 || d.Body.List[0] != f.ret {
		return nil
	}
	port := src.ports[f.owner]
	if port.owner != f.owner || port.nameBody == nil || port.nameBody != f.name ||
		f.name.kind != closedInputNameForward || f.name.field == nil || f.name.forward == nil || f.name.read == nil {
		return nil
	}
	shape, _ := f.owner.Underlying().(*types.Struct)
	sig, _ := fn.Type().(*types.Signature)
	if shape == nil || shape.NumFields() != 2 || sig == nil || sig.Recv() != nil || sig.Variadic() ||
		sig.Params().Len() != 1 || sig.Params().At(0) != f.parameter || sig.Results().Len() != 1 ||
		!types.Identical(f.parameter.Type(), src.carrier) || !types.Identical(sig.Results().At(0).Type(), src.carrier) {
		return nil
	}
	child, state := shape.Field(0), shape.Field(1)
	kv, _ := f.record.Elts[0].(*ast.KeyValueExpr)
	if child.Exported() || child.Embedded() || state.Exported() || state.Embedded() ||
		child != f.name.field || !types.Identical(child.Type(), src.carrier) || !goError(state.Type()) ||
		kv == nil || logicalID(p.Info, kv.Key, false) != child || !nativeCallAddressRef(p, kv.Value, f.parameter) {
		return nil
	}
	key, _ := ast.Unparen(kv.Key).(*ast.Ident)
	if key == nil {
		return nil
	}
	q := &nativeCLISlurpInput{
		source: src, factory: f, port: port, child: child, err: state, childName: f.name.forward,
		used: map[*ast.Ident]bool{key: true, f.name.read.Sel: true},
	}
	if !q.matchNext() || !q.matchClose() {
		return nil
	}
	seen := 0
	for _, file := range p.Files {
		for node := range ast.Preorder(file) {
			if id, _ := node.(*ast.Ident); id != nil {
				obj := p.Info.Uses[id]
				if obj == child || obj == state {
					if !q.used[id] {
						return nil // no untracked field alias, write, or reader
					}
					seen++
				}
			}
		}
	}
	if seen != len(q.used) {
		return nil
	}
	return q
}

func (q *nativeCLISlurpInput) field(p *Package, x ast.Expr, recv, field *types.Var) bool {
	n, s := logicalSelector(p.Info, x, types.FieldVal, recv)
	if n == nil || s == nil || len(s.Index()) != 1 || s.Obj() != field {
		return false
	}
	q.used[n.Sel] = true
	return true
}

func (q *nativeCLISlurpInput) fieldGuard(p *Package, test ast.Expr, recv, field *types.Var) bool {
	cond, _ := ast.Unparen(test).(*ast.BinaryExpr)
	return cond != nil && cond.Op == token.NEQ && nativeCLINullIsNil(p.Info, cond.Y) &&
		q.field(p, cond.X, recv, field)
}

func nativeCLISlurpGuard(stmt ast.Stmt, n int) *ast.IfStmt {
	g, _ := stmt.(*ast.IfStmt)
	if g == nil || g.Else != nil || g.Body == nil || len(g.Body.List) != n {
		return nil
	}
	return g
}

func nativeCLISlurpAssign(stmt ast.Stmt, n int) *ast.AssignStmt {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != n || len(a.Rhs) != 1 {
		return nil
	}
	return a
}

func nativeCLISlurpVar(p *Package, stmt ast.Stmt) *types.Var {
	decl, _ := stmt.(*ast.DeclStmt)
	if decl == nil {
		return nil
	}
	g, _ := decl.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	d, _ := g.Specs[0].(*ast.ValueSpec)
	if d == nil || len(d.Names) != 1 || len(d.Values) != 0 {
		return nil
	}
	v, _ := p.Info.Defs[d.Names[0]].(*types.Var)
	return v
}

func nativeCLISlurpTrueReturn(info *types.Info, stmt ast.Stmt) *ast.ReturnStmt {
	r, _ := stmt.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 2 {
		return nil
	}
	v := info.Types[ast.Unparen(r.Results[1])].Value
	if v == nil || v.Kind() != constant.Bool || !constant.BoolVal(v) {
		return nil
	}
	return r
}

func (q *nativeCLISlurpInput) childCall(p *Package, node ast.Expr, recv *types.Var, fn *types.Func) *ast.CallExpr {
	c, _ := ast.Unparen(node).(*ast.CallExpr)
	if c == nil || len(c.Args) != 0 || c.Ellipsis.IsValid() {
		return nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil
	}
	sel := p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.MethodVal || sel.Obj() != fn ||
		!types.Identical(sel.Recv(), q.source.carrier) || !q.field(p, s.X, recv, q.child) {
		return nil
	}
	return c
}

func (q *nativeCLISlurpInput) storeEOF(p *Package, stmt ast.Stmt, recv *types.Var, slot int) bool {
	lhs, rhs := nativeCLINullEOFStore(p.Info, stmt, recv, q.err)
	if lhs == nil || rhs == nil {
		return false
	}
	eof, _ := p.Info.Uses[rhs.Sel].(*types.Var)
	if eof == nil || q.eof != nil && q.eof != eof {
		return false
	}
	q.eof, q.stores[slot], q.used[lhs.Sel] = eof, rhs, true
	return true
}

func (q *nativeCLISlurpInput) matchNext() bool {
	p, d := q.source.cli, q.port.nextBody
	if d == nil || d.Body == nil || len(d.Body.List) != 5 {
		return false
	}
	recv := nativeCallAddressReceiver(p, d)
	if recv == nil {
		return false
	}
	body := d.Body.List
	halt := nativeCLISlurpGuard(body[0], 1)
	vs, v, ok := nativeCLISlurpVar(p, body[1]), nativeCLISlurpVar(p, body[2]), nativeCLISlurpVar(p, body[3])
	if halt == nil || halt.Init != nil || !q.fieldGuard(p, halt.Cond, recv, q.err) ||
		!nativeCLINullPair(p.Info, halt.Body.List[0], false) || vs == nil || v == nil || ok == nil ||
		ordinaryAnyCollectionTag(vs.Type()) != "Array" || !exactRecursiveEmptyInterface(v.Type()) ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) {
		return false
	}
	loop, _ := body[4].(*ast.ForStmt)
	if loop == nil || loop.Init != nil || loop.Post != nil || loop.Cond != nil || loop.Body == nil || len(loop.Body.List) != 4 {
		return false
	}
	b := loop.Body.List
	pull := nativeCLISlurpAssign(b[0], 2)
	stop := nativeCLISlurpGuard(b[1], 2)
	fail := nativeCLISlurpGuard(b[2], 1)
	store := nativeCLISlurpAssign(b[3], 1)
	if pull == nil || !nativeCallAddressRef(p, pull.Lhs[0], v) || !nativeCallAddressRef(p, pull.Lhs[1], ok) ||
		stop == nil || stop.Init != nil || fail == nil || store == nil {
		return false
	}
	q.childNext = q.childCall(p, pull.Rhs[0], recv, q.source.next)
	stopped, _ := ast.Unparen(stop.Cond).(*ast.UnaryExpr)
	q.finish = nativeCLISlurpTrueReturn(p.Info, stop.Body.List[1])
	if q.childNext == nil || stopped == nil || stopped.Op != token.NOT || !nativeCallAddressRef(p, stopped.X, ok) ||
		!q.storeEOF(p, stop.Body.List[0], recv, 0) || q.finish == nil ||
		!nativeCallAddressRef(p, q.finish.Results[0], vs) {
		return false
	}
	a := nativeCLISlurpAssign(fail.Init, 2)
	if a == nil || !q.field(p, a.Lhs[0], recv, q.err) || !nativeCallAddressRef(p, a.Lhs[1], ok) ||
		!nativeCallAddressRef(p, fail.Cond, ok) {
		return false
	}
	q.assertion, _ = ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	if q.assertion == nil || q.assertion.Type == nil || !nativeCallAddressRef(p, q.assertion.X, v) ||
		!goError(p.Info.TypeOf(q.assertion.Type)) {
		return false
	}
	tuple, _ := p.Info.TypeOf(q.assertion).(*types.Tuple)
	q.failure = nativeCLISlurpTrueReturn(p.Info, fail.Body.List[0])
	if tuple == nil || tuple.Len() != 2 || !goError(tuple.At(0).Type()) ||
		!types.Identical(tuple.At(1).Type(), types.Typ[types.Bool]) || q.failure == nil ||
		!q.field(p, q.failure.Results[0], recv, q.err) || !nativeCallAddressRef(p, store.Lhs[0], vs) {
		return false
	}
	q.append, _ = ast.Unparen(store.Rhs[0]).(*ast.CallExpr)
	if q.append == nil || len(q.append.Args) != 2 || q.append.Ellipsis.IsValid() ||
		logicalID(p.Info, q.append.Fun, false) != types.Universe.Lookup("append") ||
		!nativeCallAddressRef(p, q.append.Args[0], vs) || !nativeCallAddressRef(p, q.append.Args[1], v) ||
		!types.Identical(p.Info.TypeOf(q.append), vs.Type()) {
		return false
	}
	q.slice = vs.Type()
	return true
}

func (q *nativeCLISlurpInput) matchClose() bool {
	p, d := q.source.cli, q.port.closeBody
	if d == nil || d.Body == nil || len(d.Body.List) != 2 ||
		!nativeCLINullIsNil(p.Info, inputNameTerminal(d.Body.List[1])) {
		return false
	}
	recv := nativeCallAddressReceiver(p, d)
	if recv == nil {
		return false
	}
	g := nativeCLISlurpGuard(d.Body.List[0], 3)
	if g == nil || g.Init != nil || !q.fieldGuard(p, g.Cond, recv, q.child) {
		return false
	}
	call, _ := g.Body.List[0].(*ast.ExprStmt)
	zero := nativeCLISlurpAssign(g.Body.List[1], 1)
	if call == nil || zero == nil || !q.field(p, zero.Lhs[0], recv, q.child) || !nativeCLINullIsNil(p.Info, zero.Rhs[0]) {
		return false
	}
	q.childStop = q.childCall(p, call.X, recv, q.source.close)
	return q.childStop != nil && q.storeEOF(p, g.Body.List[2], recv, 1)
}

type nativeCLISlurpProviders struct {
	child func(*Package, *types.Var, *ast.CallExpr, *types.Func) bool
	error func(*Package, *ast.TypeAssertExpr, *ast.ReturnStmt, *types.Var) bool
	array func(*Package, *ast.CallExpr, *ast.ReturnStmt, types.Type) bool
	eof   func(*Package, *ast.SelectorExpr, *types.Var) bool
}

// The caller supplies exact admitted sites, not a general family of
// child/error/array operations. The array provider must prove that
// the existing heap-backed Go []any append ABI (16-byte scanned element)
// is genuinely selected. No global emitter flag changes here.
func (q *nativeCLISlurpInput) ready(c *Compiler, src *nativeCLIInputIterSource, fn *types.Func, roles nativeCLISlurpProviders) bool {
	if c == nil || c.heapProfileName != heapMode || c.heapClasses == "" ||
		q == nil || src == nil || src != q.source || q.factory == nil || q.factory.fn != fn ||
		roles.child == nil || roles.error == nil || roles.array == nil || roles.eof == nil {
		return false
	}
	p := src.cli
	return roles.child(p, q.child, q.childNext, src.next) && roles.child(p, q.child, q.childStop, src.close) &&
		roles.child(p, q.child, q.childName, src.name) && roles.error(p, q.assertion, q.failure, q.err) &&
		roles.array(p, q.append, q.finish, q.slice) &&
		roles.eof(p, q.stores[0], q.eof) && roles.eof(p, q.stores[1], q.eof)
}
