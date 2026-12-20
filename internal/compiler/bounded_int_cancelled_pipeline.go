package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// sqdone2-style cancellation retires one unique output receiver. The
// finished sink is the only consumer, so an output send and a receive
// from closed(done) cannot both be ready. Disconnection wakes existing
// blocked sends and also makes future sends discard their value.
func (a *boundedChannels) bindIntCancelledPipeline(main *ast.FuncDecl) map[*ast.FuncDecl]string {
	st := main.Body.List
	if len(st) < 6 || len(st) > 13 {
		return nil
	}
	end := len(st) - 4
	source, genCall := a.pipeBinding(st[0])
	gen := a.pipeCall(genCall)
	if gen == nil || a.funcs[gen] == main || len(genCall.Args) > 4096 {
		return nil
	}
	genCode, ok := a.pipeInlineBufferedSource(gen)
	if !ok {
		return nil
	}
	var numbers []string
	for _, x := range genCall.Args {
		n, ok := workerConstInt(a.e.p, x)
		if !ok {
			return nil
		}
		numbers = append(numbers, fmt.Sprintf("%di64", n))
	}

	signal := a.pipeSignalMake(st[end])
	output, mergeCall := a.pipeBinding(st[end+1])
	merge := a.pipeCall(mergeCall)
	if signal == nil || merge == nil || merge == gen || a.funcs[merge] == main ||
		len(mergeCall.Args) != end || a.v(mergeCall.Args[0], false) != signal ||
		!a.pipeClosed(st[end+3], signal) {
		return nil
	}
	print := closeWorkerCall(st[end+2])
	if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 ||
		!plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, print)) {
		return nil
	}
	r := closeWorkerRecv(print.Args[0])
	if r == nil || a.v(r.X, false) != output {
		return nil
	}
	mergeCode, ok := a.pipeMergeSchedule(merge, true)
	if !ok {
		return nil
	}

	var mapper *types.Func
	maps := map[*types.Var]bool{}
	var order []*types.Var
	for _, stmt := range st[1:end] {
		v, call := a.pipeBinding(stmt)
		fn := a.pipeCall(call)
		if v == nil || fn == nil || fn == gen || fn == merge || a.funcs[fn] == main ||
			len(call.Args) != 1 || a.v(call.Args[0], false) != source || mapper != nil && fn != mapper {
			return nil
		}
		mapper = fn
		order = append(order, v)
		maps[v] = true
	}
	mapCode, ok := a.pipeMapperSchedule(mapper, true)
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

func (a *boundedChannels) pipeInlineBufferedSource(f *types.Func) (string, bool) {
	sig := a.pipeResult(f, true)
	st := a.funcs[f].Body.List
	if sig == nil || len(st) != 4 {
		return "", false
	}
	input := sig.Params().At(0)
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

func (a *boundedChannels) pipeDroppingForward(st ast.Stmt, input, out, signal *types.Var) bool {
	r, ok := st.(*ast.RangeStmt)
	if !ok || r.Tok != token.DEFINE || r.Value != nil || a.v(r.X, false) != input || len(r.Body.List) != 1 {
		return false
	}
	item := a.v(r.Key, true)
	sel, ok := r.Body.List[0].(*ast.SelectStmt)
	if item == nil || !ok || len(sel.Body.List) != 2 {
		return false
	}
	send, cancel := false, false
	for _, stmt := range sel.Body.List {
		arm := stmt.(*ast.CommClause)
		if len(arm.Body) != 0 {
			return false
		}
		switch comm := arm.Comm.(type) {
		case *ast.SendStmt:
			if send || a.v(comm.Chan, false) != out || a.v(comm.Value, false) != item {
				return false
			}
			send = true
		case *ast.ExprStmt:
			r := closeWorkerRecv(comm.X)
			if cancel || r == nil || a.v(r.X, false) != signal {
				return false
			}
			cancel = true
		default:
			return false
		}
	}
	return send && cancel
}
