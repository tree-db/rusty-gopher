package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const privateStringAppendFeature = "contents-only private string slice append"

// Bounds here prove live-element windows and a finite ordinary allocation;
// they are not a model of Go's allocation class or post-append capacity.
const privateStringAppendMaxLength = 1 << 16

type privateStringAppendProof struct {
	p               *Package
	owner           *types.Var
	used            map[*ast.Ident]bool
	views           map[*types.Var]int64
	appends         []*ast.CallExpr
	length          int64
	started, viewed bool
}

func privateExactStringSlice(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.Typ[types.String]))
}

func (s *privateStringAppendProof) ident(x ast.Expr) (*ast.Ident, *types.Var) {
	id, _ := ast.Unparen(x).(*ast.Ident)
	v, _ := s.p.Info.ObjectOf(id).(*types.Var)
	return id, v
}

func (s *privateStringAppendProof) builtin(n *ast.CallExpr, name string) bool {
	id, _ := n.Fun.(*ast.Ident) // grouped builtins use the existing refusal
	return s.p.Info.ObjectOf(id) == types.Universe.Lookup(name)
}

func (s *privateStringAppendProof) integer(x ast.Expr) (int64, bool) {
	v := s.p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	n, ok := constant.Int64Val(v)
	return n, ok && n >= 0 && n <= privateStringAppendMaxLength
}

func (s *privateStringAppendProof) fixedMake(n *ast.CallExpr) (int64, bool) {
	if n.Ellipsis.IsValid() || !s.builtin(n, "make") || !privateExactStringSlice(s.p.Info.TypeOf(n)) ||
		(len(n.Args) != 2 && len(n.Args) != 3) {
		return 0, false
	}
	nval, ok := s.integer(n.Args[1])
	if !ok {
		return 0, false
	}
	if len(n.Args) == 3 {
		if cap, ok := s.integer(n.Args[2]); !ok || cap < nval {
			return 0, false
		}
	}
	return nval, true
}

func (s *privateStringAppendProof) ownerArg(a ast.Expr) (*ast.Ident, bool) {
	id, v := s.ident(a)
	return id, v == s.owner
}

func (s *privateStringAppendProof) nilIdent(x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return s.p.Info.ObjectOf(id) == types.Universe.Lookup("nil")
}

func (s *privateStringAppendProof) contentIndex(x ast.Expr) (*ast.Ident, bool) {
	ix, ok := ast.Unparen(x).(*ast.IndexExpr)
	if !ok {
		return nil, false
	}
	i, ok := s.integer(ix.Index)
	if !ok {
		return nil, false
	}
	id, v := s.ident(ix.X)
	if v == s.owner {
		return id, i < s.length
	}
	size, view := s.views[v]
	return id, view && i < size
}

// Permit only an expression whose complete owner/alias effect is known.
// No abstract read-only or unknown function, field, conversion, interface
// handoff, or arbitrary re-slicing is inferred here.
func (s *privateStringAppendProof) printRead(x ast.Expr) (*ast.Ident, bool) {
	if id, v := s.ident(x); v != nil {
		_, view := s.views[v]
		return id, v == s.owner || view
	}
	if id, ok := s.contentIndex(x); ok {
		return id, true
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() || len(n.Args) != 1 {
			return nil, false
		}
		id, v := s.ident(n.Args[0])
		if v == s.owner && (s.builtin(n, "len") || len(s.appends) == 0 && s.builtin(n, "cap")) {
			return id, true
		}
		if _, ok := s.views[v]; ok && s.builtin(n, "len") {
			return id, true
		}
	case *ast.BinaryExpr:
		switch n.Op {
		case token.EQL, token.NEQ:
			if s.nilIdent(n.X) {
				return s.ownerArg(n.Y)
			}
			if s.nilIdent(n.Y) {
				return s.ownerArg(n.X)
			}
		case token.LSS, token.LEQ, token.GTR, token.GEQ:
		default:
			return nil, false
		}
		// Comparison to a folded integer of an admitted one-operand
		// metadata query, not an arbitrary nested arithmetic expression.
		for _, pair := range [][2]ast.Expr{{n.X, n.Y}, {n.Y, n.X}} {
			k := s.p.Info.Types[pair[1]].Value
			if k == nil || k.Kind() != constant.Int {
				continue
			}
			if q, ok := ast.Unparen(pair[0]).(*ast.CallExpr); ok {
				if id, ok := s.printRead(q); ok {
					return id, true
				}
			}
		}
	}
	return nil, false
}

func (s *privateStringAppendProof) liveView(v *ast.SliceExpr) (int64, bool) {
	if v.Slice3 || v.Max != nil || len(s.appends) == 0 {
		return 0, false
	}
	lo, hi := int64(0), s.length
	if v.Low != nil {
		var ok bool
		lo, ok = s.integer(v.Low)
		if !ok {
			return 0, false
		}
	}
	if v.High != nil {
		var ok bool
		hi, ok = s.integer(v.High)
		if !ok {
			return 0, false
		}
	}
	return hi - lo, lo <= hi && hi <= s.length
}

func (s *privateStringAppendProof) constantString(a ast.Expr) bool {
	t := s.p.Info.TypeOf(a)
	v := s.p.Info.Types[a].Value
	return t != nil && types.Identical(types.Default(t), types.Typ[types.String]) &&
		v != nil && v.Kind() == constant.String
}

// Count only direct, unconditional operations in function-statement order.
// The final identity walk requires explicit custody for *every* owner/view
// use, including uses inside an ignored conditional, loop or expression.
func (s *privateStringAppendProof) inspect(c *Compiler, body *ast.BlockStmt) bool {
	var copyDestination *types.Var
	for _, raw := range body.List {
		expectedCopy := copyDestination
		copyDestination = nil // only an adjacent fresh make followed by copy
		switch a := raw.(type) {
		case *ast.DeclStmt:
			if g, ok := a.Decl.(*ast.GenDecl); ok && g.Tok == token.VAR && len(g.Specs) == 1 {
				if d, ok := g.Specs[0].(*ast.ValueSpec); ok && len(d.Names) == 1 && len(d.Values) == 0 &&
					s.p.Info.Defs[d.Names[0]] == s.owner {
					if s.started {
						return false
					}
					s.started = true
				}
			}
		case *ast.AssignStmt:
			if len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			lhs, rhs := a.Lhs[0], ast.Unparen(a.Rhs[0])
			id, v := s.ident(lhs)
			if v == s.owner {
				n, ok := rhs.(*ast.CallExpr)
				if !ok {
					return false
				}
				if size, ok := s.fixedMake(n); ok && len(s.appends) == 0 &&
					(a.Tok == token.DEFINE && !s.started || a.Tok == token.ASSIGN && s.started) {
					s.started, s.length = true, size
					s.used[id] = true
					continue
				}
				if !s.started || s.viewed || a.Tok != token.ASSIGN || !s.builtin(n, "append") ||
					n.Ellipsis.IsValid() || len(n.Args) < 2 || !privateExactStringSlice(s.p.Info.TypeOf(n)) {
					return false
				}
				host, ok := s.ownerArg(n.Args[0])
				if !ok || int64(len(n.Args)-1) > privateStringAppendMaxLength-s.length {
					return false
				}
				for _, tail := range n.Args[1:] {
					if !s.constantString(tail) {
						return false
					}
				}
				s.length += int64(len(n.Args) - 1)
				s.used[id], s.used[host] = true, true
				s.appends = append(s.appends, n)
				continue
			}
			if !s.started {
				continue
			}
			if win, ok := rhs.(*ast.SliceExpr); ok && v != nil && privateExactStringSlice(v.Type()) {
				host, owns := s.ownerArg(win.X)
				_, known := s.views[v]
				if owns && (a.Tok == token.DEFINE || a.Tok == token.ASSIGN && known) {
					size, ok := s.liveView(win)
					if !ok {
						return false
					}
					s.views[v], s.viewed = size, true
					s.used[host], s.used[id] = true, true
					continue
				}
			}
			if id, ok := s.contentIndex(lhs); ok && a.Tok == token.ASSIGN && s.constantString(rhs) {
				// Only the owner may have a direct known element write;
				// derived views are read-only in this first proof.
				if s.p.Info.Uses[id] == s.owner {
					s.used[id] = true
				}
			}
			if n, ok := rhs.(*ast.CallExpr); ok && a.Tok == token.DEFINE && v != nil && privateExactStringSlice(v.Type()) &&
				s.builtin(n, "make") && len(n.Args) == 2 && !n.Ellipsis.IsValid() {
				if q, ok := ast.Unparen(n.Args[1]).(*ast.CallExpr); ok && !q.Ellipsis.IsValid() && len(q.Args) == 1 && s.builtin(q, "len") {
					if host, ok := s.ownerArg(q.Args[0]); ok {
						s.used[host] = true
						copyDestination = v
					}
				}
			}
		case *ast.ExprStmt:
			if !s.started {
				continue
			}
			n, ok := ast.Unparen(a.X).(*ast.CallExpr)
			if !ok || n.Ellipsis.IsValid() {
				continue
			}
			if s.builtin(n, "copy") && expectedCopy != nil && len(n.Args) == 2 {
				_, dst := s.ident(n.Args[0])
				if id, ok := s.ownerArg(n.Args[1]); ok && dst == expectedCopy {
					s.used[id] = true
				}
				continue
			}
			if !plainPrintlnIdentity(c.standardImportedFunc(s.p, n)) {
				continue
			}
			for _, arg := range n.Args {
				if id, ok := s.printRead(arg); ok {
					s.used[id] = true
				}
			}
		}
	}
	if len(s.appends) == 0 {
		return false
	}
	valid := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, _ := s.p.Info.Uses[id].(*types.Var)
		_, view := s.views[v]
		if (v == s.owner || view) && !s.used[id] {
			valid = false
		}
		return valid
	})
	return valid
}

func (c *Compiler) collectPrivateStringAppends() {
	if c.heapClasses != "" {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[k] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Body == nil || f.Type.TypeParams != nil || f.Name.Name == "init" || p.externalInitDecls[f] {
					continue
				}
				up := scopedPrivateStringBody(f.Body)
				if !up {
					continue
				}
				probe := privateStringAppendProof{p: p}
				seen := map[*types.Var]bool{}
				for _, raw := range f.Body.List {
					a, ok := raw.(*ast.AssignStmt)
					if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
						continue
					}
					_, v := probe.ident(a.Lhs[0])
					n, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
					if !ok || v == nil || seen[v] || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
						!privateExactStringSlice(v.Type()) || !probe.builtin(n, "append") {
						continue
					}
					seen[v] = true
					proof := privateStringAppendProof{p: p, owner: v, used: map[*ast.Ident]bool{}, views: map[*types.Var]int64{}}
					if proof.inspect(c, f.Body) {
						if c.privateStringAppends == nil {
							c.privateStringAppends = map[*ast.CallExpr]bool{}
						}
						for _, call := range proof.appends {
							c.privateStringAppends[call] = true
						}
					}
				}
			}
		}
	}
}

func scopedPrivateStringBody(body *ast.BlockStmt) bool {
	valid := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.LabeledStmt:
			valid = false
		case *ast.BranchStmt:
			valid = n.Tok != token.GOTO
		}
		return valid
	})
	return valid
}

func (e Emitter) privateStringAppend(n *ast.CallExpr) string {
	if e.test || e.genericName != "" || !privateExactStringSlice(e.p.Info.TypeOf(n)) || e.sliceType(e.p.Info.TypeOf(n), n) == nil {
		e.reject(n, privateStringAppendFeature+" requires a proved ordinary string slice")
	}
	e.checkSiblingTrapOrder(n.Args, privateStringAppendFeature+" mixes calls with potentially trapping operands")
	host := e.eval(n.Args[0], e.p.Info.TypeOf(n))
	args := make([]string, 0, len(n.Args)-1)
	for _, arg := range n.Args[1:] {
		args = append(args, e.eval(arg, types.Typ[types.String]))
	}
	return "(" + host + ").append_private_strings(vec![" + strings.Join(args, ", ") + "])"
}

const privateStringAppendRuntime = `
impl Slice<crate::go_string::Str> {
    pub(crate) fn append_private_strings(mut self, tail: Vec<crate::go_string::Str>) -> Self {
        if tail.is_empty() { return self; }
        debug_assert_eq!(self.off, 0);
        let new_len = self.len.checked_add(tail.len()).expect("append length overflow");
        if let Some(store) = &self.store {
            let mut items = store.borrow_mut();
            // Before this append there is no Go-visible backing alias;
            // after it no admitted expression can observe spare capacity.
            items.truncate(self.len);
            items.extend(tail);
            self.len = new_len;
            self.cap = new_len;
        } else {
            return Self::literal(tail);
        }
        self
    }
}
`
