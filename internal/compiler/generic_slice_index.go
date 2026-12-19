package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const closedSliceIndexFeature = "closed generic slice index"

// A package main is not importable. Accept only a total, first-order
// first-match loop and concrete instances known in that closed command.
// This is a typed shape, not an identifier or package name from a lesson.
func closedSliceIndexDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) bool {
	if p.Name != "main" || sig.Variadic() || sig.TypeParams().Len() != 2 ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || sig.Results().At(0).Type() != types.Typ[types.Int] ||
		f.Body == nil || len(f.Body.List) != 2 || len(f.Type.TypeParams.List) != 2 {
		return false
	}
	s, e := sig.TypeParams().At(0), sig.TypeParams().At(1)
	seq, key := sig.Params().At(0), sig.Params().At(1)
	if seq.Type() != s || key.Type() != e {
		return false
	}
	// Do not infer broader interfaces or constraints via a spelling
	// alias. Require the exact bindings and the dependent ~[]E term.
	sf, ef := f.Type.TypeParams.List[0], f.Type.TypeParams.List[1]
	if len(sf.Names) != 1 || len(ef.Names) != 1 ||
		p.Info.Defs[sf.Names[0]] != s.Obj() || p.Info.Defs[ef.Names[0]] != e.Obj() {
		return false
	}
	comp := types.Universe.Lookup("comparable")
	if !sameSliceIndexObject(p, ef.Type, comp) || !types.Identical(e.Constraint(), comp.Type()) {
		return false
	}
	tilde, ok := ast.Unparen(sf.Type).(*ast.UnaryExpr)
	if !ok || tilde.Op != token.TILDE {
		return false
	}
	raw, ok := ast.Unparen(tilde.X).(*ast.ArrayType)
	if !ok || raw.Len != nil || !sameSliceIndexObject(p, raw.Elt, e.Obj()) {
		return false
	}
	st, ok := s.Constraint().Underlying().(*types.Interface)
	if !ok || st.NumMethods() != 0 || st.NumEmbeddeds() != 1 {
		return false
	}
	u, ok := st.EmbeddedType(0).(*types.Union)
	if !ok || u.Len() != 1 || !u.Term(0).Tilde() {
		return false
	}
	sl, ok := u.Term(0).Type().(*types.Slice)
	if !ok || sl.Elem() != e {
		return false
	}
	loop, ok := f.Body.List[0].(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || loop.Key == nil || loop.Value != nil ||
		!sameSliceIndexObject(p, loop.X, seq) || len(loop.Body.List) != 1 {
		return false
	}
	id, ok := ast.Unparen(loop.Key).(*ast.Ident)
	if !ok || id.Name == "_" {
		return false
	}
	ix, ok := p.Info.Defs[id].(*types.Var)
	if !ok || ix.Type() != types.Typ[types.Int] {
		return false
	}
	test, ok := loop.Body.List[0].(*ast.IfStmt)
	if !ok || test.Init != nil || test.Else != nil || len(test.Body.List) != 1 {
		return false
	}
	cmp, ok := ast.Unparen(test.Cond).(*ast.BinaryExpr)
	if !ok || cmp.Op != token.EQL {
		return false
	}
	matches := func(a, b ast.Expr) bool {
		at, ok := ast.Unparen(a).(*ast.IndexExpr)
		return ok && p.Info.TypeOf(at) == e && sameSliceIndexObject(p, at.X, seq) &&
			sameSliceIndexObject(p, at.Index, ix) && sameSliceIndexObject(p, b, key)
	}
	if !matches(cmp.X, cmp.Y) && !matches(cmp.Y, cmp.X) {
		return false
	}
	match, ok := test.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(match.Results) != 1 || !sameSliceIndexObject(p, match.Results[0], ix) {
		return false
	}
	miss, ok := f.Body.List[1].(*ast.ReturnStmt)
	if !ok || len(miss.Results) != 1 {
		return false
	}
	v := p.Info.Types[miss.Results[0]].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	i, ok := constant.Int64Val(v)
	return ok && i == -1
}

func sameSliceIndexObject(p *Package, x ast.Expr, obj types.Object) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && p.Info.Uses[id] == obj
}

// Both the instantiated ABI and actual operands are constrained. A
// defined slice can be assignable to an unnamed slice; that does not
// make its distinct Rust representation part of this profile.
func closedSliceIndexArgs(p *Package, call *ast.CallExpr, ins types.Instance, sig *types.Signature) []string {
	if ins.TypeArgs.Len() != 2 || sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Type() != types.Typ[types.Int] ||
		len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	seq, ok := ins.TypeArgs.At(0).(*types.Slice)
	key := ins.TypeArgs.At(1)
	if !ok || (key != types.Typ[types.Int] && key != types.Typ[types.String]) || seq.Elem() != key {
		return nil
	}
	formal, ok := sig.Params().At(0).Type().(*types.Slice)
	if !ok || formal.Elem() != key || sig.Params().At(1).Type() != key {
		return nil
	}
	a := p.Info.TypeOf(call.Args[0])
	if a != types.Typ[types.UntypedNil] {
		x, ok := a.(*types.Slice)
		if !ok || x.Elem() != key {
			return nil
		}
	}
	b := p.Info.Types[call.Args[1]]
	if b.Type != key {
		if b.Value == nil || (key == types.Typ[types.Int] &&
			b.Type != types.Typ[types.UntypedInt] && b.Type != types.Typ[types.UntypedRune]) ||
			(key == types.Typ[types.String] && b.Type != types.Typ[types.UntypedString]) {
			return nil
		}
	}
	tag := key.(*types.Basic).Name()
	return []string{"[]" + tag, tag}
}
