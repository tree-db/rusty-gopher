package compiler

import (
	"go/ast"
	"go/types"
)

// Admit only a physical private declaration of a nonnil map from string to
// builtin int with all elements checker-valued constants. The exact Go
// declaration and InitOrder row, not the original variable name, select
// the existing eager literal storage. Header uses are checked separately.
func planEagerScalarMapDeclaration(p *Package, spec *ast.ValueSpec) *eagerLiteralAssignment {
	if p == nil || p.Type == nil || p.Info == nil || spec == nil ||
		len(spec.Names) != 1 || len(spec.Values) != 1 {
		return nil
	}
	slot, _ := p.Info.Defs[spec.Names[0]].(*types.Var)
	if slot == nil || slot.Name() == "_" || slot.Exported() ||
		slot.Pkg() != p.Type || slot.Parent() != p.Type.Scope() {
		return nil
	}
	m, _ := types.Unalias(slot.Type()).(*types.Map)
	if m == nil || !types.Identical(m.Key(), types.Typ[types.String]) ||
		!types.Identical(m.Elem(), types.Typ[types.Int]) {
		return nil
	}
	planner := &eagerLiteralPlanner{p: p, record: map[*types.Named]bool{}}
	root := planner.value(spec.Values[0], slot.Type(), 0)
	if root == nil || root.kind != eagerLiteralStringMap || len(planner.order) != 0 {
		return nil
	}
	for _, row := range root.entries {
		if row.key.kind != eagerLiteralConstant || row.value.kind != eagerLiteralConstant {
			return nil
		}
	}
	return &eagerLiteralAssignment{destination: slot, root: root}
}
