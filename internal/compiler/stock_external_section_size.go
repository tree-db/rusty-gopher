package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type stockExternalSectionSizeUnit struct {
	constructor *ast.CallExpr
	size        *ast.CallExpr
	receiver    ast.Expr
	rows        int
}

func stockSectionSizeField(info *types.Info, x ast.Expr, row, field *types.Var, slot int) bool {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil || stockCopyIdent(info, sel.X, false) != row {
		return false
	}
	pick := info.Selections[sel]
	return pick != nil && pick.Kind() == types.FieldVal && !pick.Indirect() &&
		pick.Obj() == field && len(pick.Index()) == 1 && pick.Index()[0] == slot
}

// Retain the original table, test comparison and normal live Size method.
// The result is never computed from the fixture's independent wanted value.
func planStockExternalSectionSize(p *Package, ioPkg *types.Package, root *ast.FuncDecl, file *ast.File) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || ioPkg == nil || ioPkg.Path() != "io" || root == nil ||
		file == nil || exactStockDotOwner(p, file, ioPkg) == nil ||
		root.Recv != nil || root.Body == nil || len(root.Body.List) != 2 {
		return nil
	}
	info := p.Info
	decl, _ := info.Defs[root.Name].(*types.Func)
	if decl == nil || decl.Pkg() != p.Type {
		return nil
	}
	sig, _ := decl.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() != 0 ||
		sig.Params().Len() != 1 || !standardTestT(sig.Params().At(0).Type()) {
		return nil
	}
	seed, _ := root.Body.List[0].(*ast.AssignStmt)
	rows, _ := root.Body.List[1].(*ast.RangeStmt)
	if seed == nil || seed.Tok != token.DEFINE || len(seed.Lhs) != 1 || len(seed.Rhs) != 1 ||
		rows == nil || rows.Tok != token.DEFINE || rows.Body == nil || len(rows.Body.List) != 3 {
		return nil
	}
	table, _ := stockCopyIdent(info, seed.Lhs[0], true).(*types.Var)
	literal, _ := ast.Unparen(seed.Rhs[0]).(*ast.CompositeLit)
	row, _ := stockCopyIdent(info, rows.Value, true).(*types.Var)
	blank, _ := ast.Unparen(rows.Key).(*ast.Ident)
	if table == nil || literal == nil || !types.Identical(info.TypeOf(literal), table.Type()) ||
		row == nil || blank == nil || blank.Name != "_" || stockCopyIdent(info, rows.X, false) != table ||
		len(literal.Elts) == 0 || len(literal.Elts) > 32 {
		return nil
	}
	array, _ := table.Type().(*types.Slice)
	record, _ := row.Type().(*types.Struct)
	if array == nil || record == nil || !types.Identical(array.Elem(), record) || record.NumFields() != 2 {
		return nil
	}
	data, want := record.Field(0), record.Field(1)
	if data.Embedded() || want.Embedded() || data.Name() == "_" || want.Name() == "_" ||
		record.Tag(0) != "" || record.Tag(1) != "" ||
		!types.Identical(data.Type(), types.Typ[types.String]) || !types.Identical(want.Type(), types.Typ[types.Int64]) {
		return nil
	}
	for _, cell := range literal.Elts {
		item, _ := ast.Unparen(cell).(*ast.CompositeLit)
		if item == nil || len(item.Elts) != 2 || !types.Identical(info.TypeOf(item), record) {
			return nil
		}
		got := info.Types[item.Elts[0]].Value
		_, intOK := stockSectionConstInt(info, item.Elts[1])
		if got == nil || got.Kind() != constant.String || len(constant.StringVal(got)) > 4096 || !intOK {
			return nil
		}
	}
	readerDecl, _ := rows.Body.List[0].(*ast.AssignStmt)
	sectionDecl, _ := rows.Body.List[1].(*ast.AssignStmt)
	report, _ := rows.Body.List[2].(*ast.IfStmt)
	reader, newReader := stockSectionDeclVars(info, readerDecl, 1, true)
	section, ctor := stockSectionDeclVars(info, sectionDecl, 1, true)
	if len(reader) != 1 || len(section) != 1 || newReader == nil || ctor == nil ||
		len(newReader.Args) != 1 || len(ctor.Args) != 3 || ctor.Ellipsis.IsValid() ||
		!stockSectionQualified(info, newReader, "strings", "NewReader") ||
		stockSectionNamedPointer(reader[0].Type(), "strings", "Reader") == nil ||
		!stockSectionSizeField(info, newReader.Args[0], row, data, 0) ||
		stockCopyIdent(info, ctor.Args[0], false) != reader[0] {
		return nil
	}
	fn, _ := ioPkg.Scope().Lookup("NewSectionReader").(*types.Func)
	st := stockSectionNamedPointer(section[0].Type(), "io", "SectionReader")
	base, baseOK := stockSectionConstInt(info, ctor.Args[1])
	width := stockSectionExactCast(info, ctor.Args[2], types.Typ[types.Int64])
	n := stockCopyCall(width)
	if fn == nil || stockCopyIdent(info, ctor.Fun, false) != fn ||
		st == nil || st.Obj().Pkg() != ioPkg || !baseOK || base != 0 ||
		n == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() ||
		stockCopyIdent(info, n.Fun, false) != types.Universe.Lookup("len") ||
		!stockSectionSizeField(info, n.Args[0], row, data, 0) {
		return nil
	}
	if report == nil || report.Init == nil {
		return nil
	}
	bind, _ := report.Init.(*ast.AssignStmt)
	got, size := stockSectionDeclVars(info, bind, 1, true)
	method := stockCopyMethod(info, size, section[0], st, "Size")
	f := stockSectionTestReport(info, report, sig.Params().At(0), "Errorf", "Size = %v; want %v")
	if len(got) != 1 || !types.Identical(got[0].Type(), types.Typ[types.Int64]) ||
		method == nil || len(size.Args) != 0 || size.Ellipsis.IsValid() ||
		!stockSectionSizeField(info, stockSectionNE(info, report.Cond, got[0]), row, want, 1) ||
		f == nil || len(f.Args) != 3 || stockCopyIdent(info, f.Args[1], false) != got[0] ||
		!stockSectionSizeField(info, f.Args[2], row, want, 1) {
		return nil
	}
	ready := &stockExternalSectionSizeUnit{constructor: ctor, size: size, receiver: method.X, rows: len(literal.Elts)}
	return &stockExternalReadWriterPlan{pkg: p, owner: ioPkg, unit: root, sectionSize: ready}
}

func (e Emitter) emitStockExternalSectionSize(q *stockExternalSectionSizeUnit, n *ast.CallExpr) string {
	switch n {
	case q.constructor:
		fn, _ := stockCopyIdent(e.p.Info, n.Fun, false).(*types.Func)
		if fn == nil {
			e.reject(n, "checked SectionReader Size lost the original constructor")
		}
		e.markStreamIO(sectionReader)
		return "crate::go_io::new_section_reader(" + e.readerCallArgs(n, fn.Type().(*types.Signature)) + ")"
	case q.size:
		sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if sel == nil || sel.X != q.receiver || e.p.Info.Selections[sel] == nil {
			e.reject(n, "checked SectionReader Size lost its original receiver")
		}
		fn, _ := e.p.Info.Selections[sel].Obj().(*types.Func)
		if fn == nil {
			e.reject(n, "checked SectionReader Size lost its original stock method")
		}
		e.markStreamIO(sectionReader)
		return e.emitStreamMethodCall(n, q.receiver, fn.Type().(*types.Signature), "size")
	}
	return ""
}
