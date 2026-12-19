package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Prove one fresh queue, one finite sending goroutine, one matching
// receive, and no other effects until the receive completes. The join
// cannot create a new observable ordering: the worker ends at the send.
func (a *boundedChannels) oneShotWorker(main *ast.FuncDecl) string {
	pos := 1
	st := main.Body.List
	if len(a.funcs) != 1 || len(st) < 3 {
		return ""
	}
	define, ok := st[0].(*ast.AssignStmt)
	if !ok || define.Tok != token.DEFINE || len(define.Lhs) != 1 || len(define.Rhs) != 1 {
		return ""
	}
	channel := a.v(define.Lhs[0], true)
	if channel == nil {
		return ""
	}
	ct := boundedChannelType(channel.Type())
	if ct == nil || ct.Dir() != types.SendRecv {
		return ""
	}
	makeCall, ok := ast.Unparen(define.Rhs[0]).(*ast.CallExpr)
	if !ok || !a.isBuiltin(makeCall.Fun, "make") || len(makeCall.Args) < 1 || len(makeCall.Args) > 2 {
		return ""
	}
	var cap int64
	if len(makeCall.Args) == 2 {
		v := a.e.p.Info.Types[makeCall.Args[1]].Value
		if v == nil || v.Kind() != constant.Int {
			return ""
		}
		cap, ok = constant.Int64Val(v)
		if !ok || cap < 0 || cap > 64 {
			return ""
		}
	}
	worker, ok := st[pos].(*ast.GoStmt)
	if !ok || len(worker.Call.Args) != 0 || worker.Call.Ellipsis.IsValid() {
		return ""
	}
	fn, ok := ast.Unparen(worker.Call.Fun).(*ast.FuncLit)
	if !ok || fn.Type.Params.NumFields() != 0 || fn.Type.Results.NumFields() != 0 || len(fn.Body.List) != 1 {
		return ""
	}
	send, ok := fn.Body.List[0].(*ast.SendStmt)
	if !ok || a.v(send.Chan, false) != channel {
		return ""
	}
	tv := a.e.p.Info.Types[ast.Unparen(send.Value)]
	if tv.Value == nil || boundedChannelScalar(tv.Type) != boundedChannelScalar(ct.Elem()) {
		return ""
	}
	read, ok := st[pos+1].(*ast.AssignStmt)
	if !ok || read.Tok != token.DEFINE || len(read.Lhs) != 1 || len(read.Rhs) != 1 {
		return ""
	}
	target := a.v(read.Lhs[0], true)
	recv, ok := ast.Unparen(read.Rhs[0]).(*ast.UnaryExpr)
	if target == nil || !ok || recv.Op != token.ARROW || a.v(recv.X, false) != channel {
		return ""
	}
	scope := boundedChannelScope{map[*types.Var]*boundedQueue{}, map[*types.Var]bool{target: true}}
	tail := a.purePrints(scope, st[pos+2:])
	value := a.e.constant(tv, send.Value, ct.Elem())
	receive := "_g_ch_packet"
	if boundedChannelScalar(ct.Elem()) == types.Typ[types.String] {
		// Str can have Rc storage. Cross the thread boundary only with
		// freshly owned raw bytes, then construct Str on the receiving thread.
		value = "(" + value + ").bytes().to_vec()"
		receive = "crate::go_string::Str::new(&_g_ch_packet)"
	}
	return fmt.Sprintf(`pub fn g_main() {
let %s = std::thread::scope(|_g_ch_scope| {
    let (_g_ch_tx, _g_ch_rx) = std::sync::mpsc::sync_channel(%d);
    _g_ch_scope.spawn(move || _g_ch_tx.send(%s).expect("proved receiver"));
    let _g_ch_packet = _g_ch_rx.recv().expect("proved sender");
    %s
});
%s}
`, boundedChannelVar(target), cap, value, receive, tail)
}
