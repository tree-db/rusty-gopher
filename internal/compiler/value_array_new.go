package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// valueArrayNew recognizes an exact builtin value constructor. Existing
// type-argument new and named/zero-size array paths stay outside this lane.
func valueArrayNew(info *types.Info, x ast.Expr) *types.Array {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return nil
	}
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if id == nil || info.Uses[id] != types.Universe.Lookup("new") {
		return nil
	}
	tv := info.Types[ast.Unparen(n.Args[0])]
	if !tv.IsValue() {
		return nil
	}
	a, ok := tv.Type.(*types.Array)
	p, pointer := info.TypeOf(n).(*types.Pointer)
	if !ok || !pointer || a.Len() < 1 || a.Len() > 8192 ||
		!types.Identical(a.Elem(), types.Typ[types.Int]) || !types.Identical(a, p.Elem()) {
		return nil
	}
	return a
}

// Only existing non-nil array handles proven to originate in a fresh
// constructor may be copied as whole array values. A copied handle shares
// storage; copying through it is a new Go array value. Refuse unknown,
// assigned, or address-exposed bindings, even when a read happens to precede
// a later rebind. The typed object's identity disambiguates shadowing.
func (e *Emitter) collectValueArrayNewHandles(body *ast.BlockStmt, sig *types.Signature) {
	e.valueArrayNewSites, e.valueArrayNewHandles = nil, nil
	if body == nil || !e.production() || e.genericName != "" {
		return
	}
	info := e.p.Info
	sites, fits := valueArrayNewFrame(body, info, sig, valueArrayNewFrameWords)
	if len(sites) == 0 {
		return
	}
	if !fits {
		e.reject(body, "array new(value) function cannot prove the bounded array value budget")
	}
	e.valueArrayNewSites = sites
	type binding struct {
		v    *types.Var
		init ast.Expr
	}
	var candidates []binding
	bad := make(map[*types.Var]bool)
	varOf := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	markBad := func(x ast.Expr) {
		if v := varOf(x); v != nil {
			bad[v] = true
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			for _, x := range n.Lhs {
				id, _ := ast.Unparen(x).(*ast.Ident)
				if n.Tok == token.DEFINE && id != nil && info.Defs[id] != nil {
					if len(n.Lhs) == 1 && len(n.Rhs) == 1 {
						if v, ok := info.Defs[id].(*types.Var); ok && fixedArrayPointer(v.Type()) != nil {
							candidates = append(candidates, binding{v, n.Rhs[0]})
						}
					}
					continue
				}
				markBad(x)
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				markBad(n.Key)
				markBad(n.Value)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				markBad(n.X)
			}
		}
		return true
	})
	proved := make(map[*types.Var]bool)
	for _, row := range candidates {
		if !bad[row.v] && (valueArrayNew(info, row.init) != nil || proved[varOf(row.init)]) {
			proved[row.v] = true
		}
	}
	e.valueArrayNewHandles = proved
	e.checkValueArraySnapshotOrder(body)
}

func (e Emitter) provedValueArrayNewHandle(x ast.Expr) bool {
	if !e.production() || e.genericName != "" || fixedArrayPointer(e.p.Info.TypeOf(x)) == nil {
		return false
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		v, _ := e.p.Info.Uses[n].(*types.Var)
		return e.valueArrayNewHandles[v]
	case *ast.CallExpr:
		return e.valueArrayNewSites[n]
	}
	return false
}

func (e Emitter) snapshotValueArrayNew(x ast.Expr) string {
	star, _ := ast.Unparen(x).(*ast.StarExpr)
	if star == nil || fixedArrayPointer(e.p.Info.TypeOf(star.X)) == nil ||
		!e.production() || e.genericName != "" {
		return ""
	}
	if !e.provedValueArrayNewHandle(star.X) {
		e.reject(star, "whole array value read requires a proved non-nil new(value) handle")
	}
	return "(" + e.eval(star.X, nil) + ").snapshot_value()"
}

// This compiler-side bound is in int-sized words, not a claim about a
// platform's exact Rust stack frame. Account conservatively for live array
// bindings, expression values, and additional by-value lowering transfers.
// Over-budget functions remain unsupported before any code is published.
const valueArrayNewFrameWords int64 = 8192

// Count inline cells, not a claimed Rust frame size. Check each nested
// product against a reduced budget before multiplying. A leaf outside the
// known fixed-width scalar layouts does not silently contribute zero.
func valueArrayNewBoundedWords(a *types.Array, ceiling int64) (int64, bool) {
	if ceiling < 0 || a.Len() < 0 {
		return 0, false
	}
	if a.Len() == 0 {
		return 0, true
	}
	switch elem := types.Unalias(a.Elem()).Underlying().(type) {
	case *types.Array:
		words, ok := valueArrayNewBoundedWords(elem, ceiling/a.Len())
		if !ok {
			return 0, false
		}
		return words * a.Len(), true
	case *types.Basic:
		const fixed = types.IsBoolean | types.IsInteger | types.IsFloat
		if elem.Info()&fixed == 0 || elem.Info()&types.IsUntyped != 0 || a.Len() > ceiling {
			return 0, false
		}
		return a.Len(), true
	}
	return 0, false
}

func valueArrayNewFrame(body *ast.BlockStmt, info *types.Info, sig *types.Signature, remaining int64) (map[*ast.CallExpr]bool, bool) {
	sites := make(map[*ast.CallExpr]bool)
	fits := true
	var charge func(types.Type, int64)
	charge = func(t types.Type, copies int64) {
		if !fits || t == nil {
			return
		}
		switch v := types.Unalias(t).Underlying().(type) {
		case *types.Tuple:
			// A Go multi-result call has one tuple type even when none
			// of its components becomes a named caller binding.
			for i := 0; i < v.Len() && fits; i++ {
				charge(v.At(i).Type(), copies)
			}
		case *types.Array:
			words, bounded := valueArrayNewBoundedWords(v, remaining/copies)
			if !bounded {
				fits = false
				return
			}
			remaining -= words * copies
		}
	}
	// These bindings are declared outside body. Named results (including
	// blank ones) are real initialized locals in the emitted function.
	if sig != nil {
		for i := 0; i < sig.Params().Len(); i++ {
			charge(sig.Params().At(i).Type(), 1)
		}
		for i := 0; i < sig.Results().Len(); i++ {
			v := sig.Results().At(i)
			if v.Name() != "" {
				charge(v.Type(), 1)
			}
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		if x, ok := node.(ast.Expr); ok {
			tv := info.Types[x]
			if tv.IsValue() {
				charge(tv.Type, 1)
				if _, snapshot := x.(*ast.StarExpr); snapshot {
					charge(tv.Type, 3)
				}
			}
		}
		switch n := node.(type) {
		case *ast.Ident:
			if v, ok := info.Defs[n].(*types.Var); ok {
				charge(v.Type(), 1)
			}
		case *ast.CallExpr:
			if a := valueArrayNew(info, n); a != nil {
				sites[n] = true
				charge(a, 3)
			}
		}
		return true
	})
	return sites, fits
}

// A non-nil handle proves the copy is valid, not that copying before
// a sibling call is observationally harmless. Refuse these unqualified
// operand groups without enabling the fence for unrelated operations.
func (e Emitter) checkValueArraySnapshotOrder(body *ast.BlockStmt) {
	indexed := make(map[*ast.StarExpr]bool)
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IndexExpr:
			if star, ok := ast.Unparen(n.X).(*ast.StarExpr); ok {
				indexed[star] = true // the index emitter does not take a snapshot
			}
		case *ast.AssignStmt:
			for _, x := range n.Lhs {
				if star, ok := ast.Unparen(x).(*ast.StarExpr); ok {
					indexed[star] = true // an assignment destination is not a read
				}
			}
		}
		return true
	})
	known := make(map[ast.Expr]bool)
	snapshots := make(map[ast.Expr]*ast.StarExpr)
	calls := make(map[ast.Expr]bool)
	scan := func(expr ast.Expr) {
		if known[expr] {
			return
		}
		known[expr] = true
		calls[expr], _ = e.orderEffects(expr)
		ast.Inspect(expr, func(n ast.Node) bool {
			if snapshots[expr] != nil {
				return false
			}
			if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
				return false
			}
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.StarExpr:
				if !indexed[n] && e.provedValueArrayNewHandle(n.X) {
					snapshots[expr] = n
					return false
				}
			}
			return true
		})
	}
	check := func(group []ast.Expr) {
		if len(group) < 2 {
			return
		}
		const diagnostic = "array new(value) snapshot mixes with a sibling call; evaluate it in a separate statement"
		var earlierSnapshot *ast.StarExpr
		earlierCall := false
		for _, expr := range group {
			if expr == nil {
				continue
			}
			scan(expr)
			if calls[expr] && earlierSnapshot != nil {
				e.reject(earlierSnapshot, diagnostic)
			}
			if snap := snapshots[expr]; snap != nil {
				if earlierCall {
					e.reject(snap, diagnostic)
				}
				earlierSnapshot = snap
			}
			earlierCall = earlierCall || calls[expr]
		}
	}
	visited := make(map[ast.Expr]bool)
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case ast.Expr:
			e.walkSiblingTrapGroups([]ast.Expr{n}, func(x ast.Expr) bool {
				if visited[x] {
					return false
				}
				visited[x] = true
				return true
			}, check)
		case *ast.AssignStmt:
			group := append([]ast.Expr(nil), n.Rhs...)
			for _, x := range n.Lhs {
				if _, bare := ast.Unparen(x).(*ast.Ident); !bare {
					group = append(group, x)
				}
			}
			check(group)
		case *ast.ValueSpec:
			check(n.Values)
		case *ast.ReturnStmt:
			check(n.Results)
		}
		return true
	})
}
