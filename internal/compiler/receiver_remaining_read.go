package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// The exact source expression len(receiver.buffer)-receiver.offset can be
// evaluated under one immutable record borrow. Keep this a local expression
// optimization: don't move calls, normal checks, error formatting or writes.
func (e Emitter) planReceiverRemainingReads(f *ast.FuncDecl, sig *types.Signature) map[*ast.BinaryExpr]receiverEndianWindow {
	receiver, field := e.receiverWindowFields(f, sig)
	if receiver == nil {
		return nil
	}
	var out map[*ast.BinaryExpr]receiverEndianWindow
	reassigned := false
	ast.Inspect(f.Body, func(node ast.Node) bool {
		switch statement := node.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			return false
		case *ast.AssignStmt:
			for _, lhs := range statement.Lhs {
				reassigned = reassigned || workerUse(e.p, lhs) == receiver
			}
		case *ast.RangeStmt:
			reassigned = reassigned || workerUse(e.p, statement.Key) == receiver || workerUse(e.p, statement.Value) == receiver
		}
		b, ok := node.(*ast.BinaryExpr)
		if !ok || b.Op != token.SUB || !types.Identical(e.p.Info.TypeOf(b), types.Typ[types.Int]) {
			return true
		}
		l, ok := ast.Unparen(b.X).(*ast.CallExpr)
		if !ok || l.Ellipsis.IsValid() || len(l.Args) != 1 || workerUse(e.p, l.Fun) != types.Universe.Lookup("len") {
			return true
		}
		buf := field(l.Args[0], types.NewSlice(types.Typ[types.Byte]))
		off := field(b.Y, types.Typ[types.Int])
		if buf != nil && off != nil {
			if out == nil {
				out = map[*ast.BinaryExpr]receiverEndianWindow{}
			}
			out[b] = receiverEndianWindow{receiver: receiver, buffer: buf, offset: off}
		}
		return true
	})
	if len(out) != 0 && (reassigned || !byteHeaderDoesNotEscape(e.p, f.Body, receiver)) {
		return nil
	}
	return out
}

func (e Emitter) emitReceiverRemainingRead(b *ast.BinaryExpr) string {
	w, ok := e.receiverRemainingReads[b]
	if !ok {
		return ""
	}
	// A nil receiver still traps before a field read. Read the ordinary
	// visible len(), never cap(), and preserve Go signed wrapping arithmetic.
	return fmt.Sprintf("%s.with(|_g_rem_row| _g_rem_row.%s.len().wrapping_sub(_g_rem_row.%s))",
		e.object(w.receiver, w.receiver.Name()), name(w.buffer.Name()), name(w.offset.Name()))
}
