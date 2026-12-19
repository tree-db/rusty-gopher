package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type modernTimeoutProof struct {
	sleep, timeout   int64
	message, expired string
}

func modernTimeoutDuration(p *Package, arg ast.Expr) (int64, bool) {
	n, ok := workerConstInt(p, arg)
	return n, ok && n > 0 && n <= 3_000_000_000
}

func modernTimeoutRecv(x ast.Expr) ast.Expr {
	recv, ok := ast.Unparen(x).(*ast.UnaryExpr)
	if !ok || recv.Op != token.ARROW {
		return nil
	}
	return recv.X
}

func (c *Compiler) modernTimeoutBlock(p *Package, st []ast.Stmt) (q modernTimeoutProof, proved bool) {
	if len(st) != 3 {
		return
	}
	define, ok := st[0].(*ast.AssignStmt)
	if !ok || define.Tok != token.DEFINE || len(define.Lhs) != 1 || len(define.Rhs) != 1 {
		return
	}
	variable := workerDef(p, define.Lhs[0])
	if variable == nil {
		return
	}
	channel, ok := types.Unalias(variable.Type()).(*types.Chan)
	if !ok || channel.Dir() != types.SendRecv || !types.Identical(channel.Elem(), types.Typ[types.String]) {
		return
	}
	makeCall, ok := ast.Unparen(define.Rhs[0]).(*ast.CallExpr)
	if !ok || workerUse(p, makeCall.Fun) != types.Universe.Lookup("make") ||
		makeCall.Ellipsis.IsValid() || len(makeCall.Args) != 2 {
		return
	}
	if count, ok := workerConstInt(p, makeCall.Args[1]); !ok || count != 1 {
		return
	}
	start, ok := st[1].(*ast.GoStmt)
	if !ok || start.Call.Ellipsis.IsValid() || len(start.Call.Args) != 0 {
		return
	}
	closure, ok := ast.Unparen(start.Call.Fun).(*ast.FuncLit)
	if !ok || closure.Type.Params.NumFields() != 0 || closure.Type.Results.NumFields() != 0 || len(closure.Body.List) != 2 {
		return
	}
	sleepCall := workerStmtCall(closure.Body.List[0])
	if !workerStockCall(c, p, sleepCall, "time", "Sleep") || len(sleepCall.Args) != 1 {
		return
	}
	if q.sleep, ok = modernTimeoutDuration(p, sleepCall.Args[0]); !ok {
		return
	}
	val, ok := closure.Body.List[1].(*ast.SendStmt)
	if !ok || workerUse(p, val.Chan) != variable {
		return
	}
	if q.message, ok = workerConstString(p, val.Value); !ok || len(q.message) > 128 {
		return
	}
	race, ok := st[2].(*ast.SelectStmt)
	if !ok || len(race.Body.List) != 2 {
		return
	}
	dataArm, timeoutArm := false, false
	for _, arm := range race.Body.List {
		cs, ok := arm.(*ast.CommClause)
		if !ok || len(cs.Body) != 1 {
			return q, false
		}
		line := workerStmtCall(cs.Body[0])
		if !workerStockCall(c, p, line, "fmt", "Println") || len(line.Args) != 1 {
			return q, false
		}
		switch step := cs.Comm.(type) {
		case *ast.AssignStmt:
			if dataArm || step.Tok != token.DEFINE || len(step.Lhs) != 1 || len(step.Rhs) != 1 {
				return q, false
			}
			arg := workerDef(p, step.Lhs[0])
			recv := modernTimeoutRecv(step.Rhs[0])
			if arg == nil || recv == nil || workerUse(p, recv) != variable ||
				!types.Identical(arg.Type(), types.Typ[types.String]) || workerUse(p, line.Args[0]) != arg {
				return q, false
			}
			dataArm = true
		case *ast.ExprStmt:
			if timeoutArm {
				return q, false
			}
			recv := modernTimeoutRecv(step.X)
			if recv == nil {
				return q, false
			}
			after, _ := ast.Unparen(recv).(*ast.CallExpr)
			if !workerStockCall(c, p, after, "time", "After") || len(after.Args) != 1 {
				return q, false
			}
			if q.timeout, ok = modernTimeoutDuration(p, after.Args[0]); !ok {
				return q, false
			}
			if q.expired, ok = workerConstString(p, line.Args[0]); !ok || len(q.expired) > 128 {
				return q, false
			}
			timeoutArm = true
		default:
			return q, false
		}
	}
	return q, dataArm && timeoutArm
}

func (c *Compiler) modernTwoTimeouts(p *Package, main *ast.FuncDecl) string {
	st := main.Body.List
	if len(st) != 6 {
		return ""
	}
	var code strings.Builder
	code.WriteString("pub fn g_main() {\n    crate::go_modern_timer::require_modern_runtime();\n")
	for _, offset := range []int{0, 3} {
		q, ok := c.modernTimeoutBlock(p, st[offset:offset+3])
		if !ok {
			return ""
		}
		fmt.Fprintf(&code, "    crate::go_modern_timer::run_timeout(%du64, %du64, %s, %s);\n",
			q.sleep, q.timeout, rustByteLiteral(q.message+"\n"), rustByteLiteral(q.expired+"\n"))
	}
	code.WriteString("}\n")
	return code.String()
}
