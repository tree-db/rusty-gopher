package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A named signed int can carry an error with a checked suffix expression.
// The proof covers every possible constructor, not just the tested input.
func closedSuffixErrorText(p *Package, method *ast.FuncDecl, n *types.Named, receiver *types.Var, x ast.Expr) bool {
	add, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok || add.Op != token.ADD {
		return false
	}
	v := p.Info.Types[ast.Unparen(add.X)].Value
	suffix, ok := ast.Unparen(add.Y).(*ast.SliceExpr)
	if v == nil || v.Kind() != constant.String || !ok || suffix.Slice3 ||
		suffix.Low == nil || suffix.High != nil {
		return false
	}
	text := p.Info.Types[ast.Unparen(suffix.X)].Value
	sub, ok := ast.Unparen(suffix.Low).(*ast.BinaryExpr)
	if text == nil || text.Kind() != constant.String || !ok || sub.Op != token.SUB {
		return false
	}
	top, ok := wallSuffixConstInt(p.Info, sub.X)
	id, src := ast.Unparen(sub.Y).(*ast.Ident)
	if !ok || !src || p.Info.ObjectOf(id) != receiver || top < 0 || top > 64 {
		return false
	}
	length := int64(len(constant.StringVal(text)))
	if length > 64 || n.Obj().Exported() || n.NumMethods() != 1 {
		return false
	}
	q := &boundedSuffixConstructors{
		info: p.Info, parents: map[ast.Node]ast.Node{},
		owners: map[ast.Node]*ast.FuncDecl{}, lo: top - length, hi: top,
	}
	for _, file := range p.Files {
		q.census(file)
	}
	rec, ok := ast.Unparen(method.Recv.List[0].Type).(*ast.Ident)
	if !ok || p.Info.Uses[rec] != n.Obj() {
		return false
	}
	count := 0
	for id, obj := range p.Info.Uses {
		if obj != n.Obj() || id == rec {
			continue
		}
		child := q.outer(id)
		call, ok := q.parents[child].(*ast.CallExpr)
		if !ok || child != call.Fun || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
			!p.Info.Types[call.Fun].IsType() || !types.Identical(p.Info.TypeOf(call), n) ||
			!q.inBounds(call.Args[0], call) || !q.directErrorConsumer(call) {
			return false
		}
		count++
	}
	// No inferred nominal slots, function results, or implicit literal
	// coercions can introduce a second constructor behind its type name.
	for _, obj := range p.Info.Defs {
		if v, ok := obj.(*types.Var); ok && v != receiver && types.Identical(v.Type(), n) {
			return false
		}
	}
	return count > 0
}

// The renderer is total only over the final boxed value. In particular,
// a checked conversion cannot serve as one operand of a new named value.
func (q *boundedSuffixConstructors) directErrorConsumer(call *ast.CallExpr) bool {
	errorType := types.Universe.Lookup("error").Type()
	child := q.outer(call)
	switch use := q.parents[child].(type) {
	case *ast.CallExpr:
		// The exact conversion boxes this value immediately, with no
		// intermediate nominal operation that can change its range.
		return !use.Ellipsis.IsValid() && len(use.Args) == 1 && use.Args[0] == child &&
			q.info.Types[use.Fun].IsType() && types.Identical(q.info.TypeOf(use.Fun), errorType) &&
			types.Identical(q.info.TypeOf(use), errorType)
	case *ast.AssignStmt:
		if use.Tok != token.ASSIGN || len(use.Lhs) != 1 || len(use.Rhs) != 1 || use.Rhs[0] != child {
			return false
		}
		v := q.local(use.Lhs[0])
		return v != nil && types.Identical(v.Type(), errorType)
	case *ast.ReturnStmt:
		// Locate the nearest active signature, including a nested literal.
		// The outer function's result is not evidence for a literal's return.
		var signature *types.Signature
		for host := q.parents[use]; host != nil; host = q.parents[host] {
			switch f := host.(type) {
			case *ast.FuncLit:
				signature, _ = q.info.TypeOf(f).(*types.Signature)
			case *ast.FuncDecl:
				if fn, ok := q.info.Defs[f.Name].(*types.Func); ok {
					signature, _ = fn.Type().(*types.Signature)
				}
			default:
				continue
			}
			break
		}
		if signature == nil || len(use.Results) != signature.Results().Len() {
			return false
		}
		for i, value := range use.Results {
			if value == child {
				return types.Identical(signature.Results().At(i).Type(), errorType)
			}
		}
	}
	return false
}

type boundedSuffixConstructors struct {
	info *types.Info
	parents map[ast.Node]ast.Node
	owners map[ast.Node]*ast.FuncDecl
	lo, hi int64
}

func (q *boundedSuffixConstructors) census(file *ast.File) {
	var stack []ast.Node
	var owner *ast.FuncDecl
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			if _, ok := stack[len(stack)-1].(*ast.FuncDecl); ok {
				owner = nil
			}
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			q.parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		if f, ok := n.(*ast.FuncDecl); ok {
			owner = f
		}
		q.owners[n] = owner
		return true
	})
}

func (q *boundedSuffixConstructors) outer(n ast.Node) ast.Node {
	for {
		if par, ok := q.parents[n].(*ast.ParenExpr); ok {
			n = par
			continue
		}
		return n
	}
}

func wallSuffixConstInt(info *types.Info, x ast.Expr) (int64, bool) {
	t := info.Types[ast.Unparen(x)].Value
	if t == nil || t.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(t)
}

func (q *boundedSuffixConstructors) local(x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := q.info.ObjectOf(id).(*types.Var)
	return v
}

func (q *boundedSuffixConstructors) inBounds(x ast.Expr, at ast.Node) bool {
	if n, ok := wallSuffixConstInt(q.info, x); ok {
		return q.lo <= n && n <= q.hi
	}
	owner := q.owners[at]
	if owner == nil || owner.Body == nil {
		return false
	}
	mask := int64(-1)
	if b, ok := ast.Unparen(x).(*ast.BinaryExpr); ok && b.Op == token.AND {
		n, ok := wallSuffixConstInt(q.info, b.Y)
		if !ok || n < 0 || n > 63 {
			return false
		}
		mask, x = n, b.X
	}
	v := q.local(x)
	if v == nil || v.IsField() || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() ||
		!types.Identical(v.Type(), types.Typ[types.Int]) {
		return false
	}
	binding, ok := q.parents[q.bindingIdent(v)].(*ast.ValueSpec)
	if !ok || len(binding.Values) != 0 || q.owners[binding] != owner {
		return false
	}
	// Lexical capture can mutate the tracked local via a call. Disallow
	// even nonescaping captures here rather than assuming a call is pure.
	for child := at; child != nil && child != owner; child = q.parents[child] {
		if _, ok := child.(*ast.FuncLit); ok {
			return false
		}
	}
	values, ok := q.valuesAt(v, owner, at)
	if !ok {
		return false
	}
	for n := range values {
		if !q.enclosingBounds(v, n, at) {
			continue
		}
		n &= mask
		if n < q.lo || n > q.hi {
			return false
		}
	}
	return true
}

func (q *boundedSuffixConstructors) bindingIdent(v *types.Var) *ast.Ident {
	for id, obj := range q.info.Defs {
		if obj == v {
			return id
		}
	}
	return nil
}

func (q *boundedSuffixConstructors) valuesAt(v *types.Var, owner *ast.FuncDecl, at ast.Node) (map[int64]bool, bool) {
	values := map[int64]bool{0: true} // the exact zero local declaration
	for id, obj := range q.info.Uses {
		if obj != v {
			continue
		}
		for b := ast.Node(id); b != nil && b != owner; b = q.parents[b] {
			switch b.(type) {
			case *ast.FuncLit:
				return nil, false
			}
		}
		child := q.outer(id)
		switch n := q.parents[child].(type) {
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				return nil, false
			}
		case *ast.AssignStmt:
			for i, dst := range n.Lhs {
				if dst != child {
					continue
				}
				if n.Tok != token.ASSIGN || len(n.Lhs) != len(n.Rhs) {
					return nil, false
				}
				k, ok := wallSuffixConstInt(q.info, n.Rhs[i])
				if !ok || k < -64 || k > 64 {
					return nil, false
				}
				if (k < q.lo || k > q.hi) && q.inLocalResetChamber(n, v, at) {
					continue
				}
				values[k] = true
			}
		case *ast.RangeStmt:
			if n.Key == child || n.Value == child {
				return nil, false
			}
		case *ast.IncDecStmt:
			lo, hi, ok := q.closedCountedIncrement(n, v)
			if !ok {
				return nil, false
			}
			for i := lo; i <= hi; i++ {
				values[i] = true
			}
		}
	}
	return values, true
}

func (q *boundedSuffixConstructors) directConstantWrite(s ast.Stmt, v *types.Var) (int64, bool) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != len(a.Rhs) {
		return 0, false
	}
	index := -1
	for i, lhs := range a.Lhs {
		if q.local(lhs) == v {
			if index != -1 {
				return 0, false
			}
			index = i
		}
	}
	if index < 0 {
		return 0, false
	}
	return wallSuffixConstInt(q.info, a.Rhs[index])
}

// A temporary value introduced inside a branch cannot leave its nearest
// enclosing case/block past a later unconditional reset. No control
// transfer can skip that reset and resume elsewhere: this region may
// only continue sequentially or return from the whole function.
func (q *boundedSuffixConstructors) inLocalResetChamber(write ast.Stmt, v *types.Var, at ast.Node) bool {
	var top ast.Node = write
	for parent := q.parents[top]; parent != nil; top, parent = parent, q.parents[parent] {
		var list []ast.Stmt
		switch n := parent.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return false
		case *ast.BlockStmt:
			list = n.List
		case *ast.CaseClause:
			list = n.Body
		case *ast.FuncDecl, *ast.FuncLit:
			return false
		}
		position := -1
		for i, s := range list {
			if s == top {
				position = i
				break
			}
		}
		if position < 0 {
			continue
		}
		for i := position + 1; i < len(list); i++ {
			reset, ok := q.directConstantWrite(list[i], v)
			if !ok || reset < q.lo || reset > q.hi {
				continue
			}
			closed := true
			for _, s := range list[position:i+1] {
				ast.Inspect(s, func(raw ast.Node) bool {
					switch raw.(type) {
					case *ast.BranchStmt, *ast.LabeledStmt, *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
						closed = false
					}
					return closed
				})
			}
			if closed {
				return at.Pos() < write.Pos() || list[i].End() <= at.Pos()
			}
		}
	}
	return false
}

func (q *boundedSuffixConstructors) upperTest(x ast.Expr, v *types.Var) (int64, bool) {
	n, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok || n.Op != token.LEQ || q.local(n.X) != v {
		return 0, false
	}
	return wallSuffixConstInt(q.info, n.Y)
}

func (q *boundedSuffixConstructors) equalsBound(x ast.Expr, v *types.Var, bound int64) bool {
	n, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if n.Op == token.LOR {
		return q.equalsBound(n.X, v, bound) || q.equalsBound(n.Y, v, bound)
	}
	if n.Op == token.EQL && q.local(n.X) == v {
		m, ok := wallSuffixConstInt(q.info, n.Y)
		return ok && bound == m
	}
	return false
}

func (q *boundedSuffixConstructors) closedCountedIncrement(post *ast.IncDecStmt, v *types.Var) (int64, int64, bool) {
	f, ok := q.parents[post].(*ast.ForStmt)
	if !ok || f.Post != post || post.Tok != token.INC || f.Cond == nil || len(f.Body.List) != 1 {
		return 0, 0, false
	}
	lo, initOK := q.directConstantWrite(f.Init, v)
	hi, condition := q.upperTest(f.Cond, v)
	if !initOK || !condition || lo > hi || lo < -64 || hi > 64 {
		return 0, 0, false
	}
	fence, ok := f.Body.List[0].(*ast.IfStmt)
	for ok {
		if len(fence.Body.List) != 1 {
			break
		}
		branch, ok := fence.Body.List[0].(*ast.BranchStmt)
		if !ok || (branch.Tok != token.BREAK && branch.Tok != token.GOTO) {
			break
		}
		// Loop conditions and Go statements use the real binding. No
		// write or label is allowed inside this small gate except the
		// init outside it and the known increment after it.
		if fence.Init != nil {
			clean := true
			ast.Inspect(fence.Init, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && q.info.ObjectOf(id) == v {
					clean = false
				}
				return clean
			})
			if !clean {
				break
			}
		}
		if fence.Else == nil && branch.Tok == token.BREAK && branch.Label == nil &&
			q.equalsBound(fence.Cond, v, hi) {
			return lo, hi, true
		}
		fence, ok = fence.Else.(*ast.IfStmt)
	}
	return 0, 0, false
}

func (q *boundedSuffixConstructors) enclosingBounds(v *types.Var, n int64, at ast.Node) bool {
	for child := at; child != nil; child = q.parents[child] {
		i, ok := q.parents[child].(*ast.IfStmt)
		if !ok {
			continue
		}
		take := child == i.Body
		if !take && child != i.Else {
			continue
		}
		block, ok := child.(*ast.BlockStmt)
		// A branch observation cannot survive a write before the use.
		// Only the first direct statement may rely on it. No address or
		// closure capture of v is allowed by valuesAt.
		if !ok || len(block.List) == 0 || at.Pos() < block.List[0].Pos() || at.End() > block.List[0].End() {
			continue
		}
		switch block.List[0].(type) {
		case *ast.AssignStmt, *ast.ReturnStmt, *ast.ExprStmt:
		default:
			continue
		}
		condition, ok := ast.Unparen(i.Cond).(*ast.BinaryExpr)
		if !ok || q.local(condition.X) != v {
			continue
		}
		b, ok := wallSuffixConstInt(q.info, condition.Y)
		if !ok {
			continue
		}
		var holds bool
		switch condition.Op {
		case token.EQL:
			holds = n == b
		case token.NEQ:
			holds = n != b
		case token.LSS:
			holds = n < b
		case token.LEQ:
			holds = n <= b
		case token.GTR:
			holds = n > b
		case token.GEQ:
			holds = n >= b
		default:
			continue
		}
		if take != holds {
			return false
		}
	}
	return true
}
