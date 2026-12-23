package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A certified row construction retains the original [][]int header,
// independently allocated live rows, and ordinary Go indexed stores. This
// is the initializer ticket only; later users must separately prove that
// the matrix's shape is retained and that any aliases are safe.
type preparedBoundedIntMatrixSeed struct {
	p          *Package
	domain     *closedSubtestIntPairDomain
	owner      *types.Var
	define     *ast.AssignStmt
	loop       *ast.RangeStmt
	inner      *ast.RangeStmt
	outerIndex *types.Var
	innerIndex *types.Var
	value      ast.Expr
}

func plainMatrixSeedSlice(depth int) types.Type {
	var t types.Type = types.Typ[types.Int]
	for i := 0; i < depth; i++ {
		t = types.NewSlice(t)
	}
	return t
}

func exactMatrixSeedMake(p *Package, expr ast.Expr, result types.Type, count *types.Var) bool {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return false
	}
	fun, ok := call.Fun.(*ast.Ident)
	// No arbitrary callee or unsupported builtin spelling is licensed.
	return ok && p.Info.Uses[fun] == types.Universe.Lookup("make") &&
		p.Info.Types[ast.Unparen(call.Args[0])].IsType() &&
		types.Identical(p.Info.TypeOf(call.Args[0]), result) &&
		types.Identical(p.Info.TypeOf(call), result) &&
		p.Info.Uses[closedPairIdent(call.Args[1])] == count
}

func matrixSeedIndex(p *Package, expr ast.Expr, x *types.Var, index *types.Var) bool {
	at, _ := ast.Unparen(expr).(*ast.IndexExpr)
	return at != nil && p.Info.Uses[closedPairIdent(at.X)] == x &&
		p.Info.Uses[closedPairIdent(at.Index)] == index &&
		types.Identical(p.Info.TypeOf(expr), types.NewSlice(types.Typ[types.Int]))
}

func matrixSeedRangeIndex(p *Package, r *ast.RangeStmt) *types.Var {
	if r == nil || r.Tok != token.DEFINE || r.Value != nil || r.Body == nil {
		return nil
	}
	id, _ := r.Key.(*ast.Ident)
	v, _ := p.Info.Defs[id].(*types.Var)
	if v == nil || id.Name == "_" || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return nil
	}
	return v
}

func matrixSeedStore(p *Package, s ast.Stmt) (ast.Expr, ast.Expr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	return ast.Unparen(a.Lhs[0]), ast.Unparen(a.Rhs[0])
}

// Preserve normal amd64 Go int arithmetic, with explicit wrapping for
// intermediate signed operations. The grammar contains no call, index,
// pointer, field, allocated value, short-circuit operand, or hidden alias.
func (q *preparedBoundedIntMatrixSeed) intExpr(raw ast.Expr) string {
	x := ast.Unparen(raw)
	if x == nil {
		return ""
	}
	info := q.p.Info
	tv := info.Types[x]
	if tv.Value != nil {
		if tv.Value.Kind() == constant.Int && types.Identical(types.Default(tv.Type), types.Typ[types.Int]) {
			if v, ok := constant.Int64Val(tv.Value); ok {
				return fmt.Sprintf("%di64", v)
			}
		}
		return ""
	}
	if !types.Identical(info.TypeOf(x), types.Typ[types.Int]) {
		return ""
	}
	switch n := x.(type) {
	case *ast.Ident:
		obj := info.Uses[n]
		if obj == q.domain.width || obj == q.domain.height || obj == q.outerIndex || obj == q.innerIndex {
			return name(n.Name)
		}
	case *ast.BinaryExpr:
		left, right := q.intExpr(n.X), q.intExpr(n.Y)
		if left == "" || right == "" {
			return ""
		}
		op := map[token.Token]string{token.ADD: "wrapping_add", token.SUB: "wrapping_sub", token.MUL: "wrapping_mul"}[n.Op]
		if op != "" {
			return "(" + left + ")." + op + "(" + right + ")"
		}
	}
	return ""
}

func prepareBoundedIntMatrixSeed(p *Package, domain *closedSubtestIntPairDomain) *preparedBoundedIntMatrixSeed {
	if p == nil || p.Info == nil || domain == nil || domain.p != p || domain.child == nil || domain.child.Body == nil ||
		len(domain.child.Body.List) < 3 || len(domain.pairs) == 0 || domain.width == nil || domain.height == nil {
		return nil
	}
	for _, extent := range domain.pairs {
		if extent[0] < 1 || extent[1] < 1 || extent[1] > 1<<20 ||
			extent[0] > (1<<20)/extent[1] {
			return nil
		}
	}
	// The validated correlated domain establishes both dimensions for
	// this child. The seed must occur before any other user statement.
	a, _ := domain.child.Body.List[1].(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	rows, _ := p.Info.Defs[id].(*types.Var)
	if rows == nil || id.Name == "_" || !types.Identical(rows.Type(), plainMatrixSeedSlice(2)) ||
		!exactMatrixSeedMake(p, a.Rhs[0], rows.Type(), domain.height) {
		return nil
	}
	outer, _ := domain.child.Body.List[2].(*ast.RangeStmt)
	y := matrixSeedRangeIndex(p, outer)
	if y == nil || p.Info.Uses[closedPairIdent(outer.X)] != rows || len(outer.Body.List) != 2 {
		return nil
	}
	target, rowMake := matrixSeedStore(p, outer.Body.List[0])
	if !matrixSeedIndex(p, target, rows, y) ||
		!exactMatrixSeedMake(p, rowMake, plainMatrixSeedSlice(1), domain.width) {
		return nil
	}
	inner, _ := outer.Body.List[1].(*ast.RangeStmt)
	x := matrixSeedRangeIndex(p, inner)
	if x == nil || !matrixSeedIndex(p, inner.X, rows, y) || len(inner.Body.List) != 1 {
		return nil
	}
	store, rhs := matrixSeedStore(p, inner.Body.List[0])
	cell, _ := store.(*ast.IndexExpr)
	if cell == nil || !matrixSeedIndex(p, cell.X, rows, y) ||
		p.Info.Uses[closedPairIdent(cell.Index)] != x ||
		!types.Identical(p.Info.TypeOf(cell), types.Typ[types.Int]) {
		return nil
	}
	q := &preparedBoundedIntMatrixSeed{p: p, domain: domain, owner: rows, define: a,
		loop: outer, inner: inner, outerIndex: y, innerIndex: x, value: rhs}
	if q.intExpr(rhs) == "" {
		return nil
	}
	return q
}

// Dormant prepared rendering of exactly the original finite initialization.
// Range captures each initial header length, and every cell destination is
// selected from the current physical outer backing, not a copied host row.
func (q *preparedBoundedIntMatrixSeed) rust() string {
	if q == nil || q.owner == nil || q.intExpr(q.value) == "" {
		return ""
	}
	rows, w, h := name(q.owner.Name()), name(q.domain.width.Name()), name(q.domain.height.Name())
	y, x := name(q.outerIndex.Name()), name(q.innerIndex.Name())
	var out strings.Builder
	fmt.Fprintf(&out, "let %s = crate::go_slice::Slice::<crate::go_slice::Slice<i64>>::make(%s as usize, None);\n", rows, h)
	fmt.Fprintf(&out, "{ let _g_row_end = %s.len(); for %s in 0.._g_row_end {\n", rows, y)
	fmt.Fprintf(&out, "let _g_fresh_row = crate::go_slice::Slice::<i64>::make(%s as usize, None);\n", w)
	fmt.Fprintf(&out, "%s.set(%s as usize, _g_fresh_row);\n", rows, y)
	fmt.Fprintf(&out, "let _g_cell_end = %s.get(%s as usize).len(); for %s in 0.._g_cell_end {\n", rows, y, x)
	fmt.Fprintf(&out, "let _g_destination = %s.get(%s as usize); let _g_index = %s; ", rows, y, x)
	fmt.Fprintf(&out, "let _g_item = %s; _g_destination.set(_g_index as usize, _g_item);\n", q.intExpr(q.value))
	out.WriteString("}\n}\n}\n")
	return out.String()
}
