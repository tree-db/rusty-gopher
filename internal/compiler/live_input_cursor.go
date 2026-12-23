package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The original input-holder method first observes a Tee or acquires a
// same-file restore lease. Its remaining Copy/LimitReader calls and its
// caller's projected syntax/line pointers are separate obligations.
type liveInputCursorPlan struct {
	owner       *liveFileOrTeePlan
	method      *types.Func
	body        *ast.BlockStmt
	bufferArm   *ast.IfStmt
	savedArm    *ast.IfStmt
	save        *ast.CallExpr
	deferSeek   *ast.CallExpr
	rewind      *ast.CallExpr
	receiver    *types.Var
	fileUses    map[*ast.SelectorExpr]bool
}

func inputCursorStmtCall(s ast.Stmt) *ast.CallExpr {
	stmt, _ := s.(*ast.ExprStmt)
	if stmt == nil {
		return nil
	}
	return logicalCall(stmt.X)
}

func inputCursorNilCompare(info *types.Info, x ast.Expr, v *types.Var, wantEqual bool) bool {
	n, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if n == nil ||
		(wantEqual && n.Op != token.EQL) || (!wantEqual && n.Op != token.NEQ) {
		return false
	}
	a, b := logicalID(info, n.X, false), logicalID(info, n.Y, false)
	z := types.Universe.Lookup("nil")
	return (a == v && b == z) || (b == v && a == z)
}

func inputCursorIOConst(info *types.Info, x ast.Expr, wantName string, wantValue int64) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil {
		return false
	}
	pkg, _ := logicalID(info, s.X, false).(*types.PkgName)
	c, _ := info.Uses[s.Sel].(*types.Const)
	if pkg == nil || pkg.Imported() == nil || pkg.Imported().Path() != "io" || c == nil ||
		pkg.Imported().Scope().Lookup(wantName) != c || c.Val().Kind() != constant.Int {
		return false
	}
	xval, ok := constant.Int64Val(c.Val())
	return ok && xval == wantValue
}

func inputCursorExactSeek(info *types.Info, call *ast.CallExpr, receiver, field, offset *types.Var,
	whence string, nativeWhence int64) *ast.SelectorExpr {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		!inputCursorIOConst(info, call.Args[1], whence, nativeWhence) {
		return nil
	}
	if offset == nil {
		v := info.Types[call.Args[0]].Value
		if v == nil || v.Kind() != constant.Int || constant.Sign(v) != 0 {
			return nil
		}
	} else if logicalID(info, call.Args[0], false) != offset {
		return nil
	}
	s, m := logicalSelector(info, call.Fun, types.MethodVal, nil)
	if s == nil {
		return nil
	}
	file, member := logicalSelector(info, s.X, types.FieldVal, receiver)
	if file == nil || member.Obj() != field || !liveFileStockPtr(field.Type(), "os", "File") {
		return nil
	}
	f, _ := m.Obj().(*types.Func)
	stock := types.NewMethodSet(field.Type()).Lookup(nil, "Seek")
	if stock == nil || f == nil || stock.Obj() != f || f.Pkg() == nil || f.Pkg().Path() != "os" ||
		!types.Identical(m.Recv(), field.Type()) {
		return nil
	}
	return file
}

// Inventory all dynamic file field uses from the same holder. We may retain
// the current file once for a restore with an ordinary Rc clone precisely
// because this slot is immutable after its two proven constructors. Reading
// the File may change the descriptor cursor, never this pointer identity.
func proveLiveInputCursor(p *Package, holder *liveFileOrTeePlan, fieldTicket *logicalDecoderFieldTicket) *liveInputCursorPlan {
	if p == nil || p.Type == nil || p.Info == nil || holder == nil || fieldTicket == nil ||
		holder.owner == nil || holder.owner != fieldTicket.reader || holder.fileField == nil ||
		holder.bufferField == nil || holder.fileResult == nil || holder.teeResult == nil ||
		fieldTicket.contents == nil {
		return nil
	}
	info := p.Info
	_, used := logicalSelector(info, fieldTicket.contents.Fun, types.MethodVal, nil)
	if used == nil {
		return nil
	}
	obj, _ := used.Obj().(*types.Func)
	decl := logicalDecl(p, obj)
	if decl == nil || decl.Body == nil || len(decl.Body.List) < 4 {
		return nil
	}
	t, _ := obj.Type().(*types.Signature)
	if t == nil || t.Recv() == nil || !logicalPtr(t.Recv().Type(), holder.owner) ||
		t.Params().Len() != 2 || !types.Identical(t.Params().At(0).Type(), types.NewPointer(types.Typ[types.Int64])) ||
		!types.Identical(t.Params().At(1).Type(), types.NewPointer(types.Typ[types.Int])) ||
		t.Results().Len() != 1 || !types.Identical(t.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	recv, b := t.Recv(), decl.Body.List
	tee, _ := b[0].(*ast.IfStmt)
	if tee == nil || tee.Else != nil || len(tee.Body.List) != 1 {
		return nil
	}
	initial, _ := tee.Init.(*ast.AssignStmt)
	if initial == nil || initial.Tok != token.DEFINE || len(initial.Lhs) != 1 || len(initial.Rhs) != 1 {
		return nil
	}
	buf, _ := logicalID(info, initial.Lhs[0], true).(*types.Var)
	_, member := logicalSelector(info, initial.Rhs[0], types.FieldVal, recv)
	ret, _ := tee.Body.List[0].(*ast.ReturnStmt)
	if buf == nil || member == nil || member.Obj() != holder.bufferField ||
		!inputCursorNilCompare(info, tee.Cond, buf, false) || ret == nil || len(ret.Results) != 1 {
		return nil
	}
	stringCall := logicalCall(ret.Results[0])
	if stringCall == nil || len(stringCall.Args) != 0 || stringCall.Ellipsis.IsValid() {
		return nil
	}
	_, s := logicalSelector(info, stringCall.Fun, types.MethodVal, buf)
	stockString := types.NewMethodSet(buf.Type()).Lookup(nil, "String")
	if s == nil || stockString == nil || s.Obj() != stockString.Obj() ||
		!liveFileStockPtr(buf.Type(), "bytes", "Buffer") ||
		!types.Identical(info.TypeOf(stringCall), types.Typ[types.String]) {
		return nil
	}

	save, _ := b[1].(*ast.IfStmt)
	if save == nil || save.Else != nil || len(save.Body.List) != 1 {
		return nil
	}
	query, _ := save.Init.(*ast.AssignStmt)
	deferred, _ := save.Body.List[0].(*ast.DeferStmt)
	if query == nil || query.Tok != token.DEFINE || len(query.Lhs) != 2 || len(query.Rhs) != 1 ||
		deferred == nil || deferred.Call == nil || len(deferred.Call.Args) != 0 || deferred.Call.Ellipsis.IsValid() {
		return nil
	}
	current, _ := logicalID(info, query.Lhs[0], true).(*types.Var)
	err, _ := logicalID(info, query.Lhs[1], true).(*types.Var)
	capture, _ := ast.Unparen(deferred.Call.Fun).(*ast.FuncLit)
	if current == nil || err == nil || !types.Identical(current.Type(), types.Typ[types.Int64]) ||
		!types.Identical(err.Type(), types.Universe.Lookup("error").Type()) ||
		!inputCursorNilCompare(info, save.Cond, err, true) || capture == nil ||
		capture.Body == nil || len(capture.Body.List) != 1 || capture.Type.Params.NumFields() != 0 ||
		capture.Type.Results.NumFields() != 0 {
		return nil
	}
	saveCall := logicalCall(query.Rhs[0])
	restoreCall := inputCursorStmtCall(capture.Body.List[0])
	rewind := inputCursorStmtCall(b[2])
	a := inputCursorExactSeek(info, saveCall, recv, holder.fileField, nil, "SeekCurrent", 1)
	z := inputCursorExactSeek(info, restoreCall, recv, holder.fileField, current, "SeekStart", 0)
	r := inputCursorExactSeek(info, rewind, recv, holder.fileField, nil, "SeekStart", 0)
	if a == nil || z == nil || r == nil {
		return nil
	}
	out := &liveInputCursorPlan{owner: holder, method: obj, body: decl.Body, bufferArm: tee,
		savedArm: save, save: saveCall, deferSeek: restoreCall, rewind: rewind, receiver: recv,
		fileUses: map[*ast.SelectorExpr]bool{a: true, z: true, r: true}}
	allowed := map[*ast.Ident]bool{a.Sel: true, z.Sel: true, r.Sel: true}
	for _, init := range []*ast.CompositeLit{holder.fileResult, holder.teeResult} {
		for _, part := range init.Elts {
			kv, _ := part.(*ast.KeyValueExpr)
			if kv == nil {
				continue
			}
			key, _ := ast.Unparen(kv.Key).(*ast.Ident)
			if key != nil && info.Uses[key] == holder.fileField {
				allowed[key] = true
			}
		}
	}
	accepted := []ast.Expr{holder.fileResult.Type, holder.teeResult.Type, logicalInputHolderResultType(p, holder)}
	for _, f := range p.Files {
		for n := range ast.Preorder(f) {
			switch x := n.(type) {
			case *ast.CompositeLit:
				if info.TypeOf(x) == holder.owner && x != holder.fileResult && x != holder.teeResult {
					return nil
				}
			case *ast.StarExpr:
				if !info.Types[x].IsType() && info.TypeOf(x) == holder.owner {
					// No whole-owner overwrite or value alias can change
					// which descriptor an original deferred field read sees.
					return nil
				}
			case *ast.StructType:
				for _, field := range x.Fields.List {
					if !logicalPtr(info.TypeOf(field.Type), holder.owner) {
						continue
					}
					// Merely holding a private pointer, as both the real
					// JSON and YAML iterators do, cannot replace its
					// concrete file slot. Their own origin remains separate.
					if len(field.Names) != 1 || field.Names[0].IsExported() {
						return nil
					}
					accepted = append(accepted, field.Type)
				}
			}
		}
	}
	if !logicalCloseTypeUses(p, holder.owner, accepted) {
		return nil
	}
	parents := parentNodes(decl.Body)
	for node := range ast.Preorder(decl.Body) {
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == recv {
			host := fixtureOuter(id, parents)
			s, _ := parents[host].(*ast.SelectorExpr)
			if s == nil || s.X != host {
				return nil // the deferred function must not see a rebound receiver
			}
		}
		s, ok := node.(*ast.SelectorExpr)
		if !ok || info.Uses[s.Sel] != holder.fileField || allowed[s.Sel] {
			continue
		}
		site, field := logicalSelector(info, s, types.FieldVal, recv)
		if site == nil || field.Obj() != holder.fileField {
			return nil
		}
		host := fixtureOuter(s, parents)
		switch parent := parents[host].(type) {
		case *ast.CallExpr:
			if logicalStockFunc(info, parent, "io", "LimitReader") == nil ||
				len(parent.Args) != 2 || parent.Args[0] != host {
				return nil
			}
		case *ast.AssignStmt:
			if parent.Tok != token.ASSIGN || len(parent.Rhs) != 1 || parent.Rhs[0] != host ||
				len(parent.Lhs) != 1 || logicalNominal(info.TypeOf(parent.Lhs[0]), "io", "Reader") == nil {
				return nil
			}
		default:
			return nil // never an address, write, method value, callback or arbitrary alias
		}
		out.fileUses[site], allowed[s.Sel] = true, true
	}
	for id, used := range info.Uses {
		if used == holder.fileField && !allowed[id] {
			return nil
		}
	}
	return out
}

func logicalInputHolderResultType(p *Package, holder *liveFileOrTeePlan) ast.Expr {
	for _, f := range p.Files {
		parents := parentNodes(f)
		for n := ast.Node(holder.fileResult); n != nil; n = parents[n] {
			d, ok := n.(*ast.FuncDecl)
			if ok && d.Type.Results != nil && len(d.Type.Results.List) == 1 {
				return d.Type.Results.List[0].Type
			}
		}
	}
	return nil
}

// Append only to the already proved holder module, never the default File or
// stdio runtime. Called after the original Tee branch (which returns its real
// bytes) and before any copy/relative-offset computation on the real file.
// The caller must retain the returned binding through the entire original
// method body and preserve its other argument, copy, error and alias roles.
const liveInputCursorRestoreRuntime = `
pub(crate) struct InputCursorRestore {
    file: LiveInputFile,
    saved: Option<i64>,
}

impl Drop for InputCursorRestore {
    fn drop(&mut self) {
        if let Some(saved) = self.saved {
            let _ = self.file.seek(saved, 0);
        }
    }
}

impl InputHolder {
    pub(crate) fn rewind_original_file_for_contents(&self) -> InputCursorRestore {
        let file = self.file().expect("checked file holder branch");
        let saved = file.seek(0, 1).ok();
        // Own the original same-file restore obligation before rewinding.
        // Query failure does not register a restore, but Go still rewinds.
        let restore = InputCursorRestore { file, saved };
        let _ = restore.file.seek(0, 0);
        restore
    }
}
`
