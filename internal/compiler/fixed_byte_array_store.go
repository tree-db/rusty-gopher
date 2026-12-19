package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type fixedByteStore struct {
	target       ast.Expr
	array        *types.Array
	unsafeHeader bool
}

// Admit only a one-statement physical store. Do not expose the converted
// pointer as a Rust value or broaden plain array pointer lowering.
func detectFixedByteStore(p *Package, s *ast.AssignStmt) *fixedByteStore {
	if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil
	}
	deref, ok := ast.Unparen(s.Lhs[0]).(*ast.StarExpr)
	if !ok {
		return nil
	}
	call, ok := ast.Unparen(deref.X).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() || !p.Info.Types[call.Fun].IsType() {
		return nil
	}
	a := fixedArrayPointer(p.Info.TypeOf(call))
	if a == nil || a.Len() > 64 || !types.Identical(a.Elem(), types.Typ[types.Byte]) ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), types.NewSlice(types.Typ[types.Byte])) ||
		!types.Identical(p.Info.TypeOf(s.Rhs[0]), a) {
		return nil
	}
	return &fixedByteStore{target: call.Args[0], array: a}
}

func (c *Compiler) collectFixedByteArrayStores() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		headers := map[*types.Var][]*fixedByteStore{}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if s, ok := n.(*ast.AssignStmt); ok {
					if store := detectFixedByteStore(p, s); store != nil {
						if c.fixedByteArrayStores == nil {
							c.fixedByteArrayStores = map[*ast.AssignStmt]*fixedByteStore{}
						}
						c.fixedByteArrayStores[s] = store
						if id, ok := ast.Unparen(store.target).(*ast.Ident); ok {
							if v, ok := p.Info.ObjectOf(id).(*types.Var); ok {
								headers[v] = append(headers[v], store)
							}
						}
					}
				}
				return true
			})
		}
		if len(headers) == 0 {
			continue
		}
		mark := func(x ast.Expr) {
			if id, ok := ast.Unparen(x).(*ast.Ident); ok {
				if v, ok := p.Info.ObjectOf(id).(*types.Var); ok {
					for _, store := range headers[v] {
						store.unsafeHeader = true
					}
				}
			}
		}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.UnaryExpr:
					if x.Op == token.AND {
						mark(x.X)
					}
				case *ast.FuncLit:
					// A captured or closure-local header is not needed
					// for this scoped store. Do not prove its rebinding.
					ast.Inspect(x.Body, func(inside ast.Node) bool {
						if id, ok := inside.(*ast.Ident); ok {
							mark(id)
						}
						return true
					})
					return false
				}
				return true
			})
		}
	}
}

func (e Emitter) fixedByteStoreHost(store *fixedByteStore) bool {
	switch x := ast.Unparen(store.target).(type) {
	case *ast.Ident:
		v, ok := e.p.Info.ObjectOf(x).(*types.Var)
		return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() &&
			!store.unsafeHeader && e.slotVar(x) == nil
	case *ast.CallExpr:
		var fn *types.Func
		switch f := ast.Unparen(x.Fun).(type) {
		case *ast.Ident:
			fn, _ = e.p.Info.ObjectOf(f).(*types.Func)
		case *ast.SelectorExpr:
			if e.p.Info.Selections[f] == nil {
				fn, _ = e.p.Info.ObjectOf(f.Sel).(*types.Func)
			}
		}
		// An ordinary explicit call produces its value before the next
		// lexical call. Do not conflate a cast, builtin, method receiver
		// or dynamic callable with that evaluation step.
		return fn != nil && fn.Pkg() != nil && fn.Parent() == fn.Pkg().Scope() && e.c.pkgs[fn.Pkg().Path()] != nil
	}
	return false
}

func (e Emitter) fixedByteArrayStore(s *ast.AssignStmt, store *fixedByteStore) string {
	if e.genericName != "" {
		e.reject(s, "fixed byte-array stores are not admitted inside generic specializations")
	}
	// Go can defer a plain field load until after an effectful RHS.
	// Only stage an unredirectable local binding or a lexical call result.
	if !e.fixedByteStoreHost(store) {
		e.reject(store.target, "fixed byte-array store requires an unaddressed local slice header or a direct compiled Go call")
	}
	// The slice-to-array-pointer conversion bounds check is part of the
	// commit, not a sibling of the RHS. An actually trapping expression
	// used to obtain the slice is still treated as an evaluated operand.
	e.checkSiblingTrapOrder([]ast.Expr{store.target, s.Rhs[0]},
		"fixed byte-array store mixes calls with potentially trapping operands")
	dst := e.eval(store.target, nil)
	rhs := e.eval(s.Rhs[0], store.array)
	e.c.usesSlice = true
	e.c.usesFixedByteArrayStore = true
	return fmt.Sprintf("{ let _g_fixed_dst = %s; let _g_fixed_rhs: [u8; %d] = %s; _g_fixed_dst.store_fixed_byte_array(_g_fixed_rhs); }\n",
		dst, store.array.Len(), rhs)
}

const fixedByteArrayStoreRuntime = `
#[derive(Debug)]
pub struct SliceArrayBounds {
    pub len: usize,
    pub array_len: usize,
}

impl std::fmt::Display for SliceArrayBounds {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "runtime error: cannot convert slice with length {} to array or pointer to array with length {}", self.len, self.array_len)
    }
}
impl std::error::Error for SliceArrayBounds {}

impl Slice<u8> {
    pub(crate) fn store_fixed_byte_array<const N: usize>(&self, value: [u8; N]) {
        // The lowering passes only positive fixed widths up to 64. Check
        // the saved length, never capacity; no writes on failure.
        if self.len < N {
            std::panic::panic_any(SliceArrayBounds {len: self.len, array_len: N});
        }
        let mut bytes = self.store.as_ref().unwrap().borrow_mut();
        bytes[self.off..self.off+N].copy_from_slice(&value);
    }
}
`
