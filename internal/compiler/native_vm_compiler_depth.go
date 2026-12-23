package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMDepthSite struct {
	decl     *ast.FuncDecl
	method   *types.Func
	receiver *types.Var
}

type nativeVMDepthLocal struct {
	site  nativeVMDepthSite
	value *types.Var
}

type nativeVMCompilerDepth struct {
	buffer *nativeVMCodeBuffer
	p      *Package
	fn     *types.Func
	depth  *types.Var
	vars   *types.Var
	funcs  *types.Var
	scopes *types.Var
	start  map[*ast.AssignStmt]nativeVMDepthLocal
	end    map[*ast.ExprStmt]nativeVMDepthLocal
	deferSite map[*ast.DeferStmt]nativeVMDepthSite
	mutable map[*types.Var]bool
}

// The original scope-depth callback keeps one concrete scope and just
// the lengths, not stale Slice headers. Reopening the captured lengths
// on that live scope preserves the current backing (including nilness)
// after nested compilers append or reallocate.
func prepareNativeVMCompilerDepth(buf *nativeVMCodeBuffer, fn *types.Func) *nativeVMCompilerDepth {
	if buf == nil || buf.root == nil || buf.p == nil || buf.p.Info == nil || fn == nil ||
		fn.Pkg() != buf.p.Type || fn.Exported() || buf.root.vars.restore == nil {
		return nil
	}
	p := buf.p
	decl := logicalDecl(p, fn)
	sig, _ := fn.Type().(*types.Signature)
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 4 || sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), buf.root.owner.Type()) || sig.Variadic() ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || !nativeVMRootScopeFnType(sig.Results().At(0).Type(), nil) {
		return nil
	}
	a := nativeVMF64Assignment(decl.Body.List[0], token.DEFINE, 1, 1)
	lengths := nativeVMF64Assignment(decl.Body.List[1], token.DEFINE, 2, 2)
	bump, _ := decl.Body.List[2].(*ast.IncDecStmt)
	f, _ := nativeVMWireStackReturn(decl.Body.List[3]).(*ast.FuncLit)
	if a == nil || lengths == nil || bump == nil || bump.Tok != token.INC ||
		f == nil || f.Body == nil || len(f.Body.List) != 3 {
		return nil
	}
	scope := ordinaryKeysDefined(p.Info, a.Lhs[0])
	c, scopes := sig.Recv(), buf.root.vars.restore.scopes
	get, _ := ast.Unparen(a.Rhs[0]).(*ast.IndexExpr)
	if scope == nil || !types.Identical(scope.Type(), buf.root.scope.Type()) || get == nil ||
		nativeVMEntryDirectField(p, get.X, c) != scopes {
		return nil
	}
	last, _ := ast.Unparen(get.Index).(*ast.BinaryExpr)
	if last == nil || last.Op != token.SUB || !nativeVMEntryInt(p, last.Y, 1) {
		return nil
	}
	sz := nativeCLIArgBuiltin(p, last.X, "len", 1)
	if sz == nil || nativeVMEntryDirectField(p, sz.Args[0], c) != scopes {
		return nil
	}
	depth := nativeVMEntryDirectField(p, bump.X, scope)
	down, _ := f.Body.List[0].(*ast.IncDecStmt)
	if depth == nil || !types.Identical(depth.Type(), types.Typ[types.Int]) || down == nil || down.Tok != token.DEC ||
		nativeVMEntryDirectField(p, down.X, scope) != depth {
		return nil
	}
	fields := [2]*types.Var{}
	for i := range fields {
		l := nativeCLIArgBuiltin(p, lengths.Rhs[i], "len", 1)
		take := ordinaryKeysDefined(p.Info, lengths.Lhs[i])
		set := nativeVMF64Assignment(f.Body.List[i+1], token.ASSIGN, 1, 1)
		if l == nil || take == nil || set == nil {
			return nil
		}
		field := nativeVMEntryDirectField(p, l.Args[0], scope)
		sub, _ := ast.Unparen(set.Rhs[0]).(*ast.SliceExpr)
		if field == nil || sub == nil || sub.Slice3 || sub.Low != nil || sub.Max != nil ||
			!nativeVMWireStackRef(p, sub.High, take) ||
			nativeVMEntryDirectField(p, sub.X, scope) != field ||
			nativeVMEntryDirectField(p, set.Lhs[0], scope) != field {
			return nil
		}
		t, _ := types.Unalias(field.Type()).(*types.Slice)
		if t == nil {
			return nil
		}
		fields[i] = field
	}
	if fields[0] == fields[1] {
		return nil
	}
	q := &nativeVMCompilerDepth{buffer: buf, p: p, fn: fn, depth: depth, scopes: scopes, vars: fields[0], funcs: fields[1],
		start: map[*ast.AssignStmt]nativeVMDepthLocal{}, end: map[*ast.ExprStmt]nativeVMDepthLocal{},
		deferSite: map[*ast.DeferStmt]nativeVMDepthSite{}, mutable: map[*types.Var]bool{}}
	if !q.allCalls() {
		return nil
	}
	return q
}

func (q *nativeVMCompilerDepth) allCalls() bool {
	locals := map[*types.Var]nativeVMDepthSite{}
	p := q.p
	for _, f := range p.Files {
		par := parentNodes(f)
		for node := range ast.Preorder(f) {
			id, _ := node.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != q.fn {
				continue
			}
			s, _ := closedCallableParent(par, id).(*ast.SelectorExpr)
			if s == nil || s.Sel != id {
				return false
			}
			call, _ := closedCallableParent(par, s).(*ast.CallExpr)
			d := ordinaryIteratorEnclosingDecl(par, s)
			if call == nil || ast.Unparen(call.Fun) != s || call.Ellipsis.IsValid() || len(call.Args) != 0 ||
				d == nil || d.Body == nil {
				return false
			}
			_, sel, chosen := ordinaryNormalizeBoundCall(p, call)
			owner, _ := p.Info.Defs[d.Name].(*types.Func)
			if sel == nil || chosen != q.fn || owner == nil {
				return false
			}
			ownerSig, _ := owner.Type().(*types.Signature)
			if ownerSig == nil || ownerSig.Recv() == nil || !nativeVMWireStackRef(p, sel.X, ownerSig.Recv()) {
				return false
			}
			site := nativeVMDepthSite{d, owner, ownerSig.Recv()}
			switch use := closedCallableParent(par, call).(type) {
			case *ast.AssignStmt:
				if len(use.Lhs) != 1 || len(use.Rhs) != 1 || ast.Unparen(use.Rhs[0]) != call {
					return false
				}
				var v *types.Var
				switch use.Tok {
				case token.DEFINE:
					v = ordinaryKeysDefined(p.Info, use.Lhs[0])
				case token.ASSIGN:
					v = ordinaryIteratorVariable(p.Info, use.Lhs[0])
				default:
					return false
				}
				if v == nil || !nativeVMRootScopeFnType(v.Type(), nil) {
					return false
				}
				if old, found := locals[v]; found && old != site {
					return false
				}
				locals[v] = site
				q.start[use] = nativeVMDepthLocal{site, v}
			case *ast.CallExpr:
				again, _ := closedCallableParent(par, use).(*ast.DeferStmt)
				if again == nil || again.Call != use || ast.Unparen(use.Fun) != call ||
					use.Ellipsis.IsValid() || len(use.Args) != 0 {
					return false
				}
				q.deferSite[again] = site
			default:
				return false
			}
		}
	}
	if len(q.start) == 0 || len(q.deferSite) == 0 {
		return false
	}
	for v, owner := range locals {
		if !q.linearDepthLocal(v, owner) {
			return false
		}
	}
	return len(q.end) == len(q.start)
}

func (q *nativeVMCompilerDepth) linearDepthLocal(v *types.Var, owner nativeVMDepthSite) bool {
	p := q.p
	par := parentNodes(owner.decl.Body)
	var block *ast.BlockStmt
	begin, end := 0, 0
	ready := false
	take := func(n ast.Node) bool {
		b, _ := closedCallableParent(par, n).(*ast.BlockStmt)
		if b == nil || block != nil && b != block {
			return false
		}
		block = b
		return true
	}
	for n := range ast.Preorder(owner.decl.Body) {
		if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
			return false
		}
		if a, ok := n.(*ast.AssignStmt); ok && q.start[a].value == v {
			if ready || !take(a) || (begin == 0) != (a.Tok == token.DEFINE) {
				return false
			}
			begin++
			ready = true
		}
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != v {
			continue
		}
		parent := closedCallableParent(par, id)
		if a, _ := parent.(*ast.AssignStmt); a != nil && q.start[a].value == v && ast.Unparen(a.Lhs[0]) == id {
			continue
		}
		call, _ := parent.(*ast.CallExpr)
		if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() || ast.Unparen(call.Fun) != id || !ready {
			return false
		}
		stmt, _ := closedCallableParent(par, call).(*ast.ExprStmt)
		if stmt == nil || !take(stmt) {
			return false
		}
		q.end[stmt] = nativeVMDepthLocal{owner, v}
		end++
		ready = false
	}
	if !ready && begin != 0 && begin == end {
		q.mutable[v] = begin > 1
		return true
	}
	return false
}

type nativeVMCompilerDepthReady struct {
	source *nativeVMCompilerDepth
	c      *Compiler
	init   *closedPackageInitPlan
}

// The factory keeps its original bounds/nil behavior at entry. After a
// successful capture, require monotone *capacity* on both live fields.
// Old lengths may exceed current len after nested trimming; forcing len
// equality or restoring old headers is wrong. The actual defer frame
// separately checks absence of re-entry and outstanding owner borrows.
func (q *nativeVMCompilerDepth) finish(c *Compiler, init *closedPackageInitPlan,
	capacity *nativeVMDepthCapacity) *nativeVMCompilerDepthReady {
	if q == nil || c == nil || init == nil || capacity == nil || capacity.source != q || c.heapProfileName != heapMode {
		return nil
	}
	return &nativeVMCompilerDepthReady{q, c, init}
}

func (q *nativeVMCompilerDepthReady) active(e Emitter) bool {
	return q != nil && q.source != nil && e.c == q.c && e.p == q.source.p &&
		e.c.closedPackageInit == q.init && e.c.ordinaryWordRecords[e.p.Type] == q.source.buffer.root.words &&
		!e.test && e.genericName == ""
}

func (q *nativeVMCompilerDepthReady) plan(e Emitter, recv *types.Var) string {
	if !q.active(e) || recv == nil || e.ptrElem(recv.Type()) == nil || e.slots[recv] {
		return ""
	}
	s := q.source
	scopes, vars, funcs, depth := name(s.scopes.Name()), name(s.vars.Name()), name(s.funcs.Name()), name(s.depth.Name())
	e.c.usesPtr, e.c.usesSlice = true, true
	return fmt.Sprintf("{ let _g_scopes = %s.with(|c| c.%s.clone()); "+
		"let _g_scope = _g_scopes.get(usize::try_from(_g_scopes.len().wrapping_sub(1)).expect(\"slice index out of range\")); "+
		"let (_g_l, _g_m) = _g_scope.with(|s| (s.%s.len(), s.%s.len())); "+
		"_g_scope.with_mut(|s| s.%s = s.%s.wrapping_add(1)); "+
		"Box::new(move || _g_scope.with_mut(|s| { "+
		"s.%s = s.%s.wrapping_sub(1); "+
		"s.%s = s.%s.view(None, Some(_g_l as usize), None); "+
		"s.%s = s.%s.view(None, Some(_g_m as usize), None); })) }",
		e.object(recv, recv.Name()), scopes, vars, funcs, depth, depth, depth, depth, vars, vars, funcs, funcs)
}

func (q *nativeVMCompilerDepthReady) stmt(e Emitter, node ast.Stmt) string {
	if !q.active(e) {
		return ""
	}
	switch n := node.(type) {
	case *ast.AssignStmt:
		d, ok := q.source.start[n]
		if !ok || e.slots[d.value] {
			return ""
		}
		if x := q.plan(e, d.site.receiver); x != "" {
			head, tail := "", ""
			if n.Tok == token.DEFINE {
				head, tail = "let ", ": Box<dyn FnOnce()>"
				if q.source.mutable[d.value] {
					head = "let mut "
				}
			}
			return head + e.object(d.value, d.value.Name()) + tail + " = " + x + ";\n"
		}
	case *ast.ExprStmt:
		d, ok := q.source.end[n]
		if ok && !e.slots[d.value] {
			return e.object(d.value, d.value.Name()) + "();\n"
		}
	case *ast.DeferStmt:
		d, ok := q.source.deferSite[n]
		if ok && e.staticDefers && e.c.staticDeferFrames[d.decl].own[n] {
			if x := q.plan(e, d.receiver); x != "" {
				return "{ let _g_action: Box<dyn FnOnce()> = " + x + "; _g_defers.push(_g_action); }\n"
			}
		}
	}
	return ""
}

// The original private factory remains represented in its original file,
// and all calls have an independently checked one-direction local/defer
// lowering. A coordinator can use this at the function-body/type hook.
func (q *nativeVMCompilerDepthReady) factory(e Emitter, f *types.Func) (result, body string) {
	if !q.active(e) || f == nil || f != q.source.fn {
		return "", ""
	}
	sig := f.Type().(*types.Signature)
	code := q.plan(e, sig.Recv())
	if code == "" {
		return "", ""
	}
	return "Box<dyn FnOnce()>", code
}

type nativeVMDepthCapacity struct {
	source *nativeVMCompilerDepth
	writes int
}

// A completed factory captures a nonnil scope (it has read both fields).
// All updates to either header must preserve its capacity on that very
// same scope object. This is why a later original [:saved] cannot trap
// even when another scope cleanup temporarily reduced visible len.
func (q *nativeVMCompilerDepth) prepareCapacity() *nativeVMDepthCapacity {
	if q == nil || q.p == nil || q.p.Info == nil || q.buffer == nil ||
		q.buffer.root == nil || q.buffer.root.scope == nil {
		return nil
	}
	p := q.p
	scopePtr, _ := types.Unalias(q.buffer.root.scope.Type()).(*types.Pointer)
	if scopePtr == nil {
		return nil
	}
	writes := 0
	for _, f := range p.Files {
		par := parentNodes(f)
		for n := range ast.Preorder(f) {
			if a, ok := n.(*ast.AssignStmt); ok {
				for _, lhs := range a.Lhs {
					// A full overwrite through *scope could replace
					// both headers without mentioning either field.
					if x, ok := ast.Unparen(lhs).(*ast.StarExpr); ok &&
						types.Identical(p.Info.TypeOf(x), scopePtr.Elem()) {
						return nil
					}
				}
			}
			id, _ := n.(*ast.Ident)
			if id == nil || (p.Info.Uses[id] != q.vars && p.Info.Uses[id] != q.funcs) {
				continue
			}
			s, _ := closedCallableParent(par, id).(*ast.SelectorExpr)
			if s == nil || s.Sel != id {
				return nil
			}
			switch x := closedCallableParent(par, s).(type) {
			case *ast.AssignStmt:
				if x.Tok != token.ASSIGN || len(x.Lhs) != 1 || len(x.Rhs) != 1 || ast.Unparen(x.Lhs[0]) != s {
					return nil
				}
				switch rhs := ast.Unparen(x.Rhs[0]).(type) {
				case *ast.SliceExpr:
					if rhs.Low != nil || rhs.Max != nil || rhs.Slice3 || !nativeVMDepthSameField(p, s, rhs.X) {
						return nil
					}
				case *ast.CallExpr:
					fun, _ := ast.Unparen(rhs.Fun).(*ast.Ident)
					if fun == nil || p.Info.Uses[fun] != types.Universe.Lookup("append") ||
						len(rhs.Args) < 2 || !nativeVMDepthSameField(p, s, rhs.Args[0]) {
						return nil
					}
				default:
					return nil
				}
				writes++
			case *ast.CallExpr:
				if nativeCLIArgBuiltin(p, x, "len", 1) != nil && ast.Unparen(x.Args[0]) == s {
					continue
				}
				a, _ := closedCallableParent(par, x).(*ast.AssignStmt)
				if a == nil || len(a.Lhs) != 1 || len(a.Rhs) != 1 || ast.Unparen(a.Rhs[0]) != x ||
					len(x.Args) < 2 || ast.Unparen(x.Args[0]) != s || !nativeVMDepthSameField(p, s, a.Lhs[0]) {
					return nil
				}
			case *ast.SliceExpr:
				if ast.Unparen(x.X) != s {
					return nil
				}
				switch use := closedCallableParent(par, x).(type) {
				case *ast.RangeStmt:
					if ast.Unparen(use.X) != x {
						return nil
					}
				case *ast.AssignStmt:
					if len(use.Lhs) != 1 || len(use.Rhs) != 1 || ast.Unparen(use.Rhs[0]) != x ||
						!nativeVMDepthSameField(p, s, use.Lhs[0]) {
						return nil
					}
				default:
					return nil
				}
			case *ast.RangeStmt:
				if ast.Unparen(x.X) != s {
					return nil
				}
			case *ast.IndexExpr:
				if ast.Unparen(x.X) != s {
					return nil
				}
			default:
				return nil
			}
		}
	}
	if writes == 0 {
		return nil
	}
	return &nativeVMDepthCapacity{q, writes}
}

func nativeVMDepthSameField(p *Package, first *ast.SelectorExpr, rhs ast.Expr) bool {
	second, _ := ast.Unparen(rhs).(*ast.SelectorExpr)
	if second == nil {
		return false
	}
	a, b := p.Info.Selections[first], p.Info.Selections[second]
	if a == nil || b == nil || a.Kind() != types.FieldVal || b.Kind() != types.FieldVal || a.Obj() != b.Obj() {
		return false
	}
	switch x := ast.Unparen(first.X).(type) {
	case *ast.Ident:
		r, _ := ast.Unparen(second.X).(*ast.Ident)
		obj, _ := p.Info.Uses[x].(*types.Var)
		return r != nil && obj != nil && p.Info.Uses[r] == obj
	case *ast.SelectorExpr:
		return nativeVMDepthSameField(p, x, second.X)
	}
	return false
}
