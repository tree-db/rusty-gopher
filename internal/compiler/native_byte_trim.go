package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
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

// Prove a private string global initialized by a Go constant cannot be
// changed through any ordinary assignment or alias in the selected graph.
// This permits its ordinary typed global read, not evaluating a runtime
// function, eliding initialization, or replacing the argument with source text.
func (e Emitter) proveNativeTrimCutset(v *types.Var) bool {
	if v == nil || v.Pkg() != e.p.Type || v.Exported() ||
		!types.Identical(v.Type(), types.Typ[types.String]) {
		return false
	}
	initialized := false
	for _, f := range e.p.Files {
		for _, decl := range f.Decls {
			g, ok := decl.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, raw := range g.Specs {
				s := raw.(*ast.ValueSpec)
				if len(s.Names) == 1 && len(s.Values) == 1 && e.p.Info.Defs[s.Names[0]] == v {
					x := e.p.Info.Types[s.Values[0]].Value
					initialized = x != nil && x.Kind() == constant.String
				}
			}
		}
	}
	if !initialized {
		return false
	}
	target := func(x ast.Expr) bool {
		id, ok := ast.Unparen(x).(*ast.Ident)
		return ok && e.p.Info.Uses[id] == v
	}
	for _, f := range e.p.Files {
		writes := false
		ast.Inspect(f, func(n ast.Node) bool {
			if writes {
				return false
			}
			switch a := n.(type) {
			case *ast.AssignStmt:
				for _, x := range a.Lhs {
					writes = writes || target(x)
				}
			case *ast.RangeStmt:
				if a.Tok == token.ASSIGN {
					writes = a.Key != nil && target(a.Key) || a.Value != nil && target(a.Value)
				}
			case *ast.UnaryExpr:
				writes = a.Op == token.AND && target(a.X)
			}
			return !writes
		})
		if writes {
			return false
		}
	}
	return true
}

func (c *Compiler) collectNativeByteTrimOrder() {
	// A linker alias can name private storage without a typed Go use.
	// Keep original constant cutsets available even in such a graph.
	closed := true
	for _, key := range c.keys() {
		for _, f := range c.pkgs[key].Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					closed = closed && !strings.HasPrefix(comment.Text, "//go:linkname")
				}
			}
		}
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if f := c.standardBytesFunc(p, call); nativeByteTrimFunc(f, call) {
						c.nativeByteTrimOrder = true
						if closed && f.Name() == "TrimLeft" {
							x := call.Args[1]
							if v := e.globalVar(x); v != nil {
								if c.nativeByteTrimCutsets == nil {
									c.nativeByteTrimCutsets = map[*types.Var]bool{}
								}
								if _, done := c.nativeByteTrimCutsets[v]; !done {
									c.nativeByteTrimCutsets[v] = e.proveNativeTrimCutset(v)
								}
							}
						}
					}
				}
				return true
			})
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
		if (t == nil || t.Kind() != constant.String) && !e.c.nativeByteTrimCutsets[e.globalVar(n.Args[1])] {
			e.reject(n.Args[1], "bytes.TrimLeft requires a string constant or a proved private read-only global cutset")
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
