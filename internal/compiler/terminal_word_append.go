package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// A by-value slice parameter can be moved into a terminal one-or-two-word
// encoder when all its uses are the input of such a return. Do not treat a
// Rust-owned header as proof that the caller has no other Go alias.
func planTerminalWordAppends(p *Package, f *ast.FuncDecl, sig *types.Signature, slots map[*types.Var]bool) map[*ast.CallExpr]*types.Var {
	if f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || sig.Variadic() ||
		sig.Params().Len() == 0 || sig.Results().Len() != 1 {
		return nil
	}
	word := types.Typ[types.Uint16]
	slice := types.NewSlice(word)
	buf := sig.Params().At(0)
	if buf.Name() == "" || buf.Name() == "_" || slots[buf] || !types.Identical(buf.Type(), slice) ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), slice) {
		return nil
	}
	if _, ok := buf.Type().(*types.Slice); !ok {
		return nil
	}
	info := p.Info
	calls := map[*ast.CallExpr]*types.Var{}
	allowed := map[*ast.Ident]bool{}
	pure := func(x ast.Expr) bool {
		if v := info.Types[x].Value; v != nil {
			if v.Kind() != constant.Int {
				return false
			}
			n, ok := constant.Uint64Val(v)
			return ok && n <= 65535
		}
		typ := types.Type(word)
		if cv, ok := ast.Unparen(x).(*ast.CallExpr); ok {
			if cv.Ellipsis.IsValid() || len(cv.Args) != 1 || !info.Types[cv.Fun].IsType() ||
				!types.Identical(info.TypeOf(cv), word) {
				return false
			}
			x = cv.Args[0]
			typ = types.Typ[types.Int32] // rune included; no implicit effects or truncation check
		}
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return false
		}
		v, _ := info.Uses[id].(*types.Var)
		return v != nil && !slots[v] && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() &&
			types.Identical(v.Type(), typ)
	}
	valid, one, two := true, false, false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			valid = false
			return false
		case *ast.ReturnStmt:
			if len(x.Results) != 1 {
				return true
			}
			call, ok := ast.Unparen(x.Results[0]).(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() || len(call.Args) < 2 || len(call.Args) > 3 ||
				!types.Identical(info.TypeOf(call), slice) {
				return true
			}
			fn, direct := call.Fun.(*ast.Ident)
			id, local := ast.Unparen(call.Args[0]).(*ast.Ident)
			if !direct || !local || info.Uses[fn] != types.Universe.Lookup("append") || info.Uses[id] != buf {
				return true
			}
			for _, arg := range call.Args[1:] {
				if !pure(arg) {
					return true // this receiver use will block the entire move plan
				}
			}
			calls[call], allowed[id] = buf, true
			one, two = one || len(call.Args) == 2, two || len(call.Args) == 3
		}
		return true
	})
	if !valid || !one || !two {
		return nil // the narrow mixed-width encoder; don't change isolated scalar writes
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == buf && !allowed[id] {
			valid = false
		}
		return valid
	})
	if valid {
		return calls
	}
	return nil
}

// No heap-only staging array. Same Go cap rounding/alias behavior as
// append_borrowed_values(..., 2, false); only allocation storage is reused
// when Rust really owns the full old header and its backing.
const terminalWordAppendRuntime = `
impl Slice<u16> {
    #[inline(always)]
    pub(crate) fn append_terminal_words(mut self, values: &[u16]) -> Self {
        if values.is_empty() { return self; }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        if new_len <= self.cap {
            self.store.as_ref().unwrap().borrow_mut()[self.off+self.len..self.off+new_len].copy_from_slice(values);
            self.len = new_len;
            return self;
        }
        // A subview with a nonzero offset cannot reuse its backing here.
        // Avoid an extra out-of-line call before the ordinary copy grow.
        if self.off != 0 {
            return self.grow_borrowed_values(values, 2, false, new_len);
        }
        self.grow_terminal_words(values, new_len)
    }

    #[inline(never)]
    fn grow_terminal_words(mut self, values: &[u16], new_len: usize) -> Self {
        debug_assert_eq!(self.off, 0);
        if let Some(cell) = self.store.as_mut().and_then(Rc::get_mut) {
            let dst = cell.get_mut();
            if dst.len() == self.cap {
                let cap = go_heap_cap(new_len, self.cap, 2, false);
                // Native Vec's allocation capacity is private; the Go
                // length/cap and cleared spare/widened tail stay exact.
                dst.truncate(self.len);
                dst.reserve_exact(cap - self.len);
                dst.resize(cap, 0);
                dst[self.len..new_len].copy_from_slice(values);
                self.len = new_len;
                self.cap = cap;
                return self;
            }
        }
        self.grow_borrowed_values(values, 2, false, new_len)
    }
}
`
