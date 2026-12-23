package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type liveInputBoundedCopies struct {
	cursor       *liveInputCursorPlan
	buffer       *types.Var
	prime        *ast.CallExpr
	chunkLimit   *ast.CallExpr
	chunkCopy    *ast.CallExpr
	reset        *ast.CallExpr
	limitChoice  *ast.IfStmt
	contentLimit *ast.CallExpr
	unlimited    *ast.SelectorExpr
	fullCopy     *ast.CallExpr
	reader       *types.Var
}

func inputCursorTypedDecl(s ast.Stmt, kind token.Token) ast.Spec {
	d, _ := s.(*ast.DeclStmt)
	if d == nil {
		return nil
	}
	g, _ := d.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != kind || len(g.Specs) != 1 {
		return nil
	}
	return g.Specs[0]
}

func inputBufferMethod(info *types.Info, call *ast.CallExpr, v *types.Var, name string, args int) bool {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != args || v == nil ||
		!liveFileStockNamed(v.Type(), "bytes", "Buffer") {
		return false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || logicalID(info, s.X, false) != v {
		return false
	}
	have := info.Selections[s]
	want := types.NewMethodSet(types.NewPointer(v.Type())).Lookup(nil, name)
	return have != nil && want != nil && have.Kind() == types.MethodVal && len(have.Index()) == 1 &&
		have.Obj() == want.Obj() && types.Identical(have.Recv(), v.Type())
}

func inputCursorLimit(p *Package, cursor *liveInputCursorPlan, call *ast.CallExpr, size int64) bool {
	if logicalStockFunc(p.Info, call, "io", "LimitReader") == nil || len(call.Args) != 2 {
		return false
	}
	src, _ := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	v := p.Info.Types[call.Args[1]].Value
	if src == nil || !cursor.fileUses[src] || v == nil || v.Kind() != constant.Int {
		return false
	}
	n, ok := constant.Int64Val(v)
	return ok && n == size
}

func inputCursorPositiveThreshold(info *types.Info, x ast.Expr, offset *types.Var, width *types.Const) bool {
	b, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if b == nil || b.Op != token.GTR || logicalID(info, b.Y, false) != width {
		return false
	}
	d, _ := ast.Unparen(b.X).(*ast.StarExpr)
	return d != nil && logicalID(info, d.X, false) == offset
}

func inputCursorPointerUpdate(info *types.Info, stmt ast.Stmt, target *types.Var, op token.Token) ast.Expr {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != op || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	d, _ := ast.Unparen(a.Lhs[0]).(*ast.StarExpr)
	if d == nil || logicalID(info, d.X, false) != target {
		return nil
	}
	return a.Rhs[0]
}

func inputCursorZero(info *types.Info, e ast.Expr) bool {
	v := info.Types[e].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
}

func inputCursorChunkStop(info *types.Info, stmt ast.Stmt, status, count *types.Var) bool {
	i, _ := stmt.(*ast.IfStmt)
	if i == nil || i.Init != nil || i.Else != nil || len(i.Body.List) != 1 {
		return false
	}
	b, _ := ast.Unparen(i.Cond).(*ast.BinaryExpr)
	breakAt, _ := i.Body.List[0].(*ast.BranchStmt)
	if b == nil || b.Op != token.LOR || breakAt == nil || breakAt.Tok != token.BREAK || breakAt.Label != nil ||
		!inputCursorNilCompare(info, b.X, status, false) {
		return false
	}
	zero, _ := ast.Unparen(b.Y).(*ast.BinaryExpr)
	return zero != nil && zero.Op == token.EQL && logicalID(info, zero.X, false) == count && inputCursorZero(info, zero.Y)
}

func inputCursorLocalAssign(info *types.Info, s ast.Stmt, left *types.Var) ast.Expr {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		logicalID(info, a.Lhs[0], false) != left {
		return nil
	}
	return a.Rhs[0]
}

// Proof of the original two bounded file views and exact direct File
// alternative over the same Buffer. The entire original method must still
// preserve its caller's status, offset and line interactions.
func proveLiveInputBoundedCopies(p *Package, cursor *liveInputCursorPlan) *liveInputBoundedCopies {
	if p == nil || p.Info == nil || cursor == nil || cursor.body == nil || cursor.method == nil ||
		len(cursor.body.List) != 10 {
		return nil
	}
	info, b := p.Info, cursor.body.List
	sig, _ := cursor.method.Type().(*types.Signature)
	if sig == nil || sig.Params().Len() != 2 {
		return nil
	}
	offset := sig.Params().At(0)
	sizeDecl, _ := inputCursorTypedDecl(b[3], token.CONST).(*ast.ValueSpec)
	bufDecl, _ := inputCursorTypedDecl(b[4], token.VAR).(*ast.ValueSpec)
	if sizeDecl == nil || len(sizeDecl.Names) != 1 || bufDecl == nil ||
		len(bufDecl.Names) != 1 || len(bufDecl.Values) != 0 {
		return nil
	}
	width, _ := info.Defs[sizeDecl.Names[0]].(*types.Const)
	buf, _ := info.Defs[bufDecl.Names[0]].(*types.Var)
	if width == nil || width.Val().Kind() != constant.Int || buf == nil || !liveFileStockNamed(buf.Type(), "bytes", "Buffer") {
		return nil
	}
	size, ok := constant.Int64Val(width.Val())
	if !ok || size != 16*1024 {
		return nil
	}
	arm, _ := b[5].(*ast.IfStmt)
	if arm == nil || arm.Init != nil || arm.Else != nil || len(arm.Body.List) != 2 {
		return nil
	}
	cond, _ := ast.Unparen(arm.Cond).(*ast.BinaryExpr)
	if cond == nil || cond.Op != token.LAND || !inputCursorNilCompare(info, cond.X, offset, false) ||
		!inputCursorPositiveThreshold(info, cond.Y, offset, width) {
		return nil
	}
	prime := inputCursorStmtCall(arm.Body.List[0])
	loop, _ := arm.Body.List[1].(*ast.ForStmt)
	if !inputBufferMethod(info, prime, buf, "Grow", 1) || logicalID(info, prime.Args[0], false) != width ||
		loop == nil || loop.Init != nil || loop.Post != nil || len(loop.Body.List) != 5 ||
		!inputCursorPositiveThreshold(info, loop.Cond, offset, width) {
		return nil
	}
	a, _ := loop.Body.List[0].(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return nil
	}
	copyOne := logicalCall(a.Rhs[0])
	if logicalStockFunc(info, copyOne, "io", "Copy") == nil || len(copyOne.Args) != 2 ||
		!liveFileAddressOf(info, copyOne.Args[0], buf) {
		return nil
	}
	chunk := logicalCall(copyOne.Args[1])
	reset := inputCursorStmtCall(loop.Body.List[3])
	if !inputCursorLimit(p, cursor, chunk, size) || !inputBufferMethod(info, reset, buf, "Reset", 0) {
		return nil
	}
	count, _ := logicalID(info, a.Lhs[0], true).(*types.Var)
	status, _ := logicalID(info, a.Lhs[1], true).(*types.Var)
	sub := logicalCall(inputCursorPointerUpdate(info, loop.Body.List[1], offset, token.SUB_ASSIGN))
	lines := logicalCall(inputCursorPointerUpdate(info, loop.Body.List[2], sig.Params().At(1), token.ADD_ASSIGN))
	if count == nil || status == nil || sub == nil || len(sub.Args) != 1 || !info.Types[sub.Fun].IsType() ||
		!types.Identical(info.TypeOf(sub), types.Typ[types.Int64]) || logicalID(info, sub.Args[0], false) != count ||
		logicalStockFunc(info, lines, "bytes", "Count") == nil || len(lines.Args) != 2 ||
		!inputBufferMethod(info, logicalCall(lines.Args[0]), buf, "Bytes", 0) ||
		!inputCursorChunkStop(info, loop.Body.List[4], status, count) {
		return nil
	}
	newline, _ := ast.Unparen(lines.Args[1]).(*ast.CompositeLit)
	if newline == nil || len(newline.Elts) != 1 || !goBytes(info.TypeOf(newline)) {
		return nil
	}
	byteValue := info.Types[newline.Elts[0]].Value
	if byteValue == nil || byteValue.Kind() != constant.Int {
		return nil
	}
	nl, ok := constant.Int64Val(byteValue)
	if !ok || nl != 10 {
		return nil
	}
	// The chosen output Reader remains the real direct File or one new
	// LimitedReader. A tagged runtime site must retain that decision.
	readerDecl, _ := inputCursorTypedDecl(b[6], token.VAR).(*ast.ValueSpec)
	branch, _ := b[7].(*ast.IfStmt)
	if readerDecl == nil || len(readerDecl.Names) != 1 || len(readerDecl.Values) != 0 ||
		branch == nil || branch.Init != nil || len(branch.Body.List) != 1 ||
		!inputCursorNilCompare(info, branch.Cond, offset, true) {
		return nil
	}
	reader, _ := info.Defs[readerDecl.Names[0]].(*types.Var)
	alt, _ := branch.Else.(*ast.BlockStmt)
	if reader == nil || logicalNominal(reader.Type(), "io", "Reader") == nil || alt == nil || len(alt.List) != 1 {
		return nil
	}
	unlimited, _ := ast.Unparen(inputCursorLocalAssign(info, branch.Body.List[0], reader)).(*ast.SelectorExpr)
	limited := logicalCall(inputCursorLocalAssign(info, alt.List[0], reader))
	copyOut := inputCursorStmtCall(b[8])
	if unlimited == nil || !cursor.fileUses[unlimited] || !inputCursorLimit(p, cursor, limited, size*2) ||
		logicalStockFunc(info, copyOut, "io", "Copy") == nil || len(copyOut.Args) != 2 ||
		!liveFileAddressOf(info, copyOut.Args[0], buf) || logicalID(info, copyOut.Args[1], false) != reader {
		return nil
	}
	last, _ := b[9].(*ast.ReturnStmt)
	if last == nil || len(last.Results) != 1 || !inputBufferMethod(info, logicalCall(last.Results[0]), buf, "String", 0) {
		return nil
	}
	return &liveInputBoundedCopies{cursor: cursor, buffer: buf, prime: prime, chunkLimit: chunk,
		chunkCopy: copyOne, reset: reset, limitChoice: branch, contentLimit: limited, unlimited: unlimited, fullCopy: copyOut, reader: reader}
}

// Append only in the completed native File cursor/heap ABI as a private
// go_io tail, after authentic stock Linux File.WriteTo and Buffer.ReadFrom
// have been pinned. Keep the exact caller's branch and status live; this
// is not a generic ReaderFrom adapter.
const liveInputBoundedCopyRuntime = `
impl BytesBuffer {
    pub(crate) fn read_bounded_live_file(
        &self, file: &crate::go_live_input_file::LiveInputFile, limit: i64
    ) -> (i64, GError) {
        debug_assert!(limit == 16 * 1024 || limit == 32 * 1024);
        self.read_live_file_window(file, Some(limit))
    }

    pub(crate) fn read_unbounded_live_file(
        &self, file: &crate::go_live_input_file::LiveInputFile
    ) -> (i64, GError) {
        // The exact Linux File and Buffer do not use sendfile here.
        // File.WriteTo hides itself and io.Copy reaches Buffer.ReadFrom.
        self.read_live_file_window(file, None)
    }

    fn read_live_file_window(
        &self, file: &crate::go_live_input_file::LiveInputFile, mut remaining: Option<i64>
    ) -> (i64, GError) {
        let reader = Reader::from_live_input(file.clone());
        let mut total = 0i64;
        loop {
            // Buffer.ReadFrom uses grow, not the initial reslice in Write.
            // For a fully consumed buffer grow resets before reslicing.
            let (start, spare) = self.0.with_mut(|b| {
                if b.off != 0 && b.off == b.data.len() as usize {
                    b.reset();
                }
                let start = b.reserve_write(512);
                let cap = b.data.cap() as usize;
                b.data = b.data.view(None, Some(start), None);
                let spare = b.data.view(Some(start), Some(cap), None);
                (start, spare)
            });
            // The final grow above is observable even when this precise
            // LimitedReader returns EOF without another File.Read call.
            if remaining == Some(0) {
                return (total, None);
            }
            let request = remaining.map_or(spare.len(), |left| spare.len().min(left));
            let window = spare.view(None, Some(request as usize), None);
            // No buffer-state borrow is held across the live Reader.
            let (n, status) = reader.read(window);
            debug_assert!(n >= 0 && n <= request);
            self.0.with_mut(|b| {
                b.data = b.data.view(None, Some(start + n as usize), None);
            });
            if let Some(left) = &mut remaining {
                *left -= n;
            }
            total += n;
            if is_eof(&status) {
                return (total, None);
            }
            if status.is_some() {
                return (total, status);
            }
        }
    }
}
`
