package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type terminalByteAppendPlan struct {
	call *ast.CallExpr
	buf  *types.Var
}

// Own the original by-value header only within this one exact terminal
// expression. Other Go headers still point to the same backing array;
// runtime uniqueness, not the source proof, distinguishes those cases.
func planTerminalByteAppend(p *Package, f *ast.FuncDecl, sig *types.Signature, slots map[*types.Var]bool) *terminalByteAppendPlan {
	if f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || len(f.Body.List) != 1 ||
		sig.Variadic() || sig.Params().Len() == 0 || sig.Results().Len() != 1 {
		return nil
	}
	slice := types.NewSlice(types.Typ[types.Byte])
	buf := sig.Params().At(0)
	if buf.Name() == "" || buf.Name() == "_" || slots[buf] || !types.Identical(buf.Type(), slice) ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), slice) {
		return nil
	}
	r, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return nil
	}
	call, ok := ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) < 2 || len(call.Args) > 17 ||
		!types.Identical(p.Info.TypeOf(call), slice) {
		return nil
	}
	fn, direct := call.Fun.(*ast.Ident)
	id, local := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !direct || !local || p.Info.Uses[fn] != types.Universe.Lookup("append") || p.Info.Uses[id] != buf {
		return nil
	}
	formals := make(map[*types.Var]bool)
	for i := 1; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if !slots[v] {
			formals[v] = true
		}
	}
	shifted := false
	for _, a := range call.Args[1:] {
		ok, shift := terminalByteOperand(p, a, formals)
		if !ok {
			return nil
		}
		shifted = shifted || shift
	}
	if !shifted {
		return nil // leave ordinary scalar/constant appends on their established path
	}
	return &terminalByteAppendPlan{call, buf}
}

func terminalUnsignedFormal(p *Package, x ast.Expr, formals map[*types.Var]bool) int64 {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return 0
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	if !formals[v] {
		return 0
	}
	b, ok := types.Unalias(v.Type()).(*types.Basic)
	if !ok {
		return 0
	}
	switch b.Kind() {
	case types.Uint8:
		return 8
	case types.Uint16:
		return 16
	case types.Uint32:
		return 32
	case types.Uint64:
		return 64
	}
	return 0
}

func terminalByteOperand(p *Package, x ast.Expr, formals map[*types.Var]bool) (pure, shifted bool) {
	if v := p.Info.Types[x].Value; v != nil && v.Kind() == constant.Int {
		if n, ok := constant.Int64Val(v); ok && n >= 0 && n <= 255 {
			return true, false
		}
		return false, false
	}
	if terminalUnsignedFormal(p, x, formals) == 8 {
		return true, false
	}
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || !p.Info.Types[c.Fun].IsType() || !types.Identical(p.Info.TypeOf(c), types.Typ[types.Byte]) ||
		c.Ellipsis.IsValid() || len(c.Args) != 1 {
		return false, false
	}
	value := c.Args[0]
	if terminalUnsignedFormal(p, value, formals) != 0 {
		return true, false
	}
	s, ok := ast.Unparen(value).(*ast.BinaryExpr)
	if !ok || s.Op != token.SHR {
		return false, false
	}
	width := terminalUnsignedFormal(p, s.X, formals)
	if width == 0 {
		return false, false
	}
	v := p.Info.Types[s.Y].Value
	if v == nil || v.Kind() != constant.Int {
		return false, false
	}
	n, ok := constant.Int64Val(v)
	return ok && n >= 0 && n < width, ok && n > 0 && n < width
}

// All borrowed and Vec append adapters keep their original code and
// allocation paths. Only the proved terminal packing emitter calls this.
const terminalByteAppendRuntime = `
impl Slice<u8> {
    #[inline(always)]
    pub(crate) fn append_terminal_bytes(mut self, values: &[u8]) -> Self {
        if values.is_empty() { return self; }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        if new_len <= self.cap {
            self.store.as_ref().unwrap().borrow_mut()[self.off+self.len..self.off+new_len].copy_from_slice(values);
            self.len = new_len;
            return self;
        }
        self.grow_terminal_bytes(values, new_len)
    }

    #[inline(never)]
    fn grow_terminal_bytes(mut self, values: &[u8], new_len: usize) -> Self {
        if self.off == 0 {
            if let Some(cell) = self.store.as_mut().and_then(Rc::get_mut) {
                let dst = cell.get_mut();
                if dst.len() == self.cap {
                    // The last header owns the full backing. Keep exactly
                    // Go's visible rounded capacity regardless of Vec's
                    // allocation details; do not retain old spare values.
                    let cap = go_heap_cap(new_len, self.cap, 1, false);
                    dst.truncate(self.len);
                    dst.reserve_exact(cap - self.len);
                    dst.resize(cap, 0);
                    dst[self.len..new_len].copy_from_slice(values);
                    self.len = new_len;
                    self.cap = cap;
                    return self;
                }
            }
        }
        self.grow_borrowed_values(values, 1, false, new_len)
    }
}
`
