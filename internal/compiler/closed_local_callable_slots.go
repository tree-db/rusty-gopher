package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type closedLocalCallableArm struct {
	returnValue ast.Expr
	capture     *types.Var
}
type closedLocalCallableSlot struct {
	v    *types.Var
	arms []closedLocalCallableArm
}
type closedLocalCallableStore struct {
	slot  *closedLocalCallableSlot
	tag   int
	other int // the ordinary scalar destination of a parallel commit, or -1
}
type closedLocalCallableSlots struct {
	decls  map[*ast.ValueSpec]*closedLocalCallableSlot
	stores map[*ast.AssignStmt]closedLocalCallableStore
	calls  map[*ast.CallExpr]*closedLocalCallableSlot
}

// Track only zero-argument int closures in an initialized, nonescaping local
// slot. Each assignment selects a closed arm, not a long-lived Rust borrow;
// invocation loads the exact visible Go binding captured by the chosen arm.
func (e Emitter) planClosedLocalCallableSlots(f *ast.FuncDecl) *closedLocalCallableSlots {
	if !e.production() || e.c.rustLayout != nil || e.genericName != "" || e.staticDefers || e.typedRecover != nil ||
		e.recursiveLocal != nil || f.Body == nil || f.Recv != nil {
		return nil
	}
	info := e.p.Info
	parents := closedCallableParents(f.Body)
	if len(parents) > 4096 {
		return nil
	}
	out := &closedLocalCallableSlots{
		decls: map[*ast.ValueSpec]*closedLocalCallableSlot{}, stores: map[*ast.AssignStmt]closedLocalCallableStore{},
		calls: map[*ast.CallExpr]*closedLocalCallableSlot{},
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		d, _ := n.(*ast.ValueSpec)
		if d == nil || d.Type == nil || len(d.Names) != 1 || len(d.Values) != 0 {
			return true
		}
		v, _ := info.Defs[d.Names[0]].(*types.Var)
		sig, _ := info.TypeOf(d.Type).(*types.Signature)
		if !closedCallableSig(sig) || v == nil || v.Name() == "_" || v.Pkg() != e.p.Type || e.slots[v] {
			return true
		}
		g, _ := parents[d].(*ast.GenDecl)
		st, _ := parents[g].(*ast.DeclStmt)
		body, _ := parents[st].(*ast.BlockStmt)
		if g == nil || st == nil || body == nil || len(g.Specs) != 1 || !closedCallableScope(parents, body) {
			return true
		}
		q := e.checkedLocalCallableSlot(body, st, v, parents)
		if q != nil {
			slot := q.decls[d]
			if slot == nil {
				return true
			}
			out.decls[d] = slot
			for x, p := range q.stores {
				out.stores[x] = p
			}
			for x, p := range q.calls {
				out.calls[x] = p
			}
		}
		return true
	})
	if len(out.decls) == 0 {
		return nil
	}
	return out
}

func closedCallableParents(root ast.Node) map[ast.Node]ast.Node {
	var stack []ast.Node
	m := map[ast.Node]ast.Node{}
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
		} else {
			if len(stack) != 0 {
				m[n] = stack[len(stack)-1]
			}
			stack = append(stack, n)
		}
		return true
	})
	return m
}

func closedCallableParent(parents map[ast.Node]ast.Node, n ast.Node) ast.Node {
	for next := parents[n]; next != nil; next = parents[next] {
		if _, ok := next.(*ast.ParenExpr); !ok {
			return next
		}
	}
	return nil
}

func closedCallableSig(sig *types.Signature) bool {
	return sig != nil && sig.Recv() == nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == 0 && sig.Results().Len() == 1 && sig.Results().At(0).Name() == "" &&
		sig.Results().At(0).Type() == types.Typ[types.Int]
}

func closedCallableScope(parents map[ast.Node]ast.Node, n ast.Node) bool {
	for x := n; x != nil; x = parents[x] {
		switch x.(type) {
		case *ast.FuncLit, *ast.LabeledStmt, *ast.RangeStmt, *ast.ForStmt:
			// A slot declaration may not reset in any loop, and invocation
			// must never reach a different callback's capture lifetime.
			return false
		}
	}
	return true
}

func (e Emitter) localCallableInt(id *ast.Ident) *types.Var {
	if id == nil {
		return nil
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	if v != nil && !v.IsField() && v.Type() == types.Typ[types.Int] && v.Pkg() == e.p.Type &&
		v.Parent() != nil && v.Parent() != e.p.Type.Scope() && !e.slots[v] && e.recursiveBorrow[v] == "" {
		return v
	}
	return nil
}

func (e Emitter) localCallableStore(s *ast.AssignStmt, id *ast.Ident) (closedLocalCallableArm, int, bool) {
	no := closedLocalCallableArm{}
	if s.Tok != token.ASSIGN || len(s.Lhs) != len(s.Rhs) || len(s.Lhs) == 0 || len(s.Lhs) > 2 {
		return no, -1, false
	}
	position, other := -1, -1
	for k, x := range s.Lhs {
		i, _ := ast.Unparen(x).(*ast.Ident)
		if i == id {
			position = k
			continue
		}
		if e.localCallableInt(i) == nil || e.p.Info.Types[s.Rhs[k]].Value == nil {
			return no, -1, false
		}
		other = k
	}
	if position < 0 {
		return no, -1, false
	}
	lit, _ := ast.Unparen(s.Rhs[position]).(*ast.FuncLit)
	if lit == nil || lit.Body == nil || len(lit.Body.List) != 1 {
		return no, -1, false
	}
	sig, _ := e.p.Info.TypeOf(lit).(*types.Signature)
	r, _ := lit.Body.List[0].(*ast.ReturnStmt)
	if !closedCallableSig(sig) || r == nil || len(r.Results) != 1 {
		return no, -1, false
	}
	x := r.Results[0]
	if e.p.Info.Types[x].Value != nil {
		return closedLocalCallableArm{returnValue: x}, other, true
	}
	captured, _ := ast.Unparen(x).(*ast.Ident)
	v := e.localCallableInt(captured)
	if v == nil || v.Pos() >= lit.Pos() {
		return no, -1, false
	}
	return closedLocalCallableArm{x, v}, other, true
}

func (e Emitter) localCallableCallSite(call *ast.CallExpr, parents map[ast.Node]ast.Node) bool {
	switch s := closedCallableParent(parents, call).(type) {
	case *ast.ExprStmt:
		return ast.Unparen(s.X) == call
	case *ast.ReturnStmt:
		return len(s.Results) == 1 && ast.Unparen(s.Results[0]) == call
	case *ast.BinaryExpr:
		switch s.Op {
		case token.EQL, token.NEQ, token.LSS, token.GTR, token.LEQ, token.GEQ:
		default:
			return false
		}
		other := s.X
		if ast.Unparen(s.X) == call {
			other = s.Y
		}
		value := e.p.Info.Types[other].Value
		if value == nil || value.Kind() != constant.Int {
			return false
		}
		stmt, _ := closedCallableParent(parents, s).(*ast.IfStmt)
		return stmt != nil && stmt.Init == nil && ast.Unparen(stmt.Cond) == s
	}
	return false
}

// A captured binding must live in the slot's own declaring lexical frame
// or a stable ancestor. Go permits one *types.Var to describe fresh cells
// of a range-define loop; lexical name resolution after one iteration is
// not evidence that the runtime cell is the same as the selected arm's.
func stableClosedCallableCapture(owner, captured *types.Var) bool {
	for frame := owner.Parent(); frame != nil; frame = frame.Parent() {
		if frame == captured.Parent() {
			return true
		}
	}
	return false
}

func (e Emitter) checkedLocalCallableSlot(body *ast.BlockStmt, declaration *ast.DeclStmt, v *types.Var, parents map[ast.Node]ast.Node) *closedLocalCallableSlots {
	slot := &closedLocalCallableSlot{v: v}
	out := &closedLocalCallableSlots{
		decls: map[*ast.ValueSpec]*closedLocalCallableSlot{},
		stores: map[*ast.AssignStmt]closedLocalCallableStore{}, calls: map[*ast.CallExpr]*closedLocalCallableSlot{},
	}
	valid := true
	observed := map[*ast.Ident]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		id, _ := n.(*ast.Ident)
		if !valid || id == nil || e.p.Info.Uses[id] != v {
			return valid
		}
		observed[id] = true
		for up := parents[id]; up != nil; up = parents[up] {
			if _, literal := up.(*ast.FuncLit); literal {
				valid = false
				return false
			}
		}
		switch x := closedCallableParent(parents, id).(type) {
		case *ast.AssignStmt:
			arm, scalar, ok := e.localCallableStore(x, id)
			if !ok || len(slot.arms) == 16 ||
				arm.capture != nil && !stableClosedCallableCapture(v, arm.capture) {
				valid = false
				return false
			}
			out.stores[x] = closedLocalCallableStore{slot, len(slot.arms), scalar}
			slot.arms = append(slot.arms, arm)
		case *ast.CallExpr:
			if ast.Unparen(x.Fun) != id || len(x.Args) != 0 || x.Ellipsis.IsValid() || !e.localCallableCallSite(x, parents) {
				valid = false
				return false
			}
			out.calls[x] = slot
		default:
			valid = false
		}
		return valid
	})
	if !valid || len(out.calls) == 0 || len(out.stores) == 0 {
		return nil
	}
	for id, obj := range e.p.Info.Uses {
		if obj == v && !observed[id] {
			return nil
		}
	}
	for site := range out.calls {
		scope := e.p.Type.Scope().Innermost(site.Pos())
		if scope == nil {
			return nil
		}
		for _, arm := range slot.arms {
			if arm.capture != nil {
				if _, found := scope.LookupParent(arm.capture.Name(), site.Pos()); found != arm.capture {
					return nil
				}
			}
		}
	}
	if _, ok := e.checkLocalCallableFlow(out, body.List, declaration, false, nil); !ok {
		return nil
	}
	out.decls[declaration.Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec)] = slot
	return out
}

func localCallableTouches(plan *closedLocalCallableSlots, node ast.Node) bool {
	has := false
	ast.Inspect(node, func(n ast.Node) bool {
		if q, ok := n.(*ast.CallExpr); ok && plan.calls[q] != nil {
			has = true
		}
		if s, ok := n.(*ast.AssignStmt); ok && plan.stores[s].slot != nil {
			has = true
		}
		return !has
	})
	return has
}

func (e Emitter) localCallableFirstIteration(c ast.Expr, key *types.Var) bool {
	b, _ := ast.Unparen(c).(*ast.BinaryExpr)
	if key == nil || b == nil || b.Op != token.EQL {
		return false
	}
	a, z := b.X, b.Y
	i, _ := ast.Unparen(a).(*ast.Ident)
	if i == nil || e.p.Info.Uses[i] != key {
		i, _ = ast.Unparen(z).(*ast.Ident)
		if i == nil || e.p.Info.Uses[i] != key {
			return false
		}
		z = a
	}
	v := e.p.Info.Types[z].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
}

func (e Emitter) checkLocalCallableFlow(plan *closedLocalCallableSlots, rows []ast.Stmt, declaration *ast.DeclStmt, ready bool, firstKey *types.Var) (bool, bool) {
	for index, n := range rows {
		if n == declaration {
			ready = false
			continue
		}
		// A jump from outside the proven statement sequence must not be
		// able to reach an invocation before an initialization.
		noOpaqueExits := true
		ast.Inspect(n, func(x ast.Node) bool {
			switch x.(type) {
			case *ast.BranchStmt, *ast.LabeledStmt:
				noOpaqueExits = false
			}
			return noOpaqueExits
		})
		if !noOpaqueExits {
			return false, false
		}
		if !localCallableTouches(plan, n) {
			continue
		}
		switch x := n.(type) {
		case *ast.BlockStmt:
			r, ok := e.checkLocalCallableFlow(plan, x.List, declaration, ready, nil)
			if !ok {
				return false, false
			}
			ready = r
		case *ast.AssignStmt:
			if plan.stores[x].slot == nil {
				return false, false
			}
			ready = true // the exact function literal cannot execute its body
		case *ast.ExprStmt, *ast.ReturnStmt:
			if !ready {
				return false, false
			}
		case *ast.IfStmt:
			if x.Init != nil || !ready && localCallableTouches(plan, x.Cond) {
				return false, false
			}
			yes, ok := e.checkLocalCallableFlow(plan, x.Body.List, declaration, ready, nil)
			if !ok {
				return false, false
			}
			no := ready
			if x.Else != nil {
				no, ok = e.checkLocalCallableFlow(plan, []ast.Stmt{x.Else}, declaration, ready, nil)
				if !ok {
					return false, false
				}
			}
			// Only the first statement of a known nonempty fixed range may
			// use a checked preexisting integer key's initial value of zero.
			if index == 0 && x.Else == nil && e.localCallableFirstIteration(x.Cond, firstKey) {
				ready = yes
			} else {
				ready = yes && no
			}
		case *ast.RangeStmt:
			lit, _ := ast.Unparen(x.X).(*ast.CompositeLit)
			array, _ := e.p.Info.TypeOf(x.X).(*types.Array)
			if lit == nil || len(lit.Elts) != 0 || array == nil || array.Len() == 0 ||
				array.Elem() != types.Typ[types.Int] || x.Value != nil ||
				localCallableTouches(plan, x.X) || (x.Key != nil && localCallableTouches(plan, x.Key)) {
				return false, false
			}
			key, _ := x.Key.(*ast.Ident)
			var first *types.Var
			if x.Tok == token.ASSIGN {
				first = e.localCallableInt(key)
			}
			r, ok := e.checkLocalCallableFlow(plan, x.Body.List, declaration, ready, first)
			if !ok {
				return false, false
			}
			ready = r
		default:
			return false, false
		}
	}
	return ready, true
}

func (e Emitter) emitLocalCallableDecl(p *closedLocalCallableSlot) string {
	return "let mut " + e.object(p.v, p.v.Name()) + " = 255u8;\n"
}
func (e Emitter) emitLocalCallableStore(n *ast.AssignStmt, p closedLocalCallableStore) string {
	store := fmt.Sprintf("%s = %du8;\n", e.object(p.slot.v, p.slot.v.Name()), p.tag)
	if p.other < 0 {
		return store
	}
	// The constant is snapshotted before either target commits; the
	// selected arm reads its live capture only when invoked.
	snapshot := "{ let _rg_callable_rhs = " + e.eval(n.Rhs[p.other], types.Typ[types.Int]) + ";\n"
	write := e.lhs(n.Lhs[p.other]) + " = _rg_callable_rhs;\n"
	if p.other == 0 {
		return snapshot + write + store + "}\n"
	}
	return snapshot + store + write + "}\n"
}
func (e Emitter) emitLocalCallableInvoke(p *closedLocalCallableSlot) string {
	var s strings.Builder
	fmt.Fprintf(&s, "match %s { ", e.object(p.v, p.v.Name()))
	for k, a := range p.arms {
		fmt.Fprintf(&s, "%du8 => %s, ", k, e.eval(a.returnValue, types.Typ[types.Int]))
	}
	s.WriteString("_ => unreachable!(\"proved initialized local callable\"), }")
	return s.String()
}
