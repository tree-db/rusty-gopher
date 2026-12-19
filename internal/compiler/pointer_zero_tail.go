package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The direct pointer-field read comes before the length check in
// p.field = append(p.field, make([]byte, n)...). The fresh temporary is
// unobservable, but its length panic must stay. Do not admit calls,
// another pointer, or observable aliases to the zero tail.
func (e Emitter) pointerZeroTailMake(a *ast.AssignStmt) *ast.CallExpr {
	if a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	field, ok := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
	if !ok || !goBytes(e.p.Info.TypeOf(field)) {
		return nil
	}
	p := e.p.Info.Selections[field]
	if p == nil || p.Kind() != types.FieldVal || len(p.Index()) != 1 || !p.Indirect() {
		return nil
	}
	base, ok := ast.Unparen(field.X).(*ast.Ident)
	if !ok || !e.zeroTailLocal(base) {
		return nil
	}
	grow, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if !ok || !e.exactZeroTailBuiltin(grow, "append", true) {
		return nil
	}
	from, ok := ast.Unparen(grow.Args[0]).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	q := e.p.Info.Selections[from]
	if q == nil || q.Kind() != types.FieldVal || len(q.Index()) != 1 || q.Obj() != p.Obj() {
		return nil
	}
	read, ok := ast.Unparen(from.X).(*ast.Ident)
	if !ok || e.p.Info.ObjectOf(read) != e.p.Info.ObjectOf(base) {
		return nil
	}
	tail, ok := ast.Unparen(grow.Args[1]).(*ast.CallExpr)
	if !ok || !e.exactZeroTailBuiltin(tail, "make", false) || !goBytes(e.p.Info.TypeOf(tail)) || !e.quietZeroTailLength(tail.Args[1]) {
		return nil
	}
	return tail
}

func (e Emitter) zeroTailLocal(id *ast.Ident) bool {
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope()
}

func (e Emitter) exactZeroTailBuiltin(call *ast.CallExpr, name string, spread bool) bool {
	id, ok := call.Fun.(*ast.Ident)
	return ok && e.p.Info.Uses[id] == types.Universe.Lookup(name) && len(call.Args) == 2 && call.Ellipsis.IsValid() == spread
}

// Only constants, local integers, local slice length and wrapping +/−.
func (e Emitter) quietZeroTailLength(x ast.Expr) bool {
	if tv := e.p.Info.Types[x]; tv.Value != nil {
		return true
	}
	switch v := ast.Unparen(x).(type) {
	case *ast.Ident:
		return e.zeroTailLocal(v)
	case *ast.BinaryExpr:
		return (v.Op == token.ADD || v.Op == token.SUB) && e.quietZeroTailLength(v.X) && e.quietZeroTailLength(v.Y)
	case *ast.CallExpr:
		f, ok := v.Fun.(*ast.Ident)
		if ok && e.p.Info.Uses[f] == types.Universe.Lookup("len") && len(v.Args) == 1 && !v.Ellipsis.IsValid() {
			if id, ok := ast.Unparen(v.Args[0]).(*ast.Ident); ok && e.zeroTailLocal(id) {
				_, ok := e.p.Info.TypeOf(id).Underlying().(*types.Slice)
				return ok
			}
		}
	}
	return false
}

func (c *Compiler) collectPointerZeroTailMakes() {
	if c.heapClasses == "" {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if a, ok := n.(*ast.AssignStmt); ok {
					if tail := e.pointerZeroTailMake(a); tail != nil {
						if c.pointerZeroTailMakes == nil {
							c.pointerZeroTailMakes = map[*ast.CallExpr]bool{}
						}
						c.pointerZeroTailMakes[tail] = true
					}
				}
				return true
			})
		}
	}
}

// Go 1.26.3's Linux/amd64 compiler extends and zeroes the destination
// rather than allocating a temporary for append(x, make([]byte,n)...).
// Preserve its separate makeslice length and growslice length panics.
// The scoped append uses the same pinned heap-growth policy as before.
const pointerZeroTailRuntime = `
impl Slice<u8> {
    pub(crate) fn append_zero_tail(mut self, added: i64) -> Self {
        const MAX_GO_ALLOC: u64 = 1u64 << 48;
        assert!(added >= 0, "makeslice: len out of range");
        if added == 0 { return self; }

        let new_len = (self.len as u64).checked_add(added as u64)
            .filter(|&n| n <= MAX_GO_ALLOC)
            .and_then(|n| usize::try_from(n).ok())
            .expect("growslice: len out of range");
        if new_len <= self.cap {
            self.store.as_ref().unwrap().borrow_mut()[self.off + self.len..self.off + new_len].fill(0);
            self.len = new_len;
            return self;
        }

        let cap = go_heap_cap(new_len, self.cap, 1, false);
        assert!((cap as u64) <= MAX_GO_ALLOC, "growslice: len out of range");
        let mut dst = vec![0u8; cap];
        if self.len > 0 {
            dst[..self.len].copy_from_slice(&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.len]);
        }
        Self { store:Some(Rc::new(RefCell::new(dst))), off:0, len:new_len, cap }
    }
}
`
