package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// fixedStableUnique proves the complete typed fresh-output stable scan,
// including the exact target of the labeled continue and allocator bound.
type fixedStableUnique struct {
	capacity int64
}

func proveFixedStableUnique(p *Package, f *ast.FuncDecl) *fixedStableUnique {
	if f == nil {
		return nil
	}
	fn, ok := p.Info.Defs[f.Name].(*types.Func)
	if !ok || f.Body == nil || len(f.Body.List) != 3 {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 1 || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return nil
	}
	t := sig.TypeParams().At(0)
	slice, ok := sig.Params().At(0).Type().(*types.Slice)
	if !ok || !types.Identical(slice.Elem(), t) || !types.Identical(sig.Results().At(0).Type(), slice) ||
		!types.Identical(t.Constraint(), types.Universe.Lookup("comparable").Type()) {
		return nil
	}
	one := func(s ast.Stmt, tok token.Token) *ast.AssignStmt {
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != tok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return nil
		}
		return a
	}
	initial := one(f.Body.List[0], token.DEFINE)
	if initial == nil {
		return nil
	}
	id, ok := initial.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	dst, ok := p.Info.Defs[id].(*types.Var)
	if !ok || !types.Identical(dst.Type(), slice) {
		return nil
	}
	makeCall, ok := ast.Unparen(initial.Rhs[0]).(*ast.CallExpr)
	if !ok || len(makeCall.Args) != 3 || makeCall.Ellipsis.IsValid() ||
		!pointerHelperObject(p, makeCall.Fun, types.Universe.Lookup("make")) ||
		!p.Info.Types[makeCall.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(makeCall.Args[0]), slice) {
		return nil
	}
	number := func(x ast.Expr) (int64, bool) {
		if _, ok := ast.Unparen(x).(*ast.BasicLit); !ok {
			return 0, false
		}
		v := p.Info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return 0, false
		}
		return constant.Int64Val(v)
	}
	len0, ok := number(makeCall.Args[1])
	if !ok || len0 != 0 {
		return nil
	}
	capacity, ok := number(makeCall.Args[2])
	if !ok || capacity < 0 || capacity > 4096 {
		return nil
	}
	label, ok := f.Body.List[1].(*ast.LabeledStmt)
	if !ok {
		return nil
	}
	outer, ok := label.Stmt.(*ast.RangeStmt)
	if !ok || len(outer.Body.List) != 2 || !pointerHelperObject(p, outer.X, sig.Params().At(0)) {
		return nil
	}
	rangeDef := func(r *ast.RangeStmt) *types.Var {
		key, keyOK := r.Key.(*ast.Ident)
		val, valOK := r.Value.(*ast.Ident)
		if r.Tok != token.DEFINE || !keyOK || key.Name != "_" || !valOK || val.Name == "_" {
			return nil
		}
		v, _ := p.Info.Defs[val].(*types.Var)
		return v
	}
	s := rangeDef(outer)
	inner, ok := outer.Body.List[0].(*ast.RangeStmt)
	if s == nil || !ok || len(inner.Body.List) != 1 || !pointerHelperObject(p, inner.X, dst) {
		return nil
	}
	e := rangeDef(inner)
	cond, ok := inner.Body.List[0].(*ast.IfStmt)
	if e == nil || !ok || cond.Init != nil || cond.Else != nil || len(cond.Body.List) != 1 {
		return nil
	}
	eq, ok := ast.Unparen(cond.Cond).(*ast.BinaryExpr)
	if !ok || eq.Op != token.EQL || !pointerHelperObject(p, eq.X, s) || !pointerHelperObject(p, eq.Y, e) {
		return nil
	}
	br, ok := cond.Body.List[0].(*ast.BranchStmt)
	if !ok || br.Tok != token.CONTINUE || br.Label == nil ||
		p.Info.Uses[br.Label] == nil || p.Info.Uses[br.Label] != p.Info.Defs[label.Label] {
		return nil
	}
	update := one(outer.Body.List[1], token.ASSIGN)
	if update == nil || !pointerHelperObject(p, update.Lhs[0], dst) {
		return nil
	}
	push, ok := ast.Unparen(update.Rhs[0]).(*ast.CallExpr)
	if !ok || len(push.Args) != 2 || push.Ellipsis.IsValid() ||
		!pointerHelperObject(p, push.Fun, types.Universe.Lookup("append")) ||
		!pointerHelperObject(p, push.Args[0], dst) || !pointerHelperObject(p, push.Args[1], s) ||
		!pointerHelperObject(p, pointerHelperReturn(f.Body.List[2]), dst) {
		return nil
	}
	return &fixedStableUnique{capacity: capacity}
}

// bound permits inline literals or a local header used at this call only.
// Elements may be computed, but must not set keyed positions. The complete
// enclosing body must be scanned before accepting a named header.
func (p *fixedStableUnique) bound(pkg *Package, f *ast.FuncDecl, arg ast.Expr) bool {
	if !exactIntSlice(pkg.Info.TypeOf(arg)) {
		return false
	}
	arg = ast.Unparen(arg)
	lit, direct := arg.(*ast.CompositeLit)
	if !direct {
		id, ok := arg.(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := pkg.Info.Uses[id].(*types.Var)
		if !ok || v.Pkg() != pkg.Type || v.Parent() == pkg.Type.Scope() {
			return false
		}
		clean, zero := true, false
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if !clean {
				return false
			}
			if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if x, ok := a.Lhs[0].(*ast.Ident); ok && pkg.Info.Defs[x] == v {
					lit, _ = ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
				}
			}
			if z, ok := n.(*ast.ValueSpec); ok && len(z.Values) == 0 {
				for _, d := range z.Names {
					if pkg.Info.Defs[d] == v && z.Type != nil && exactIntSlice(pkg.Info.TypeOf(z.Type)) {
						zero = true
					}
				}
			}
			if x, ok := n.(*ast.Ident); ok && x != id && pkg.Info.Uses[x] == v {
				clean = false
			}
			return clean
		})
		if !clean {
			return false
		}
		if zero {
			return true
		}
	}
	if lit == nil || !exactIntSlice(pkg.Info.TypeOf(lit)) || int64(len(lit.Elts)) > p.capacity {
		return false
	}
	for _, x := range lit.Elts {
		if _, keyed := x.(*ast.KeyValueExpr); keyed {
			return false
		}
	}
	return true
}

// rustBody is usable only after committing the checked bound for every
// concrete call. Full backing is allocated at Go's initial capacity; view
// preserves the backing, zero tail, capacity, and nonnil empty distinction.
func (p *fixedStableUnique) rustBody() string {
	return fmt.Sprintf(`let out = crate::go_slice::Slice::<i64>::make(%[1]d, Some(%[1]d));
let mut used = 0usize;
input.with_values(|values| {
    'input: for &value in values {
        for i in 0..used {
            if out.get(i) == value { continue 'input; }
        }
        out.set(used, value);
        used += 1;
    }
});
out.view(Some(0), Some(used), Some(%[1]d))
`, p.capacity)
}
