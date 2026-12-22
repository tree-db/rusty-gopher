package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const scopedIntYieldFeature = "direct closed integer yield ranges and collection"

type intYieldRecurrence struct {
	node          *ast.FuncDecl
	first, second int64
	nextA, nextB  string
}

type intYieldRange struct {
	list *ast.CallExpr
	step *intYieldRecurrence
}

type scopedIntYieldPlan struct {
	declarations map[*ast.FuncDecl]*intYieldRecurrence
	ranges       map[*ast.RangeStmt]intYieldRange
	collects     map[*ast.CallExpr]*ast.CallExpr
	collectIDs   map[*ast.CallExpr]*ast.Ident
	listCalls    map[*ast.CallExpr]bool
	iterImports  map[*ast.Ident]bool
}

func (p *scopedIntYieldPlan) active() bool {
	return p != nil && (len(p.ranges) != 0 || len(p.collects) != 0)
}

func (c *Compiler) scopedIntYieldGraph() bool {
	return c.countedIntYields != nil || c.scopedIntYield.active()
}

func (c *Compiler) stockIntSeq(t types.Type, element types.Type) bool {
	if !c.stockIterSeq || c.pkgs["iter"] != nil || t == nil {
		return false
	}
	n := listNamed(t)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "iter" ||
		n.Obj().Pkg().Scope().Lookup("Seq") != n.Obj() || n.TypeArgs().Len() != 1 ||
		!types.Identical(n.TypeArgs().At(0), element) {
		return false
	}
	sig, ok := n.Underlying().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return false
	}
	return exactIntYieldCallback(sig.Params().At(0).Type(), element)
}

func exactIntYieldCallback(t types.Type, element types.Type) bool {
	sig, ok := types.Unalias(t).(*types.Signature)
	return ok && !sig.Variadic() && sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), element) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
}

// Only a direct standard iter.Seq[T] selector in an approved producer
// declaration may justify an opaque iter import. It never opens iter.Pull
// or permits a general first-class sequence ABI.
func (c *Compiler) intSeqImportSite(p *Package, d *ast.FuncDecl) *ast.Ident {
	if d.Type.Results == nil || len(d.Type.Results.List) != 1 {
		return nil
	}
	x := ast.Unparen(d.Type.Results.List[0].Type)
	idx, ok := x.(*ast.IndexExpr)
	if !ok {
		return nil
	}
	sel, ok := ast.Unparen(idx.X).(*ast.SelectorExpr)
	if !ok || p.Info.Selections[sel] != nil {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	b, ok := p.Info.Uses[id].(*types.PkgName)
	obj, bound := p.Info.Uses[sel.Sel].(*types.TypeName)
	if !ok || !bound || b.Imported().Path() != "iter" || b.Imported().Scope().Lookup("Seq") != obj {
		return nil
	}
	return id
}

func (c *Compiler) scopedIterImport(p *Package, spec *ast.ImportSpec, path string) bool {
	if path != "iter" || !c.scopedIntYield.active() {
		return false
	}
	binding := testImportObject(p, spec)
	if binding == nil {
		return false
	}
	seen := false
	for id, obj := range p.Info.Uses {
		if obj == binding {
			if !c.scopedIntYield.iterImports[id] {
				return false
			}
			seen = true
		}
	}
	return seen
}

func yieldReturnClosure(p *Package, f *ast.FuncDecl, element types.Type) (*ast.FuncLit, *types.Var) {
	if f == nil || f.Body == nil || len(f.Body.List) != 1 {
		return nil, nil
	}
	r, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return nil, nil
	}
	lit, ok := ast.Unparen(r.Results[0]).(*ast.FuncLit)
	if !ok || lit.Body == nil {
		return nil, nil
	}
	sig, ok := p.Info.TypeOf(lit).(*types.Signature)
	if !ok || sig.Params().Len() != 1 || sig.Results().Len() != 0 || sig.Variadic() {
		return nil, nil
	}
	yield := sig.Params().At(0)
	if yield.Name() == "_" || !exactIntYieldCallback(yield.Type(), element) {
		return nil, nil
	}
	return lit, yield
}

func singleCheckedYield(p *Package, stmt ast.Stmt, yield *types.Var) ast.Expr {
	n, ok := stmt.(*ast.IfStmt)
	if !ok || n.Init != nil || n.Else != nil || len(n.Body.List) != 1 {
		return nil
	}
	ret, ok := n.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 0 {
		return nil
	}
	not, ok := ast.Unparen(n.Cond).(*ast.UnaryExpr)
	if !ok || not.Op != token.NOT {
		return nil
	}
	call, ok := ast.Unparen(not.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || listIdent(p.Info, call.Fun) != yield || len(call.Args) != 1 {
		return nil
	}
	return call.Args[0]
}

func intYieldConstant(p *Package, x ast.Expr) (int64, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

func intYieldUpdateExpr(p *Package, x ast.Expr, a, b *types.Var, budget *int) (string, bool) {
	*budget--
	if *budget < 0 || !types.Identical(types.Default(p.Info.TypeOf(x)), types.Typ[types.Int]) {
		return "", false
	}
	if n, ok := intYieldConstant(p, x); ok {
		return fmt.Sprintf("(%di64)", n), true
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		switch p.Info.Uses[n] {
		case a:
			return "a", true
		case b:
			return "b", true
		}
	case *ast.UnaryExpr:
		v, ok := intYieldUpdateExpr(p, n.X, a, b, budget)
		if ok && n.Op == token.ADD {
			return v, true
		}
		if ok && n.Op == token.SUB {
			return "(" + v + ").wrapping_neg()", true
		}
	case *ast.BinaryExpr:
		method := ""
		switch n.Op {
		case token.ADD:
			method = "wrapping_add"
		case token.SUB:
			method = "wrapping_sub"
		case token.MUL:
			method = "wrapping_mul"
		}
		if method != "" {
			l, left := intYieldUpdateExpr(p, n.X, a, b, budget)
			r, right := intYieldUpdateExpr(p, n.Y, a, b, budget)
			if left && right {
				return "(" + l + ")." + method + "(" + r + ")", true
			}
		}
	}
	return "", false
}

// A literal, capture-free producer with a two-register scalar recurrence.
// The allowed arithmetic is pure, total, and uses Go-width wraparound.
// Never execute or precompute source loop iterations during translation.
func (c *Compiler) matchIntYieldRecurrence(p *Package, d *ast.FuncDecl, fn *types.Func) *intYieldRecurrence {
	if d.Recv != nil || d.Type.TypeParams != nil || d.Name.Name == "init" || fn == nil {
		return nil
	}
	s := fn.Type().(*types.Signature)
	i := types.Typ[types.Int]
	if s.Params().Len() != 0 || s.Results().Len() != 1 || !c.stockIntSeq(s.Results().At(0).Type(), i) {
		return nil
	}
	lit, yield := yieldReturnClosure(p, d, i)
	if lit == nil || len(lit.Body.List) != 2 {
		return nil
	}
	init, ok := lit.Body.List[0].(*ast.AssignStmt)
	loop, looping := lit.Body.List[1].(*ast.ForStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 2 ||
		!looping || loop.Cond != nil || loop.Post != nil || loop.Init != nil || len(loop.Body.List) != 2 {
		return nil
	}
	a, one := listIdent(p.Info, init.Lhs[0]).(*types.Var)
	b, two := listIdent(p.Info, init.Lhs[1]).(*types.Var)
	if !one || !two || a == b || a.Name() == "_" || b.Name() == "_" ||
		!types.Identical(a.Type(), i) || !types.Identical(b.Type(), i) ||
		listIdent(p.Info, singleCheckedYield(p, loop.Body.List[0], yield)) != a {
		return nil
	}
	seedA, haveA := intYieldConstant(p, init.Rhs[0])
	seedB, haveB := intYieldConstant(p, init.Rhs[1])
	u, updates := loop.Body.List[1].(*ast.AssignStmt)
	if !haveA || !haveB || !updates || u.Tok != token.ASSIGN || len(u.Lhs) != 2 || len(u.Rhs) != 2 ||
		listIdent(p.Info, u.Lhs[0]) != a || listIdent(p.Info, u.Lhs[1]) != b {
		return nil
	}
	budget := 32
	l, ok1 := intYieldUpdateExpr(p, u.Rhs[0], a, b, &budget)
	r, ok2 := intYieldUpdateExpr(p, u.Rhs[1], a, b, &budget)
	if !ok1 || !ok2 || c.intSeqImportSite(p, d) == nil {
		return nil
	}
	return &intYieldRecurrence{node: d, first: seedA, second: seedB, nextA: l, nextB: r}
}

func (c *Compiler) collectIntYieldRecurrences() {
	if !c.stockIterSeq || c.pkgs["iter"] != nil {
		return
	}
	c.scopedIntYield = &scopedIntYieldPlan{
		declarations: map[*ast.FuncDecl]*intYieldRecurrence{}, ranges: map[*ast.RangeStmt]intYieldRange{},
		collects: map[*ast.CallExpr]*ast.CallExpr{}, collectIDs: map[*ast.CallExpr]*ast.Ident{},
		listCalls: map[*ast.CallExpr]bool{}, iterImports: map[*ast.Ident]bool{},
	}
	q := c.scopedIntYield
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] {
			continue
		}
		checked := map[*types.Func]*intYieldRecurrence{}
		for _, file := range p.Files {
			if strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, declaration := range file.Decls {
				if d, ok := declaration.(*ast.FuncDecl); ok {
					fn, _ := p.Info.Defs[d.Name].(*types.Func)
					if r := c.matchIntYieldRecurrence(p, d, fn); r != nil {
						checked[fn] = r
					}
				}
			}
		}
		allowed := map[*ast.Ident]bool{}
		for _, file := range p.Files {
			if strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, declaration := range file.Decls {
				d, ok := declaration.(*ast.FuncDecl)
				if !ok || d.Recv != nil || d.Type.TypeParams != nil || d.Body == nil || d.Name.Name == "init" {
					continue
				}
				ast.Inspect(d.Body, func(x ast.Node) bool {
					switch x.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						return false
					}
					n, ok := x.(*ast.RangeStmt)
					if !ok || n.Value != nil {
						return true
					}
					call, ok := ast.Unparen(n.X).(*ast.CallExpr)
					if !ok || call.Ellipsis.IsValid() || len(call.Args) != 0 {
						return true
					}
					id, ok := ast.Unparen(call.Fun).(*ast.Ident)
					if !ok {
						return true
					}
					f, _ := p.Info.Uses[id].(*types.Func)
					if r := checked[f]; r != nil {
						q.ranges[n] = intYieldRange{step: r}
						q.declarations[r.node] = r
						q.iterImports[c.intSeqImportSite(p, r.node)] = true
						allowed[id] = true
					}
					return true
				})
			}
		}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					f, _ := p.Info.Uses[id].(*types.Func)
					if r := checked[f]; r != nil && q.declarations[r.node] != nil && !allowed[id] {
						c.bad(id.Pos(), "unsupported", scopedIntYieldFeature+" recurrence must appear only at a direct range site")
					}
				}
				return true
			})
		}
	}
}

func (c *Compiler) stockClosedCollect(p *Package, call *ast.CallExpr) *ast.Ident {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		!plainIntSliceType(p.Info.TypeOf(call)) || !c.stockIntSeq(p.Info.TypeOf(call.Args[0]), types.Typ[types.Int]) {
		return nil
	}
	x := ast.Unparen(call.Fun)
	switch n := x.(type) {
	case *ast.IndexExpr:
		x = ast.Unparen(n.X)
	case *ast.IndexListExpr:
		x = ast.Unparen(n.X)
	}
	sel, ok := x.(*ast.SelectorExpr)
	if !ok || p.Info.Selections[sel] != nil || sel.Sel.Name != "Collect" {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pn, valid := p.Info.Uses[id].(*types.PkgName)
	f, bound := p.Info.Uses[sel.Sel].(*types.Func)
	inst, concrete := p.Info.Instances[sel.Sel]
	if !valid || !bound || !concrete || pn.Imported().Path() != "slices" || f.Pkg() != pn.Imported() ||
		f.Pkg().Scope().Lookup("Collect") != f || inst.TypeArgs.Len() != 1 ||
		!types.Identical(inst.TypeArgs.At(0), types.Typ[types.Int]) {
		return nil
	}
	return sel.Sel
}

// Keep only operations whose result cannot depend on the collected slice's
// unmodeled spare capacity. This is intentionally narrower than the heap
// append profiles, even when they are selected for unrelated source.
func (e Emitter) closedCollectRead(x ast.Expr, parents map[ast.Node]ast.Node) bool {
	for p, ok := parents[x].(*ast.ParenExpr); ok; p, ok = parents[x].(*ast.ParenExpr) {
		x = p
	}
	switch parent := parents[x].(type) {
	case *ast.BinaryExpr:
		return (parent.Op == token.EQL || parent.Op == token.NEQ) &&
			(parent.X == x && e.nilLiteral(parent.Y) || parent.Y == x && e.nilLiteral(parent.X))
	case *ast.CallExpr:
		if len(parent.Args) == 1 && parent.Args[0] == x && !parent.Ellipsis.IsValid() &&
			listIdent(e.p.Info, parent.Fun) == types.Universe.Lookup("len") {
			return true
		}
		if _, stmt := parents[parent].(*ast.ExprStmt); stmt && e.plainSlicePrintSite(parent) {
			for _, arg := range parent.Args {
				if arg == x {
					return true
				}
			}
		}
	case *ast.ExprStmt:
		_, call := ast.Unparen(x).(*ast.CallExpr)
		return call
	}
	return false
}

func plainIntSliceType(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.Typ[types.Int]))
}

func (e Emitter) scopedIntYieldRange(n *ast.RangeStmt) string {
	if from := e.countedIntYieldRange(n); from != "" {
		return from
	}
	q := e.c.scopedIntYield
	if q == nil {
		return ""
	}
	if r := q.ranges[n]; r.list != nil {
		return e.closedListYieldReceiver(r.list) + ".yield_iter()"
	} else if r.step != nil {
		p := r.step
		return fmt.Sprintf("{ let mut pair = (%di64, %di64); let mut first = true; "+
			"std::iter::from_fn(move || { if first { first = false; } else { "+
			"let (a, b) = pair; pair = (%s, %s); } Some(pair.0) }) }",
			p.first, p.second, p.nextA, p.nextB)
	}
	return ""
}

func (e Emitter) closedListYieldReceiver(n *ast.CallExpr) string {
	id := ast.Unparen(ast.Unparen(n.Fun).(*ast.SelectorExpr).X).(*ast.Ident)
	return e.object(e.p.Info.Uses[id], id.Name)
}

func (e Emitter) scopedIntYieldCollect(n *ast.CallExpr) string {
	q := e.c.scopedIntYield
	if q == nil || q.collects[n] == nil {
		return ""
	}
	if e.c.stdlibCallAudit != nil {
		e.reject(n, scopedIntYieldFeature+" collection has no full stdlib adapter catalog entry")
	}
	e.c.usesSlice = true
	return e.closedListYieldReceiver(q.collects[n]) + ".collect_yield()"
}
