package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// The two public Go data pushes into a newly allocated private VM stack.
// This is not a grant for arbitrary writes of any into Cell or for errors
// returned by the original argument-count guards.
type nativeVMEntryPushSource struct {
	p      *Package
	method *types.Func
	recv   *types.Var
	first  *ast.ExprStmt
	arg    *ast.ExprStmt
	firstX ast.Expr
	argX   ast.Expr
}

func prepareNativeVMEntryPushSource(p *Package, start, push, debug *types.Func, stack *types.Var) *nativeVMEntryPushSource {
	if p == nil || p.Info == nil || p.Type == nil || start == nil || start.Exported() ||
		push == nil || debug == nil || push == debug || stack == nil || start.Pkg() != p.Type ||
		push.Pkg() != p.Type || debug.Pkg() != p.Type {
		return nil
	}
	d := logicalDecl(p, start)
	sig, _ := start.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 6 || sig == nil || sig.Recv() == nil ||
		!sig.Variadic() || sig.Params().Len() != 3 || sig.Results().Len() != 1 {
		return nil
	}
	owner, data, args := sig.Recv(), sig.Params().At(1), sig.Params().At(2)
	if !exactRecursiveEmptyInterface(data.Type()) || ordinaryAnyCollectionTag(args.Type()) != "Array" {
		return nil
	}
	fields := make(map[*types.Var]bool, 2)
	for _, statement := range d.Body.List[:2] {
		a := nativeVMF64Assignment(statement, token.ASSIGN, 1, 1)
		if a == nil {
			return nil
		}
		dst := nativeVMEntryDirectField(p, a.Lhs[0], owner)
		src := nativeVMEntryDirectField(p, a.Rhs[0], sig.Params().At(0))
		if dst == nil || src == nil || dst == stack || fields[dst] || !types.Identical(dst.Type(), src.Type()) {
			return nil
		}
		if _, ok := types.Unalias(dst.Type()).(*types.Slice); !ok {
			return nil
		}
		fields[dst] = true
	}

	first, initial := nativeVMEntryMethodStatement(p, d.Body.List[2], owner, push, 1)
	if initial == nil || !nativeVMWireStackRef(p, initial.Args[0], data) {
		return nil
	}
	loop, _ := d.Body.List[3].(*ast.ForStmt)
	if loop == nil || loop.Body == nil || len(loop.Body.List) != 1 {
		return nil
	}
	i := nativeVMEntryDescendingIndex(p, loop, args)
	member, call := nativeVMEntryMethodStatement(p, loop.Body.List[0], owner, push, 1)
	if i == nil || call == nil {
		return nil
	}
	idx, _ := ast.Unparen(call.Args[0]).(*ast.IndexExpr)
	if idx == nil || !nativeVMWireStackRef(p, idx.X, args) || !nativeVMWireStackRef(p, idx.Index, i) ||
		!types.Identical(p.Info.TypeOf(idx), data.Type()) {
		return nil
	}
	if _, last := nativeVMEntryMethodStatement(p, d.Body.List[4], owner, debug, 0); last == nil ||
		!nativeVMWireStackRef(p, nativeVMWireStackReturn(d.Body.List[5]), owner) {
		return nil
	}
	return &nativeVMEntryPushSource{p: p, method: start, recv: owner,
		first: first, arg: member, firstX: initial.Args[0], argX: call.Args[0]}
}

func nativeVMEntryDirectField(p *Package, expr ast.Expr, receiver *types.Var) *types.Var {
	x, _ := ast.Unparen(expr).(*ast.SelectorExpr)
	if x == nil || !nativeVMWireStackRef(p, x.X, receiver) {
		return nil
	}
	s := p.Info.Selections[x]
	if s == nil || s.Kind() != types.FieldVal || len(s.Index()) != 1 || !types.Identical(s.Recv(), receiver.Type()) {
		return nil
	}
	field, _ := s.Obj().(*types.Var)
	return field
}

func nativeVMEntryMethodStatement(p *Package, stmt ast.Stmt, receiver *types.Var, f *types.Func, argc int) (*ast.ExprStmt, *ast.CallExpr) {
	x, _ := stmt.(*ast.ExprStmt)
	if x == nil {
		return nil, nil
	}
	call, _ := ast.Unparen(x.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != argc || call.Ellipsis.IsValid() {
		return nil, nil
	}
	_, sel, fn := ordinaryNormalizeBoundCall(p, x.X)
	if sel == nil || fn != f {
		return nil, nil
	}
	got := sel.X
	if got == nil || !nativeVMWireStackRef(p, got, receiver) {
		return nil, nil
	}
	return x, call
}

func nativeVMEntryDescendingIndex(p *Package, loop *ast.ForStmt, args *types.Var) *types.Var {
	bind := nativeVMF64Assignment(loop.Init, token.DEFINE, 1, 1)
	if bind == nil {
		return nil
	}
	id, _ := ast.Unparen(bind.Lhs[0]).(*ast.Ident)
	if id == nil {
		return nil
	}
	i, _ := p.Info.Defs[id].(*types.Var)
	begin, _ := ast.Unparen(bind.Rhs[0]).(*ast.BinaryExpr)
	end, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	step, _ := loop.Post.(*ast.IncDecStmt)
	if i == nil || !types.Identical(i.Type(), types.Typ[types.Int]) ||
		begin == nil || begin.Op != token.SUB || !nativeVMEntryInt(p, begin.Y, 1) ||
		end == nil || end.Op != token.GEQ || !nativeVMEntryInt(p, end.Y, 0) ||
		!nativeVMWireStackRef(p, end.X, i) || step == nil || step.Tok != token.DEC ||
		!nativeVMWireStackRef(p, step.X, i) {
		return nil
	}
	length, _ := ast.Unparen(begin.X).(*ast.CallExpr)
	if length == nil || length.Ellipsis.IsValid() || len(length.Args) != 1 ||
		!nativeVMWireStackRef(p, length.Args[0], args) {
		return nil
	}
	fn, _ := ast.Unparen(length.Fun).(*ast.Ident)
	if fn == nil || p.Info.Uses[fn] != types.Universe.Lookup("len") {
		return nil
	}
	return i
}

func nativeVMEntryInt(p *Package, expr ast.Expr, want int64) bool {
	v := p.Info.Types[expr].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	i, ok := constant.Int64Val(v)
	return ok && i == want
}

type nativeVMEntryPush struct {
	source  *nativeVMEntryPushSource
	ingress *ordinaryNormalizedIngress
	values  *nativeVMValueRender
}

// Connect the one original successful normalized caller and the same
// fresh stack to exact real source. There are no hidden method values or
// second callers of this private method with unchecked data.
func prepareNativeVMEntryPush(ingress *ordinaryNormalizedIngress, values *nativeVMValueRender,
	method, debug *types.Func) *nativeVMEntryPush {
	if ingress == nil || ingress.p == nil || ingress.factory == nil || ingress.start == nil ||
		ingress.value == nil || ingress.args == nil || values == nil || values.storage == nil ||
		values.family == nil || values.storage.wire == nil || values.family.wire != values.storage.wire {
		return nil
	}
	r := values.storage
	p := ingress.p
	_, selected, fn := ordinaryNormalizeBoundCall(p, ingress.start)
	if r.wire.pkg != p || r.alloc == nil || r.stack == nil || selected == nil || fn != method ||
		ast.Unparen(selected.X) != ingress.factory {
		return nil
	}
	ctor, _ := ast.Unparen(ingress.factory.Fun).(*ast.Ident)
	if ctor == nil {
		return nil
	}
	f, _ := p.Info.Uses[ctor].(*types.Func)
	if f == nil {
		return nil
	}
	d := logicalDecl(p, f)
	if d == nil || d.Body == nil {
		return nil
	}
	q := prepareNativeVMEntryPushSource(p, method, r.wire.push, debug, r.stackField)
	if q == nil || r.wire.env == nil || !types.Identical(q.recv.Type(), r.wire.env.Type()) ||
		!nativeVMEntryFreshOwner(p, d, q.recv.Type(), r.stackField, r.alloc) ||
		!strings.HasPrefix(r.cellRust, "crate::go_retained_vm_cell::Cell<"+ordinaryAnyRustType+",") {
		return nil
	}

	callSel, _ := ast.Unparen(ingress.start.Fun).(*ast.SelectorExpr)
	if callSel == nil {
		return nil
	}
	count := 0
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			s, _ := n.(*ast.SelectorExpr)
			if s == nil {
				continue
			}
			selection := p.Info.Selections[s]
			if selection == nil || selection.Obj() != method {
				continue
			}
			if s != callSel || selection.Kind() != types.MethodVal {
				return nil
			}
			count++
		}
	}
	if count != 1 {
		return nil
	}
	return &nativeVMEntryPush{q, ingress, values}
}

func nativeVMEntryFreshOwner(p *Package, f *ast.FuncDecl, owner types.Type, stack *types.Var, alloc *ast.CallExpr) bool {
	if f == nil || f.Body == nil || len(f.Body.List) != 1 {
		return false
	}
	result := nativeVMWireStackReturn(f.Body.List[0])
	address, _ := result.(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND || !types.Identical(p.Info.TypeOf(address), owner) {
		return false
	}
	lit, _ := ast.Unparen(address.X).(*ast.CompositeLit)
	if lit == nil {
		return false
	}
	for _, element := range lit.Elts {
		kv, _ := element.(*ast.KeyValueExpr)
		if kv == nil || ast.Unparen(kv.Value) != alloc {
			continue
		}
		key, _ := ast.Unparen(kv.Key).(*ast.Ident)
		return key != nil && p.Info.Uses[key] == stack
	}
	return false
}

type nativeVMEntryPushReady struct {
	owner *nativeVMEntryPush
	c     *Compiler
	init  *closedPackageInitPlan
	io    *preparedNativeCommandIOCommit
}

// The selected caller's real initial value and every actual option-backed
// argument need independent custody after normalization. Signature any is
// not evidence. Complete VM/Reader/retained ownership is joined atomically
// by the caller; this does not set a compiler role.
func (q *nativeVMEntryPush) finish(c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	ownsData func(*Package, *ast.CallExpr, *ast.CallExpr, *ast.RangeStmt) bool) *nativeVMEntryPushReady {
	if q == nil || c == nil || init == nil || io == nil || io.init != init || io.prepare == nil ||
		io.prepare.compiler != c || io.retained == nil || io.decoder == nil || ownsData == nil ||
		!ownsData(q.source.p, q.ingress.start, q.ingress.value, q.ingress.args) {
		return nil
	}
	return &nativeVMEntryPushReady{q, c, init, io}
}

// Do not read or hold a stack borrow before evaluation of the argument;
// vars[i] keeps its original bounds and shallow header semantics. Leave
// the two code header assignments, reverse Go loop, debug call and return
// to their ordinary emitters.
func (q *nativeVMEntryPushReady) emit(e Emitter, stmt ast.Stmt) string {
	if q == nil || e.c != q.c || e.p != q.owner.source.p || e.test || e.genericName != "" ||
		e.c.closedPackageInit != q.init || e.c.ordinaryRetainedOptions[e.p.Type] != q.io.retained ||
		e.c.liveLogicalInput != q.io.decoder || !e.c.hasOrdinaryAnyDataRole(e.p) {
		return ""
	}
	source := q.owner.source
	var x ast.Expr
	switch stmt {
	case source.first:
		x = source.firstX
	case source.arg:
		x = source.argX
	default:
		return ""
	}
	t := e.p.Info.TypeOf(x)
	if !e.ordinaryAnyType(t) || e.slots[source.recv] || e.ptrElem(source.recv.Type()) == nil {
		return ""
	}
	recv := e.object(source.recv, source.recv.Name())
	arg := e.eval(x, t)
	e.c.usesPtr = true
	return "{ let _g_env = " + recv + ".clone(); let _g_value = " + arg + "; " +
		"let _g_stack = _g_env.with(|env| env." + name(q.owner.values.storage.stackField.Name()) + ".clone()); " +
		"_g_stack.with_mut(|s| s.push(crate::go_retained_vm_cell::Cell::Data(_g_value))); }\n"
}
