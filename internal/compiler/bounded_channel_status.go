package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// This is a closed FIFO/status proof for a single command with no workers.
// Do not change how old channel-handle or general channel paths are selected.
func (a *boundedChannels) sealedReceiveStatus(main *ast.FuncDecl) map[*ast.FuncDecl]string {
	if len(a.funcs) != 1 {
		return nil
	}
	for _, st := range main.Body.List {
		if bind, ok := st.(*ast.AssignStmt); ok && len(bind.Lhs) == 2 &&
			len(bind.Rhs) == 1 && closeWorkerRecv(bind.Rhs[0]) != nil {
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
	item, present := q.pop()
	if !present && !q.closed {
		return "", false
	}
	xName, statusName := boundedChannelVar(x), boundedChannelVar(status)
	flag := sealedHandleValue{kind: sealedHandleBool, rust: statusName}
	if present {
		flag.number = 1
	} else {
		p.closedStatusReads++
		item.kind = sealedHandleInt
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
