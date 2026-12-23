package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Same-package source may build the live topology directly rather
// than calling enqueue. This proof retains a finite chain of two
// in-place allocations on the original List storage.
type preparedRecursiveOuterPairSeed struct {
	function *types.Func
	code     string
}

func outerSeedAssignment(s ast.Stmt) (ast.Expr, ast.Expr) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	return ast.Unparen(a.Lhs[0]), ast.Unparen(a.Rhs[0])
}

// A selector must refer to the same instantiated field, not merely still
// use a similarly named field after copying, promotion, or aliasing.
func outerSeedField(p *Package, x ast.Expr, want *types.Named) (ast.Expr, *types.Var) {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	pick := p.Info.Selections[s]
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 {
		return nil, nil
	}
	recv, _ := pick.Recv().(*types.Pointer)
	if recv == nil || !types.Identical(recv.Elem(), want) {
		return nil, nil
	}
	row, _ := want.Underlying().(*types.Struct)
	index := pick.Index()[0]
	obj, _ := pick.Obj().(*types.Var)
	if row == nil || obj == nil || index < 0 || index >= row.NumFields() ||
		row.Field(index).Origin() != obj.Origin() {
		return nil, nil
	}
	return s.X, row.Field(index)
}

func outerSeedPayload(p *Package, raw ast.Expr, node *concreteRecursiveScalarLayout,
	backlink func(ast.Expr) bool) (payload, edge *types.Var, value int64, ok bool) {
	n, _ := ast.Unparen(raw).(*ast.UnaryExpr)
	if n == nil || n.Op != token.AND || !types.Identical(p.Info.TypeOf(n), types.NewPointer(node.runtime.named)) {
		return nil, nil, 0, false
	}
	lit, _ := ast.Unparen(n.X).(*ast.CompositeLit)
	want := 1
	if backlink != nil {
		want++
	}
	if lit == nil || len(lit.Elts) != want || !types.Identical(p.Info.TypeOf(lit), node.runtime.named) {
		return nil, nil, 0, false
	}
	row := node.runtime.named.Underlying().(*types.Struct)
	formal := node.runtime.named.Origin().TypeParams().At(0)
	for _, item := range lit.Elts {
		kv, _ := item.(*ast.KeyValueExpr)
		if kv == nil {
			return nil, nil, 0, false
		}
		k, _ := kv.Key.(*ast.Ident)
		key, _ := p.Info.Uses[k].(*types.Var)
		field := -1
		for i := range row.NumFields() {
			if key != nil && row.Field(i).Origin() == key.Origin() {
				field = i
			}
		}
		if field < 0 {
			return nil, nil, 0, false
		}
		f := row.Field(field)
		switch {
		case node.runtime.edge[f] && edge == nil && backlink != nil && backlink(kv.Value):
			edge = f
		case payload == nil && types.Identical(node.origin.Field(field).Type(), formal) &&
			types.Identical(f.Type(), types.Typ[types.Int]):
			tv := p.Info.Types[ast.Unparen(kv.Value)]
			if tv.Value == nil || tv.Value.Kind() != constant.Int || !types.Identical(tv.Type, f.Type()) {
				return nil, nil, 0, false
			}
			var exact bool
			value, exact = constant.Int64Val(tv.Value)
			if !exact {
				return nil, nil, 0, false
			}
			payload = f
		default:
			return nil, nil, 0, false
		}
	}
	return payload, edge, value, payload != nil && (backlink == nil || edge != nil)
}

func prepareRecursiveOuterPairSeed(p *Package, d *ast.FuncDecl, prod *recursiveOuterProducer,
	r recursiveOuterProducerRoles, family *recursiveScalarBodyFamily, factoryRust, ownerRust, nodeRust, symbol string) *preparedRecursiveOuterPairSeed {
	if p == nil || p.Type == nil || p.Info == nil || d == nil || d.Body == nil || d.Recv != nil ||
		len(d.Body.List) != 6 || prod == nil || prod.layout == nil || family == nil || family.node == nil ||
		family.owner != prod.layout.inner || r.ctor == nil || factoryRust == "" || ownerRust == "" || nodeRust == "" || symbol == "" {
		return nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	orig, _ := p.Info.Defs[r.ctor.Name].(*types.Func)
	if f == nil || orig == nil || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() ||
		d.Name.Name == "_" || d.Name.IsExported() {
		return nil
	}
	outer, inner, node := prod.layout, prod.layout.inner, family.node
	sig := f.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), types.NewPointer(outer.named)) {
		return nil
	}
	owner, ctor, instantiated := samePackageRecursiveExampleCtor(p, d)
	if owner == nil || ctor != orig || !types.Identical(instantiated, outer.named) {
		return nil
	}
	// Resolve the same owner member and the same front/back field variables
	// on every operand. The fields are chosen only from the actual typed
	// storage path. No accessor or constructor name is treated as authority.
	anchor := func(raw ast.Expr) (*types.Var, *types.Var) {
		base, field := outerSeedField(p, raw, inner.named)
		recv, ownerField := outerSeedField(p, base, outer.named)
		if field == nil || !inner.targets[field] || ownerField == nil ||
			!outer.strong[ownerField] || listIdent(p.Info, recv) != owner {
			return nil, nil
		}
		return ownerField, field
	}
	frontRaw, firstRaw := outerSeedAssignment(d.Body.List[1])
	list, first := anchor(frontRaw)
	firstField, _, a, valid := outerSeedPayload(p, firstRaw, node, nil)
	if list == nil || first == nil || !valid {
		return nil
	}
	front := func(raw ast.Expr) bool {
		field, claim := anchor(raw)
		return field == list && claim == first
	}
	nextRaw, secondRaw := outerSeedAssignment(d.Body.List[2])
	nextBase, next := outerSeedField(p, nextRaw, node.runtime.named)
	secondField, prev, b, valid := outerSeedPayload(p, secondRaw, node, front)
	if !valid || secondField != firstField || next == nil || prev == nil || next == prev ||
		!node.runtime.edge[next] || !front(nextBase) {
		return nil
	}
	backRaw, aliasRaw := outerSeedAssignment(d.Body.List[3])
	other, back := anchor(backRaw)
	aliasBase, alias := outerSeedField(p, aliasRaw, node.runtime.named)
	if other != list || back == first || back == nil || alias != next || !front(aliasBase) {
		return nil
	}
	countRaw, stored := outerSeedAssignment(d.Body.List[4])
	base, count := outerSeedField(p, countRaw, outer.named)
	tv := p.Info.Types[stored]
	last, _ := d.Body.List[5].(*ast.ReturnStmt)
	if count == nil || outer.strong[count] || listIdent(p.Info, base) != owner ||
		tv.Value == nil || tv.Value.Kind() != constant.Int || !types.Identical(tv.Type, types.Typ[types.Int]) ||
		last == nil || len(last.Results) != 1 || listIdent(p.Info, last.Results[0]) != owner {
		return nil
	}
	n, exact := constant.Int64Val(tv.Value)
	if !exact || n != 2 {
		return nil
	}

	// The fresh owner and current front keep both recursive allocations in
	// one live arena. Only node fields are weak. The owner's two endpoint
	// slots retain true strong aliases; none of the node payloads are copied
	// into the endpoint, and no RefCell borrow spans another live update.
	listField, head, tail, payload, successor, previous := name(list.Name()), name(first.Name()), name(back.Name()),
		name(firstField.Name()), name(next.Name()), name(prev.Name())
	rust := fmt.Sprintf("pub(crate) fn %s() -> %s {\n", symbol, recursiveScalarOuterPtr(ownerRust))
	rust += fmt.Sprintf("let _g_owner = %s();\nlet _g_list = _g_owner.with(|v| v.%s.clone());\n", factoryRust, listField)
	rust += fmt.Sprintf("let _g_first = crate::go_recursive_record::RecursivePtr::new_with(|| %s { %s: %di64, ..Default::default() });\n", nodeRust, payload, a)
	rust += fmt.Sprintf("_g_list.with_mut(|v| v.%s = _g_first);\n", head)
	rust += fmt.Sprintf("let _g_front = _g_list.with(|v| v.%s.clone());\n", head)
	rust += fmt.Sprintf("let _g_second = crate::go_recursive_record::RecursivePtr::new_with(|| %s { %s: %di64, %s: _g_front.to_edge(), ..Default::default() });\n", nodeRust, payload, b, previous)
	rust += fmt.Sprintf("_g_front.update_edge(|v| &mut v.%s, _g_second);\nlet _g_back = _g_list.with(|v| v.%s.clone()).load_edge(|v| &v.%s);\n", successor, head, successor)
	rust += fmt.Sprintf("_g_list.with_mut(|v| v.%s = _g_back);\n_g_owner.with_mut(|v| v.%s = %di64);\n_g_owner\n}\n", tail, name(count.Name()), n)
	return &preparedRecursiveOuterPairSeed{function: f, code: rust}
}
