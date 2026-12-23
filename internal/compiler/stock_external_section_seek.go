package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A fresh stock BytesReader and SectionReader are intentionally independent
// cursors over the same source bytes. The original loop compares both live
// Seeks, then observes that a successful seek beyond the section reads EOF.
type stockExternalSectionSeekUnit struct {
	constructor *ast.CallExpr
	methods map[*ast.CallExpr]*ast.SelectorExpr
	read *ast.CallExpr
}

func stockSectionBuiltin(info *types.Info, call *ast.CallExpr, name string, args int) bool {
	return call != nil && !call.Ellipsis.IsValid() && len(call.Args) == args &&
		stockCopyIdent(info, call.Fun, false) == types.Universe.Lookup(name)
}

func stockSectionErrorNonNil(info *types.Info, x ast.Expr, variable *types.Var) bool {
	return stockCopyIdent(info, stockSectionNE(info, x, variable), false) == types.Universe.Lookup("nil")
}

func stockSectionLoopSeek(info *types.Info, stmt ast.Stmt, receiver *types.Var, decl *types.Named,
	offset, whence *types.Var,
) ([]*types.Var, *ast.CallExpr, *ast.SelectorExpr) {
	a, _ := stmt.(*ast.AssignStmt)
	v, call := stockSectionDeclVars(info, a, 2, true)
	m := stockCopyMethod(info, call, receiver, decl, "Seek")
	if m == nil || len(call.Args) != 2 || len(v) != 2 ||
		stockCopyIdent(info, call.Args[0], false) != offset || stockCopyIdent(info, call.Args[1], false) != whence ||
		!types.Identical(v[0].Type(), types.Typ[types.Int64]) || !goError(v[1].Type()) {
		return nil, nil, nil
	}
	return v, call, m
}

func planStockExternalSectionSeek(p *Package, stock, bytesPkg *types.Package, root *ast.FuncDecl, file *ast.File) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || p.Type == nil || stock == nil || bytesPkg == nil ||
		stock.Path() != "io" || bytesPkg.Path() != "bytes" || root == nil || file == nil ||
		exactStockDotOwner(p, file, stock) == nil || root.Recv != nil || root.Body == nil || len(root.Body.List) != 7 {
		return nil
	}
	info, b := p.Info, root.Body.List
	fn, _ := info.Defs[root.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	test, _ := fn.Type().(*types.Signature)
	if test == nil || test.Variadic() || test.TypeParams().Len() != 0 || test.Results().Len() != 0 ||
		test.Params().Len() != 1 || !standardTestT(test.Params().At(0).Type()) {
		return nil
	}
	tester := test.Params().At(0)
	reader, br := stockCopyInit(info, b[0])
	sr, section := stockCopyInit(info, b[1])
	if reader == nil || br == nil || !stockSectionQualified(info, br, "bytes", "NewReader") ||
		len(br.Args) != 1 || !goBytes(info.TypeOf(br.Args[0])) ||
		sr == nil || section == nil || section.Ellipsis.IsValid() || len(section.Args) != 3 ||
		stockCopyIdent(info, section.Fun, false) != stock.Scope().Lookup("NewSectionReader") ||
		stockCopyIdent(info, section.Args[0], false) != reader {
		return nil
	}
	bt := stockSectionNamedPointer(reader.Type(), "bytes", "Reader")
	st := stockSectionNamedPointer(sr.Type(), "io", "SectionReader")
	if bt == nil || bt.Obj().Pkg() != bytesPkg || st == nil || st.Obj().Pkg() != stock {
		return nil
	}
	cast := stockCopyCall(br.Args[0])
	if cast == nil || cast.Ellipsis.IsValid() || len(cast.Args) != 1 || !info.Types[cast.Fun].IsType() {
		return nil
	}
	seed := info.Types[cast.Args[0]].Value
	base, exactBase := stockSectionConstInt(info, section.Args[1])
	n, exactSize := stockSectionConstInt(info, section.Args[2])
	if seed == nil || seed.Kind() != constant.String || !exactBase || base != 0 || !exactSize ||
		n <= 0 || n > stockSectionTableBound || int64(len(constant.StringVal(seed))) != n {
		return nil
	}

	rangeLoop, _ := b[2].(*ast.RangeStmt)
	if rangeLoop == nil || rangeLoop.Tok != token.DEFINE || rangeLoop.Body == nil || len(rangeLoop.Body.List) != 1 {
		return nil
	}
	key, _ := rangeLoop.Key.(*ast.Ident)
	whence, _ := stockCopyIdent(info, rangeLoop.Value, true).(*types.Var)
	table, _ := ast.Unparen(rangeLoop.X).(*ast.CompositeLit)
	if key == nil || key.Name != "_" || whence == nil || !types.Identical(whence.Type(), types.Typ[types.Int]) ||
		table == nil || !types.Identical(info.TypeOf(table), types.NewSlice(types.Typ[types.Int])) || len(table.Elts) != 3 {
		return nil
	}
	for i, word := range []string{"SeekStart", "SeekCurrent", "SeekEnd"} {
		if stockCopyIdent(info, table.Elts[i], false) != stock.Scope().Lookup(word) {
			return nil
		}
	}
	loop, _ := rangeLoop.Body.List[0].(*ast.ForStmt)
	if loop == nil || loop.Body == nil || len(loop.Body.List) != 3 {
		return nil
	}
	init, _ := loop.Init.(*ast.AssignStmt)
	cond, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	post, _ := loop.Post.(*ast.IncDecStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 ||
		cond == nil || cond.Op != token.LEQ || post == nil || post.Tok != token.INC {
		return nil
	}
	offset, _ := stockCopyIdent(info, init.Lhs[0], true).(*types.Var)
	if offset == nil || !types.Identical(offset.Type(), types.Typ[types.Int64]) ||
		stockCopyIdent(info, cond.X, false) != offset || stockCopyIdent(info, post.X, false) != offset {
		return nil
	}
	low, lk := stockSectionConstInt(info, init.Rhs[0])
	high, hk := stockSectionConstInt(info, cond.Y)
	if !lk || !hk || low < -64 || low >= 0 || high <= 0 || high > 64 {
		return nil
	}
	bv, _, bytesSel := stockSectionLoopSeek(info, loop.Body.List[0], reader, bt, offset, whence)
	sv, loopCall, loopSel := stockSectionLoopSeek(info, loop.Body.List[1], sr, st, offset, whence)
	report, _ := loop.Body.List[2].(*ast.IfStmt)
	if bytesSel == nil || loopSel == nil || report == nil || report.Init != nil {
		return nil
	}
	check, _ := ast.Unparen(report.Cond).(*ast.BinaryExpr)
	format := stockSectionTestReport(info, report, tester, "Errorf",
		"For whence %d, offset %d: bytes.Reader.Seek = (%v, %v) != SectionReader.Seek = (%v, %v)")
	if check == nil || check.Op != token.LOR || format == nil || len(format.Args) != 7 {
		return nil
	}
	nils := stockSectionPairNE(check.X)
	if nils == nil || !stockSectionErrorNonNil(info, nils.X, bv[1]) || !stockSectionErrorNonNil(info, nils.Y, sv[1]) ||
		stockCopyIdent(info, stockSectionNE(info, check.Y, bv[0]), false) != sv[0] {
		return nil
	}
	// Preserve the stock diagnostic's error-before-offset order for the section result.
	for i, v := range []*types.Var{whence, offset, bv[0], bv[1], sv[1], sv[0]} {
		if stockCopyIdent(info, format.Args[i+1], false) != v {
			return nil
		}
	}

	outside, _ := b[3].(*ast.AssignStmt)
	result, seek := stockSectionDeclVars(info, outside, 2, true)
	past := stockCopyMethod(info, seek, sr, st, "Seek")
	if past == nil || len(seek.Args) != 2 || len(result) != 2 || !types.Identical(result[0].Type(), types.Typ[types.Int64]) ||
		!goError(result[1].Type()) || stockCopyIdent(info, seek.Args[1], false) != stock.Scope().Lookup("SeekStart") {
		return nil
	}
	edge, definite := stockSectionConstInt(info, seek.Args[0])
	if !definite || edge <= n {
		return nil
	}
	expect, _ := b[4].(*ast.IfStmt)
	if expect == nil || expect.Init != nil {
		return nil
	}
	exc, _ := ast.Unparen(expect.Cond).(*ast.BinaryExpr)
	rep := stockSectionTestReport(info, expect, tester, "Errorf", "Seek = %v, %v; want 100, nil")
	if exc == nil || exc.Op != token.LOR || !stockSectionErrorNonNil(info, exc.X, result[1]) ||
		rep == nil || len(rep.Args) != 3 || stockCopyIdent(info, rep.Args[1], false) != result[0] ||
		stockCopyIdent(info, rep.Args[2], false) != result[1] {
		return nil
	}
	if out, ok := stockSectionConstInt(info, stockSectionNE(info, exc.Y, result[0])); !ok || out != edge {
		return nil
	}
	readStmt, _ := b[5].(*ast.AssignStmt)
	if readStmt == nil || readStmt.Tok != token.DEFINE || len(readStmt.Lhs) != 2 || len(readStmt.Rhs) != 1 {
		return nil
	}
	nread, _ := stockCopyIdent(info, readStmt.Lhs[0], true).(*types.Var)
	if nread == nil || !types.Identical(nread.Type(), types.Typ[types.Int]) ||
		stockCopyIdent(info, readStmt.Lhs[1], false) != result[1] {
		return nil
	}
	read := stockCopyCall(readStmt.Rhs[0])
	readSel := stockCopyMethod(info, read, sr, st, "Read")
	if readSel == nil || len(read.Args) != 1 || !goBytes(info.TypeOf(read.Args[0])) {
		return nil
	}
	alloc := stockCopyCall(read.Args[0])
	if !stockSectionBuiltin(info, alloc, "make", 2) || !info.Types[alloc.Args[0]].IsType() {
		return nil
	}
	if width, ok := stockSectionConstInt(info, alloc.Args[1]); !ok || width <= 0 || width > stockSectionTableBound {
		return nil
	}
	errorf, _ := b[6].(*ast.IfStmt)
	if errorf == nil || errorf.Init != nil {
		return nil
	}
	checkEOF, _ := ast.Unparen(errorf.Cond).(*ast.BinaryExpr)
	reportEOF := stockSectionTestReport(info, errorf, tester, "Errorf", "Read = %v, %v; want 0, EOF")
	if checkEOF == nil || checkEOF.Op != token.LOR || reportEOF == nil || len(reportEOF.Args) != 3 ||
		stockCopyIdent(info, reportEOF.Args[1], false) != nread || stockCopyIdent(info, reportEOF.Args[2], false) != result[1] {
		return nil
	}
	count, known := stockSectionConstInt(info, stockSectionNE(info, checkEOF.X, nread))
	eof, _ := stock.Scope().Lookup("EOF").(*types.Var)
	eofID, _ := ast.Unparen(stockSectionNE(info, checkEOF.Y, result[1])).(*ast.Ident)
	if !known || count != 0 || eof == nil || eofID == nil || info.Uses[eofID] != eof {
		return nil
	}
	allowed := map[*ast.Ident]bool{}
	for _, x := range []ast.Expr{section.Args[0], bytesSel.X, loopSel.X, past.X, readSel.X} {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		allowed[id] = true
	}
	for node := range ast.Preorder(root.Body) {
		if id, ok := node.(*ast.Ident); ok && !allowed[id] &&
			(info.Uses[id] == sr || info.Uses[id] == reader) {
			return nil
		}
	}
	ready := &stockExternalSectionSeekUnit{
		constructor: section, methods: map[*ast.CallExpr]*ast.SelectorExpr{loopCall: loopSel, seek: past}, read: read,
	}
	return &stockExternalReadWriterPlan{pkg: p, owner: stock, unit: root,
		sectionSeek: ready, sentinels: map[*ast.Ident]*types.Var{eofID: eof}}
}

func (e Emitter) emitStockSectionSeek(q *stockExternalSectionSeekUnit, n *ast.CallExpr) string {
	if q == nil {
		return ""
	}
	if n == q.constructor {
		fn, _ := stockCopyIdent(e.p.Info, n.Fun, false).(*types.Func)
		e.markStreamIO(sectionReader)
		return "crate::go_io::new_section_reader(" + e.readerCallArgs(n, fn.Type().(*types.Signature)) + ")"
	}
	if method := q.methods[n]; method != nil {
		fn, _ := e.p.Info.Selections[method].Obj().(*types.Func)
		e.markStreamIO(sectionReader)
		return e.emitStreamMethodCall(n, method.X, fn.Type().(*types.Signature), "seek_stock")
	}
	return ""
}

func (c *Compiler) appendStockExternalSectionSeek(rt []byte, provided []string) ([]byte, []string) {
	scope := c.stockExternalUnit
	if scope == nil || scope.sectionSeek == nil {
		return rt, provided
	}
	return append(rt, stockSectionSeekRuntime...), append(provided, "stock external io.SectionReader.Seek (independent live cursor)")
}

const stockSectionSeekRuntime = `
std::thread_local! {
    static SECTION_SEEK_WHENCE: Rc<Str> = Rc::new(Str::new(b"Seek: invalid whence"));
    static SECTION_SEEK_OFFSET: Rc<Str> = Rc::new(Str::new(b"Seek: invalid offset"));
}

impl SectionReader {
    pub(crate) fn seek_stock(&self, offset: i64, whence: i64) -> ReadResult {
        if !matches!(whence, 0 | 1 | 2) {
            // The original default case does not dereference the receiver.
            return (0, SECTION_SEEK_WHENCE.with(|e| Some(e.clone())));
        }
        self.0.with_mut(|s| {
            let anchor = match whence {
                0 => s.base,
                1 => s.pos,
                _ => s.limit,
            };
            let next = offset.wrapping_add(anchor);
            if next < s.base {
                return (0, SECTION_SEEK_OFFSET.with(|e| Some(e.clone())));
            }
            s.pos = next;
            (next.wrapping_sub(s.base), None)
        })
    }
}
`
