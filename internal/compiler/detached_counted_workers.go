package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Accept only private workers with immutable scalar arguments and a bounded loop. Work remains an OS thread;
// the main-thread call must finish, whereas returned JoinHandles are dropped.
func (c *Compiler) lowerDetachedCallSequence(p *Package, main, helper *ast.FuncDecl) string {
	if len(main.Body.List) < 2 || len(main.Body.List) > 8 {
		return ""
	}
	obj := p.Info.Defs[helper.Name].(*types.Func)
	param := detachedPrintParam(obj.Type().(*types.Signature))
	if param == nil || len(helper.Body.List) != 1 {
		return ""
	}
	loop, ok := helper.Body.List[0].(*ast.ForStmt)
	if !ok || !(len(loop.Body.List) == 1 || len(loop.Body.List) == 2) {
		return ""
	}
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return ""
	}
	idx := workerDef(p, init.Lhs[0])
	if idx == nil || !types.Identical(idx.Type(), types.Typ[types.Int]) {
		return ""
	}
	start, sok := workerConstInt(p, init.Rhs[0])
	// Unparen can return nil for a conditionless loop.
	cond, cok := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	step, pok := loop.Post.(*ast.IncDecStmt)
	if !sok || !cok || cond.Op != token.LSS || workerUse(p, cond.X) != idx ||
		!pok || step.Tok != token.INC || workerUse(p, step.X) != idx {
		return ""
	}
	end, eok := workerConstInt(p, cond.Y)
	// Bound both endpoints before subtraction so overflow is impossible.
	if !eok || start < -32 || start > 32 || end < -32 || end > 32 || end < start || end-start > 16 {
		return ""
	}
	body := loop.Body.List
	var delay string
	if len(body) == 2 {
		ns, ok := c.detachedPrintDelay(p, body[0])
		if !ok {
			return ""
		}
		delay = fmt.Sprintf("std::thread::sleep(std::time::Duration::from_nanos(%du64));\n", ns)
	}
	line, ok := c.detachedPrintLine(p, body[len(body)-1], param, idx)
	if !ok {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn g_main() {\nuse std::io::Write as _;\nfn worker(arg: &[u8]) { for idx in (%di64)..(%di64) {\n%s%s} }\n", start, end, delay, line)
	asyncCount, directCount := 0, 0
	for _, st := range main.Body.List {
		call := workerStmtCall(st)
		g, async := st.(*ast.GoStmt)
		if async {
			call = g.Call
		}
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || workerUse(p, call.Fun) != obj {
			return ""
		}
		lit, ok := workerConstString(p, call.Args[0])
		if !ok || len(lit) > 128 {
			return ""
		}
		if async {
			asyncCount++
			fmt.Fprintf(&b, "drop(std::thread::spawn(move || worker(%s)));\n", rustByteLiteral(lit))
		} else {
			directCount++
			fmt.Fprintf(&b, "worker(%s);\n", rustByteLiteral(lit))
		}
	}
	if asyncCount == 0 || directCount == 0 {
		return ""
	}
	b.WriteString("}\n")
	return b.String()
}
