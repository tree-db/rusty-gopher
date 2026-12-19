package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Admit only blank static interface conformance witnesses. A general
// hash interface, known method set or nil-returning call is not erased.
func (e Emitter) blankHashInterfaceWitness(s *ast.ValueSpec) *ast.Ident {
	if len(s.Names) != 1 || s.Names[0].Name != "_" || s.Type == nil || len(s.Values) != 1 ||
		e.c.pkgs["hash"] != nil {
		return nil
	}
	sel, ok := ast.Unparen(s.Type).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, _ := e.p.Info.Uses[id].(*types.PkgName)
	decl, _ := e.p.Info.Uses[sel.Sel].(*types.TypeName)
	if pkg == nil || pkg.Imported().Path() != "hash" || decl == nil || decl.Pkg() != pkg.Imported() ||
		pkg.Imported().Scope().Lookup(decl.Name()) != decl {
		return nil
	}
	switch decl.Name() {
	case "Hash", "Hash32", "Hash64":
	default:
		return nil
	}
	iface, ok := decl.Type().Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	rhs := ast.Unparen(s.Values[0])
	typ, ok := types.Unalias(e.p.Info.TypeOf(rhs)).(*types.Pointer)
	if !ok || !types.Implements(typ, iface) {
		return nil
	}
	concrete, ok := types.Unalias(typ.Elem()).(*types.Named)
	if !ok || concrete.Obj().Pkg() != e.p.Type || concrete.TypeArgs().Len() != 0 {
		return nil
	}
	if _, ok := concrete.Underlying().(*types.Struct); !ok {
		return nil
	}
	switch init := rhs.(type) {
	case *ast.UnaryExpr:
		lit, ok := ast.Unparen(init.X).(*ast.CompositeLit)
		if init.Op == token.AND && ok && len(lit.Elts) == 0 {
			return id
		}
	case *ast.CallExpr:
		if len(init.Args) == 1 && !init.Ellipsis.IsValid() && e.p.Info.Types[init.Fun].IsType() && e.nilLiteral(init.Args[0]) {
			return id
		}
	}
	return nil
}

func (e Emitter) compileOnlyHashImport(file *ast.File, s *ast.ImportSpec, path string) bool {
	if path != "hash" {
		return false
	}
	pkg, _ := e.p.Info.Implicits[s].(*types.PkgName)
	if s.Name != nil {
		pkg, _ = e.p.Info.Defs[s.Name].(*types.PkgName)
	}
	if pkg == nil {
		return false
	}
	consumed := map[*ast.Ident]bool{}
	for _, raw := range file.Decls {
		decl, ok := raw.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR {
			continue
		}
		for _, raw := range decl.Specs {
			id := e.blankHashInterfaceWitness(raw.(*ast.ValueSpec))
			if id != nil && e.p.Info.Uses[id] == pkg {
				consumed[id] = true
			}
		}
	}
	if len(consumed) == 0 {
		return false
	}
	all := true
	ast.Inspect(file, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && e.p.Info.Uses[id] == pkg && !consumed[id] {
			all = false
		}
		return all
	})
	return all
}
