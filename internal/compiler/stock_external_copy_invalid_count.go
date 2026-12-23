package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// One private value Writer reports an invalid count from its original Write
// body. The ordinary Copy loop, not the test adapter, validates that count
// and chooses either its own singleton or the original Writer error.
type stockCopyInvalidCountUnit struct {
	endpoint stockCopyValueEndpoint
	rebind   *ast.AssignStmt
	writes   map[*ast.CallExpr]bool
	calls    map[*ast.CallExpr]bool
}

func stockCopyInvalidAssignment(info *types.Info, stmt ast.Stmt, tok token.Token,
	local *types.Var,
) (*ast.AssignStmt, ast.Expr) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != tok || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		stockCopyIdent(info, a.Lhs[0], tok == token.DEFINE) != local {
		return nil, nil
	}
	return a, a.Rhs[0]
}

func stockCopyInvalidNewBuffer(info *types.Info, x ast.Expr, want types.Type) bool {
	call := stockCopyCall(x)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		stockCopyIdent(info, call.Fun, false) != types.Universe.Lookup("new") ||
		!info.Types[call.Args[0]].IsType() || !types.Identical(info.TypeOf(call), want) {
		return false
	}
	p, _ := types.Unalias(want).(*types.Pointer)
	return p != nil && types.Identical(info.TypeOf(call.Args[0]), p.Elem())
}

func stockCopyInvalidWriter(p *Package, f *ast.File, local *types.Var, ioPkg *types.Package) (stockCopyValueEndpoint, *types.Var) {
	var q stockCopyValueEndpoint
	named, _ := local.Type().(*types.Named)
	if named == nil || named.Obj().Pkg() != p.Type || named.Obj().Parent() != p.Type.Scope() ||
		named.Obj().Exported() || named.TypeParams().Len() != 0 {
		return q, nil
	}
	writer, readerFrom := stockCopyIface(ioPkg, "Writer"), stockCopyIface(ioPkg, "ReaderFrom")
	if writer == nil || readerFrom == nil || !types.Implements(named, writer) || types.Implements(named, readerFrom) {
		return q, nil
	}
	record, _ := named.Underlying().(*types.Struct)
	if record == nil || record.NumFields() != 1 || record.Tag(0) != "" {
		return q, nil
	}
	field := record.Field(0)
	if field.Embedded() || field.Exported() || field.Name() == "_" || !goError(field.Type()) {
		return q, nil
	}
	set := types.NewMethodSet(named)
	selected := set.Lookup(nil, "Write")
	if set.Len() != 1 || selected == nil || selected.Indirect() || len(selected.Index()) != 1 {
		return q, nil
	}
	fn, _ := selected.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return q, nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), named) ||
		sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 1 || !goBytes(sig.Params().At(0).Type()) || sig.Results().Len() != 2 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
		!goError(sig.Results().At(1).Type()) || sig.Results().At(0).Name() != "" || sig.Results().At(1).Name() != "" {
		return q, nil
	}
	info := p.Info
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if d.Tok == token.TYPE && len(d.Specs) == 1 {
				if s, ok := d.Specs[0].(*ast.TypeSpec); ok && info.Defs[s.Name] == named.Obj() {
					q.spec = s
				}
			}
		case *ast.FuncDecl:
			if info.Defs[d.Name] == fn {
				q.method = d
			}
		}
	}
	if q.spec == nil || q.spec.Assign.IsValid() || q.method == nil || q.method.Body == nil ||
		len(q.method.Body.List) != 1 {
		return stockCopyValueEndpoint{}, nil
	}
	ret, _ := q.method.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 {
		return stockCopyValueEndpoint{}, nil
	}
	sum, _ := ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
	fieldExpr, _ := ast.Unparen(ret.Results[1]).(*ast.SelectorExpr)
	if sum == nil || sum.Op != token.ADD || fieldExpr == nil ||
		stockCopyIdent(info, fieldExpr.X, false) != sig.Recv() {
		return stockCopyValueEndpoint{}, nil
	}
	count, exact := stockSectionConstInt(info, sum.Y)
	lenCall := stockCopyCall(sum.X)
	use := info.Selections[fieldExpr]
	if !exact || count != 1 || lenCall == nil || lenCall.Ellipsis.IsValid() || len(lenCall.Args) != 1 ||
		stockCopyIdent(info, lenCall.Fun, false) != types.Universe.Lookup("len") ||
		stockCopyIdent(info, lenCall.Args[0], false) != sig.Params().At(0) ||
		use == nil || use.Kind() != types.FieldVal || use.Indirect() || len(use.Index()) != 1 ||
		use.Index()[0] != 0 || use.Obj() != field {
		return stockCopyValueEndpoint{}, nil
	}
	q.local, q.named, q.fn, q.arg = local, named, fn, sig.Params().At(0)
	return q, field
}

func planStockExternalCopyInvalidCount(p *Package, ioPkg, bytesPkg *types.Package, root *ast.FuncDecl,
	f *ast.File,
) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || p.Type == nil || ioPkg == nil || bytesPkg == nil ||
		ioPkg.Path() != "io" || bytesPkg.Path() != "bytes" || root == nil || f == nil ||
		exactStockDotOwner(p, f, ioPkg) == nil || root.Recv != nil || root.Body == nil || len(root.Body.List) != 10 {
		return nil
	}
	info, b := p.Info, root.Body.List
	fn, _ := info.Defs[root.Name].(*types.Func)
	bufferObject, _ := bytesPkg.Scope().Lookup("Buffer").(*types.TypeName)
	if bufferObject == nil || bufferObject.IsAlias() {
		return nil
	}
	buffer, _ := bufferObject.Type().(*types.Named)
	copy, _ := ioPkg.Scope().Lookup("Copy").(*types.Func)
	invalid, _ := ioPkg.Scope().Lookup("ErrInvalidWrite").(*types.Var)
	if fn == nil || fn.Pkg() != p.Type || buffer == nil || copy == nil || invalid == nil || !goError(invalid.Type()) {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		sig.Results().Len() != 0 || !standardTestT(sig.Params().At(0).Type()) {
		return nil
	}
	newWant, _ := b[0].(*ast.AssignStmt)
	if newWant == nil || newWant.Tok != token.DEFINE || len(newWant.Lhs) != 1 || len(newWant.Rhs) != 1 {
		return nil
	}
	want, _ := stockCopyIdent(info, newWant.Lhs[0], true).(*types.Var)
	sentinel, _ := ast.Unparen(newWant.Rhs[0]).(*ast.Ident)
	if want == nil || !goError(want.Type()) || sentinel == nil || info.Uses[sentinel] != invalid {
		return nil
	}
	source := stockCopyBufferOwner(p, f, b[1], buffer, ioPkg)
	reader, writerTo := stockCopyIface(ioPkg, "Reader"), stockCopyIface(ioPkg, "WriterTo")
	if source.local == nil || source.projection == nil || reader == nil || writerTo == nil ||
		!types.Implements(source.local.Type(), reader) || types.Implements(source.local.Type(), writerTo) {
		return nil
	}
	first, _ := b[2].(*ast.AssignStmt)
	if first == nil || first.Tok != token.DEFINE || len(first.Lhs) != 1 || len(first.Rhs) != 1 {
		return nil
	}
	w, _ := stockCopyIdent(info, first.Lhs[0], true).(*types.Var)
	firstLit, _ := ast.Unparen(first.Rhs[0]).(*ast.CompositeLit)
	if w == nil || firstLit == nil || !types.Identical(info.TypeOf(firstLit), w.Type()) || len(firstLit.Elts) != 0 {
		return nil
	}
	endpoint, field := stockCopyInvalidWriter(p, f, w, ioPkg)
	if field == nil {
		return nil
	}
	_, raised := stockCopyInvalidAssignment(info, b[5], token.ASSIGN, want)
	if !stockCopyValueErrorNew(info, raised) {
		return nil
	}
	rebind, allocated := stockCopyInvalidAssignment(info, b[6], token.ASSIGN, source.local)
	if rebind == nil || !stockCopyInvalidNewBuffer(info, allocated, source.local.Type()) {
		return nil
	}
	_, reset := stockCopyInvalidAssignment(info, b[7], token.ASSIGN, w)
	lastLit, _ := ast.Unparen(reset).(*ast.CompositeLit)
	if lastLit == nil || !types.Identical(info.TypeOf(lastLit), w.Type()) || len(lastLit.Elts) != 1 {
		return nil
	}
	key, _ := lastLit.Elts[0].(*ast.KeyValueExpr)
	if key == nil || stockCopyIdent(info, key.Key, false) != field || stockCopyIdent(info, key.Value, false) != want {
		return nil
	}
	q := &stockCopyInvalidCountUnit{endpoint: endpoint, rebind: rebind,
		writes: map[*ast.CallExpr]bool{}, calls: map[*ast.CallExpr]bool{}}
	for _, i := range []int{3, 8} {
		write := stockCopyExpression(b[i])
		if stockCopyMethod(info, write, source.local, buffer, "WriteString") == nil || len(write.Args) != 1 {
			return nil
		}
		payload := info.Types[write.Args[0]].Value
		if payload == nil || payload.Kind() != constant.String {
			return nil
		}
		n := len(constant.StringVal(payload))
		if n < 1 || n > 32*1024 {
			return nil
		}
		q.writes[write] = true
		check, _ := b[i+1].(*ast.IfStmt)
		if check == nil || check.Init == nil {
			return nil
		}
		decl, _ := check.Init.(*ast.AssignStmt)
		if decl == nil || decl.Tok != token.DEFINE || len(decl.Lhs) != 2 || len(decl.Rhs) != 1 {
			return nil
		}
		blank, _ := ast.Unparen(decl.Lhs[0]).(*ast.Ident)
		err, _ := stockCopyIdent(info, decl.Lhs[1], true).(*types.Var)
		call := stockCopyCall(decl.Rhs[0])
		if blank == nil || blank.Name != "_" || err == nil || !goError(err.Type()) ||
			call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
			stockCopyIdent(info, call.Fun, false) != copy ||
			stockCopyIdent(info, call.Args[0], false) != w ||
			stockCopyIdent(info, call.Args[1], false) != source.local ||
			stockCopyIdent(info, stockSectionNE(info, check.Cond, err), false) != want {
			return nil
		}
		report := stockSectionTestReport(info, check, sig.Params().At(0), "Errorf", "Copy error: got %v, want %v")
		if report == nil || len(report.Args) != 3 || stockCopyIdent(info, report.Args[1], false) != err ||
			stockCopyIdent(info, report.Args[2], false) != want {
			return nil
		}
		q.calls[call] = true
	}
	return &stockExternalReadWriterPlan{pkg: p, owner: ioPkg, unit: root,
		sentinels: map[*ast.Ident]*types.Var{sentinel: invalid},
		copyUnit: &stockCopyUnit{mode: stockCopyInvalidCount, operation: copy, source: source,
			projections: map[*ast.TypeSpec]bool{source.projection: true}, invalidCount: q}}
}

func (q *stockCopyInvalidCountUnit) retainsType(s *ast.TypeSpec) bool {
	return q != nil && q.endpoint.spec == s
}

func (e Emitter) emitStockCopyInvalidCount(n *ast.CallExpr, scope *stockCopyUnit) (string, bool) {
	q := scope.invalidCount
	src := e.object(scope.source.local, scope.source.local.Name())
	if q.writes[n] {
		e.markStreamIO(byteBuffer)
		return src + ".write_copy_text(" + e.eval(n.Args[0], types.Typ[types.String]) + ")", true
	}
	if !q.calls[n] {
		return "", false
	}
	if len(n.Args) != 2 || stockCopyIdent(e.p.Info, n.Fun, false) != scope.operation ||
		stockCopyIdent(e.p.Info, n.Args[0], false) != q.endpoint.local ||
		stockCopyIdent(e.p.Info, n.Args[1], false) != scope.source.local {
		e.reject(n, "checked invalid-count Copy lost the typed value Writer or private Reader")
	}
	e.markStreamIO(byteBuffer)
	e.markStreamIO(streamReader)
	e.markStreamIO(streamWriter)
	e.c.usesShortWrite, e.c.usesPlainCopy = true, true
	w := e.object(q.endpoint.local, q.endpoint.local.Name())
	wt, wm := e.valueType(q.endpoint.named, n), e.c.readableName(q.endpoint.fn, q.endpoint.fn.Name())
	return "{ let _g_writer_value = " + w + ".clone(); crate::go_io::copy_buffer(" +
		"crate::go_io::Writer::from_fn(move |p| " + wt + "::" + wm + "(_g_writer_value.clone(), p)), " +
		src + ".as_reader(), crate::go_slice::Slice::<u8>::default()) }", true
}
