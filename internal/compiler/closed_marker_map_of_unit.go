package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A finite synchronous test may give an authenticated marker-map factory
// one typed variadic slice header and observe only membership and length.
// These tickets do not authorize a general public marker-map receiver ABI.
type preparedMarkerMapOfUnit struct {
	root     *ast.FuncDecl
	bind     *ast.AssignStmt
	input    ast.Expr
	owner    *types.Var
	active   *types.Var
	external *Package
	provider *markerMapExample
	layout   *closedMarkerMapRecord
	factory  *types.Func
	reads    map[*ast.CallExpr]*types.Func
}

func markerMapUnitDefinition(p *Package, stmt ast.Stmt) (*ast.AssignStmt, *types.Var) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	v, _ := p.Info.Defs[id].(*types.Var)
	if v == nil || id.Name == "_" {
		return nil, nil
	}
	return a, v
}

func markerMapUnitRange(p *Package, loop *ast.RangeStmt) *types.Var {
	if loop == nil || loop.Tok != token.DEFINE || loop.Body == nil {
		return nil
	}
	blank, _ := loop.Key.(*ast.Ident)
	id, _ := loop.Value.(*ast.Ident)
	v, _ := p.Info.Defs[id].(*types.Var)
	if blank == nil || blank.Name != "_" || v == nil || id.Name == "_" {
		return nil
	}
	return v
}

func markerMapUnitRowField(p *Package, x ast.Expr, row *types.Var, field *types.Var) bool {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != row {
		return false
	}
	pick := p.Info.Selections[sel]
	return pick != nil && pick.Kind() == types.FieldVal && !pick.Indirect() && len(pick.Index()) == 1 &&
		pick.Obj() == field && types.Identical(pick.Recv(), row.Type())
}

func markerMapUnitTestCall(p *Package, call *ast.CallExpr, handle *types.Var, method string) bool {
	if call == nil || call.Ellipsis.IsValid() {
		return false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || listIdent(p.Info, s.X) != handle {
		return false
	}
	pick := p.Info.Selections[s]
	if pick == nil || pick.Kind() != types.MethodVal || !standardTestT(pick.Recv()) {
		return false
	}
	fn, _ := pick.Obj().(*types.Func)
	if fn == nil || fn.Name() != method || fn.Pkg() == nil || fn.Pkg().Path() != "testing" ||
		(method != "Run" && method != "Fatalf") {
		return false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return false
	}
	index := pick.Index()
	if len(index) == 1 {
		return types.Identical(sig.Recv().Type(), pick.Recv())
	}
	// Stock T.Run is direct. Stock T.Fatalf instead belongs to its
	// embedded testing.common. This exact typed stock promotion is not
	// general permission for other handle or receiver methods.
	if method != "Fatalf" || len(index) != 2 {
		return false
	}
	ptr, _ := types.Unalias(pick.Recv()).(*types.Pointer)
	if ptr == nil {
		return false
	}
	outer, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if outer == nil || outer.Obj().Pkg() != fn.Pkg() {
		return false
	}
	row, _ := outer.Underlying().(*types.Struct)
	if row == nil || index[0] < 0 || index[0] >= row.NumFields() {
		return false
	}
	field := row.Field(index[0])
	common, _ := types.Unalias(field.Type()).(*types.Named)
	return field.Embedded() && field.Name() == "common" && common != nil &&
		common.Obj().Pkg() == fn.Pkg() && common.Obj().Name() == "common" &&
		types.Identical(sig.Recv().Type(), types.NewPointer(common))
}

func markerMapUnitCaseRows(p *Package, raw ast.Expr, key types.Type) (name, input *types.Var) {
	lit, _ := ast.Unparen(raw).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) < 1 || len(lit.Elts) > 8 {
		return nil, nil
	}
	s, _ := p.Info.TypeOf(lit).(*types.Slice)
	if s == nil {
		return nil, nil
	}
	record, _ := s.Elem().(*types.Struct)
	if record == nil || record.NumFields() != 2 {
		return nil, nil
	}
	label, values := -1, -1
	sequence := types.NewSlice(key)
	for i := range record.NumFields() {
		f := record.Field(i)
		if f.Embedded() || f.Name() == "_" || record.Tag(i) != "" {
			return nil, nil
		}
		switch {
		case types.Identical(f.Type(), types.Typ[types.String]):
			label = i
		case types.Identical(f.Type(), sequence):
			values = i
		}
	}
	if label < 0 || values < 0 {
		return nil, nil
	}
	seen := map[string]bool{}
	for _, raw := range lit.Elts {
		elem, _ := ast.Unparen(raw).(*ast.CompositeLit)
		if elem == nil || !types.Identical(p.Info.TypeOf(elem), record) || len(elem.Elts) != 2 {
			return nil, nil
		}
		v := p.Info.Types[ast.Unparen(elem.Elts[label])].Value
		items, _ := ast.Unparen(elem.Elts[values]).(*ast.CompositeLit)
		if v == nil || v.Kind() != constant.String || items == nil ||
			!types.Identical(p.Info.TypeOf(items), sequence) || len(items.Elts) > 32 {
			return nil, nil
		}
		text := constant.StringVal(v)
		if text == "" || len(text) > 128 || seen[text] {
			return nil, nil
		}
		seen[text] = true
		for _, source := range items.Elts {
			actual := p.Info.Types[ast.Unparen(source)]
			if actual.Value == nil || !types.Identical(types.Default(actual.Type), key) {
				return nil, nil
			}
		}
	}
	return record.Field(label), record.Field(values)
}

func prepareMarkerMapOfUnit(q *markerMapExample, root *ast.FuncDecl,
	size, contains *types.Func) *preparedMarkerMapOfUnit {
	if q == nil || q.layout == nil || q.owner == nil || q.external == nil || q.of == nil ||
		q.bodies[q.of] == "" || size == nil || contains == nil || root == nil || root.Body == nil ||
		len(root.Body.List) != 2 || root.Recv != nil {
		return nil
	}
	p := q.external
	if p.Type == nil || p.Info == nil || !looksLikeGoTest(root.Name.Name, "Test") || !testingParam(p, root, "T") {
		return nil
	}
	test, _ := p.Info.Defs[root.Name].(*types.Func)
	if test == nil || test.Pkg() != p.Type {
		return nil
	}
	parent := test.Type().(*types.Signature).Params().At(0)
	bind, cases := markerMapUnitDefinition(p, root.Body.List[0])
	loop, _ := root.Body.List[1].(*ast.RangeStmt)
	row := markerMapUnitRange(p, loop)
	if bind == nil || row == nil || listIdent(p.Info, loop.X) != cases || len(loop.Body.List) != 1 {
		return nil
	}
	label, input := markerMapUnitCaseRows(p, bind.Rhs[0], q.layout.key)
	if label == nil || input == nil {
		return nil
	}
	run := closedMarkerMapExprCall(loop.Body.List[0])
	if !markerMapUnitTestCall(p, run, parent, "Run") || len(run.Args) != 2 ||
		!markerMapUnitRowField(p, run.Args[0], row, label) {
		return nil
	}
	cb, _ := ast.Unparen(run.Args[1]).(*ast.FuncLit)
	if cb == nil || cb.Body == nil || len(cb.Body.List) != 3 {
		return nil
	}
	signature := (Emitter{p: p}).subtestCallbackSignature(cb)
	if signature == nil {
		return nil
	}
	active := signature.Params().At(0)
	decl, owner := markerMapUnitDefinition(p, cb.Body.List[0])
	if decl == nil || !types.Identical(owner.Type(), q.layout.record) {
		return nil
	}
	factory, _ := ast.Unparen(decl.Rhs[0]).(*ast.CallExpr)
	if factory == nil || !factory.Ellipsis.IsValid() || len(factory.Args) != 1 ||
		!markerMapUnitRowField(p, factory.Args[0], row, input) ||
		!types.Identical(p.Info.TypeOf(factory), q.layout.record) {
		return nil
	}
	index, _ := ast.Unparen(factory.Fun).(*ast.IndexExpr)
	if index == nil {
		return nil
	}
	callee, _ := ast.Unparen(index.X).(*ast.SelectorExpr)
	if callee == nil {
		return nil
	}
	alias, _ := listIdent(p.Info, callee.X).(*types.PkgName)
	src, _ := q.owner.Info.Defs[q.of.Name].(*types.Func)
	instance, exact := p.Info.Instances[callee.Sel]
	if alias == nil || alias.Imported() != q.owner.Type || src == nil || p.Info.Uses[callee.Sel] != src ||
		!exact || instance.TypeArgs.Len() != 1 || !types.Identical(instance.TypeArgs.At(0), q.layout.key) {
		return nil
	}
	calleeType, _ := instance.Type.(*types.Signature)
	if calleeType == nil || !calleeType.Variadic() || calleeType.Params().Len() != 1 ||
		!types.Identical(calleeType.Params().At(0).Type(), input.Type()) || calleeType.Results().Len() != 1 ||
		!types.Identical(calleeType.Results().At(0).Type(), q.layout.record) {
		return nil
	}
	u := &preparedMarkerMapOfUnit{
		root: root, bind: decl, input: factory.Args[0], owner: owner, active:active,
		external: p, provider: q, layout: q.layout, factory: src,
		reads: map[*ast.CallExpr]*types.Func{},
	}
	read := func(x ast.Expr, method *types.Func, arg *types.Var) bool {
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		want := 0
		if arg != nil {
			want = 1
		}
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != want {
			return false
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil || listIdent(p.Info, sel.X) != owner || arg != nil && listIdent(p.Info, call.Args[0]) != arg {
			return false
		}
		pick := p.Info.Selections[sel]
		if pick == nil || pick.Kind() != types.MethodVal || pick.Indirect() || len(pick.Index()) != 1 ||
			!types.Identical(pick.Recv(), owner.Type()) {
			return false
		}
		actual, _ := pick.Obj().(*types.Func)
		if actual == nil || actual.Origin() != method.Origin() {
			return false
		}
		u.reads[call] = method
		return true
	}
	length := func(x ast.Expr) bool {
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
			return false
		}
		id, direct := call.Fun.(*ast.Ident)
		return direct && p.Info.Uses[id] == types.Universe.Lookup("len") &&
			markerMapUnitRowField(p, call.Args[0], row, input)
	}
	failure := func(block *ast.BlockStmt, args int) *ast.CallExpr {
		if block == nil || len(block.List) != 1 {
			return nil
		}
		call := closedMarkerMapExprCall(block.List[0])
		if !markerMapUnitTestCall(p, call, active, "Fatalf") || len(call.Args) != args+1 {
			return nil
		}
		format := p.Info.Types[ast.Unparen(call.Args[0])].Value
		if format == nil || format.Kind() != constant.String {
			return nil
		}
		return call
	}
	ifs, _ := cb.Body.List[1].(*ast.IfStmt)
	if ifs == nil || ifs.Init != nil || ifs.Else != nil {
		return nil
	}
	cmp, _ := ast.Unparen(ifs.Cond).(*ast.BinaryExpr)
	wrongSize := failure(ifs.Body, 2)
	if cmp == nil || cmp.Op != token.NEQ || !length(cmp.X) || !read(cmp.Y, size, nil) || wrongSize == nil ||
		!length(wrongSize.Args[1]) || !read(wrongSize.Args[2], size, nil) {
		return nil
	}
	items, _ := cb.Body.List[2].(*ast.RangeStmt)
	item := markerMapUnitRange(p, items)
	if item == nil || !types.Identical(item.Type(), q.layout.key) || len(items.Body.List) != 1 ||
		!markerMapUnitRowField(p, items.X, row, input) {
		return nil
	}
	miss, _ := items.Body.List[0].(*ast.IfStmt)
	if miss == nil || miss.Init != nil || miss.Else != nil {
		return nil
	}
	not, _ := ast.Unparen(miss.Cond).(*ast.UnaryExpr)
	wrongMembership := failure(miss.Body, 1)
	if not == nil || not.Op != token.NOT || !read(not.X, contains, item) || wrongMembership == nil ||
		listIdent(p.Info, wrongMembership.Args[1]) != item {
		return nil
	}
	return u
}

// Exact selected synchronous subtest operations. Only its active typed
// handle, original body and prepared provider lend these names. No
// ordinary caller or equivalent-looking package receives the ticket.
func (u *preparedMarkerMapOfUnit) markerPrefix(e Emitter) string {
	if u == nil || !e.test || e.p != u.external || u.provider == nil || u.layout == nil ||
		u.active==nil||!e.testHandles[u.active]||
		e.c == nil || e.c.markerExample != u.provider {
		return ""
	}
	return "crate::" + packageName(u.provider.owner.ImportPath) + "::"
}

func (u *preparedMarkerMapOfUnit) emitBinding(e Emitter, a *ast.AssignStmt) string {
	ns := u.markerPrefix(e)
	if ns == "" || a != u.bind {
		return ""
	}
	slot := e.object(u.owner, u.owner.Name())
	input := e.eval(u.input, types.NewSlice(u.layout.key))
	return "let " + slot + " = " + ns + name(u.factory.Name()) + "_closed(" + input + ");\n"
}

func (u *preparedMarkerMapOfUnit) emitRead(e Emitter, call *ast.CallExpr) string {
	ns := u.markerPrefix(e)
	if ns == "" || u.reads[call] == nil {
		return ""
	}
	symbol := u.reads[call]
	args := e.object(u.owner, u.owner.Name()) + ".clone()"
	if len(call.Args) == 1 {
		args += ", " + e.eval(call.Args[0], u.layout.key)
	}
	return ns + u.layout.symbol + "::" + name(symbol.Name()) + "(" + args + ")"
}
