package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

type stockBufioReadSlicePair struct {
	sentinel *ast.Ident
	full     *types.Var
	reads    [2]*ast.CallExpr
}

func stockBufioReadSliceStmt(info *types.Info, stmt ast.Stmt, define bool,
	f stockBufioConstructionFamily, receiver *types.Var,
) ([]*types.Var, *ast.CallExpr) {
	a, _ := stmt.(*ast.AssignStmt)
	out, call := stockSectionDeclVars(info, a, 2, define)
	if len(out) != 2 || !goBytes(out[0].Type()) || !goError(out[1].Type()) ||
		call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || stockCopyIdent(info, s.X, false) != receiver {
		return nil, nil
	}
	ch, varOK := stockSectionConstInt(info, call.Args[0])
	want := types.NewMethodSet(types.NewPointer(f.typ)).Lookup(nil, "ReadSlice")
	got := info.Selections[s]
	if !varOK || ch < 0 || ch > 255 || got == nil || want == nil || got.Kind() != types.MethodVal ||
		!f.ptr(got.Recv()) || got.Obj() != want.Obj() || !slices.Equal(got.Index(), want.Index()) {
		return nil, nil
	}
	m, _ := got.Obj().(*types.Func)
	if m == nil || m.Pkg() != f.owner {
		return nil, nil
	}
	t := m.Type().(*types.Signature)
	if !f.ptr(t.Recv().Type()) || t.Variadic() || t.Params().Len() != 1 ||
		!types.Identical(t.Params().At(0).Type(), types.Typ[types.Uint8]) ||
		t.Results().Len() != 2 || !goBytes(t.Results().At(0).Type()) || !goError(t.Results().At(1).Type()) {
		return nil, nil
	}
	return out, call
}

func stockBufioReadSliceObservation(info *types.Info, stmt ast.Stmt, tester, payload, failure *types.Var,
	label string, status types.Object,
) *ast.Ident {
	guard, _ := stmt.(*ast.IfStmt)
	report := stockSectionTestReport(info, guard, tester, "Errorf", label)
	if report == nil || guard.Init != nil || len(report.Args) != 3 ||
		stockCopyIdent(info, report.Args[1], false) != payload || stockCopyIdent(info, report.Args[2], false) != failure {
		return nil
	}
	or, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if or == nil || or.Op != token.LOR {
		return nil
	}
	neq, _ := ast.Unparen(or.X).(*ast.BinaryExpr)
	if neq == nil || neq.Op != token.NEQ || !stockBufioBoundedString(info, neq.Y, 4096) {
		return nil
	}
	str := stockCopyCall(neq.X)
	if str == nil || str.Ellipsis.IsValid() || len(str.Args) != 1 ||
		!info.Types[str.Fun].IsType() || !types.Identical(info.TypeOf(str), types.Typ[types.String]) ||
		stockCopyIdent(info, str.Args[0], false) != payload {
		return nil
	}
	sentinel, _ := ast.Unparen(stockSectionNE(info, or.Y, failure)).(*ast.Ident)
	if sentinel == nil || info.Uses[sentinel] != status {
		return nil
	}
	return sentinel
}

// ReadSlice returns an alias whose contents are unstable across refill.
// The original two observations read/copy only the current alias; the
// first is neither captured nor retained when the second call runs.
func planStockBufioReadSlicePair(p *Package, tester *types.Var, body []ast.Stmt,
	f stockBufioConstructionFamily, out *stockBufioConstructionUnit,
) bool {
	if len(body) != 6 || f.kind != "Reader" || f.typ == nil {
		return false
	}
	info := p.Info
	decl, _ := body[0].(*ast.DeclStmt)
	if decl == nil {
		return false
	}
	g, _ := decl.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.CONST || len(g.Specs) != 1 {
		return false
	}
	v, _ := g.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Names) != 1 || len(v.Values) != 1 || !stockBufioBoundedString(info, v.Values[0], 4096) {
		return false
	}
	seed, _ := info.Defs[v.Names[0]].(*types.Const)
	r, ctor := stockCopyInit(info, body[1])
	new := f.ctor(info, ctor, true)
	if seed == nil || r == nil || new == nil || !f.initialConcrete(info, ctor.Args[0]) {
		return false
	}
	in := stockCopyCall(ctor.Args[0])
	width, ok := stockSectionConstInt(info, ctor.Args[1])
	if !ok || width < 16 || width > 4096 || stockCopyIdent(info, in.Args[0], false) != seed {
		return false
	}
	first, read1 := stockBufioReadSliceStmt(info, body[2], true, f, r)
	second, read2 := stockBufioReadSliceStmt(info, body[4], false, f, r)
	full, _ := f.owner.Scope().Lookup("ErrBufferFull").(*types.Var)
	if len(first) != 2 || len(second) != 2 || first[0] != second[0] || first[1] != second[1] ||
		full == nil || full.Pkg() != f.owner || !goError(full.Type()) {
		return false
	}
	a, b := info.Types[read1.Args[0]].Value, info.Types[read2.Args[0]].Value
	if a == nil || b == nil || !constant.Compare(a, token.EQL, b) {
		return false
	}
	sentinel := stockBufioReadSliceObservation(info, body[3], tester, first[0], first[1], "first ReadSlice(,) = %q, %v", full)
	if sentinel == nil || stockBufioReadSliceObservation(info, body[5], tester, second[0], second[1],
		"second ReadSlice(,) = %q, %v", types.Universe.Lookup("nil")) == nil {
		return false
	}
	out.ctors[ctor] = new
	out.readSlicePair = &stockBufioReadSlicePair{sentinel: sentinel, full: full, reads: [2]*ast.CallExpr{read1, read2}}
	return true
}

func (e Emitter) stockExternalBufioSentinel(x ast.Expr) string {
	p := e.c.stockExternalUnit
	if p == nil || p.pkg != e.p || p.bufioConstruction == nil || !e.test || e.genericName != "" {
		return ""
	}
	q := p.bufioConstruction.readSlicePair
	if q == nil || ast.Unparen(x) != q.sentinel || e.p.Info.Uses[q.sentinel] != q.full {
		return ""
	}
	e.markStreamIO(bufferedReader)
	return "crate::go_native_bufio::buffer_full()"
}
