package main

import (
	"fmt"
	"go/ast"
	"go/types"
)

const receiverByteScan int64 = -1

type receiverEndianWindow struct {
	receiver, buffer, offset *types.Var
	width                    int64
}

// Only remove temporary headers from an already admitted stock call.
// There must be exactly two direct reads of the same ordinary method
// receiver, with no call, address alias, hidden indirection, or side effect
// between copying the byte header, evaluating the offset, and the read.
func (e Emitter) planReceiverEndianReads(f *ast.FuncDecl, sig *types.Signature) map[*ast.CallExpr]receiverEndianWindow {
	if !e.production() || e.genericName != "" || e.mutableRecordEmission || e.c.stdlibCallAudit != nil ||
		f.Recv == nil || f.Body == nil || sig.Recv() == nil ||
		sig.RecvTypeParams().Len() != 0 || sig.TypeParams().Len() != 0 {
		return nil
	}
	v := sig.Recv()
	record := e.ptrElem(v.Type())
	if record == nil || record.Obj().Pkg() != e.p.Type || record.TypeArgs().Len() != 0 ||
		record.TypeParams().Len() != 0 || v.Name() == "_" || v.Name() == "" || e.slots[v] {
		return nil
	}
	st, ok := record.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	info := e.p.Info
	field := func(x ast.Expr, want types.Type) *types.Var {
		sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
		if !ok {
			return nil
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok || info.Uses[id] != v {
			return nil
		}
		m := info.Selections[sel]
		if m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 ||
			!types.Identical(m.Recv(), v.Type()) {
			return nil
		}
		field := st.Field(m.Index()[0])
		if field != m.Obj() || field.Embedded() || !types.Identical(field.Type(), want) {
			return nil
		}
		return field
	}
	var out map[*ast.CallExpr]receiverEndianWindow
	ast.Inspect(f.Body, func(x ast.Node) bool {
		switch x.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		}
		n, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		width := e.exactEndianReadWidth(n)
		if width == 0 {
			if _, ok := e.exactReceiverByteNeedle(n); !ok {
				return true
			}
			width = receiverByteScan
		}
		view, ok := ast.Unparen(n.Args[0]).(*ast.SliceExpr)
		if !ok || view.Low == nil || view.High != nil || view.Max != nil || view.Slice3 {
			return true
		}
		buf := field(view.X, types.NewSlice(types.Typ[types.Byte]))
		off := field(view.Low, types.Typ[types.Int])
		if buf != nil && off != nil {
			if out == nil {
				out = make(map[*ast.CallExpr]receiverEndianWindow)
			}
			out[n] = receiverEndianWindow{v, buf, off, width}
		}
		return true
	})
	if len(out) != 0 && !byteHeaderDoesNotEscape(e.p, f.Body, v) {
		return nil
	}
	return out
}

func (e Emitter) emitReceiverEndianRead(n *ast.CallExpr, endian string) string {
	w, ok := e.receiverEndianReads[n]
	if !ok || w.width == receiverByteScan {
		return ""
	}
	receiver := e.object(w.receiver, w.receiver.Name())
	// One existing record .with catches a nil receiver before the offset,
	// then check the signed low bound and the visible (not capacity) suffix
	// before borrowing the bytes. No source evaluation runs under either
	// borrow. The original cursor write is still emitted separately.
	return fmt.Sprintf("%s.with(|_g_word_row| { let _g_word_src = &_g_word_row.%s; "+
		"let _g_word_lo = usize::try_from(_g_word_row.%s).expect(\"slice bound out of range\"); "+
		"let _g_word_len = _g_word_src.len() as usize; "+
		"assert!(_g_word_lo <= _g_word_len, \"slice bounds out of range\"); "+
		"assert!(_g_word_len - _g_word_lo >= %d, \"assertion failed: src.len() >= %d\"); "+
		"_g_word_src.with_values(|_g_word_bytes| { "+
		"u%d::from_%s_bytes(_g_word_bytes[_g_word_lo.._g_word_lo+%d].try_into().expect(\"checked endian width\")) }) })",
		receiver, name(w.buffer.Name()), name(w.offset.Name()), w.width, w.width, 8*w.width, endian, w.width)
}
