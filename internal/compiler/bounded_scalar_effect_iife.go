package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A demanded immediate scalar result may execute one closed scalar effect
// before returning a constant. Its callers establish the evaluation site:
// a single eager initializer or one fixed-array range destination. This
// is deliberately not a new general expression or function-value route.
type boundedScalarEffectIIFE struct {
	effect ast.Stmt
	result *types.Basic
	value  ast.Expr
}

func ordinaryEffectScalar(t types.Type) bool {
	b, exact := t.(*types.Basic)
	return exact && (b == types.Typ[types.Bool] || b == types.Typ[types.Int])
}

func proveBoundedScalarEffectIIFE(p *Package, x ast.Expr, accept func(*types.Var, ast.Stmt) bool) (*ast.CallExpr, *boundedScalarEffectIIFE) {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit)
	if !ok || lit.Body == nil || len(lit.Body.List) != 2 {
		return nil, nil
	}
	sig, _ := p.Info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil, nil
	}
	result := sig.Results().At(0).Type()
	ret, ok := lit.Body.List[1].(*ast.ReturnStmt)
	if !ordinaryEffectScalar(result) || !types.Identical(p.Info.TypeOf(call), result) ||
		!ok || len(ret.Results) != 1 || p.Info.Types[ret.Results[0]].Value == nil {
		return nil, nil
	}
	effect := lit.Body.List[0]
	var operand ast.Expr
	switch s := effect.(type) {
	case *ast.AssignStmt:
		if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 ||
			p.Info.Types[s.Rhs[0]].Value == nil {
			return nil, nil
		}
		operand = s.Lhs[0]
	case *ast.IncDecStmt:
		if s.Tok != token.INC && s.Tok != token.DEC {
			return nil, nil
		}
		operand = s.X
	default:
		return nil, nil
	}
	id, ok := ast.Unparen(operand).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	if !ok || v.IsField() || v.Pkg() != p.Type || !ordinaryEffectScalar(v.Type()) ||
		!accept(v, effect) {
		return nil, nil
	}
	return call, &boundedScalarEffectIIFE{effect, result.(*types.Basic), ret.Results[0]}
}

func (e Emitter) emitBoundedScalarEffectIIFE(p *boundedScalarEffectIIFE) string {
	// The proof excludes nested control flow and arbitrary calls. Keep the
	// caller's typed places, but never inherit any control targets.
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels, child.forLabelUses = nil, nil
	return "{ " + child.stmt(p.effect, nil) + child.eval(p.value, p.result) + " }"
}

// With one blank initializer and scalar slots only, the unchanged checked
// Go InitOrder fixes where the effect is demanded. Every other initializer
// must be a constant or a direct read of another such slot.
func checkedClosedScalarEffectInitializers(plan *closedPackageInitPlan) map[*ast.CallExpr]*boundedScalarEffectIIFE {
	if len(plan.units) != 1 || len(plan.globals) == 0 {
		return nil
	}
	u := plan.units[0]
	if len(u.pkg.Files) != 1 || len(u.pkg.Files[0].Imports) != 0 || u.pkg.ForTest != "" {
		return nil
	}
	for v := range plan.globals {
		if v.Exported() || !ordinaryEffectScalar(v.Type()) {
			return nil
		}
	}
	pending := map[*ast.CallExpr]*boundedScalarEffectIIFE{}
	for _, row := range u.initializers {
		if len(row.destinations) != 1 {
			return nil
		}
		dst := row.destinations[0]
		if dst.Name() == "_" {
			call, effect := proveBoundedScalarEffectIIFE(u.pkg, row.expression, func(v *types.Var, s ast.Stmt) bool {
				_, assignment := s.(*ast.AssignStmt)
				return assignment && plan.globals[v]
			})
			if effect == nil || len(pending) != 0 {
				return nil
			}
			pending[call] = effect
			continue
		}
		if !plan.globals[dst] {
			return nil
		}
		if u.pkg.Info.Types[row.expression].Value != nil {
			continue
		}
		id, _ := ast.Unparen(row.expression).(*ast.Ident)
		if id == nil {
			return nil
		}
		from, _ := u.pkg.Info.Uses[id].(*types.Var)
		if !plan.globals[from] {
			return nil
		}
	}
	return pending
}

type effectfulArrayRangeDestination struct {
	array *types.Var
	index *boundedScalarEffectIIFE
}

func (e Emitter) planEffectfulArrayRangeDestination(n *ast.RangeStmt) *effectfulArrayRangeDestination {
	if !e.production() || e.genericName != "" || e.staticDefers || e.typedRecover != nil ||
		n.Tok != token.ASSIGN || n.Key == nil || n.Value != nil {
		return nil
	}
	x, ok := ast.Unparen(n.X).(*ast.CompositeLit)
	if !ok || len(x.Elts) != 0 {
		return nil
	}
	source, ok := e.p.Info.TypeOf(x).(*types.Array)
	if !ok || !types.Identical(source.Elem(), types.Typ[types.Int]) {
		return nil
	}
	i, ok := ast.Unparen(n.Key).(*ast.IndexExpr)
	if !ok {
		return nil
	}
	id, ok := ast.Unparen(i.X).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	if !ok || v.IsField() || v.Pkg() != e.p.Type || v.Parent() == nil ||
		v.Parent() == e.p.Type.Scope() || e.slots[v] || e.arraySlots[v] || e.recursiveBorrow[v] != "" {
		return nil
	}
	array, ok := v.Type().(*types.Array)
	if !ok || !types.Identical(array.Elem(), types.Typ[types.Int]) {
		return nil
	}
	_, plan := proveBoundedScalarEffectIIFE(e.p, i.Index, func(w *types.Var, _ ast.Stmt) bool {
		return w.Parent() != nil && w.Parent() != e.p.Type.Scope() && !e.slots[w] && e.recursiveBorrow[w] == ""
	})
	if plan == nil || !types.Identical(plan.result, types.Typ[types.Int]) {
		return nil
	}
	k, exact := constant.Int64Val(e.p.Info.Types[plan.value].Value)
	if !exact || k < 0 || k >= array.Len() {
		return nil
	}
	return &effectfulArrayRangeDestination{v, plan}
}
