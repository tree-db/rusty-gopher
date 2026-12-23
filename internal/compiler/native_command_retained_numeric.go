package compiler

import (
	"go/ast"
	"go/types"
)

// Find the wrapper family by its real typed body, then ask the existing
// complete source checker to certify every wrapper and use. A record,
// converter, error type or wrapper name alone grants no permission.
func (c *Compiler) prepareNativeCommandRetainedNumericSource(p *Package, stock *types.Package) *ordinaryRetainedNumeric {
	if c == nil || p == nil || p.Type == nil || p.Info == nil || c.pkgs[p.ImportPath] != p ||
		c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil ||
		stock == nil || stock.Path() != "math" {
		return nil
	}
	type owner struct {
		layout, errorType *types.Named
		convert           *types.Func
	}
	var selected owner
	for _, f := range p.Files {
		for _, n := range f.Decls {
			d, _ := n.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv != nil || len(d.Body.List) != 1 {
				continue
			}
			fn, _ := p.Info.Defs[d.Name].(*types.Func)
			if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() || fn.Exported() {
				continue
			}
			s := fn.Type().(*types.Signature)
			if s.Params().Len() != 2 || s.Results().Len() != 1 ||
				!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) {
				continue
			}
			raw, count := ordinaryFloat64Callable(s.Params().At(1).Type())
			layout, _ := s.Results().At(0).Type().(*types.Named)
			call := ordinaryRetainedReturnCall(d.Body.List[0])
			if raw == nil || layout == nil || layout.Obj().Pkg() != p.Type ||
				call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
				continue
			}
			lit, _ := ast.Unparen(call.Args[0]).(*ast.FuncLit)
			if lit == nil || lit.Body == nil || len(lit.Body.List) != 2*count+1 {
				continue
			}
			assign, _ := lit.Body.List[0].(*ast.AssignStmt)
			guard, _ := lit.Body.List[1].(*ast.IfStmt)
			if assign == nil || len(assign.Rhs) != 1 || guard == nil ||
				guard.Body == nil || len(guard.Body.List) != 1 {
				continue
			}
			cv, _ := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
			ret, _ := guard.Body.List[0].(*ast.ReturnStmt)
			if cv == nil || ret == nil || len(ret.Results) != 1 {
				continue
			}
			callee, _ := ast.Unparen(cv.Fun).(*ast.Ident)
			ptr, _ := p.Info.TypeOf(ret.Results[0]).(*types.Pointer)
			if callee == nil || ptr == nil {
				continue
			}
			converter, _ := p.Info.Uses[callee].(*types.Func)
			typ, _ := ptr.Elem().(*types.Named)
			if converter == nil || converter.Pkg() != p.Type || typ == nil || typ.Obj().Pkg() != p.Type {
				continue
			}
			if ordinaryRetainedNumericFactory(p, d, fn, layout, raw, count, converter, typ) == nil {
				continue
			}
			at := owner{layout, typ, converter}
			if selected.layout != nil && selected != at {
				return nil
			}
			selected = at
		}
	}
	if selected.layout == nil {
		return nil
	}
	return prepareOrdinaryRetainedNumeric(p, selected.layout, selected.convert, selected.errorType, stock)
}
