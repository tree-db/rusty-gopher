package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Selected original external bufio units can reuse the existing native
// constructors and same_handle/Size methods without translating the
// stock bufio implementation or loosening ordinary dot-import support.
// Keep this only a per-physical-root preparation plan.
type stockBufioConstructionUnit struct {
	p      *Package
	owner  *types.Package
	file   *ast.File
	dot    *ast.ImportSpec
	root   *ast.FuncDecl
	ctors  map[*ast.CallExpr]*types.Func
	sizes  map[*ast.CallExpr]*types.Func
	checks map[*ast.BinaryExpr]token.Token
	readSlicePair *stockBufioReadSlicePair
	peek          *stockBufioPeekUnit
	readLine      *stockBufioReadLineUnit
	lineFixture   *stockBufioLineFixture
}

type stockBufioConstructionFamily struct {
	owner         *types.Package
	typ           *types.Named
	constructor   string
	selectWrapper string
	kind          string
}

func stockBufioDot(p *Package, file *ast.File, owner *types.Package) *ast.ImportSpec {
	var spec *ast.ImportSpec
	for _, im := range file.Imports {
		if im.Name == nil || im.Name.Name != "." {
			continue
		}
		binding, _ := p.Info.Defs[im.Name].(*types.PkgName)
		if binding == nil || binding.Pkg() != p.Type || binding.Imported() != owner || binding.Name() != "." ||
			spec != nil || im.Path.Value != "\"bufio\"" {
			return nil
		}
		spec = im
	}
	return spec
}

func stockBufioFamily(owner *types.Package, label, method, qualifier string) stockBufioConstructionFamily {
	t, _ := owner.Scope().Lookup(label).(*types.TypeName)
	if t == nil || t.IsAlias() {
		return stockBufioConstructionFamily{}
	}
	n, _ := t.Type().(*types.Named)
	return stockBufioConstructionFamily{owner: owner, typ: n, constructor: method, selectWrapper: method + "Size", kind: qualifier}
}

func (q stockBufioConstructionFamily) ptr(t types.Type) bool {
	if t == nil || q.typ == nil {
		return false
	}
	return types.Identical(t, types.NewPointer(q.typ))
}

func (q stockBufioConstructionFamily) ctor(info *types.Info, call *ast.CallExpr, sized bool) *types.Func {
	if q.typ == nil || call == nil || call.Ellipsis.IsValid() || !q.ptr(info.TypeOf(call)) {
		return nil
	}
	want, argc := q.constructor, 1
	if sized {
		want, argc = q.selectWrapper, 2
	}
	fn, _ := stockCopyIdent(info, call.Fun, false).(*types.Func)
	if fn == nil || fn.Pkg() != q.owner || fn != q.owner.Scope().Lookup(want) || len(call.Args) != argc {
		return nil
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != argc || s.Results().Len() != 1 || !q.ptr(s.Results().At(0).Type()) {
		return nil
	}
	arg, _ := types.Unalias(s.Params().At(0).Type()).(*types.Named)
	if arg == nil || arg.Obj().Pkg() == nil || arg.Obj().Pkg().Path() != "io" ||
		arg.Obj().Pkg().Scope().Lookup(q.kind) != arg.Obj() ||
		sized && !types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) {
		return nil
	}
	if _, iface := arg.Underlying().(*types.Interface); !iface {
		return nil
	}
	return fn
}

func (q stockBufioConstructionFamily) initialConcrete(info *types.Info, expr ast.Expr) bool {
	ctor := stockCopyCall(expr)
	if ctor == nil || len(ctor.Args) != 1 || ctor.Ellipsis.IsValid() {
		return false
	}
	if q.kind == "Writer" {
		return stockCopyIdent(info, ctor.Fun, false) == types.Universe.Lookup("new") &&
			info.Types[ctor.Args[0]].IsType() && stockSectionNamedPointer(info.TypeOf(ctor), "bytes", "Buffer") != nil
	}
	if !stockSectionQualified(info, ctor, "strings", "NewReader") ||
		stockSectionNamedPointer(info.TypeOf(ctor), "strings", "Reader") == nil {
		return false
	}
	value := info.Types[ctor.Args[0]].Value
	return value != nil && value.Kind() == constant.String && len(constant.StringVal(value)) <= 4096
}

func stockBufioCompare(info *types.Info, cond ast.Expr, op token.Token, lhs, rhs *types.Var) *ast.BinaryExpr {
	v, _ := ast.Unparen(cond).(*ast.BinaryExpr)
	if v == nil || v.Op != op || stockCopyIdent(info, v.X, false) != lhs || stockCopyIdent(info, v.Y, false) != rhs {
		return nil
	}
	return v
}

func planStockBufioIdentity(p *Package, tester *types.Var, body []ast.Stmt,
	f stockBufioConstructionFamily, out *stockBufioConstructionUnit,
) bool {
	if len(body) != 6 || f.typ == nil {
		return false
	}
	info := p.Info
	st, _ := body[0].(*ast.DeclStmt)
	if st == nil {
		return false
	}
	g, _ := st.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.CONST || len(g.Specs) != 1 {
		return false
	}
	v, _ := g.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Names) != 1 || len(v.Values) != 1 {
		return false
	}
	base, _ := info.Defs[v.Names[0]].(*types.Const)
	n, exact := stockSectionConstInt(info, v.Values[0])
	if base == nil || !exact || n < 16 || n > 2048 {
		return false
	}
	old, first := stockCopyInit(info, body[1])
	again, same := stockCopyInit(info, body[2])
	wide, larger := stockCopyInit(info, body[4])
	a, b, c := f.ctor(info, first, true), f.ctor(info, same, true), f.ctor(info, larger, true)
	if old == nil || again == nil || wide == nil || a == nil || b == nil || c == nil ||
		old == again || old == wide || again == wide || !f.initialConcrete(info, first.Args[0]) ||
		stockCopyIdent(info, first.Args[1], false) != base || stockCopyIdent(info, same.Args[0], false) != old ||
		stockCopyIdent(info, same.Args[1], false) != base || stockCopyIdent(info, larger.Args[0], false) != old {
		return false
	}
	double, _ := ast.Unparen(larger.Args[1]).(*ast.BinaryExpr)
	if double == nil || double.Op != token.MUL || stockCopyIdent(info, double.Y, false) != base {
		return false
	}
	two, exact := stockSectionConstInt(info, double.X)
	if !exact || two != 2 {
		return false
	}
	stable, _ := body[3].(*ast.IfStmt)
	distinct, _ := body[5].(*ast.IfStmt)
	failSame := stockSectionTestReport(info, stable, tester, "Error", f.selectWrapper+" did not detect underlying "+f.kind)
	failLarge := stockSectionTestReport(info, distinct, tester, "Error", f.selectWrapper+" did not enlarge buffer")
	if failSame == nil || failLarge == nil || len(failSame.Args) != 1 || len(failLarge.Args) != 1 ||
		stable.Init != nil || distinct.Init != nil {
		return false
	}
	firstCmp := stockBufioCompare(info, stable.Cond, token.NEQ, again, old)
	lastCmp := stockBufioCompare(info, distinct.Cond, token.EQL, wide, old)
	if firstCmp == nil || lastCmp == nil {
		return false
	}
	out.ctors[first], out.ctors[same], out.ctors[larger] = a, b, c
	out.checks[firstCmp], out.checks[lastCmp] = token.NEQ, token.EQL
	return true
}

func planStockBufioSize(p *Package, tester *types.Var, body []ast.Stmt,
	f stockBufioConstructionFamily, out *stockBufioConstructionUnit,
) bool {
	if len(body) != 2 || f.typ == nil {
		return false
	}
	info := p.Info
	wantMethod := types.NewMethodSet(types.NewPointer(f.typ)).Lookup(nil, "Size")
	def, _ := f.owner.Scope().Lookup("DefaultBufSize").(*types.Const) // actual augmented test archive
	if wantMethod == nil || def == nil {
		return false
	}
	for i, stmt := range body {
		guard, _ := stmt.(*ast.IfStmt)
		message := f.constructor + "'s " + f.kind + ".Size = %d; want %d"
		if i != 0 {
			message = f.selectWrapper + "'s " + f.kind + ".Size = %d; want %d"
		}
		report := stockSectionTestReport(info, guard, tester, "Errorf", message)
		if report == nil || len(report.Args) != 3 {
			return false
		}
		setup, _ := guard.Init.(*ast.AssignStmt)
		if setup == nil || setup.Tok != token.DEFINE || len(setup.Rhs) != 2 || len(setup.Lhs) != 2 {
			return false
		}
		got, _ := stockCopyIdent(info, setup.Lhs[0], true).(*types.Var)
		want, _ := stockCopyIdent(info, setup.Lhs[1], true).(*types.Var)
		if got == nil || want == nil || !types.Identical(got.Type(), types.Typ[types.Int]) ||
			!types.Identical(want.Type(), types.Typ[types.Int]) || stockBufioCompare(info, guard.Cond, token.NEQ, got, want) == nil ||
			stockCopyIdent(info, report.Args[1], false) != got || stockCopyIdent(info, report.Args[2], false) != want {
			return false
		}
		size := stockCopyCall(setup.Rhs[0])
		if size == nil || size.Ellipsis.IsValid() || len(size.Args) != 0 {
			return false
		}
		sel, _ := ast.Unparen(size.Fun).(*ast.SelectorExpr)
		if sel == nil {
			return false
		}
		m := info.Selections[sel]
		fn, _ := wantMethod.Obj().(*types.Func)
		if m == nil || fn == nil || m.Kind() != types.MethodVal || m.Obj() != fn || len(m.Index()) != 1 ||
			len(wantMethod.Index()) != 1 || m.Index()[0] != wantMethod.Index()[0] || !f.ptr(m.Recv()) {
			return false
		}
		ctor := stockCopyCall(sel.X)
		c := f.ctor(info, ctor, i != 0)
		if c == nil || stockCopyIdent(info, ctor.Args[0], false) != types.Universe.Lookup("nil") {
			return false
		}
		if i == 0 {
			if stockCopyIdent(info, setup.Rhs[1], false) != def {
				return false
			}
		} else {
			a, ok := stockSectionConstInt(info, setup.Rhs[1])
			b, valid := stockSectionConstInt(info, ctor.Args[1])
			if !ok || !valid || a != b || a < 16 || a > 4096 {
				return false
			}
		}
		out.ctors[ctor], out.sizes[size] = c, fn
	}
	return true
}

func planStockBufioConstructionUnit(
	p *Package, owner *types.Package, file *ast.File, root *ast.FuncDecl,
) *stockBufioConstructionUnit {
	if p == nil || p.Info == nil || p.Type == nil || owner == nil || owner.Path() != "bufio" ||
		file == nil || root == nil || root.Body == nil || root.Recv != nil {
		return nil
	}
	dot := stockBufioDot(p, file, owner)
	funcObj, _ := p.Info.Defs[root.Name].(*types.Func)
	if dot == nil || funcObj == nil || funcObj.Pkg() != p.Type {
		return nil
	}
	s, _ := funcObj.Type().(*types.Signature)
	if s == nil || s.Params().Len() != 1 || s.Results().Len() != 0 || !standardTestT(s.Params().At(0).Type()) {
		return nil
	}
	for _, f := range []stockBufioConstructionFamily{
		stockBufioFamily(owner, "Reader", "NewReader", "Reader"),
		stockBufioFamily(owner, "Writer", "NewWriter", "Writer"),
	} {
		q := &stockBufioConstructionUnit{p: p, owner: owner, file: file, dot: dot, root: root,
			ctors: map[*ast.CallExpr]*types.Func{}, sizes: map[*ast.CallExpr]*types.Func{}, checks: map[*ast.BinaryExpr]token.Token{}}
		if planStockBufioIdentity(p, s.Params().At(0), root.Body.List, f, q) ||
			planStockBufioSize(p, s.Params().At(0), root.Body.List, f, q) ||
			planStockBufioReadSlicePair(p, s.Params().At(0), root.Body.List, f, q) ||
			(root.Name.Name == "TestPeek" && planStockBufioPeekUnit(p, file, s.Params().At(0), root.Body.List, f, q)) ||
			planStockBufioReadLineUnit(p, s.Params().At(0), root, f, q) ||
			planStockBufioReadLinesAfterAll(p, s.Params().At(0), root, f, q) ||
			planStockBufioReadLineFixture(p, s.Params().At(0), root, f, q) {
			return q
		}
	}
	return nil
}
