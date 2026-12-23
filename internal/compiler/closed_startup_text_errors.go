package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// This proof concerns the opaque package's initialization, not the
// identity or later observation of an error. An exact errors.New call
// does not read package state. The existing emitter still allocates a
// distinct text error and checks all surrounding uses in the old way.
func (c *Compiler) checkedStartupTextErrorImport(p *Package, file *ast.File, im *ast.ImportSpec) bool {
	if !c.standardErrorQueries || c.pkgs["errors"] != nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return false
	}
	binding := checkedInitImport(p, im)
	if binding == nil || binding.Imported().Path() != "errors" {
		return false
	}
	owner := binding.Imported()
	matched := map[*ast.Ident]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		call, _ := node.(*ast.CallExpr)
		if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return true
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil {
			return true
		}
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		if base == nil || p.Info.Uses[base] != binding {
			return true
		}
		fn := c.standardImportedFunc(p, call)
		if fn == nil || fn.Pkg() != owner || fn.Name() != "New" || owner.Scope().Lookup("New") != fn {
			return true
		}
		sig, _ := fn.Type().(*types.Signature)
		tv := p.Info.Types[call.Args[0]]
		if sig != nil && sig.Recv() == nil && sig.TypeParams().Len() == 0 && !sig.Variadic() &&
			sig.Params().Len() == 1 && types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) &&
			sig.Results().Len() == 1 && goError(sig.Results().At(0).Type()) &&
			tv.Value != nil && tv.Value.Kind() == constant.String {
			matched[base] = true
		}
		return true
	})
	for id, use := range p.Info.Uses {
		if use == binding && !matched[id] {
			return false
		}
	}
	return len(matched) != 0
}
