package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func localRuneSliceInput(p *Package, n *ast.CallExpr) ast.Expr {
	if n.Ellipsis.IsValid() || len(n.Args) != 1 || !p.Info.Types[n.Fun].IsType() ||
		!testRuneSlice(p.Info.TypeOf(n)) || !types.Identical(p.Info.TypeOf(n.Args[0]), types.Typ[types.String]) {
		return nil
	}
	return n.Args[0]
}

// Go may keep the converted runes in stack scratch space or use a rounded
// heap allocation. Do not predict cap. Prove that the fresh rune backing
// has only value reads and private header copies (including a true swap).
func (c *Compiler) collectLocalRuneSlices() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if ok && d.Body != nil {
					c.collectLocalRuneBody(p, d.Body)
				}
			}
		}
	}
}

func (c *Compiler) collectLocalRuneBody(p *Package, body *ast.BlockStmt) {
	info := p.Info
	locals := map[*types.Var]bool{}
	seeds := map[*ast.CallExpr]ast.Expr{}
	obj := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	var copies []*ast.AssignStmt
	valid := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			valid = false
			return false
		case *ast.BranchStmt:
			valid = x.Tok != token.GOTO
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE || len(x.Lhs) != 1 || len(x.Rhs) != 1 {
				return true
			}
			id, _ := ast.Unparen(x.Lhs[0]).(*ast.Ident)
			v, _ := info.Defs[id].(*types.Var)
			if v == nil || !testRuneSlice(v.Type()) {
				return true
			}
			if call, ok := ast.Unparen(x.Rhs[0]).(*ast.CallExpr); ok {
				if in := localRuneSliceInput(p, call); in != nil {
					locals[v], seeds[call] = true, in
				}
			} else {
				copies = append(copies, x)
			}
		}
		return valid
	})
	if !valid || len(seeds) == 0 {
		return
	}
	views := localRuneViewOwners(p, body)
	bounded := boundedRuneSnapshots(p, body)
	usedBounded := false
	headerSource := func(x ast.Expr) *types.Var {
		if view, ok := ast.Unparen(x).(*ast.SliceExpr); ok {
			return views[view]
		}
		return obj(x)
	}
	for {
		prior := len(locals)
		for _, a := range copies {
			if locals[headerSource(a.Rhs[0])] {
				locals[obj(a.Lhs[0])] = true
			}
		}
		if len(locals) == prior {
			break
		}
	}
	up := parentNodes(body)
	check := func(id *ast.Ident) bool {
		x := fixtureOuter(id, up)
		if ix, ok := up[x].(*ast.IndexExpr); ok && ix.X == x {
			slot := fixtureOuter(ix, up)
			switch n := up[slot].(type) {
			case *ast.AssignStmt:
				for _, lhs := range n.Lhs {
					if lhs == slot {
						return false
					}
				}
			case *ast.IncDecStmt:
				return n.X != slot
			case *ast.RangeStmt:
				return n.Key != slot && n.Value != slot
			case *ast.UnaryExpr:
				return n.Op != token.AND
			}
			return true
		}
		if view, ok := up[x].(*ast.SliceExpr); ok && view.X == x && bounded[view] == obj(id) {
			arg := fixtureOuter(view, up)
			if call, ok := up[arg].(*ast.CallExpr); ok && runeSnapshotInput(p, call) == arg {
				usedBounded = true
				return true
			}
			return false
		}
		if view, ok := up[x].(*ast.SliceExpr); ok && view.X == x && views[view] == obj(id) {
			x = fixtureOuter(view, up)
			if a, ok := up[x].(*ast.AssignStmt); ok &&
				(a.Tok == token.DEFINE || a.Tok == token.ASSIGN) && len(a.Lhs) == len(a.Rhs) {
				for i, rhs := range a.Rhs {
					if rhs == x && locals[obj(a.Lhs[i])] {
						return true
					}
				}
			}
			return false
		}
		switch n := up[x].(type) {
		case *ast.CallExpr:
			f, _ := ast.Unparen(n.Fun).(*ast.Ident)
			return len(n.Args) == 1 && n.Args[0] == x && !n.Ellipsis.IsValid() &&
				info.ObjectOf(f) == types.Universe.Lookup("len")
		case *ast.RangeStmt:
			return n.X == x
		case *ast.AssignStmt:
			if (n.Tok != token.DEFINE && n.Tok != token.ASSIGN) || len(n.Lhs) != len(n.Rhs) {
				return false
			}
			for i := range n.Lhs {
				if (n.Lhs[i] == x || n.Rhs[i] == x) && locals[obj(n.Lhs[i])] && locals[headerSource(n.Rhs[i])] {
					return true
				}
			}
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				other := n.X
				if other == x {
					other = n.Y
				}
				nilID, _ := ast.Unparen(other).(*ast.Ident)
				return info.ObjectOf(nilID) == types.Universe.Lookup("nil")
			}
		}
		return false
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok && locals[v] && !check(id) {
				valid = false
			}
		}
		return valid
	})
	if valid {
		c.boundedRunePrefixOrder = c.boundedRunePrefixOrder || usedBounded
		if c.localRuneSlices == nil {
			c.localRuneSlices = map[*ast.CallExpr]ast.Expr{}
		}
		for conv, in := range seeds {
			c.localRuneSlices[conv] = in
		}
		// Only a local integer or local-minus-constant index. It cannot
		// call Go code, mutate a header or reacquire a collection borrow.
		ast.Inspect(body, func(n ast.Node) bool {
			ix, ok := n.(*ast.IndexExpr)
			if !ok || !locals[obj(ix.X)] {
				return true
			}
			i := ast.Unparen(ix.Index)
			if sub, ok := i.(*ast.BinaryExpr); ok && sub.Op == token.SUB && info.Types[sub.Y].Value != nil {
				i = ast.Unparen(sub.X)
			}
			v := obj(i)
			if v != nil && v.Pkg() != nil && v.Parent() != v.Pkg().Scope() && types.Identical(v.Type(), types.Typ[types.Int]) {
				if c.localRuneIndexReads == nil {
					c.localRuneIndexReads = map[*ast.IndexExpr]bool{}
				}
				c.localRuneIndexReads[ix] = true
			}
			return true
		})
	}
}

const localRuneSliceRuntime = `
pub(crate) fn local_runes_from_string(input: Str) -> crate::go_slice::Slice<i32> {
    let bytes = input.bytes();
    if bytes.is_ascii() {
        return crate::go_slice::Slice::literal(bytes.iter().map(|&b| i32::from(b)).collect());
    }
    let (head, mut tail) = match std::str::from_utf8(bytes) {
        Ok(text) => (text, &bytes[bytes.len()..]),
        Err(e) if e.valid_up_to() >= 16 => {
            let (good, rest) = bytes.split_at(e.valid_up_to());
            (std::str::from_utf8(good).expect("validated prefix"), rest)
        }
        // Go advances one byte on invalid UTF-8, unlike lossy conversion.
        Err(_) => return crate::go_slice::Slice::literal(input.char_indices().map(|(_,r)| r).collect()),
    };
    // For a small suffix, reserve at most 16 extra runes. A large suffix
    // reserves only its rigorous lower bound; don't assume its bytes are ASCII.
    let tail_hint = if tail.len() <= 16 { tail.len() } else { tail.len().div_ceil(4) };
    let mut out = Vec::with_capacity(head.chars().count() + tail_hint);
    out.extend(head.chars().map(|r| r as i32));
    while !tail.is_empty() {
        let (r, n) = raw_rune(tail);
        out.push(r);
        tail = &tail[n..];
    }
    crate::go_slice::Slice::literal(out)
}
`
