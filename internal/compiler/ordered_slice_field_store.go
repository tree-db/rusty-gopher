package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type orderedSliceFieldStore struct {
	base, index ast.Expr
	field       *ast.SelectorExpr
	element     types.Type
}

func orderedSliceFieldTarget(p *Package, s *ast.AssignStmt) *orderedSliceFieldStore {
	if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil
	}
	if _, ok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr); !ok {
		return nil
	}
	x, ok := ast.Unparen(s.Lhs[0]).(*ast.IndexExpr)
	if !ok {
		return nil
	}
	f, ok := ast.Unparen(x.X).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	lookup := p.Info.Selections[f]
	if lookup == nil || lookup.Kind() != types.FieldVal || !lookup.Indirect() || len(lookup.Index()) != 1 {
		return nil
	}
	b, ok := ast.Unparen(f.X).(*ast.Ident)
	if !ok {
		return nil
	}
	base, ok := p.Info.ObjectOf(b).(*types.Var)
	if !ok || base.Pkg() != p.Type || base.Parent() == p.Type.Scope() {
		return nil
	}
	ptr, ok := base.Type().(*types.Pointer)
	if !ok {
		return nil
	}
	rec, ok := ptr.Elem().(*types.Named)
	if !ok {
		return nil
	}
	if _, ok := rec.Underlying().(*types.Struct); !ok {
		return nil
	}
	sl, ok := p.Info.TypeOf(f).(*types.Slice)
	if !ok || !genericScalar(sl.Elem()) {
		return nil
	}
	idx := ast.Unparen(x.Index)
	if c := p.Info.Types[idx].Value; c == nil || c.Kind() != constant.Int {
		a, ok := idx.(*ast.Ident)
		if !ok {
			return nil
		}
		v, ok := p.Info.ObjectOf(a).(*types.Var)
		if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
			return nil
		}
		if t, ok := v.Type().(*types.Basic); !ok || t.Info()&types.IsInteger == 0 {
			return nil
		}
	}
	return &orderedSliceFieldStore{base: b, index: idx, field: f, element: sl.Elem()}
}

func (c *Compiler) collectOrderedSliceFieldStores() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				// Match emission, not short-circuit runtime evaluation.
				// An exact Go type or constant expression emits no child
				// runtime code; a dead branch can still emit real Rust.
				if x, ok := n.(ast.Expr); ok {
					t := p.Info.Types[x]
					if t.IsType() || t.Value != nil {
						return false
					}
				}
				s, ok := n.(*ast.AssignStmt)
				if ok && (orderedSliceFieldTarget(p, s) != nil || orderedSliceAppendTarget(p, s) != nil) {
					c.orderedSliceFieldStoreGraph = true
					return false
				}
				return true
			})
		}
	}
}

func (e Emitter) orderedSliceFieldPlan(s *ast.AssignStmt) *orderedSliceFieldStore {
	plan := orderedSliceFieldTarget(e.p, s)
	if plan == nil || e.genericName != "" || e.slotVar(plan.base) != nil || e.slotVar(plan.index) != nil || e.ptrElem(e.p.Info.TypeOf(plan.base)) == nil {
		return nil
	}
	if e.orderedFieldElementCall(s.Rhs[0]) == nil {
		return nil
	}
	return plan
}

func (e Emitter) orderedFieldElementCall(x ast.Expr) *ast.CallExpr {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || e.p.Info.Types[call.Fun].IsType() {
		return nil
	}
	if _, sig := e.functionHandle(e.p.Info.TypeOf(call.Fun)); sig != nil {
		return call
	}
	var fn *types.Func
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ = e.p.Info.ObjectOf(f).(*types.Func)
	case *ast.SelectorExpr:
		if e.p.Info.Selections[f] == nil {
			fn, _ = e.p.Info.ObjectOf(f.Sel).(*types.Func)
		}
	}
	if fn == nil || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() || e.c.pkgs[fn.Pkg().Path()] == nil {
		return nil
	}
	return call
}

func (e Emitter) emitOrderedSliceFieldStore(s *ast.AssignStmt, plan *orderedSliceFieldStore) string {
	e.c.usesOrderedSliceFieldStore = true
	e.c.usesSlice = true
	// Stage receiver identity but not its current header. A lexical RHS
	// may rebind the field (and an LHS nil/bounds fault follows its effects).
	return fmt.Sprintf("{ let _g_store_base = %s; let _g_store_index = %s; let _g_store_rhs = %s; let _g_store_header = _g_store_base.with(|row| row.%s.clone()); _g_store_header.set(usize::try_from(_g_store_index).expect(\"slice index out of range\"), _g_store_rhs); }\n",
		e.eval(plan.base, nil), e.eval(plan.index, nil), e.eval(s.Rhs[0], plan.element), name(plan.field.Sel.Name))
}
