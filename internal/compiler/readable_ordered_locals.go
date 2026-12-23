package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type readableOrderedLocals struct {
	bindings map[*ast.Ident]bool
	literals map[*ast.CompositeLit]bool
	calls    map[*ast.CallExpr]bool
	imports  map[*ast.ImportSpec]bool
}

// Each admitted unnamed slice has a local literal constructor and only
// consumes the already audited Sort, IsSorted, len and Println lowerings.
// This is an admission ledger, not another slice representation or runtime.
func (c *Compiler) planReadableOrderedLocals(p *Package, f *ast.File) readableOrderedLocals {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil || p.Info == nil {
		return readableOrderedLocals{}
	}
	out := readableOrderedLocals{
		bindings: map[*ast.Ident]bool{}, literals: map[*ast.CompositeLit]bool{},
		calls: map[*ast.CallExpr]bool{}, imports: map[*ast.ImportSpec]bool{},
	}
	objects := map[*types.Var]bool{}
	walk := func(visit func(ast.Node)) {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil {
				continue
			}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				if _, nested := node.(*ast.FuncLit); nested {
					return false
				}
				visit(node)
				return true
			})
		}
	}
	walk(func(node ast.Node) {
		s, ok := node.(*ast.AssignStmt)
		if !ok || s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return
		}
		id, lexical := s.Lhs[0].(*ast.Ident)
		lit, constructed := ast.Unparen(s.Rhs[0]).(*ast.CompositeLit)
		if !lexical || id.Name == "_" || !constructed {
			return
		}
		binding, _ := p.Info.Defs[id].(*types.Var)
		if binding == nil || binding.Parent() == p.Type.Scope() ||
			plainSlicePrintElem(binding.Type()) == types.Invalid ||
			!types.Identical(binding.Type(), p.Info.TypeOf(lit)) {
			return
		}
		for _, x := range lit.Elts {
			if _, keyed := x.(*ast.KeyValueExpr); keyed {
				return
			}
		}
		objects[binding] = true
		out.bindings[id], out.literals[lit] = true, true
	})
	if len(objects) == 0 {
		return readableOrderedLocals{}
	}

	uses := map[*ast.Ident]bool{}
	slicePackageUses := map[*ast.Ident]bool{}
	standalone := map[*ast.CallExpr]bool{}
	local := func(x ast.Expr) *ast.Ident {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		v, _ := p.Info.Uses[id].(*types.Var)
		if !objects[v] {
			return nil
		}
		return id
	}
	emitter := Emitter{c: c, p: p}
	walk(func(node ast.Node) {
		if expression, ok := node.(*ast.ExprStmt); ok {
			if call, ok := ast.Unparen(expression.X).(*ast.CallExpr); ok {
				standalone[call] = true
			}
			return
		}
		call, ok := node.(*ast.CallExpr)
		if !ok || call.Ellipsis.IsValid() {
			return
		}
		if len(call.Args) == 1 {
			if bound := local(call.Args[0]); bound != nil {
				if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok &&
					p.Info.Uses[id] == types.Universe.Lookup("len") {
					out.calls[call], uses[bound] = true, true
					return
				}
				if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
					importID, imported := ast.Unparen(sel.X).(*ast.Ident)
					if imported && (standalone[call] && readableLocalSort(p, call, sel) ||
						readableLocalIsSorted(c, p, call, sel)) {
						out.calls[call], uses[bound], slicePackageUses[importID] = true, true, true
						return
					}
				}
			}
		}
		if !standalone[call] || !emitter.plainSlicePrintSite(call) {
			return
		}
		var sliceArgs []*ast.Ident
		for _, arg := range call.Args {
			if plainSlicePrintElem(p.Info.TypeOf(arg)) == types.Invalid {
				continue
			}
			id := local(arg)
			if id == nil {
				return
			}
			sliceArgs = append(sliceArgs, id)
		}
		for _, id := range sliceArgs {
			uses[id] = true
		}
	})
	for id, x := range p.Info.Uses {
		if v, ok := x.(*types.Var); ok && objects[v] && !uses[id] {
			return readableOrderedLocals{}
		}
	}

	for _, im := range f.Imports {
		if c.readableImportPath(im) != "slices" {
			continue
		}
		var imported *types.PkgName
		if im.Name == nil {
			imported, _ = p.Info.Implicits[im].(*types.PkgName)
		} else {
			imported, _ = p.Info.Defs[im.Name].(*types.PkgName)
		}
		if imported == nil || imported.Name() == "." || imported.Name() == "_" {
			return readableOrderedLocals{}
		}
		active := false
		for id, object := range p.Info.Uses {
			if object != imported {
				continue
			}
			if !slicePackageUses[id] {
				return readableOrderedLocals{}
			}
			active = true
		}
		out.imports[im] = active
	}
	return out
}

func readableLocalSort(p *Package, call *ast.CallExpr, selector *ast.SelectorExpr) bool {
	id := standardExactSlices(p, call)
	if id != selector.Sel || id == nil || id.Name != "Sort" {
		return false
	}
	fn, _ := p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Scope().Lookup("Sort") != fn {
		return false
	}
	inst, ok := p.Info.Instances[id]
	view := p.Info.TypeOf(call.Args[0])
	if !ok || inst.TypeArgs.Len() != 2 || !types.Identical(inst.TypeArgs.At(0), view) ||
		plainSlicePrintElem(view) == types.Invalid || !types.Identical(inst.TypeArgs.At(1), types.Typ[plainSlicePrintElem(view)]) {
		return false
	}
	sig, _ := inst.Type.(*types.Signature)
	return sig != nil && sig.Recv() == nil && !sig.Variadic() && sig.Params().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), view) && sig.Results().Len() == 0
}

func readableLocalIsSorted(c *Compiler, p *Package, call *ast.CallExpr, selector *ast.SelectorExpr) bool {
	id := c.standardOrderedSliceRead(p, call)
	if id != selector.Sel || id == nil || id.Name != "IsSorted" {
		return false
	}
	seq, _ := orderedSliceReadTypes(p, call, id)
	return seq != nil && plainSlicePrintElem(seq) != types.Invalid
}
