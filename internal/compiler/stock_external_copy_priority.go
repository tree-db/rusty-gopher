package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

type stockObservedWriterTo struct {
	owner *types.Named
	projection *ast.TypeSpec
	method *ast.FuncDecl
	buffer, observed *types.Var
	flagRead *ast.SelectorExpr
}

// This private adapter retains exactly one original pointer method on a
// fresh concrete source with one embedded stock Buffer and an ordinary
// Boolean field. It does not grant generic WriterTo wrappers, mutable
// method-valued captures, copies or additional record representations.
func stockObservedWriterToOwner(p *Package, f *ast.File, ioPkg *types.Package, buffer *types.Named,
	local *types.Var,
) *stockObservedWriterTo {
	if local == nil {
		return nil
	}
	ptr, _ := types.Unalias(local.Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Parent() != p.Type.Scope() ||
		n.NumMethods() != 1 || n.TypeParams().Len() != 0 {
		return nil
	}
	record, _ := n.Underlying().(*types.Struct)
	if record == nil || record.NumFields() != 2 || record.Tag(0) != "" || record.Tag(1) != "" {
		return nil
	}
	embed, flag := record.Field(0), record.Field(1)
	if !embed.Embedded() || !types.Identical(embed.Type(), buffer) || flag.Embedded() ||
		flag.Exported() || !types.Identical(flag.Type(), types.Typ[types.Bool]) {
		return nil
	}
	fn := n.Method(0)
	sig, _ := fn.Type().(*types.Signature)
	writer := stockCopyIface(ioPkg, "Writer")
	writerName, _ := ioPkg.Scope().Lookup("Writer").(*types.TypeName)
	writerTo := stockCopyIface(ioPkg, "WriterTo")
	if writer == nil || writerName == nil || writerTo == nil || fn.Name() != "WriteTo" || sig == nil ||
		sig.Recv() == nil || !types.Identical(sig.Recv().Type(), local.Type()) || sig.Variadic() ||
		sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), writerName.Type()) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int64]) ||
		!goError(sig.Results().At(1).Type()) || !types.Implements(local.Type(), writerTo) {
		return nil
	}
	var spec *ast.TypeSpec
	var method *ast.FuncDecl
	for _, d := range f.Decls {
		switch decl := d.(type) {
		case *ast.GenDecl:
			if decl.Tok == token.TYPE && len(decl.Specs) == 1 {
				want, _ := decl.Specs[0].(*ast.TypeSpec)
				if want != nil && !want.Assign.IsValid() && p.Info.Defs[want.Name] == n.Obj() {
					spec = want
				}
			}
		case *ast.FuncDecl:
			if p.Info.Defs[decl.Name] == fn {
				method = decl
			}
		}
	}
	if spec == nil || method == nil || method.Body == nil || len(method.Body.List) != 2 {
		return nil
	}
	assign, _ := method.Body.List[0].(*ast.AssignStmt)
	ret, _ := method.Body.List[1].(*ast.ReturnStmt)
	if assign == nil || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 ||
		ret == nil || len(ret.Results) != 1 {
		return nil
	}
	set, _ := ast.Unparen(assign.Lhs[0]).(*ast.SelectorExpr)
	truth := p.Info.Types[assign.Rhs[0]].Value
	if !stockObservedWriterToField(p.Info, set, sig.Recv(), flag) ||
		truth == nil || truth.Kind() != constant.Bool || !constant.BoolVal(truth) {
		return nil
	}
	call := stockCopyCall(ret.Results[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		stockCopyIdent(p.Info, call.Args[0], false) != sig.Params().At(0) {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil
	}
	embedded, _ := ast.Unparen(sel.X).(*ast.SelectorExpr)
	got, want := p.Info.Selections[sel], types.NewMethodSet(types.NewPointer(buffer)).Lookup(nil, "WriteTo")
	if !stockObservedWriterToField(p.Info, embedded, sig.Recv(), embed) ||
		got == nil || want == nil || got.Kind() != types.MethodVal || got.Obj() != want.Obj() ||
		len(got.Index()) != 1 {
		return nil
	}
	return &stockObservedWriterTo{owner: n, projection: spec, method: method, buffer: embed, observed: flag}
}

func stockObservedWriterToField(info *types.Info, s *ast.SelectorExpr, receiver, field *types.Var) bool {
	if s == nil || stockCopyIdent(info, s.X, false) != receiver {
		return false
	}
	m := info.Selections[s]
	return m != nil && m.Kind() == types.FieldVal && len(m.Index()) == 1 && m.Obj() == field
}

func stockObserveCopyErrorf(info *types.Info, block *ast.BlockStmt, testingT *types.Var) bool {
	if block == nil || len(block.List) != 1 {
		return false
	}
	call := stockCopyExpression(block.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || stockCopyIdent(info, sel.X, false) != testingT {
		return false
	}
	got := info.Selections[sel]
	want := types.NewMethodSet(testingT.Type()).Lookup(nil, "Errorf")
	v := info.Types[call.Args[0]].Value
	return got != nil && want != nil && got.Kind() == types.MethodVal && got.Obj() == want.Obj() &&
		slices.Equal(got.Index(), want.Index()) && v != nil && v.Kind() == constant.String
}

func planStockExternalCopyPriority(p *Package, ioPkg, bytesPkg *types.Package,
	unit *ast.FuncDecl, f *ast.File,
) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || ioPkg == nil || bytesPkg == nil || unit == nil || f == nil ||
		ioPkg.Path() != "io" || bytesPkg.Path() != "bytes" || exactStockDotOwner(p, f, ioPkg) == nil ||
		unit.Recv != nil || unit.Body == nil || len(unit.Body.List) != 5 {
		return nil
	}
	info, body := p.Info, unit.Body.List
	owner, _ := info.Defs[unit.Name].(*types.Func)
	bufferName, _ := bytesPkg.Scope().Lookup("Buffer").(*types.TypeName)
	if owner == nil || owner.Pkg() != p.Type || bufferName == nil || bufferName.IsAlias() {
		return nil
	}
	buffer, _ := bufferName.Type().(*types.Named)
	sig, _ := owner.Type().(*types.Signature)
	if buffer == nil || sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || !standardTestT(sig.Params().At(0).Type()) || sig.Results().Len() != 0 {
		return nil
	}
	src, allocate := stockCopyInit(info, body[0])
	m, _ := body[0].(*ast.AssignStmt)
	dst := stockCopyBufferOwner(p, f, body[1], buffer, ioPkg)
	readerFrom := stockCopyIface(ioPkg, "ReaderFrom")
	if src == nil || allocate == nil || m == nil || dst.local == nil ||
		dst.projection != nil || src == dst.local || readerFrom == nil ||
		!types.Implements(dst.local.Type(), readerFrom) ||
		allocate.Ellipsis.IsValid() || len(allocate.Args) != 1 ||
		stockCopyIdent(info, allocate.Fun, false) != types.Universe.Lookup("new") ||
		!info.Types[allocate.Args[0]].IsType() {
		return nil
	}
	producer := stockObservedWriterToOwner(p, f, ioPkg, buffer, src)
	if producer == nil || !types.Identical(info.TypeOf(allocate), src.Type()) ||
		!types.Identical(info.TypeOf(allocate.Args[0]), producer.owner) {
		return nil
	}
	seed := stockCopyExpression(body[2])
	write := stockCopyMethod(info, seed, src, buffer, "WriteString")
	if write == nil || len(seed.Args) != 1 {
		return nil
	}
	text := info.Types[seed.Args[0]].Value
	copyAt := stockCopyExpression(body[3])
	op, _ := ioPkg.Scope().Lookup("Copy").(*types.Func)
	if text == nil || text.Kind() != constant.String || copyAt == nil || copyAt.Ellipsis.IsValid() ||
		len(copyAt.Args) != 2 || op == nil || stockCopyIdent(info, copyAt.Fun, false) != op ||
		stockCopyIdent(info, copyAt.Args[0], false) != dst.local || stockCopyIdent(info, copyAt.Args[1], false) != src {
		return nil
	}
	value, _ := body[4].(*ast.IfStmt)
	if value == nil || value.Init != nil || !stockObserveCopyErrorf(info, value.Body, sig.Params().At(0)) {
		return nil
	}
	flag, _ := value.Else.(*ast.IfStmt)
	if flag == nil || flag.Init != nil || flag.Else != nil ||
		!stockObserveCopyErrorf(info, flag.Body, sig.Params().At(0)) {
		return nil
	}
	cmp, _ := ast.Unparen(value.Cond).(*ast.BinaryExpr)
	not, _ := ast.Unparen(flag.Cond).(*ast.UnaryExpr)
	if cmp == nil || cmp.Op != token.NEQ || not == nil || not.Op != token.NOT {
		return nil
	}
	payload := stockCopyCall(cmp.X)
	check := stockCopyMethod(info, payload, dst.local, buffer, "String")
	want := info.Types[cmp.Y].Value
	seen, _ := ast.Unparen(not.X).(*ast.SelectorExpr)
	if check == nil || len(payload.Args) != 0 || want == nil || want.Kind() != constant.String ||
		constant.StringVal(want) != constant.StringVal(text) ||
		!stockObservedWriterToField(info, seen, src, producer.observed) {
		return nil
	}
	producer.flagRead = seen
	allowed := make(map[*ast.Ident]bool)
	for _, x := range []ast.Expr{write.X, copyAt.Args[0], copyAt.Args[1], check.X, seen.X} {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		allowed[id] = true
	}
	for n := range ast.Preorder(unit.Body) {
		if id, yes := n.(*ast.Ident); yes && (info.Uses[id] == src || info.Uses[id] == dst.local) && !allowed[id] {
			return nil
		}
	}
	q := &stockCopyUnit{
		mode: stockCopyWriterToPriority, operation: op, call: copyAt,
		writeText: seed, inspectText: payload,
		source: stockCopyOwner{local: src, decl: m, allocate: allocate, projection: producer.projection},
		dest: dst, projections: map[*ast.TypeSpec]bool{producer.projection: true},
		writerToObserver: producer,
	}
	return &stockExternalReadWriterPlan{pkg: p, owner: ioPkg, unit: unit, helper: producer.method, copyUnit: q}
}

func (e Emitter) stockWriterToObserver() *stockObservedWriterTo {
	s := e.c.stockExternalUnit
	if s == nil || s.pkg != e.p || s.copyUnit == nil || !e.test || e.genericName != "" {
		return nil
	}
	return s.copyUnit.writerToObserver
}

func (e Emitter) stockWriterToObserverDeclaration(n *ast.TypeSpec) string {
	p := e.stockWriterToObserver()
	if p == nil || p.projection != n {
		return ""
	}
	return "#[allow(non_camel_case_types)]\nstruct " + name(n.Name.Name) +
		" { " + name(p.buffer.Name()) + ": crate::go_io::BytesBuffer, " +
		name(p.observed.Name()) + ": std::cell::Cell<bool> }\n"
}

func (e Emitter) stockWriterToObserverMethod(n *ast.FuncDecl) string {
	p := e.stockWriterToObserver()
	if p == nil || p.method != n {
		return ""
	}
	e.markStreamIO(byteBuffer)
	return "impl " + name(p.owner.Obj().Name()) + " {\n    fn " + name(n.Name.Name) +
		"(&self, w: &crate::go_io::BytesBuffer) -> (i64, crate::go_io::GError) {\n" +
		"        self." + name(p.observed.Name()) + ".set(true);\n" +
		"        self." + name(p.buffer.Name()) + ".write_to_private_copy_dest(w)\n    }\n}\n"
}

func (e Emitter) stockWriterToObserverRead(n *ast.SelectorExpr) string {
	p := e.stockWriterToObserver()
	if p == nil || p.flagRead != n {
		return ""
	}
	v := e.c.stockExternalUnit.copyUnit.source.local
	return e.object(v, v.Name()) + "." + name(p.observed.Name()) + ".get()"
}
