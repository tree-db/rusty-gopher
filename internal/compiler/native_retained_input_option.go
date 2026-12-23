package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeRetainedInputOptionBindings struct {
	factory, compile, callInternal, pull, next, normalize *types.Func
	sourceField, expressionName, expressionArgs           *types.Var
	receiver, protocol, denied, option                    *types.Named
	stockNewError                                         *types.Func
}

// The CompilerOption captures the evaluated interface value. The VM
// callback's method value captures the compiler pointer instead and reads
// that pointer's input slot when invoked, never during compilation.
// Re-evaluating the source factory, moving the c.inputIter read, or
// substituting a CLI local that has subsequently been rebound is incorrect.
type nativeRetainedInputOption struct {
	pkg          *Package
	bind         nativeRetainedInputOptionBindings
	packets      *ordinaryVMCallPacket
	factory      *ast.FuncDecl
	parameter    *types.Var
	apply        *ast.FuncLit
	slotWrite    *ast.SelectorExpr
	compileGuard *ast.IfStmt
	guardRead    *ast.SelectorExpr
	packet       *ast.CompositeLit
	methodValue  *ast.SelectorExpr
	pull         *ast.FuncDecl
	liveRead     *ast.SelectorExpr
	next         *ast.CallExpr
	exhausted    *ast.CallExpr
	normalized   *ast.CallExpr
}

func prepareNativeRetainedInputOption(p *Package, b nativeRetainedInputOptionBindings,
	calls *ordinaryVMCallPacket,
) *nativeRetainedInputOption {
	if p == nil || p.Type == nil || p.Info == nil || calls == nil || calls.pkg != p ||
		b.sourceField == nil || b.expressionName == nil || b.expressionArgs == nil ||
		b.protocol == nil || b.receiver == nil || b.denied == nil || b.option == nil ||
		b.receiver.Obj().Pkg() != p.Type || b.protocol.Obj().Pkg() != p.Type || b.option.Obj().Pkg() != p.Type ||
		b.receiver.Obj().Exported() || !b.sourceField.IsField() ||
		!types.Identical(b.sourceField.Type(), b.protocol) {
		return nil
	}
	for _, f := range []*types.Func{b.factory, b.compile, b.callInternal, b.pull, b.next, b.normalize} {
		if f == nil || f.Pkg() != p.Type {
			return nil
		}
	}
	stock := b.stockNewError
	if stock == nil || stock.Pkg() == nil || stock.Pkg().Path() != "errors" ||
		stock.Pkg().Scope().Lookup("New") != stock {
		return nil
	}
	ownsImport := false
	for _, imp := range p.Type.Imports() {
		ownsImport = ownsImport || imp == stock.Pkg()
	}
	iface, _ := b.protocol.Underlying().(*types.Interface)
	if !ownsImport || iface == nil || iface.NumMethods() != 1 || iface.Method(0) != b.next ||
		ordinaryVMCallableSignature(b.pull.Type()) == nil {
		return nil
	}
	recv := types.NewPointer(b.receiver)
	for _, f := range []*types.Func{b.compile, b.callInternal, b.pull} {
		t := f.Type().(*types.Signature)
		if t.Recv() == nil || !types.Identical(t.Recv().Type(), recv) {
			return nil
		}
	}
	q := &nativeRetainedInputOption{
		pkg: p, bind: b, packets: calls, factory: logicalDecl(p, b.factory), pull: logicalDecl(p, b.pull),
	}
	compile := logicalDecl(p, b.compile)
	if q.factory == nil || q.pull == nil || compile == nil ||
		!q.checkFactory(recv) || !q.checkCompile(compile) || !q.checkPull() || !q.ownsSlot() {
		return nil
	}
	return q
}

func (q *nativeRetainedInputOption) checkFactory(recv types.Type) bool {
	d, p := q.factory, q.pkg
	s := q.bind.factory.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 || s.Params().Len() != 1 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), q.bind.protocol) || !types.Identical(s.Results().At(0).Type(), q.bind.option) ||
		len(d.Body.List) != 1 || len(d.Type.Params.List) != 1 || len(d.Type.Params.List[0].Names) != 1 {
		return false
	}
	outer, _ := types.Unalias(s.Results().At(0).Type()).Underlying().(*types.Signature)
	if outer == nil || outer.Variadic() || outer.Params().Len() != 1 || outer.Results().Len() != 0 ||
		!types.Identical(outer.Params().At(0).Type(), recv) {
		return false
	}
	ret := nativeRetainedInputOneReturn(d.Body.List[0], 1)
	if ret == nil {
		return false
	}
	lit, _ := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
	if lit == nil || len(lit.Body.List) != 1 || len(lit.Type.Params.List) != 1 ||
		len(lit.Type.Params.List[0].Names) != 1 {
		return false
	}
	c, _ := p.Info.Defs[lit.Type.Params.List[0].Names[0]].(*types.Var)
	actual, _ := p.Info.Defs[d.Type.Params.List[0].Names[0]].(*types.Var)
	store := nativeVMF64Assignment(lit.Body.List[0], token.ASSIGN, 1, 1)
	if c == nil || !types.Identical(c.Type(), recv) || actual == nil || store == nil ||
		!nativeVMWireStackRef(p, store.Rhs[0], actual) {
		return false
	}
	field, _ := ast.Unparen(store.Lhs[0]).(*ast.SelectorExpr)
	if !nativeRetainedInputField(p, field, q.bind.sourceField) || !nativeVMWireStackRef(p, field.X, c) {
		return false
	}
	q.apply, q.parameter, q.slotWrite = lit, actual, field
	return true
}

func nativeRetainedInputString(p *Package, x ast.Expr, want string) bool {
	tv := p.Info.Types[x]
	return tv.Value != nil && tv.Value.Kind() == constant.String && constant.StringVal(tv.Value) == want
}

func nativeRetainedInputBool(p *Package, x ast.Expr, want bool) bool {
	tv := p.Info.Types[x]
	return tv.Value != nil && tv.Value.Kind() == constant.Bool && constant.BoolVal(tv.Value) == want
}

func (q *nativeRetainedInputOption) checkCompile(d *ast.FuncDecl) bool {
	p := q.pkg
	recv := nativeRetainedInputReceiver(p, d)
	if len(d.Type.Params.List) != 1 || len(d.Type.Params.List[0].Names) != 1 {
		return false
	}
	item, _ := p.Info.Defs[d.Type.Params.List[0].Names[0]].(*types.Var)
	for n := range ast.Preorder(d.Body) {
		arm, _ := n.(*ast.CaseClause)
		if arm == nil || len(arm.List) != 1 || !nativeRetainedInputString(p, arm.List[0], "input") {
			continue
		}
		if q.compileGuard != nil || len(arm.Body) != 2 {
			return false
		}
		guard, _ := arm.Body[0].(*ast.IfStmt)
		ret := nativeRetainedInputOneReturn(arm.Body[1], 1)
		if guard == nil || guard.Init != nil || guard.Else != nil || guard.Body == nil ||
			len(guard.Body.List) != 1 || ret == nil {
			return false
		}
		cmp, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
		no := nativeRetainedInputOneReturn(guard.Body.List[0], 1)
		if cmp == nil || cmp.Op != token.EQL || !p.Info.Types[cmp.Y].IsNil() || no == nil {
			return false
		}
		f, _ := ast.Unparen(cmp.X).(*ast.SelectorExpr)
		addr, _ := ast.Unparen(no.Results[0]).(*ast.UnaryExpr)
		if !nativeRetainedInputField(p, f, q.bind.sourceField) || !nativeVMWireStackRef(p, f.X, recv) ||
			addr == nil || addr.Op != token.AND {
			return false
		}
		lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
		call, callSel := nativeRetainedInputMethod(p, ret.Results[0], q.bind.callInternal, 4)
		if lit == nil || !types.Identical(p.Info.TypeOf(lit), q.bind.denied) || len(lit.Elts) != 0 ||
			call == nil || !nativeVMWireStackRef(p, callSel.X, recv) ||
			!nativeRetainedInputBool(p, call.Args[2], true) {
			return false
		}
		packet, _ := ast.Unparen(call.Args[0]).(*ast.CompositeLit)
		args, _ := ast.Unparen(call.Args[1]).(*ast.SelectorExpr)
		indexing, _ := ast.Unparen(call.Args[3]).(*ast.UnaryExpr)
		if packet == nil || len(packet.Elts) != 3 || !nativeRetainedInputSmall(packet.Elts[1], "0") ||
			!nativeRetainedInputField(p, args, q.bind.expressionArgs) || !nativeVMWireStackRef(p, args.X, item) ||
			indexing == nil || indexing.Op != token.SUB || !nativeRetainedInputSmall(indexing.X, "1") {
			return false
		}
		label, _ := ast.Unparen(packet.Elts[2]).(*ast.SelectorExpr)
		if !nativeRetainedInputField(p, label, q.bind.expressionName) || !nativeVMWireStackRef(p, label.X, item) {
			return false
		}
		callee, _ := ast.Unparen(q.packets.literals[packet]).(*ast.SelectorExpr)
		if callee == nil || ast.Unparen(packet.Elts[0]) != callee || !nativeVMWireStackRef(p, callee.X, recv) {
			return false
		}
		provider, ok := ordinaryVMCheckedProvider(p, callee)
		if !ok || provider.fn != q.bind.pull || provider.receiver != callee || provider.owner != q.bind.receiver {
			return false
		}
		q.compileGuard, q.guardRead, q.packet, q.methodValue = guard, f, packet, callee
	}
	return q.compileGuard != nil
}

func (q *nativeRetainedInputOption) checkPull() bool {
	d, p := q.pull, q.pkg
	recv := nativeRetainedInputReceiver(p, d)
	if recv == nil || len(d.Body.List) != 3 {
		return false
	}
	read, _ := d.Body.List[0].(*ast.AssignStmt)
	guard, _ := d.Body.List[1].(*ast.IfStmt)
	ret := nativeRetainedInputOneReturn(d.Body.List[2], 1)
	if read == nil || read.Tok != token.DEFINE || len(read.Lhs) != 2 || len(read.Rhs) != 1 ||
		guard == nil || guard.Init != nil || guard.Else != nil || guard.Body == nil ||
		len(guard.Body.List) != 1 || ret == nil {
		return false
	}
	actual, ok := ordinaryKeysDefined(p.Info, read.Lhs[0]), ordinaryKeysDefined(p.Info, read.Lhs[1])
	next, _ := ast.Unparen(read.Rhs[0]).(*ast.CallExpr)
	not, _ := ast.Unparen(guard.Cond).(*ast.UnaryExpr)
	if actual == nil || !exactRecursiveEmptyInterface(actual.Type()) || ok == nil ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) || next == nil ||
		next.Ellipsis.IsValid() || len(next.Args) != 0 || not == nil || not.Op != token.NOT ||
		!nativeVMWireStackRef(p, not.X, ok) {
		return false
	}
	n, _ := ast.Unparen(next.Fun).(*ast.SelectorExpr)
	s := p.Info.Selections[n]
	if n == nil || s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 ||
		s.Obj() != q.bind.next || !types.Identical(s.Recv(), q.bind.protocol) {
		return false
	}
	field, _ := ast.Unparen(n.X).(*ast.SelectorExpr)
	if !nativeRetainedInputField(p, field, q.bind.sourceField) || !nativeVMWireStackRef(p, field.X, recv) {
		return false
	}
	end := nativeRetainedInputOneReturn(guard.Body.List[0], 1)
	if end == nil {
		return false
	}
	brk, _ := ast.Unparen(end.Results[0]).(*ast.CallExpr)
	norm, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if brk == nil || brk.Ellipsis.IsValid() || len(brk.Args) != 1 || !nativeRetainedInputString(p, brk.Args[0], "break") ||
		norm == nil || norm.Ellipsis.IsValid() || len(norm.Args) != 1 || !nativeVMWireStackRef(p, norm.Args[0], actual) {
		return false
	}
	stock, _ := ast.Unparen(brk.Fun).(*ast.SelectorExpr)
	normalize, _ := ast.Unparen(norm.Fun).(*ast.Ident)
	if stock == nil || p.Info.Uses[stock.Sel] != q.bind.stockNewError || p.Info.Selections[stock] != nil ||
		normalize == nil || p.Info.Uses[normalize] != q.bind.normalize {
		return false
	}
	q.liveRead, q.next, q.exhausted, q.normalized = field, next, brk, norm
	return true
}

func (q *nativeRetainedInputOption) ownsSlot() bool {
	seen := map[*ast.Ident]bool{q.slotWrite.Sel: true, q.guardRead.Sel: true, q.liveRead.Sel: true}
	p := q.pkg
	for _, f := range p.Files {
		for n := range ast.Preorder(f) {
			lit, _ := n.(*ast.CompositeLit)
			if lit != nil && types.Identical(p.Info.TypeOf(lit), q.bind.receiver) {
				for _, e := range lit.Elts {
					if _, keyed := e.(*ast.KeyValueExpr); !keyed {
						return false
					}
				}
			}
		}
	}
	for id, obj := range p.Info.Uses {
		if obj == q.bind.sourceField && !seen[id] {
			return false
		}
	}
	return len(seen) == 3
}

func nativeRetainedInputOneReturn(stmt ast.Stmt, count int) *ast.ReturnStmt {
	r, _ := stmt.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != count {
		return nil
	}
	return r
}

func nativeRetainedInputField(p *Package, expr *ast.SelectorExpr, field *types.Var) bool {
	if expr == nil || field == nil {
		return false
	}
	s := p.Info.Selections[expr]
	return s != nil && s.Kind() == types.FieldVal && len(s.Index()) == 1 && s.Obj() == field
}

func nativeRetainedInputReceiver(p *Package, d *ast.FuncDecl) *types.Var {
	if d == nil {
		return nil
	}
	fn, _ := p.Info.Defs[d.Name].(*types.Func)
	if fn == nil {
		return nil
	}
	return fn.Type().(*types.Signature).Recv()
}

func nativeRetainedInputMethod(p *Package, expr ast.Expr, method *types.Func, arity int) (*ast.CallExpr, *ast.SelectorExpr) {
	call, sel, fn := ordinaryNormalizeBoundCall(p, expr)
	if call == nil || fn != method || call.Ellipsis.IsValid() || len(call.Args) != arity {
		return nil, nil
	}
	return call, sel
}

func nativeRetainedInputSmall(expr ast.Expr, exact string) bool {
	lit, _ := ast.Unparen(expr).(*ast.BasicLit)
	return lit != nil && lit.Kind == token.INT && lit.Value == exact
}
