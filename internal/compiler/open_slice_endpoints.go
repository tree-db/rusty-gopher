package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const openSliceEndpointFeature = "open generic slice endpoint"

type openSliceEndpoint struct {
	elem, slice    int
	last, fallback bool
}

func sliceEndpointDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) *openSliceEndpoint {
	if p.Name == "main" || !f.Name.IsExported() || f.Body == nil || sig.Recv() != nil ||
		sig.Variadic() || sig.TypeParams().Len() != 2 || sig.Params().Len() < 1 || sig.Params().Len() > 2 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil
	}
	collection := sig.Params().At(0)
	st, ok := collection.Type().(*types.TypeParam)
	if !ok || collection.Name() == "_" || collection.Name() == "" {
		return nil
	}
	et, ok := sig.Results().At(0).Type().(*types.TypeParam)
	if !ok || et == st || !types.Identical(et.Constraint(), types.Universe.Lookup("any").Type()) {
		return nil
	}
	iface, ok := st.Constraint().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() != 0 || iface.NumEmbeddeds() != 1 {
		return nil
	}
	union, ok := iface.EmbeddedType(0).(*types.Union)
	if !ok || union.Len() != 1 || !union.Term(0).Tilde() {
		return nil
	}
	s, ok := union.Term(0).Type().(*types.Slice)
	if !ok || !types.Identical(s.Elem(), et) {
		return nil
	}
	length := func(x ast.Expr) bool {
		call, ok := ast.Unparen(x).(*ast.CallExpr)
		return ok && !call.Ellipsis.IsValid() && len(call.Args) == 1 &&
			sameSliceIndexObject(p, call.Fun, types.Universe.Lookup("len")) &&
			sameSliceIndexObject(p, call.Args[0], collection)
	}
	q := &openSliceEndpoint{elem: et.Index(), slice: st.Index()}
	body := f.Body.List
	if sig.Params().Len() == 2 {
		fallback := sig.Params().At(1)
		if len(body) != 2 || fallback.Type() != et || fallback.Name() == "_" {
			return nil
		}
		check, ok := body[0].(*ast.IfStmt)
		if !ok || check.Init != nil || check.Else != nil {
			return nil
		}
		cmp := liveSliceBinary(check.Cond, token.EQL)
		if cmp == nil || !length(cmp.X) || !liveSliceIntConstant(p, cmp.Y, 0) ||
			!sameSliceIndexObject(p, pushOneReturn(check.Body), fallback) {
			return nil
		}
		q.fallback = true
		body = body[1:]
	}
	if len(body) != 1 {
		return nil
	}
	r, ok := body[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return nil
	}
	at, ok := ast.Unparen(r.Results[0]).(*ast.IndexExpr)
	if !ok || !sameSliceIndexObject(p, at.X, collection) || p.Info.TypeOf(at) != et {
		return nil
	}
	if liveSliceIntConstant(p, at.Index, 0) {
		return q
	}
	index := liveSliceBinary(at.Index, token.SUB)
	if index == nil || !length(index.X) || !liveSliceIntConstant(p, index.Y, 1) {
		return nil
	}
	q.last = true
	return q
}

func (c *Compiler) bindSliceEndpoint(p *Package, call *ast.CallExpr, id *ast.Ident, d *genericDecl, ins types.Instance) {
	sig, ok := ins.Type.(*types.Signature)
	if !ok || ins.TypeArgs.Len() != 2 || sig.Params().Len() != len(call.Args) || len(call.Args) == 0 ||
		call.Ellipsis.IsValid() {
		c.bad(id.Pos(), "unsupported", openSliceEndpointFeature+" requires direct operands")
	}
	q := d.sliceEndpoint
	elem, seq := types.Unalias(ins.TypeArgs.At(q.elem)), types.Unalias(ins.TypeArgs.At(q.slice))
	e := Emitter{c: c, p: p}
	x := call.Args[0]
	if !genericScalar(elem) || !openLiveSliceABI(e, seq, elem) ||
		!types.Identical(sig.Params().At(0).Type(), seq) ||
		(!e.nilLiteral(x) && !openLiveSliceABI(e, p.Info.TypeOf(x), elem)) {
		c.bad(id.Pos(), "unsupported", openSliceEndpointFeature+" requires an admitted header with builtin scalar elements")
	}
	if q.fallback && p.Info.Types[call.Args[1]].Value == nil {
		c.bad(call.Args[1].Pos(), "unsupported", openSliceEndpointFeature+" requires a constant scalar fallback")
	}
	c.genericCalls[call] = &genericSpec{Package: d.pkg.ImportPath, Symbol: name(d.node.Name.Name),
		signature: sig, sliceEndpoint: true, openType: elem}
}

func sliceEndpointRust(f *ast.FuncDecl, q *openSliceEndpoint) string {
	index := "0"
	if q.last {
		index = "(s.len() - 1) as usize"
	}
	head := "pub fn " + name(f.Name.Name) + "<T: Clone + Default>(s: crate::go_slice::Slice<T>"
	if q.fallback {
		return head + ", fallback: T) -> T { if s.len() == 0 { fallback } else { s.get(" + index + ") } }\n"
	}
	return head + ") -> T { s.get(" + index + ") }\n"
}

func (e Emitter) emitSliceEndpoint(call *ast.CallExpr, s *genericSpec) string {
	args := make([]string, len(call.Args))
	for i, x := range call.Args {
		args[i] = e.eval(x, types.Unalias(s.signature.Params().At(i).Type()))
	}
	return fmt.Sprintf("crate::%s::%s::<%s>(%s)", packageName(s.Package), s.Symbol, e.valueType(s.openType, call), strings.Join(args, ", "))
}
