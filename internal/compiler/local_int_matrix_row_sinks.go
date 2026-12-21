package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Only the checked table field's exact direct comparison and diagnostic
// calls are sinks. The row representation must also have been admitted.
type localIntMatrixRowSink struct {
	row        *types.Struct
	handle     *types.Var
	diagnostic bool
}

func (e Emitter) localIntMatrixRowSink(n *ast.CallExpr, diagnostic bool) bool {
	plan, ok := e.c.localIntMatrixRowSinks[n]
	return ok && e.test && !e.example && plan.diagnostic == diagnostic &&
		e.testHandles[plan.handle] && e.c.localIntMatrixTestRows[plan.row]
}

func exactMatrixTestMethod(p *Package, n *ast.CallExpr, name string, handle *types.Var) bool {
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || n.Ellipsis.IsValid() || handle == nil {
		return false
	}
	recv, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok || p.Info.Uses[recv] != handle {
		return false
	}
	method := p.Info.Selections[sel]
	return method != nil && method.Kind() == types.MethodVal && method.Obj().Name() == name &&
		method.Obj().Pkg() != nil && method.Obj().Pkg().Path() == "testing" && standardTestT(method.Recv())
}

func localMatrixCallbackRead(p *Package, operand ast.Expr, body *ast.BlockStmt) bool {
	id, ok := ast.Unparen(operand).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	return ok && !v.IsField() && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() &&
		v.Pos() > body.Pos() && v.Pos() < body.End() && plainRaggedIntPrint(p.Info.TypeOf(operand))
}

func twoBareMatrixTestVerbs(text string) bool {
	verbs := 0
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			continue
		}
		d, issue := readFormatDirective(text, i+1, true)
		if issue != "" || d.end != i+1 || d.verb != '%' && d.verb != 'v' {
			return false
		}
		i = d.end
		if d.verb == 'v' {
			verbs++
		}
	}
	return verbs == 2
}

// Establish the same synchronous child boundary for expected sinks and
// proved ordinary producer inputs; any enclosing callback is not enough.
func (e Emitter) localIntMatrixTestChild(call *ast.CallExpr, up map[ast.Node]ast.Node, root *types.Var) (*ast.FuncLit, *types.Var) {
	var child *ast.FuncLit
	for at := up[call]; at != nil; at = up[at] {
		if f, ok := at.(*ast.FuncLit); ok {
			child = f
			break
		}
	}
	if child == nil {
		return nil, nil
	}
	arg := fixtureOuter(child, up)
	run, ok := up[arg].(*ast.CallExpr)
	if !ok || len(run.Args) != 2 || run.Args[1] != arg || !exactMatrixTestMethod(e.p, run, "Run", root) {
		return nil, nil
	}
	expr := fixtureOuter(run, up)
	stmt, ok := up[expr].(*ast.ExprStmt)
	sig := e.subtestCallbackSignature(child)
	if !ok || stmt.X != expr || sig == nil {
		return nil, nil
	}
	return child, sig.Params().At(0)
}

// Called only for a direct, nonindirect matrix field selector of a fresh
// ranged row, after the existing readonly fixture closure checks. A proof
// is retained only if every use of that table and all its rows passes.
func (e Emitter) checkLocalIntMatrixRowSink(x ast.Expr, up map[ast.Node]ast.Node, root *types.Var, row *types.Struct) (*ast.CallExpr, localIntMatrixRowSink) {
	var none localIntMatrixRowSink
	call, ok := up[x].(*ast.CallExpr)
	if !ok || root == nil || call.Ellipsis.IsValid() {
		return nil, none
	}
	child, handle := e.localIntMatrixTestChild(call, up, root)
	if child == nil {
		return nil, none
	}
	info := e.p.Info
	switch len(call.Args) {
	case 2:
		if call.Args[1] == x && localMatrixCallbackRead(e.p, call.Args[0], child.Body) &&
			workerStockCall(e.c, e.p, call, "reflect", "DeepEqual") {
			return call, localIntMatrixRowSink{row: row, handle: handle}
		}
	case 3:
		if call.Args[2] == x && localMatrixCallbackRead(e.p, call.Args[1], child.Body) &&
			exactMatrixTestMethod(e.p, call, "Errorf", handle) {
			v := info.Types[call.Args[0]].Value
			if v != nil && v.Kind() == constant.String && twoBareMatrixTestVerbs(constant.StringVal(v)) {
				return call, localIntMatrixRowSink{row: row, handle: handle, diagnostic: true}
			}
		}
	}
	return nil, none
}
