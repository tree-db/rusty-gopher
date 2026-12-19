package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Don't predict the capacity of a stock Go append. Instead, prove that
// each selected byte slice is a fresh private owner and its capacity and
// backing identity are unavailable to the rest of the source program.
func (c *Compiler) collectPrivateByteAppends() {
	if c.heapClasses != "" {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				fn, ok := raw.(*ast.FuncDecl)
				if !ok || fn.Body == nil || p.externalInitDecls[fn] {
					continue
				}
				obj, ok := p.Info.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := obj.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
					continue
				}
				c.collectPrivateByteAppendBody(p, fn.Body)
			}
		}
	}
}

func (c *Compiler) collectPrivateByteAppendBody(p *Package, body *ast.BlockStmt) {
	info := p.Info
	object := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	builtin := func(call *ast.CallExpr, name string) bool {
		id, _ := ast.Unparen(call.Fun).(*ast.Ident)
		return info.ObjectOf(id) == types.Universe.Lookup(name)
	}
	stringTail := func(x ast.Expr) bool {
		b, _ := types.Unalias(info.TypeOf(x)).(*types.Basic)
		return b != nil && b.Info()&types.IsString != 0
	}

	seeds := map[*types.Var]bool{}
	appends := map[*ast.CallExpr]*types.Var{}
	assigns := map[*ast.AssignStmt]*types.Var{}
	supported := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !supported {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			supported = false
		case *ast.BranchStmt:
			supported = x.Tok != token.GOTO
		case *ast.ValueSpec:
			if len(x.Names) == 1 && len(x.Values) == 0 {
				if v, ok := info.Defs[x.Names[0]].(*types.Var); ok && goBytes(v.Type()) {
					seeds[v] = true
				}
			}
		case *ast.AssignStmt:
			if len(x.Lhs) != 1 || len(x.Rhs) != 1 {
				return true
			}
			call, ok := ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
			if !ok {
				return true
			}
			v := object(x.Lhs[0])
			if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() || !goBytes(v.Type()) {
				return true
			}
			if x.Tok == token.DEFINE && builtin(call, "make") {
				seeds[v] = true
			}
			if x.Tok == token.ASSIGN && builtin(call, "append") && len(call.Args) > 0 && object(call.Args[0]) == v &&
				(!call.Ellipsis.IsValid() || len(call.Args) == 2 && stringTail(call.Args[1])) {
				appends[call], assigns[x] = v, v
			}
		}
		return supported
	})
	if !supported || len(seeds) == 0 || len(appends) == 0 {
		return
	}

	// Grow in place only if there is no Go-visible alias or view of this
	// backing. Follow uses of the original declaration, not its name.
	// This whitelist also excludes reslices, capacity, storage reassignments,
	// pointer/address exposures, and an otherwise harmless-looking []byte
	// append tail (which could alias a backing array).
	up := parentNodes(body)
	ast.Inspect(body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, _ := info.Uses[id].(*types.Var)
		if !seeds[v] {
			return true
		}
		x := fixtureOuter(id, up)
		allowed := false
		switch parent := up[x].(type) {
		case *ast.AssignStmt:
			allowed = assigns[parent] == v && parent.Lhs[0] == x
		case *ast.CallExpr:
			if len(parent.Args) > 0 && parent.Args[0] == x {
				allowed = appends[parent] == v || len(parent.Args) == 1 && !parent.Ellipsis.IsValid() &&
					(builtin(parent, "len") || byteSnapshotInput(p, parent) == x && types.Identical(info.TypeOf(parent), types.Typ[types.String]))
			}
		case *ast.BinaryExpr:
			if parent.Op == token.EQL || parent.Op == token.NEQ {
				other := parent.X
				if other == x {
					other = parent.Y
				}
				nilID, _ := ast.Unparen(other).(*ast.Ident)
				allowed = info.ObjectOf(nilID) == types.Universe.Lookup("nil")
			}
		}
		if !allowed {
			delete(seeds, v)
		}
		return true
	})
	for call, v := range appends {
		if seeds[v] {
			if c.privateByteAppends == nil {
				c.privateByteAppends = map[*ast.CallExpr]bool{}
			}
			c.privateByteAppends[call] = true
		}
	}
}

func (e Emitter) privateByteAppend(n *ast.CallExpr) string {
	t := e.p.Info.TypeOf(n)
	if !goBytes(t) || e.sliceType(t, n) == nil {
		e.reject(n, "private byte append requires a byte slice")
	}
	e.checkSiblingTrapOrder(n.Args, "private byte append operands mix calls with potentially trapping operands")
	host := e.eval(n.Args[0], t)
	if n.Ellipsis.IsValid() {
		return "(" + host + ").append_private_bytes((" + e.eval(n.Args[1], nil) + ").bytes())"
	}
	var args []string
	for _, arg := range n.Args[1:] {
		args = append(args, e.eval(arg, types.Typ[types.Byte]))
	}
	return "(" + host + ").append_private_bytes(&[" + strings.Join(args, ", ") + "])"
}

const privateByteAppendRuntime = `
impl Slice<u8> {
    pub(crate) fn append_private_bytes(mut self, tail: &[u8]) -> Self {
        if tail.is_empty() { return self; }
        let new_len = self.len.checked_add(tail.len()).filter(|&n| n <= isize::MAX as usize).expect("append length overflow");
        debug_assert_eq!(self.off, 0);
        if let Some(store) = &self.store {
            let mut bytes = store.borrow_mut();
            if bytes.len() < new_len { bytes.resize(new_len, 0); }
            bytes[self.len..new_len].copy_from_slice(tail);
            self.cap = bytes.len();
            self.len = new_len;
        } else {
            return Self::literal(tail.to_vec());
        }
        self
    }
}
`
