package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

// A reusable private Buffer owner does not by itself authorize its
// enclosing Writer. This plan binds the real slice view, live write,
// post-call reset and independent encode/flush error precedence. It
// neither admits an io import nor invokes a translated Writer.
type preparedNativeCLIBufferDrain struct {
	p                          *Package
	owner                      *types.Named
	buffer, output, formal      *types.Var
	bufferPlan                 *privateByteBufferFieldPlan
	encode, flush, marshal     *types.Func
	write, bytes, reset        *ast.CallExpr
	bufferArg                  *ast.SelectorExpr
	bind                       *ast.AssignStmt
	normalFlush, thresholdFlush *ast.CallExpr
}

func cliDrainIdent(info *types.Info, x ast.Expr, def bool) types.Object {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	if def {
		return info.Defs[id]
	}
	return info.Uses[id]
}

func cliDrainCall(x ast.Expr) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	return call
}

func cliDrainExpression(st ast.Stmt) *ast.CallExpr {
	x, _ := st.(*ast.ExprStmt)
	if x == nil {
		return nil
	}
	return cliDrainCall(x.X)
}

func cliDrainInit(info *types.Info, st ast.Stmt) (*types.Var, *ast.CallExpr) {
	a, _ := st.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	v, _ := cliDrainIdent(info, a.Lhs[0], true).(*types.Var)
	return v, cliDrainCall(a.Rhs[0])
}

func cliDrainNE(info *types.Info, x ast.Expr, owner *types.Var) ast.Expr {
	b, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if b == nil || b.Op != token.NEQ || cliDrainIdent(info, b.X, false) != owner {
		return nil
	}
	return b.Y
}

func cliDrainConstInt(info *types.Info, x ast.Expr) (int64, bool) {
	v := info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

func cliDrainSelection(p *Package, call *ast.CallExpr, recv *types.Var, method *types.Func) *ast.SelectorExpr {
	if call == nil || call.Ellipsis.IsValid() || recv == nil || method == nil {
		return nil
	}
	x, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if x == nil || cliDrainIdent(p.Info, x.X, false) != recv {
		return nil
	}
	s := p.Info.Selections[x]
	if s == nil || s.Kind() != types.MethodVal || s.Obj() != method || len(s.Index()) != 1 ||
		!types.Identical(s.Recv(), recv.Type()) {
		return nil
	}
	return x
}

func cliDrainField(p *Package, x ast.Expr, owner *types.Named, recv, fld *types.Var) *ast.SelectorExpr {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || fld == nil || privateBufferFieldReceiver(p.Info, s, owner) != recv ||
		p.Info.Uses[s.Sel] != fld {
		return nil
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || m.Obj() != fld || len(m.Index()) != 1 {
		return nil
	}
	return s
}

func cliDrainFunc(p *Package, owner *types.Named, d *ast.FuncDecl, arity int) (*types.Func, *types.Signature) {
	if d == nil || d.Body == nil || d.Recv == nil {
		return nil, nil
	}
	fn, _ := p.Info.Defs[d.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil, nil
	}
	s := fn.Type().(*types.Signature)
	if s.Recv() == nil || !types.Identical(s.Recv().Type(), types.NewPointer(owner)) || s.Variadic() ||
		s.Params().Len() != arity || s.Results().Len() != 1 || !goError(s.Results().At(0).Type()) {
		return nil, nil
	}
	return fn, s
}

func cliDrainOnlyReturn(info *types.Info, stmt ast.Stmt, want *types.Var) bool {
	r, _ := stmt.(*ast.ReturnStmt)
	return r != nil && len(r.Results) == 1 && cliDrainIdent(info, r.Results[0], false) == want
}

func prepareNativeCLIBufferDrain(
	p *Package, owner *types.Named, buffer, output *types.Var, owned *privateByteBufferFieldPlan,
	dEncode, dFlush, dMarshal *ast.FuncDecl,
) *preparedNativeCLIBufferDrain {
	if p == nil || p.Info == nil || p.Type == nil || owner == nil || owner.Obj().Pkg() != p.Type ||
		owned == nil || buffer == nil || output == nil || buffer == output ||
		buffer.Pkg() != p.Type || output.Pkg() != p.Type || output.Exported() || output.Embedded() {
		return nil
	}
	buf := privateStockBufferPointer(buffer.Type())
	writer, _ := types.Unalias(output.Type()).(*types.Named)
	if buf == nil || writer == nil || writer.Obj().Pkg() == nil || writer.Obj().Pkg().Path() != "io" ||
		writer.Obj().Pkg().Scope().Lookup("Writer") != writer.Obj() {
		return nil
	}
	wIFace, _ := writer.Underlying().(*types.Interface)
	if wIFace == nil || wIFace.NumMethods() != 1 || wIFace.Method(0).Pkg() != writer.Obj().Pkg() || wIFace.Method(0).Name() != "Write" {
		return nil
	}
	canonicalWrite := wIFace.Method(0)
	wt := canonicalWrite.Type().(*types.Signature)
	if wt.Variadic() || wt.Params().Len() != 1 || !goBytes(wt.Params().At(0).Type()) ||
		wt.Results().Len() != 2 || wt.Results().At(0).Type() != types.Typ[types.Int] || !goError(wt.Results().At(1).Type()) {
		return nil
	}
	enc, et := cliDrainFunc(p, owner, dEncode, 1)
	flush, ft := cliDrainFunc(p, owner, dFlush, 0)
	marshal, mt := cliDrainFunc(p, owner, dMarshal, 2)
	if enc == nil || flush == nil || marshal == nil ||
		!types.Identical(et.Params().At(0).Type(), types.Universe.Lookup("any").Type()) || !types.Identical(et.Params().At(0).Type(), mt.Params().At(0).Type()) ||
		!types.Identical(mt.Params().At(1).Type(), writer) ||
		len(dFlush.Body.List) != 3 || len(dMarshal.Body.List) != 4 || len(dEncode.Body.List) != 3 {
		return nil
	}
	info := p.Info
	fb, mb, eb := dFlush.Body.List, dMarshal.Body.List, dEncode.Body.List
	assign, _ := fb[0].(*ast.AssignStmt)
	if assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 2 || len(assign.Rhs) != 1 {
		return nil
	}
	blank, _ := ast.Unparen(assign.Lhs[0]).(*ast.Ident)
	status, _ := cliDrainIdent(info, assign.Lhs[1], true).(*types.Var)
	wcall := cliDrainCall(assign.Rhs[0])
	if blank == nil || blank.Name != "_" || status == nil || !goError(status.Type()) ||
		wcall == nil || len(wcall.Args) != 1 || wcall.Ellipsis.IsValid() || !cliDrainOnlyReturn(info, fb[2], status) {
		return nil
	}
	s, _ := ast.Unparen(wcall.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil
	}
	outputUse := cliDrainField(p, s.X, owner, ft.Recv(), output)
	selectedWrite, expectedWrite := info.Selections[s], types.NewMethodSet(writer).Lookup(nil, "Write")
	if outputUse == nil || selectedWrite == nil || expectedWrite == nil ||
		selectedWrite.Kind() != types.MethodVal || selectedWrite.Obj() != canonicalWrite ||
		expectedWrite.Obj() != canonicalWrite || !slices.Equal(selectedWrite.Index(), expectedWrite.Index()) {
		return nil
	}
	view, clear := cliDrainCall(wcall.Args[0]), cliDrainExpression(fb[1])
	viewSel, viewMethod := privateStockBufferMethod(info, view, buf)
	resetSel, resetMethod := privateStockBufferMethod(info, clear, buf)
	if viewMethod == nil || resetMethod == nil || viewMethod.Name() != "Bytes" || resetMethod.Name() != "Reset" ||
		len(view.Args) != 0 || len(clear.Args) != 0 || !owned.orderReads[view] {
		return nil
	}
	bufferArg := cliDrainField(p, viewSel.X, owner, ft.Recv(), buffer)
	if bufferArg == nil || cliDrainField(p, resetSel.X, owner, ft.Recv(), buffer) == nil {
		return nil
	}

	bind, _ := mb[0].(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.ASSIGN || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 ||
		cliDrainIdent(info, bind.Rhs[0], false) != mt.Params().At(1) {
		return nil
	}
	outputBind := cliDrainField(p, bind.Lhs[0], owner, mt.Recv(), output)
	err, ecall := cliDrainInit(info, mb[1])
	ferrClause, _ := mb[2].(*ast.IfStmt)
	if outputBind == nil || err == nil || !goError(err.Type()) || cliDrainSelection(p, ecall, mt.Recv(), enc) == nil ||
		len(ecall.Args) != 1 || cliDrainIdent(info, ecall.Args[0], false) != mt.Params().At(0) ||
		ferrClause == nil || ferrClause.Else != nil || len(ferrClause.Body.List) != 1 || !cliDrainOnlyReturn(info, mb[3], err) {
		return nil
	}
	ferr, fcall := cliDrainInit(info, ferrClause.Init)
	finalFlush := cliDrainSelection(p, fcall, mt.Recv(), flush)
	and, _ := ast.Unparen(ferrClause.Cond).(*ast.BinaryExpr)
	if ferr == nil || !goError(ferr.Type()) || finalFlush == nil || len(fcall.Args) != 0 ||
		and == nil || and.Op != token.LAND ||
		cliDrainIdent(info, cliDrainNE(info, and.X, ferr), false) != types.Universe.Lookup("nil") {
		return nil
	}
	eq, _ := ast.Unparen(and.Y).(*ast.BinaryExpr)
	errSet, _ := ferrClause.Body.List[0].(*ast.AssignStmt)
	if eq == nil || eq.Op != token.EQL || cliDrainIdent(info, eq.X, false) != err ||
		cliDrainIdent(info, eq.Y, false) != types.Universe.Lookup("nil") || errSet == nil ||
		errSet.Tok != token.ASSIGN || len(errSet.Lhs) != 1 || len(errSet.Rhs) != 1 ||
		cliDrainIdent(info, errSet.Lhs[0], false) != err || cliDrainIdent(info, errSet.Rhs[0], false) != ferr {
		return nil
	}

	// A threshold flush must use exactly the same live writer and return
	// its status. The marshal initializer still flushes again even on
	// failure; never move that call inside the err-nil condition.
	trigger, _ := eb[1].(*ast.IfStmt)
	if trigger == nil || trigger.Init != nil || trigger.Else != nil || len(trigger.Body.List) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(trigger.Cond).(*ast.BinaryExpr)
	ret, _ := trigger.Body.List[0].(*ast.ReturnStmt)
	if cmp == nil || cmp.Op != token.GTR || ret == nil || len(ret.Results) != 1 {
		return nil
	}
	count := cliDrainCall(cmp.X)
	ls, lm := privateStockBufferMethod(info, count, buf)
	n, exact := cliDrainConstInt(info, cmp.Y)
	mid := cliDrainCall(ret.Results[0])
	midFlush := cliDrainSelection(p, mid, et.Recv(), flush)
	if lm == nil || lm.Name() != "Len" || cliDrainField(p, ls.X, owner, et.Recv(), buffer) == nil ||
		len(count.Args) != 0 || !exact || n != 8*1024 || midFlush == nil || len(mid.Args) != 0 {
		return nil
	}
	for id, o := range info.Uses {
		if o == output && id != outputBind.Sel && id != outputUse.Sel ||
			o == flush && id != finalFlush.Sel && id != midFlush.Sel {
			return nil
		}
	}
	return &preparedNativeCLIBufferDrain{
		p: p, owner: owner, buffer: buffer, output: output, formal: mt.Params().At(1),
		bufferPlan: owned, encode: enc, marshal: marshal, flush: flush,
		write: wcall, bytes: view, reset: clear, bufferArg: bufferArg, bind: bind,
		normalFlush: fcall, thresholdFlush: mid,
	}
}

// Generic Writer.Callable is not a synchronous output owner certificate.
// Expected boundary contract: whole original caller custody plus a
// native known Writer that cannot retain this view, write into this
// private owner, or reenter it. Confirm the same physical candidate.
func (q *preparedNativeCLIBufferDrain) ready(
	p *Package, retained *privateByteBufferFieldPlan,
	prove func(p *Package, bind *ast.AssignStmt, formal *types.Var, sink *ast.CallExpr) bool,
) bool {
	return q != nil && q.p == p && retained != nil && q.bufferPlan == retained &&
		retained.orderReads[q.bytes] && prove != nil && prove(p, q.bind, q.formal, q.write)
}
