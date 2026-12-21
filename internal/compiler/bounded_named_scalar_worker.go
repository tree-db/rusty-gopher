package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// namedScalarWorker admits a direct, noncapturing helper, with one send
// to a known fresh channel. A complete command is built from sealed
// launch/receive phases before any scoped worker code is rendered.
func (a *boundedChannels) namedScalarWorker(main *ast.FuncDecl) (string, *ast.FuncDecl, string) {
	no := func() (string, *ast.FuncDecl, string) { return "", nil, "" }
	if len(a.funcs) != 2 || len(main.Body.List) > 24 {
		return no()
	}

	var fn *types.Func
	var worker *ast.FuncDecl
	for object, decl := range a.funcs {
		if decl != main {
			fn, worker = object, decl
		}
	}
	if fn == nil || worker == nil {
		return no()
	}
	sig := fn.Type().(*types.Signature)
	params := sig.Params()
	if params.Len() == 0 || params.Len() > 5 || len(worker.Body.List) != 1 {
		return no()
	}
	send, ok := worker.Body.List[0].(*ast.SendStmt)
	if !ok {
		return no()
	}
	p, c := a.e.p, a.e.c
	var declarations []string
	channelParam := -1
	workerValues := map[*types.Var]string{}
	for i := 0; i < params.Len(); i++ {
		v := params.At(i)
		n := boundedChannelVar(v)
		if q := boundedChannelType(v.Type()); q != nil {
			if channelParam >= 0 || q.Dir() == types.RecvOnly ||
				!types.Identical(q.Elem(), types.Typ[types.Int]) || a.v(send.Chan, false) != v {
				return no()
			}
			channelParam = i
			declarations = append(declarations, n+": std::sync::mpsc::SyncSender<i64>")
		} else if types.Identical(v.Type(), types.Typ[types.Int]) {
			workerValues[v] = n
			declarations = append(declarations, n+": i64")
		} else {
			return no()
		}
	}
	value, ok := a.closeProducerExpr(send.Value, workerValues, 16)
	if channelParam < 0 || !ok {
		return no()
	}
	var proof namedScalarWorkerProof
	locals := map[*types.Var]string{}
	queues := map[*types.Var]namedScalarQueueID{}
	allocations := 0
	st := main.Body.List
	at := 0
loop:
	for ; at < len(st); at++ {
		switch node := st[at].(type) {
		case *ast.AssignStmt:
			fresh := node.Tok == token.DEFINE
			if (!fresh && node.Tok != token.ASSIGN) || len(node.Lhs) != 1 || len(node.Rhs) != 1 {
				return no()
			}
			v, x := a.v(node.Lhs[0], fresh), ast.Unparen(node.Rhs[0])
			if v == nil {
				return no()
			}
			if q := boundedChannelType(v.Type()); q != nil && types.Identical(q.Elem(), types.Typ[types.Int]) {
				id, aliased := queues[a.v(x, false)]
				if !aliased {
					created, cap := a.workerQueue(node, types.Typ[types.Int])
					if created != v || allocations == 4 {
						return no()
					}
					id = namedScalarQueueID(allocations)
					allocations++
					if !proof.addLocal(fmt.Sprintf("let (_g_tx_%d, _g_rx_%d) = std::sync::mpsc::sync_channel::<i64>(%d);\n", id, id, cap)) {
						return no()
					}
				}
				if _, current := queues[v]; !fresh && !current {
					return no()
				}
				queues[v] = id
				continue
			}
			if !types.Identical(v.Type(), types.Typ[types.Int]) || !fresh && locals[v] == "" {
				return no()
			}
			n := boundedChannelVar(v)
			if recv := closeWorkerRecv(x); recv != nil {
				id, known := queues[a.v(recv.X, false)]
				if !fresh || !known || !proof.receive(id, v) {
					return no()
				}
			} else {
				out, ok := a.closeProducerExpr(x, locals, 16)
				if !ok {
					return no()
				}
				if !proof.addLocal(fmt.Sprintf("let %s = %s;\n", n, out)) {
					return no()
				}
			}
			locals[v] = n
		case *ast.GoStmt:
			call := node.Call
			if call.Ellipsis.IsValid() || workerUse(p, call.Fun) != fn || len(call.Args) != params.Len() {
				return no()
			}
			launch := namedScalarLaunch{queue: -1, senderAt: channelParam, args: make([]string, len(call.Args))}
			for i, arg := range call.Args {
				if i == channelParam {
					id, known := queues[a.v(arg, false)]
					if !known {
						return no()
					}
					launch.queue = id
					continue
				}
				out, ok := a.closeProducerExpr(arg, locals, 16)
				if !ok {
					return no()
				}
				launch.args[i] = out
			}
			if !proof.launch(launch) {
				return no()
			}
		default:
			break loop
		}
	}
	plan := proof.finish()
	if plan == nil {
		return no()
	}

	// Check every remaining operation before using the existing checked
	// stdout emitter. No runtime branch or effect is silently omitted.
	tail := scopeWith()
	for v := range locals {
		tail.live[v] = true
	}
	for _, stmt := range st[at:] {
		call := closeWorkerCall(stmt)
		if call == nil || call.Ellipsis.IsValid() || !plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
			return no()
		}
		for _, arg := range call.Args {
			if boundedChannelScalar(a.tv(arg)) == nil ||
				(p.Info.Types[ast.Unparen(arg)].Value == nil && !tail.live[a.v(arg, false)]) {
				return no()
			}
		}
	}
	workerCode := fmt.Sprintf("pub fn %s(%s) {\n%s.send(%s).expect(\"proved receiver\");\n}\n",
		c.readableName(fn, fn.Name()), strings.Join(declarations, ", "), boundedChannelVar(params.At(channelParam)), value)
	entry := c.readableName(p.Info.Defs[main.Name], main.Name.Name)
	member := c.layoutPackageMember(p.ImportPath, fn, fn.Name())
	return renderProvedNamedScalarWorker(plan, entry, member, a.purePrints(tail, st[at:])), worker, workerCode
}

func renderProvedNamedScalarWorker(plan *provedNamedScalarWorker, entry, member, tail string) string {
	var body strings.Builder
	for launchIndex, phase := range plan.phases {
		for _, line := range phase.before {
			body.WriteString(line)
		}
		// Go captures the sender and scalar arguments in the source call's
		// order, before the thread starts or a caller binding can change.
		launch := phase.launch
		temps := make([]string, 0, len(launch.args))
		for slot, expr := range launch.args {
			tmp := fmt.Sprintf("_g_spawn_%d_%d", launchIndex, slot)
			if slot == launch.senderAt {
				fmt.Fprintf(&body, "let %s = _g_tx_%d.clone();\n", tmp, launch.queue)
			} else {
				fmt.Fprintf(&body, "let %s = %s;\n", tmp, expr)
			}
			temps = append(temps, tmp)
		}
		fmt.Fprintf(&body, "scope.spawn(move || crate::%s(%s));\n", member, strings.Join(temps, ", "))
		for _, line := range phase.between {
			body.WriteString(line)
		}
		fmt.Fprintf(&body, "let %s = _g_rx_%d.recv().expect(\"proved sender\");\n", boundedChannelVar(phase.receive), launch.queue)
	}
	for _, line := range plan.after {
		body.WriteString(line)
	}
	body.WriteString(tail)
	return fmt.Sprintf("pub fn %s() {\nstd::thread::scope(|scope| {\n%s});\n}\n", entry, body.String())
}
