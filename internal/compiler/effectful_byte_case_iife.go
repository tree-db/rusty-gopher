package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// An ordinary switch already stages its owned string tag before the cases.
// Here a single selected case owns a same-slice store followed by a local
// result. Keep the exception at this consumer, not in the general evaluator.
type effectfulByteCaseIIFE struct {
	clause *ast.CaseClause
	call   *ast.CallExpr
	store  *ast.AssignStmt
	result ast.Expr
}

const effectfulByteCaseMaxExtent = 64

func (e Emitter) planEffectfulByteCase(previous ast.Stmt, branch *ast.SwitchStmt) *effectfulByteCaseIIFE {
	if !e.production() || e.genericName != "" || e.staticDefers || e.typedRecover != nil ||
		branch.Init != nil || branch.Tag == nil || switchHasFallthrough(branch) {
		return nil
	}
	info := e.p.Info
	decl, _ := previous.(*ast.AssignStmt)
	if decl == nil || decl.Tok != token.DEFINE || len(decl.Lhs) != 1 || len(decl.Rhs) != 1 {
		return nil
	}
	id, _ := decl.Lhs[0].(*ast.Ident)
	if id == nil {
		return nil
	}
	owner, _ := info.Defs[id].(*types.Var)
	if owner == nil || owner.Pkg() != e.p.Type || owner.Parent() == nil || owner.Parent() == e.p.Type.Scope() ||
		e.slots[owner] || !types.Identical(owner.Type(), types.NewSlice(types.Typ[types.Byte])) {
		return nil
	}
	bound, _ := ast.Unparen(decl.Rhs[0]).(*ast.CompositeLit)
	if bound == nil || bound.Type == nil || !types.Identical(info.TypeOf(bound), owner.Type()) ||
		len(bound.Elts) == 0 || len(bound.Elts) > effectfulByteCaseMaxExtent {
		return nil
	}
	constantByte := func(x ast.Expr) bool {
		value := info.Types[x].Value
		if value == nil || value.Kind() != constant.Int {
			return false
		}
		b, ok := constant.Uint64Val(value)
		return ok && b <= 255
	}
	for _, item := range bound.Elts {
		if !constantByte(item) {
			return nil
		}
	}
	tag, _ := ast.Unparen(branch.Tag).(*ast.CallExpr)
	if tag == nil || !types.Identical(info.TypeOf(tag), types.Typ[types.String]) {
		return nil
	}
	snapshot := byteSnapshotInput(e.p, tag)
	if snapshot == nil {
		return nil
	}
	snapshotID, _ := ast.Unparen(snapshot).(*ast.Ident)
	if snapshotID == nil || info.Uses[snapshotID] != owner {
		return nil
	}

	// The literal is adjacent to the switch, the tag owns a snapshot,
	// and every other case operand is constant. Nothing can rebind or
	// resize the header between declaration and the one proved store.
	var plan *effectfulByteCaseIIFE
	for _, raw := range branch.Body.List {
		clause := raw.(*ast.CaseClause)
		for _, x := range clause.List {
			if value := info.Types[x].Value; value != nil && value.Kind() == constant.String {
				continue
			}
			if plan != nil {
				return nil
			}
			plan = e.proveEffectfulByteCase(clause, x, owner, len(bound.Elts), constantByte)
			if plan == nil {
				return nil
			}
		}
	}
	return plan
}

func (e Emitter) proveEffectfulByteCase(clause *ast.CaseClause, x ast.Expr, owner *types.Var, extent int,
	constantByte func(ast.Expr) bool) *effectfulByteCaseIIFE {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	lit, _ := ast.Unparen(call.Fun).(*ast.FuncLit)
	if lit == nil || lit.Body == nil || len(lit.Body.List) != 2 {
		return nil
	}
	info := e.p.Info
	sig, _ := info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(info.TypeOf(call), types.Typ[types.String]) {
		return nil
	}
	write, _ := lit.Body.List[0].(*ast.AssignStmt)
	ret, _ := lit.Body.List[1].(*ast.ReturnStmt)
	if write == nil || write.Tok != token.ASSIGN || len(write.Lhs) != 1 || len(write.Rhs) != 1 ||
		ret == nil || len(ret.Results) != 1 || !constantByte(write.Rhs[0]) {
		return nil
	}
	place, _ := ast.Unparen(write.Lhs[0]).(*ast.IndexExpr)
	if place == nil || !types.Identical(info.TypeOf(place), types.Typ[types.Byte]) {
		return nil
	}
	host, _ := ast.Unparen(place.X).(*ast.Ident)
	value := info.Types[place.Index].Value
	if host == nil || info.Uses[host] != owner || value == nil || value.Kind() != constant.Int {
		return nil
	}
	offset, exact := constant.Int64Val(value)
	if !exact || offset < 0 || offset >= int64(extent) ||
		!immediateScalarReturnExpr(e.p, ret.Results[0], e.slots, immediateScalarResultDepth) {
		return nil
	}
	return &effectfulByteCaseIIFE{clause: clause, call: call, store: write, result: ret.Results[0]}
}

func (e Emitter) emitEffectfulByteCase(clause *ast.CaseClause, value ast.Expr, tag types.Type) string {
	plan := e.effectfulByteCase
	if plan == nil || plan.clause != clause || plan.call != ast.Unparen(value) ||
		!types.Identical(tag, types.Typ[types.String]) {
		return ""
	}
	child := e
	// Share the proved slice header, never the surrounding function's
	// return or control targets. The scalar tail is a Rust block value.
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels, child.forLabelUses = nil, nil
	child.effectfulByteCase = nil
	child.immediateFreshInterfaceCalls = nil
	return "{\n" + child.stmt(plan.store, nil) + child.eval(plan.result, tag) + "\n}"
}
