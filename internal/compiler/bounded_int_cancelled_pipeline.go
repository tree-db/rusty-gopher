package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// These closed graphs retire one unique output receiver on close(done).
// With draining forwarders (sqdone2), retirement discards the sends.
// With returning workers (sqdone3), retirement cascades upstream:
// each forwarder drops its sole mapper receiver, waking that mapper.
// There can be simultaneous readiness on an internal Go select in the
// latter case; it occurs only after the last observed output, and all
// remaining work and channels are finite, private and effect-free.
func (a *boundedChannels) bindIntCancelledPipeline(main *ast.FuncDecl) map[*ast.FuncDecl]string {
	st := main.Body.List
	if len(st) < 6 || len(st) > 13 {
		return nil
	}
	signal := a.pipeSignalMake(st[0])
	cascade := signal != nil
	genIndex, mapStart, mapEnd, mergeIndex, printIndex := 0, 1, len(st)-4, len(st)-3, len(st)-2
	if cascade {
		d, ok := st[1].(*ast.DeferStmt)
		if !ok || !a.pipeCloseCall(d.Call, signal) {
			return nil
		}
		genIndex, mapStart, mapEnd, mergeIndex, printIndex = 2, 3, len(st)-2, len(st)-2, len(st)-1
	} else {
		signal = a.pipeSignalMake(st[mapEnd])
		if signal == nil || !a.pipeClosed(st[len(st)-1], signal) {
			return nil
		}
	}
	source, genCall := a.pipeBinding(st[genIndex])
	gen := a.pipeCall(genCall)
	if gen == nil || a.funcs[gen] == main {
		return nil
	}
	args := genCall.Args
	if cascade {
		if len(args) == 0 || a.v(args[0], false) != signal {
			return nil
		}
		args = args[1:]
	}
	if len(args) > 4096 {
		return nil
	}
	genCode, ok := a.pipeInlineBufferedSource(gen, cascade)
	if !ok {
		return nil
	}
	var numbers []string
	for _, x := range args {
		n, ok := workerConstInt(a.e.p, x)
		if !ok {
			return nil
		}
		numbers = append(numbers, fmt.Sprintf("%di64", n))
	}

	output, mergeCall := a.pipeBinding(st[mergeIndex])
	merge := a.pipeCall(mergeCall)
	if merge == nil || merge == gen || a.funcs[merge] == main ||
		len(mergeCall.Args) != 1+mapEnd-mapStart || a.v(mergeCall.Args[0], false) != signal {
		return nil
	}
	print := closeWorkerCall(st[printIndex])
	if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 ||
		!plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, print)) {
		return nil
	}
	r := closeWorkerRecv(print.Args[0])
	if r == nil || a.v(r.X, false) != output {
		return nil
	}
	mergeCode, ok := a.pipeMergeSchedule(merge, true, cascade)
	if !ok {
		return nil
	}

	var mapper *types.Func
	maps := map[*types.Var]bool{}
	var order []*types.Var
	for _, stmt := range st[mapStart:mapEnd] {
		v, call := a.pipeBinding(stmt)
		fn := a.pipeCall(call)
		if v == nil || fn == nil || fn == gen || fn == merge || a.funcs[fn] == main || mapper != nil && fn != mapper {
			return nil
		}
		callArgs := call.Args
		if cascade {
			if len(callArgs) != 2 || a.v(callArgs[0], false) != signal {
				return nil
			}
			callArgs = callArgs[1:]
		}
		if len(callArgs) != 1 || a.v(callArgs[0], false) != source {
			return nil
		}
		mapper = fn
		order = append(order, v)
		maps[v] = true
	}
	if mapper == nil {
		return nil
	}
	var mapCode string
	if cascade {
		mapCode, ok = a.pipeStoppingMapper(mapper)
	} else {
		mapCode, ok = a.pipeMapperSchedule(mapper, true)
	}
	if !ok {
		return nil
	}
	var inputs []string
	for _, arg := range mergeCall.Args[1:] {
		v := a.v(arg, false)
		if !maps[v] {
			return nil
		}
		delete(maps, v)
		inputs = append(inputs, "crate::go_int_pipeline::Input::Owned("+boundedChannelVar(v)+")")
	}
	if len(maps) != 0 {
		return nil
	}

	p, c := a.e.p, a.e.c
	member := func(f *types.Func) string { return "crate::" + c.layoutPackageMember(p.ImportPath, f, f.Name()) }
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn %s() {\nuse std::io::Write as _;\n", c.readableName(p.Info.Defs[main.Name], main.Name.Name))
	fmt.Fprintf(&b, "let source = %s(vec![%s]);\n", member(gen), strings.Join(numbers, ", "))
	use := "crate::go_int_pipeline::Input::Owned(source)"
	if len(order) > 1 {
		b.WriteString("let source = std::sync::Arc::new(std::sync::Mutex::new(source));\n")
		use = "crate::go_int_pipeline::Input::Shared(source.clone())"
	}
	for _, v := range order {
		fmt.Fprintf(&b, "let %s = %s(%s);\n", boundedChannelVar(v), member(mapper), use)
	}
	fmt.Fprintf(&b, "let output = %s(vec![%s]);\nlet value = output.recv().unwrap_or_default();\nlet _ = writeln!(std::io::stdout().lock(), \"{}\", value);\ndrop(output);\n}\n",
		member(merge), strings.Join(inputs, ", "))
	return map[*ast.FuncDecl]string{main: b.String(), a.funcs[gen]: genCode, a.funcs[mapper]: mapCode, a.funcs[merge]: mergeCode}
}

func pipeSignalType(t types.Type, dir types.ChanDir) bool {
	if t == nil {
		return false
	}
	ch, ok := types.Unalias(t).(*types.Chan)
	if !ok || ch.Dir() != dir {
		return false
	}
	s, ok := types.Unalias(ch.Elem()).(*types.Struct)
	return ok && s.NumFields() == 0
}

func (a *boundedChannels) pipeSignalMake(st ast.Stmt) *types.Var {
	init, ok := closeWorkerShort(st)
	if !ok || len(init.Lhs) != 1 {
		return nil
	}
	v := a.v(init.Lhs[0], true)
	call, ok := ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
	if v == nil || !pipeSignalType(v.Type(), types.SendRecv) || !ok || call.Ellipsis.IsValid() ||
		!a.isBuiltin(call.Fun, "make") || len(call.Args) == 0 || len(call.Args) > 2 {
		return nil
	}
	if len(call.Args) == 2 {
		n, ok := workerConstInt(a.e.p, call.Args[1])
		if !ok || n != 0 {
			return nil
		}
	}
	return v
}

func (a *boundedChannels) pipeInlineBufferedSource(f *types.Func, cascade bool) (string, bool) {
	var input *types.Var
	if cascade {
		sig := f.Type().(*types.Signature)
		if !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
			!pipeSignalType(sig.Params().At(0).Type(), types.RecvOnly) || !pipeIntChan(sig.Results().At(0).Type(), true) {
			return "", false
		}
		// The body proof below never observes the signal parameter.
		input = sig.Params().At(1)
	} else {
		sig := a.pipeResult(f, true)
		if sig == nil {
			return "", false
		}
		input = sig.Params().At(0)
	}
	st := a.funcs[f].Body.List
	if len(st) != 4 {
		return "", false
	}
	s, ok := types.Unalias(input.Type()).(*types.Slice)
	if !ok || !types.Identical(s.Elem(), types.Typ[types.Int]) {
		return "", false
	}
	setup, ok := closeWorkerShort(st[0])
	if !ok || len(setup.Lhs) != 1 {
		return "", false
	}
	ch := a.v(setup.Lhs[0], true)
	if ch == nil || !pipeIntChan(ch.Type(), true) {
		return "", false
	}
	makeCall, ok := ast.Unparen(setup.Rhs[0]).(*ast.CallExpr)
	if !ok || !a.isBuiltin(makeCall.Fun, "make") || len(makeCall.Args) != 2 || makeCall.Ellipsis.IsValid() {
		return "", false
	}
	length, ok := ast.Unparen(makeCall.Args[1]).(*ast.CallExpr)
	if !ok || !a.isBuiltin(length.Fun, "len") || len(length.Args) != 1 || a.v(length.Args[0], false) != input ||
		!a.pipeClosed(st[2], ch) || !a.pipeReturned(st[3], ch) {
		return "", false
	}
	item, payload := a.pipeRangeSend(st[1], input, ch, true)
	if item == nil || a.v(payload, false) != item {
		return "", false
	}
	// len(values) slots exactly cover all the synchronous source sends.
	return fmt.Sprintf("pub fn %s(values: Vec<i64>) -> %s {\nlet (tx, rx) = std::sync::mpsc::sync_channel(values.len());\nfor value in values { tx.send(value).expect(\"proved buffered source capacity\"); }\ndrop(tx);\nrx\n}\n",
		a.pipeName(f), pipeRustReceiver), true
}

func (a *boundedChannels) pipeCancellationSend(st ast.Stmt, input, out, signal *types.Var, stop bool) (*types.Var, ast.Expr) {
	r, ok := st.(*ast.RangeStmt)
	if !ok || r.Tok != token.DEFINE || r.Value != nil || a.v(r.X, false) != input || len(r.Body.List) != 1 {
		return nil, nil
	}
	item := a.v(r.Key, true)
	sel, ok := r.Body.List[0].(*ast.SelectStmt)
	if item == nil || !ok || len(sel.Body.List) != 2 {
		return nil, nil
	}
	var payload ast.Expr
	cancel := false
	for _, stmt := range sel.Body.List {
		arm := stmt.(*ast.CommClause)
		switch comm := arm.Comm.(type) {
		case *ast.SendStmt:
			if payload != nil || a.v(comm.Chan, false) != out || len(arm.Body) != 0 {
				return nil, nil
			}
			payload = comm.Value
		case *ast.ExprStmt:
			r := closeWorkerRecv(comm.X)
			if cancel || r == nil || a.v(r.X, false) != signal {
				return nil, nil
			}
			if stop {
				if len(arm.Body) != 1 {
					return nil, nil
				}
				ret, ok := arm.Body[0].(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 0 {
					return nil, nil
				}
			} else if len(arm.Body) != 0 {
				return nil, nil
			}
			cancel = true
		default:
			return nil, nil
		}
	}
	if payload == nil || !cancel {
		return nil, nil
	}
	return item, payload
}

func (a *boundedChannels) pipeStoppingMapper(f *types.Func) (string, bool) {
	sig := f.Type().(*types.Signature)
	st := a.funcs[f].Body.List
	if sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!pipeSignalType(sig.Params().At(0).Type(), types.RecvOnly) || !pipeIntChan(sig.Params().At(1).Type(), true) ||
		!pipeIntChan(sig.Results().At(0).Type(), true) || len(st) != 3 {
		return "", false
	}
	out, cap := a.workerQueue(st[0], types.Typ[types.Int])
	worker := a.pipeGoBody(st[1])
	if out == nil || cap != 0 || len(worker) != 2 || !a.pipeReturned(st[2], out) {
		return "", false
	}
	d, ok := worker[0].(*ast.DeferStmt)
	if !ok || !a.pipeCloseCall(d.Call, out) {
		return "", false
	}
	item, payload := a.pipeCancellationSend(worker[1], sig.Params().At(1), out, sig.Params().At(0), true)
	if item == nil {
		return "", false
	}
	v, ok := a.closeProducerExpr(payload, map[*types.Var]string{item: "value"}, 16)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("pub fn %s(input: crate::go_int_pipeline::Input) -> %s {\nlet (tx, rx) = std::sync::mpsc::sync_channel(0);\ndrop(std::thread::spawn(move || {\nwhile let Ok(value) = input.receive() { if tx.send(%s).is_err() { break; } }\ndrop(tx);\n}));\nrx\n}\n",
		a.pipeName(f), pipeRustReceiver, v), true
}
