package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const closedSliceSumFeature = "closed generic numeric slice sum"

// closedEntrySliceSumDecl proves a scalar, read-only range fold, not an
// externally callable generic ABI. The original emitter retains normal range
// evaluation, sequential assignment and the concrete Go arithmetic operator.
func (c *Compiler) closedEntrySliceSumDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) bool {
	if c.entryFile == nil || c.rustLayout != nil || p.ImportPath != "command-line-arguments" || p.Name != "main" ||
		f.Recv != nil || f.Body == nil || len(f.Body.List) != 3 ||
		sig.Variadic() || sig.TypeParams().Len() != 1 || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		f.Type.TypeParams == nil || len(f.Type.TypeParams.List) != 1 {
		return false
	}
	t := sig.TypeParams().At(0)
	field := f.Type.TypeParams.List[0]
	inline, ok := ast.Unparen(field.Type).(*ast.InterfaceType)
	if !ok || len(field.Names) != 1 || p.Info.Defs[field.Names[0]] != t.Obj() ||
		!types.Identical(p.Info.TypeOf(inline), t.Constraint()) {
		return false
	}
	set, ok := t.Constraint().Underlying().(*types.Interface)
	if !ok || set.NumMethods() != 0 || set.NumEmbeddeds() != 1 {
		return false
	}
	union, ok := set.EmbeddedType(0).(*types.Union)
	if !ok || union.Len() != 2 {
		return false
	}
	wantInt, wantFloat := false, false
	for i := 0; i < union.Len(); i++ {
		term := union.Term(i)
		if term.Tilde() {
			return false
		}
		switch term.Type() {
		case types.Typ[types.Int]:
			wantInt = true
		case types.Typ[types.Float64]:
			wantFloat = true
		default:
			return false
		}
	}
	seq, result := sig.Params().At(0), sig.Results().At(0)
	slice, ok := seq.Type().(*types.Slice)
	if !wantInt || !wantFloat || !ok || slice.Elem() != t || result.Name() != "" || result.Type() != t {
		return false
	}
	decl, ok := f.Body.List[0].(*ast.DeclStmt)
	if !ok {
		return false
	}
	g, ok := decl.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return false
	}
	v, ok := g.Specs[0].(*ast.ValueSpec)
	if !ok || len(v.Names) != 1 || len(v.Values) != 0 || v.Names[0].Name == "_" || p.Info.TypeOf(v.Type) != t {
		return false
	}
	acc, ok := p.Info.Defs[v.Names[0]].(*types.Var)
	if !ok || acc.Type() != t {
		return false
	}
	loop, ok := f.Body.List[1].(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || len(loop.Body.List) != 1 || !sameSliceIndexObject(p, loop.X, seq) {
		return false
	}
	key, kok := loop.Key.(*ast.Ident)
	item, vok := loop.Value.(*ast.Ident)
	if !kok || key.Name != "_" || !vok || item.Name == "_" {
		return false
	}
	elem, ok := p.Info.Defs[item].(*types.Var)
	if !ok || elem.Type() != t {
		return false
	}
	a, ok := loop.Body.List[0].(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		!sameSliceIndexObject(p, a.Lhs[0], acc) {
		return false
	}
	b, ok := ast.Unparen(a.Rhs[0]).(*ast.BinaryExpr)
	if !ok || b.Op != token.ADD || p.Info.TypeOf(b) != t ||
		!sameSliceIndexObject(p, b.X, acc) || !sameSliceIndexObject(p, b.Y, elem) {
		return false
	}
	ret, ok := f.Body.List[2].(*ast.ReturnStmt)
	return ok && len(ret.Results) == 1 && sameSliceIndexObject(p, ret.Results[0], acc)
}

// Reject named slice assignability at the call boundary. The closed command
// uses a plain local operand with the same concrete ABI as the instantiation.
func closedEntrySliceSumCall(p *Package, call *ast.CallExpr, ins types.Instance, sig *types.Signature) bool {
	if ins.TypeArgs.Len() != 1 || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return false
	}
	t := ins.TypeArgs.At(0)
	if t != types.Typ[types.Int] && t != types.Typ[types.Float64] {
		return false
	}
	formal, fok := sig.Params().At(0).Type().(*types.Slice)
	id, iok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !fok || formal.Elem() != t || sig.Results().At(0).Type() != t || !iok {
		return false
	}
	v, vok := p.Info.Uses[id].(*types.Var)
	if !vok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return false
	}
	actual, aok := v.Type().(*types.Slice)
	return aok && actual.Elem() == t
}
