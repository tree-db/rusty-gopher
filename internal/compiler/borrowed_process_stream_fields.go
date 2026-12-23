package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type borrowedProcessFileRole uint8

const (
	borrowedProcessStdin borrowedProcessFileRole = iota + 1
	borrowedProcessStdout
	borrowedProcessStderr
)

// A provisional conversion site, not an os import permit. The whole
// file's actual package binding still needs a closed per-use census,
// and process handles must be supplied by the real runtime.
type borrowedProcessFieldUse struct {
	qualifier *types.PkgName
	value     *types.Var
	field     *types.Var
	owner     *types.Named
	role      borrowedProcessFileRole
}

func borrowedProcessFieldUses(p *Package, file *ast.File) map[*ast.SelectorExpr]borrowedProcessFieldUse {
	if p == nil || p.Type == nil || p.Info == nil || file == nil {
		return nil
	}
	parent := parentNodes(file)
	out := make(map[*ast.SelectorExpr]borrowedProcessFieldUse)
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if proof := borrowedProcessFieldSite(p, parent, sel); proof.value != nil {
				out[sel] = proof
			}
		}
		return true
	})
	return out
}

func borrowedProcessFieldSite(p *Package, parent map[ast.Node]ast.Node, sel *ast.SelectorExpr) borrowedProcessFieldUse {
	var no borrowedProcessFieldUse
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	if id == nil || p.Info.Selections[sel] != nil {
		return no
	}
	qualifier, _ := p.Info.Uses[id].(*types.PkgName)
	value, _ := p.Info.Uses[sel.Sel].(*types.Var)
	if qualifier == nil || qualifier.Imported().Path() != "os" || value == nil ||
		value.Pkg() != qualifier.Imported() || value.Pkg().Scope().Lookup(value.Name()) != value {
		return no
	}
	role, accept := borrowedProcessFileRole(0), "Writer"
	switch value.Name() {
	case "Stdin":
		role, accept = borrowedProcessStdin, "Reader"
	case "Stdout":
		role = borrowedProcessStdout
	case "Stderr":
		role = borrowedProcessStderr
	default:
		return no
	}
	ptr, _ := types.Unalias(value.Type()).(*types.Pointer)
	if ptr == nil {
		return no
	}
	file, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if file == nil || value.Pkg().Scope().Lookup("File") != file.Obj() {
		return no
	}

	x := fixtureOuter(sel, parent)
	kv, _ := parent[x].(*ast.KeyValueExpr)
	if kv == nil || kv.Value != x {
		return no
	}
	id, _ = ast.Unparen(kv.Key).(*ast.Ident)
	lit, _ := parent[kv].(*ast.CompositeLit)
	if id == nil || lit == nil || p.Info.TypeOf(lit) == nil {
		return no
	}
	// Require actual addressable private owner construction, as opposed
	// to an arbitrary File-valued field, argument, alias or assignment.
	root := fixtureOuter(lit, parent)
	addr, _ := parent[root].(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND || addr.X != root {
		return no
	}
	field, _ := p.Info.Uses[id].(*types.Var)
	holder, _ := types.Unalias(p.Info.TypeOf(lit)).(*types.Named)
	if field == nil || !field.IsField() || field.Exported() || field.Embedded() || holder == nil ||
		holder.TypeParams().Len() != 0 || holder.Obj().Exported() ||
		holder.Obj().Pkg() != p.Type || holder.Obj().Parent() != p.Type.Scope() {
		return no
	}
	st, _ := holder.Underlying().(*types.Struct)
	target, _ := types.Unalias(field.Type()).(*types.Named)
	if st == nil || target == nil {
		return no
	}
	scope := target.Obj().Pkg()
	if scope == nil || scope.Path() != "io" || scope.Scope().Lookup(accept) != target.Obj() {
		return no
	}
	want, _ := target.Underlying().(*types.Interface)
	if want == nil || !types.Implements(ptr, want) {
		return no
	}
	for i := 0; i < st.NumFields(); i++ {
		if st.Field(i) == field && st.Tag(i) == "" {
			return borrowedProcessFieldUse{qualifier: qualifier, value: value, field: field, owner: holder, role: role}
		}
	}
	return no
}
