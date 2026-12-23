package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// A direct stock call requires its own physical evidence. The retained
// mathFunc wrapper does not authorize another occurrence of the same Fn.
type nativeCommandExpDirectSite struct {
	source *preparedNativeCommandExpSource
	pkg    *Package
	call   *ast.CallExpr
	args   []ast.Expr
	fn     *types.Func
	op     nativeCommandExpOperation
}

func (q *preparedNativeCommandExpSource) prepareExactDirect(c *Compiler, p *Package,
	call *ast.CallExpr) *nativeCommandExpDirectSite {
	if !q.compatible(c) || p == nil || call == nil || call.Ellipsis.IsValid() ||
		c.pkgs[p.ImportPath] != p || !slices.Contains(q.origin.order, p) {
		return nil
	}
	fn := c.standardImportedFunc(p, call)
	op, ok := q.operation(c, fn)
	if !ok || !nativeCommandExpOperands(p, call, op) {
		return nil
	}
	return &nativeCommandExpDirectSite{source: q, pkg: p, call: call, args: slices.Clone(call.Args), fn: fn, op: op}
}

func nativeCommandExpOperands(p *Package, call *ast.CallExpr, op nativeCommandExpOperation) bool {
	if p == nil || p.Info == nil || p.Type == nil || call == nil || call.Ellipsis.IsValid() ||
		len(call.Args) != op.arity {
		return false
	}
	for _, expr := range call.Args {
		x := ast.Unparen(expr)
		tv, ok := p.Info.Types[x]
		if !ok || tv.Type == nil || !types.AssignableTo(tv.Type, types.Typ[types.Float64]) {
			return false
		}
		if tv.Value != nil {
			continue
		}
		// Only a plain local/parameter read. Leave effectful arguments,
		// dynamic conversions, globals, and pointer loads unprepared.
		id, _ := x.(*ast.Ident)
		if id == nil {
			return false
		}
		v, _ := p.Info.Uses[id].(*types.Var)
		if v == nil || v.Pkg() != p.Type || v.IsField() || v.Parent() == nil ||
			v.Parent() == p.Type.Scope() || v.Pos() == token.NoPos {
			return false
		}
	}
	return true
}

func (q *emittedNativeCommandExp) renderExactPreparedDirect(e Emitter, site *nativeCommandExpDirectSite) string {
	if q == nil || q.plan == nil || site == nil || site.source == nil || site.call == nil ||
		e.c == nil || e.p != site.pkg || q.plan.compiler != e.c || q.plan.source != site.source ||
		!slices.Equal(site.call.Args, site.args) || e.c.standardImportedFunc(e.p, site.call) != site.fn ||
		!nativeCommandExpOperands(e.p, site.call, site.op) {
		return ""
	}
	op, ok := q.plan.operation(e.c, site.fn)
	if !ok || op != site.op {
		return ""
	}
	// Keep the existing actual same-command startup token obligation for
	// native code emission. This site alone cannot evaluate anything.
	return q.directRust(e, site.call)
}
