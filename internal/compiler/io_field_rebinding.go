package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (e Emitter) mutableDirectIOField(x ast.Expr) bool {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || e.ptrElem(e.p.Info.TypeOf(sel.X)) == nil {
		return false
	}
	field := e.p.Info.Selections[sel]
	if field == nil || field.Kind() != types.FieldVal || len(field.Index()) != 1 {
		return false
	}
	switch e.readerKind(e.p.Info.TypeOf(sel)) {
	case streamByteReader:
		return e.c.byteReaderCapability
	case streamReader, streamWriter:
		return true
	}
	return false
}

func (c *Compiler) noteMutableIOField(pos token.Pos) {
	if !c.mutableIOField.IsValid() || pos < c.mutableIOField {
		c.mutableIOField = pos
	}
}

func (c *Compiler) noteLocalIOBox(t *types.Named, pos token.Pos) {
	if c.localIOBoxes == nil {
		c.localIOBoxes = map[*types.Named]token.Pos{}
	}
	if old := c.localIOBoxes[t]; !old.IsValid() || pos < old {
		c.localIOBoxes[t] = pos
	}
}

// A concrete receiver's data may keep scalar buffers and nested records,
// but cannot retain an outer owner or another interface box. The standard
// I/O adapter states are already closed; their byte/string storage and
// constructor-only SectionReader links cannot point back to a local owner.
// This test is on every local boxing site in the selected graph, not just
// obvious calls to the setter. An interface copy can arrive through any
// reachable typed function, and no whole-program call-graph inference is
// required for the stated proof.
func ioLeafReceiver(t types.Type) bool {
	active := map[types.Type]bool{}
	var visit func(types.Type) bool
	visit = func(t types.Type) bool {
		t = types.Unalias(t)
		if active[t] {
			return false
		}
		active[t] = true
		defer delete(active, t)
		switch x := t.Underlying().(type) {
		case *types.Basic:
			return x.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0
		case *types.Slice:
			return visit(x.Elem())
		case *types.Array:
			return visit(x.Elem())
		case *types.Struct:
			for i := 0; i < x.NumFields(); i++ {
				if !visit(x.Field(i).Type()) {
					return false
				}
			}
			return true
		}
		return false
	}
	return visit(t)
}

func (c *Compiler) checkMutableIOFields() {
	if !c.mutableIOField.IsValid() {
		return
	}
	var first token.Pos
	var bad *types.Named
	for t, pos := range c.localIOBoxes {
		if (!first.IsValid() || pos < first) && !ioLeafReceiver(t) {
			first, bad = pos, t
		}
	}
	if bad != nil {
		c.bad(first, "unsupported", "mutable I/O interface fields require leaf-owned receivers; this box can retain other owners through "+bad.Obj().Name())
	}
}
