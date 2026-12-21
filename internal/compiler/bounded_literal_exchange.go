package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

type literalExchangeInit struct {
	local *types.Var
	rust  string
}

// A transfer is recorded only after both typed endpoints have been proven
// to refer to the sole allocation and this source send/receive has a pair.
type literalExchangeTransfer struct {
	send  string
	print bool
}

type closedLiteralExchange struct {
	initializers []literalExchangeInit
	args         []string
	senderIndex  int
	transfers    []literalExchangeTransfer
}

func literalExchangeArg(i int) string { return fmt.Sprintf("_g_lit_arg_%d", i) }

func checkClosedLiteralTransferCount(sends, receives int) bool {
	return sends >= 1 && sends <= 3 && sends == receives
}

// The caller has one unbuffered int allocation, optional immutable scalar
// inputs, one literal worker call, and a fixed, fully paired receive sequence.
// The only callable value admitted is the same noncapturing literal, written
// directly or stored once in a local. No channel operation escapes the plan.
func (a *boundedChannels) proveClosedLiteralExchange(main *ast.FuncDecl) (*closedLiteralExchange, bool) {
	st := main.Body.List
	if len(a.funcs) != 1 || len(st) < 3 || len(st) > 10 {
		return nil, false
	}
	channel, capacity := a.workerQueue(st[0], types.Typ[types.Int])
	if channel == nil || capacity != 0 {
		return nil, false
	}

	plan := &closedLiteralExchange{senderIndex: -1}
	locals := map[*types.Var]string{}
	var literal *ast.FuncLit
	var callable *types.Var
	at := 1
	for ; at < len(st); at++ {
		bind, ok := closeWorkerShort(st[at])
		if !ok {
			break
		}
		if len(bind.Lhs) != 1 {
			return nil, false
		}
		v := a.v(bind.Lhs[0], true)
		if v == nil {
			return nil, false
		}
		x := ast.Unparen(bind.Rhs[0])
		if fn, ok := x.(*ast.FuncLit); ok {
			if literal != nil {
				return nil, false
			}
			literal, callable = fn, v
			continue
		}
		if len(plan.initializers) == 4 || !types.Identical(v.Type(), types.Typ[types.Int]) {
			return nil, false
		}
		rust, ok := a.closeProducerExpr(x, locals, 16)
		if !ok {
			return nil, false
		}
		locals[v] = boundedChannelVar(v)
		plan.initializers = append(plan.initializers, literalExchangeInit{local: v, rust: rust})
	}
	if at == len(st) {
		return nil, false
	}
	launch, ok := st[at].(*ast.GoStmt)
	if !ok || launch.Call.Ellipsis.IsValid() {
		return nil, false
	}
	if callable == nil {
		literal, _ = ast.Unparen(launch.Call.Fun).(*ast.FuncLit)
	} else if a.v(launch.Call.Fun, false) != callable {
		return nil, false
	}
	if literal == nil {
		return nil, false
	}
	signature, ok := a.tv(literal).(*types.Signature)
	if !ok || signature.Variadic() || signature.Results().Len() != 0 {
		return nil, false
	}
	params := signature.Params()
	if params.Len() < 1 || params.Len() > 5 || len(launch.Call.Args) != params.Len() {
		return nil, false
	}

	workerValues := map[*types.Var]string{}
	for i, expression := range launch.Call.Args {
		param := params.At(i)
		if q := boundedChannelType(param.Type()); q != nil {
			if plan.senderIndex != -1 || q.Dir() == types.RecvOnly ||
				!types.Identical(q.Elem(), types.Typ[types.Int]) || a.v(expression, false) != channel {
				return nil, false
			}
			plan.senderIndex = i
			plan.args = append(plan.args, "_g_lit_sender")
			continue
		}
		if !types.Identical(param.Type(), types.Typ[types.Int]) {
			return nil, false
		}
		rust, ok := a.closeProducerExpr(expression, locals, 16)
		if !ok {
			return nil, false
		}
		plan.args = append(plan.args, rust)
		workerValues[param] = literalExchangeArg(i)
	}
	if plan.senderIndex == -1 {
		return nil, false
	}
	sends, receives := literal.Body.List, st[at+1:]
	if !checkClosedLiteralTransferCount(len(sends), len(receives)) {
		return nil, false
	}
	for i, statement := range sends {
		send, ok := statement.(*ast.SendStmt)
		if !ok || a.v(send.Chan, false) != params.At(plan.senderIndex) {
			return nil, false
		}
		value, ok := a.closeProducerExpr(send.Value, workerValues, 16)
		if !ok {
			return nil, false
		}
		consumer, ok := receives[i].(*ast.ExprStmt)
		if !ok {
			return nil, false
		}
		operand, print := consumer.X, false
		if call := closeWorkerCall(consumer); call != nil {
			if call.Ellipsis.IsValid() || len(call.Args) != 1 ||
				!plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, call)) {
				return nil, false
			}
			operand, print = call.Args[0], true
		}
		recv := closeWorkerRecv(operand)
		if recv == nil || a.v(recv.X, false) != channel {
			return nil, false
		}
		plan.transfers = append(plan.transfers, literalExchangeTransfer{send: value, print: print})
	}
	return plan, true
}

func (a *boundedChannels) literalIntExchange(main *ast.FuncDecl) string {
	plan, ok := a.proveClosedLiteralExchange(main)
	if !ok {
		return ""
	}
	var b strings.Builder
	entry := a.e.c.readableName(a.e.p.Info.Defs[main.Name], main.Name.Name)
	fmt.Fprintf(&b, "pub fn %s() {\n", entry)
	b.WriteString("let (_g_lit_sender, _g_lit_receiver) = std::sync::mpsc::sync_channel::<i64>(0);\n")
	for _, init := range plan.initializers {
		fmt.Fprintf(&b, "let %s = %s;\n", boundedChannelVar(init.local), init.rust)
	}
	// The function literal has no captures. Evaluate its argument
	// expressions in the caller, in order, before moving them to the thread.
	for i, arg := range plan.args {
		fmt.Fprintf(&b, "let %s = %s;\n", literalExchangeArg(i), arg)
	}
	b.WriteString("std::thread::scope(|scope| {\nscope.spawn(move || {\n")
	for _, transfer := range plan.transfers {
		fmt.Fprintf(&b, "%s.send(%s).expect(\"proved receiver\");\n", literalExchangeArg(plan.senderIndex), transfer.send)
	}
	b.WriteString("});\n")
	for _, transfer := range plan.transfers {
		if transfer.print {
			b.WriteString("let _g_lit_value = _g_lit_receiver.recv().expect(\"proved sender\");\n")
			b.WriteString("crate::go_channel::write_line(format!(\"{}\\n\", _g_lit_value).as_bytes());\n")
		} else {
			b.WriteString("let _ = _g_lit_receiver.recv().expect(\"proved sender\");\n")
		}
	}
	b.WriteString("});\n}\n")
	return b.String()
}
