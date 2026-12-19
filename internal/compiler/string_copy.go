package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Recognize only the predeclared byte-slice/string form. Other slice
// copies and user functions named copy retain their existing lowering.
func stringCopyDestination(p *Package, n *ast.CallExpr) types.Type {
	if len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return nil
	}
	id, ok := ast.Unparen(n.Fun).(*ast.Ident)
	if !ok || id.Name != "copy" || p.Info.Uses[id] != types.Universe.Lookup("copy") || !goStr(p.Info.TypeOf(n.Args[1])) {
		return nil
	}
	dst := p.Info.TypeOf(n.Args[0])
	if dst != nil {
		if s, ok := dst.Underlying().(*types.Slice); ok && types.Identical(s.Elem(), types.Typ[types.Byte]) {
			return dst
		}
	}
	return nil
}

func (e Emitter) stringCopy(n *ast.CallExpr, dst types.Type) string {
	if e.sliceType(dst, n) == nil {
		e.reject(n, "copy from string requires a supported byte slice destination")
	}
	e.checkSiblingTrapOrder(n.Args, "string copy operands mix calls with potentially trapping operands")
	e.c.usesStringCopy = true
	out := "{ let _g_copy_dst = " + e.eval(n.Args[0], dst) + "; "
	if v := e.p.Info.Types[n.Args[1]].Value; v != nil && v.Kind() == constant.String {
		// Typed constants need neither a mutable byte slice temporary nor
		// a separately allocated Str. The literal retains all raw bytes.
		return out + "_g_copy_dst.copy_string_bytes(" + rustByteLiteral(constant.StringVal(v)) + ") }"
	}
	// Finish staging the source before borrowing the destination backing.
	// A source call may mutate or rebind the original destination.
	return out + "let _g_copy_src = " + e.eval(n.Args[1], nil) + "; _g_copy_dst.copy_string_bytes(_g_copy_src.bytes()) }"
}

const stringCopyRuntime = `
impl Slice<u8> {
    pub fn copy_string_bytes(&self, source: &[u8]) -> i64 {
        let count = self.len.min(source.len());
        if count == 0 { return 0; }
        let mut dst = self.store.as_ref().unwrap().borrow_mut();
        dst[self.off..self.off+count].copy_from_slice(&source[..count]);
        count as i64
    }
}
`
