package compiler

import (
	"go/ast"
	"go/types"
)

// The ordinary startup planner copies InitOrder's expression/destinations
// into checked rows. This table retains the corresponding original typed
// initializer pointer for a separately prepared immutable Replacer owner.
// It does not permit an import, install a provider, or emit a slot/store.
type nativeReplacerStartupRows struct {
	c      *Compiler
	p      *Package
	source *preparedNativeCommandByteReplacers
	bySlot map[*types.Var]*types.Initializer
}

func prepareNativeReplacerStartupRows(c *Compiler, p *Package, owner *preparedNativeCommandByteReplacers) *nativeReplacerStartupRows {
	if owner == nil || !owner.same(c, p) || len(owner.ordered) == 0 ||
		len(owner.ordered) != len(owner.byVar) {
		return nil
	}
	rows, err := checkedPackageInitialization(p.Type, p.Info)
	if err != nil || len(rows) != len(p.Info.InitOrder) {
		return nil
	}
	out := &nativeReplacerStartupRows{c: c, p: p, source: owner, bySlot: map[*types.Var]*types.Initializer{}}
	n := 0
	for i, init := range p.Info.InitOrder {
		row := rows[i]
		if !owner.ownsInit(c, p, init) {
			continue
		}
		if init == nil || n == len(owner.ordered) || owner.ordered[n] != init ||
			len(row.destinations) != 1 || len(init.Lhs) != 1 ||
			row.destinations[0] != init.Lhs[0] || row.expression != init.Rhs {
			return nil
		}
		slot := init.Lhs[0]
		offer := owner.byVar[slot]
		if slot == nil || slot.Exported() || offer == nil || offer.init != init ||
			owner.byInit[init] != offer || owner.ownedGlobalType(c, p, slot) == "" ||
			out.bySlot[slot] != nil {
			return nil
		}
		out.bySlot[slot] = init
		n++
	}
	if n != len(owner.ordered) {
		return nil
	}
	return out
}

func (r *nativeReplacerStartupRows) actualRow(c *Compiler, p *Package, row checkedPackageInitializer) *types.Initializer {
	if r == nil || r.c != c || r.p != p || len(row.destinations) != 1 ||
		r.source == nil || !r.source.same(c, p) {
		return nil
	}
	init := r.bySlot[row.destinations[0]]
	if init == nil || init.Rhs != row.expression || len(init.Lhs) != 1 ||
		init.Lhs[0] != row.destinations[0] || !r.source.ownsInit(c, p, init) {
		return nil
	}
	return init
}

// A future installed renderer must allocate a private Option<Replacer>
// zero slot (actual nil) and put Some(recipe) at actualRow, never seed it
// with the final rules. Method values sample the original immutable owner
// once before the argument. The separate dynamic Replace result/panic
// provider must be ready before callers or stores are authorized.
func (r *nativeReplacerStartupRows) ownedDeclaration(c *Compiler, p *Package, spec *ast.ValueSpec, slot *types.Var) bool {
	if r == nil || r.c != c || r.p != p || r.source == nil || !r.source.same(c,p) ||
		spec == nil || len(spec.Names) != 1 || len(spec.Values) != 1 || p.Info.Defs[spec.Names[0]] != slot {
		return false
	}
	owner := r.source.byVar[slot]
	return owner != nil && owner.init != nil && owner.spec == spec && r.bySlot[slot] == owner.init &&
		r.source.ownsInit(c, p, owner.init) && owner.init.Rhs == spec.Values[0]
}
