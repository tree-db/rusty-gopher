package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

const scalarPointerHelperFeature = "generic scalar pointer helpers"

type scalarPointerHelper uint8

const (
	scalarPointerZero scalarPointerHelper = iota + 1
	scalarPointerFallback
	scalarPointerDuplicate
)

func pointerHelperReturn(s ast.Stmt) ast.Expr {
	ret, ok := s.(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	return ast.Unparen(ret.Results[0])
}

func pointerHelperObject(p *Package, x ast.Expr, want types.Object) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && want != nil && p.Info.Uses[id] == want
}

func pointerHelperType(t, elem types.Type) bool {
	pt, ok := types.Unalias(t).(*types.Pointer)
	return ok && types.Identical(pt.Elem(), elem)
}

func pointerHelperDeref(p *Package, x ast.Expr, owner *types.Var) bool {
	deref, ok := ast.Unparen(x).(*ast.StarExpr)
	return ok && pointerHelperObject(p, deref.X, owner)
}

// A nil-to-zero wrapper may call a real local generic function, but only
// when its entire typed body is one fresh uninitialized T returned by value.
func pointerHelperZeroCall(p *Package, x ast.Expr, elem *types.TypeParam) bool {
	call, ok := x.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	id := genericCallee(call.Fun)
	fn, _ := p.Info.Uses[id].(*types.Func)
	instance, instantiated := p.Info.Instances[id]
	if fn == nil || fn.Exported() || fn.Pkg() != p.Type || !instantiated ||
		instance.TypeArgs.Len() != 1 || !types.Identical(instance.TypeArgs.At(0), elem) {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 1 ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	tp := sig.TypeParams().At(0)
	if sig.Results().At(0).Type() != tp || sig.Results().At(0).Name() != "" ||
		!types.Identical(tp.Constraint(), types.Universe.Lookup("any").Type()) {
		return false
	}
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok || p.Info.Defs[f.Name] != fn {
				continue
			}
			if f.Body == nil || len(f.Body.List) != 2 {
				return false
			}
			d, ok := f.Body.List[0].(*ast.DeclStmt)
			if !ok {
				return false
			}
			group, ok := d.Decl.(*ast.GenDecl)
			if !ok || group.Tok != token.VAR || len(group.Specs) != 1 {
				return false
			}
			v, ok := group.Specs[0].(*ast.ValueSpec)
			if !ok || len(v.Names) != 1 || len(v.Values) != 0 || v.Type == nil ||
				p.Info.TypeOf(v.Type) != tp {
				return false
			}
			zero, _ := p.Info.Defs[v.Names[0]].(*types.Var)
			return pointerHelperObject(p, pointerHelperReturn(f.Body.List[1]), zero)
		}
	}
	return false
}

// A zero variable can be declared in the nil branch and returned directly.
// Reuse the same zero-value lowering as an already admitted zero helper.
func pointerHelperZeroLocal(p *Package, body []ast.Stmt, elem *types.TypeParam) bool {
	if len(body) != 2 {
		return false
	}
	stmt, _ := body[0].(*ast.DeclStmt)
	if stmt == nil {
		return false
	}
	decl, _ := stmt.Decl.(*ast.GenDecl)
	if decl == nil || decl.Tok != token.VAR || len(decl.Specs) != 1 {
		return false
	}
	spec, _ := decl.Specs[0].(*ast.ValueSpec)
	if spec == nil || len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil ||
		!types.Identical(p.Info.TypeOf(spec.Type), elem) {
		return false
	}
	local, _ := p.Info.Defs[spec.Names[0]].(*types.Var)
	return local != nil && local.Name() != "_" && local.Type() == elem &&
		pointerHelperObject(p, pointerHelperReturn(body[1]), local)
}

// Match complete typed bodies, regardless of function or variable spelling.
// Only nil/borrowed scalar reads, eager scalar fallback, and independently
// owned copies are admitted, never interior addresses or mutable borrows.
func scalarPointerHelperDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) scalarPointerHelper {
	if !f.Name.IsExported() || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 1 ||
		sig.Params().Len() < 1 || sig.Params().Len() > 2 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || len(f.Body.List) < 2 || len(f.Body.List) > 3 {
		return 0
	}
	tp := sig.TypeParams().At(0)
	owner := sig.Params().At(0)
	if owner.Name() == "_" || !pointerHelperType(owner.Type(), tp) ||
		!types.Identical(tp.Constraint(), types.Universe.Lookup("any").Type()) {
		return 0
	}
	check, ok := f.Body.List[0].(*ast.IfStmt)
	if !ok || check.Init != nil || check.Else != nil || len(check.Body.List) < 1 || len(check.Body.List) > 2 {
		return 0
	}
	isNil := types.Universe.Lookup("nil")
	cond, ok := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.EQL ||
		!(pointerHelperObject(p, cond.X, owner) && pointerHelperObject(p, cond.Y, isNil) ||
			pointerHelperObject(p, cond.Y, owner) && pointerHelperObject(p, cond.X, isNil)) {
		return 0
	}
	var fallback ast.Expr
	if len(check.Body.List) == 1 {
		fallback = pointerHelperReturn(check.Body.List[0])
	}
	result := sig.Results().At(0).Type()
	if result == tp && len(f.Body.List) == 2 &&
		pointerHelperDeref(p, pointerHelperReturn(f.Body.List[1]), owner) {
		if sig.Params().Len() == 1 &&
			((fallback != nil && pointerHelperZeroCall(p, fallback, tp)) ||
				pointerHelperZeroLocal(p, check.Body.List, tp)) {
			return scalarPointerZero
		}
		if sig.Params().Len() == 2 && fallback != nil {
			value := sig.Params().At(1)
			if value.Type() == tp && value.Name() != "_" && pointerHelperObject(p, fallback, value) {
				return scalarPointerFallback
			}
		}
	}
	if sig.Params().Len() != 1 || !pointerHelperType(result, tp) || len(f.Body.List) != 3 ||
		!pointerHelperObject(p, fallback, isNil) {
		return 0
	}
	copy, ok := f.Body.List[1].(*ast.AssignStmt)
	if !ok || copy.Tok != token.DEFINE || len(copy.Lhs) != 1 || len(copy.Rhs) != 1 ||
		!pointerHelperDeref(p, copy.Rhs[0], owner) {
		return 0
	}
	id, ok := copy.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return 0
	}
	local, _ := p.Info.Defs[id].(*types.Var)
	address, ok := pointerHelperReturn(f.Body.List[2]).(*ast.UnaryExpr)
	if ok && address.Op == token.AND && local != nil && local.Type() == tp &&
		pointerHelperObject(p, address.X, local) {
		return scalarPointerDuplicate
	}
	return 0
}

func (c *Compiler) bindScalarPointerHelper(p *Package, call *ast.CallExpr, id *ast.Ident, decl *genericDecl, instance types.Instance) {
	sig, ok := instance.Type.(*types.Signature)
	if !ok || sig.Params().Len() != len(call.Args) || call.Ellipsis.IsValid() ||
		instance.TypeArgs.Len() != 1 || !genericScalar(types.Unalias(instance.TypeArgs.At(0))) ||
		scalarPointerElem(sig.Params().At(0).Type()) == nil {
		c.bad(id.Pos(), "unsupported", scalarPointerHelperFeature+" require exact builtin scalar pointees")
	}
	// Stage the fallback eagerly. Beyond a constant, only two direct
	// non-indirect fields on the same read-only test row are admitted.
	if decl.scalarPointer == scalarPointerFallback && p.Info.Types[call.Args[1]].Value == nil &&
		!c.stableScalarPointerTestFallback(p, call) {
		c.bad(call.Args[1].Pos(), "unsupported", scalarPointerHelperFeature+" require a constant or checked same-row scalar fallback")
	}
	c.genericCalls[call] = &genericSpec{
		Package: decl.pkg.ImportPath, Symbol: name(decl.node.Name.Name),
		openType: types.Unalias(instance.TypeArgs.At(0)), scalarPointer: true, signature: sig,
	}
}

func scalarPointerHelperRust(f *ast.FuncDecl, op scalarPointerHelper) string {
	fn := name(f.Name.Name)
	const ptr = "crate::go_ptr::Ptr<T>"
	const bound = "crate::go_ptr::ScalarAddressValue + Clone"
	switch op {
	case scalarPointerZero:
		return fmt.Sprintf("pub fn %s<T: %s + Default>(p: %s) -> T { if p.is_nil() { T::default() } else { p.with(Clone::clone) } }\n", fn, bound, ptr)
	case scalarPointerFallback:
		return fmt.Sprintf("pub fn %s<T: %s>(p: %s, fallback: T) -> T { if p.is_nil() { fallback } else { p.with(Clone::clone) } }\n", fn, bound, ptr)
	case scalarPointerDuplicate:
		return fmt.Sprintf("pub fn %s<T: %s>(p: %s) -> %s { if p.is_nil() { crate::go_ptr::Ptr::default() } else { let value = p.with(Clone::clone); crate::go_ptr::Ptr::new(value) } }\n", fn, bound, ptr, ptr)
	}
	panic("unproved scalar pointer helper")
}
