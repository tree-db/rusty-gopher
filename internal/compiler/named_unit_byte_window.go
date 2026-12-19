package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Keep this new contents proof on explicitly named test files only. The
// receiving method must be direct and concrete, not an interface, a
// promoted method, or an adapted receiver. Checked transitive dataflow
// below rejects storing, mutating or returning the byte backing.
func (c *Compiler) namedUnitHiddenByteCapacity(p *Package, x *ast.CallExpr, parents []ast.Node) bool {
	if !c.namedStockTestMode || !strings.HasSuffix(c.fs.PositionFor(x.Pos(), false).Filename, "_test.go") {
		return false
	}
	for i := len(parents) - 1; i >= 0; i-- {
		if _, ok := parents[i].(*ast.ParenExpr); ok {
			continue
		}
		call, ok := parents[i].(*ast.CallExpr)
		if !ok || call.Ellipsis.IsValid() {
			return false
		}
		f, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		sel := p.Info.Selections[f]
		if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 {
			return false
		}
		fn, ok := sel.Obj().(*types.Func)
		if !ok || fn.Pkg() != p.Type {
			return false
		}
		recv := fn.Type().(*types.Signature).Recv()
		if recv == nil || !types.Identical(recv.Type(), sel.Recv()) || types.IsInterface(recv.Type()) {
			return false
		}
		for pos, arg := range call.Args {
			if ast.Unparen(arg) == x {
				proof := fixtureReadProof{c: c, active: map[testByteArgument]bool{}, passed: map[testByteArgument]bool{},
					failed: map[testByteArgument]bool{}, capacityHidden: true, namedUnitRangeWindows: true}
				return proof.function(p, fn, pos)
			}
		}
		return false
	}
	return false
}

// For p[n:i], a fresh index i ranging over the same unchanged p is
// below len(p). A plain integer lower bound n may still be invalid;
// the ordinary slice lowering checks that independently. The spare
// capacity cannot affect either result. We do not rely on bounds checks
// being elided, on n's relation to i, or on any alias having equal len.
func namedTestRangeByteWindow(p *Package, s *ast.SliceExpr, up map[ast.Node]ast.Node) bool {
	if s.Slice3 || s.Low == nil || s.High == nil {
		return false
	}
	host, _ := ast.Unparen(s.X).(*ast.Ident)
	lo, _ := ast.Unparen(s.Low).(*ast.Ident)
	high, _ := ast.Unparen(s.High).(*ast.Ident)
	if host == nil || lo == nil || high == nil ||
		!types.Identical(p.Info.TypeOf(lo), types.Typ[types.Int]) ||
		!types.Identical(p.Info.TypeOf(high), types.Typ[types.Int]) {
		return false
	}
	v, _ := p.Info.Uses[host].(*types.Var)
	idx, _ := p.Info.Uses[high].(*types.Var)
	if v == nil || idx == nil {
		return false
	}
	for a := up[s]; a != nil; a = up[a] {
		switch n := a.(type) {
		case *ast.RangeStmt:
			id, _ := n.Key.(*ast.Ident)
			if id == nil || n.Tok != token.DEFINE || p.Info.Defs[id] != idx ||
				!sameByteHeader(p, n.X, v) || s.Pos() < n.Body.Pos() || s.End() > n.Body.End() ||
				byteHeaderAssigned(p, n.Body, v) || byteHeaderAssigned(p, n.Body, idx) {
				return false
			}
			safe := true
			safeTarget := func(x ast.Expr) bool {
				id, _ := ast.Unparen(x).(*ast.Ident)
				return id == nil || p.Info.Uses[id] != v && p.Info.Uses[id] != idx
			}
			ast.Inspect(n.Body, func(x ast.Node) bool {
				if !safe {
					return false
				}
				switch q := x.(type) {
				case *ast.UnaryExpr:
					if q.Op == token.AND {
						safe = safeTarget(q.X)
					}
				case *ast.IncDecStmt:
					safe = safeTarget(q.X)
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					safe = false
				}
				return safe
			})
			return safe
		case *ast.FuncLit, *ast.FuncDecl:
			return false
		}
	}
	return false
}
