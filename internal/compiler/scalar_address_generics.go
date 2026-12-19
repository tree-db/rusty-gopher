package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Match a complete Go body, not the function name or the return type alone.
// One argument is copied into a fresh, escaping slot on each call. No other
// generic pointer producer (global, aggregate, forwarded pointer, interior
// address, call, receiver, assignment, or conditional path) is implicit.
func scalarAddressGeneric(p *Package, f *ast.FuncDecl, sig *types.Signature) bool {
	if !ast.IsExported(f.Name.Name) || sig.Variadic() || sig.TypeParams().Len() != 1 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 || len(f.Body.List) != 1 {
		return false
	}
	tp := sig.TypeParams().At(0)
	v := sig.Params().At(0)
	ret := sig.Results().At(0)
	ptr, ok := ret.Type().(*types.Pointer)
	if !ok || ptr.Elem() != tp || v.Type() != tp || v.Name() == "_" ||
		ret.Name() != "" || !types.Identical(tp.Constraint(), types.Universe.Lookup("any").Type()) {
		return false
	}
	r, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return false
	}
	addr, ok := ast.Unparen(r.Results[0]).(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return false
	}
	id, ok := ast.Unparen(addr.X).(*ast.Ident)
	return ok && p.Info.Uses[id] == v
}

func qualifiedGenericCallee(info *types.Info, x ast.Expr) *ast.Ident {
	switch n := ast.Unparen(x).(type) {
	case *ast.IndexExpr:
		x = ast.Unparen(n.X)
	case *ast.IndexListExpr:
		x = ast.Unparen(n.X)
	default:
		x = n
	}
	s, ok := x.(*ast.SelectorExpr)
	if !ok || info.Selections[s] != nil {
		return nil
	}
	p, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil
	}
	if _, ok := info.Uses[p].(*types.PkgName); !ok {
		return nil
	}
	return s.Sel
}

func (c *Compiler) bindScalarAddressCall(call *ast.CallExpr, id *ast.Ident, gd *genericDecl, instance types.Instance) {
	s, ok := instance.Type.(*types.Signature)
	if !ok || s.Params().Len() != 1 || s.Results().Len() != 1 || call.Ellipsis.IsValid() || len(call.Args) != 1 || instance.TypeArgs.Len() != 1 ||
		!genericScalar(types.Unalias(instance.TypeArgs.At(0))) || scalarPointerElem(s.Results().At(0).Type()) == nil {
		c.bad(id.Pos(), "unsupported", "generic fresh address constructor requires one exact builtin scalar")
	}
	c.genericCalls[call] = &genericSpec{Package: gd.pkg.ImportPath, Symbol: name(gd.node.Name.Name), signature: s}
}

func scalarAddressRust(f *ast.FuncDecl) string {
	return fmt.Sprintf("pub fn %s<T: crate::go_ptr::ScalarAddressValue>(value: T) -> crate::go_ptr::Ptr<T> { crate::go_ptr::Ptr::new(value) }\n", name(f.Name.Name))
}

const genericScalarAddressRuntime = `
mod scalar_address_sealed {
    pub trait Sealed {}
    impl Sealed for bool {}
    impl Sealed for i8 {}
    impl Sealed for i16 {}
    impl Sealed for i32 {}
    impl Sealed for i64 {}
    impl Sealed for u8 {}
    impl Sealed for u16 {}
    impl Sealed for u32 {}
    impl Sealed for u64 {}
    impl Sealed for f64 {}
    impl Sealed for crate::go_string::Str {}
}
pub trait ScalarAddressValue: scalar_address_sealed::Sealed {}
impl<T: scalar_address_sealed::Sealed> ScalarAddressValue for T {}
`

const scalarPointerDiagnosticRuntime = `
impl<T> Ptr<T> {
    #[cfg(test)]
    pub(crate) fn scalar_diagnostic_address(&self) -> Option<usize> {
        self.0.as_ref().map(|storage| storage.as_ptr() as usize)
    }
}
`
