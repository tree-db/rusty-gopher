package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// Return a side-effect-free stock byte needle. Dynamic arguments retain the
// ordinary lowering: they may observe or mutate the receiver between operands.
func (e Emitter) exactReceiverByteNeedle(n *ast.CallExpr) (uint64, bool) {
	if len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return 0, false
	}
	f := e.c.standardBytesFunc(e.p, n)
	if f == nil || f.Name() != "IndexByte" || f.Pkg().Scope().Lookup("IndexByte") != f {
		return 0, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Typ[types.Byte])) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Byte]) || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return 0, false
	}
	v := e.p.Info.Types[ast.Unparen(n.Args[1])].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	key, ok := constant.Uint64Val(v)
	return key, ok && key <= 255
}

func (e Emitter) emitReceiverIndexByte(n *ast.CallExpr) string {
	w, ok := e.receiverEndianReads[n]
	if !ok || w.width != receiverByteScan {
		return ""
	}
	key, ok := e.exactReceiverByteNeedle(n)
	if !ok {
		return ""
	}
	e.c.usesStd, e.c.usesSlice, e.c.usesByteIndexByte, e.c.usesReceiverIndexByte = true, true, true, true
	// The row is read once, before checking the start and before borrowing the
	// visible suffix. No Go operand or cursor write runs while bytes are borrowed.
	return fmt.Sprintf("%s.with(|_g_byte_row| { let _g_byte_src = &_g_byte_row.%s; "+
		"let _g_byte_lo = usize::try_from(_g_byte_row.%s).expect(\"slice bound out of range\"); "+
		"assert!(_g_byte_lo <= _g_byte_src.len() as usize, \"slice bounds out of range\"); "+
		"_g_byte_src.with_values(|_g_byte_values| crate::go_std::index_byte_values(&_g_byte_values[_g_byte_lo..], %du8)) })",
		e.object(w.receiver, w.receiver.Name()), name(w.buffer.Name()), name(w.offset.Name()), key)
}

// Split out the body of the exact same pinned word scanner only in builds
// that need a borrowed suffix. Unrelated generated runtime files stay equal.
func receiverIndexByteRuntime() string {
	const oldHead = `pub fn index_byte(src: Slice<u8>, key: u8) -> i64 {
    src.with_values(|bytes| {
`
	const newHead = `pub fn index_byte(src: Slice<u8>, key: u8) -> i64 {
    src.with_values(|bytes| index_byte_values(bytes, key))
}

pub(crate) fn index_byte_values(bytes: &[u8], key: u8) -> i64 {
`
	const end = "    })\n}\n\n#[inline(never)]"
	if strings.Count(wordIndexByteRuntime, oldHead) != 1 || strings.Count(wordIndexByteRuntime, end) != 1 {
		panic("unexpected word IndexByte runtime layout")
	}
	body := strings.Replace(wordIndexByteRuntime, oldHead, newHead, 1)
	return strings.Replace(body, end, "}\n\n#[inline(never)]", 1)
}
