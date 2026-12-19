package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type privateAdjacentRow struct {
	row, short, state, next *types.Var
	outerRead               *ast.IndexExpr
	test, yes, no           ast.Expr
	reads                   map[*ast.IndexExpr]string
}

type adjacentLength struct {
	owner *types.Var
	at    token.Pos
}

type adjacentMatcher struct {
	Emitter
	writes map[*types.Var]int
}

func (m adjacentMatcher) binding(x ast.Expr, definition bool) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	o := m.p.Info.Uses[id]
	if definition {
		o = m.p.Info.Defs[id]
	}
	v, _ := o.(*types.Var)
	if v == nil || v.Pkg() != m.p.Type || v.Parent() == nil || v.Parent() == m.p.Type.Scope() || m.slots[v] {
		return nil
	}
	return v
}

func adjacentInt(v *types.Var) bool {
	return v != nil && types.Identical(v.Type(), types.Typ[types.Int])
}

func (m adjacentMatcher) one(x ast.Expr) bool {
	n := m.p.Info.Types[x].Value
	return n != nil && n.Kind() == constant.Int && constant.Compare(n, token.EQL, constant.MakeInt64(1))
}

func adjacentAssign(s ast.Stmt, op token.Token) *ast.AssignStmt {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != op || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	return a
}

func (m adjacentMatcher) counted(n *ast.ForStmt) (index, bound *types.Var) {
	init := adjacentAssign(n.Init, token.DEFINE)
	cond, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
	post, postOK := n.Post.(*ast.IncDecStmt)
	if init == nil || !m.one(init.Rhs[0]) || !ok || cond.Op != token.LEQ || !postOK || post.Tok != token.INC {
		return nil, nil
	}
	i, b := m.binding(init.Lhs[0], true), m.binding(cond.Y, false)
	if !adjacentInt(i) || !adjacentInt(b) || m.binding(cond.X, false) != i ||
		m.binding(post.X, false) != i || m.writes[i] != 1 || m.writes[b] != 0 {
		return nil, nil
	}
	return i, b
}

func (m adjacentMatcher) predecessor(x ast.Expr, i *types.Var) bool {
	b, ok := ast.Unparen(x).(*ast.BinaryExpr)
	return ok && b.Op == token.SUB && m.binding(b.X, false) == i && m.one(b.Y)
}

// Existing storage proofs still govern admission. This additional proof
// only replaces an exact counted iteration over an owned pair of runes
// and an unaliased integer row. In particular, unchecked zip truncation is
// not a substitute for a Go bounds panic on a row of uncertain length.
func (e Emitter) planPrivateAdjacentRows(f *ast.FuncDecl) map[*ast.ForStmt]*privateAdjacentRow {
	if e.localRows == nil || e.localRuneVectors == nil || f.Body == nil || e.genericName != "" || e.test {
		return nil
	}
	m := adjacentMatcher{Emitter: e, writes: map[*types.Var]int{}}
	safe := true
	write := func(x ast.Expr) {
		if v := m.binding(x, false); v != nil {
			m.writes[v]++
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !safe {
			return false
		}
		switch s := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			safe = false
		case *ast.BranchStmt:
			safe = s.Tok != token.GOTO
		case *ast.UnaryExpr:
			// The transformed locals cannot be written through a pointer.
			safe = s.Op != token.AND
		case *ast.AssignStmt:
			for _, x := range s.Lhs {
				write(x)
			}
		case *ast.IncDecStmt:
			write(s.X)
		case *ast.RangeStmt:
			if s.Tok == token.ASSIGN {
				write(s.Key)
				write(s.Value)
			}
		}
		return safe
	})
	if !safe {
		return nil
	}

	lengths := map[*types.Var]adjacentLength{}
	allocations := map[*types.Var]*ast.AssignStmt{}
	plans := map[*ast.ForStmt]*privateAdjacentRow{}
	for _, s := range f.Body.List {
		// Only direct earlier top-level declarations dominate the loop.
		if a := adjacentAssign(s, token.DEFINE); a != nil {
			if row := e.localRows.decls[a]; row != nil {
				allocations[row] = a
			}
			if v := m.binding(a.Lhs[0], true); adjacentInt(v) && m.writes[v] == 0 {
				if call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr); ok {
					if owner := e.localRuneVectors.lengths[call]; owner != nil {
						lengths[v] = adjacentLength{owner, a.Pos()}
					}
				}
			}
		}
		if n, ok := s.(*ast.ForStmt); ok {
			if p := m.match(n, lengths, allocations); p != nil {
				plans[n] = p
			}
		}
	}
	return plans
}

func (m adjacentMatcher) match(outer *ast.ForStmt, lengths map[*types.Var]adjacentLength, allocations map[*types.Var]*ast.AssignStmt) *privateAdjacentRow {
	i, high := m.counted(outer)
	stmts := outer.Body.List
	if i == nil || len(stmts) != 4 || lengths[high].owner == nil {
		return nil
	}
	init := adjacentAssign(stmts[0], token.DEFINE)
	if init == nil || m.binding(init.Rhs[0], false) != i {
		return nil
	}
	state := m.binding(init.Lhs[0], true)
	next := m.zeroInt(stmts[1])
	if !adjacentInt(state) || next == nil || state == next || m.writes[state] != 1 || m.writes[next] != 2 {
		return nil
	}
	inner, ok := stmts[2].(*ast.ForStmt)
	if !ok {
		return nil
	}
	j, width := m.counted(inner)
	cells := inner.Body.List
	short, tall := lengths[width], lengths[high]
	if j == nil || len(cells) != 3 || short.owner == nil || short.owner == tall.owner {
		return nil
	}
	for at, swap := range m.localRuneVectors.swaps {
		if (at.Pos() > short.at && (swap[0] == short.owner || swap[1] == short.owner)) ||
			(at.Pos() > tall.at && (swap[0] == tall.owner || swap[1] == tall.owner)) {
			return nil
		}
	}
	tail, store := adjacentAssign(stmts[3], token.ASSIGN), adjacentAssign(cells[1], token.ASSIGN)
	if tail == nil || store == nil || m.binding(tail.Rhs[0], false) != state || m.binding(store.Rhs[0], false) != state {
		return nil
	}
	row := m.localRows.writes[store]
	if row == nil || m.localRows.writes[tail] != row || allocations[row] == nil {
		return nil
	}
	end, endOK := ast.Unparen(tail.Lhs[0]).(*ast.IndexExpr)
	left, leftOK := ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
	if !endOK || !leftOK || m.binding(end.X, false) != row || m.binding(end.Index, false) != width ||
		m.binding(left.X, false) != row || !m.predecessor(left.Index, j) || !m.c.countedIntSliceReads[left] {
		return nil
	}
	// Revalidate the exact extent, independently of the matched row
	// accesses. If make succeeded, the row has precisely width+1 cells.
	mk, ok := ast.Unparen(allocations[row].Rhs[0]).(*ast.CallExpr)
	if !ok || mk.Ellipsis.IsValid() || len(mk.Args) != 2 {
		return nil
	}
	fn, _ := mk.Fun.(*ast.Ident)
	size, sizeOK := ast.Unparen(mk.Args[1]).(*ast.BinaryExpr)
	if m.p.Info.Uses[fn] != types.Universe.Lookup("make") || !sizeOK || size.Op != token.ADD ||
		m.binding(size.X, false) != width || !m.one(size.Y) {
		return nil
	}
	carry := adjacentAssign(cells[2], token.ASSIGN)
	if carry == nil || m.binding(carry.Lhs[0], false) != state || m.binding(carry.Rhs[0], false) != next {
		return nil
	}
	choice, ok := cells[0].(*ast.IfStmt)
	if !ok || choice.Init != nil || len(choice.Body.List) != 1 {
		return nil
	}
	other, ok := choice.Else.(*ast.BlockStmt)
	if !ok || len(other.List) != 1 {
		return nil
	}
	yes, no := adjacentAssign(choice.Body.List[0], token.ASSIGN), adjacentAssign(other.List[0], token.ASSIGN)
	if yes == nil || no == nil || m.binding(yes.Lhs[0], false) != next || m.binding(no.Lhs[0], false) != next {
		return nil
	}
	cmp, ok := ast.Unparen(choice.Cond).(*ast.BinaryExpr)
	if !ok || cmp.Op != token.EQL && cmp.Op != token.NEQ {
		return nil
	}
	runeRead := func(x ast.Expr, owner, index *types.Var) *ast.IndexExpr {
		p, ok := ast.Unparen(x).(*ast.IndexExpr)
		if !ok || m.localRuneVectors.reads[p] != owner || !m.predecessor(p.Index, index) {
			return nil
		}
		return p
	}
	outerRune, innerRune := runeRead(cmp.X, tall.owner, i), runeRead(cmp.Y, short.owner, j)
	if outerRune == nil || innerRune == nil {
		outerRune, innerRune = runeRead(cmp.Y, tall.owner, i), runeRead(cmp.X, short.owner, j)
	}
	if outerRune == nil || innerRune == nil {
		return nil
	}
	p := &privateAdjacentRow{
		row: row, short: short.owner, state: state, next: next, outerRead: outerRune,
		test: choice.Cond, yes: yes.Rhs[0], no: no.Rhs[0],
		reads: map[*ast.IndexExpr]string{outerRune: "_g_adj_outer", innerRune: "_g_adj_inner"},
	}
	var haveLeft, haveRight bool
	var scalar func(ast.Expr) bool
	scalar = func(x ast.Expr) bool {
		t, _ := types.Unalias(m.p.Info.TypeOf(x)).(*types.Basic)
		if t == nil || t.Kind() != types.Int && t.Kind() != types.UntypedInt {
			return false
		}
		if v := m.p.Info.Types[x].Value; v != nil && v.Kind() == constant.Int {
			return true
		}
		switch z := ast.Unparen(x).(type) {
		case *ast.Ident:
			return m.binding(z, false) == state
		case *ast.IndexExpr:
			if m.localRows.reads[z] != row || m.binding(z.X, false) != row || !m.c.countedIntSliceReads[z] {
				return false
			}
			if m.predecessor(z.Index, j) {
				p.reads[z], haveLeft = "(*_g_adj_left)", true
			} else if m.binding(z.Index, false) == j {
				p.reads[z], haveRight = "(*_g_adj_right)", true
			} else {
				return false
			}
			return true
		case *ast.BinaryExpr:
			switch z.Op {
			case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT:
				return scalar(z.X) && scalar(z.Y)
			}
		case *ast.CallExpr:
			// Use the existing verified total-scalar call tree. Do
			// not widen it to arbitrary read-only, method, or builtin calls.
			name, ok := z.Fun.(*ast.Ident)
			callee, direct := m.p.Info.Uses[name].(*types.Func)
			if !ok || !direct || callee.Pkg() != m.p.Type || !m.countedIntScalarCalls[z] || z.Ellipsis.IsValid() {
				return false
			}
			for _, arg := range z.Args {
				if !scalar(arg) {
					return false
				}
			}
			return true
		}
		return false
	}
	if !scalar(p.yes) || !scalar(p.no) || !haveLeft || !haveRight {
		return nil
	}
	return p
}

func (m adjacentMatcher) zeroInt(s ast.Stmt) *types.Var {
	decl, ok := s.(*ast.DeclStmt)
	if !ok {
		return nil
	}
	group, ok := decl.Decl.(*ast.GenDecl)
	if !ok || group.Tok != token.VAR || len(group.Specs) != 1 {
		return nil
	}
	spec, ok := group.Specs[0].(*ast.ValueSpec)
	if !ok || len(spec.Names) != 1 || len(spec.Values) != 0 {
		return nil
	}
	v := m.binding(spec.Names[0], true)
	if !adjacentInt(v) {
		return nil
	}
	return v
}

func (e Emitter) emitPrivateAdjacentRow(p *privateAdjacentRow) string {
	// The original outer index is still in bounds; evaluate that pure
	// value once per row before borrowing the two private Vec owners.
	// Even when width is zero this extra read cannot trap or affect Go:
	// the outer bound is the unchanged tall-owner len and i starts at 1.
	// The other owner has exactly width elements and the row has width+1,
	// so the first cell exists and zip cannot truncate the Go iteration.
	needle := e.eval(p.outerRead, nil)
	e.privateAdjacentReads = p.reads
	row, short := e.object(p.row, p.row.Name()), e.object(p.short, p.short.Name())
	state, next := e.object(p.state, p.state.Name()), e.object(p.next, p.next.Name())
	return "{\nlet _g_adj_outer = " + needle + ";\n" +
		"let mut _g_adj_cells = " + row + ".iter_mut();\n" +
		"let mut _g_adj_left = _g_adj_cells.next().expect(\"slice index out of range\");\n" +
		"for (&_g_adj_inner, _g_adj_right) in " + short + ".iter().zip(_g_adj_cells) {\n" +
		"if " + e.eval(p.test, nil) + " {\n" + next + " = " + e.eval(p.yes, types.Typ[types.Int]) + ";\n} else {\n" +
		next + " = " + e.eval(p.no, types.Typ[types.Int]) + ";\n}\n" +
		"*_g_adj_left = " + state + ";\n_g_adj_left = _g_adj_right;\n" + state + " = " + next + ";\n}\n" +
		"*_g_adj_left = " + state + ";\n}\n"
}
