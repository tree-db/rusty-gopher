package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type stringMismatchRange struct {
	left, right, count *types.Var
	rightExpr, dest    ast.Expr
}

// Prove only a no-call, no-alias-to-slots reduction. The optimization
// borrows immutable bytes already in ordinary by-value parameters; no
// application operation can run under those borrows or observe a partial
// update to the int accumulator. The original loop is emitted first.
func (e Emitter) planStringMismatchRanges(f *ast.FuncDecl, sig *types.Signature) map[*ast.RangeStmt]stringMismatchRange {
	if !e.production() || e.example || e.genericName != "" || e.mutableRecordEmission ||
		e.c.stdlibCallAudit != nil || f.Body == nil || sig.Recv() != nil || sig.Variadic() ||
		sig.TypeParams().Len() != 0 {
		return nil
	}
	info := e.p.Info
	params := map[*types.Var]bool{}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if types.Identical(v.Type(), types.Typ[types.String]) && !e.slots[v] {
			params[v] = true
		}
	}
	if len(params) < 2 {
		return nil
	}
	varOf := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		v, _ := info.Uses[id].(*types.Var)
		return v
	}
	isOne := func(x ast.Expr) bool {
		v := info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return false
		}
		n, exact := constant.Int64Val(v)
		return exact && n == 1
	}
	countDest := func(stmt ast.Stmt) ast.Expr {
		switch a := stmt.(type) {
		case *ast.IncDecStmt:
			if a.Tok == token.INC {
				return a.X
			}
		case *ast.AssignStmt:
			if len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				return nil
			}
			if a.Tok == token.ADD_ASSIGN && isOne(a.Rhs[0]) {
				return a.Lhs[0]
			}
			sum, ok := ast.Unparen(a.Rhs[0]).(*ast.BinaryExpr)
			if a.Tok == token.ASSIGN && ok && sum.Op == token.ADD &&
				varOf(sum.X) != nil && varOf(sum.X) == varOf(a.Lhs[0]) && isOne(sum.Y) {
				return a.Lhs[0]
			}
		}
		return nil
	}
	found := map[*ast.RangeStmt]stringMismatchRange{}
	ast.Inspect(f.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.LabeledStmt:
			return false
		}
		r, ok := node.(*ast.RangeStmt)
		if !ok || r.Tok != token.DEFINE || r.Value != nil || len(r.Body.List) != 1 {
			return true
		}
		key, ok := r.Key.(*ast.Ident)
		if !ok || key.Name == "_" {
			return true
		}
		idx, _ := info.Defs[key].(*types.Var)
		a := varOf(r.X)
		if idx == nil || !types.Identical(idx.Type(), types.Typ[types.Int]) || !params[a] {
			return true
		}
		fork, ok := r.Body.List[0].(*ast.IfStmt)
		if !ok || fork.Init != nil || fork.Else != nil || len(fork.Body.List) != 1 {
			return true
		}
		cond, ok := ast.Unparen(fork.Cond).(*ast.BinaryExpr)
		if !ok || cond.Op != token.NEQ {
			return true
		}
		left, leftOK := ast.Unparen(cond.X).(*ast.IndexExpr)
		right, rightOK := ast.Unparen(cond.Y).(*ast.IndexExpr)
		if !leftOK || !rightOK || varOf(left.X) != a ||
			varOf(left.Index) != idx || varOf(right.Index) != idx {
			return true
		}
		b := varOf(right.X)
		dest := countDest(fork.Body.List[0])
		if dest == nil || a == b || !params[b] {
			return true
		}
		acc := varOf(dest)
		// A range index is iteration-local, not an outer accumulator.
		// In particular its emitted spelling can also name a shadowed outer int.
		if acc == nil || acc == idx || acc.Name() == idx.Name() || acc.Pos() >= r.Pos() ||
			acc.Pkg() != e.p.Type || acc.Parent() == e.p.Type.Scope() ||
			!types.Identical(acc.Type(), types.Typ[types.Int]) || e.slots[acc] ||
			!byteHeaderDoesNotEscape(e.p, f.Body, a) ||
			!byteHeaderDoesNotEscape(e.p, f.Body, b) ||
			!byteHeaderDoesNotEscape(e.p, f.Body, acc) {
			return true
		}
		found[r] = stringMismatchRange{left: a, right: b, count: acc, rightExpr: right.X, dest: dest}
		return true
	})
	return found
}

func (e Emitter) emitStringMismatchRange(r *ast.RangeStmt, fallback string) string {
	p, ok := e.stringMismatchRanges[r]
	if !ok {
		return fallback
	}
	a := e.object(p.left, p.left.Name())
	b := e.object(p.right, p.right.Name())
	dst := e.object(p.count, p.count.Name())
	if a != name(p.left.Name()) || b != name(p.right.Name()) || dst != name(p.count.Name()) ||
		e.eval(r.X, nil) != "("+a+").clone()" || e.eval(p.rightExpr, nil) != "("+b+").clone()" ||
		e.eval(p.dest, nil) != dst {
		return fallback
	}
	// Rune offsets of an ASCII first string are exactly all byte indices.
	// The second operand can be arbitrary bytes. Equal byte lengths make
	// every staged read total. Keep the real rune-offset/bounds fallback,
	// including valid multibyte and invalid UTF-8, in its original bytes.
	return fmt.Sprintf("{\nlet _g_mismatch_left = %s.bytes();\nlet _g_mismatch_right = %s.bytes();\n"+
		"if _g_mismatch_left.len() == _g_mismatch_right.len() && _g_mismatch_left.is_ascii() {\n"+
		"let _g_mismatch_count = _g_mismatch_left.iter().zip(_g_mismatch_right)"+
		".filter(|&(&a,&b)| a != b).count() as i64;\n"+
		"%s = %s.wrapping_add(_g_mismatch_count);\n"+
		"} else %s}\n", a, b, dst, dst, fallback)
}
