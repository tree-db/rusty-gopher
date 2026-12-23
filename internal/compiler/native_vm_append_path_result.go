package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The actual _modify path input is the same ordered, freshly collected
// Go []any that is pushed by oppathend, not a string key list.
type nativeVMAppendPathResult struct {
	producer *nativeVMAppendProducers
	method   *types.Func
	exec     *ast.CallExpr
	pop      *ast.CallExpr
	assert   *ast.TypeAssertExpr
	paths    *types.Var
	frame    *types.Named
	key      *types.Var
	fresh    *ast.CompositeLit
	append   *ast.CallExpr
	swap     *ast.AssignStmt
}

func prepareNativeVMAppendPathResult(prod *nativeVMAppendProducers) *nativeVMAppendPathResult {
	if prod == nil || prod.words == nil || prod.values == nil || prod.values.wire == nil ||
		prod.pathEnd == nil || prod.pathStore == nil || prod.modify.append == nil {
		return nil
	}
	p, wire := prod.words.pkg, prod.values.wire
	op, _ := p.Type.Scope().Lookup("oppathend").(*types.Const)
	if op == nil || !prod.opcode(prod.pathEnd, op) {
		return nil
	}
	q := &nativeVMAppendPathResult{producer: prod}
	for _, f := range p.Files {
		par := parentNodes(f)
		block, _ := par[wire.dup].(*ast.BlockStmt)
		if block == nil {
			continue
		}
		for _, b := range block.List {
			a, _ := b.(*ast.CaseClause)
			if a == nil || len(a.List) != 1 || !nativeVMWireStackObject(p.Info, a.List[0], op) ||
				len(a.Body) != 5 {
				continue
			}
			fn, _ := a.Body[3].(*ast.ExprStmt)
			if fn == nil || q.exec != nil {
				return nil
			}
			push, canonical := wire.method(fn.X, 1)
			if push == nil || canonical != wire.push {
				return nil
			}
			call, collect := wire.method(push.Args[0], 0)
			if collect == nil {
				return nil
			}
			v := p.Info.TypeOf(call)
			if v == nil || ordinaryAnyCollectionTag(types.Unalias(v)) != "Array" {
				return nil
			}
			q.exec, q.method = call, collect
		}
	}
	if q.exec == nil || !q.matchCollect() {
		return nil
	}
	return q
}

func (q *nativeVMAppendPathResult) matchCollect() bool {
	p, wire := q.producer.words.pkg, q.producer.values.wire
	info := p.Info
	d := logicalDecl(p, q.method)
	sig, _ := q.method.Type().(*types.Signature)
	if d == nil || d.Body == nil || sig == nil || sig.Recv() == nil || len(d.Body.List) != 4 ||
		!types.Identical(sig.Recv().Type(), wire.env.Type()) {
		return false
	}
	b := d.Body.List
	start := nativeVMF64Assignment(b[0], token.DEFINE, 1, 1)
	collect, _ := b[1].(*ast.ForStmt)
	reverse, _ := b[2].(*ast.ForStmt)
	if start == nil || collect == nil || collect.Init != nil || collect.Cond != nil || collect.Post != nil ||
		collect.Body == nil || len(collect.Body.List) != 3 || reverse == nil ||
		reverse.Body == nil || len(reverse.Body.List) != 1 {
		return false
	}
	dest := ordinaryKeysDefined(info, start.Lhs[0])
	lit, _ := ast.Unparen(start.Rhs[0]).(*ast.CompositeLit)
	if dest == nil || lit == nil || len(lit.Elts) != 0 ||
		ordinaryAnyCollectionTag(dest.Type()) != "Array" ||
		ordinaryIteratorVariable(info, nativeVMWireStackReturn(b[3])) != dest {
		return false
	}
	block := collect.Body.List
	pop := nativeVMF64Assignment(block[0], token.DEFINE, 1, 1)
	halt, _ := block[1].(*ast.IfStmt)
	store := nativeVMF64Assignment(block[2], token.ASSIGN, 1, 1)
	if pop == nil || halt == nil || halt.Init != nil || halt.Else != nil || halt.Body == nil ||
		len(halt.Body.List) != 1 || store == nil || ordinaryIteratorVariable(info, store.Lhs[0]) != dest {
		return false
	}
	record := ordinaryKeysDefined(info, pop.Lhs[0])
	assert, _ := ast.Unparen(pop.Rhs[0]).(*ast.TypeAssertExpr)
	if record == nil || assert == nil || assert.Type == nil || info.TypeOf(assert.Type) == nil {
		return false
	}
	typ, _ := types.Unalias(info.TypeOf(assert.Type)).(*types.Named)
	if typ == nil || typ.Obj().Pkg() != p.Type || typ.Obj().Exported() ||
		!types.Identical(record.Type(), typ) {
		return false
	}
	st, _ := typ.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 2 {
		return false
	}
	call, _ := ast.Unparen(assert.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() ||
		!exactRecursiveEmptyInterface(info.TypeOf(call)) {
		return false
	}
	target, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if target == nil {
		return false
	}
	owner, field := logicalSelector(info, target.X, types.FieldVal, sig.Recv())
	selectPop := ordinaryVMCallDirectMethod(info, call)
	if owner == nil || field == nil || len(field.Index()) != 1 || selectPop == nil || selectPop.Name() != "pop" {
		return false
	}
	path, _ := field.Obj().(*types.Var)
	if path == nil || path.Exported() || path.Embedded() {
		return false
	}

	c, _ := ast.Unparen(halt.Cond).(*ast.BinaryExpr)
	done, _ := halt.Body.List[0].(*ast.BranchStmt)
	append := q.producer.values.builtin(store.Rhs[0], "append", 2)
	if c == nil || c.Op != token.EQL || !nativeVMWireStackObject(info, c.Y, types.Universe.Lookup("nil")) ||
		done == nil || done.Tok != token.BREAK || done.Label != nil || append == nil ||
		ordinaryIteratorVariable(info, append.Args[0]) != dest {
		return false
	}
	_, guard := logicalSelector(info, c.X, types.FieldVal, record)
	_, payload := logicalSelector(info, append.Args[1], types.FieldVal, record)
	if guard == nil || payload == nil || guard.Obj() != payload.Obj() ||
		len(guard.Index()) != 1 || len(payload.Index()) != 1 {
		return false
	}
	key, _ := guard.Obj().(*types.Var)
	if key == nil || key.Exported() || key.Embedded() || !exactRecursiveEmptyInterface(key.Type()) ||
		!q.matchReverse(reverse, dest) {
		return false
	}
	q.pop, q.assert, q.paths, q.frame, q.key, q.fresh, q.append = call, assert, path, typ, key, lit, append
	return true
}

func (q *nativeVMAppendPathResult) int(x ast.Expr, n int64) bool {
	v := q.producer.words.pkg.Info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	i, ok := constant.Int64Val(v)
	return ok && i == n
}

func (q *nativeVMAppendPathResult) offset(e ast.Expr, op token.Token, v *types.Var) bool {
	n, _ := ast.Unparen(e).(*ast.BinaryExpr)
	return n != nil && n.Op == op &&
		ordinaryIteratorVariable(q.producer.words.pkg.Info, n.X) == v && q.int(n.Y, 1)
}

func (q *nativeVMAppendPathResult) matchReverse(b *ast.ForStmt, vals *types.Var) bool {
	info := q.producer.words.pkg.Info
	start := nativeVMF64Assignment(b.Init, token.DEFINE, 2, 2)
	post := nativeVMF64Assignment(b.Post, token.ASSIGN, 2, 2)
	swap := nativeVMF64Assignment(b.Body.List[0], token.ASSIGN, 2, 2)
	test, _ := ast.Unparen(b.Cond).(*ast.BinaryExpr)
	if start == nil || post == nil || swap == nil || test == nil || test.Op != token.LSS || !q.int(start.Rhs[0], 0) {
		return false
	}
	i, j := ordinaryKeysDefined(info, start.Lhs[0]), ordinaryKeysDefined(info, start.Lhs[1])
	end, _ := ast.Unparen(start.Rhs[1]).(*ast.BinaryExpr)
	if i == nil || j == nil || i == j || end == nil || end.Op != token.SUB || !q.int(end.Y, 1) ||
		ordinaryIteratorVariable(info, test.X) != i || ordinaryIteratorVariable(info, test.Y) != j ||
		ordinaryIteratorVariable(info, post.Lhs[0]) != i || ordinaryIteratorVariable(info, post.Lhs[1]) != j ||
		!q.offset(post.Rhs[0], token.ADD, i) || !q.offset(post.Rhs[1], token.SUB, j) {
		return false
	}
	length := q.producer.values.builtin(end.X, "len", 1)
	if length == nil || ordinaryIteratorVariable(info, length.Args[0]) != vals {
		return false
	}
	want := [4]*types.Var{i, j, j, i}
	for j, x := range [4]ast.Expr{swap.Lhs[0], swap.Lhs[1], swap.Rhs[0], swap.Rhs[1]} {
		in, _ := ast.Unparen(x).(*ast.IndexExpr)
		if in == nil || ordinaryIteratorVariable(info, in.X) != vals || ordinaryIteratorVariable(info, in.Index) != want[j] {
			return false
		}
	}
	q.swap = swap
	return true
}

type nativeVMAppendPathReady struct {
	source *nativeVMAppendPathResult
}

func (q *nativeVMAppendPathResult) finish(c *Compiler,
	ownsPathFrames func(*Package, *types.Var, *types.Named, *types.Var, *ast.CallExpr, *ast.TypeAssertExpr) bool,
	ownsOrderedArray func(*Package, *ast.CompositeLit, *ast.CallExpr, *ast.AssignStmt) bool,
) *nativeVMAppendPathReady {
	if q == nil || c == nil || c.heapProfileName != heapMode || c.heapClasses == "" ||
		ownsPathFrames == nil || ownsOrderedArray == nil {
		return nil
	}
	p := q.producer.words.pkg
	if !ownsPathFrames(p, q.paths, q.frame, q.key, q.pop, q.assert) ||
		!ownsOrderedArray(p, q.fresh, q.append, q.swap) {
		return nil
	}
	return &nativeVMAppendPathReady{q}
}

func (q *nativeVMAppendPathReady) ownsPathOutput(p *Package, pathEnd, pathStore, append *ast.CompositeLit) bool {
	return q != nil && q.source != nil && p == q.source.producer.words.pkg && pathEnd == q.source.producer.pathEnd &&
		pathStore == q.source.producer.pathStore && append == q.source.producer.modify.append
}

// A nil key is the actual frame marker; the consumed prior depth is
// below it and remains in the shared stack until the original next pop.
// Both original pair operands are read before either reverse store.
func (q *nativeVMAppendPathReady) render(p *Package, fn *types.Func, recv string) string {
	if q == nil || q.source == nil || p != q.source.producer.words.pkg || fn != q.source.method || recv == "" {
		return ""
	}
	r := q.source
	return fmt.Sprintf("{ let _g_owner = %s; "+
		"let mut _g_path = crate::go_slice::Slice::<%s>::make(0, None); "+
		"loop { let _g_frame = _g_owner.with(|e| e.%s.clone()).with_mut(|s| s.pop()); "+
		"let crate::go_retained_indexed_value_stack::PathSlot::Frame(_g_frame) = _g_frame else { "+
		"unreachable!(\"checked path boundary retains its marker frame\") }; "+
		"if _g_frame.%s.is_nil() { break; } "+
		"_g_path = _g_path.append_values(vec![_g_frame.%s], 16, true); } "+
		"let mut _g_i = 0i64; let mut _g_j = _g_path.len() - 1; "+
		"while _g_i < _g_j { let (_g_a, _g_b) = (_g_path.get(_g_j as usize), _g_path.get(_g_i as usize)); "+
		"_g_path.set(_g_i as usize, _g_a); _g_path.set(_g_j as usize, _g_b); _g_i += 1; _g_j -= 1; } _g_path }",
		recv, ordinaryAnyRustType, name(r.paths.Name()), name(r.key.Name()), name(r.key.Name()))
}
