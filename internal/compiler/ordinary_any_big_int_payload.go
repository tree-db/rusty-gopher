package compiler

import "go/types"

// Exact canonical PkgName scope identity rather than path/spelling of the
// incoming type. Go type aliases compare by identity; defined types do not.
func exactOrdinaryAnyBigIntPointer(p *Package, ty types.Type) types.Type {
	if p == nil || p.Type == nil || ty == nil {
		return nil
	}
	provided, _ := types.Unalias(ty).(*types.Pointer)
	if provided == nil {
		return nil
	}
	for _, dependency := range p.Type.Imports() {
		if dependency.Path() != "math/big" {
			continue
		}
		owner, _ := dependency.Scope().Lookup("Int").(*types.TypeName)
		if owner == nil || owner.IsAlias() || !types.Identical(provided.Elem(), owner.Type()) {
			return nil
		}
		return types.NewPointer(owner.Type())
	}
	return nil
}

// Convenience for an already authorized ordinary data package. A production
// multi-provider plan calls the pure prepare/no-fail commit pair instead.
func (c *Compiler) bindOrdinaryAnyBigInt(p *Package, ty types.Type) bool {
	if !c.hasOrdinaryAnyDataRole(p) || ty == nil {
		return false
	}
	prepared := c.prepareOrdinaryAnyPayloads(p, ty, false)
	if prepared == nil {
		return false
	}
	c.commitOrdinaryAnyPayloads(prepared)
	return true
}
