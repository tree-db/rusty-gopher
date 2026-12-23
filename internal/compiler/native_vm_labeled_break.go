package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// The private, real packet factory's non-scalar result. Unlike arbitrary
// nominal error values, this one has two concrete constructions and two
// concrete control observations in the selected ordinary source graph.
type nativeVMLabeledBreak struct {
	values    *nativeVMValueFamily
	factory   *ordinaryVMCallFactory
	nominal   *types.Named
	factoryAt *ast.UnaryExpr
	errorAt   *ast.UnaryExpr
	guard     *ast.IfStmt
	tryArm    *ast.CaseClause
	err       *types.Var
	label     *types.Var
	fork      *types.Func
	pushLabel *ast.ExprStmt
	labelExpr ast.Expr
	popLabel  *ast.CallExpr
	discard   *ast.CallExpr
	prefix    string
	exit      int64
}

func prepareNativeVMLabeledBreak(values *nativeVMValueFamily, factory, compileBreak, compileModify,
	next, pushFork *types.Func) *nativeVMLabeledBreak {
	if values == nil || values.wire == nil || values.label == nil || values.wire.packet == nil {
		return nil
	}
	w := values.wire
	p := w.pkg
	if p == nil || p.Type == nil || p.Info == nil {
		return nil
	}
	for _, f := range []*types.Func{factory, compileBreak, compileModify, next, pushFork} {
		if f == nil || f.Pkg() != p.Type {
			return nil
		}
	}
	maker := w.packet.factories[factory]
	if maker == nil || len(maker.captured) != 1 ||
		!types.Identical(maker.captured[0].Type(), types.Typ[types.String]) {
		return nil
	}
	sig := ordinaryVMCallableSignature(p.Info.TypeOf(maker.literal))
	addr, lit, typID, nominal := nativeVMBreakLiteral(p, maker.result)
	if sig == nil || nominal == nil || nominal.Obj().Pkg() != p.Type || nominal.Obj().Exported() ||
		!nativeVMWireStackRef(p, lit.Elts[0], maker.captured[0]) ||
		!nativeVMWireStackRef(p, lit.Elts[1], sig.Params().At(0)) {
		return nil
	}
	r, _ := nominal.Underlying().(*types.Struct)
	if r == nil || r.NumFields() != 2 || r.Field(0).Embedded() || r.Field(1).Embedded() ||
		!types.Identical(r.Field(0).Type(), types.Typ[types.String]) ||
		!exactRecursiveEmptyInterface(r.Field(1).Type()) {
		return nil
	}
	q := &nativeVMLabeledBreak{values: values, factory: maker, nominal: nominal, factoryAt: addr}
	refs := map[*ast.Ident]bool{typID: true}

	// Same retained code-value slot, same checked factory, exactly one
	// actual capture of the source label and one actual empty capture.
	c := compileBreak.Type().(*types.Signature)
	a, b := logicalDecl(p, compileBreak), logicalDecl(p, compileModify)
	if c.Recv() == nil || c.Params().Len() != 1 || c.Results().Len() != 1 ||
		!types.Identical(c.Params().At(0).Type(), types.Typ[types.String]) || !goError(c.Results().At(0).Type()) ||
		a == nil || a.Body == nil || b == nil || b.Body == nil {
		return nil
	}
	callSites := make(map[*ast.CallExpr]bool, 2)
	for _, decl := range []*ast.FuncDecl{a, b} {
		held := false
		for node := range ast.Preorder(decl.Body) {
			l, _ := node.(*ast.CompositeLit)
			expr := w.packet.literals[l]
			if expr == nil {
				continue
			}
			call, _ := ast.Unparen(expr).(*ast.CallExpr)
			if call == nil {
				continue
			}
			id, _ := ast.Unparen(call.Fun).(*ast.Ident)
			if id == nil || p.Info.Uses[id] != factory {
				continue
			}
			if held || call.Ellipsis.IsValid() || len(call.Args) != 1 {
				return nil
			}
			if decl == a && !nativeVMWireStackRef(p, call.Args[0], c.Params().At(0)) ||
				decl == b && !nativeVMBreakString(p, call.Args[0], "") {
				return nil
			}
			held, callSites[call] = true, true
		}
		if !held {
			return nil
		}
	}
	for _, statement := range a.Body.List {
		guard, _ := statement.(*ast.IfStmt)
		if guard == nil || guard.Body == nil || len(guard.Body.List) != 1 {
			continue
		}
		failed, literal, id, n := nativeVMBreakLiteral(p, nativeVMWireStackReturn(guard.Body.List[0]))
		if n != nominal {
			continue
		}
		if q.errorAt != nil || !nativeVMWireStackRef(p, literal.Elts[0], c.Params().At(0)) ||
			!p.Info.Types[literal.Elts[1]].IsNil() {
			return nil
		}
		q.errorAt, refs[id] = failed, true
	}
	if q.errorAt == nil || !q.methods(p, refs) || !q.observers(p, next, pushFork, r.Field(1), refs) {
		return nil
	}

	// No additional new/alias/typed-nil pointer, concrete field
	// mutation, concrete assertion, or callable use may enter this
	// private nominal role outside the checked source census.
	for _, file := range p.Files {
		parents := parentNodes(file)
		for node := range ast.Preorder(file) {
			id, _ := node.(*ast.Ident)
			if id == nil {
				continue
			}
			switch p.Info.Uses[id] {
			case nominal.Obj():
				if !refs[id] {
					return nil
				}
			case factory:
				call, _ := closedCallableParent(parents, id).(*ast.CallExpr)
				if call == nil || !callSites[call] || ast.Unparen(call.Fun) != id {
					return nil
				}
			}
		}
	}
	return q
}

func nativeVMBreakLiteral(p *Package, expr ast.Expr) (*ast.UnaryExpr, *ast.CompositeLit, *ast.Ident, *types.Named) {
	a, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	if a == nil || a.Op != token.AND {
		return nil, nil, nil, nil
	}
	lit, _ := ast.Unparen(a.X).(*ast.CompositeLit)
	if lit == nil || lit.Type == nil || len(lit.Elts) != 2 {
		return nil, nil, nil, nil
	}
	id, _ := ast.Unparen(lit.Type).(*ast.Ident)
	n, _ := p.Info.TypeOf(lit).(*types.Named)
	if id == nil || n == nil || p.Info.Uses[id] != n.Obj() ||
		!types.Identical(p.Info.TypeOf(a), types.NewPointer(n)) {
		return nil, nil, nil, nil
	}
	return a, lit, id, n
}

func nativeVMBreakString(p *Package, expr ast.Expr, exact string) bool {
	v := p.Info.Types[expr].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == exact
}

func nativeVMBreakPointerSyntax(p *Package, expr ast.Expr, n *types.Named) *ast.Ident {
	s, _ := ast.Unparen(expr).(*ast.StarExpr)
	if s == nil || !types.Identical(p.Info.TypeOf(expr), types.NewPointer(n)) {
		return nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	if id == nil || p.Info.Uses[id] != n.Obj() {
		return nil
	}
	return id
}

func (q *nativeVMLabeledBreak) methods(p *Package, refs map[*ast.Ident]bool) bool {
	ptr := types.NewPointer(q.nominal)
	ms := types.NewMethodSet(ptr)
	errorType := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	if ms.Len() != 2 || !types.Implements(ptr, errorType) {
		return false
	}
	err, exit := ms.Lookup(nil, "Error"), ms.Lookup(nil, "ExitCode")
	if err == nil || exit == nil || len(err.Index()) != 1 || len(exit.Index()) != 1 {
		return false
	}
	for _, row := range []*types.Selection{err, exit} {
		f, _ := row.Obj().(*types.Func)
		if f == nil {
			return false
		}
		s := f.Type().(*types.Signature)
		d := logicalDecl(p, f)
		if d == nil || d.Recv == nil || len(d.Recv.List) != 1 || d.Body == nil || len(d.Body.List) != 1 ||
			s.Recv() == nil || s.Params().Len() != 0 || s.Results().Len() != 1 {
			return false
		}
		id := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, q.nominal)
		if id == nil {
			return false
		}
		refs[id] = true
		value := nativeVMWireStackReturn(d.Body.List[0])
		if row == exit {
			if !types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) ||
				!nativeVMEntryInt(p, value, 3) {
				return false
			}
			q.exit = 3
			continue
		}
		add, _ := ast.Unparen(value).(*ast.BinaryExpr)
		if add == nil || add.Op != token.ADD ||
			nativeVMEntryDirectField(p, add.Y, s.Recv()) != q.nominal.Underlying().(*types.Struct).Field(0) {
			return false
		}
		prefix := p.Info.Types[add.X].Value
		if prefix == nil || prefix.Kind() != constant.String {
			return false
		}
		q.prefix = constant.StringVal(prefix)
	}
	return true
}

// Check the original typed integer label stack surviving the actual saved
// fork, then its same-object error unbox and original try exemption.
// The stack backend must independently own this save/restore transport.
func (q *nativeVMLabeledBreak) observers(p *Package, next, pushFork *types.Func, payload *types.Var,
	refs map[*ast.Ident]bool) bool {
	d := logicalDecl(p, next)
	if d == nil || d.Body == nil {
		return false
	}
	pars := parentNodes(d.Body)
	family := q.values
	w := family.wire
	arm, _ := pars[family.label.store].(*ast.CaseClause)
	if arm == nil || len(arm.Body) != 6 || arm.Body[4] != family.label.store || arm.Body[5] != family.label.bump {
		return false
	}
	back, _ := arm.Body[0].(*ast.IfStmt)
	pushedStmt, pushed := nativeVMEntryMethodStatement(p, arm.Body[1], w.env, w.push, 1)
	_, saved := nativeVMEntryMethodStatement(p, arm.Body[2], w.env, pushFork, 1)
	_, discarded := nativeVMEntryMethodStatement(p, arm.Body[3], w.env, w.pop, 0)
	if back == nil || back.Init != nil || back.Else != nil || back.Body == nil || len(back.Body.List) != 3 ||
		pushed == nil || saved == nil || discarded == nil ||
		nativeVMEntryDirectField(p, pushed.Args[0], w.env) != family.label.label {
		return false
	}
	recovered := nativeVMF64Assignment(back.Body.List[0], token.DEFINE, 1, 1)
	g, _ := back.Body.List[1].(*ast.IfStmt)
	jump, _ := back.Body.List[2].(*ast.BranchStmt)
	if recovered == nil || g == nil || g.Body == nil || len(g.Body.List) != 1 || g.Else != nil ||
		jump == nil || jump.Tok != token.BREAK || jump.Label == nil {
		return false
	}
	label := ordinaryKeysDefined(p.Info, recovered.Lhs[0])
	got, pop := w.method(recovered.Rhs[0], 0)
	if label == nil || got == nil || pop != w.pop || !exactRecursiveEmptyInterface(label.Type()) {
		return false
	}
	bind := nativeVMF64Assignment(g.Init, token.DEFINE, 2, 1)
	test, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if bind == nil || test == nil || test.Op != token.LAND {
		return false
	}
	member := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	ok := ordinaryKeysDefined(p.Info, bind.Lhs[1])
	a, _ := ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if member == nil || ok == nil || a == nil || a.Type == nil || !nativeVMWireStackRef(p, test.X, ok) {
		return false
	}
	id := nativeVMBreakPointerSyntax(p, a.Type, q.nominal)
	err := ordinaryIteratorVariable(p.Info, a.X)
	eval, _ := ast.Unparen(test.Y).(*ast.BinaryExpr)
	wipe := nativeVMF64Assignment(g.Body.List[0], token.ASSIGN, 1, 1)
	if id == nil || err == nil || !goError(err.Type()) || eval == nil || eval.Op != token.EQL ||
		nativeVMEntryDirectField(p, eval.X, member) != payload || !nativeVMWireStackRef(p, eval.Y, label) ||
		wipe == nil || !nativeVMWireStackRef(p, wipe.Lhs[0], err) || !p.Info.Types[wipe.Rhs[0]].IsNil() {
		return false
	}
	refs[id] = true

	for node := range ast.Preorder(d.Body) {
		cc, _ := node.(*ast.CaseClause)
		if cc == nil || len(cc.List) != 2 {
			continue
		}
		id := nativeVMBreakPointerSyntax(p, cc.List[0], q.nominal)
		if id == nil {
			continue
		}
		block, _ := pars[cc].(*ast.BlockStmt)
		dispatch, _ := pars[block].(*ast.TypeSwitchStmt)
		if dispatch == nil || len(cc.Body) != 1 || q.tryArm != nil {
			return false
		}
		stop, _ := cc.Body[0].(*ast.BranchStmt)
		dyn := nativeVMF64Assignment(dispatch.Assign, token.DEFINE, 1, 1)
		if dyn == nil || stop == nil || stop.Tok != token.BREAK || stop.Label == nil ||
			p.Info.Uses[stop.Label] != p.Info.Uses[jump.Label] {
			return false
		}
		matched, _ := ast.Unparen(dyn.Rhs[0]).(*ast.TypeAssertExpr)
		if matched == nil || matched.Type != nil || !nativeVMWireStackRef(p, matched.X, err) {
			return false
		}
		q.tryArm, refs[id] = cc, true
	}
	q.guard, q.err, q.label, q.fork = g, err, label, pushFork
	q.pushLabel, q.labelExpr, q.popLabel, q.discard = pushedStmt, pushed.Args[0], got, discarded
	return q.tryArm != nil
}

func (q *nativeVMLabeledBreak) ownsFactory(proof *ordinaryVMCallPacket, f *ordinaryVMCallFactory) bool {
	return q != nil && q.values != nil && q.values.wire.packet == proof &&
		q.factory == f && f != nil && ast.Unparen(f.result) == q.factoryAt
}

type nativeVMLabeledBreakRuntime struct {
	source *nativeVMLabeledBreak
	c      *Compiler
	init   *closedPackageInitPlan
	io     *preparedNativeCommandIOCommit
	forks  *nativeVMStackForks
}

func prepareNativeVMLabeledBreakRuntime(c *Compiler, q *nativeVMLabeledBreak, init *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit, forks *nativeVMStackForks) *nativeVMLabeledBreakRuntime {
	if c == nil || q == nil || q.guard == nil || q.tryArm == nil || q.fork == nil ||
		init == nil || io == nil || io.init != init || io.prepare == nil || io.prepare.compiler != c ||
		io.decoder == nil || io.retained == nil || forks == nil || forks.values == nil ||
		forks.values.family != q.values || forks.saveEnv != q.fork.Type().(*types.Signature).Recv() {
		return nil
	}
	return &nativeVMLabeledBreakRuntime{q, c, init, io, forks}
}

func (q *nativeVMLabeledBreakRuntime) active(c *Compiler) bool {
	if q == nil || c == nil || c != q.c || c.closedPackageInit != q.init || c.liveLogicalInput != q.io.decoder ||
		!c.usesErrorValues() {
		return false
	}
	w := q.source.values.wire
	packet := c.ordinaryVMCalls[w.pkg.Type]
	return c.hasOrdinaryAnyDataRole(w.pkg) && c.ordinaryAnyScratch[w.pkg.Type] == w.scratch &&
		c.ordinaryRetainedOptions[w.pkg.Type] == q.io.retained &&
		packet != nil && packet.proof == w.packet && packet.breakError == q
}

func (q *nativeVMLabeledBreakRuntime) factoryRust(e Emitter, f *ordinaryVMCallFactory) string {
	if !q.active(e.c) || e.p != q.source.values.wire.pkg || e.test || e.genericName != "" || f != q.source.factory {
		return ""
	}
	_, lit, _, n := nativeVMBreakLiteral(e.p, f.result)
	if n != q.source.nominal {
		return ""
	}
	capture := e.eval(lit.Elts[0], types.Typ[types.String])
	value := e.eval(lit.Elts[1], e.p.Info.TypeOf(lit.Elts[1]))
	e.c.usesOrdinaryIteratorErrors = true
	return ordinaryAnyRustType + "::Error(crate::go_error::new_vm_break(" + capture + ", " + value + "))"
}

func (q *nativeVMLabeledBreakRuntime) failureRust(e Emitter, x ast.Expr, want types.Type) string {
	if !q.active(e.c) || e.p != q.source.values.wire.pkg || e.test || e.genericName != "" ||
		ast.Unparen(x) != q.source.errorAt || !goError(want) {
		return ""
	}
	_, lit, _, n := nativeVMBreakLiteral(e.p, x)
	if n != q.source.nominal {
		return ""
	}
	v := e.eval(lit.Elts[0], types.Typ[types.String])
	return "Some(crate::go_error::new_vm_break(" + v + ", " + ordinaryAnyRustType + "::Nil))"
}

func (q *nativeVMLabeledBreakRuntime) labelCondition(e Emitter, guard *ast.IfStmt) string {
	if !q.active(e.c) || e.p != q.source.values.wire.pkg || e.test || e.genericName != "" || guard != q.source.guard {
		return ""
	}
	err, tag := q.source.err, q.source.label
	return "crate::go_error::vm_break_label_matches(&" + e.object(err, err.Name()) +
		", &" + e.object(tag, tag.Name()) + ")"
}

func (q *nativeVMLabeledBreakRuntime) labelStackExpr(e Emitter, site *ast.CallExpr) string {
	if !q.active(e.c) || e.p != q.source.values.wire.pkg || e.test || e.genericName != "" || site == nil {
		return ""
	}
	s := q.forks.values.storage
	env := s.wire.env
	switch site {
	case q.source.popLabel:
		return nativeVMEmitDataPop(e, s)
	case q.source.discard:
		if e.slots[env] || e.ptrElem(env.Type()) == nil {
			return ""
		}
		e.c.usesPtr = true
		return "{ let _g_stack = " + e.object(env, env.Name()) + ".with(|e| e." +
			name(s.stackField.Name()) + ".clone()); let _ = _g_stack.with_mut(|s| s.pop()); }"
	}
	return ""
}

func (q *nativeVMLabeledBreakRuntime) labelStmt(e Emitter, stmt ast.Stmt, ret types.Type) string {
	if !q.active(e.c) || e.p != q.source.values.wire.pkg || e.test || e.genericName != "" {
		return ""
	}
	switch stmt {
	case q.source.pushLabel:
		value := e.eval(q.source.labelExpr, types.Typ[types.Int])
		return nativeVMEmitDataPushValue(e, q.forks.values.storage, ordinaryAnyRustType+"::Int("+value+")")
	case q.source.guard:
		cond := q.labelCondition(e, q.source.guard)
		if cond != "" {
			// The two original comma-ok locals are used only in the
			// proved condition. The original err store remains the body.
			return "if " + cond + " {\n" + e.seq(q.source.guard.Body.List, ret) + "}\n"
		}
	}
	return ""
}

func (q *nativeVMLabeledBreakRuntime) tryPattern(e Emitter, cc *ast.CaseClause) string {
	if !q.active(e.c) || e.p != q.source.values.wire.pkg || e.test || e.genericName != "" || cc != q.source.tryArm {
		return ""
	}
	return "Some(crate::go_error::Value::VMBreak(_))"
}

// Preserve identity and the retained raw Go value. No capture is
// stringified; the immutable Error message is computed on observation.
func (q *nativeVMLabeledBreakRuntime) taggedRuntime(base string) (string, bool) {
	if q == nil {
		return base, true
	}
	const variant = "pub enum Value {\n"
	const display = "pub fn text(&self) -> Str {\n        match self {\n"
	const intRow = "pub fn int_payload(&self) -> Option<(&'static str, i64)> {\n        match self {\n"
	const same = "pub fn same(&self, other: &Self) -> bool {\n        match (self, other) {\n"
	for _, anchor := range []string{variant, display, intRow, same} {
		if strings.Count(base, anchor) != 1 {
			return "", false
		}
	}
	expanded := strings.NewReplacer(
		variant, variant+"    VMBreak(Rc<VMNamedBreak>),\n",
		display, display+"            Self::VMBreak(v) => vm_break_text(v),\n",
		intRow, intRow+"            Self::VMBreak(_) => None,\n",
		same, same+"            (Self::VMBreak(l), Self::VMBreak(r)) => Rc::ptr_eq(l, r),\n",
	).Replace(base)
	role := strings.NewReplacer(
		"@prefix@", rustByteLiteral(q.source.prefix),
		"@exit@", strconv.FormatInt(q.source.exit, 10),
	).Replace(nativeVMLabeledBreakRust)
	return expanded + role, true
}

const nativeVMLabeledBreakRust = `
use crate::go_closed_any::ScalarAny as VMBreakScalar;

#[derive(Clone, Debug)]
pub struct VMNamedBreak {
    name: Str,
    value: VMBreakScalar,
}

pub(crate) fn new_vm_break(name: Str, value: VMBreakScalar) -> Value {
    Value::VMBreak(Rc::new(VMNamedBreak { name, value }))
}

fn vm_break_text(v: &VMNamedBreak) -> Str {
    Str::new(&[@prefix@.as_slice(), v.name.bytes()].concat())
}

pub(crate) fn vm_break_exit_code(err: &GoError) -> Option<i64> {
    match err { Some(Value::VMBreak(_)) => Some(@exit@), _ => None }
}

pub(crate) fn vm_break_label_matches(err: &GoError, label: &VMBreakScalar) -> bool {
    // This direction is only emitted in the original label fork; the
    // saved clone came from env.label (a concrete builtin Go int).
    let VMBreakScalar::Int(label) = label else { unreachable!("checked VM label must be Go int") };
    match err {
        Some(Value::VMBreak(b)) => matches!(&b.value, VMBreakScalar::Int(v) if v == label),
        _ => false,
    }
}
`
