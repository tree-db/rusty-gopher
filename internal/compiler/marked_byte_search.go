package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type markedByteSearch struct {
	index, mark *types.Var
	low, high   ast.Expr
	left, right *ast.IndexExpr
	onMatch     []ast.Stmt
}

// Recognize a first hit in a closed, inclusive byte window. The only work
// before that hit may be a read of a proved private []bool mark, followed by
// two raw string byte reads. Keep the complete ordinary emitter as fallback.
func (e Emitter) planMarkedByteSearch(n *ast.ForStmt) *markedByteSearch {
	if e.localMarks == nil || !e.production() || e.example ||
		e.genericName != "" || e.mutableRecordEmission || e.c.stdlibCallAudit != nil ||
		len(n.Body.List) != 2 {
		return nil
	}
	info := e.p.Info
	varOf := func(expr ast.Expr) *types.Var {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok {
			return nil
		}
		v, _ := info.Uses[id].(*types.Var)
		return v
	}
	plain := func(v *types.Var, typ types.Type) bool {
		return v != nil && v.Name() != "_" && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() &&
			types.Identical(v.Type(), typ) && !e.slots[v] && e.object(v, v.Name()) == name(v.Name())
	}
	intType, stringType := types.Typ[types.Int], types.Typ[types.String]
	init, ok := n.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return nil
	}
	id, ok := init.Lhs[0].(*ast.Ident)
	if !ok {
		return nil
	}
	index, _ := info.Defs[id].(*types.Var)
	if !plain(index, intType) {
		return nil
	}
	outer := func(v *types.Var, typ types.Type) bool {
		return plain(v, typ) && v != index && v.Name() != index.Name()
	}
	cond, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.LEQ || varOf(cond.X) != index ||
		!outer(varOf(init.Rhs[0]), intType) || !outer(varOf(cond.Y), intType) {
		return nil
	}
	post, ok := n.Post.(*ast.IncDecStmt)
	if !ok || post.Tok != token.INC || varOf(post.X) != index {
		return nil
	}
	branch := func(s ast.Stmt) *ast.IfStmt {
		b, ok := s.(*ast.IfStmt)
		if !ok || b.Init != nil || b.Else != nil || len(b.Body.List) == 0 {
			return nil
		}
		return b
	}
	isBranch := func(s ast.Stmt, tok token.Token) bool {
		b, ok := s.(*ast.BranchStmt)
		return ok && b.Label == nil && b.Tok == tok
	}
	skip, hit := branch(n.Body.List[0]), branch(n.Body.List[1])
	if skip == nil || hit == nil || len(skip.Body.List) != 1 || !isBranch(skip.Body.List[0], token.CONTINUE) ||
		len(hit.Body.List) < 2 || !isBranch(hit.Body.List[len(hit.Body.List)-1], token.BREAK) {
		return nil
	}
	markExpr, ok := ast.Unparen(skip.Cond).(*ast.IndexExpr)
	if !ok || varOf(markExpr.Index) != index {
		return nil
	}
	mark := e.localMarks.reads[markExpr]
	if !outer(mark, types.NewSlice(types.Typ[types.Bool])) {
		return nil
	}
	cmp, ok := ast.Unparen(hit.Cond).(*ast.BinaryExpr)
	if !ok || cmp.Op != token.EQL {
		return nil
	}
	left, leftOK := ast.Unparen(cmp.X).(*ast.IndexExpr)
	right, rightOK := ast.Unparen(cmp.Y).(*ast.IndexExpr)
	if !leftOK || !rightOK || !outer(varOf(left.X), stringType) || !outer(varOf(right.X), stringType) ||
		!outer(varOf(left.Index), intType) || varOf(right.Index) != index {
		return nil
	}
	success := hit.Body.List[:len(hit.Body.List)-1]
	// This does not translate arbitrary match callbacks. A direct private mark
	// store, plain result assignment from the found index, or plain scalar
	// increment is sufficient for actual clients and cannot alter control flow.
	for _, s := range success {
		switch x := s.(type) {
		case *ast.AssignStmt:
			if e.localMarks.stores[x] != nil {
				continue
			}
			if x.Tok == token.ASSIGN && len(x.Lhs) == 1 && len(x.Rhs) == 1 &&
				outer(varOf(x.Lhs[0]), intType) && varOf(x.Rhs[0]) == index {
				continue
			}
		case *ast.IncDecStmt:
			if x.Tok == token.INC && (outer(varOf(x.X), intType) || outer(varOf(x.X), types.Typ[types.Float64])) {
				continue
			}
		}
		return nil
	}
	return &markedByteSearch{index: index, mark: mark, low: init.Rhs[0], high: cond.Y,
		left: left, right: right, onMatch: success}
}

func (e Emitter) emitMarkedByteSearch(n *ast.ForStmt, ret types.Type, fallback string) string {
	p := e.planMarkedByteSearch(n)
	if p == nil {
		return fallback
	}
	varExpr := func(x ast.Expr) string {
		id := ast.Unparen(x).(*ast.Ident)
		return e.object(e.p.Info.Uses[id], id.Name)
	}
	lo, hi, at := varExpr(p.low), varExpr(p.high), varExpr(p.left.Index)
	a, b := varExpr(p.left.X), varExpr(p.right.X)
	if e.eval(p.low, nil) != lo || e.eval(p.high, nil) != hi || e.eval(p.left.Index, nil) != at ||
		e.eval(p.left.X, nil) != "("+a+").clone()" || e.eval(p.right.X, nil) != "("+b+").clone()" {
		return fallback
	}
	mark := e.object(p.mark, p.mark.Name())
	index := e.object(p.index, p.index.Name())
	// An outer None means the old loop must run, not "no candidate".
	// An inner None is a proved, total window with no match. Bound all
	// observations even if every mark is set; in the fallback, Go can skip a
	// trapping byte read or return before an invalid bound is ever visited.
	return fmt.Sprintf("{\nlet _g_window_hit = {\nlet _g_window_left = %s.bytes();\nlet _g_window_right = %s.bytes();\n"+
		"match (usize::try_from(%s), usize::try_from(%s), usize::try_from(%s)) {\n"+
		"(Ok(lo), Ok(hi), Ok(at)) if lo <= hi && hi < %s.len() && hi < _g_window_right.len() && at < _g_window_left.len() => {\n"+
		"let target = _g_window_left[at];\n"+
		"Some(%s[lo..=hi].iter().zip(&_g_window_right[lo..=hi]).position(|(&used, &value)| !used && value == target).map(|distance| (lo + distance) as i64))\n"+
		"},\n_ => None,\n}\n};\nmatch _g_window_hit {\nSome(Some(_g_hit_index)) => {\nlet mut %s: i64 = _g_hit_index;\n%s},\n"+
		"Some(None) => {},\nNone => %s,\n}\n}\n",
		a, b, lo, hi, at, mark, mark, index, e.seq(p.onMatch, ret), fallback)
}
