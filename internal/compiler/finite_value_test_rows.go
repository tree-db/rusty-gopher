package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Admit one already-certified value record in an otherwise scalar
// anonymous test row. This does not admit slices of the finite record,
// pointers to it, or compound production rows.
func (c *Compiler) finiteValueRowField(t types.Type) bool {
	n, ok := t.(*types.Named)
	if !ok || n.TypeArgs().Len() != 1 || mutableABIType(n.TypeArgs().At(0)) == nil {
		return false
	}
	m := c.mutableRecordNames[n.Origin()]
	return m != nil && m.value != nil
}

func (c *Compiler) exactFiniteTestRow(t types.Type) *types.Struct {
	r, ok := t.(*types.Struct)
	if !ok || r.NumFields() < 2 || r.NumFields() > 32 {
		return nil
	}
	count := 0
	for i := range r.NumFields() {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" {
			return nil
		}
		if c.finiteValueRowField(f.Type()) {
			count++
		} else if !genericScalar(f.Type()) {
			return nil
		}
	}
	if count != 1 {
		return nil
	}
	return r
}

func (c *Compiler) finiteTestLiteralRows(p *Package, a *ast.AssignStmt) (*types.Var, *types.Struct) {
	if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, ok := a.Lhs[0].(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, ok := p.Info.Defs[id].(*types.Var)
	if !ok || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() || id.Name == "_" {
		return nil, nil
	}
	lit, ok := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
	if !ok || len(lit.Elts) == 0 || len(lit.Elts) > 1024 {
		return nil, nil
	}
	litType, ok := lit.Type.(*ast.ArrayType)
	if !ok || litType.Len != nil {
		return nil, nil
	}
	if _, ok := litType.Elt.(*ast.StructType); !ok {
		return nil, nil // No aliases or reusable named row declarations.
	}
	s, ok := v.Type().(*types.Slice)
	if !ok || !types.Identical(v.Type(), p.Info.TypeOf(lit)) {
		return nil, nil
	}
	r := c.exactFiniteTestRow(s.Elem())
	if r == nil {
		return nil, nil
	}
	for _, x := range lit.Elts {
		e, ok := ast.Unparen(x).(*ast.CompositeLit)
		if !ok || len(e.Elts) != r.NumFields() || !types.Identical(p.Info.TypeOf(e), r) {
			return nil, nil
		}
		for i, field := range e.Elts {
			if _, keyed := field.(*ast.KeyValueExpr); keyed {
				return nil, nil
			}
			ft := r.Field(i).Type()
			if !c.finiteValueRowField(ft) && p.Info.Types[field].Value != nil {
				continue
			}
			id, ok := ast.Unparen(field).(*ast.Ident)
			if !ok {
				return nil, nil // Existing locals and scalar constants only, no reordered calls.
			}
			local, ok := p.Info.Uses[id].(*types.Var)
			if !ok || local.Pkg() != p.Type || local.Parent() != v.Parent() ||
				local.Pos() >= a.Pos() || !types.Identical(local.Type(), ft) {
				return nil, nil
			}
		}
	}
	return v, r
}

// The range already reads a clone of the stored row on each iteration.
// Prove that the row cannot escape or acquire a shared pointer. Direct
// field writes still update just this copy, by ordinary value assignment.
func finiteTestRangeRow(p *Package, loop *ast.RangeStmt, r *types.Struct) bool {
	id, ok := loop.Value.(*ast.Ident)
	if !ok || id.Name == "_" || loop.Tok != token.DEFINE {
		return false
	}
	row, ok := p.Info.Defs[id].(*types.Var)
	if !ok || !types.Identical(row.Type(), r) {
		return false
	}
	direct := map[*ast.Ident]bool{}
	bad := false
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if bad {
			return false
		}
		switch q := n.(type) {
		case *ast.SelectorExpr:
			host, ok := ast.Unparen(q.X).(*ast.Ident)
			if !ok || p.Info.Uses[host] != row {
				return true
			}
			sel := p.Info.Selections[q]
			if sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 &&
				!sel.Indirect() && types.Identical(sel.Recv(), r) {
				direct[host] = true
			}
		case *ast.UnaryExpr:
			if q.Op != token.AND {
				return true
			}
			ast.Inspect(q.X, func(inner ast.Node) bool {
				if x, ok := inner.(*ast.Ident); ok && p.Info.Uses[x] == row {
					bad = true
				}
				return !bad
			})
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			bad = true // The first lexical row path is synchronous and has no captures.
		case *ast.Ident:
			if p.Info.Uses[q] == row && !direct[q] {
				bad = true
			}
		}
		return !bad
	})
	return !bad && len(direct) != 0
}

func finiteTestSubRun(p *Package, s ast.Stmt, handle *types.Var) (*ast.BlockStmt, *types.Var) {
	es, ok := s.(*ast.ExprStmt)
	if !ok {
		return nil, nil
	}
	call, ok := ast.Unparen(es.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return nil, nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !valueRecordVar(p, sel.X, handle) {
		return nil, nil
	}
	edge := p.Info.Selections[sel]
	// types.Selection.Indirect reports true even for a direct *T
	// method on a *T receiver (go/types issue 8353). Check receiver
	// identity and the single selector step instead.
	if edge == nil || edge.Kind() != types.MethodVal || len(edge.Index()) != 1 {
		return nil, nil
	}
	fn, ok := edge.Obj().(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "testing" || fn.Name() != "Run" ||
		!types.Identical(edge.Recv(), handle.Type()) {
		return nil, nil
	}
	method := fn.Type().(*types.Signature)
	if method.Recv() == nil || !types.Identical(method.Recv().Type(), handle.Type()) {
		return nil, nil
	}
	label := p.Info.Types[call.Args[0]].Value
	lit, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if !ok || label == nil || label.Kind() != constant.String || lit.Body == nil {
		return nil, nil
	}
	sig, ok := p.Info.TypeOf(lit).(*types.Signature)
	if !ok || sig.Params().Len() != 1 || sig.Results().Len() != 0 || sig.Variadic() ||
		!types.Identical(sig.Params().At(0).Type(), handle.Type()) {
		return nil, nil
	}
	return lit.Body, sig.Params().At(0)
}

func (c *Compiler) collectFiniteTestRowBlock(p *Package, root, block *ast.BlockStmt, handle *types.Var) {
	for i, s := range block.List {
		if child, t := finiteTestSubRun(p, s, handle); child != nil {
			c.collectFiniteTestRowBlock(p, root, child, t)
			continue
		}
		a, ok := s.(*ast.AssignStmt)
		if !ok {
			continue
		}
		v, r := c.finiteTestLiteralRows(p, a)
		if v == nil {
			continue
		}
		var allowed *ast.Ident
		for _, stmt := range block.List[i+1:] {
			loop, ok := stmt.(*ast.RangeStmt)
			if !ok || !valueRecordVar(p, loop.X, v) {
				continue
			}
			if allowed != nil || !finiteTestRangeRow(p, loop, r) {
				allowed = nil
				break
			}
			allowed, _ = ast.Unparen(loop.X).(*ast.Ident)
		}
		if allowed == nil {
			continue
		}
		owner := true
		ast.Inspect(root, func(n ast.Node) bool {
			if x, ok := n.(*ast.Ident); ok && p.Info.Uses[x] == v && x != allowed {
				owner = false
			}
			return owner
		})
		if owner {
			if c.finiteValueTestRows == nil {
				c.finiteValueTestRows = map[*types.Struct]bool{}
			}
			c.finiteValueTestRows[r] = true
		}
	}
}

func (c *Compiler) collectFiniteValueTestRows() {
	if c.pkgs["testing"] != nil {
		return // Only the configured stock testing.T harness.
	}
	any := false
	for _, plan := range c.mutableRecordNames {
		any = any || plan.value != nil
	}
	if !any {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || !strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Recv != nil || fd.Body == nil || !looksLikeGoTest(fd.Name.Name, "Test") || !testingParam(p, fd, "T") {
					continue
				}
				fn := p.Info.Defs[fd.Name].(*types.Func)
				c.collectFiniteTestRowBlock(p, fd.Body, fd.Body, fn.Type().(*types.Signature).Params().At(0))
			}
		}
	}
}
