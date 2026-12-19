package compiler

import (
	"go/ast"
	"go/types"
)

// The measured sites write to a byte-slice field or its window. Keep other
// destinations (notably fixed array fields) on the unchanged generic path.
func (e Emitter) byteFieldCopyDestination(dst ast.Expr) bool {
	x := ast.Unparen(dst)
	if view, ok := x.(*ast.SliceExpr); ok {
		x = ast.Unparen(view.X)
	}
	s, ok := x.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	sel := e.p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.FieldVal {
		return false
	}
	t, ok := types.Unalias(sel.Obj().Type()).(*types.Slice)
	return ok && types.Identical(t.Elem(), types.Typ[types.Uint8])
}

// Byte elements have no reference identity or custom clone behavior. A single
// borrow of a shared allocation implements overlapping Go copy as a memmove.
const overlapByteCopyRuntime = `
impl Slice<u8> {
    #[inline(never)]
    pub fn copy_bytes_from(&self,other:Self)->i64 {
        let n=self.len.min(other.len);
        if n==0 {return 0}
        let dst=self.store.as_ref().unwrap();
        let src=other.store.as_ref().unwrap();
        if Rc::ptr_eq(dst,src) {
            if self.off!=other.off {
                dst.borrow_mut().copy_within(other.off..other.off+n,self.off);
            }
        } else {
            let vals=src.borrow();
            dst.borrow_mut()[self.off..self.off+n].clone_from_slice(&vals[other.off..other.off+n]);
        }
        n as i64
    }
}
`
