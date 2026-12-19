package main

import (
	"go/ast"
	"go/constant"
	"go/types"
)

const nativeByteTrimFeature = "native live byte trim adapters"

func nativeByteTrimPredicate(t types.Type) bool {
	if t == nil {
		return false
	}
	sig, ok := types.Unalias(t).(*types.Signature)
	return ok && sig.Recv() == nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.Rune]) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
}

func nativeByteTrimFunc(f *types.Func, call *ast.CallExpr) bool {
	if f == nil || f.Pkg().Scope().Lookup(f.Name()) != f || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!goBytes(sig.Params().At(0).Type()) || !goBytes(sig.Results().At(0).Type()) {
		return false
	}
	switch f.Name() {
	case "TrimRightFunc":
		return nativeByteTrimPredicate(sig.Params().At(1).Type())
	case "TrimLeft":
		return types.Identical(sig.Params().At(1).Type(), types.Typ[types.String])
	}
	return false
}

func (c *Compiler) collectNativeByteTrimOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.nativeByteTrimOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && nativeByteTrimFunc(c.standardBytesFunc(p, call), call) {
					c.nativeByteTrimOrder = true
					return false
				}
				return true
			})
			if c.nativeByteTrimOrder {
				return
			}
		}
	}
}

func (e Emitter) emitNativeByteTrim(n *ast.CallExpr, f *types.Func) string {
	if !nativeByteTrimFunc(f, n) || !e.c.nativeByteTrimOrder {
		e.reject(n, "byte trim requires an exact standard-library call")
	}
	src := n.Args[0]
	if !e.nilLiteral(src) && !goBytes(types.Unalias(e.p.Info.TypeOf(src))) {
		e.reject(src, "byte trim requires an unnamed []byte argument or nil")
	}
	// A return can expose the capacity and mutate shared backing. This is
	// intentionally NOT a noteByteContentsArgument use or a read-only copy.
	byteSlice := types.NewSlice(types.Typ[types.Byte])
	var name, right string
	if f.Name() == "TrimRightFunc" {
		id, ok := ast.Unparen(n.Args[1]).(*ast.Ident)
		if !ok {
			e.reject(n.Args[1], "bytes.TrimRightFunc requires a direct private Go rune predicate")
		}
		fn, ok := e.p.Info.Uses[id].(*types.Func)
		if !ok || fn.Exported() || fn.Pkg() != e.p.Type || e.p.Type.Scope().Lookup(id.Name) != fn ||
			!nativeByteTrimPredicate(fn.Type()) {
			e.reject(n.Args[1], "bytes.TrimRightFunc requires a direct private Go rune predicate")
		}
		e.c.byteEdits |= byteTrimRightFunc
		name, right = "trim_right_func_bytes", e.object(fn, fn.Name())
	} else {
		t := e.p.Info.Types[n.Args[1]].Value
		if t == nil || t.Kind() != constant.String {
			e.reject(n.Args[1], "bytes.TrimLeft requires a literal or named constant string cutset")
		}
		e.c.byteEdits |= byteTrimLeft
		name, right = "trim_left_bytes", e.eval(n.Args[1], types.Typ[types.String])
	}
	e.checkSiblingTrapOrder(n.Args, nativeByteTrimFeature+" arguments mix calls with potentially trapping operands")
	e.c.usesStd, e.c.usesSlice = true, true
	return "crate::go_std::" + name + "(" + e.eval(src, byteSlice) + ", " + right + ")"
}

const trimRightFuncBytesRuntime = `
pub fn trim_right_func_bytes(src: Slice<u8>, mut discard: impl FnMut(i32) -> bool) -> Slice<u8> {
    let mut end = src.len() as usize;
    while end > 0 {
        let (r, width) = src.with_values(|raw| decode_last(&raw[..end]));
        end -= width as usize;
        // A Go callback may mutate the caller's backing. No RefCell
        // borrow survives the invocation, even if the next step panics.
        if !discard(r) {
            // Go TrimRightFunc does a fresh forward decode here; it
            // need not have the same width as the pre-callback rune.
            let live_width = src.with_values(|raw| crate::go_string::raw_rune(&raw[end..]).1);
            return src.view(None, Some(end + live_width), None);
        }
    }
    // Preserve nil, cap and backing even when keeping zero bytes.
    src.view(None, Some(0), None)
}
`

const trimLeftBytesRuntime = `
pub fn trim_left_bytes(src: Slice<u8>, cutset: Str) -> Slice<u8> {
    if src.len() == 0 { return Slice::default(); }
    if cutset.len() == 0 { return src; }
    let start = src.with_values(|raw| {
        let mut start = 0;
        while start < raw.len() {
            let (r, width) = crate::go_string::raw_rune(&raw[start..]);
            if !cutset.char_indices().any(|(_, q)| q == r) { break; }
            start += width;
        }
        start
    });
    // Unlike TrimRightFunc, even a nonnil empty result here is nil in Go.
    if start == src.len() as usize { Slice::default() }
    else { src.view(Some(start), None, None) }
}
`
