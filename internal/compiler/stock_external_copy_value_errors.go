package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// A value endpoint keeps the real original method and its one error field.
// The native interface conversion copies the record, not its error payload.
type stockCopyValueEndpoint struct {
	local  *types.Var
	named  *types.Named
	spec   *ast.TypeSpec
	method *ast.FuncDecl
	fn     *types.Func
	status *types.Var
	arg    *types.Var
}

type stockCopyValuePair struct {
	src stockCopyValueEndpoint
	dst stockCopyValueEndpoint
}

func stockCopyValueErrorNew(info *types.Info, x ast.Expr) bool {
	call := stockCopyCall(x)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !goError(info.TypeOf(call)) {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || info.Selections[sel] != nil {
		return false
	}
	b, _ := stockCopyIdent(info, sel.X, false).(*types.PkgName)
	if b == nil || b.Imported() == nil || b.Imported().Path() != "errors" {
		return false
	}
	fn, _ := b.Imported().Scope().Lookup("New").(*types.Func)
	v := info.Types[call.Args[0]].Value
	return fn != nil && info.Uses[sel.Sel] == fn && v != nil && v.Kind() == constant.String
}

func stockCopyValueBody(info *types.Info, decl *ast.FuncDecl, sig *types.Signature, field *types.Var, read bool) bool {
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 1 ||
		sig.Params().Len() != 1 || !goBytes(sig.Params().At(0).Type()) || sig.Results().Len() != 2 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || !goError(sig.Results().At(1).Type()) ||
		sig.Results().At(0).Name() != "" || sig.Results().At(1).Name() != "" || sig.Variadic() {
		return false
	}
	ret, _ := decl.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 {
		return false
	}
	get, _ := ast.Unparen(ret.Results[1]).(*ast.SelectorExpr)
	if get == nil || stockCopyIdent(info, get.X, false) != sig.Recv() {
		return false
	}
	s := info.Selections[get]
	if s == nil || s.Kind() != types.FieldVal || s.Indirect() || len(s.Index()) != 1 || s.Obj() != field {
		return false
	}
	if !read {
		v := info.Types[ret.Results[0]].Value
		return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
	}
	call := stockCopyCall(ret.Results[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		stockCopyIdent(info, call.Fun, false) != types.Universe.Lookup("copy") ||
		stockCopyIdent(info, call.Args[0], false) != sig.Params().At(0) {
		return false
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.CompositeLit)
	if lit == nil || !goBytes(info.TypeOf(lit)) || len(lit.Elts) == 0 || len(lit.Elts) > 64 {
		return false
	}
	for _, elt := range lit.Elts {
		if v := info.Types[elt].Value; v == nil || v.Kind() != constant.Int {
			return false
		}
	}
	return true
}

func stockCopyValueOwner(p *Package, file *ast.File, local *types.Var, init ast.Expr,
	method, optional *types.Interface, methodName string,
) (stockCopyValueEndpoint, bool) {
	var q stockCopyValueEndpoint
	info := p.Info
	n, _ := local.Type().(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Parent() != p.Type.Scope() ||
		n.Obj().Exported() || n.TypeParams().Len() != 0 ||
		!types.Implements(n, method) || types.Implements(n, optional) {
		return q, false
	}
	record, _ := n.Underlying().(*types.Struct)
	if record == nil || record.NumFields() != 1 || record.Tag(0) != "" {
		return q, false
	}
	field := record.Field(0)
	lit, _ := ast.Unparen(init).(*ast.CompositeLit)
	if field.Embedded() || field.Name() == "_" || !goError(field.Type()) ||
		lit == nil || !types.Identical(info.TypeOf(lit), n) || len(lit.Elts) != 1 {
		return q, false
	}
	pair, _ := lit.Elts[0].(*ast.KeyValueExpr)
	if pair == nil || stockCopyIdent(info, pair.Key, false) != field {
		return q, false
	}
	status, _ := stockCopyIdent(info, pair.Value, false).(*types.Var)
	if status == nil || !goError(status.Type()) {
		return q, false
	}
	set := types.NewMethodSet(n)
	selected := set.Lookup(nil, methodName)
	if set.Len() != 1 || selected == nil || selected.Indirect() || len(selected.Index()) != 1 {
		return q, false
	}
	fn, _ := selected.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return q, false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), n) ||
		sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
		return q, false
	}
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if d.Tok == token.TYPE && len(d.Specs) == 1 {
				if spec, ok := d.Specs[0].(*ast.TypeSpec); ok && info.Defs[spec.Name] == n.Obj() {
					q.spec = spec
				}
			}
		case *ast.FuncDecl:
			if info.Defs[d.Name] == fn {
				q.method = d
			}
		}
	}
	if q.spec == nil || q.spec.Assign.IsValid() ||
		!stockCopyValueBody(info, q.method, sig, field, methodName == "Read") {
		return stockCopyValueEndpoint{}, false
	}
	q.local, q.named, q.fn, q.status, q.arg = local, n, fn, status, sig.Params().At(0)
	return q, true
}

func stockCopyValueErrorf(info *types.Info, body *ast.BlockStmt, test, count, result *types.Var) bool {
	if body == nil || len(body.List) != 1 {
		return false
	}
	report := stockCopyExpression(body.List[0])
	if report == nil || report.Ellipsis.IsValid() || len(report.Args) != 3 ||
		stockCopyIdent(info, report.Args[1], false) != count || stockCopyIdent(info, report.Args[2], false) != result {
		return false
	}
	sel, _ := ast.Unparen(report.Fun).(*ast.SelectorExpr)
	if sel == nil || stockCopyIdent(info, sel.X, false) != test {
		return false
	}
	got, want := info.Selections[sel], types.NewMethodSet(test.Type()).Lookup(nil, "Errorf")
	format := info.Types[report.Args[0]].Value
	return got != nil && want != nil && got.Kind() == types.MethodVal && got.Obj() == want.Obj() &&
		slices.Equal(got.Index(), want.Index()) && format != nil && format.Kind() == constant.String
}

func planStockExternalCopyValueErrors(p *Package, ioPkg *types.Package, root *ast.FuncDecl, file *ast.File) *stockExternalReadWriterPlan {
	if p == nil || p.Type == nil || p.Info == nil || ioPkg == nil || ioPkg.Path() != "io" ||
		root == nil || file == nil || exactStockDotOwner(p, file, ioPkg) == nil ||
		root.Recv != nil || root.Body == nil || len(root.Body.List) != 4 {
		return nil
	}
	info, b := p.Info, root.Body.List
	fn, _ := info.Defs[root.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	test, _ := fn.Type().(*types.Signature)
	if test == nil || test.Variadic() || test.TypeParams().Len() != 0 || test.Params().Len() != 1 ||
		!standardTestT(test.Params().At(0).Type()) || test.Results().Len() != 0 {
		return nil
	}
	seed, _ := b[0].(*ast.AssignStmt)
	values, _ := b[1].(*ast.AssignStmt)
	result, _ := b[2].(*ast.AssignStmt)
	check, _ := b[3].(*ast.IfStmt)
	if seed == nil || values == nil || result == nil || check == nil ||
		seed.Tok != token.DEFINE || values.Tok != token.DEFINE || result.Tok != token.DEFINE ||
		len(seed.Lhs) != 2 || len(seed.Rhs) != 2 || len(values.Lhs) != 2 || len(values.Rhs) != 2 ||
		len(result.Lhs) != 2 || len(result.Rhs) != 1 || check.Init != nil || check.Else != nil {
		return nil
	}
	status := map[*types.Var]bool{}
	locals := map[*types.Var]ast.Expr{}
	for i := range 2 {
		err, _ := stockCopyIdent(info, seed.Lhs[i], true).(*types.Var)
		local, _ := stockCopyIdent(info, values.Lhs[i], true).(*types.Var)
		if err == nil || local == nil || status[err] || locals[local] != nil ||
			!goError(err.Type()) || !stockCopyValueErrorNew(info, seed.Rhs[i]) {
			return nil
		}
		status[err], locals[local] = true, values.Rhs[i]
	}
	call := stockCopyCall(result.Rhs[0])
	copy, _ := ioPkg.Scope().Lookup("Copy").(*types.Func)
	if copy == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		stockCopyIdent(info, call.Fun, false) != copy {
		return nil
	}
	dst, _ := stockCopyIdent(info, call.Args[0], false).(*types.Var)
	src, _ := stockCopyIdent(info, call.Args[1], false).(*types.Var)
	reader, writerTo := stockCopyIface(ioPkg, "Reader"), stockCopyIface(ioPkg, "WriterTo")
	writer, readerFrom := stockCopyIface(ioPkg, "Writer"), stockCopyIface(ioPkg, "ReaderFrom")
	if src == nil || dst == nil || src == dst || locals[src] == nil || locals[dst] == nil ||
		reader == nil || writerTo == nil || writer == nil || readerFrom == nil {
		return nil
	}
	r, rok := stockCopyValueOwner(p, file, src, locals[src], reader, writerTo, "Read")
	w, wok := stockCopyValueOwner(p, file, dst, locals[dst], writer, readerFrom, "Write")
	if !rok || !wok || r.status == w.status || !status[r.status] || !status[w.status] {
		return nil
	}
	n, _ := stockCopyIdent(info, result.Lhs[0], true).(*types.Var)
	err, _ := stockCopyIdent(info, result.Lhs[1], true).(*types.Var)
	cond, _ := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	if n == nil || err == nil || !types.Identical(n.Type(), types.Typ[types.Int64]) ||
		!goError(err.Type()) || cond == nil || cond.Op != token.LOR {
		return nil
	}
	count, _ := ast.Unparen(cond.X).(*ast.BinaryExpr)
	sent, _ := ast.Unparen(cond.Y).(*ast.BinaryExpr)
	if count == nil || count.Op != token.NEQ || stockCopyIdent(info, count.X, false) != n ||
		sent == nil || sent.Op != token.NEQ || stockCopyIdent(info, sent.X, false) != err ||
		stockCopyIdent(info, sent.Y, false) != w.status ||
		!stockCopyValueErrorf(info, check.Body, test.Params().At(0), n, err) {
		return nil
	}
	z := info.Types[count.Y].Value
	if z == nil || z.Kind() != constant.Int || constant.Sign(z) != 0 {
		return nil
	}
	return &stockExternalReadWriterPlan{pkg: p, owner: ioPkg, unit: root,
		copyUnit: &stockCopyUnit{mode: stockCopyValueErrors, operation: copy, call: call,
			valuePair: &stockCopyValuePair{src: r, dst: w}}}
}

func (q *stockCopyValuePair) retainsType(s *ast.TypeSpec) bool {
	return q != nil && (s == q.src.spec || s == q.dst.spec)
}

func (e Emitter) stockCopyValueUnusedParameter(f *ast.FuncDecl, v *types.Var) bool {
	s := e.c.stockExternalUnit
	if s == nil || s.pkg != e.p || s.copyUnit == nil || s.copyUnit.valuePair == nil || !e.test || e.genericName != "" {
		return false
	}
	q := s.copyUnit.valuePair
	return f == q.dst.method && v == q.dst.arg && goBytes(v.Type())
}

func (e Emitter) emitStockCopyValueErrors(n *ast.CallExpr, scope *stockCopyUnit) (string, bool) {
	if n != scope.call {
		return "", false
	}
	q := scope.valuePair
	if len(n.Args) != 2 || stockCopyIdent(e.p.Info, n.Fun, false) != scope.operation ||
		stockCopyIdent(e.p.Info, n.Args[0], false) != q.dst.local || stockCopyIdent(e.p.Info, n.Args[1], false) != q.src.local {
		e.reject(n, "checked value-endpoint Copy lost its original binding")
	}
	e.markStreamIO(streamReader)
	e.markStreamIO(streamWriter)
	e.c.usesShortWrite, e.c.usesPlainCopy = true, true
	w := e.object(q.dst.local, q.dst.local.Name())
	r := e.object(q.src.local, q.src.local.Name())
	wt, rt := e.valueType(q.dst.named, n), e.valueType(q.src.named, n)
	wm, rm := e.c.readableName(q.dst.fn, q.dst.fn.Name()), e.c.readableName(q.src.fn, q.src.fn.Name())
	return "{ let _g_writer_value = " + w + ".clone(); let _g_reader_value = " + r + ".clone(); " +
		"crate::go_io::copy_buffer(" +
		"crate::go_io::Writer::from_fn(move |p| " + wt + "::" + wm + "(_g_writer_value.clone(), p)), " +
		"crate::go_io::Reader::from_fn(move |p| " + rt + "::" + rm + "(_g_reader_value.clone(), p)), " +
		"crate::go_slice::Slice::<u8>::default()) }", true
}

func pinnedStockCopyTextErrors(root string) bool {
	const size = 3091
	const digest = "865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"
	path := filepath.Join(root, "errors", "errors.go")
	physical, resolve := filepath.EvalSymlinks(path)
	st, stat := os.Lstat(path)
	if resolve != nil || physical != path || stat != nil || !st.Mode().IsRegular() || st.Size() != size {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	b, err := io.ReadAll(io.LimitReader(f, size+1))
	closeErr := f.Close()
	return err == nil && closeErr == nil && len(b) == size && fmt.Sprintf("%x", sha256.Sum256(b)) == digest
}
