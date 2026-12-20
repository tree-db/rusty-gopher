package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Go can treat len(array-expression) as a constant even if computing the
// expression would otherwise trap (for example, reading a nil owner's
// array field). Nonconstant calls and receives make len nonconstant.
func (e Emitter) constantArrayRangeLength(x ast.Expr) bool {
	inert := true
	ast.Inspect(x, func(n ast.Node) bool {
		if !inert {
			return false
		}
		switch a := n.(type) {
		case *ast.FuncLit:
			return false // The body of a literal is not evaluated.
		case *ast.UnaryExpr:
			if a.Op == token.ARROW {
				inert = false
			}
		case *ast.CallExpr:
			t := e.p.Info.Types[a]
			if t.Value != nil {
				return false // A constant call itself has no operand evaluation.
			}
			if !e.p.Info.Types[a.Fun].IsType() {
				inert = false
			}
		}
		return inert
	})
	return inert
}

// Only the value-free array form covered by the checked lowering may
// suppress operand evaluation. An explicit second blank remains distinct.
func (e Emitter) unevaluatedIndexArrayRange(n *ast.RangeStmt) bool {
	if n.Value != nil {
		return false
	}
	t := e.p.Info.TypeOf(n.X)
	if t == nil {
		return false
	}
	_, array := types.Unalias(t).Underlying().(*types.Array)
	return array && e.constantArrayRangeLength(n.X)
}

func (e Emitter) arrayRangeInput(x ast.Expr, arr *types.Array) string {
	// Only evaluated array ranges reach here. An index-only range of a
	// constant length need not evaluate its operand at all.
	e.checkSiblingTrapOrder([]ast.Expr{x}, "array range operand mixes calls with potentially trapping operands")
	if v := e.arraySlotVar(x); v != nil {
		// A value range over a shared array still snapshots the array.
		// Borrow the storage only long enough to copy the scalar values.
		return fmt.Sprintf("{ let _g_snapshot: %s = %s.with_values(|v| std::array::from_fn(|i| v[i].clone())); _g_snapshot }",
			e.valueType(arr, x), e.object(v, v.Name()))
	}
	return e.eval(x, nil)
}

func (e Emitter) evaluateArrayIndexRange(n *ast.RangeStmt) bool {
	if !e.constantArrayRangeLength(n.X) {
		return true
	}
	if n.Value == nil {
		return false
	}
	// The qualified Go gc toolchain evaluates a syntactically present
	// second blank binding's array operand. In particular,
	// "for i, _ := range nilOwner.Array" panics on Go 1.26.3, whereas
	// removing ", _" does not. Eliding a pure, nontrapping evaluation is
	// harmless; for a possible trap, model it only under the pinned profile.
	if !e.inertArrayOperand(n.X) {
		if e.c.heapClasses == "" {
			e.reject(n.X, "potentially trapping array range with explicit blank value requires the pinned Go profile")
		}
		return true
	}
	return false
}

func (e Emitter) inertArrayOperand(x ast.Expr) bool {
	switch v := ast.Unparen(x).(type) {
	case *ast.Ident:
		_, ok := e.p.Info.ObjectOf(v).(*types.Var)
		return ok
	case *ast.SelectorExpr:
		// A real package variable has no receiver to dereference.
		return e.globalVar(v) != nil
	case *ast.CompositeLit:
		for _, value := range v.Elts {
			if pair, ok := value.(*ast.KeyValueExpr); ok {
				value = pair.Value
			}
			if e.p.Info.Types[value].Value == nil {
				return false
			}
		}
		return true
	default:
		return false
	}
}
