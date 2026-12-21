package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// This is a closed FIFO/status proof for a single command with no workers.
// Do not change how old channel-handle or general channel paths are selected.
func (a *boundedChannels) sealedReceiveStatus(main *ast.FuncDecl) map[*ast.FuncDecl]string {
	if len(a.funcs) != 1 {
		return nil
	}
	for _, st := range main.Body.List {
		if containsStatusReceive(st) {
			p := &sealedHandleProof{
				owner:      a,
				code:       map[*ast.FuncDecl]string{},
				active:     map[*ast.FuncDecl]bool{},
				statusMode: true,
			}
			if p.function(main) && p.closedStatusReads > 0 {
				return p.code
			}
			return nil
		}
	}
	return nil
}

func (p *sealedHandleProof) closeStatusChannel(scope sealedHandleScope, call *ast.CallExpr) (string, bool) {
	if len(call.Args) != 1 {
		return "", false
	}
	q, rust, ok := p.endpoint(scope, call.Args[0])
	if !ok || q.kind != sealedHandleInt || q.closed {
		return "", false
	}
	q.closed = true
	return rust + ".close();\n", true
}

func (p *sealedHandleProof) bindReceiveStatus(scope sealedHandleScope, bind *ast.AssignStmt) (string, bool) {
	define := bind.Tok == token.DEFINE
	if (!define && bind.Tok != token.ASSIGN) || len(bind.Rhs) != 1 || len(bind.Lhs) != 2 {
		return "", false
	}
	a := p.owner
	x, status := a.v(bind.Lhs[0], define), a.v(bind.Lhs[1], define)
	if x == nil || status == nil || !types.Identical(x.Type(), types.Typ[types.Int]) ||
		!types.Identical(status.Type(), types.Typ[types.Bool]) {
		return "", false
	}
	xOld, xKnown := scope.scalars[x]
	statusOld, statusKnown := scope.scalars[status]
	if define {
		if xKnown || statusKnown || len(scope.queues)+len(scope.scalars)+2 > 8 {
			return "", false
		}
	} else if !xKnown || !statusKnown || xOld.kind != sealedHandleInt || statusOld.kind != sealedHandleBool {
		return "", false
	}
	rx := closeWorkerRecv(bind.Rhs[0])
	if rx == nil {
		return "", false
	}
	q, rust, ok := p.endpoint(scope, rx.X)
	if !ok || q.kind != sealedHandleInt {
		return "", false
	}
	item, present, ready := p.takeStatusValue(q)
	if !ready {
		return "", false
	}
	xName, statusName := boundedChannelVar(x), boundedChannelVar(status)
	flag := sealedHandleValue{kind: sealedHandleBool, rust: statusName}
	if present {
		flag.number = 1
	}
	item.rust = xName
	scope.scalars[x], scope.scalars[status] = item, flag

	// The modeled bits allow the containing proof to proceed, but the
	// generated program must still read the real payload and status together.
	if define {
		return fmt.Sprintf("let (mut %s, mut %s) = %s.recv_status();\n", xName, statusName, rust), true
	}
	return fmt.Sprintf("(%s, %s) = %s.recv_status();\n", xName, statusName, rust), true
}

func isStatusReceive(st ast.Stmt) bool {
	bind, ok := st.(*ast.AssignStmt)
	return ok && len(bind.Lhs) == 2 && len(bind.Rhs) == 1 && closeWorkerRecv(bind.Rhs[0]) != nil
}

func containsStatusReceive(st ast.Stmt) bool {
	if isStatusReceive(st) {
		return true
	}
	sel, ok := st.(*ast.SelectStmt)
	if !ok {
		return false
	}
	for _, node := range sel.Body.List {
		if clause, ok := node.(*ast.CommClause); ok && isStatusReceive(clause.Comm) {
			return true
		}
	}
	return false
}

func (p *sealedHandleProof) takeStatusValue(q *sealedHandleChannel) (value sealedHandleValue, sent, ready bool) {
	if item, present := q.pop(); present {
		return item, true, true
	}
	if q.closed {
		p.closedStatusReads++
		return sealedHandleValue{kind: sealedHandleInt}, false, true
	}
	return sealedHandleValue{}, false, false
}

// The one enabled communication expression is prepared once, before the
// readiness test. Fresh Go case bindings are used only inside the selected arm.
func (p *sealedHandleProof) selectReceiveStatus(scope sealedHandleScope, sel *ast.SelectStmt) (string, bool) {
	if len(sel.Body.List) < 1 || len(sel.Body.List) > 2 {
		return "", false
	}
	var receive, fallback *ast.CommClause
	for _, raw := range sel.Body.List {
		clause, ok := raw.(*ast.CommClause)
		if !ok {
			return "", false
		}
		if clause.Comm == nil && fallback == nil {
			fallback = clause
		} else if receive == nil && isStatusReceive(clause.Comm) {
			receive = clause
		} else {
			return "", false
		}
	}
	if receive == nil {
		return "", false
	}
	a := p.owner
	bind := receive.Comm.(*ast.AssignStmt)
	if bind.Tok != token.DEFINE {
		return "", false
	}
	v, okVar := a.v(bind.Lhs[0], true), a.v(bind.Lhs[1], true)
	if v == nil || okVar == nil || !types.Identical(v.Type(), types.Typ[types.Int]) ||
		!types.Identical(okVar.Type(), types.Typ[types.Bool]) {
		return "", false
	}
	q, receiver, ok := p.endpoint(scope, closeWorkerRecv(bind.Rhs[0]).X)
	if !ok || q.kind != sealedHandleInt {
		return "", false
	}
	values := map[*types.Var]string{v: boundedChannelVar(v), okVar: boundedChannelVar(okVar)}
	body, ok := p.statusPrintBlock(scope, receive.Body, values)
	if !ok {
		return "", false
	}
	var fallbackCode string
	if fallback != nil {
		fallbackCode, ok = p.statusPrintBlock(scope, fallback.Body, nil)
		if !ok {
			return "", false
		}
	}
	if q.closed || len(q.items) > 0 {
		if _, _, ready := p.takeStatusValue(q); !ready {
			return "", false
		}
	} else if fallback == nil {
		return "", false
	}
	// Do not put the proof-time value or status into the emitted program.
	var out strings.Builder
	fmt.Fprintf(&out, "{\nlet _g_status_sel = %s.clone();\nif _g_status_sel.can_recv() {\nlet (%s, %s) = _g_status_sel.recv_status();\n%s}",
		receiver, values[v], values[okVar], body)
	if fallback != nil {
		fmt.Fprintf(&out, " else {\n%s}", fallbackCode)
	}
	out.WriteString("\n}\n")
	return out.String(), true
}

// Arm bodies in this fallback are pure reads with output. In particular,
// preparing an untaken arm cannot mutate the channel proof or invent a value
// for a case variable when an open, empty queue selects default.
func (p *sealedHandleProof) statusPrintBlock(scope sealedHandleScope, body []ast.Stmt, bindings map[*types.Var]string) (string, bool) {
	if len(body) > 3 {
		return "", false
	}
	a := p.owner
	var out strings.Builder
	for _, st := range body {
		call := closeWorkerCall(st)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) == 0 || len(call.Args) > 4 ||
			!plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, call)) {
			return "", false
		}
		args, fields := []string{}, []string{}
		for _, arg := range call.Args {
			x := bindings[a.v(arg, false)]
			if x == "" {
				part, ok := p.scalarPlan(scope, arg, 8, false)
				if !ok {
					return "", false
				}
				x = part.rust
			}
			args, fields = append(args, x), append(fields, "{}")
		}
		fmt.Fprintf(&out, "crate::go_channel::write_line(format!(%q, %s).as_bytes());\n",
			strings.Join(fields, " ")+"\n", strings.Join(args, ", "))
	}
	return out.String(), true
}
