package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Approve only standalone scalar result/RHS loads. In particular do not
// change an index place, compound stores, or any sibling operand order.
func (e Emitter) planReceiverByteIndexReads(f *ast.FuncDecl, sig *types.Signature) map[*ast.IndexExpr]receiverEndianWindow {
	receiver, field := e.receiverWindowFields(f, sig)
	if receiver == nil {
		return nil
	}
	var out map[*ast.IndexExpr]receiverEndianWindow
	rebound := false
	ast.Inspect(f.Body, func(node ast.Node) bool {
		var x ast.Expr
		switch p := node.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			return false
		case *ast.AssignStmt:
			for _, lhs := range p.Lhs {
				rebound = rebound || workerUse(e.p, lhs) == receiver
			}
			if (p.Tok == token.ASSIGN || p.Tok == token.DEFINE) && len(p.Lhs) == 1 && len(p.Rhs) == 1 {
				if _, ok := p.Lhs[0].(*ast.Ident); ok {
					x = p.Rhs[0]
				}
			}
		case *ast.RangeStmt:
			rebound = rebound || workerUse(e.p, p.Key) == receiver || workerUse(e.p, p.Value) == receiver
		case *ast.ReturnStmt:
			if len(p.Results) == 1 {
				x = p.Results[0]
			}
		}
		idx, ok := ast.Unparen(x).(*ast.IndexExpr)
		if !ok || !types.Identical(e.p.Info.TypeOf(idx), types.Typ[types.Byte]) {
			return true
		}
		buf := field(idx.X, types.NewSlice(types.Typ[types.Byte]))
		off := field(idx.Index, types.Typ[types.Int])
		if buf != nil && off != nil {
			if out == nil {
				out = map[*ast.IndexExpr]receiverEndianWindow{}
			}
			out[idx] = receiverEndianWindow{receiver: receiver, buffer: buf, offset: off}
		}
		return true
	})
	if len(out) != 0 && (rebound || !byteHeaderDoesNotEscape(e.p, f.Body, receiver)) {
		return nil
	}
	return out
}

func (e Emitter) emitReceiverByteIndexRead(n *ast.IndexExpr) string {
	w, ok := e.receiverByteIndexReads[n]
	if !ok {
		return ""
	}
	// This is the same checked Slice::get on the current view, not indexing
	// capacity or backing directly. The row borrow ends before any write.
	return fmt.Sprintf("%s.with(|_g_byte_index_row| _g_byte_index_row.%s.get(usize::try_from(_g_byte_index_row.%s).expect(\"slice bound out of range\")))",
		e.object(w.receiver, w.receiver.Name()), name(w.buffer.Name()), name(w.offset.Name()))
}
