package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type lexicalPointerSortOwner struct {
	rec    *types.Named
	fields *types.Struct
	types  map[*ast.Ident]bool
	uses   map[*ast.Ident]bool
}

// Only the complete local []*T ownership path is admitted: declaration,
// fresh literals appended before the in-place sort, a read-only live indexed
// comparator and a read-only range over the same pointers. No pointer value
// leaves the frame or is replaced by a by-value record.
func planClosedLexicalPointerSort(c *Compiler, p *Package, f *ast.FuncDecl) *lexicalOwnedRecordPlan {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || f.Body == nil ||
		f.Type.TypeParams != nil || f.Name.Name == "init" {
		return nil
	}
	parents := parentNodes(f.Body)
	find := func(g *ast.GenDecl) (*types.Named, *types.Struct) {
		if g == nil || g.Tok != token.TYPE || len(g.Specs) != 1 {
			return nil, nil
		}
		spec := g.Specs[0].(*ast.TypeSpec)
		named, shape := lexicalTestRecordHead(p, spec)
		if named == nil || shape == nil || shape.NumFields() == 0 || shape.NumFields() > 8 {
			return nil, nil
		}
		for i := 0; i < shape.NumFields(); i++ {
			x := shape.Field(i)
			if x.Embedded() || x.Name() == "_" || shape.Tag(i) != "" ||
				!types.Identical(x.Type(), types.Typ[types.Int]) && !types.Identical(x.Type(), types.Typ[types.String]) {
				return nil, nil
			}
		}
		return named, shape
	}
	var decl *ast.GenDecl
	q := &lexicalPointerSortOwner{types: map[*ast.Ident]bool{}, uses: map[*ast.Ident]bool{}}
	var src *types.Var
	var typedAt token.Pos
	var call *ast.CallExpr
	var site *indexedSortSliceSite
	var ranges []*ast.RangeStmt
	for _, stmt := range f.Body.List {
		switch n := stmt.(type) {
		case *ast.DeclStmt:
			g, _ := n.Decl.(*ast.GenDecl)
			if named, shape := find(g); named != nil {
				if decl != nil {
					return nil
				}
				q.rec, q.fields, decl = named, shape, g
				continue
			}
			if q.rec == nil || g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
				continue
			}
			spec := g.Specs[0].(*ast.ValueSpec)
			t, _ := spec.Type.(*ast.ArrayType)
			if t == nil || t.Len != nil {
				continue
			}
			ptr, _ := t.Elt.(*ast.StarExpr)
			if ptr == nil {
				continue
			}
			id, _ := ast.Unparen(ptr.X).(*ast.Ident)
			if id == nil || p.Info.Uses[id] != q.rec.Obj() {
				continue
			}
			if src != nil || len(spec.Names) != 1 || len(spec.Values) != 0 {
				return nil
			}
			src, _ = p.Info.Defs[spec.Names[0]].(*types.Var)
			if src == nil || src.Name() == "_" ||
				!types.Identical(src.Type(), types.NewSlice(types.NewPointer(q.rec))) {
				return nil
			}
			typedAt, q.types[id] = spec.Pos(), true
		case *ast.ExprStmt:
			x, _ := ast.Unparen(n.X).(*ast.CallExpr)
			if src == nil || x == nil || len(x.Args) == 0 ||
				lexicalPointerID(p, x.Args[0], src) == nil {
				continue
			}
			if site != nil || !c.exactIndexedSortSlice(p, x) {
				return nil
			}
			site = q.less(p, x, src)
			if site == nil {
				return nil
			}
			call = x
		case *ast.RangeStmt:
			if src != nil && lexicalPointerID(p, n.X, src) != nil {
				if call == nil {
					return nil
				}
				ranges = append(ranges, n)
			}
		}
	}
	if q.rec == nil || src == nil || call == nil || len(ranges) != 1 {
		return nil
	}
	rangeStmt := ranges[0]
	q.uses[lexicalPointerID(p, rangeStmt.X, src)] = true
	if !q.checkRange(p, rangeStmt, parents) {
		return nil
	}

	appends := 0
	for node := range ast.Preorder(f.Body) {
		switch n := node.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.SelectStmt, *ast.SendStmt:
			return nil
		case *ast.BranchStmt:
			if n.Tok == token.GOTO {
				return nil
			}
		case *ast.FuncLit:
			if n != site.less {
				return nil
			}
		case *ast.CallExpr:
			if n == call || n.Ellipsis.IsValid() || len(n.Args) == 0 {
				continue
			}
			host := lexicalPointerID(p, n.Args[0], src)
			fn, _ := ast.Unparen(n.Fun).(*ast.Ident)
			if fn == nil || host == nil {
				continue
			}
			switch p.Info.Uses[fn] {
			case types.Universe.Lookup("len"):
				if len(n.Args) != 1 {
					return nil
				}
				q.uses[host] = true
			case types.Universe.Lookup("append"):
				if n.Pos() <= typedAt || n.Pos() >= call.Pos() || len(n.Args) != 2 ||
					!q.append(p, n, src, host, parents) {
					return nil
				}
				appends++
			}
		}
	}
	if appends == 0 {
		return nil
	}
	for id, obj := range p.Info.Uses {
		if obj == src && !q.uses[id] || obj == q.rec.Obj() && !q.types[id] {
			return nil
		}
	}
	row := &lexicalOwnedRecord{typ: q.rec, name: fmt.Sprintf("_rg_lex_sorted_ptr_%d", decl.Pos())}
	return &lexicalOwnedRecordPlan{
		types: map[*types.Named]*lexicalOwnedRecord{q.rec: row},
		decls: map[*ast.GenDecl][]*lexicalOwnedRecord{decl: {row}},
		ptrType: q.rec, sortCall: call, sortSite: site,
	}
}

func lexicalPointerID(p *Package, x ast.Expr, obj types.Object) *ast.Ident {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id != nil && p.Info.Uses[id] == obj {
		return id
	}
	return nil
}

func (q *lexicalPointerSortOwner) field(p *Package, s *ast.SelectorExpr) bool {
	if s == nil {
		return false
	}
	sel := p.Info.Selections[s]
	return sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 &&
		types.Identical(sel.Recv(), types.NewPointer(q.rec)) &&
		q.fields.Field(sel.Index()[0]) == sel.Obj()
}

func (q *lexicalPointerSortOwner) append(p *Package, n *ast.CallExpr, src *types.Var,
	host *ast.Ident, parents map[ast.Node]ast.Node) bool {
	rhs := fixtureOuter(n, parents)
	a, _ := parents[rhs].(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || a.Rhs[0] != rhs {
		return false
	}
	save := lexicalPointerID(p, a.Lhs[0], src)
	u, _ := ast.Unparen(n.Args[1]).(*ast.UnaryExpr)
	if save == nil || u == nil || u.Op != token.AND || !types.Identical(p.Info.TypeOf(u), types.NewPointer(q.rec)) {
		return false
	}
	lit, _ := ast.Unparen(u.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != q.fields.NumFields() {
		return false
	}
	id := lexicalPointerID(p, lit.Type, q.rec.Obj())
	if id == nil {
		return false
	}
	for _, expr := range lit.Elts {
		if _, keyed := expr.(*ast.KeyValueExpr); keyed {
			return false
		}
	}
	q.types[id], q.uses[host], q.uses[save] = true, true, true
	return true
}

func (q *lexicalPointerSortOwner) less(p *Package, call *ast.CallExpr, data *types.Var) *indexedSortSliceSite {
	if call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return nil
	}
	less, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if less == nil || len(less.Body.List) != 1 {
		return nil
	}
	sig, _ := p.Info.TypeOf(less).(*types.Signature)
	if sig == nil || !exactCallSignatureTypes(sig, []types.Type{types.Typ[types.Int], types.Typ[types.Int]},
		[]types.Type{types.Typ[types.Bool]}) || sig.Results().At(0).Name() != "" {
		return nil
	}
	out := &indexedSortSliceSite{data: data, less: less}
	for i := range out.index {
		out.index[i] = sig.Params().At(i)
		if out.index[i].Name() == "_" || out.index[i].Name() == "" {
			return nil
		}
	}
	ret, _ := less.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	budget := 64
	var check func(ast.Expr) bool
	check = func(x ast.Expr) bool {
		budget--
		if budget < 0 {
			return false
		}
		switch n := ast.Unparen(x).(type) {
		case *ast.BinaryExpr:
			switch n.Op {
			case token.LAND, token.LOR, token.EQL, token.NEQ, token.LSS, token.GTR, token.LEQ, token.GEQ:
				return check(n.X) && check(n.Y)
			}
		case *ast.SelectorExpr:
			if !q.field(p, n) || !out.row(p, n.X) {
				return false
			}
			ix := ast.Unparen(n.X).(*ast.IndexExpr)
			q.uses[lexicalPointerID(p, ix.X, data)] = true
			return true
		}
		return false
	}
	if !check(ret.Results[0]) {
		return nil
	}
	q.uses[lexicalPointerID(p, call.Args[0], data)] = true
	return out
}

func (q *lexicalPointerSortOwner) checkRange(p *Package, loop *ast.RangeStmt, parents map[ast.Node]ast.Node) bool {
	binding, _ := loop.Value.(*ast.Ident)
	if loop.Tok != token.DEFINE || binding == nil || binding.Name == "_" {
		return false
	}
	ptr, _ := p.Info.Defs[binding].(*types.Var)
	if ptr == nil || !types.Identical(ptr.Type(), types.NewPointer(q.rec)) {
		return false
	}
	count := 0
	for id, obj := range p.Info.Uses {
		if obj != ptr {
			continue
		}
		s, _ := parents[fixtureOuter(id, parents)].(*ast.SelectorExpr)
		if !q.field(p, s) || ast.Unparen(s.X) != id {
			return false
		}
		x := fixtureOuter(s, parents)
		switch at := parents[x].(type) {
		case *ast.AssignStmt:
			for _, lhs := range at.Lhs {
				if lhs == x {
					return false
				}
			}
		case *ast.UnaryExpr:
			if at.Op == token.AND {
				return false
			}
		case *ast.IncDecStmt:
			return false
		}
		in := false
		for node := parents[id]; node != nil; node = parents[node] {
			if node == loop.Body {
				in = true
				break
			}
			if _, closure := node.(*ast.FuncLit); closure {
				return false
			}
		}
		if !in {
			return false
		}
		count++
	}
	return count != 0
}
