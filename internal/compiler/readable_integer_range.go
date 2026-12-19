package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Integer range already uses a native Rust Range of this exact width. The
// readable form makes its fresh lexical binding the Rust iterator pattern
// instead of introducing two synthetic locals. Rust evaluates the iterator
// expression once before the pattern is in scope, just as Go evaluates the
// range expression before any iteration binding. An assignment to an
// existing nonblank place keeps the established staging and write-back.
func (e Emitter) readableIntegerRange(n *ast.RangeStmt, ret types.Type, binding *types.Label, endpoint types.Type, rustType, label string) (string, bool) {
	if e.c.rustLayout == nil {
		return "", false
	}
	key, _ := n.Key.(*ast.Ident)
	declare := key != nil && key.Name != "_"
	if declare {
		obj, _ := e.p.Info.Defs[key].(*types.Var)
		if n.Tok != token.DEFINE || obj == nil || !types.Identical(obj.Type(), endpoint) ||
			e.slotVar(key) != nil || e.object(obj, key.Name) != e.c.readableName(obj, key.Name) {
			return "", false
		}
	}
	end := e.eval(n.X, endpoint)
	pattern := "_"
	if declare {
		pattern = "mut " + e.lhs(key)
	}

	child := e.loopChild(binding, "break "+label, "continue "+label)
	child.stringRangeIndex = nil // Match the ordinary integer range child.
	use := &forLabelUse{outer: child.forLabelUses, exit: child.loopExit, next: child.loopNext}
	child.forLabelUses = use
	body := child.seq(n.Body.List, ret)
	prefix := ""
	if use.breakUsed || use.nextUsed {
		// Do not erase a real destination (including a named branch
		// crossing another loop or a Rust labeled switch block).
		prefix = label + ": "
	}
	return prefix + "for " + pattern + " in 0" + rustType + "..(" + end + ") {\n" + body + "}\n", true
}
