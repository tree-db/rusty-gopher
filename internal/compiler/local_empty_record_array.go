package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type localEmptyRecordArrays struct {
	shape map[ast.Node]bool
	units map[*ast.CompositeLit]bool
	views map[*ast.ValueSpec]*types.Array
}

func emptyRecordArray(t types.Type) *types.Array {
	a, ok := t.(*types.Array)
	if !ok || a.Len() > 4096 {
		return nil
	}
	rec, ok := a.Elem().(*types.Struct)
	if !ok || rec.NumFields() != 0 {
		return nil
	}
	return a
}

func emptyRecordLiteral(info *types.Info, x ast.Expr) *ast.CompositeLit {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 0 {
		return nil
	}
	st, ok := info.TypeOf(lit).(*types.Struct)
	if !ok || st.NumFields() != 0 {
		return nil
	}
	return lit
}

// Admit zero-initialized local arrays and empty array literals when used
// only for key-only range and direct stores at their unchanged range keys. These observe array
// length and bounds, not representation or pointer identity. Every other
// owner use (including a capture, slice, call, comparison, or address) keeps
// the original closed path.
func (e Emitter) planLocalEmptyRecordArrays(f *ast.BlockStmt) *localEmptyRecordArrays {
	if !e.production() || e.genericName != "" || f == nil {
		return nil
	}
	info := e.p.Info
	type owner struct {
		spec     *ast.ValueSpec
		mentions map[*ast.Ident]bool
		shape    []ast.Node
		units    []*ast.CompositeLit
		unproved bool
	}
	owners := map[*types.Var]*owner{}
	plan := &localEmptyRecordArrays{shape: map[ast.Node]bool{}, units: map[*ast.CompositeLit]bool{}, views: e.planLocalZeroArrayCopyViews(f)}
	inspectBody := func(visit func(ast.Node)) {
		ast.Inspect(f, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			visit(n)
			return true
		})
	}
	inspectBody(func(n ast.Node) {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Type == nil || len(spec.Values) != 0 {
			return
		}
		id := spec.Names[0]
		v, ok := info.Defs[id].(*types.Var)
		if !ok || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() ||
			e.slots[v] || e.arraySlots[v] || emptyRecordArray(v.Type()) == nil {
			return
		}
		owners[v] = &owner{spec: spec, mentions: map[*ast.Ident]bool{}}
	})
	lookup := func(x ast.Expr) (*ast.Ident, *owner) {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil, nil
		}
		v, _ := info.Uses[id].(*types.Var)
		return id, owners[v]
	}
	inspectBody(func(n ast.Node) {
		switch x := n.(type) {
		case *ast.RangeStmt:
			if x.Value != nil {
				return
			}
			if lit, ok := ast.Unparen(x.X).(*ast.CompositeLit); ok && len(lit.Elts) == 0 && emptyRecordArray(info.TypeOf(lit)) != nil {
				plan.shape[x.X], plan.shape[lit] = true, true
				return
			}
			rangeID, o := lookup(x.X)
			if o == nil {
				return
			}
			o.mentions[rangeID] = true
			o.shape = append(o.shape, x.X, rangeID)

			// With a sole direct store there is no statement that can rewrite
			// the key or replace the typed array before index evaluation.
			if len(x.Body.List) != 1 {
				return
			}
			store, ok := x.Body.List[0].(*ast.AssignStmt)
			if !ok || store.Tok != token.ASSIGN || len(store.Lhs) != 1 || len(store.Rhs) != 1 {
				return
			}
			idx, ok := ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
			if !ok {
				return
			}
			id, indexed := lookup(idx.X)
			key, keyID := x.Key.(*ast.Ident)
			pos, posID := ast.Unparen(idx.Index).(*ast.Ident)
			if indexed != o || !keyID || !posID {
				return
			}
			keyVar, ok := info.ObjectOf(key).(*types.Var)
			if !ok || keyVar != info.Uses[pos] {
				return
			}
			lit := emptyRecordLiteral(info, store.Rhs[0])
			if lit == nil {
				return
			}
			o.mentions[id] = true
			o.shape = append(o.shape, idx)
			o.units = append(o.units, lit)
		}
	})
	// Look through closures here so capture of an outer owner disqualifies it.
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			v, _ := info.Uses[id].(*types.Var)
			if o := owners[v]; o != nil && !o.mentions[id] {
				o.unproved = true
			}
		}
		return true
	})
	for _, o := range owners {
		if o.unproved || len(o.shape) == 0 {
			continue
		}
		plan.shape[o.spec], plan.shape[o.spec.Names[0]], plan.shape[o.spec.Type] = true, true, true
		for _, n := range o.shape {
			plan.shape[n] = true
		}
		for _, lit := range o.units {
			plan.units[lit] = true
		}
	}
	if len(plan.shape) == 0 && len(plan.views) == 0 {
		return nil
	}
	return plan
}

// These arrays admit otherwise unsupported ordinary code. Effects can be
// reached through a helper with no array in its signature or body, so select
// the existing sibling trap fence for the whole admitted typed graph before
// any function is emitted.
func (c *Compiler) collectLocalEmptyRecordArrayOrder() {
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if ok && f.Type.TypeParams == nil && e.planLocalEmptyRecordArrays(f.Body) != nil {
					c.localEmptyRecordArrayOrder = true
					return
				}
			}
		}
	}
}
