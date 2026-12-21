package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Only exact, selected initializer RHS nodes may use this new dispatch.
// Their additional record slots are zero-field local value variables that
// were declared without an initializer; the ordinary startup code gives
// them zero values before replaying Go's checked initializer list.
func checkedMethodInitializers(p *Package, rows []checkedPackageInitializer) (
	map[*ast.CallExpr]*directScalarMethodExpression, map[*types.Var]bool,
) {
	if p.Name != "main" || p.ForTest != "" || len(p.Type.Imports()) != 0 {
		return nil, nil
	}
	zeros := map[*types.Var]bool{}
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			decl, ok := raw.(*ast.GenDecl)
			if !ok || decl.Tok != token.VAR {
				continue
			}
			for _, raw := range decl.Specs {
				s := raw.(*ast.ValueSpec)
				if len(s.Values) != 0 {
					continue
				}
				for _, id := range s.Names {
					if v, ok := p.Info.Defs[id].(*types.Var); ok && !v.Exported() && v.Name() != "_" {
						zeros[v] = true
					}
				}
			}
		}
	}
	methods := map[*ast.CallExpr]*directScalarMethodExpression{}
	receivers := map[*types.Var]bool{}
	for _, row := range rows {
		if len(row.destinations) != 1 || row.destinations[0].Name() == "_" ||
			!genericScalar(row.destinations[0].Type()) {
			continue
		}
		m := resolveDirectScalarMethodExpression(p, row.expression)
		if m == nil || m.receiver.Underlying().(*types.Struct).NumFields() != 0 {
			continue
		}
		id, _ := ast.Unparen(m.call.Args[0]).(*ast.Ident)
		v, _ := p.Info.Uses[id].(*types.Var)
		if !zeros[v] || !types.Identical(v.Type(), m.receiver) ||
			!types.Identical(p.Info.TypeOf(m.call), row.destinations[0].Type()) {
			continue
		}
		methods[m.call] = m
		receivers[v] = true
	}
	return methods, receivers
}
