package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func closeWorkerShort(s ast.Stmt) (*ast.AssignStmt, bool) {
	d, ok := s.(*ast.AssignStmt)
	return d, ok && d.Tok == token.DEFINE && len(d.Rhs) == 1
}
func closeWorkerRecv(x ast.Expr) *ast.UnaryExpr {
	u, ok := ast.Unparen(x).(*ast.UnaryExpr)
	if !ok || u.Op != token.ARROW {
		return nil
	}
	return u
}
func (a *boundedChannels) workerQueue(st ast.Stmt, typ types.Type) (*types.Var, int64) {
	d, ok := closeWorkerShort(st)
	if !ok || len(d.Lhs) != 1 {
		return nil, 0
	}
	v := a.v(d.Lhs[0], true)
	if v == nil {
		return nil, 0
	}
	q := boundedChannelType(v.Type())
	if q == nil || q.Dir() != types.SendRecv || !types.Identical(q.Elem(), typ) {
		return nil, 0
	}
	c, ok := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
	if !ok || len(c.Args) < 1 || len(c.Args) > 2 || !a.isBuiltin(c.Fun, "make") {
		return nil, 0
	}
	if len(c.Args) == 1 {
		return v, 0
	}
	n := a.workerConstantInt(c.Args[1])
	if n < 0 || n > 64 {
		return nil, 0
	}
	return v, n
}
func (a *boundedChannels) workerConstantInt(x ast.Expr) int64 {
	v := a.e.p.Info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return -1
	}
	n, ok := constant.Int64Val(v)
	if !ok {
		return -1
	}
	return n
}
func closeWorkerCall(s ast.Stmt) *ast.CallExpr {
	st, ok := s.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	c, _ := ast.Unparen(st.X).(*ast.CallExpr)
	return c
}
func scopeWith(vs ...*types.Var) boundedChannelScope {
	s := boundedChannelScope{map[*types.Var]*boundedQueue{}, map[*types.Var]bool{}}
	for _, v := range vs {
		s.live[v] = true
	}
	return s
}

// Admit only the two-endpoint producer/drainer topology: a bounded
// producer loop sends then prints; a sole worker receives until close,
// prints each payload, then prints once and acknowledges. Main waits for
// that acknowledgment before its single drained-channel status read.
func (a *boundedChannels) closeAckWorker(main *ast.FuncDecl) string {
	st := main.Body.List
	if len(a.funcs) != 1 || len(st) < 8 {
		return ""
	}
	data, cap := a.workerQueue(st[0], types.Typ[types.Int])
	ack, ackCap := a.workerQueue(st[1], types.Typ[types.Bool])
	if data == nil || ack == nil {
		return ""
	}
	goStmt, ok := st[2].(*ast.GoStmt)
	if !ok || len(goStmt.Call.Args) != 0 {
		return ""
	}
	fn, ok := ast.Unparen(goStmt.Call.Fun).(*ast.FuncLit)
	if !ok || fn.Type.Params.NumFields() != 0 || fn.Type.Results.NumFields() != 0 || len(fn.Body.List) != 1 {
		return ""
	}
	consume, ok := fn.Body.List[0].(*ast.ForStmt)
	if !ok || consume.Init != nil || consume.Cond != nil || consume.Post != nil || len(consume.Body.List) != 2 {
		return ""
	}
	recv, ok := closeWorkerShort(consume.Body.List[0])
	if !ok || len(recv.Lhs) != 2 {
		return ""
	}
	item, more := a.v(recv.Lhs[0], true), a.v(recv.Lhs[1], true)
	channel := closeWorkerRecv(recv.Rhs[0])
	if item == nil || more == nil || channel == nil || a.v(channel.X, false) != data {
		return ""
	}
	branch, ok := consume.Body.List[1].(*ast.IfStmt)
	if !ok || branch.Init != nil || a.v(branch.Cond, false) != more {
		return ""
	}
	exhausted, ok := branch.Else.(*ast.BlockStmt)
	if !ok || len(exhausted.List) < 2 {
		return ""
	}
	ackSend, ok := exhausted.List[len(exhausted.List)-2].(*ast.SendStmt)
	if !ok || a.v(ackSend.Chan, false) != ack {
		return ""
	}
	value := a.e.p.Info.Types[ast.Unparen(ackSend.Value)].Value
	if value == nil || value.Kind() != constant.Bool {
		return ""
	}
	ret, ok := exhausted.List[len(exhausted.List)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 0 {
		return ""
	}
	producer, ok := st[3].(*ast.ForStmt)
	if !ok || len(producer.Body.List) == 0 {
		return ""
	}
	start, ok := closeWorkerShort(producer.Init)
	if !ok || len(start.Lhs) != 1 {
		return ""
	}
	index := a.v(start.Lhs[0], true)
	if index == nil || index.Type() != types.Typ[types.Int] {
		return ""
	}
	lo := a.workerConstantInt(start.Rhs[0])
	pred, ok := ast.Unparen(producer.Cond).(*ast.BinaryExpr)
	if !ok || pred.Op != token.LEQ || a.v(pred.X, false) != index {
		return ""
	}
	hi := a.workerConstantInt(pred.Y)
	if lo < 0 || hi < lo || hi > 64 {
		return ""
	}
	step, ok := producer.Post.(*ast.IncDecStmt)
	if !ok || step.Tok != token.INC || a.v(step.X, false) != index {
		return ""
	}
	send, ok := producer.Body.List[0].(*ast.SendStmt)
	if !ok || a.v(send.Chan, false) != data || a.v(send.Value, false) != index {
		return ""
	}
	closeCall := closeWorkerCall(st[4])
	if closeCall == nil || !a.isBuiltin(closeCall.Fun, "close") || len(closeCall.Args) != 1 || a.v(closeCall.Args[0], false) != data {
		return ""
	}
	waitIndex := 5
	for waitIndex < len(st) {
		expr, ok := st[waitIndex].(*ast.ExprStmt)
		if ok {
			if w := closeWorkerRecv(expr.X); w != nil && a.v(w.X, false) == ack {
				break
			}
		}
		waitIndex++
	}
	if waitIndex+2 >= len(st) {
		return ""
	}
	post, ok := closeWorkerShort(st[waitIndex+1])
	if !ok || len(post.Lhs) != 2 {
		return ""
	}
	blank, ok := post.Lhs[0].(*ast.Ident)
	status := a.v(post.Lhs[1], true)
	after := closeWorkerRecv(post.Rhs[0])
	if !ok || blank.Name != "_" || status == nil || after == nil || a.v(after.X, false) != data {
		return ""
	}
	receiveOutput := a.purePrints(scopeWith(item, more), branch.Body.List)
	endOutput := a.purePrints(scopeWith(item, more), exhausted.List[:len(exhausted.List)-2])
	sendingOutput := a.purePrints(scopeWith(index), producer.Body.List[1:])
	closeOutput := a.purePrints(scopeWith(), st[5:waitIndex])
	afterOutput := a.purePrints(scopeWith(status), st[waitIndex+2:])
	// Real synchronized queues; close is sender drop, worker observes it
	// only after draining all earlier values. Worker returns the now-drained
	// receiver through the scoped join so the tail checks the same queue.
	return fmt.Sprintf(`pub fn g_main() {
let %s = std::thread::scope(|_g_ch_scope| {
    let (_g_jobs_tx, _g_jobs_rx) = std::sync::mpsc::sync_channel::<i64>(%d);
    let (_g_ack_tx, _g_ack_rx) = std::sync::mpsc::sync_channel(%d);
    let _g_worker = _g_ch_scope.spawn(move || {
        loop {
            let _g_ch_received = _g_jobs_rx.recv();
            let %s = _g_ch_received.is_ok();
            let %s = _g_ch_received.unwrap_or_default();
            if %s {
                %s
            } else {
                %s
                _g_ack_tx.send(%t).expect("proved acknowledgment receiver");
                return _g_jobs_rx;
            }
        }
    });
    for %s in %di64..=%di64 {
        _g_jobs_tx.send(%s).expect("proved job receiver");
        %s
    }
    drop(_g_jobs_tx);
    %s
    let _ = _g_ack_rx.recv().expect("proved acknowledgment sender");
    _g_worker.join().expect("proved finite worker").recv().is_ok()
});
%s}
`, boundedChannelVar(status), cap, ackCap, boundedChannelVar(more), boundedChannelVar(item), boundedChannelVar(more), receiveOutput, endOutput, constant.BoolVal(value), boundedChannelVar(index), lo, hi, boundedChannelVar(index), sendingOutput, closeOutput, afterOutput)
}
