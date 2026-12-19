package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
)

// In a two-index suffix the implicit high is len. For an explicit high,
// require a nonnegative constant and a guard for the same header at this
// evaluation point. A full slice may observe cap even when its len is safe.
func byteViewInsideLen(p *Package, s *ast.SliceExpr, up map[ast.Node]ast.Node) bool {
	if s.Slice3 {
		return false
	}
	if s.High == nil {
		return true
	}
	hi := integerConstant(p, s.High)
	if hi == nil {
		return false
	}
	want, ok := constant.Int64Val(hi)
	if !ok || want < 0 {
		return false
	}
	if want == 0 {
		return true
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	v, _ := p.Info.Uses[id].(*types.Var)
	if v == nil {
		return false
	}
	// Climb left-to-right lexical bodies; stop if the exact header
	// could have been rebound since the guard. Each loop entry retests
	// the condition, including later iterations after a suffix rebinding.
	var child ast.Node = s
	for n := up[child]; n != nil; n = up[child] {
		switch a := n.(type) {
		case *ast.BlockStmt:
			found := false
			for _, stmt := range a.List {
				if stmt == child {
					found = true
					break
				}
				if byteHeaderAssigned(p, stmt, v) {
					return false
				}
			}
			if !found {
				return false
			}
		case *ast.IfStmt:
			if child != a.Body || a.Init != nil {
				return false
			}
			if byteLenMinimum(p, a.Cond, v) >= want {
				return true
			}
		case *ast.ForStmt:
			if child != a.Body || a.Init != nil || a.Post != nil || a.Cond == nil {
				return false
			}
			// A previous iteration could have rebound the header.
			return byteLenMinimum(p, a.Cond, v) >= want
		case *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.FuncLit, *ast.FuncDecl:
			return false
		}
		child = n
	}
	return false
}

func byteLenMinimum(p *Package, condition ast.Expr, v *types.Var) int64 {
	if condition == nil {
		return 0
	}
	cmp, ok := ast.Unparen(condition).(*ast.BinaryExpr)
	if !ok || cmp.Op != token.GEQ && cmp.Op != token.GTR {
		return 0
	}
	call, _ := ast.Unparen(cmp.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 {
		return 0
	}
	fn, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if p.Info.Uses[fn] != types.Universe.Lookup("len") || !sameByteHeader(p, call.Args[0], v) {
		return 0
	}
	k := integerConstant(p, cmp.Y)
	if k == nil {
		return 0
	}
	need, ok := constant.Int64Val(k)
	if !ok || need < 0 || need == math.MaxInt64 {
		return 0
	}
	if cmp.Op == token.GTR {
		return need + 1
	}
	return need
}

func byteHeaderAssigned(p *Package, s ast.Stmt, v *types.Var) bool {
	reassigned := false
	ast.Inspect(s, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.AssignStmt:
			for _, dst := range st.Lhs {
				reassigned = reassigned || sameByteHeader(p, dst, v)
			}
		case *ast.RangeStmt:
			if st.Tok == token.ASSIGN {
				reassigned = reassigned || st.Key != nil && sameByteHeader(p, st.Key, v) ||
					st.Value != nil && sameByteHeader(p, st.Value, v)
			}
		}
		return !reassigned
	})
	return reassigned
}

// Reasons this cannot leak the capacity include a closed alias/reference
// proof, no cap call, and each reslice is independently bounded by len.
func (c *Compiler) guardedByteFormal(p *Package, fn *types.Func, pos int) bool {
	proof := fixtureReadProof{
		c: c, active: map[testByteArgument]bool{}, passed: map[testByteArgument]bool{},
		failed: map[testByteArgument]bool{}, capacityHidden: true,
	}
	return proof.function(p, fn, pos)
}
