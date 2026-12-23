package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// One closed native file-vs-tee constructor. This is readiness only: its
// owner still has to prove nominal File origins, the holder's remaining
// consumers and the entire physical imports before emitting the recipe.
type liveFileOrTeePlan struct {
	owner          *types.Named
	readerField    *types.Var
	fileField      *types.Var
	bufferField    *types.Var
	receiver       *types.Var
	buffer         *types.Var
	fileAssertion  *ast.TypeAssertExpr
	seek           *ast.CallExpr
	tee            *ast.CallExpr
	fileResult     *ast.CompositeLit
	teeResult      *ast.CompositeLit
}

func liveFileStockNamed(t types.Type, path, name string) bool {
	if t == nil {
		return false
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	o := n.Obj()
	return o.Pkg() != nil && o.Pkg().Path() == path && o.Name() == name && o.Pkg().Scope().Lookup(name) == o
}

func liveFileStockPtr(t types.Type, path, name string) bool {
	if t == nil {
		return false
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	return ok && liveFileStockNamed(p.Elem(), path, name)
}

func liveFileUse(info *types.Info, x ast.Expr) types.Object {
	i, _ := ast.Unparen(x).(*ast.Ident)
	if i == nil {
		return nil
	}
	return info.Uses[i]
}

func liveFileDefinition(info *types.Info, x ast.Expr) *types.Var {
	i, _ := ast.Unparen(x).(*ast.Ident)
	if i == nil || i.Name == "_" {
		return nil
	}
	v, _ := info.Defs[i].(*types.Var)
	return v
}

func liveFilePositiveCheck(info *types.Info, x ast.Expr, err *types.Var) bool {
	b, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if b == nil || b.Op != token.EQL {
		return false
	}
	left, right := liveFileUse(info, b.X), liveFileUse(info, b.Y)
	nilObject := types.Universe.Lookup("nil")
	return left == err && right == nilObject || left == nilObject && right == err
}

func liveFileAddressOf(info *types.Info, x ast.Expr, obj *types.Var) bool {
	a, _ := ast.Unparen(x).(*ast.UnaryExpr)
	return a != nil && a.Op == token.AND && liveFileUse(info, a.X) == obj
}

func liveFileReturnedLiteral(info *types.Info, stmt ast.Stmt, owner *types.Named) (*ast.CompositeLit, []ast.Expr) {
	ret, _ := stmt.(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil, nil
	}
	ptr, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if ptr == nil || ptr.Op != token.AND {
		return nil, nil
	}
	lit, _ := ast.Unparen(ptr.X).(*ast.CompositeLit)
	if lit == nil || !types.Identical(info.TypeOf(lit), owner) || len(lit.Elts) != 3 {
		return nil, nil
	}
	st := owner.Underlying().(*types.Struct)
	out := make([]ast.Expr, 3)
	for idx, item := range lit.Elts {
		if kv, ok := item.(*ast.KeyValueExpr); ok {
			field := liveFileUse(info, kv.Key)
			idx = -1
			for i := 0; i < st.NumFields(); i++ {
				if st.Field(i) == field {
					idx = i
				}
			}
			if idx < 0 {
				return nil, nil
			}
			item = kv.Value
		}
		if out[idx] != nil {
			return nil, nil
		}
		out[idx] = item
	}
	return lit, out
}

func liveFileExactSeek(info *types.Info, call *ast.CallExpr, file *types.Var) bool {
	if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return false
	}
	method, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if method == nil || liveFileUse(info, method.X) != file {
		return false
	}
	sel := info.Selections[method]
	want := types.NewMethodSet(file.Type()).Lookup(nil, "Seek")
	if sel == nil || want == nil || sel.Kind() != types.MethodVal || sel.Obj() != want.Obj() {
		return false
	}
	fn, _ := sel.Obj().(*types.Func)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "os" {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), file.Type()) || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Params().At(0).Type() != types.Typ[types.Int64] ||
		sig.Params().At(1).Type() != types.Typ[types.Int] || sig.Results().Len() != 2 ||
		sig.Results().At(0).Type() != types.Typ[types.Int64] ||
		!types.Identical(sig.Results().At(1).Type(), types.Universe.Lookup("error").Type()) {
		return false
	}
	zero := info.Types[call.Args[0]].Value
	w, _ := ast.Unparen(call.Args[1]).(*ast.SelectorExpr)
	if zero == nil || zero.Kind() != constant.Int || constant.Sign(zero) != 0 || w == nil ||
		info.Selections[w] != nil {
		return false
	}
	qualifier, _ := liveFileUse(info, w.X).(*types.PkgName)
	v, _ := info.Uses[w.Sel].(*types.Const)
	return qualifier != nil && qualifier.Imported().Path() == "io" && v != nil &&
		qualifier.Imported().Scope().Lookup("SeekCurrent") == v && constant.Compare(v.Val(), token.EQL, constant.MakeInt64(1))
}

func liveFileExactTee(info *types.Info, call *ast.CallExpr, reader, buf *types.Var) bool {
	if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() ||
		liveFileUse(info, call.Args[0]) != reader || !liveFileAddressOf(info, call.Args[1], buf) {
		return false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil || !types.Identical(info.TypeOf(call), reader.Type()) {
		return false
	}
	q, _ := liveFileUse(info, s.X).(*types.PkgName)
	fn, _ := info.Uses[s.Sel].(*types.Func)
	return q != nil && q.Imported().Path() == "io" && fn != nil && q.Imported().Scope().Lookup("TeeReader") == fn
}

func planLiveFileOrTee(p *Package, decl *ast.FuncDecl) *liveFileOrTeePlan {
	if p == nil || p.Info == nil || p.Type == nil || decl == nil || decl.Recv != nil || decl.Type == nil ||
		decl.Type.TypeParams != nil || decl.Body == nil || len(decl.Body.List) != 3 {
		return nil
	}
	info := p.Info
	f, _ := info.Defs[decl.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || f.Exported() || f.Parent() != p.Type.Scope() {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!liveFileStockNamed(sig.Params().At(0).Type(), "io", "Reader") {
		return nil
	}
	reader := sig.Params().At(0)
	out, _ := types.Unalias(sig.Results().At(0).Type()).(*types.Pointer)
	if out == nil {
		return nil
	}
	owner, _ := types.Unalias(out.Elem()).(*types.Named)
	if owner == nil || owner.Obj().Pkg() != p.Type || owner.Obj().Exported() ||
		owner.Obj().Parent() != p.Type.Scope() || owner.TypeParams().Len() != 0 {
		return nil
	}
	st, _ := owner.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 3 {
		return nil
	}
	for i := 0; i < 3; i++ {
		if st.Tag(i) != "" {
			return nil
		}
	}
	rf, ff, bf := st.Field(0), st.Field(1), st.Field(2)
	if !rf.Embedded() || !types.Identical(rf.Type(), reader.Type()) || ff.Embedded() || ff.Exported() ||
		bf.Embedded() || bf.Exported() || !liveFileStockPtr(ff.Type(), "os", "File") ||
		!liveFileStockPtr(bf.Type(), "bytes", "Buffer") {
		return nil
	}

	a, _ := decl.Body.List[0].(*ast.IfStmt)
	if a == nil || a.Body == nil || a.Else != nil || len(a.Body.List) != 1 {
		return nil
	}
	init, _ := a.Init.(*ast.AssignStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 1 {
		return nil
	}
	file, yes := liveFileDefinition(info, init.Lhs[0]), liveFileDefinition(info, init.Lhs[1])
	assert, _ := ast.Unparen(init.Rhs[0]).(*ast.TypeAssertExpr)
	if file == nil || yes == nil || assert == nil || assert.Type == nil || !info.Types[assert].HasOk() ||
		!types.Identical(file.Type(), ff.Type()) || !types.Identical(info.TypeOf(assert.Type), ff.Type()) ||
		liveFileUse(info, assert.X) != reader || liveFileUse(info, a.Cond) != yes {
		return nil
	}

	check, _ := a.Body.List[0].(*ast.IfStmt)
	if check == nil || check.Body == nil || check.Else != nil || len(check.Body.List) != 1 {
		return nil
	}
	seekInit, _ := check.Init.(*ast.AssignStmt)
	if seekInit == nil || seekInit.Tok != token.DEFINE || len(seekInit.Lhs) != 2 || len(seekInit.Rhs) != 1 {
		return nil
	}
	ignored, _ := ast.Unparen(seekInit.Lhs[0]).(*ast.Ident)
	seekErr := liveFileDefinition(info, seekInit.Lhs[1])
	seek, _ := ast.Unparen(seekInit.Rhs[0]).(*ast.CallExpr)
	if ignored == nil || ignored.Name != "_" || seekErr == nil || !liveFileExactSeek(info, seek, file) ||
		!liveFilePositiveCheck(info, check.Cond, seekErr) {
		return nil
	}
	nilObj := types.Universe.Lookup("nil")
	fileResult, onFile := liveFileReturnedLiteral(info, check.Body.List[0], owner)
	if fileResult == nil || liveFileUse(info, onFile[0]) != file || liveFileUse(info, onFile[1]) != file ||
		liveFileUse(info, onFile[2]) != nilObj {
		return nil
	}

	slot, _ := decl.Body.List[1].(*ast.DeclStmt)
	if slot == nil {
		return nil
	}
	d, _ := slot.Decl.(*ast.GenDecl)
	if d == nil || d.Tok != token.VAR || len(d.Specs) != 1 {
		return nil
	}
	v, _ := d.Specs[0].(*ast.ValueSpec)
	if v == nil || v.Type == nil || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	buf := liveFileDefinition(info, v.Names[0])
	if buf == nil || !liveFileStockNamed(buf.Type(), "bytes", "Buffer") ||
		!types.Identical(types.NewPointer(buf.Type()), bf.Type()) {
		return nil
	}
	teeResult, otherwise := liveFileReturnedLiteral(info, decl.Body.List[2], owner)
	if teeResult == nil || liveFileUse(info, otherwise[1]) != nilObj || !liveFileAddressOf(info, otherwise[2], buf) {
		return nil
	}
	tee, _ := ast.Unparen(otherwise[0]).(*ast.CallExpr)
	if !liveFileExactTee(info, tee, reader, buf) {
		return nil
	}
	return &liveFileOrTeePlan{owner, rf, ff, bf, reader, buf, assert, seek, tee, fileResult, teeResult}
}
