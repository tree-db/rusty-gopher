package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Prove one direct scalar if followed by a return. This does not infer
// purity from the function name, nor summarize calls, loads, writes,
// dynamic shifts, arithmetic traps, interfaces, or pointer receivers.
func totalScalarBranch(p *Package, d *ast.FuncDecl, f *types.Func) bool {
	if d.Doc != nil {
		for _, line := range d.Doc.List {
			if strings.HasPrefix(line.Text, "//go:") {
				return false
			}
		}
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" || len(d.Body.List) != 2 {
		return false
	}
	scalar := func(t types.Type) bool {
		b, ok := types.Unalias(t).(*types.Basic)
		return ok && b.Kind() != types.Uintptr && b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) != 0
	}
	if !scalar(sig.Results().At(0).Type()) {
		return false
	}
	args := make(map[*types.Var]bool)
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if !scalar(v.Type()) {
			return false
		}
		args[v] = true
	}
	atom := func(x ast.Expr) bool {
		if p.Info.Types[x].Value != nil {
			return true
		}
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return false
		}
		v, _ := p.Info.ObjectOf(id).(*types.Var)
		return args[v]
	}
	var condition func(ast.Expr) bool
	condition = func(x ast.Expr) bool {
		if atom(x) {
			return true
		}
		b, ok := ast.Unparen(x).(*ast.BinaryExpr)
		if !ok {
			return false
		}
		switch b.Op {
		case token.LAND, token.LOR:
			return condition(b.X) && condition(b.Y)
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return atom(b.X) && atom(b.Y)
		}
		return false
	}
	result := func(s ast.Stmt) bool {
		r, ok := s.(*ast.ReturnStmt)
		return ok && len(r.Results) == 1 && atom(r.Results[0])
	}
	b, ok := d.Body.List[0].(*ast.IfStmt)
	return ok && b.Init == nil && b.Else == nil && len(b.Body.List) == 1 &&
		condition(b.Cond) && result(b.Body.List[0]) && result(d.Body.List[1])
}

// A pure callee is not by itself an excuse to reorder the Go evaluation
// of potentially trapping arguments; require exact, unchanged bounds.
func (e Emitter) totalScalarInputs(call *ast.CallExpr) bool {
	return e.countedIntScalarCalls[call] || e.rangeTotalScalarInputs(call)
}

// Keep the older byte-range proof separate: only this fact can enable its
// checked byte-view fallback. A counted integer read says nothing about it.
func (e Emitter) rangeTotalScalarInputs(call *ast.CallExpr) bool {
	if call.Ellipsis.IsValid() {
		return false
	}
	hasRangeRead := false
	for _, arg := range call.Args {
		if e.p.Info.Types[arg].Value != nil {
			continue
		}
		switch x := ast.Unparen(arg).(type) {
		case *ast.Ident:
			v, ok := e.p.Info.ObjectOf(x).(*types.Var)
			if ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() {
				continue
			}
		case *ast.IndexExpr:
			if e.safeByteRangeReads[x] {
				hasRangeRead = true
				continue
			}
		}
		return false
	}
	return hasRangeRead
}

// The only dynamic indexed operands certified here use the exact fresh key
// and byte-slice formal of the same enclosing range. The header and key may
// not be rebound or addressed anywhere in the function. No closures are
// summarized. Backing bytes are still read live and can change.
func (e Emitter) planSafeByteRangeReads(body *ast.BlockStmt, sig *types.Signature) map[*ast.IndexExpr]bool {
	info := e.p.Info
	formal := make(map[*types.Var]bool)
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if goBytes(v.Type()) {
			formal[v] = true
		}
	}
	if len(formal) == 0 {
		return nil
	}
	obj := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	change := make(map[*types.Var]bool)
	type candidate struct {
		loop        *ast.RangeStmt
		header, key *types.Var
	}
	var ranges []candidate
	hasClosure := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			hasClosure = true
			return false
		case *ast.AssignStmt:
			for _, x := range n.Lhs {
				change[obj(x)] = true
			}
		case *ast.IncDecStmt:
			change[obj(n.X)] = true
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				change[obj(n.X)] = true
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				change[obj(n.Key)], change[obj(n.Value)] = true, true
			}
			if n.Tok != token.DEFINE || n.Value != nil || !formal[obj(n.X)] {
				return true
			}
			id, _ := ast.Unparen(n.Key).(*ast.Ident)
			k, _ := info.Defs[id].(*types.Var)
			if k != nil && k.Name() != "_" {
				ranges = append(ranges, candidate{n, obj(n.X), k})
			}
		}
		return true
	})
	if hasClosure {
		return nil
	}
	var result map[*ast.IndexExpr]bool
	for _, r := range ranges {
		if change[r.header] || change[r.key] {
			continue
		}
		ast.Inspect(r.loop.Body, func(node ast.Node) bool {
			if x, ok := node.(*ast.IndexExpr); ok && obj(x.X) == r.header && obj(x.Index) == r.key {
				if result == nil {
					result = make(map[*ast.IndexExpr]bool)
				}
				result[x] = true
			}
			return true
		})
	}
	return result
}
