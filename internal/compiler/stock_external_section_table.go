package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// This lane owns one immutable, invocation-local table feeding a same-loop
// StringReader + SectionReader. The table, ReadAt, the tests of its result,
// and both original failure paths remain live. The typed row proof does not
// predict an expected status from the fixture or specialize the tested call.
const stockSectionTableBound = 32 * 1024

type stockSectionTable struct {
	input *types.Var
	inputBytes int64
	row *types.Struct
	status *types.Var
	sentinels map[*ast.Ident]*types.Var
	rows int
}

func (q *stockSectionTable) inputValue(info *types.Info, x ast.Expr) (int64, bool) {
	if q.input != nil && stockCopyIdent(info, x, false) == q.input {
		return q.inputBytes, true
	}
	s := info.Types[x].Value
	if s == nil || s.Kind() != constant.String {
		return 0, false
	}
	l := len(constant.StringVal(s))
	return int64(l), l <= stockSectionTableBound
}

// Prove the finite local window statically without rewriting its expression.
func (q *stockSectionTable) word(info *types.Info, x ast.Expr) (int64, bool) {
	if n, ok := stockSectionConstInt(info, x); ok {
		return n, n >= -stockSectionTableBound && n <= stockSectionTableBound
	}
	switch x := ast.Unparen(x).(type) {
	case *ast.CallExpr:
		if x.Ellipsis.IsValid() || len(x.Args) != 1 ||
			stockCopyIdent(info, x.Fun, false) != types.Universe.Lookup("len") ||
			!types.Identical(info.TypeOf(x.Args[0]), types.Typ[types.String]) {
			return 0, false
		}
		return q.inputValue(info, x.Args[0])
	case *ast.BinaryExpr:
		a, ak := q.word(info, x.X)
		b, bk := q.word(info, x.Y)
		if !ak || !bk {
			return 0, false
		}
		switch x.Op {
		case token.ADD:
			a += b
		case token.SUB:
			a -= b
		case token.QUO:
			if b == 0 {
				return 0, false
			}
			a /= b
		default:
			return 0, false
		}
		return a, a >= -stockSectionTableBound && a <= stockSectionTableBound
	}
	return 0, false
}

func (q *stockSectionTable) text(info *types.Info, x ast.Expr) bool {
	if _, ok := q.inputValue(info, x); ok {
		return true
	}
	slice, _ := ast.Unparen(x).(*ast.SliceExpr)
	if slice == nil || slice.Slice3 || slice.Max != nil || stockCopyIdent(info, slice.X, false) != q.input {
		return false
	}
	lo, hi := int64(0), q.inputBytes
	var ok bool
	if slice.Low != nil {
		if lo, ok = q.word(info, slice.Low); !ok {
			return false
		}
	}
	if slice.High != nil {
		if hi, ok = q.word(info, slice.High); !ok {
			return false
		}
	}
	return lo >= 0 && hi >= lo && hi <= q.inputBytes
}

func (q *stockSectionTable) addRow(info *types.Info, row *ast.CompositeLit) bool {
	if row == nil || !types.Identical(info.TypeOf(row), q.row) || len(row.Elts) != q.row.NumFields() {
		return false
	}
	visited := map[int]bool{}
	for ix, x := range row.Elts {
		if kv, ok := x.(*ast.KeyValueExpr); ok {
			field := stockCopyIdent(info, kv.Key, false)
			ix = -1
			for j := range q.row.NumFields() {
				if q.row.Field(j) == field {
					ix = j
					break
				}
			}
			x = kv.Value
		}
		if ix < 0 || visited[ix] {
			return false
		}
		visited[ix] = true
		switch ix {
		case 0, 5:
			if !q.text(info, x) {
				return false
			}
		case 1, 2, 3, 4:
			value, ok := q.word(info, x)
			if !ok || ix != 4 && value < 0 {
				return false
			}
		case 6:
			switch stockCopyIdent(info, x, false) {
			case q.status:
				id, ok := ast.Unparen(x).(*ast.Ident)
				if !ok {
					return false
				}
				q.sentinels[id] = q.status
			case types.Universe.Lookup("nil"):
			default:
				return false
			}
		}
	}
	q.rows++
	return true
}

// Field roles are tied to the exact anonymous record and current range
// variable, never to a field spelling or another record with like names.
func (q *stockSectionTable) field(info *types.Info, x ast.Expr, binding *types.Var, index int) bool {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil || stockCopyIdent(info, sel.X, false) != binding {
		return false
	}
	s := info.Selections[sel]
	return s != nil && s.Kind() == types.FieldVal && !s.Indirect() && len(s.Index()) == 1 &&
		s.Index()[0] == index && s.Obj() == q.row.Field(index)
}

func stockSectionExactCast(info *types.Info, x ast.Expr, to *types.Basic) ast.Expr {
	c := stockCopyCall(x)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 || !info.Types[c.Fun].IsType() ||
		!types.Identical(info.TypeOf(c), to) {
		return nil
	}
	return c.Args[0]
}

func stockSectionPairNE(x ast.Expr) *ast.BinaryExpr {
	n, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if n == nil || n.Op != token.NEQ {
		return nil
	}
	return n
}

func stockSectionTripleOr(x ast.Expr) (a, b, c ast.Expr) {
	last, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if last == nil || last.Op != token.LOR {
		return nil, nil, nil
	}
	head, _ := ast.Unparen(last.X).(*ast.BinaryExpr)
	if head == nil || head.Op != token.LOR {
		return nil, nil, nil
	}
	return head.X, head.Y, last.Y
}

func (q *stockSectionTable) bytesWindow(info *types.Info, x ast.Expr, buf, n *types.Var) bool {
	s, _ := ast.Unparen(x).(*ast.SliceExpr)
	return s != nil && !s.Slice3 && s.Low == nil && s.Max == nil &&
		stockCopyIdent(info, s.X, false) == buf && stockCopyIdent(info, s.High, false) == n &&
		goBytes(info.TypeOf(s))
}

func planStockExternalSectionReadAt(p *Package, stock *types.Package, root *ast.FuncDecl, file *ast.File) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || stock == nil || stock.Path() != "io" || root == nil || root.Recv != nil ||
		file == nil || exactStockDotOwner(p, file, stock) == nil || root.Body == nil || len(root.Body.List) != 3 {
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
	initial, _ := b[0].(*ast.AssignStmt)
	literal, _ := b[1].(*ast.AssignStmt)
	loop, _ := b[2].(*ast.RangeStmt)
	if initial == nil || literal == nil || loop == nil || initial.Tok != token.DEFINE || literal.Tok != token.DEFINE ||
		len(initial.Lhs) != 1 || len(initial.Rhs) != 1 || len(literal.Lhs) != 1 || len(literal.Rhs) != 1 ||
		loop.Tok != token.DEFINE || loop.Body == nil || len(loop.Body.List) != 5 {
		return nil
	}
	input, _ := stockCopyIdent(info, initial.Lhs[0], true).(*types.Var)
	table, _ := stockCopyIdent(info, literal.Lhs[0], true).(*types.Var)
	index, _ := stockCopyIdent(info, loop.Key, true).(*types.Var)
	binding, _ := stockCopyIdent(info, loop.Value, true).(*types.Var)
	tableLit, _ := ast.Unparen(literal.Rhs[0]).(*ast.CompositeLit)
	eof, _ := stock.Scope().Lookup("EOF").(*types.Var)
	if input == nil || table == nil || index == nil || binding == nil || tableLit == nil || eof == nil ||
		!goError(eof.Type()) || !types.Identical(input.Type(), types.Typ[types.String]) ||
		!types.Identical(index.Type(), types.Typ[types.Int]) || stockCopyIdent(info, loop.X, false) != table ||
		!types.Identical(info.TypeOf(tableLit), table.Type()) || len(tableLit.Elts) == 0 || len(tableLit.Elts) > 32 {
		return nil
	}
	sl, _ := table.Type().(*types.Slice)
	row, _ := binding.Type().(*types.Struct)
	if sl == nil || row == nil || !types.Identical(sl.Elem(), row) || row.NumFields() != 7 {
		return nil
	}
	for i, typ := range []types.Type{types.Typ[types.String], types.Typ[types.Int], types.Typ[types.Int],
		types.Typ[types.Int], types.Typ[types.Int], types.Typ[types.String], types.Universe.Lookup("error").Type()} {
		field := row.Field(i)
		if field.Embedded() || field.Name() == "_" || row.Tag(i) != "" || !types.Identical(field.Type(), typ) {
			return nil
		}
	}
	rows := &stockSectionTable{row: row, status: eof, sentinels: map[*ast.Ident]*types.Var{}}
	inputBytes, ok := rows.inputValue(info, initial.Rhs[0])
	if !ok {
		return nil
	}
	rows.input, rows.inputBytes = input, inputBytes
	for _, x := range tableLit.Elts {
		l, _ := ast.Unparen(x).(*ast.CompositeLit)
		if !rows.addRow(info, l) {
			return nil
		}
	}

	body := loop.Body.List
	reader, readerCall := stockCopyInit(info, body[0])
	section, sectionCall := stockCopyInit(info, body[1])
	buf, makeCall := stockCopyInit(info, body[2])
	if reader == nil || readerCall == nil || !stockSectionQualified(info, readerCall, "strings", "NewReader") ||
		len(readerCall.Args) != 1 || !rows.field(info, readerCall.Args[0], binding, 0) ||
		stockSectionNamedPointer(reader.Type(), "strings", "Reader") == nil ||
		!types.Identical(info.TypeOf(readerCall), reader.Type()) ||
		section == nil || sectionCall == nil || sectionCall.Ellipsis.IsValid() || len(sectionCall.Args) != 3 ||
		stockCopyIdent(info, sectionCall.Fun, false) != stock.Scope().Lookup("NewSectionReader") ||
		stockCopyIdent(info, sectionCall.Args[0], false) != reader ||
		!types.Identical(info.TypeOf(sectionCall), section.Type()) ||
		!rows.field(info, stockSectionExactCast(info, sectionCall.Args[1], types.Typ[types.Int64]), binding, 1) ||
		!rows.field(info, stockSectionExactCast(info, sectionCall.Args[2], types.Typ[types.Int64]), binding, 2) ||
		buf == nil || makeCall == nil || makeCall.Ellipsis.IsValid() || len(makeCall.Args) != 2 || !goBytes(buf.Type()) ||
		stockCopyIdent(info, makeCall.Fun, false) != types.Universe.Lookup("make") ||
		!info.Types[makeCall.Args[0]].IsType() || !rows.field(info, makeCall.Args[1], binding, 3) {
		return nil
	}
	sectionType := stockSectionNamedPointer(section.Type(), "io", "SectionReader")
	if sectionType == nil || sectionType.Obj().Pkg() != stock {
		return nil
	}
	read, _ := body[3].(*ast.IfStmt)
	outer, _ := body[4].(*ast.IfStmt)
	if read == nil || outer == nil {
		return nil
	}
	readAssign, _ := read.Init.(*ast.AssignStmt)
	readVars, readCall := stockSectionDeclVars(info, readAssign, 2, true)
	readSel := stockCopyMethod(info, readCall, section, sectionType, "ReadAt")
	if readSel == nil || len(readCall.Args) != 2 || len(readVars) != 2 ||
		!types.Identical(readVars[0].Type(), types.Typ[types.Int]) || !goError(readVars[1].Type()) ||
		stockCopyIdent(info, readCall.Args[0], false) != buf ||
		!rows.field(info, stockSectionExactCast(info, readCall.Args[1], types.Typ[types.Int64]), binding, 4) {
		return nil
	}
	a, g, k := stockSectionTripleOr(read.Cond)
	wantLen := stockCopyCall(stockSectionNE(info, a, readVars[0]))
	textNE := stockSectionPairNE(g)
	failedRead := stockSectionTestReport(info, read, tester, "Fatalf", "%d: ReadAt(%d) = %q, %v; expected %q, %v")
	if wantLen == nil || wantLen.Ellipsis.IsValid() || len(wantLen.Args) != 1 ||
		stockCopyIdent(info, wantLen.Fun, false) != types.Universe.Lookup("len") ||
		!rows.field(info, wantLen.Args[0], binding, 5) || textNE == nil ||
		!rows.bytesWindow(info, stockSectionExactCast(info, textNE.X, types.Typ[types.String]), buf, readVars[0]) ||
		!rows.field(info, textNE.Y, binding, 5) ||
		!rows.field(info, stockSectionNE(info, k, readVars[1]), binding, 6) ||
		failedRead == nil || len(failedRead.Args) != 7 || stockCopyIdent(info, failedRead.Args[1], false) != index ||
		!rows.field(info, failedRead.Args[2], binding, 4) || !rows.bytesWindow(info, failedRead.Args[3], buf, readVars[0]) ||
		stockCopyIdent(info, failedRead.Args[4], false) != readVars[1] ||
		!rows.field(info, failedRead.Args[5], binding, 5) || !rows.field(info, failedRead.Args[6], binding, 6) {
		return nil
	}

	outerAssign, _ := outer.Init.(*ast.AssignStmt)
	outerVars, outerCall := stockSectionDeclVars(info, outerAssign, 3, true)
	outerSel := stockCopyMethod(info, outerCall, section, sectionType, "Outer")
	if outerSel == nil || len(outerCall.Args) != 0 || len(outerVars) != 3 || stock.Scope().Lookup("ReaderAt") == nil ||
		!types.Identical(outerVars[0].Type(), stock.Scope().Lookup("ReaderAt").Type()) ||
		!types.Identical(outerVars[1].Type(), types.Typ[types.Int64]) ||
		!types.Identical(outerVars[2].Type(), types.Typ[types.Int64]) {
		return nil
	}
	u, v, w := stockSectionTripleOr(outer.Cond)
	identity := stockSectionPairNE(u)
	failedOuter := stockSectionTestReport(info, outer, tester, "Fatalf", "%d: Outer() = %v, %d, %d; expected %v, %d, %d")
	if identity == nil || stockCopyIdent(info, identity.X, false) != outerVars[0] ||
		stockCopyIdent(info, identity.Y, false) != reader ||
		!rows.field(info, stockSectionExactCast(info, stockSectionNE(info, v, outerVars[1]), types.Typ[types.Int64]), binding, 1) ||
		!rows.field(info, stockSectionExactCast(info, stockSectionNE(info, w, outerVars[2]), types.Typ[types.Int64]), binding, 2) ||
		failedOuter == nil || len(failedOuter.Args) != 8 ||
		stockCopyIdent(info, failedOuter.Args[1], false) != index ||
		stockCopyIdent(info, failedOuter.Args[2], false) != outerVars[0] ||
		stockCopyIdent(info, failedOuter.Args[3], false) != outerVars[1] ||
		stockCopyIdent(info, failedOuter.Args[4], false) != outerVars[2] ||
		stockCopyIdent(info, failedOuter.Args[5], false) != reader ||
		!rows.field(info, failedOuter.Args[6], binding, 1) ||
		!rows.field(info, failedOuter.Args[7], binding, 2) {
		return nil
	}

	// The receiver plan covers the whole lifetime of each freshly scoped
	// owner; even an extra bare use would otherwise change the typed ABI.
	allowed := map[*ast.Ident]bool{}
	for _, x := range []ast.Expr{sectionCall.Args[0], readSel.X, outerSel.X, identity.X, identity.Y, failedOuter.Args[2], failedOuter.Args[5]} {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		allowed[id] = true
	}
	for n := range ast.Preorder(root.Body) {
		if id, ok := n.(*ast.Ident); ok && !allowed[id] {
			switch info.Uses[id] {
			case reader, section, outerVars[0]:
				return nil
			}
		}
	}
	q := &stockSectionOuterUnit{
		reader: reader, section: section, returned: outerVars[0], offset: outerVars[1], length: outerVars[2],
		newReader: readerCall, newSection: sectionCall,
		newReaderDecl: body[0].(*ast.AssignStmt), newSectionDecl: body[1].(*ast.AssignStmt), outerDecl: outerAssign,
		readAt: readCall, table: rows, same: identity, outerReport: failedOuter,
		readerReport: map[ast.Expr]*types.Var{failedOuter.Args[2]: outerVars[0], failedOuter.Args[5]: reader},
	}
	return &stockExternalReadWriterPlan{pkg: p, owner: stock, unit: root, sectionOuter: q, sentinels: rows.sentinels}
}
