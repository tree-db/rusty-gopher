package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMDeferredCodePatch struct {
	stmt     *ast.DeferStmt
	decl     *ast.FuncDecl
	owner    *types.Func
	receiver *types.Var
	value    ast.Expr
	captures []*types.Var
}

type nativeVMDeferredCodePatches struct {
	prefix  *nativeVMCodePrefix
	patch   map[*ast.DeferStmt]nativeVMDeferredCodePatch
	depth   *nativeVMCompilerDepthReady
	mutable *nativeVMMutableCodePatches
	relay   *nativeVMBuiltinRelay
	ifOpt   *nativeVMIfOptimizer
}

// Capture stable Go pointers at registration, not length, live scope
// fields or the eventual word. The original c.lazy has already appended
// nil when the returned function enters Go's deferred LIFO.
func prepareNativeVMDeferredCodePatches(prefix *nativeVMCodePrefix, jump, enter *types.Const) *nativeVMDeferredCodePatches {
	if prefix == nil || prefix.buffer == nil || prefix.buffer.root == nil || jump == nil || enter == nil || jump == enter {
		return nil
	}
	root, p := prefix.buffer.root, prefix.buffer.p
	if root.words == nil || p == nil || p.Info == nil || jump.Pkg() != p.Type || enter.Pkg() != p.Type ||
		!types.Identical(jump.Type(), root.words.discriminant.Type()) || !types.Identical(enter.Type(), jump.Type()) {
		return nil
	}
	q := &nativeVMDeferredCodePatches{prefix: prefix, patch: make(map[*ast.DeferStmt]nativeVMDeferredCodePatch)}
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			decl, _ := raw.(*ast.FuncDecl)
			if decl == nil || decl.Body == nil || decl.Recv == nil {
				continue
			}
			fn, _ := p.Info.Defs[decl.Name].(*types.Func)
			if fn == nil {
				continue
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), root.owner.Type()) ||
				!nativeCompilerHeaderStableReceiver(p, decl.Body, sig.Recv()) {
				continue
			}
			par := parentNodes(decl.Body)
			for n := range ast.Preorder(decl.Body) {
				s, _ := n.(*ast.DeferStmt)
				if s == nil || !prefix.noSubsequentTrim(p, fn, s) {
					continue
				}
				// No swallowed defer inside an independently emitted
				// function literal, even if it captures the same c.
				nested := false
				for x := par[s]; x != nil; x = par[x] {
					if _, lit := x.(*ast.FuncLit); lit {
						nested = true
						break
					}
				}
				if nested {
					continue
				}
				if x := q.match(decl, sig, fn, s, jump, enter); x.stmt != nil {
					q.patch[s] = x
				}
			}
		}
	}
	if len(q.patch) == 0 {
		return nil
	}
	return q
}

func (q *nativeVMDeferredCodePatches) match(decl *ast.FuncDecl, sig *types.Signature,
	fn *types.Func, stmt *ast.DeferStmt, jump, enter *types.Const) nativeVMDeferredCodePatch {
	root, p := q.prefix.buffer.root, q.prefix.buffer.p
	if stmt.Call == nil || stmt.Call.Ellipsis.IsValid() || len(stmt.Call.Args) != 0 {
		return nativeVMDeferredCodePatch{}
	}
	makeFn, selectLazy, lazy := ordinaryNormalizeBoundCall(p, stmt.Call.Fun)
	c := sig.Recv()
	if makeFn == nil || selectLazy == nil || lazy != root.lazy || makeFn.Ellipsis.IsValid() ||
		len(makeFn.Args) != 1 || !nativeVMWireStackRef(p, selectLazy.X, c) {
		return nativeVMDeferredCodePatch{}
	}
	f, _ := ast.Unparen(makeFn.Args[0]).(*ast.FuncLit)
	if f == nil || f.Body == nil || len(f.Body.List) != 1 ||
		!nativeVMRootScopeFnType(p.Info.TypeOf(f), types.NewPointer(root.words.owner)) {
		return nativeVMDeferredCodePatch{}
	}
	value := nativeVMWireStackReturn(f.Body.List[0])
	out := nativeVMDeferredCodePatch{stmt: stmt, decl: decl, owner: fn, receiver: c, value: value}
	if _, length := nativeVMRootScopeInstruction(p, value, root.words, jump); length != nil {
		if q.prefix.length(length, c) {
			out.captures = []*types.Var{c}
			return out
		}
		return nativeVMDeferredCodePatch{}
	}
	if _, tape := nativeVMRootScopeInstruction(p, value, root.words, enter); tape != nil {
		return q.functionScope(out, sig, tape)
	}
	return nativeVMDeferredCodePatch{}
}

// The true compileFuncDef scope patch reads the same newScope result
// and the actual function declaration argument header, after the body.
func (q *nativeVMDeferredCodePatches) functionScope(x nativeVMDeferredCodePatch, sig *types.Signature,
	value ast.Expr) nativeVMDeferredCodePatch {
	p, root := q.prefix.buffer.p, q.prefix.buffer.root
	r := root.vars.restore
	lit, _ := ast.Unparen(value).(*ast.CompositeLit)
	if r == nil || x.owner != r.method || x.receiver != r.receiver || sig.Params().Len() != 2 ||
		lit == nil || len(lit.Elts) != 3 || root.words.boxes[value] != 3 {
		return nativeVMDeferredCodePatch{}
	}
	first, _ := ast.Unparen(lit.Elts[0]).(*ast.SelectorExpr)
	if first == nil {
		return nativeVMDeferredCodePatch{}
	}
	scope := ordinaryIteratorVariable(p.Info, first.X)
	arg := sig.Params().At(0)
	arity := nativeCLIArgBuiltin(p, lit.Elts[2], "len", 1)
	if scope == nil || arity == nil || !types.Identical(scope.Type(), root.scope.Type()) ||
		nativeVMEntryDirectField(p, lit.Elts[0], scope) != root.scopeID ||
		nativeVMEntryDirectField(p, lit.Elts[1], scope) != root.scopeCount {
		return nativeVMDeferredCodePatch{}
	}
	field := nativeVMEntryDirectField(p, arity.Args[0], arg)
	if field == nil {
		return nativeVMDeferredCodePatch{}
	}
	a, _ := types.Unalias(field.Type()).(*types.Slice)
	if a == nil || !types.Identical(a.Elem(), types.Typ[types.String]) {
		return nativeVMDeferredCodePatch{}
	}
	// Match one actual earlier dereference of this original argument
	// and the actual second scope allocation, then verify the captured
	// local pointers cannot be rebound thereafter.
	var made *ast.AssignStmt
	read := false
	for _, stmt := range x.decl.Body.List {
		if stmt == x.stmt {
			break
		}
		if top, ok := stmt.(*ast.ExprStmt); ok {
			// In the original earlier appendCodeInfo(e.Name), the
			// pointer is evaluated on every path reaching the defer.
			if called, _, _ := ordinaryNormalizeBoundCall(p, top.X); called != nil &&
				len(called.Args) == 1 && !called.Ellipsis.IsValid() &&
				nativeVMEntryDirectField(p, called.Args[0], arg) != nil {
				read = true
			}
		}
		as := nativeVMF64Assignment(stmt, token.ASSIGN, 1, 1)
		if as == nil || !nativeVMWireStackRef(p, as.Lhs[0], scope) || as.Pos() <= r.start.Pos() {
			continue
		}
		newScope, sel, ctor := ordinaryNormalizeBoundCall(p, as.Rhs[0])
		if made != nil || sel == nil || newScope == nil || ctor != root.ctor ||
			len(newScope.Args) != 0 || newScope.Ellipsis.IsValid() ||
			!nativeVMWireStackRef(p, sel.X, x.receiver) {
			return nativeVMDeferredCodePatch{}
		}
		made = as
	}
	if made == nil || !read || !q.stableAfter(x.decl.Body, made.Pos(), scope) ||
		!nativeCompilerHeaderStableReceiver(p, x.decl.Body, arg) {
		return nativeVMDeferredCodePatch{}
	}
	x.captures = []*types.Var{x.receiver, scope, arg}
	return x
}

func (q *nativeVMDeferredCodePatches) stableAfter(body *ast.BlockStmt, after token.Pos, vars ...*types.Var) bool {
	p := q.prefix.buffer.p
	for n := range ast.Preorder(body) {
		for _, v := range vars {
			switch a := n.(type) {
			case *ast.UnaryExpr:
				if a.Op == token.AND && nativeVMWireStackRef(p, a.X, v) {
					return false
				}
			case *ast.AssignStmt:
				if a.Pos() > after {
					for _, x := range a.Lhs {
						if nativeVMWireStackRef(p, x, v) {
							return false
						}
					}
				}
			case *ast.RangeStmt:
				if a.Pos() > after && a.Tok == token.ASSIGN &&
					(nativeVMWireStackRef(p, a.Key, v) || nativeVMWireStackRef(p, a.Value, v)) {
					return false
				}
			}
		}
	}
	return true
}

func (q *nativeVMDeferredCodePatches) withScopeDepth(depth *nativeVMCompilerDepthReady) *nativeVMDeferredCodePatches {
	if q == nil || q.prefix == nil || depth == nil || depth.source == nil || depth.source.buffer != q.prefix.buffer {
		return nil
	}
	r := *q
	r.depth = depth
	return &r
}

func (q *nativeVMDeferredCodePatches) withMutablePatches(m *nativeVMMutableCodePatches) *nativeVMDeferredCodePatches {
	if q == nil || q.prefix == nil || m == nil || m.prefix != q.prefix {
		return nil
	}
	copy := *q
	copy.mutable = m
	copy.patch = make(map[*ast.DeferStmt]nativeVMDeferredCodePatch, len(q.patch)+len(m.slots))
	for site, plan := range q.patch {
		copy.patch[site] = plan
	}
	for _, slot := range m.slots {
		if slot.late.stmt == nil || copy.patch[slot.late.stmt].stmt != nil {
			return nil
		}
		copy.patch[slot.late.stmt] = slot.late
	}
	return &copy
}

func (q *nativeVMDeferredCodePatches) withBuiltinRelay(r *nativeVMBuiltinRelay) *nativeVMDeferredCodePatches {
	if q == nil || q.prefix == nil || r == nil || r.prefix != q.prefix ||
		q.depth != nil && q.depth.source.funcs != r.funcs {
		return nil
	}
	copy := *q
	copy.relay = r
	return &copy
}

func (q *nativeVMDeferredCodePatches) withIfOptimizer(ifOpt *nativeVMIfOptimizer) *nativeVMDeferredCodePatches {
	if q == nil || ifOpt == nil || ifOpt.patches != q || ifOpt.prefix != q.prefix {
		return nil
	}
	copy := *q
	copy.ifOpt = ifOpt
	return &copy
}

type nativeVMDeferredCodePatchesReady struct {
	source *nativeVMDeferredCodePatches
	c      *Compiler
	init   *closedPackageInitPlan
	frames map[*ast.FuncDecl]staticDeferFrame
	header *nativeCompilerHeaderRestoreReady
}

// A selected function must have a complete non-trapping LIFO roster,
// including other original cleanup bodies. The pure source capture does
// not grant alternate recovery, mutable-local deadness or a frame mask.
func (q *nativeVMDeferredCodePatches) finish(c *Compiler, init *closedPackageInitPlan,
	sameOwner func(*Package, *types.Func, *types.Var, *ast.DeferStmt, []*types.Var) bool) *nativeVMDeferredCodePatchesReady {
	if q == nil || c == nil || init == nil || c.heapProfileName != heapMode || sameOwner == nil ||
		q.depth != nil && (q.depth.c != c || q.depth.init != init) {
		return nil
	}
	header := q.prefix.buffer.root.vars.restore
	out := &nativeVMDeferredCodePatchesReady{q, c, init, make(map[*ast.FuncDecl]staticDeferFrame), nil}
	candidates := map[*ast.FuncDecl]*types.Func{}
	for _, x := range q.patch {
		candidates[x.decl] = x.owner
	}
	if q.depth != nil {
		for _, x := range q.depth.source.deferSite {
			candidates[x.decl] = x.method
		}
	}
	if q.relay != nil {
		for _, x := range q.relay.calls {
			candidates[x.decl] = x.fn
		}
	}
	for decl, owner := range candidates {
		frame := staticDeferFrame{own: make(map[*ast.DeferStmt]bool)}
		goals := 0
		good := true
		for n := range ast.Preorder(decl.Body) {
			d, _ := n.(*ast.DeferStmt)
			if d == nil {
				continue
			}
			if p, ok := q.patch[d]; ok && p.decl == decl {
				if !sameOwner(q.prefix.buffer.p, p.owner, p.receiver, d, p.captures) {
					good = false
					break
				}
				goals++
			} else if q.depth != nil && q.depth.source.deferSite[d].decl == decl {
				p := q.depth.source.deferSite[d]
				if !sameOwner(q.prefix.buffer.p, p.method, p.receiver, d, []*types.Var{p.receiver}) {
					good = false
					break
				}
				goals++
			} else if q.relay != nil && q.relay.calls[d].decl == decl {
				p := q.relay.calls[d]
				if !sameOwner(q.prefix.buffer.p, p.fn, p.recv, d, []*types.Var{p.recv}) {
					good = false
					break
				}
				goals++
			} else if q.ifOpt != nil && d == q.ifOpt.at && decl == q.ifOpt.decl {
				p := q.ifOpt
				if !sameOwner(q.prefix.buffer.p, p.method, p.owner, d, []*types.Var{p.owner, p.pc, p.pcc}) {
					good = false
					break
				}
				goals++
			} else if header == nil || header.method != owner || d != header.start {
				good = false
				break
			}
			if frame.first == nil {
				frame.first = d
			}
			frame.own[d] = true
		}
		if good && frame.first != nil && goals > 0 {
			out.frames[decl] = frame
		}
	}
	if len(out.frames) == 0 {
		return nil
	}
	return out
}

// The exact original inline header restore in compileFuncDef uses this
// same checked frame. Other open frames are not exempt from existing
// directStaticDeferFrame/cleanup restrictions.
func (q *nativeVMDeferredCodePatchesReady) ownsHeaderRestore(p *Package, fn *types.Func,
	stmt *ast.DeferStmt, recv *types.Var, clear *ast.AssignStmt) bool {
	if q == nil || q.source == nil {
		return false
	}
	root := q.source.prefix.buffer.root
	h := root.vars.restore
	if h == nil || p != root.p || fn != h.method || stmt != h.start || recv != h.receiver || clear != h.clear {
		return false
	}
	d := logicalDecl(p, fn)
	return d != nil && q.frames[d].own[stmt]
}

func (q *nativeVMDeferredCodePatchesReady) withHeaderRestore(h *nativeCompilerHeaderRestoreReady) *nativeVMDeferredCodePatchesReady {
	if q == nil || h == nil || h.source == nil || h.c != q.c || h.init != q.init ||
		!q.ownsHeaderRestore(h.source.p, h.source.method, h.source.start, h.source.receiver, h.source.clear) {
		return nil
	}
	r := *q
	r.header = h
	return &r
}

// This is a no-fail install for the already-selected typed application;
// in particular a mixed frame cannot come alive without its actual
// independently prepared header cleanup.
func (q *nativeVMDeferredCodePatchesReady) install(c *Compiler) {
	if q == nil || c != q.c || c.closedPackageInit != q.init {
		return
	}
	for d, frame := range q.frames {
		h := q.source.prefix.buffer.root.vars.restore
		if h != nil && frame.own[h.start] && q.header == nil {
			continue
		}
		if c.staticDeferFrames == nil {
			c.staticDeferFrames = make(map[*ast.FuncDecl]staticDeferFrame)
		}
		c.staticDeferFrames[d] = frame
	}
}

func (q *nativeVMDeferredCodePatchesReady) stmt(e Emitter, d *ast.DeferStmt) string {
	if q == nil || e.c != q.c || e.c.closedPackageInit != q.init || e.p != q.source.prefix.buffer.p ||
		e.test || e.genericName != "" || !e.staticDefers {
		return ""
	}
	if q.header != nil {
		if s := q.header.emit(e, d); s != "" {
			return s
		}
	}
	if code := q.source.relay.stmt(e, d); code != "" {
		return code
	}
	if code := q.source.ifOpt.stmt(e, d); code != "" {
		return code
	}
	x, ok := q.source.patch[d]
	if !ok || !q.frames[x.decl].own[d] || !e.c.staticDeferFrames[x.decl].own[d] {
		return ""
	}
	field := name(q.source.prefix.buffer.compilerVec.Name())
	for _, v := range x.captures {
		mutable := q.source.mutable.forPatch(d)
		if e.slots[v] || (mutable == nil || mutable.object != v) && e.ptrElem(v.Type()) == nil {
			return ""
		}
	}
	temp := nativeVMCodeSlotTemp(d)
	code := "{ " + nativeVMReserveCodeSlot(temp, e.object(x.receiver, x.receiver.Name()), field)
	// Bind real captured pointers under their lexical Rust names. They
	// remain live after compilation grows both the scope and Code; ordinary
	// evaluation of the original word stays inside the deferred body.
	for _, v := range x.captures {
		binding := e.object(v, v.Name())
		code += "let " + binding + " = " + binding + ".clone(); "
	}
	instr := e.eval(x.value, e.p.Info.TypeOf(x.value))
	e.c.usesSlice, e.c.usesPtr = true, true
	return code + "_g_defers.push(move || { " + nativeVMFinishCodeSlot(temp, instr, field) + " }); }\n"
}

func (q *nativeVMDeferredCodePatchesReady) mutableStmt(e Emitter, node ast.Stmt) string {
	if q == nil || e.c != q.c || e.c.closedPackageInit != q.init || !e.staticDefers {
		return ""
	}
	return q.source.mutable.emitSlot(e, node)
}

func (q *nativeVMDeferredCodePatchesReady) mutableExpr(e Emitter, expr ast.Expr) string {
	if q == nil || e.c != q.c || e.c.closedPackageInit != q.init || !e.staticDefers || e.test || e.genericName != "" {
		return ""
	}
	slot := q.source.mutable.ownsSlot(e.p, expr)
	if slot == nil || e.slots[slot.object] || !e.c.staticDeferFrames[slot.late.decl].own[slot.late.stmt] {
		return ""
	}
	return e.object(slot.object, slot.object.Name()) + ".get()"
}
