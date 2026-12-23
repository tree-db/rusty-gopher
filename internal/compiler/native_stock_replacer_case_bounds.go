package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const nativeReplacerMaxRowBytes = 1 << 16

type nativeReplacerRowLengths struct {
	binding *types.PkgName
	vectors map[*types.Var]int
}

// Resolve only a checked scalar length, never replace an original operand
// with modeled bytes. Any expression used for this proof still executes
// through the original retained Go AST in the final native renderer.
func (q *nativeReplacerRowLengths) bytes(p *Package, x ast.Expr, budget int) (int, bool) {
	if x == nil || budget <= 0 {
		return 0, false
	}
	x = ast.Unparen(x)
	if v := p.Info.Types[x].Value; v != nil && v.Kind() == constant.String {
		n := len(constant.StringVal(v))
		return n, n <= nativeReplacerMaxRowBytes
	}
	switch a := x.(type) {
	case *ast.Ident:
		v, _ := p.Info.Uses[a].(*types.Var)
		n, found := q.vectors[v]
		return n, found
	case *ast.BinaryExpr:
		if a.Op == token.ADD && types.Identical(p.Info.TypeOf(a), types.Typ[types.String]) {
			l, ok := q.bytes(p, a.X, budget-1)
			r, good := q.bytes(p, a.Y, budget-1)
			return l + r, ok && good && l+r <= nativeReplacerMaxRowBytes
		}
	case *ast.CallExpr:
		if a.Ellipsis.IsValid() || len(a.Args) != 2 || q.binding == nil {
			return 0, false
		}
		checker := nativeReplacerSpreadPlan{binding: q.binding}
		f := checker.stockCall(p, a, "Repeat")
		if f == nil || !externalMathGoSignature(f, []types.BasicKind{types.String, types.Int}, types.String) {
			return 0, false
		}
		run, ok := q.bytes(p, a.Args[0], budget-1)
		v := p.Info.Types[ast.Unparen(a.Args[1])].Value
		if !ok || v == nil || v.Kind() != constant.Int {
			return 0, false
		}
		n, good := constant.Int64Val(v)
		if !good || n < 0 || n > nativeReplacerMaxRowBytes ||
			(run > 0 && n > nativeReplacerMaxRowBytes/int64(run)) {
			return 0, false
		}
		return run * int(n), true
	}
	return 0, false
}

// Keep the live byte header behind a one-loop prefix fill and one
// string conversion. Its byte content is not inferred or baked into Rust.
func (q *nativeReplacerRowLengths) noteFixedByteVector(p *Package, root *ast.FuncDecl, lexical *nativeIEEESignProof, makeStmt, fillStmt, textStmt ast.Stmt) bool {
	if root == nil || root.Body == nil || lexical == nil || lexical.hasGoto[root] {
		return false
	}
	adjacent := false
	for j, stmt := range root.Body.List {
		if stmt == makeStmt && j+2 < len(root.Body.List) &&
			root.Body.List[j+1] == fillStmt && root.Body.List[j+2] == textStmt {
			adjacent = true
		}
	}
	if !adjacent {
		return false
	}
	a, _ := makeStmt.(*ast.AssignStmt)
	fill, _ := fillStmt.(*ast.RangeStmt)
	text, _ := textStmt.(*ast.AssignStmt)
	if a == nil || text == nil || fill == nil || fill.Key == nil || fill.Value != nil ||
		fill.Body == nil || len(fill.Body.List) != 1 || fill.Tok != token.DEFINE ||
		a.Tok != token.DEFINE || text.Tok != token.DEFINE ||
		len(a.Lhs) != 1 || len(a.Rhs) != 1 || len(text.Lhs) != 1 || len(text.Rhs) != 1 {
		return false
	}
	ownerID, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	makeCall, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	outID, _ := ast.Unparen(text.Lhs[0]).(*ast.Ident)
	conv, _ := ast.Unparen(text.Rhs[0]).(*ast.CallExpr)
	if ownerID == nil || makeCall == nil || outID == nil || conv == nil ||
		makeCall.Ellipsis.IsValid() || len(makeCall.Args) != 2 || conv.Ellipsis.IsValid() || len(conv.Args) != 1 {
		return false
	}
	makeID, _ := ast.Unparen(makeCall.Fun).(*ast.Ident)
	owner, _ := p.Info.Defs[ownerID].(*types.Var)
	out, _ := p.Info.Defs[outID].(*types.Var)
	length, small := nativeReplacerInt(p, makeCall.Args[1])
	if makeID == nil || p.Info.Uses[makeID] != types.Universe.Lookup("make") ||
		owner == nil || owner.Pkg() != p.Type || owner.Parent() == p.Type.Scope() ||
		out == nil || out.Pkg() != p.Type || out.Parent() == p.Type.Scope() || lexical.unstable[out] ||
		!types.Identical(owner.Type(), types.NewSlice(types.Typ[types.Uint8])) ||
		!types.Identical(out.Type(), types.Typ[types.String]) || !p.Info.Types[conv.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(conv), types.Typ[types.String]) || !small || length < 0 {
		return false
	}
	fillOwner, _ := ast.Unparen(fill.X).(*ast.Ident)
	convOwner, _ := ast.Unparen(conv.Args[0]).(*ast.Ident)
	key, _ := ast.Unparen(fill.Key).(*ast.Ident)
	store, _ := fill.Body.List[0].(*ast.AssignStmt)
	if key == nil || fillOwner == nil || convOwner == nil || p.Info.Uses[fillOwner] != owner ||
		p.Info.Uses[convOwner] != owner || store == nil || store.Tok != token.ASSIGN ||
		len(store.Lhs) != 1 || len(store.Rhs) != 1 {
		return false
	}
	index, _ := ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
	byteConv, _ := ast.Unparen(store.Rhs[0]).(*ast.CallExpr)
	if index == nil || byteConv == nil || byteConv.Ellipsis.IsValid() || len(byteConv.Args) != 1 ||
		!p.Info.Types[byteConv.Fun].IsType() || !types.Identical(p.Info.TypeOf(byteConv), types.Typ[types.Uint8]) {
		return false
	}
	iter, _ := p.Info.Defs[key].(*types.Var)
	x, _ := ast.Unparen(index.X).(*ast.Ident)
	i, _ := ast.Unparen(index.Index).(*ast.Ident)
	arg, _ := ast.Unparen(byteConv.Args[0]).(*ast.Ident)
	if iter == nil || x == nil || i == nil || arg == nil ||
		p.Info.Uses[x] != owner || p.Info.Uses[i] != iter || p.Info.Uses[arg] != iter {
		return false
	}
	for u, obj := range p.Info.Uses {
		if obj == owner && u != fillOwner && u != convOwner && u != x {
			return false
		}
	}
	if q.vectors == nil {
		q.vectors = map[*types.Var]int{}
	}
	q.vectors[out] = int(length)
	return true
}
