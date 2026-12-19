package compiler

import "go/ast"

// Escaping returned rune-derived bytes have the heap size-class capacity
// under the separately pinned no-inline toolchain profile. Inlining may
// remove that escape. Restrict the proof to the direct single return
// expression in an ordinary function, not arbitrary code using capacity.
func (c *Compiler) collectReturnedRuneBytes() {
	if !c.heapNoInline {
		return
	}
	c.returnedRuneBytes = make(map[*ast.CallExpr]ast.Expr)
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Body == nil {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.FuncLit:
						return false
					case *ast.ReturnStmt:
						if len(x.Results) != 1 {
							return false
						}
						out, ok := ast.Unparen(x.Results[0]).(*ast.CallExpr)
						if !ok || len(out.Args) != 1 || !p.Info.Types[out.Fun].IsType() || !goBytes(p.Info.TypeOf(out)) {
							return false
						}
						inner, ok := ast.Unparen(out.Args[0]).(*ast.CallExpr)
						if ok {
							if input := runeSnapshotInput(p, inner); input != nil {
								c.returnedRuneBytes[out] = input
							}
						}
						return false
					}
					return true
				})
			}
		}
	}
}

const returnedRuneBytesRuntime = `
pub(crate) fn returned_rune_bytes(input: Slice<i32>) -> Slice<u8> {
    input.with_values(|runes| {
        let len=crate::go_string::rune_byte_len(runes);
        // For an escaping rawbyteslice the allocation has no pointer scan
        // header and uses the same pinned size-class rounding as cap=0 growth.
        let cap=go_heap_cap(len, 0, 1, false);
        let mut dst=Vec::with_capacity(cap);
        crate::go_string::append_rune_bytes(runes, &mut dst);
        // Spare capacity is observable on Go reslicing and is zero-filled.
        dst.resize(cap, 0);
        Slice {store: Some(Rc::new(RefCell::new(dst))), off:0, len, cap}
    })
}
`
