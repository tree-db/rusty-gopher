package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A checked iterator carrier can preserve a Go error through an any result.
// The entry coordinator supplies only provider calls and pull sites already
// proved to use the same retained iterator graph. These types are not general
// capabilities for aliasing unrelated error producers or formatting any.
type ordinaryIteratorErrorOrigin struct {
	binding *ast.AssignStmt
	failure *ast.ReturnStmt
	slot    *types.Var
}

type ordinaryIteratorErrorReceive struct {
	pull      *ast.AssignStmt
	assertion *ast.TypeAssertExpr
}

type ordinaryIteratorErrorPlan struct {
	pkg      *Package
	boxes   map[ast.Expr]bool
	unboxes map[*ast.TypeAssertExpr]bool
}

func (c *Compiler) prepareOrdinaryIteratorErrors(p *Package, origins []ordinaryIteratorErrorOrigin, uses []ordinaryIteratorErrorReceive) *ordinaryIteratorErrorPlan {
	if !c.eligibleOrdinaryAnyDataPackage(p) || p.Info == nil || c.fs == nil ||
		len(origins) == 0 || len(uses) == 0 {
		return nil
	}
	parents := map[ast.Node]ast.Node{}
	for _, file := range p.Files {
		if !strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") {
			var stack []ast.Node
			ast.Inspect(file, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				if len(stack) > 0 {
					parents[n] = stack[len(stack)-1]
				}
				stack = append(stack, n)
				return true
			})
		}
	}
	plan := &ordinaryIteratorErrorPlan{
		pkg: p, boxes: map[ast.Expr]bool{}, unboxes: map[*ast.TypeAssertExpr]bool{},
	}
	for _, item := range origins {
		if !ordinaryIteratorErrorReturn(p, parents, item) || plan.boxes[item.failure.Results[0]] {
			return nil
		}
		plan.boxes[item.failure.Results[0]] = true
	}
	for _, item := range uses {
		if !ordinaryIteratorErrorAssertion(p, parents, item) || plan.unboxes[item.assertion] {
			return nil
		}
		plan.unboxes[item.assertion] = true
	}
	return plan
}

func ordinaryIteratorEnclosingDecl(parents map[ast.Node]ast.Node, n ast.Node) *ast.FuncDecl {
	for n = parents[n]; n != nil; n = parents[n] {
		switch x := n.(type) {
		case *ast.FuncDecl:
			return x
		case *ast.FuncLit:
			return nil // no unproved closure capture or control target
		}
	}
	return nil
}

func ordinaryIteratorVariable(info *types.Info, expr ast.Expr) *types.Var {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := info.ObjectOf(id).(*types.Var)
	return v
}

func ordinaryIteratorErrorReturn(p *Package, parents map[ast.Node]ast.Node, item ordinaryIteratorErrorOrigin) bool {
	stmt, ret, slot := item.binding, item.failure, item.slot
	if stmt == nil || ret == nil || slot == nil || slot.Pkg() != p.Type || !goError(slot.Type()) ||
		stmt.Tok != token.DEFINE || len(stmt.Lhs) != 2 || len(stmt.Rhs) != 1 || len(ret.Results) != 2 {
		return false
	}
	info := p.Info
	defined, _ := ast.Unparen(stmt.Lhs[1]).(*ast.Ident)
	provider, _ := ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
	if defined == nil || info.Defs[defined] != slot || provider == nil ||
		ordinaryIteratorVariable(info, ret.Results[0]) != slot {
		return false
	}
	tup, _ := info.TypeOf(provider).(*types.Tuple)
	truth := info.Types[ret.Results[1]].Value
	if tup == nil || tup.Len() != 2 || !goError(tup.At(1).Type()) ||
		truth == nil || truth.Kind() != constant.Bool || !constant.BoolVal(truth) {
		return false
	}
	owner := ordinaryIteratorEnclosingDecl(parents, ret)
	if owner == nil {
		return false
	}
	fn, _ := info.Defs[owner.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Type().(*types.Signature).Recv() == nil ||
		!hasOrdinaryIteratorPullResult(fn.Type()) {
		return false
	}
	body, _ := parents[ret].(*ast.BlockStmt)
	guard, _ := parents[body].(*ast.IfStmt)
	if body == nil || guard == nil || guard.Init != nil || guard.Body != body || guard.Else != nil ||
		len(body.List) != 1 {
		return false
	}
	test, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.NEQ {
		return false
	}
	readsSlotThenNil := func(a, b ast.Expr) bool {
		id, _ := ast.Unparen(b).(*ast.Ident)
		if id == nil || ordinaryIteratorVariable(info, a) != slot {
			return false
		}
		_, isNil := info.ObjectOf(id).(*types.Nil)
		return isNil
	}
	if !readsSlotThenNil(test.X, test.Y) && !readsSlotThenNil(test.Y, test.X) {
		return false
	}
	next, _ := parents[stmt].(*ast.BlockStmt)
	if next == nil || parents[guard] != next {
		return false
	}
	for i, s := range next.List {
		if s == stmt {
			return i+1 < len(next.List) && next.List[i+1] == guard
		}
	}
	return false
}

func hasOrdinaryIteratorPullResult(t types.Type) bool {
	if t == nil {
		return false
	}
	sig, _ := types.Unalias(t).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 2 {
		return false
	}
	r := sig.Results()
	return exactRecursiveEmptyInterface(r.At(0).Type()) && types.Identical(r.At(1).Type(), types.Typ[types.Bool])
}

func ordinaryIteratorErrorAssertion(p *Package, parents map[ast.Node]ast.Node, item ordinaryIteratorErrorReceive) bool {
	pull, assert := item.pull, item.assertion
	if pull == nil || assert == nil || assert.Type == nil || len(pull.Lhs) != 2 || len(pull.Rhs) != 1 ||
		pull.Tok != token.DEFINE && pull.Tok != token.ASSIGN {
		return false
	}
	info := p.Info
	call, _ := ast.Unparen(pull.Rhs[0]).(*ast.CallExpr)
	value := ordinaryIteratorVariable(info, pull.Lhs[0])
	if call == nil || value == nil || ordinaryIteratorVariable(info, assert.X) != value ||
		!exactRecursiveEmptyInterface(value.Type()) || !goError(info.TypeOf(assert.Type)) ||
		call.Ellipsis.IsValid() || len(call.Args) != 0 || !hasOrdinaryIteratorPullResult(info.TypeOf(call.Fun)) {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || info.Selections[sel] == nil || info.Selections[sel].Kind() != types.MethodVal {
		return false
	}
	result, _ := info.TypeOf(assert).(*types.Tuple)
	if result == nil || result.Len() != 2 || !goError(result.At(0).Type()) ||
		!types.Identical(result.At(1).Type(), types.Typ[types.Bool]) {
		return false
	}
	owner := ordinaryIteratorEnclosingDecl(parents, pull)
	if owner == nil || ordinaryIteratorEnclosingDecl(parents, assert) != owner {
		return false
	}
	unpack, _ := parents[assert].(*ast.AssignStmt)
	guard, _ := parents[unpack].(*ast.IfStmt)
	if unpack == nil || guard == nil || guard.Init != unpack ||
		unpack.Tok != token.DEFINE && unpack.Tok != token.ASSIGN ||
		len(unpack.Rhs) != 1 || unpack.Rhs[0] != assert || len(unpack.Lhs) != 2 ||
		!goError(info.TypeOf(unpack.Lhs[0])) {
		return false
	}
	ok := ordinaryIteratorVariable(info, unpack.Lhs[1])
	if ok == nil || ordinaryIteratorVariable(info, guard.Cond) != ok ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) {
		return false
	}
	block, _ := parents[pull].(*ast.BlockStmt)
	if block == nil || parents[guard] != block {
		return false
	}
	for i, s := range block.List {
		if s != pull || i+1 >= len(block.List) {
			continue
		}
		if block.List[i+1] == guard {
			return true
		}
		ok := ordinaryIteratorVariable(info, pull.Lhs[1])
		return i+2 < len(block.List) && block.List[i+2] == guard &&
			ordinaryIteratorFailedPullGuard(info, block.List[i+1], ok)
	}
	return false
}

func ordinaryIteratorFailedPullGuard(info *types.Info, stmt ast.Stmt, ok *types.Var) bool {
	if guard, yes := stmt.(*ast.IfStmt); yes && ok != nil && guard.Init == nil &&
		guard.Else == nil && len(guard.Body.List) == 1 {
		if cond, yes := ast.Unparen(guard.Cond).(*ast.UnaryExpr); yes && cond.Op == token.NOT &&
			ordinaryIteratorVariable(info, cond.X) == ok {
			switch x := guard.Body.List[0].(type) {
			case *ast.ReturnStmt:
				return true
			case *ast.BranchStmt:
				return x.Tok == token.BREAK && x.Label == nil
			}
		}
	}
	return false
}

// The graph coordinator must have committed the retained producer, the ordinary
// data ABI and the existing tagged GoError runtime before using these sites.
// Merely preparing or installing this ledger does not activate any of them.
func (c *Compiler) commitOrdinaryIteratorErrors(plan *ordinaryIteratorErrorPlan) {
	if c.ordinaryIteratorErrors == nil {
		c.ordinaryIteratorErrors = make(map[*types.Package]*ordinaryIteratorErrorPlan)
	}
	c.ordinaryIteratorErrors[plan.pkg.Type] = plan
}

func (e Emitter) ordinaryIteratorErrorSitePlan() *ordinaryIteratorErrorPlan {
	if !e.ordinaryAnyCollections() || !e.c.usesErrorValues() {
		return nil
	}
	return e.c.ordinaryIteratorErrors[e.p.Type]
}

func (e Emitter) ordinaryIteratorErrorBox(x ast.Expr, source types.Type) string {
	plan := e.ordinaryIteratorErrorSitePlan()
	if plan == nil || !plan.boxes[x] || !goError(source) {
		return ""
	}
	e.c.usesOrdinaryIteratorErrors = true
	return "match " + e.eval(x, source) + " { Some(_g_iterator_error) => " +
		ordinaryAnyRustType + "::Error(_g_iterator_error), None => " + ordinaryAnyRustType + "::Nil }"
}

func (e Emitter) ordinaryIteratorErrorUnbox(n *ast.TypeAssertExpr) string {
	plan := e.ordinaryIteratorErrorSitePlan()
	if plan == nil || !plan.unboxes[n] {
		return ""
	}
	e.c.usesOrdinaryIteratorErrors = true
	return "match " + e.eval(n.X, nil) + " { " + ordinaryAnyRustType +
		"::Error(_g_iterator_error) => (Some(_g_iterator_error), true), _ => (None, false) }"
}
