package compiler

import "go/ast"

const slicesClipProfile = "go2rust-slices-clip-profile.json"

func (e Emitter) emitSlicesClip(call *ast.CallExpr) string {
	seq := e.c.stockIntSliceEndomorphism(e.p, call, "Clip")
	if seq == nil || e.genericName != "" || !e.c.orderedSliceReadOrder || e.sliceType(seq, call) == nil {
		e.reject(call, "slices.Clip requires an ordinary exact []int direct call")
	}
	e.c.recordPinnedIntSlicesProfile(slicesClipProfile, "slices-clip-profile")
	e.c.usesSlice = true
	// The stock full slice expression sets max to len and leaves the
	// backing, offset, length and nil status alone. Evaluate the argument
	// once before reading its header; never snapshot any elements.
	return "{ let _g_clip_header = " + e.eval(call.Args[0], seq) +
		"; _g_clip_header.view(None, None, Some(_g_clip_header.len() as usize)) }"
}
