package compiler

import (
	"go/ast"
	"go/types"
)

// Only the predeclared builtin over a slice. Map clear retains its old
// lowering; likewise don't mistake an ordinary function named clear.
func sliceClearCall(p *Package, n *ast.CallExpr) bool {
	if len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(n.Fun).(*ast.Ident)
	if !ok || id.Name != "clear" || p.Info.ObjectOf(id) != types.Universe.Lookup("clear") {
		return false
	}
	t := p.Info.TypeOf(n.Args[0])
	if t == nil {
		return false
	}
	_, ok = types.Unalias(t).Underlying().(*types.Slice)
	return ok
}

func (c *Compiler) collectSliceClearOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.sliceClearOrder {
					return false
				}
				// Dead source is still lowered and may enable the
				// graph, so do not prune compile-time dead branches.
				if call, ok := n.(*ast.CallExpr); ok && sliceClearCall(p, call) {
					c.sliceClearOrder = true
					return false
				}
				return true
			})
			if c.sliceClearOrder {
				return
			}
		}
	}
}

func (e Emitter) emitSliceClear(n *ast.CallExpr) string {
	arg := n.Args[0]
	if !e.c.sliceClearOrder || e.sliceType(e.actualType(e.p.Info.TypeOf(arg)), arg) == nil {
		e.reject(arg, "clear requires an already lowered slice")
	}
	e.checkSiblingTrapOrder(n.Args, "slice clear operand mixes calls with potentially trapping expressions")
	e.c.usesSliceClear = true
	// The ordinary slice value is a live header, not a read-only copy of
	// a fixed table. Evaluate this operand exactly once.
	return "(" + e.eval(arg, nil) + ").clear_elements()"
}

const sliceClearRuntime = `
impl<T: Clone + Default> Slice<T> {
    pub fn clear_elements(&self) {
        if self.len == 0 { return; }
        let store = self.store.as_ref().expect("nonempty Go slice");
        // Reset each element independently. Keep the header and the
        // backing extent untouched, including any capacity-only tail.
        store.borrow_mut()[self.off..self.off + self.len].fill_with(T::default);
    }
}
`
