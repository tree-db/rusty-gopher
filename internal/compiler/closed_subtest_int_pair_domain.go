package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// closedSubtestIntPairDomain is a finite correlated value proof, not a
// translation of Range, fmt.Sprint, testing.T.Run, or a constructor.
// A later emitter still has to consume the original typed name and child
// callback, enforce its synchronous test contract, and own every live use.
type closedSubtestIntPairDomain struct {
	p       *Package
	outer   *ast.RangeStmt
	run     *ast.CallExpr
	child   *ast.FuncLit
	row     *types.Var
	width   *types.Var
	height  *types.Var
	pairs   [][2]int64
}

func closedPairIdent(x ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id
}

func closedPlainIntPair(t types.Type) bool {
	a, ok := t.(*types.Array)
	return ok && a.Len() == 2 && types.Identical(a.Elem(), types.Typ[types.Int])
}

// Accept only an actual current test handle calling its direct stock Run
// once per original literal row. This does not turn an arbitrary callback
// or a captured reused range cell into a from-scratch unrolled test table.
func (c *Compiler) prepareClosedSubtestIntPairDomain(p *Package, root *ast.FuncDecl) *closedSubtestIntPairDomain {
	if p == nil || p.Type == nil || p.Info == nil || root == nil || root.Body == nil ||
		len(root.Body.List) != 1 || !looksLikeGoTest(root.Name.Name, "Test") || !testingParam(p, root, "T") {
		return nil
	}
	r, _ := root.Body.List[0].(*ast.RangeStmt)
	if r == nil || r.Tok != token.DEFINE || r.Body == nil || len(r.Body.List) != 1 ||
		closedPairIdent(r.Key) == nil || closedPairIdent(r.Key).Name != "_" {
		return nil
	}
	v, _ := p.Info.Defs[closedPairIdent(r.Value)].(*types.Var)
	table, _ := ast.Unparen(r.X).(*ast.CompositeLit)
	if v == nil || !closedPlainIntPair(v.Type()) || table == nil || len(table.Elts) == 0 || len(table.Elts) > 32 {
		return nil
	}
	t, _ := p.Info.TypeOf(table).(*types.Slice)
	if t == nil || !closedPlainIntPair(t.Elem()) {
		return nil
	}
	q := &closedSubtestIntPairDomain{p: p, outer: r, row: v}
	for _, raw := range table.Elts {
		row, _ := ast.Unparen(raw).(*ast.CompositeLit)
		if row == nil || !closedPlainIntPair(p.Info.TypeOf(row)) || len(row.Elts) != 2 {
			return nil
		}
		var values [2]int64
		for i, cell := range row.Elts {
			tv := p.Info.Types[ast.Unparen(cell)]
			if tv.Value == nil || tv.Value.Kind() != constant.Int || !types.Identical(tv.Type, types.Typ[types.Int]) {
				return nil
			}
			n, ok := constant.Int64Val(tv.Value)
			if !ok || n < 1 || n > 1<<20 {
				return nil
			}
			values[i] = n
		}
		// Keep correlated pairs, not two independent extrema. Check each
		// product without evaluating an overflowing signed multiplication.
		if values[0] > (1<<20)/values[1] {
			return nil
		}
		q.pairs = append(q.pairs, values)
	}

	stmt, _ := r.Body.List[0].(*ast.ExprStmt)
	if stmt == nil {
		return nil
	}
	run, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	if run == nil || len(run.Args) != 2 || run.Ellipsis.IsValid() {
		return nil
	}
	runSel, _ := ast.Unparen(run.Fun).(*ast.SelectorExpr)
	if runSel == nil {
		return nil
	}
	rootFn, _ := p.Info.Defs[root.Name].(*types.Func)
	if rootFn == nil || rootFn.Pkg() != p.Type || rootFn.Parent() != p.Type.Scope() {
		return nil
	}
	rootHandle := rootFn.Type().(*types.Signature).Params().At(0)
	outerHandleID := closedPairIdent(runSel.X)
	chosen := p.Info.Selections[runSel]
	if chosen == nil || chosen.Kind() != types.MethodVal || len(chosen.Index()) != 1 ||
		!standardTestT(chosen.Recv()) || chosen.Obj().Pkg() == nil || chosen.Obj().Pkg().Path() != "testing" ||
		chosen.Obj().Name() != "Run" || p.Info.Uses[outerHandleID] != rootHandle {
		return nil
	}
	name, _ := ast.Unparen(run.Args[0]).(*ast.CallExpr)
	if name == nil || len(name.Args) != 1 || name.Ellipsis.IsValid() {
		return nil
	}
	fmtFn := c.standardImportedFunc(p, name)
	nameRow := closedPairIdent(name.Args[0])
	if fmtFn == nil || fmtFn.Pkg() == nil || fmtFn.Pkg().Path() != "fmt" || fmtFn.Name() != "Sprint" ||
		p.Info.Uses[nameRow] != v {
		return nil
	}
	child, _ := ast.Unparen(run.Args[1]).(*ast.FuncLit)
	if child == nil || child.Body == nil || len(child.Body.List) < 1 {
		return nil
	}
	sig := (Emitter{p: p}).subtestCallbackSignature(child)
	if sig == nil {
		return nil
	}
	q.run, q.child = run, child
	childHandle := sig.Params().At(0)
	start, _ := child.Body.List[0].(*ast.AssignStmt)
	if start == nil || start.Tok != token.DEFINE || len(start.Lhs) != 2 || len(start.Rhs) != 2 {
		return nil
	}
	q.width, _ = p.Info.Defs[closedPairIdent(start.Lhs[0])].(*types.Var)
	q.height, _ = p.Info.Defs[closedPairIdent(start.Lhs[1])].(*types.Var)
	if q.width == nil || q.height == nil || q.width == q.height || !types.Identical(q.width.Type(), types.Typ[types.Int]) ||
		!types.Identical(q.height.Type(), types.Typ[types.Int]) {
		return nil
	}
	rows := map[*ast.Ident]bool{nameRow: true}
	for i, x := range start.Rhs {
		at, _ := ast.Unparen(x).(*ast.IndexExpr)
		if at == nil {
			return nil
		}
		id := closedPairIdent(at.X)
		tv := p.Info.Types[ast.Unparen(at.Index)]
		if p.Info.Uses[id] != v || tv.Value == nil || tv.Value.Kind() != constant.Int {
			return nil
		}
		value, ok := constant.Int64Val(tv.Value)
		if !ok || value != int64(i) {
			return nil
		}
		rows[id] = true
	}

	mutable := func(x ast.Expr) bool {
		ref := p.Info.Uses[closedPairIdent(x)]
		return ref == q.width || ref == q.height
	}
	// Capturing the integer values for local computations is fine; they
	// cannot be rebound or booked through an address. No unknown handle
	// forwarding can turn this particular test child into parallel work.
	touches := map[*ast.Ident]bool{outerHandleID: true}
	ok := true
	ast.Inspect(root.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		switch x := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt:
			ok = false
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				ok = ok && !mutable(lhs)
			}
		case *ast.IncDecStmt:
			ok = !mutable(x.X)
		case *ast.RangeStmt:
			ok = !mutable(x.Key) && !mutable(x.Value)
		case *ast.UnaryExpr:
			ok = x.Op != token.AND || !mutable(x.X)
		case *ast.CallExpr:
			sel, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
			if sel == nil {
				break
			}
			id := closedPairIdent(sel.X)
			if p.Info.Uses[id] != childHandle {
				break
			}
			pick := p.Info.Selections[sel]
			// The original testing.T methods (for example Helper and Errorf)
			// are promoted through testing.common. Keep the exact selected
			// stock receiver and live handle, rather than requiring a direct
			// one-component selection path for these admitted calls.
			if pick == nil || !exactMatrixTestMethod(p, x, pick.Obj().Name(), childHandle) {
				ok = false
				break
			}
			switch pick.Obj().Name() {
			case "Helper", "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow", "Log", "Logf", "Name":
				touches[id] = true
			default:
				ok = false
			}
		case *ast.Ident:
			switch p.Info.Uses[x] {
			case v:
				ok = rows[x]
			case rootHandle, childHandle:
				ok = touches[x]
			}
		}
		return ok
	})
	if !ok {
		return nil
	}
	return q
}

func (q *closedSubtestIntPairDomain) observes(p *Package, site *ast.CallExpr) bool {
	// The first child statement installed those two immutable objects.
	// Consult object identity and lexical enclosure, not source spelling.
	return q != nil && p != nil && p == q.p && p.Info != nil && site != nil && len(site.Args) >= 2 &&
		q.child.Body.List[0].End() < site.Pos() && site.End() < q.child.End() &&
		p.Info.Uses[closedPairIdent(site.Args[0])] == q.width &&
		p.Info.Uses[closedPairIdent(site.Args[1])] == q.height
}
