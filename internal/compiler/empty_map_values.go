package compiler

import "go/types"

// Allow the exact unnamed zero-field value in a flat map; do not unwrap a
// named record or generalize map storage to records with fields.
func emptyMapValue(t types.Type) bool {
	r, ok := t.(*types.Struct)
	return ok && r.NumFields() == 0
}

// A newly admitted set can be reached through ordinary Go helpers. Enable
// the existing lexical call/trap proof before emitting any of its callers,
// including when no maps.Clone adapter happens to be used.
func (c *Compiler) collectEmptyMapValueOrder() {
	for _, path := range c.keys() {
		for _, tv := range c.pkgs[path].Info.Types {
			if m, ok := tv.Type.(*types.Map); ok && emptyMapValue(m.Elem()) {
				c.emptyMapValueOrder = true
				return
			}
		}
	}
}
