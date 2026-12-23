package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A source-owned compiler Code vector across the original append/build
// and transfer into Code and env. All three are shallow headers over
// []*code, not flat/copied Vecs; opcode and payload still live in each
// ordinary pointer record. This is not a proof about which instruction
// is initialized at an arbitrary control-flow edge.
type nativeVMCodeBuffer struct {
	root        *nativeVMRootScopeSlot
	entry       *nativeVMEntryPush
	p           *Package
	compilerVec *types.Var
	codeVec     *types.Var
	envVec      *types.Var
	codeKey     *ast.Ident
	returnVec   *ast.SelectorExpr
	entryCode   *types.Var
	entryOwner  *types.Var
	transfer    *ast.AssignStmt
	transferLHS *ast.SelectorExpr
	transferRHS *ast.SelectorExpr
	appendOne   *ast.AssignStmt
	appendMany  *ast.AssignStmt
}

func prepareNativeVMCodeBuffer(root *nativeVMRootScopeSlot, entry *nativeVMEntryPush) *nativeVMCodeBuffer {
	if root == nil || root.p == nil || root.p.Info == nil || root.p.Type == nil || root.words == nil ||
		root.vector == nil || root.compile == nil || entry == nil || entry.source == nil || entry.ingress == nil ||
		entry.source.p != root.p || entry.ingress.p != root.p || entry.source.method == nil {
		return nil
	}
	p := root.p
	compile := logicalDecl(p, root.compile)
	execute := logicalDecl(p, entry.source.method)
	es, _ := entry.source.method.Type().(*types.Signature)
	if compile == nil || compile.Body == nil || len(compile.Body.List) != 13 ||
		execute == nil || execute.Body == nil || len(execute.Body.List) != 6 ||
		es == nil || es.Recv() == nil || es.Params().Len() != 3 {
		return nil
	}
	ret, _ := compile.Body.List[12].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 ||
		!types.Identical(p.Info.TypeOf(ret.Results[0]), es.Params().At(0).Type()) {
		return nil
	}
	addr, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil
	}
	record, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if record == nil {
		return nil
	}
	q := &nativeVMCodeBuffer{root: root, entry: entry, p: p, compilerVec: root.vector,
		entryCode: es.Params().At(0), entryOwner: es.Recv()}
	for _, expr := range record.Elts {
		kv, _ := expr.(*ast.KeyValueExpr)
		if kv == nil || nativeVMEntryDirectField(p, kv.Value, root.owner) != q.compilerVec {
			continue
		}
		key, _ := ast.Unparen(kv.Key).(*ast.Ident)
		if key == nil || q.codeVec != nil {
			return nil
		}
		q.codeVec, _ = p.Info.Uses[key].(*types.Var)
		q.codeKey = key
		q.returnVec, _ = ast.Unparen(kv.Value).(*ast.SelectorExpr)
	}
	a := nativeVMF64Assignment(execute.Body.List[0], token.ASSIGN, 1, 1)
	if q.codeVec == nil || a == nil || nativeVMEntryDirectField(p, a.Rhs[0], q.entryCode) != q.codeVec {
		return nil
	}
	q.envVec = nativeVMEntryDirectField(p, a.Lhs[0], q.entryOwner)
	if q.envVec == nil || q.envVec == q.codeVec || q.envVec == q.compilerVec ||
		!types.Identical(q.envVec.Type(), q.compilerVec.Type()) || !types.Identical(q.codeVec.Type(), q.compilerVec.Type()) {
		return nil
	}
	q.transfer, q.transferLHS, q.transferRHS = a, ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr), ast.Unparen(a.Rhs[0]).(*ast.SelectorExpr)
	if !q.checkedFieldUses() {
		return nil
	}
	return q
}

func (q *nativeVMCodeBuffer) checkedFieldUses() bool {
	p := q.p
	for _, file := range p.Files {
		par := parentNodes(file)
		for n := range ast.Preorder(file) {
			id, _ := n.(*ast.Ident)
			if id == nil {
				continue
			}
			switch o := p.Info.Uses[id]; o {
			case q.codeVec:
				if id != q.codeKey && id != q.transferRHS.Sel {
					return false
				}
			case q.compilerVec, q.envVec:
				s, _ := closedCallableParent(par, id).(*ast.SelectorExpr)
				if s == nil || s.Sel != id {
					return false
				}
				host := ordinaryIteratorVariable(p.Info, s.X)
				field, _ := o.(*types.Var)
				if host == nil || field == nil || nativeVMEntryDirectField(p, s, host) != field {
					return false
				}
				if field == q.compilerVec && s == q.returnVec || field == q.envVec && s == q.transferLHS {
					continue
				}
				switch use := closedCallableParent(par, s).(type) {
				case *ast.CallExpr:
					if nativeCLIArgBuiltin(p, use, "len", 1) != nil && ast.Unparen(use.Args[0]) == s {
						continue
					}
					t, _ := ast.Unparen(use.Fun).(*ast.Ident)
					if field != q.compilerVec || t == nil || p.Info.Uses[t] != types.Universe.Lookup("append") ||
						len(use.Args) != 2 || ast.Unparen(use.Args[0]) != s ||
						!q.appendUse(par, use, host) {
						return false
					}
				case *ast.IndexExpr:
					if ast.Unparen(use.X) != s || !types.Identical(p.Info.TypeOf(use), types.NewPointer(q.root.words.owner)) ||
						!q.codeIndexUse(par, use, field == q.compilerVec) {
						return false
					}
				case *ast.RangeStmt:
					// The optional stock debug reader, if selected, may
					// iterate the header in place. Not a grant for debug
					// Error()/fmt or opaque callbacks.
					if field != q.envVec || ast.Unparen(use.X) != s || use.Body == nil {
						return false
					}
				case *ast.AssignStmt:
					if field != q.compilerVec || !q.headerAssignment(use, host, s) {
						return false
					}
				case *ast.SliceExpr:
					a, _ := closedCallableParent(par, use).(*ast.AssignStmt)
					if field != q.compilerVec || ast.Unparen(use.X) != s || a == nil ||
						!q.headerAssignment(a, host, nil) {
						return false
					}
				default:
					return false
				}
			}
		}
	}
	return q.appendOne != nil && q.appendMany != nil
}

func (q *nativeVMCodeBuffer) codeIndexUse(par map[ast.Node]ast.Node, use *ast.IndexExpr, writable bool) bool {
	switch parent := closedCallableParent(par, use).(type) {
	case *ast.SelectorExpr:
		// Independent Word record legality is still checked by its owner.
		s := q.p.Info.Selections[parent]
		return ast.Unparen(parent.X) == use && s != nil && s.Kind() == types.FieldVal &&
			(s.Obj() == q.root.words.discriminant || s.Obj() == q.root.words.payload)
	case *ast.BinaryExpr:
		other := parent.Y
		if ast.Unparen(other) == use {
			other = parent.X
		}
		return (parent.Op == token.EQL || parent.Op == token.NEQ) && q.p.Info.Types[other].IsNil()
	case *ast.AssignStmt:
		for _, dst := range parent.Lhs {
			if ast.Unparen(dst) == use {
				return writable && parent.Tok == token.ASSIGN && len(parent.Lhs) == 1 && len(parent.Rhs) == 1
			}
		}
		for _, src := range parent.Rhs {
			if ast.Unparen(src) == use {
				return parent.Tok == token.DEFINE || parent.Tok == token.ASSIGN
			}
		}
	}
	return false
}

func (q *nativeVMCodeBuffer) headerAssignment(a *ast.AssignStmt, owner *types.Var, left *ast.SelectorExpr) bool {
	if a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		(left != nil && ast.Unparen(a.Lhs[0]) != left) ||
		nativeVMEntryDirectField(q.p, a.Lhs[0], owner) != q.compilerVec {
		return false
	}
	switch r := ast.Unparen(a.Rhs[0]).(type) {
	case *ast.SliceExpr:
		return !r.Slice3 && r.Low == nil && r.High != nil && r.Max == nil &&
			nativeVMEntryDirectField(q.p, r.X, owner) == q.compilerVec
	case *ast.CallExpr:
		b, _ := ast.Unparen(r.Fun).(*ast.Ident)
		return b != nil && q.p.Info.Uses[b] == types.Universe.Lookup("append") &&
			len(r.Args) == 2 && nativeVMEntryDirectField(q.p, r.Args[0], owner) == q.compilerVec
	}
	return false
}

func (q *nativeVMCodeBuffer) appendUse(par map[ast.Node]ast.Node, call *ast.CallExpr, owner *types.Var) bool {
	a, _ := closedCallableParent(par, call).(*ast.AssignStmt)
	d := ordinaryIteratorEnclosingDecl(par, call)
	if a == nil || d == nil || d.Body == nil || !q.headerAssignment(a, owner, nil) ||
		ast.Unparen(a.Rhs[0]) != call {
		return false
	}
	fn, _ := q.p.Info.Defs[d.Name].(*types.Func)
	if fn == nil {
		return false
	}
	if fn == q.root.lazy {
		// The original nil reservation remains the actual other
		// thunks' obligation; no generic closure bypass.
		return !call.Ellipsis.IsValid() && q.p.Info.Types[call.Args[1]].IsNil()
	}
	if len(d.Body.List) != 1 || d.Body.List[0] != a {
		return false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != owner || sig.Results().Len() != 0 || sig.Params().Len() != 1 ||
		!nativeVMWireStackRef(q.p, call.Args[1], sig.Params().At(0)) {
		return false
	}
	param := sig.Params().At(0)
	if call.Ellipsis.IsValid() {
		if !sig.Variadic() || !types.Identical(param.Type(), q.compilerVec.Type()) || q.appendMany != nil {
			return false
		}
		q.appendMany = a
	} else {
		if sig.Variadic() || q.appendOne != nil ||
			!types.Identical(param.Type(), types.NewPointer(q.root.words.owner)) {
			return false
		}
		q.appendOne = a
	}
	return true
}

// Pure root reservation ownership; changing selected Code, variable
// frame or original successful Compile edge does not inherit this ticket.
func (q *nativeVMCodeBuffer) ownsBuffer(p *Package, owner, vector *types.Var, lazy *types.Func, run *ast.CallExpr) bool {
	return q != nil && q.root != nil && q.p == p && q.root.owner == owner && q.compilerVec == vector &&
		q.root.lazy == lazy && q.root.start == run && q.transfer != nil && q.appendOne != nil && q.appendMany != nil
}

func (q *nativeVMCodeBuffer) stmt(e Emitter, node ast.Stmt) string {
	if q == nil || e.p != q.p || e.test || e.genericName != "" || e.c.heapProfileName != heapMode ||
		e.c.ordinaryWordRecords[e.p.Type] != q.root.words {
		return ""
	}
	switch node {
	case q.transfer:
		env, bc := q.entryOwner, q.entryCode
		if e.ptrElem(env.Type()) == nil || e.ptrElem(bc.Type()) == nil || e.slots[env] || e.slots[bc] {
			return ""
		}
		e.c.usesSlice, e.c.usesPtr = true, true
		return "{ let _g_code = " + e.object(bc, bc.Name()) + ".with(|c| c." + name(q.codeVec.Name()) +
			".clone()); " + e.object(env, env.Name()) + ".with_mut(|e| e." + name(q.envVec.Name()) +
			" = _g_code); }\n"
	case q.appendOne, q.appendMany:
		a := node.(*ast.AssignStmt)
		field := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
		recv := ordinaryIteratorVariable(q.p.Info, field.X)
		c := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		x := c.Args[1]
		if recv == nil || e.ptrElem(recv.Type()) == nil || e.slots[recv] {
			return ""
		}
		e.c.usesSlice, e.c.usesPtr = true, true
		hdr := name(q.compilerVec.Name())
		payload := e.eval(x, q.p.Info.TypeOf(x))
		appendCode := "append_values(vec![_g_code], 8, true)"
		if node == q.appendMany {
			appendCode = "append_slice(_g_code, 8, true)"
		}
		// Reading a method parameter is a passive shallow Go copy;
		// don't retain a live field borrow through the append.
		return "{ let _g_owner = " + e.object(recv, recv.Name()) + ".clone(); let _g_hdr = _g_owner.with(|c| c." +
			hdr + ".clone()); let _g_code = " + payload + "; let _g_new = _g_hdr." + appendCode +
			"; _g_owner.with_mut(|c| c." + hdr + " = _g_new); }\n"
	}
	return ""
}
