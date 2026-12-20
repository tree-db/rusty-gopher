package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Admit one consumer that alternates between data receives and a final
// cancel send. Those phases cannot overlap, because both Go channels
// are unbuffered, owned by just these two participants, and there is no
// post-cancel work. A command rendezvous registers the peer's next
// operation; a separate data rendezvous actually delivers the value.
func (a *boundedChannels) intDisjointCancelSelect(main *ast.FuncDecl) (string, *ast.FuncDecl, string) {
	no := func() (string, *ast.FuncDecl, string) { return "", nil, "" }
	st := main.Body.List
	if len(a.funcs) != 2 || len(st) < 4 || len(st) > 12 {
		return no()
	}
	first, cap1 := a.workerQueue(st[0], types.Typ[types.Int])
	second, cap2 := a.workerQueue(st[1], types.Typ[types.Int])
	if first == nil || second == nil || first == second || cap1 != 0 || cap2 != 0 {
		return no()
	}
	call := closeWorkerCall(st[3])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return no()
	}
	data, cancel := a.v(call.Args[0], false), a.v(call.Args[1], false)
	if !((data == first && cancel == second) || (data == second && cancel == first)) {
		return no()
	}
	p, c := a.e.p, a.e.c
	f, ok := workerUse(p, call.Fun).(*types.Func)
	if !ok || a.funcs[f] == nil || a.funcs[f] == main {
		return no()
	}
	spawn, ok := st[2].(*ast.GoStmt)
	if !ok || len(spawn.Call.Args) != 0 {
		return no()
	}
	peer, ok := ast.Unparen(spawn.Call.Fun).(*ast.FuncLit)
	if !ok || peer.Type.Params.NumFields() != 0 || peer.Type.Results.NumFields() != 0 || len(peer.Body.List) != 2 {
		return no()
	}
	repeat, ok := peer.Body.List[0].(*ast.ForStmt)
	if !ok || len(repeat.Body.List) != 1 {
		return no()
	}
	init, ok := closeWorkerShort(repeat.Init)
	if !ok || len(init.Lhs) != 1 {
		return no()
	}
	i := a.v(init.Lhs[0], true)
	lo, lok := workerConstInt(p, init.Rhs[0])
	pred, pok := ast.Unparen(repeat.Cond).(*ast.BinaryExpr)
	step, sok := repeat.Post.(*ast.IncDecStmt)
	if i == nil || !types.Identical(i.Type(), types.Typ[types.Int]) || !lok || lo < -32 || lo > 32 ||
		!pok || pred.Op != token.LSS || a.v(pred.X, false) != i ||
		!sok || step.Tok != token.INC || a.v(step.X, false) != i {
		return no()
	}
	hi, ok := workerConstInt(p, pred.Y)
	if !ok || hi < -32 || hi > 1024 {
		return no()
	}
	print := closeWorkerCall(repeat.Body.List[0])
	if print == nil || len(print.Args) != 1 || print.Ellipsis.IsValid() || !plainPrintlnIdentity(c.standardImportedFunc(p, print)) {
		return no()
	}
	r := closeWorkerRecv(print.Args[0])
	stop, ok := peer.Body.List[1].(*ast.SendStmt)
	if r == nil || a.v(r.X, false) != data || !ok || a.v(stop.Chan, false) != cancel {
		return no()
	}
	cancelValue, ok := workerConstInt(p, stop.Value)
	if !ok {
		return no()
	}
	body, ok := a.disjointSelectProducer(f, a.funcs[f])
	if !ok {
		return no()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn %s() {\n", c.readableName(p.Info.Defs[main.Name], main.Name.Name))
	b.WriteString("std::thread::scope(|scope| {\nlet (data_tx, data_rx) = std::sync::mpsc::sync_channel::<i64>(0);\n")
	b.WriteString("// None registers a data receive; Some carries the peer's cancel message.\nlet (intent_tx, intent_rx) = std::sync::mpsc::sync_channel::<Option<i64>>(0);\n")
	fmt.Fprintf(&b, "scope.spawn(move || {\nuse std::io::Write as _;\nfor _ in (%di64)..(%di64) {\n", lo, hi)
	b.WriteString("intent_tx.send(None).expect(\"proved select receiver\");\nlet value = data_rx.recv().expect(\"proved data send\");\nlet _ = writeln!(std::io::stdout().lock(), \"{}\", value);\n}\n")
	fmt.Fprintf(&b, "intent_tx.send(Some(%di64)).expect(\"proved cancel receiver\");\n});\n", cancelValue)
	fmt.Fprintf(&b, "crate::%s(data_tx, intent_rx);\n});\n", c.layoutPackageMember(p.ImportPath, f, f.Name()))
	for _, tail := range st[4:] {
		code, ok := a.producerDrainPrint(scopeWith(), tail)
		if !ok {
			return no()
		}
		b.WriteString(code)
	}
	b.WriteString("}\n")
	return b.String(), a.funcs[f], body
}

func (a *boundedChannels) disjointSelectProducer(f *types.Func, d *ast.FuncDecl) (string, bool) {
	sig := f.Type().(*types.Signature)
	p := sig.Params()
	if p.Len() != 2 || len(d.Body.List) != 2 {
		return "", false
	}
	data, cancel := p.At(0), p.At(1)
	dt, ct := boundedChannelType(data.Type()), boundedChannelType(cancel.Type())
	if dt == nil || ct == nil || dt.Dir() == types.RecvOnly || ct.Dir() == types.SendOnly ||
		!types.Identical(dt.Elem(), types.Typ[types.Int]) || !types.Identical(ct.Elem(), types.Typ[types.Int]) {
		return "", false
	}
	init, ok := d.Body.List[0].(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) == 0 || len(init.Lhs) > 4 || len(init.Lhs) != len(init.Rhs) {
		return "", false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn %s(data_tx: std::sync::mpsc::SyncSender<i64>, intent_rx: std::sync::mpsc::Receiver<Option<i64>>) {\n", a.e.c.readableName(f, f.Name()))
	live := scopeWith()
	values := map[*types.Var]string{}
	for i, rhs := range init.Rhs {
		v := a.v(init.Lhs[i], true)
		n, ok := workerConstInt(a.e.p, rhs)
		if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) || !ok {
			return "", false
		}
		live.live[v] = true
		values[v] = boundedChannelVar(v)
		fmt.Fprintf(&b, "let mut %s = %di64;\n", values[v], n)
	}
	loop, ok := d.Body.List[1].(*ast.ForStmt)
	if !ok || loop.Init != nil || loop.Cond != nil || loop.Post != nil || len(loop.Body.List) != 1 {
		return "", false
	}
	sel, ok := loop.Body.List[0].(*ast.SelectStmt)
	if !ok || len(sel.Body.List) != 2 {
		return "", false
	}
	var sendArm, stopArm string
	for _, stmt := range sel.Body.List {
		cl := stmt.(*ast.CommClause)
		switch comm := cl.Comm.(type) {
		case *ast.SendStmt:
			if sendArm != "" || a.v(comm.Chan, false) != data || len(cl.Body) > 1 {
				return "", false
			}
			value, ok := a.closeProducerExpr(comm.Value, values, 16)
			if !ok {
				return "", false
			}
			sendArm = "data_tx.send(" + value + ").expect(\"proved registered data receiver\");\n"
			if len(cl.Body) == 1 {
				u, ok := cl.Body[0].(*ast.AssignStmt)
				if !ok || u.Tok != token.ASSIGN || len(u.Lhs) == 0 || len(u.Lhs) > 4 || len(u.Lhs) != len(u.Rhs) {
					return "", false
				}
				for i, rhs := range u.Rhs {
					expr, ok := a.closeProducerExpr(rhs, values, 16)
					if !ok {
						return "", false
					}
					sendArm += fmt.Sprintf("let next_%d = %s;\n", i, expr)
				}
				for i, lhs := range u.Lhs {
					name := values[a.v(lhs, false)]
					if name == "" {
						return "", false
					}
					sendArm += fmt.Sprintf("%s = next_%d;\n", name, i)
				}
			}
		case *ast.ExprStmt:
			r := closeWorkerRecv(comm.X)
			if stopArm != "" || r == nil || a.v(r.X, false) != cancel || len(cl.Body) == 0 || len(cl.Body) > 8 {
				return "", false
			}
			ret, ok := cl.Body[len(cl.Body)-1].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 0 {
				return "", false
			}
			for _, stmt := range cl.Body[:len(cl.Body)-1] {
				code, ok := a.producerDrainPrint(live, stmt)
				if !ok {
					return "", false
				}
				stopArm += code
			}
			stopArm += "return;\n"
		default:
			return "", false
		}
	}
	if sendArm == "" || stopArm == "" {
		return "", false
	}
	b.WriteString("loop {\nmatch intent_rx.recv().expect(\"proved data request or cancellation\") {\nNone => {\n")
	b.WriteString(sendArm)
	b.WriteString("}\nSome(_) => {\n")
	b.WriteString(stopArm)
	b.WriteString("}\n}\n}\n}\n")
	return b.String(), true
}
