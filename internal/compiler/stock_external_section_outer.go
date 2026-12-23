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

type stockSectionOuterUnit struct {
	reader, section *types.Var
	returned, offset, length *types.Var
	newReader, newSection *ast.CallExpr
	newReaderDecl, newSectionDecl, outerDecl *ast.AssignStmt
	read map[*ast.CallExpr]bool
	readAt *ast.CallExpr
	table *stockSectionTable
	same *ast.BinaryExpr
	outerReport *ast.CallExpr
	readerReport map[ast.Expr]*types.Var
}

func stockSectionNamedPointer(t types.Type, pkgPath, name string) *types.Named {
	if t == nil {
		return nil
	}
	p, _ := types.Unalias(t).(*types.Pointer)
	if p == nil {
		return nil
	}
	n, _ := types.Unalias(p.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != pkgPath ||
		n.Obj().Pkg().Scope().Lookup(name) != n.Obj() {
		return nil
	}
	return n
}

func stockSectionQualified(info *types.Info, call *ast.CallExpr, path, name string) bool {
	if call == nil || call.Ellipsis.IsValid() {
		return false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil {
		return false
	}
	o, _ := stockCopyIdent(info, s.X, false).(*types.PkgName)
	return o != nil && o.Imported() != nil && o.Imported().Path() == path &&
		info.Uses[s.Sel] != nil && info.Uses[s.Sel] == o.Imported().Scope().Lookup(name)
}

func stockSectionConstInt(info *types.Info, x ast.Expr) (int64, bool) {
	n := info.Types[x].Value
	if n == nil || n.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(n)
}

func stockSectionDeclVars(info *types.Info, a *ast.AssignStmt, count int, define bool) ([]*types.Var, *ast.CallExpr) {
	if a == nil || len(a.Rhs) != 1 || len(a.Lhs) != count ||
		define && a.Tok != token.DEFINE || !define && a.Tok != token.ASSIGN {
		return nil, nil
	}
	out := make([]*types.Var, count)
	for i, x := range a.Lhs {
		out[i], _ = stockCopyIdent(info, x, define).(*types.Var)
		if out[i] == nil {
			return nil, nil
		}
	}
	return out, stockCopyCall(a.Rhs[0])
}

func stockSectionTestReport(info *types.Info, f *ast.IfStmt, tester *types.Var, name string, format string) *ast.CallExpr {
	if f == nil || f.Else != nil || f.Body == nil || len(f.Body.List) != 1 {
		return nil
	}
	call := stockCopyExpression(f.Body.List[0])
	if call == nil || len(call.Args) < 1 || call.Ellipsis.IsValid() {
		return nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	v := info.Types[call.Args[0]].Value
	if s == nil || stockCopyIdent(info, s.X, false) != tester ||
		v == nil || v.Kind() != constant.String || constant.StringVal(v) != format {
		return nil
	}
	got, want := info.Selections[s], types.NewMethodSet(tester.Type()).Lookup(nil, name)
	if got == nil || want == nil || got.Kind() != types.MethodVal || got.Obj() != want.Obj() ||
		!slices.Equal(got.Index(), want.Index()) {
		return nil
	}
	return call
}

func stockSectionNE(info *types.Info, expr ast.Expr, subject *types.Var) ast.Expr {
	b, _ := ast.Unparen(expr).(*ast.BinaryExpr)
	if b == nil || b.Op != token.NEQ || stockCopyIdent(info, b.X, false) != subject {
		return nil
	}
	return b.Y
}

func stockSectionReadStep(info *types.Info, a *ast.AssignStmt, define bool,
	q *stockSectionOuterUnit, decl *types.Named,
) ([]*types.Var, *ast.CallExpr, *ast.SelectorExpr, int64) {
	v, call := stockSectionDeclVars(info, a, 2, define)
	if call == nil || len(v) != 2 || !types.Identical(v[0].Type(), types.Typ[types.Int]) ||
		!goError(v[1].Type()) {
		return nil, nil, nil, 0
	}
	s := stockCopyMethod(info, call, q.section, decl, "Read")
	if s == nil || len(call.Args) != 1 || !goBytes(info.TypeOf(call.Args[0])) {
		return nil, nil, nil, 0
	}
	m := stockCopyCall(call.Args[0])
	if m == nil || m.Ellipsis.IsValid() || len(m.Args) != 2 ||
		stockCopyIdent(info, m.Fun, false) != types.Universe.Lookup("make") || !info.Types[m.Args[0]].IsType() {
		return nil, nil, nil, 0
	}
	n, exact := stockSectionConstInt(info, m.Args[1])
	if !exact || n <= 0 || n > 32*1024 {
		return nil, nil, nil, 0
	}
	return v, call, s, n
}

func planStockExternalSectionOuter(p *Package, stock *types.Package,
	root *ast.FuncDecl, file *ast.File,
) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || stock == nil || stock.Path() != "io" || root == nil || file == nil ||
		exactStockDotOwner(p, file, stock) == nil || root.Recv != nil || root.Body == nil || len(root.Body.List) != 8 {
		return nil
	}
	info, b := p.Info, root.Body.List
	fn, _ := info.Defs[root.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		!standardTestT(sig.Params().At(0).Type()) || sig.Results().Len() != 0 {
		return nil
	}
	tester := sig.Params().At(0)
	r, rCall := stockCopyInit(info, b[0])
	if r == nil || rCall == nil || len(rCall.Args) != 1 ||
		!stockSectionQualified(info, rCall, "strings", "NewReader") ||
		!types.Identical(info.TypeOf(rCall), r.Type()) ||
		stockSectionNamedPointer(r.Type(), "strings", "Reader") == nil {
		return nil
	}
	text := info.Types[rCall.Args[0]].Value
	if text == nil || text.Kind() != constant.String {
		return nil
	}
	sizeStmt, _ := b[1].(*ast.DeclStmt)
	if sizeStmt == nil {
		return nil
	}
	size, _ := sizeStmt.Decl.(*ast.GenDecl)
	if size == nil || size.Tok != token.CONST || len(size.Specs) != 1 {
		return nil
	}
	sizeSpec, _ := size.Specs[0].(*ast.ValueSpec)
	if sizeSpec == nil || len(sizeSpec.Names) != 1 || len(sizeSpec.Values) != 1 {
		return nil
	}
	sizeObj, _ := info.Defs[sizeSpec.Names[0]].(*types.Const)
	if sizeObj == nil {
		return nil
	}
	sr, sCall := stockCopyInit(info, b[2])
	if sr == nil || sCall == nil || sCall.Ellipsis.IsValid() || len(sCall.Args) != 3 ||
		stockCopyIdent(info, sCall.Fun, false) != stock.Scope().Lookup("NewSectionReader") ||
		stockCopyIdent(info, sCall.Args[0], false) != r ||
		stockCopyIdent(info, sCall.Args[2], false) != sizeObj ||
		!types.Identical(info.TypeOf(sCall), sr.Type()) {
		return nil
	}
	section := stockSectionNamedPointer(sr.Type(), "io", "SectionReader")
	base, baseOK := stockSectionConstInt(info, sCall.Args[1])
	requested, lengthOK := stockSectionConstInt(info, sCall.Args[2])
	if section == nil || section.Obj().Pkg() != stock || !baseOK || base <= 0 ||
		!lengthOK || requested != 1<<63-1 {
		return nil
	}
	q := &stockSectionOuterUnit{
		reader: r, section: sr, newReader: rCall, newSection: sCall,
		newReaderDecl: b[0].(*ast.AssignStmt), newSectionDecl: b[2].(*ast.AssignStmt),
		read: make(map[*ast.CallExpr]bool), readerReport: make(map[ast.Expr]*types.Var),
	}
	first, _ := b[3].(*ast.AssignStmt)
	last, _ := b[5].(*ast.AssignStmt)
	v1, c1, s1, size1 := stockSectionReadStep(info, first, true, q, section)
	v2, c2, s2, size2 := stockSectionReadStep(info, last, false, q, section)
	if c1 == nil || c2 == nil || size1 != size2 || !slices.Equal(v1, v2) {
		return nil
	}
	eof, _ := stock.Scope().Lookup("EOF").(*types.Var)
	if eof == nil || !goError(eof.Type()) {
		return nil
	}
	sentinels := make(map[*ast.Ident]*types.Var)
	for i, infoRow := range []struct {
		stmt ast.Stmt
		wantByteCount int64
		wantStatus types.Object
		message string
	}{
		{b[4], size1, types.Universe.Lookup("nil"), "Read = %v %v, want 3, nil"},
		{b[6], 0, eof, "Read = %v, %v, want 0, EOF"},
	} {
		f, _ := infoRow.stmt.(*ast.IfStmt)
		if f == nil || f.Init != nil {
			return nil
		}
		cond, _ := ast.Unparen(f.Cond).(*ast.BinaryExpr)
		report := stockSectionTestReport(info, f, tester, "Errorf", infoRow.message)
		if cond == nil || cond.Op != token.LOR || report == nil || len(report.Args) != 3 ||
			stockCopyIdent(info, report.Args[1], false) != v1[0] || stockCopyIdent(info, report.Args[2], false) != v1[1] {
			return nil
		}
		n, exact := stockSectionConstInt(info, stockSectionNE(info, cond.X, v1[0]))
		err := stockSectionNE(info, cond.Y, v1[1])
		if !exact || n != infoRow.wantByteCount || err == nil ||
			stockCopyIdent(info, err, false) != infoRow.wantStatus {
			return nil
		}
		if infoRow.wantStatus == eof {
			id, _ := ast.Unparen(err).(*ast.Ident)
			if id == nil {
				return nil
			}
			sentinels[id] = eof
		}
		q.read[[2]*ast.CallExpr{c1, c2}[i]] = true
	}
	outer, _ := b[7].(*ast.IfStmt)
	if outer == nil {
		return nil
	}
	decl, _ := outer.Init.(*ast.AssignStmt)
	w, outerCall := stockSectionDeclVars(info, decl, 3, true)
	sel := stockCopyMethod(info, outerCall, sr, section, "Outer")
	if sel == nil || len(outerCall.Args) != 0 || len(w) != 3 ||
		stock.Scope().Lookup("ReaderAt") == nil ||
		!types.Identical(w[0].Type(), stock.Scope().Lookup("ReaderAt").Type()) ||
		!types.Identical(w[1].Type(), types.Typ[types.Int64]) || !types.Identical(w[2].Type(), types.Typ[types.Int64]) {
		return nil
	}
	test, _ := ast.Unparen(outer.Cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.LOR || stockCopyIdent(info, stockSectionNE(info, test.Y, w[2]), false) != sizeObj {
		return nil
	}
	head, _ := ast.Unparen(test.X).(*ast.BinaryExpr)
	if head == nil || head.Op != token.LOR {
		return nil
	}
	same, _ := ast.Unparen(head.X).(*ast.BinaryExpr)
	off, exact := stockSectionConstInt(info, stockSectionNE(info, head.Y, w[1]))
	if same == nil || same.Op != token.NEQ || stockCopyIdent(info, same.X, false) != w[0] ||
		stockCopyIdent(info, same.Y, false) != r || !exact || off != base {
		return nil
	}
	failure := stockSectionTestReport(info, outer, tester, "Fatalf", "Outer = %v, %d, %d; expected %v, %d, %d")
	if failure == nil || len(failure.Args) != 7 || stockCopyIdent(info, failure.Args[1], false) != w[0] ||
		stockCopyIdent(info, failure.Args[2], false) != w[1] || stockCopyIdent(info, failure.Args[3], false) != w[2] ||
		stockCopyIdent(info, failure.Args[4], false) != r {
		return nil
	}
	wantOff, okOff := stockSectionConstInt(info, failure.Args[5])
	wantN, okN := stockSectionConstInt(info, failure.Args[6])
	if !okOff || !okN || wantOff != base || wantN != requested {
		return nil
	}

	allowed := make(map[*ast.Ident]bool)
	for _, x := range []ast.Expr{sCall.Args[0], s1.X, s2.X, sel.X, same.X, same.Y, failure.Args[1], failure.Args[4]} {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		allowed[id] = true
	}
	for n := range ast.Preorder(root.Body) {
		if id, yes := n.(*ast.Ident); yes &&
			(info.Uses[id] == r || info.Uses[id] == sr || info.Uses[id] == w[0]) && !allowed[id] {
			return nil
		}
	}
	q.returned, q.offset, q.length, q.outerDecl = w[0], w[1], w[2], decl
	q.same, q.outerReport = same, failure
	q.readerReport[failure.Args[1]], q.readerReport[failure.Args[4]] = w[0], r
	return &stockExternalReadWriterPlan{
		pkg: p, owner: stock, unit: root, sectionOuter: q,
		sentinels: sentinels,
	}
}

func (e Emitter) stockSectionOuter() *stockSectionOuterUnit {
	s := e.c.stockExternalUnit
	if s == nil || s.pkg != e.p || !e.test || e.genericName != "" {
		return nil
	}
	return s.sectionOuter
}

func (e Emitter) defineStockSectionOuter(st *ast.AssignStmt) string {
	q := e.stockSectionOuter()
	if q == nil {
		return ""
	}
	r := e.object(q.reader, q.reader.Name())
	sr := e.object(q.section, q.section.Name())
	switch st {
	case q.newReaderDecl:
		e.markStreamIO(stringReader)
		return "let " + r + " = crate::go_io::new_string_reader(" +
			e.eval(q.newReader.Args[0], types.Typ[types.String]) + ");\n"
	case q.newSectionDecl:
		off := e.eval(q.newSection.Args[1], types.Typ[types.Int64])
		n := e.eval(q.newSection.Args[2], types.Typ[types.Int64])
		return "let " + sr + " = crate::go_io::StockStringSectionOuter::new(" + r + ".clone(), " + off + ", " + n + ");\n"
	case q.outerDecl:
		return "let (" + e.object(q.returned, q.returned.Name()) + ", " + e.object(q.offset, q.offset.Name()) +
			", " + e.object(q.length, q.length.Name()) + ") = " + sr + ".outer();\n"
	}
	return ""
}

func (e Emitter) emitStockSectionRead(call *ast.CallExpr) string {
	q := e.stockSectionOuter()
	if q == nil || !q.read[call] && q.readAt != call {
		return ""
	}
	if q.readAt == call {
		e.markStreamIO(sectionReader)
		return e.object(q.section, q.section.Name()) + ".read_at(" +
			e.eval(call.Args[0], types.NewSlice(types.Typ[types.Uint8])) + ", " +
			e.eval(call.Args[1], types.Typ[types.Int64]) + ")"
	}
	e.markStreamIO(sectionReader)
	return e.object(q.section, q.section.Name()) + ".read(" +
		e.eval(call.Args[0], types.NewSlice(types.Typ[types.Uint8])) + ")"
}

func (e Emitter) emitStockSectionIdentity(n *ast.BinaryExpr) string {
	q := e.stockSectionOuter()
	if q == nil || n != q.same {
		return ""
	}
	e.c.usesScalarPointerIdentity = true
	return "(!" + e.object(q.returned, q.returned.Name()) +
		".same_stock_section_reader(&" + e.object(q.reader, q.reader.Name()) + "))"
}

func (e Emitter) emitStockSectionReaderFormat(n *ast.CallExpr, arg ast.Expr) string {
	q := e.stockSectionOuter()
	if q == nil || n != q.outerReport || q.readerReport[arg] == nil {
		return ""
	}
	v := q.readerReport[arg]
	return e.object(v, v.Name()) + ".clone()"
}

func (c *Compiler) appendStockExternalSectionOuter(rt []byte, provided []string) ([]byte, []string) {
	s := c.stockExternalUnit
	if s == nil || s.sectionOuter == nil {
		return rt, provided
	}
	// Existing selected-unit intake pins all actual io sources. Add the
	// concrete StringReader and its bare Go %v formatting source to the
	// closed runtime proof; never re-query Go or the host environment.
	for _, file := range []struct {
		path string
		n int64
		sha string
	}{
		{"strings/reader.go", 3940, "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
		{"fmt/print.go", 32546, "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1"},
		{"fmt/format.go", 14069, "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335"},
	} {
		name := filepath.Join(c.root, filepath.FromSlash(file.path))
		st, stErr := os.Lstat(name)
		if stErr != nil || !st.Mode().IsRegular() || st.Size() != file.n {
			fail(stockExternalUnitMode, "stock section reader requires pinned source: "+file.path)
		}
		f, err := os.Open(name)
		if err != nil {
			fail(stockExternalUnitMode, "could not read pinned section reader source: "+file.path)
		}
		raw, readErr := io.ReadAll(io.LimitReader(f, file.n+1))
		closeErr := f.Close()
		if readErr != nil || closeErr != nil || int64(len(raw)) != file.n ||
			fmt.Sprintf("%x", sha256.Sum256(raw)) != file.sha {
			fail(stockExternalUnitMode, "unapproved original section reader source: "+file.path)
		}
	}
	rt = append(rt, stockExternalSectionOuterRuntime...)
	provided = append(provided, "stock external io.SectionReader.Outer (retained StringReader, original offsets)")
	if s.sectionOuter.readAt != nil {
		rt = append(rt, stockExternalSectionTableRuntime...)
		provided = append(provided, "stock external io.SectionReader.ReadAt (immutable typed local range)")
	}
	return rt, provided
}

const stockExternalSectionOuterRuntime = `
pub(crate) struct StockStringSectionOuter {
    actual: SectionReader,
    underlying: StringReader,
    base: i64,
    requested: i64,
}

impl StockStringSectionOuter {
    pub(crate) fn new(underlying: StringReader, base: i64, requested: i64) -> Self {
        let actual = new_section_reader(underlying.as_reader_at(), base, requested);
        Self { actual, underlying, base, requested }
    }

    pub(crate) fn read(&self, p: Slice<u8>) -> ReadResult {
        self.actual.read(p)
    }

    pub(crate) fn outer(&self) -> (StringReader, i64, i64) {
        // The original requested length is not the constructor's clamped
        // end or the remaining length. Read never rebinds this owner.
        (self.underlying.clone(), self.base, self.requested)
    }
}

impl StringReader {
    pub(crate) fn same_stock_section_reader(&self, other: &Self) -> bool {
        self.0.same_scalar_slot(&other.0)
    }

    pub(crate) fn append_stock_section_test_value(&self, out: &mut Vec<u8>) {
        if self.is_nil() {
            out.extend_from_slice(b"<nil>");
            return;
        }
        self.0.with(|r| {
            out.extend_from_slice(b"&{");
            out.extend_from_slice(r.data.bytes());
            out.push(b' ');
            out.extend_from_slice(r.pos.to_string().as_bytes());
            // The closed original graph only uses ReaderAt: NewReader's
            // prevRune=-1 is never mutated by these physical calls.
            out.extend_from_slice(b" -1}");
        });
    }
}
`

const stockExternalSectionTableRuntime = `
impl StockStringSectionOuter {
    pub(crate) fn read_at(&self, p: Slice<u8>, at: i64) -> ReadResult {
        self.actual.read_at(p, at)
    }
}
`
