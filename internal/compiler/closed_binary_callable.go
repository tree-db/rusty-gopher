package compiler

import (
	"go/ast"
	"go/types"
)

// closedBinaryCallable is a static function item, not a stored Go closure.
// Higher-order consumers must prove that the item is read in their checked
// lifetime before selecting an emitted fn(T, T) -> R. The original named
// result type, when present, remains part of the Go-side proof.
type closedBinaryCallable struct {
	origin    *types.Func
	instance  types.Instance
	signature *types.Signature
	named     *types.Named
	input     *types.Basic
	output    *types.Basic
}

// checkedBinaryCallableRef accepts an explicit instantiation or a function
// item inferred from its typed consumer. allowed authenticates independently
// checked declarations; matching a signature alone cannot qualify a body.
func (c *Compiler) checkedBinaryCallableRef(p *Package, expr ast.Expr, want types.Type, allowed map[*types.Func]bool) *closedBinaryCallable {
	if want == nil {
		return nil
	}
	value := ast.Unparen(expr)
	callee := value
	switch x := callee.(type) {
	case *ast.IndexExpr:
		callee = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		if len(x.Indices) != 1 {
			return nil
		}
		callee = ast.Unparen(x.X)
	}
	var id *ast.Ident
	var owner *types.Package
	switch x := callee.(type) {
	case *ast.Ident:
		id, owner = x, p.Type
	case *ast.SelectorExpr:
		pkgID, ok := ast.Unparen(x.X).(*ast.Ident)
		if !ok || p.Info.Selections[x] != nil {
			return nil
		}
		pkg, ok := p.Info.Uses[pkgID].(*types.PkgName)
		if !ok {
			return nil
		}
		id, owner = x.Sel, pkg.Imported()
	default:
		return nil
	}
	fn, ok := p.Info.Uses[id].(*types.Func)
	if !ok || !allowed[fn] || owner == nil || fn.Pkg() != owner || owner.Scope().Lookup(fn.Name()) != fn {
		return nil
	}
	if provider := c.pkgs[owner.Path()]; provider == nil || provider.Type != owner {
		return nil
	}
	source, ok := fn.Type().(*types.Signature)
	if !ok || source.Recv() != nil || source.Variadic() || source.TypeParams().Len() != 1 {
		return nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 1 || !types.Identical(p.Info.TypeOf(value), inst.Type) {
		return nil
	}
	signature, ok := inst.Type.(*types.Signature)
	if !ok || signature.Recv() != nil || signature.Variadic() || signature.TypeParams().Len() != 0 ||
		signature.Params().Len() != 2 || signature.Results().Len() != 1 {
		return nil
	}

	var named *types.Named
	required := types.Unalias(want)
	if n, ok := required.(*types.Named); ok {
		o := n.Obj()
		if n.TypeArgs().Len() != 1 || n.NumMethods() != 0 || o.Pkg() == nil || o.Pkg().Scope().Lookup(o.Name()) != o {
			return nil
		}
		pkg := c.pkgs[o.Pkg().Path()]
		if pkg == nil || pkg.Type != o.Pkg() || !types.Identical(n.TypeArgs().At(0), inst.TypeArgs.At(0)) {
			return nil
		}
		named, required = n, n.Underlying()
	}
	if s, ok := required.(*types.Signature); !ok || !types.Identical(s, signature) {
		return nil
	}
	in, ok := types.Unalias(inst.TypeArgs.At(0)).(*types.Basic)
	if !ok || in.Kind() != types.Int && in.Kind() != types.String ||
		!types.Identical(in, signature.Params().At(0).Type()) || !types.Identical(in, signature.Params().At(1).Type()) {
		return nil
	}
	out, ok := types.Unalias(signature.Results().At(0).Type()).(*types.Basic)
	if !ok || out.Kind() != types.Int && !types.Identical(out, in) {
		return nil
	}
	return &closedBinaryCallable{origin: fn, instance: inst, signature: signature, named: named, input: in, output: out}
}
