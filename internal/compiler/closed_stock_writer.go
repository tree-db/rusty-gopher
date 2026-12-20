package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A closed test may retain a single statically owned writer stream.
// This plan proves dispatch and reachability; normal I/O emission still
// constructs, aliases, invokes, and closes the original handles.
type closedStockWriterPlan struct {
	calls           map[*ast.CallExpr]*types.Func
	constructor     *types.Func
	newCall         *ast.CallExpr
	allocation      *ast.UnaryExpr
	literal         *ast.CompositeLit
	record, pointer types.Type
	field           *types.Var
	allowedReceiver map[*ast.Ident]bool
	allowedField    map[*ast.SelectorExpr]bool
}

func stockWriterNamed(t types.Type, pkg, name string, pointer bool) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if pointer {
		p, ok := t.(*types.Pointer)
		if !ok {
			return false
		}
		t = types.Unalias(p.Elem())
	}
	n, ok := t.(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == pkg && n.Obj().Name() == name
}

func stockWriterUse(p *Package, x ast.Expr) (*ast.Ident, *types.Var) {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	return id, v
}

func stockWriterCall(p *Package, c *ast.CallExpr) (*ast.SelectorExpr, *types.Selection, *types.Func) {
	s, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || c.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
		return nil, nil, nil
	}
	f, ok := m.Obj().(*types.Func)
	if !ok || f.Pkg() == nil {
		return nil, nil, nil
	}
	return s, m, f
}

func planClosedStockWriter(p *Package, root *ast.FuncDecl, decls map[types.Object]ast.Decl) *closedStockWriterPlan {
	if root == nil || root.Body == nil {
		return nil
	}
	defs := map[*types.Var]ast.Expr{}
	ast.Inspect(root.Body, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		if id, ok := a.Lhs[0].(*ast.Ident); ok {
			if v, ok := p.Info.Defs[id].(*types.Var); ok {
				defs[v] = a.Rhs[0]
			}
		}
		return true
	})
	var closer *types.Var
	for v := range defs {
		if stockWriterNamed(v.Type(), "io", "WriteCloser", false) {
			if closer != nil {
				return nil
			}
			closer = v
		}
	}
	if closer == nil {
		return nil
	}
	start, ok := ast.Unparen(defs[closer]).(*ast.CallExpr)
	if !ok || start.Ellipsis.IsValid() {
		return nil
	}
	id, ok := ast.Unparen(start.Fun).(*ast.Ident)
	if !ok {
		return nil
	}
	fn, ok := p.Info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		len(start.Args) != sig.Params().Len() || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), closer.Type()) {
		return nil
	}
	var formal, builder *types.Var
	var builderArg *ast.Ident
	for i, a := range start.Args {
		f := sig.Params().At(i)
		if !stockWriterNamed(f.Type(), "io", "Writer", false) {
			continue
		}
		u, v := stockWriterUse(p, a)
		if formal != nil || v == nil || !stockWriterNamed(v.Type(), "strings", "Builder", true) {
			return nil
		}
		formal, builder, builderArg = f, v, u
	}
	if formal == nil || defs[builder] == nil {
		return nil
	}
	b, ok := ast.Unparen(defs[builder]).(*ast.UnaryExpr)
	if !ok || b.Op != token.AND {
		return nil
	}
	bl, ok := ast.Unparen(b.X).(*ast.CompositeLit)
	if !ok || len(bl.Elts) != 0 || !stockWriterNamed(p.Info.TypeOf(bl), "strings", "Builder", false) {
		return nil
	}
	d, ok := decls[fn].(*ast.FuncDecl)
	if !ok || d.Body == nil || len(d.Body.List) != 1 {
		return nil
	}
	ret, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	alloc, ok := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if !ok || alloc.Op != token.AND {
		return nil
	}
	lit, ok := ast.Unparen(alloc.X).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	rec, ok := types.Unalias(p.Info.TypeOf(lit)).(*types.Named)
	if !ok || rec.Obj().Pkg() != p.Type {
		return nil
	}
	st, ok := rec.Underlying().(*types.Struct)
	ptr := types.NewPointer(rec)
	if !ok || !types.Identical(p.Info.TypeOf(alloc), ptr) {
		return nil
	}
	var field *types.Var
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if stockWriterNamed(f.Type(), "io", "Writer", false) {
			if field != nil {
				return nil
			}
			field = f
		}
	}
	if field == nil {
		return nil
	}
	initialized := false
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		k, ok := kv.Key.(*ast.Ident)
		if !ok {
			return nil
		}
		if p.Info.Uses[k] != field {
			continue
		}
		_, v := stockWriterUse(p, kv.Value)
		if initialized || v != formal {
			return nil
		}
		initialized = true
	}
	if !initialized {
		return nil
	}
	q := &closedStockWriterPlan{
		calls: map[*ast.CallExpr]*types.Func{}, constructor: fn, newCall: start,
		allocation: alloc, literal: lit, record: rec, pointer: ptr, field: field,
		allowedReceiver: map[*ast.Ident]bool{}, allowedField: map[*ast.SelectorExpr]bool{},
	}
	if !q.proveUses(p, root, decls, builder, closer, builderArg) {
		return nil
	}
	return q
}

func (q *closedStockWriterPlan) proveUses(p *Package, root *ast.FuncDecl, decls map[types.Object]ast.Decl, builder, closer *types.Var, builderArg *ast.Ident) bool {
	seen := map[*ast.Ident]bool{builderArg: true}
	methods := map[string]*types.Func{}
	ast.Inspect(root.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		s, m, f := stockWriterCall(p, call)
		if m == nil {
			return true
		}
		id, v := stockWriterUse(p, s.X)
		if v == builder && f.Pkg().Path() == "strings" && f.Name() == "String" &&
			stockWriterNamed(m.Recv(), "strings", "Builder", true) {
			seen[id], q.calls[call] = true, nil
		}
		if v != closer || f.Pkg().Path() != "io" ||
			(f.Name() != "Write" && f.Name() != "Close") ||
			!stockWriterNamed(m.Recv(), "io", "WriteCloser", false) {
			return true
		}
		exact := types.NewMethodSet(q.pointer).Lookup(p.Type, f.Name())
		if exact == nil || len(exact.Index()) != 1 {
			return true
		}
		real, ok := exact.Obj().(*types.Func)
		if !ok || real.Pkg() != p.Type || decls[real] == nil {
			return true
		}
		rs := real.Type().(*types.Signature)
		if rs.Recv() == nil || !types.Identical(rs.Recv().Type(), q.pointer) ||
			!types.Identical(rs, f.Type()) {
			return true
		}
		seen[id], q.calls[call], methods[f.Name()] = true, real, real
		return true
	})
	if len(methods) != 2 {
		return false
	}
	safe := true
	ast.Inspect(root.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v := p.Info.Uses[id]; (v == builder || v == closer) && !seen[id] {
				safe = false
			}
		}
		return safe
	})
	if !safe {
		return false
	}
	writes := 0
	for _, fn := range methods {
		d, ok := decls[fn].(*ast.FuncDecl)
		if !ok || d.Body == nil {
			return false
		}
		rec := fn.Type().(*types.Signature).Recv()
		ast.Inspect(d.Body, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if id, v := stockWriterUse(p, s.X); v == rec {
					q.allowedReceiver[id] = true
				}
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			s, m, f := stockWriterCall(p, call)
			if m == nil || f.Pkg().Path() != "io" || f.Name() != "Write" ||
				!stockWriterNamed(m.Recv(), "io", "Writer", false) {
				return true
			}
			w, ok := ast.Unparen(s.X).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			sel := p.Info.Selections[w]
			_, v := stockWriterUse(p, w.X)
			if v == rec && sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 && sel.Obj() == q.field {
				q.allowedField[w], q.calls[call] = true, nil
				writes++
			}
			return true
		})
	}
	return writes > 0
}

func (q *closedStockWriterPlan) allowsNode(p *Package, n ast.Node) bool {
	if q == nil {
		return true
	}
	if c, ok := n.(*ast.CallExpr); ok {
		if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok && p.Info.Uses[id] == q.constructor && c != q.newCall {
			return false
		}
	}
	if s, ok := n.(*ast.SelectorExpr); ok {
		if m := p.Info.Selections[s]; m != nil && m.Kind() == types.FieldVal && m.Obj() == q.field && !q.allowedField[s] {
			return false
		}
	}
	x, ok := n.(ast.Expr)
	if !ok {
		return true
	}
	tv, ok := p.Info.Types[x]
	if !ok || !tv.IsValue() || tv.Type == nil {
		return true
	}
	t := types.Unalias(tv.Type)
	if types.Identical(t, q.record) {
		return ast.Unparen(x) == q.literal
	}
	if !types.Identical(t, q.pointer) {
		return true
	}
	if ast.Unparen(x) == q.allocation {
		return true
	}
	id, _ := stockWriterUse(p, x)
	return q.allowedReceiver[id]
}
