package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeVMReturnSource struct {
	scope *nativeVMScopeStorage
	words *ordinaryWordRecordPlan
	arm   *ast.CaseClause
	pc    *ast.AssignStmt
	guard *ast.IfStmt
	end   *ast.ReturnStmt
	pop   *ast.CallExpr
}

// This is the real opret path from the unchanged evaluator, not an
// unconditional end-of-program return. The old fork retry, relative pc
// and scope index writes, and scope-empty guard remain source statements.
func prepareNativeVMReturnSource(scopes *nativeVMScopeStorage, words *ordinaryWordRecordPlan,
	next, popScope *types.Func, opcode *types.Const) *nativeVMReturnSource {
	if scopes == nil || scopes.addr == nil || words == nil || words.owner == nil ||
		next == nil || popScope == nil || opcode == nil || words.discriminant == nil {
		return nil
	}
	w := scopes.addr.family.wire
	p := w.pkg
	if words.pkg != p || next.Pkg() != p.Type || popScope.Pkg() != p.Type || opcode.Pkg() != p.Type ||
		!types.Identical(opcode.Type(), words.discriminant.Type()) {
		return nil
	}
	d := logicalDecl(p, next)
	if d == nil || d.Body == nil {
		return nil
	}
	q := &nativeVMReturnSource{scope: scopes, words: words}
	for n := range ast.Preorder(d.Body) {
		s, _ := n.(*ast.SwitchStmt)
		if s == nil || s.Init != nil || s.Tag == nil {
			continue
		}
		sel, _ := ast.Unparen(s.Tag).(*ast.SelectorExpr)
		if sel == nil {
			continue
		}
		host := ordinaryIteratorVariable(p.Info, sel.X)
		if host == nil || !types.Identical(host.Type(), types.NewPointer(words.owner)) ||
			nativeVMEntryDirectField(p, sel, host) != words.discriminant {
			continue
		}
		for _, raw := range s.Body.List {
			cc, _ := raw.(*ast.CaseClause)
			if cc == nil || len(cc.List) != 1 {
				continue
			}
			tag, _ := ast.Unparen(cc.List[0]).(*ast.Ident)
			if tag == nil || p.Info.Uses[tag] != opcode {
				continue
			}
			if q.arm != nil || len(cc.Body) != 3 {
				return nil
			}
			q.arm = cc
		}
	}
	if q.arm == nil {
		return nil
	}
	retry, _ := q.arm.Body[0].(*ast.IfStmt)
	q.pc = nativeVMF64Assignment(q.arm.Body[1], token.ASSIGN, 2, 1)
	q.guard, _ = q.arm.Body[2].(*ast.IfStmt)
	if retry == nil || retry.Init != nil || retry.Else != nil || retry.Body == nil || len(retry.Body.List) != 1 ||
		q.pc == nil || scopes.writes[q.pc].receiver != w.env ||
		q.guard == nil || q.guard.Init != nil || q.guard.Else != nil || q.guard.Body == nil || len(q.guard.Body.List) != 1 {
		return nil
	}
	back, _ := retry.Body.List[0].(*ast.BranchStmt)
	if !nativeVMCallActualLoop(p, back) {
		return nil
	}
	advance, f := w.method(q.pc.Rhs[0], 0)
	window := scopes.exprs[ast.Unparen(q.guard.Cond)]
	if advance == nil || f != popScope || window.receiver != w.env || window.method != "empty" {
		return nil
	}
	q.end, _ = q.guard.Body.List[0].(*ast.ReturnStmt)
	if q.end == nil || len(q.end.Results) != 2 {
		return nil
	}
	v := p.Info.Types[q.end.Results[1]].Value
	isBool := v != nil && v.Kind() == constant.Bool && constant.BoolVal(v) && types.Identical(types.Default(p.Info.TypeOf(q.end.Results[1])), types.Typ[types.Bool])
	yes, _ := ast.Unparen(q.end.Results[1]).(*ast.Ident)
	if !isBool || yes == nil || p.Info.Uses[yes] != types.Universe.Lookup("true") {
		return nil
	}
	q.pop, f = w.method(q.end.Results[0], 0)
	if q.pop == nil || f != w.pop {
		return nil
	}
	return q
}

type nativeVMReturnData struct {
	source *nativeVMReturnSource
}

// A nil Data value still means a successful Next. Retained private
// metadata never gains a public data meaning through this exit.
func (q *nativeVMReturnSource) finish(ownsData func(*Package, *ast.CaseClause, *ast.AssignStmt, *ast.IfStmt,
	*ast.ReturnStmt, *ast.CallExpr) bool) *nativeVMReturnData {
	if q == nil || ownsData == nil || !ownsData(q.words.pkg, q.arm, q.pc, q.guard, q.end, q.pop) {
		return nil
	}
	return &nativeVMReturnData{q}
}

func (q *nativeVMReturnData) expr(e Emitter, call *ast.CallExpr) string {
	if q == nil || call == nil || call != q.source.pop || !q.source.scope.active(e) ||
		e.c.ordinaryWordRecords[e.p.Type] != q.source.words {
		return ""
	}
	return nativeVMEmitDataPop(e, q.source.scope.stack.forks.values.storage)
}
