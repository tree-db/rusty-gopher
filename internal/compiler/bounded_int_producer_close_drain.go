package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// One finite producer owns the only send endpoint. Its source close is
// the drop of that endpoint, not a separate expected-count signal. Range
// therefore consumes actual FIFO messages until disconnection, even when
// capacity is zero or the buffer is still nonempty at close.
func (a *boundedChannels) intProducerCloseDrain(main *ast.FuncDecl) (string, *ast.FuncDecl, string) {
	no := func() (string, *ast.FuncDecl, string) { return "", nil, "" }
	st := main.Body.List
	if len(a.funcs) != 2 || len(st) < 3 || len(st) > 32 {
		return no()
	}
	queue, cap := a.workerQueue(st[0], types.Typ[types.Int])
	if queue == nil {
		return no()
	}
	start, ok := st[1].(*ast.GoStmt)
	if !ok || start.Call.Ellipsis.IsValid() || len(start.Call.Args) != 2 || a.v(start.Call.Args[1], false) != queue {
		return no()
	}
	fn, ok := workerUse(a.e.p, start.Call.Fun).(*types.Func)
	if !ok || a.funcs[fn] == nil || a.funcs[fn] == main {
		return no()
	}
	limit, ok := workerConstInt(a.e.p, start.Call.Args[0])
	if !ok {
		call, isCall := ast.Unparen(start.Call.Args[0]).(*ast.CallExpr)
		if !isCall || call.Ellipsis.IsValid() || len(call.Args) != 1 || !a.isBuiltin(call.Fun, "cap") || a.v(call.Args[0], false) != queue {
			return no()
		}
		limit = cap
	}
	if limit < -32 || limit > 1024 {
		return no()
	}
	helper := a.funcs[fn]
	worker, ok := a.intCloseProducerWorker(fn, helper)
	if !ok {
		return no()
	}
	if _, ok := st[2].(*ast.RangeStmt); !ok {
		return no()
	}
	c, p := a.e.c, a.e.p
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn %s() {\nstd::thread::scope(|scope| {\n", c.readableName(p.Info.Defs[main.Name], main.Name.Name))
	fmt.Fprintf(&b, "let (sender, receiver) = std::sync::mpsc::sync_channel::<i64>(%d);\nscope.spawn(move || crate::%s(%di64, sender));\n",
		cap, c.layoutPackageMember(p.ImportPath, fn, fn.Name()), limit)
	live := scopeWith()
	for _, stmt := range st[2:] {
		switch s := stmt.(type) {
		case *ast.RangeStmt:
			item := a.v(s.Key, true)
			var name string
			if s.Key == nil {
				name = "_"
			} else if id, ok := ast.Unparen(s.Key).(*ast.Ident); ok && id.Name == "_" {
				if s.Tok != token.ASSIGN && s.Tok != token.DEFINE {
					return no()
				}
				name = "_"
			} else if s.Tok == token.DEFINE && item != nil && types.Identical(item.Type(), types.Typ[types.Int]) {
				name = boundedChannelVar(item)
			} else {
				return no()
			}
			if s.Value != nil || a.v(s.X, false) != queue || len(s.Body.List) > 8 {
				return no()
			}
			block := live.child()
			if item != nil {
				block.live[item] = true
			}
			fmt.Fprintf(&b, "while let Ok(%s) = receiver.recv() {\n", name)
			for _, row := range s.Body.List {
				code, ok := a.producerDrainPrint(block, row)
				if !ok {
					return no()
				}
				b.WriteString(code)
			}
			b.WriteString("}\n")
		case *ast.AssignStmt:
			// Here the first range has observed actual EOF. Read the
			// same receiver, using its closed-channel zero/status.
			if s.Tok != token.DEFINE || len(s.Rhs) != 1 || len(s.Lhs) == 0 || len(s.Lhs) > 2 {
				return no()
			}
			r := closeWorkerRecv(s.Rhs[0])
			if r == nil || a.v(r.X, false) != queue {
				return no()
			}
			var names []string
			for _, binding := range s.Lhs {
				if id, ok := ast.Unparen(binding).(*ast.Ident); ok && id.Name == "_" {
					names = append(names, "_")
					continue
				}
				v := a.v(binding, true)
				if v == nil {
					return no()
				}
				live.live[v] = true
				names = append(names, boundedChannelVar(v))
			}
			if len(names) == 1 {
				fmt.Fprintf(&b, "let %s = receiver.recv().unwrap_or_default();\n", names[0])
			} else {
				fmt.Fprintf(&b, "let (%s, %s) = { let received = receiver.recv(); let ok = received.is_ok(); (received.unwrap_or_default(), ok) };\n", names[0], names[1])
			}
		case *ast.ExprStmt:
			if recv := closeWorkerRecv(s.X); recv != nil && a.v(recv.X, false) == queue {
				b.WriteString("let _ = receiver.recv();\n")
				continue
			}
			code, ok := a.producerDrainPrint(live, stmt)
			if !ok {
				return no()
			}
			b.WriteString(code)
		default:
			return no()
		}
	}
	b.WriteString("});\n}\n")
	return b.String(), helper, worker
}

func (a *boundedChannels) producerDrainPrint(s boundedChannelScope, st ast.Stmt) (string, bool) {
	call := closeWorkerCall(st)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) > 12 || !plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, call)) {
		return "", false
	}
	for _, arg := range call.Args {
		if boundedChannelScalar(a.tv(arg)) == nil {
			return "", false
		}
		if a.e.p.Info.Types[ast.Unparen(arg)].Value == nil && !s.live[a.v(arg, false)] {
			return "", false
		}
	}
	return a.print(s, call, false), true
}

func (a *boundedChannels) intCloseProducerWorker(fn *types.Func, decl *ast.FuncDecl) (string, bool) {
	sig := fn.Type().(*types.Signature)
	params := sig.Params()
	if params.Len() != 2 || len(decl.Body.List) != 3 {
		return "", false
	}
	limit, out := params.At(0), params.At(1)
	ch := boundedChannelType(out.Type())
	if !types.Identical(limit.Type(), types.Typ[types.Int]) || ch == nil ||
		ch.Dir() == types.RecvOnly || !types.Identical(ch.Elem(), types.Typ[types.Int]) {
		return "", false
	}
	init, ok := decl.Body.List[0].(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) == 0 || len(init.Lhs) > 4 || len(init.Lhs) != len(init.Rhs) {
		return "", false
	}
	values := map[*types.Var]string{limit: "count"}
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn %s(count: i64, sender: std::sync::mpsc::SyncSender<i64>) {\n", a.e.c.readableName(fn, fn.Name()))
	for i, rhs := range init.Rhs {
		obj := a.v(init.Lhs[i], true)
		value, isConst := workerConstInt(a.e.p, rhs)
		if obj == nil || !types.Identical(obj.Type(), types.Typ[types.Int]) || !isConst {
			return "", false
		}
		name := boundedChannelVar(obj)
		values[obj] = name
		fmt.Fprintf(&b, "let mut %s = %di64;\n", name, value)
	}
	loop, ok := decl.Body.List[1].(*ast.ForStmt)
	if !ok || len(loop.Body.List) != 2 {
		return "", false
	}
	loopInit, ok := closeWorkerShort(loop.Init)
	if !ok || len(loopInit.Lhs) != 1 {
		return "", false
	}
	index := a.v(loopInit.Lhs[0], true)
	lo, constantStart := workerConstInt(a.e.p, loopInit.Rhs[0])
	pred, cmp := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	step, inc := loop.Post.(*ast.IncDecStmt)
	if index == nil || !types.Identical(index.Type(), types.Typ[types.Int]) ||
		!constantStart || lo < -32 || lo > 32 || !cmp || pred.Op != token.LSS ||
		a.v(pred.X, false) != index || a.v(pred.Y, false) != limit ||
		!inc || step.Tok != token.INC || a.v(step.X, false) != index {
		return "", false
	}
	indexName := boundedChannelVar(index)
	values[index] = indexName
	fmt.Fprintf(&b, "for %s in (%di64)..count {\n", indexName, lo)
	send, ok := loop.Body.List[0].(*ast.SendStmt)
	if !ok || a.v(send.Chan, false) != out {
		return "", false
	}
	packet, ok := a.closeProducerExpr(send.Value, values, 16)
	if !ok {
		return "", false
	}
	fmt.Fprintf(&b, "sender.send(%s).expect(\"proved live drain receiver\");\n", packet)
	update, ok := loop.Body.List[1].(*ast.AssignStmt)
	if !ok || update.Tok != token.ASSIGN || len(update.Lhs) == 0 || len(update.Lhs) > 4 || len(update.Lhs) != len(update.Rhs) {
		return "", false
	}
	// Evaluate RHS left-to-right using the old state. Write LHS in Go
	// order afterwards, including a repeated target if one occurs.
	for i, rhs := range update.Rhs {
		expr, ok := a.closeProducerExpr(rhs, values, 16)
		if !ok {
			return "", false
		}
		fmt.Fprintf(&b, "let step_%d = %s;\n", i, expr)
	}
	for i, lhs := range update.Lhs {
		v := a.v(lhs, false)
		if values[v] == "" || v == limit || v == index {
			return "", false
		}
		fmt.Fprintf(&b, "%s = step_%d;\n", values[v], i)
	}
	closeCall := closeWorkerCall(decl.Body.List[2])
	if closeCall == nil || closeCall.Ellipsis.IsValid() || len(closeCall.Args) != 1 || !a.isBuiltin(closeCall.Fun, "close") || a.v(closeCall.Args[0], false) != out {
		return "", false
	}
	b.WriteString("}\ndrop(sender);\n}\n")
	return b.String(), true
}

func (a *boundedChannels) closeProducerExpr(x ast.Expr, values map[*types.Var]string, depth int) (string, bool) {
	if depth == 0 || boundedChannelScalar(a.tv(x)) != types.Typ[types.Int] {
		return "", false
	}
	if n, ok := workerConstInt(a.e.p, x); ok {
		return fmt.Sprintf("(%di64)", n), true
	}
	if n := values[a.v(x, false)]; n != "" {
		return n, true
	}
	expr, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok {
		return "", false
	}
	var op string
	switch expr.Op {
	case token.ADD:
		op = "wrapping_add"
	case token.SUB:
		op = "wrapping_sub"
	case token.MUL:
		op = "wrapping_mul"
	default:
		return "", false
	}
	l, lok := a.closeProducerExpr(expr.X, values, depth-1)
	r, rok := a.closeProducerExpr(expr.Y, values, depth-1)
	return "(" + l + ")." + op + "(" + r + ")", lok && rok
}
