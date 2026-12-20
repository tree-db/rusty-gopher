package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"net/http"
	"time"
)

// Go 1.26.3 net/http's response Writer keeps a single write of at most
// bufferBeforeChunkingSize bytes until the handler returns. Above that it
// may write to the connection before the deferred log, which this profile
// cannot represent while Hyper waits for the complete reply.
const http1ContextBufferedResponseBytes = 2048

// Only the closed stock Request.Context -> select(time.After, Context.Done)
// form is represented here. This is not a general context or select lowering.
type http1ContextPlan struct {
	start, end, cancelPrefix string
	successBody, successMIME string
	delayNS                 int64
	cancelStatus            int
}

func (m http1Matcher) contextMethod(x ast.Expr, owner types.Object, name string) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || m.obj(sel.X) != owner {
		return nil
	}
	obj, index, _ := types.LookupFieldOrMethod(owner.Type(), false, nil, name)
	info := m.info.Selections[sel]
	if obj == nil || len(index) != 1 || info == nil || info.Kind() != types.MethodVal || info.Obj() != obj {
		return nil
	}
	return call
}

func (m http1Matcher) contextDefine(s ast.Stmt) (types.Object, ast.Expr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil, nil
	}
	return m.info.Defs[id], a.Rhs[0]
}

func (m http1Matcher) contextText(s ast.Stmt) (string, bool) {
	print := m.importedCall(s, m.fmt, "Println")
	if print == nil || len(print.Args) != 1 {
		return "", false
	}
	text, ok := m.constString(print.Args[0])
	return text, ok && len(text) <= 1024
}

func (m http1Matcher) contextCase(s ast.Stmt) ast.Expr {
	stmt, _ := s.(*ast.ExprStmt)
	if stmt == nil {
		return nil
	}
	recv, _ := ast.Unparen(stmt.X).(*ast.UnaryExpr)
	if recv == nil || recv.Op != token.ARROW {
		return nil
	}
	return recv.X
}

func (m http1Matcher) contextCancel(body []ast.Stmt, writer, ctx types.Object) (string, int, bool) {
	if len(body) != 4 {
		return "", 0, false
	}
	errObj, errExpr := m.contextDefine(body[0])
	if errObj == nil || m.contextMethod(errExpr, ctx, "Err") == nil ||
		!types.Identical(errObj.Type(), types.Universe.Lookup("error").Type()) {
		return "", 0, false
	}
	print := m.importedCall(body[1], m.fmt, "Println")
	if print == nil || len(print.Args) != 2 || m.obj(print.Args[1]) != errObj {
		return "", 0, false
	}
	prefix, ok := m.constString(print.Args[0])
	if !ok || len(prefix) > 1024 {
		return "", 0, false
	}
	status, val := m.contextDefine(body[2])
	if status == nil || !types.Identical(status.Type(), types.Typ[types.Int]) {
		return "", 0, false
	}
	sel, _ := ast.Unparen(val).(*ast.SelectorExpr)
	if sel == nil {
		return "", 0, false
	}
	pkg, _ := m.obj(sel.X).(*types.PkgName)
	c, _ := m.info.Uses[sel.Sel].(*types.Const)
	if pkg == nil || pkg.Imported() != m.http || c == nil || c.Pkg() != m.http || c.Val().Kind() != constant.Int {
		return "", 0, false
	}
	code, valid := constant.Int64Val(c.Val())
	if !valid || code < 400 || code > 599 {
		return "", 0, false
	}
	write := m.importedCall(body[3], m.http, "Error")
	if write == nil || len(write.Args) != 3 || m.obj(write.Args[0]) != writer ||
		m.contextMethod(write.Args[1], errObj, "Error") == nil || m.obj(write.Args[2]) != status {
		return "", 0, false
	}
	return prefix, int(code), true
}

func (m http1Matcher) contextHandler(d *ast.FuncDecl, writer, req types.Object) (*http1ContextPlan, bool) {
	if m.time == nil || len(d.Body.List) != 4 {
		return nil, false
	}
	stmts := d.Body.List
	ctx, expr := m.contextDefine(stmts[0])
	if ctx == nil || m.contextMethod(expr, req, "Context") == nil {
		return nil, false
	}
	named, _ := types.Unalias(ctx.Type()).(*types.Named)
	if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "context" ||
		named.Obj().Name() != "Context" {
		return nil, false
	}
	start, ok := m.contextText(stmts[1])
	deferred, _ := stmts[2].(*ast.DeferStmt)
	if !ok || deferred == nil {
		return nil, false
	}
	end, ok := m.contextText(&ast.ExprStmt{X: deferred.Call})
	choose, _ := stmts[3].(*ast.SelectStmt)
	if !ok || choose == nil || len(choose.Body.List) != 2 {
		return nil, false
	}
	duration := m.time.Scope().Lookup("Duration")
	if duration == nil {
		return nil, false
	}
	plan := &http1ContextPlan{start: start, end: end}
	for _, stmt := range choose.Body.List {
		clause, _ := stmt.(*ast.CommClause)
		if clause == nil || clause.Comm == nil {
			return nil, false
		}
		receive := m.contextCase(clause.Comm)
		if receive == nil {
			return nil, false
		}
		if m.contextMethod(receive, ctx, "Done") != nil {
			prefix, status, ok := m.contextCancel(clause.Body, writer, ctx)
			if !ok || plan.cancelStatus != 0 {
				return nil, false
			}
			plan.cancelPrefix, plan.cancelStatus = prefix, status
			continue
		}
		timer := m.importedCall(&ast.ExprStmt{X: receive}, m.time, "After")
		if timer == nil || len(timer.Args) != 1 || plan.delayNS != 0 || len(clause.Body) != 1 {
			return nil, false
		}
		t := m.info.Types[ast.Unparen(timer.Args[0])]
		if t.Value == nil || t.Value.Kind() != constant.Int || !types.Identical(t.Type, duration.Type()) {
			return nil, false
		}
		delay, ok := constant.Int64Val(t.Value)
		if !ok || delay <= 0 || delay > int64(30*time.Second) {
			return nil, false
		}
		write, ok := m.variadicText(clause.Body[0], writer, nil, nil)
		if !ok || len(write.bytes) > http1ContextBufferedResponseBytes {
			return nil, false
		}
		plan.delayNS, plan.successBody = delay, write.bytes
		if write.bytes != "" {
			plan.successMIME = http.DetectContentType([]byte(write.bytes))
		}
	}
	return plan, plan.delayNS > 0 && plan.cancelStatus != 0
}
