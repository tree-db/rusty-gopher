package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const openLiveSliceFeature = "open generic live slice reversal"

type openLiveSliceGeneric struct {
	elementIndex int
	sliceIndex   int
}

// Admit one genuinely open ABI, S ~[]T with an unconstrained T. Use the
// checked dependent constraint and exact objects, not source spellings; S
// may come before or after T. Both named and unnamed slice headers have the
// same selected Rust backing representation.
func openLiveSliceHeader(sig *types.Signature) (*types.TypeParam, *types.TypeParam, *types.Var) {
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 2 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return nil, nil, nil
	}
	v := sig.Params().At(0)
	seq, ok := v.Type().(*types.TypeParam)
	if !ok || v.Name() == "_" || v.Name() == "" {
		return nil, nil, nil
	}
	term, ok := seq.Constraint().Underlying().(*types.Interface)
	if !ok || term.NumMethods() != 0 || term.NumEmbeddeds() != 1 {
		return nil, nil, nil
	}
	union, ok := term.EmbeddedType(0).(*types.Union)
	if !ok || union.Len() != 1 || !union.Term(0).Tilde() {
		return nil, nil, nil
	}
	slice, ok := union.Term(0).Type().(*types.Slice)
	if !ok {
		return nil, nil, nil
	}
	elem, ok := slice.Elem().(*types.TypeParam)
	if !ok || elem == seq || (elem != sig.TypeParams().At(0) && elem != sig.TypeParams().At(1)) ||
		!types.Identical(elem.Constraint(), types.Universe.Lookup("any").Type()) {
		return nil, nil, nil
	}
	return elem, seq, v
}

func liveSliceIntDefinition(p *Package, raw ast.Stmt) (*types.Var, ast.Expr) {
	a, ok := raw.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, ok := a.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil, nil
	}
	v, ok := p.Info.Defs[id].(*types.Var)
	if !ok || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return nil, nil
	}
	return v, a.Rhs[0]
}

func liveSliceIntConstant(p *Package, x ast.Expr, want int64) bool {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	n, exact := constant.Int64Val(v)
	return exact && n == want
}

func liveSliceBinary(x ast.Expr, op token.Token) *ast.BinaryExpr {
	b, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if b == nil || b.Op != op {
		return nil
	}
	return b
}

// Recognize the entire effect: len, half, two proven in-range indexes, and
// a simultaneous mirror swap. No extra statement, callback, rebind, header
// escape, or shadowed len is certified. Since len <= MaxInt, the original
// arithmetic cannot wrap in an iteration which reaches the swap. Nothing
// reads length/capacity after changing backing elements.
func openLiveSliceDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) *openLiveSliceGeneric {
	elemt, seqt, seq := openLiveSliceHeader(sig)
	if seq == nil || p.Name == "main" || !f.Name.IsExported() || f.Body == nil || len(f.Body.List) != 3 {
		return nil
	}
	length, expr := liveSliceIntDefinition(p, f.Body.List[0])
	if length == nil {
		return nil
	}
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		!sameSliceIndexObject(p, call.Fun, types.Universe.Lookup("len")) ||
		!sameSliceIndexObject(p, call.Args[0], seq) {
		return nil
	}
	half, expr := liveSliceIntDefinition(p, f.Body.List[1])
	if half == nil {
		return nil
	}
	div := liveSliceBinary(expr, token.QUO)
	if div == nil || !sameSliceIndexObject(p, div.X, length) || !liveSliceIntConstant(p, div.Y, 2) {
		return nil
	}
	loop, ok := f.Body.List[2].(*ast.ForStmt)
	if !ok || loop.Cond == nil || len(loop.Body.List) != 2 {
		return nil
	}
	left, expr := liveSliceIntDefinition(p, loop.Init)
	if left == nil || !liveSliceIntConstant(p, expr, 0) {
		return nil
	}
	cmp := liveSliceBinary(loop.Cond, token.LSS)
	if cmp == nil || !sameSliceIndexObject(p, cmp.X, left) || !sameSliceIndexObject(p, cmp.Y, half) {
		return nil
	}
	switch post := loop.Post.(type) {
	case *ast.IncDecStmt:
		if post.Tok != token.INC || !sameSliceIndexObject(p, post.X, left) {
			return nil
		}
	case *ast.AssignStmt:
		if post.Tok != token.ASSIGN || len(post.Lhs) != 1 || len(post.Rhs) != 1 ||
			!sameSliceIndexObject(p, post.Lhs[0], left) {
			return nil
		}
		incr := liveSliceBinary(post.Rhs[0], token.ADD)
		if incr == nil || !sameSliceIndexObject(p, incr.X, left) || !liveSliceIntConstant(p, incr.Y, 1) {
			return nil
		}
	default:
		return nil
	}
	right, expr := liveSliceIntDefinition(p, loop.Body.List[0])
	if right == nil {
		return nil
	}
	diff := liveSliceBinary(expr, token.SUB)
	if diff == nil || !sameSliceIndexObject(p, diff.Y, left) {
		return nil
	}
	last := liveSliceBinary(diff.X, token.SUB)
	if last == nil || !sameSliceIndexObject(p, last.X, length) || !liveSliceIntConstant(p, last.Y, 1) {
		return nil
	}
	swap, ok := loop.Body.List[1].(*ast.AssignStmt)
	if !ok || swap.Tok != token.ASSIGN || len(swap.Lhs) != 2 || len(swap.Rhs) != 2 {
		return nil
	}
	at := func(x ast.Expr, index *types.Var) bool {
		row, ok := ast.Unparen(x).(*ast.IndexExpr)
		return ok && p.Info.TypeOf(row) == elemt && sameSliceIndexObject(p, row.X, seq) &&
			sameSliceIndexObject(p, row.Index, index)
	}
	if !at(swap.Lhs[0], left) || !at(swap.Lhs[1], right) || !at(swap.Rhs[0], right) || !at(swap.Rhs[1], left) {
		return nil
	}
	return &openLiveSliceGeneric{elementIndex: elemt.Index(), sliceIndex: seqt.Index()}
}

func openLiveSliceABI(e Emitter, t types.Type, element types.Type) bool {
	t = types.Unalias(t)
	if t == nil {
		return false
	}
	if _, named := t.(*types.Named); named && e.nominalSlice(t) == nil {
		return false
	}
	q, ok := t.Underlying().(*types.Slice)
	return ok && types.Identical(q.Elem(), element)
}

func (c *Compiler) bindOpenLiveSlice(p *Package, n *ast.CallExpr, id *ast.Ident, d *genericDecl, ins types.Instance) {
	s, ok := ins.Type.(*types.Signature)
	if !ok || ins.TypeArgs.Len() != 2 || s.Params().Len() != 1 || s.Results().Len() != 0 ||
		len(n.Args) != 1 || n.Ellipsis.IsValid() {
		c.bad(id.Pos(), "unsupported", openLiveSliceFeature+" requires one direct slice operand")
	}
	q := d.liveSlice
	elem, seq := types.Unalias(ins.TypeArgs.At(q.elementIndex)), ins.TypeArgs.At(q.sliceIndex)
	e := Emitter{c: c, p: p}
	x := n.Args[0]
	if !genericScalar(elem) || !openLiveSliceABI(e, seq, elem) || !types.Identical(s.Params().At(0).Type(), seq) ||
		(!e.nilLiteral(x) && !openLiveSliceABI(e, p.Info.TypeOf(x), elem)) {
		c.bad(id.Pos(), "unsupported", openLiveSliceFeature+" requires an admitted slice header with builtin scalar elements")
	}
	c.genericCalls[n] = &genericSpec{Package: d.pkg.ImportPath, Symbol: name(d.node.Name.Name), signature: s, liveSlice: true, openType: elem}
}

func (e Emitter) emitOpenLiveSliceCall(n *ast.CallExpr, s *genericSpec) string {
	return "crate::" + packageName(s.Package) + "::" + s.Symbol + "::<" + e.valueType(s.openType, n) + ">(" +
		e.eval(n.Args[0], types.Unalias(s.signature.Params().At(0).Type())) + ")"
}

// Take a copied Go header, not an owned Vec. The internal swap operates on
// self.off + visible indexes in the same Rc<RefCell<_>>. It does not clone
// or run user code, and a nil or empty input never borrows backing storage.
func openLiveSliceRust(f *ast.FuncDecl) string {
	return fmt.Sprintf(`pub fn %s<T: Clone + Default>(collection: crate::go_slice::Slice<T>) {
let length = collection.len();
for left in 0i64..length / 2 {
    collection.sort_swap(left as usize, (length - 1 - left) as usize);
}
}
`, name(f.Name.Name))
}
