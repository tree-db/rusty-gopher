package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

type stockCopyDispatch uint8

const (
	stockCopyPlain stockCopyDispatch = iota + 1
	stockCopyReadFrom
	stockCopyWriteTo
	stockCopyPlainLimited
	stockCopyReadFromLimited
	stockCopyWriterToPriority
	stockCopyValueErrors
	stockCopyInvalidCount
)

func (v stockCopyDispatch) String() string {
	switch v {
	case stockCopyPlain:
		return "plain"
	case stockCopyReadFrom:
		return "reader-from"
	case stockCopyWriteTo:
		return "writer-to"
	case stockCopyPlainLimited:
		return "plain-limited"
	case stockCopyReadFromLimited:
		return "reader-from-limited"
	case stockCopyWriterToPriority:
		return "writer-to-priority"
	case stockCopyValueErrors:
		return "value-error-precedence"
	case stockCopyInvalidCount:
		return "value-invalid-write-count"
	}
	return ""
}

type stockCopyOwner struct {
	local *types.Var
	decl *ast.AssignStmt
	allocate *ast.CallExpr
	projection *ast.TypeSpec
}

type stockCopyUnit struct {
	mode stockCopyDispatch
	operation *types.Func
	call, writeText, inspectText *ast.CallExpr
	dest, source stockCopyOwner
	projections map[*ast.TypeSpec]bool
	limited map[*ast.CallExpr]stockLimitedCopySite
	limitedReads map[*ast.CallExpr]bool
	writerToObserver *stockObservedWriterTo
	valuePair *stockCopyValuePair
	invalidCount *stockCopyInvalidCountUnit
}

func stockCopyIdent(info *types.Info, expr ast.Expr, define bool) types.Object {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	if id == nil {
		return nil
	}
	if define {
		return info.Defs[id]
	}
	return info.Uses[id]
}

func stockCopyCall(expr ast.Expr) *ast.CallExpr {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	return call
}

func stockCopyInit(info *types.Info, stmt ast.Stmt) (*types.Var, *ast.CallExpr) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	local, _ := stockCopyIdent(info, a.Lhs[0], true).(*types.Var)
	return local, stockCopyCall(a.Rhs[0])
}

func stockCopyIface(pkg *types.Package, name string) *types.Interface {
	t, _ := pkg.Scope().Lookup(name).(*types.TypeName)
	if t == nil || t.IsAlias() {
		return nil
	}
	i, _ := t.Type().Underlying().(*types.Interface)
	return i
}

// A private wrapper around one value Buffer may project its promoted methods
// only when the checked Go method set says exactly which optional interface
// exists. In particular, the conflicting anonymous fields hide the methods;
// the zero interface fields are never read or dynamically reconstructed.
func stockCopyBufferOwner(p *Package, f *ast.File, stmt ast.Stmt,
	buffer *types.Named, ioPkg *types.Package,
) stockCopyOwner {
	var miss stockCopyOwner
	decl, _ := stmt.(*ast.AssignStmt)
	v, call := stockCopyInit(p.Info, stmt)
	if decl == nil || v == nil || call == nil || call.Ellipsis.IsValid() ||
		len(call.Args) != 1 || stockCopyIdent(p.Info, call.Fun, false) != types.Universe.Lookup("new") ||
		!p.Info.Types[call.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(call), v.Type()) {
		return miss
	}
	ptr, _ := types.Unalias(v.Type()).(*types.Pointer)
	if ptr == nil || !types.Identical(ptr.Elem(), p.Info.TypeOf(call.Args[0])) {
		return miss
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil {
		return miss
	}
	out := stockCopyOwner{local: v, decl: decl, allocate: call}
	if n == buffer {
		return out
	}
	s, _ := n.Underlying().(*types.Struct)
	if n.Obj().Pkg() != p.Type || n.NumMethods() != 0 || n.TypeParams().Len() != 0 ||
		s == nil || s.NumFields() != 3 {
		return miss
	}
	stockReaderFrom := ioPkg.Scope().Lookup("ReaderFrom")
	stockWriterTo := ioPkg.Scope().Lookup("WriterTo")
	if stockReaderFrom == nil || stockWriterTo == nil {
		return miss
	}
	at := -1
	count := map[string]int{}
	for i := 0; i < s.NumFields(); i++ {
		field := s.Field(i)
		if !field.Embedded() || s.Tag(i) != "" {
			return miss
		}
		switch {
		case types.Identical(field.Type(), buffer):
			count["Buffer"]++
			at = i
		case types.Identical(field.Type(), stockReaderFrom.Type()):
			count["ReaderFrom"]++
		case types.Identical(field.Type(), stockWriterTo.Type()):
			count["WriterTo"]++
		default:
			return miss
		}
	}
	if at < 0 || count["Buffer"] != 1 || count["ReaderFrom"] != 1 || count["WriterTo"] != 1 {
		return miss
	}
	promoted := types.NewMethodSet(ptr)
	original := types.NewMethodSet(types.NewPointer(buffer))
	for _, name := range []string{"Read", "Write", "WriteString", "String"} {
		x, y := promoted.Lookup(nil, name), original.Lookup(nil, name)
		if x == nil || y == nil || x.Obj() != y.Obj() || len(x.Index()) != 2 || x.Index()[0] != at {
			return miss
		}
	}
	if promoted.Lookup(nil, "ReadFrom") != nil || promoted.Lookup(nil, "WriteTo") != nil {
		return miss
	}

	for _, d := range f.Decls {
		g, _ := d.(*ast.GenDecl)
		if g == nil || g.Tok != token.TYPE || len(g.Specs) != 1 {
			continue
		}
		spec, _ := g.Specs[0].(*ast.TypeSpec)
		if spec != nil && !spec.Assign.IsValid() && p.Info.Defs[spec.Name] == n.Obj() {
			out.projection = spec
			return out
		}
	}
	return miss
}

func stockCopyMethod(info *types.Info, n *ast.CallExpr, local *types.Var, buffer *types.Named, name string) *ast.SelectorExpr {
	if n == nil || n.Ellipsis.IsValid() {
		return nil
	}
	s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if s == nil || stockCopyIdent(info, s.X, false) != local {
		return nil
	}
	m := info.Selections[s]
	want := types.NewMethodSet(types.NewPointer(buffer)).Lookup(nil, name)
	if m == nil || m.Kind() != types.MethodVal || want == nil || m.Obj() != want.Obj() {
		return nil
	}
	return s
}

func stockCopyExpression(s ast.Stmt) *ast.CallExpr {
	stmt, _ := s.(*ast.ExprStmt)
	if stmt == nil {
		return nil
	}
	return stockCopyCall(stmt.X)
}

func stockCopyScratch(info *types.Info, expr ast.Expr) bool {
	if stockCopyIdent(info, expr, false) == types.Universe.Lookup("nil") {
		return true
	}
	if !goBytes(info.TypeOf(expr)) {
		return false
	}
	m := stockCopyCall(expr)
	if m == nil || len(m.Args) != 2 || m.Ellipsis.IsValid() ||
		stockCopyIdent(info, m.Fun, false) != types.Universe.Lookup("make") ||
		!info.Types[m.Args[0]].IsType() {
		return false
	}
	value := info.Types[m.Args[1]].Value
	if value == nil || value.Kind() != constant.Int {
		return false
	}
	n, fits := constant.Int64Val(value)
	return fits && n > 0 && n <= 32*1024
}

func planStockExternalCopy(p *Package, ioPkg, bytesPkg *types.Package, root *ast.FuncDecl, f *ast.File) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || root == nil || f == nil || ioPkg == nil || bytesPkg == nil ||
		ioPkg.Path() != "io" || bytesPkg.Path() != "bytes" || exactStockDotOwner(p, f, ioPkg) == nil ||
		root.Recv != nil || root.Body == nil || len(root.Body.List) != 5 {
		return nil
	}
	owner, _ := p.Info.Defs[root.Name].(*types.Func)
	if owner == nil || owner.Pkg() != p.Type {
		return nil
	}
	sig, _ := owner.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		!standardTestT(sig.Params().At(0).Type()) || sig.Results().Len() != 0 {
		return nil
	}
	i := p.Info
	b := root.Body.List
	bufferType := bytesPkg.Scope().Lookup("Buffer")
	if bufferType == nil {
		return nil
	}
	buffer, _ := bufferType.Type().(*types.Named)
	if buffer == nil {
		return nil
	}
	source := stockCopyBufferOwner(p, f, b[0], buffer, ioPkg)
	dest := stockCopyBufferOwner(p, f, b[1], buffer, ioPkg)
	if source.local == nil || dest.local == nil || source.local == dest.local ||
		source.decl == dest.decl || source.allocate == dest.allocate {
		return nil
	}
	reader, writer := stockCopyIface(ioPkg, "Reader"), stockCopyIface(ioPkg, "Writer")
	writerTo, readerFrom := stockCopyIface(ioPkg, "WriterTo"), stockCopyIface(ioPkg, "ReaderFrom")
	if reader == nil || writer == nil || writerTo == nil || readerFrom == nil ||
		!types.Implements(source.local.Type(), reader) || !types.Implements(dest.local.Type(), writer) {
		return nil
	}

	write := stockCopyExpression(b[2])
	writeSel := stockCopyMethod(i, write, source.local, buffer, "WriteString")
	if writeSel == nil || len(write.Args) != 1 {
		return nil
	}
	text := i.Types[write.Args[0]].Value
	if text == nil || text.Kind() != constant.String {
		return nil
	}
	move := stockCopyExpression(b[3])
	if move == nil || move.Ellipsis.IsValid() || len(move.Args) < 2 ||
		stockCopyIdent(i, move.Args[0], false) != dest.local || stockCopyIdent(i, move.Args[1], false) != source.local {
		return nil
	}
	copyFn, _ := stockCopyIdent(i, move.Fun, false).(*types.Func)
	if copyFn == nil || copyFn.Pkg() != ioPkg {
		return nil
	}
	switch {
	case copyFn == ioPkg.Scope().Lookup("Copy") && len(move.Args) == 2:
	case copyFn == ioPkg.Scope().Lookup("CopyBuffer") && len(move.Args) == 3 && stockCopyScratch(i, move.Args[2]):
	default:
		return nil
	}

	failure, _ := b[4].(*ast.IfStmt)
	if failure == nil || failure.Init != nil || failure.Else != nil || failure.Body == nil ||
		len(failure.Body.List) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(failure.Cond).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.NEQ {
		return nil
	}
	read := stockCopyCall(cmp.X)
	readSel := stockCopyMethod(i, read, dest.local, buffer, "String")
	want := i.Types[cmp.Y].Value
	if readSel == nil || len(read.Args) != 0 || want == nil || want.Kind() != constant.String ||
		constant.StringVal(want) != constant.StringVal(text) {
		return nil
	}
	diagnostic := stockCopyExpression(failure.Body.List[0])
	if diagnostic == nil || diagnostic.Ellipsis.IsValid() || len(diagnostic.Args) != 1 {
		return nil
	}
	sel, _ := ast.Unparen(diagnostic.Fun).(*ast.SelectorExpr)
	if sel == nil || stockCopyIdent(i, sel.X, false) != sig.Params().At(0) {
		return nil
	}
	selection := i.Selections[sel]
	errorf := types.NewMethodSet(sig.Params().At(0).Type()).Lookup(nil, "Errorf")
	if selection == nil || errorf == nil || selection.Kind() != types.MethodVal ||
		!slices.Equal(selection.Index(), errorf.Index()) || selection.Obj() != errorf.Obj() {
		return nil
	}
	msg := i.Types[diagnostic.Args[0]].Value
	if msg == nil || msg.Kind() != constant.String {
		return nil
	}
	uses := map[*ast.Ident]bool{}
	for _, x := range []ast.Expr{writeSel.X, move.Args[0], move.Args[1], readSel.X} {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		uses[id] = true
	}
	for node := range ast.Preorder(root.Body) {
		if x, ok := node.(*ast.Ident); ok {
			o := i.Uses[x]
			if (o == dest.local || o == source.local) && !uses[x] {
				return nil
			}
		}
	}

	q := &stockCopyUnit{
		mode: stockCopyPlain, operation: copyFn, call: move, writeText: write, inspectText: read,
		dest: dest, source: source, projections: make(map[*ast.TypeSpec]bool),
	}
	for _, endpoint := range [2]stockCopyOwner{dest, source} {
		if endpoint.projection != nil {
			q.projections[endpoint.projection] = true
		}
	}
	// Go copyBuffer prefers the source's WriterTo even if the destination
	// also implements ReaderFrom. Erase only the proven hidden interfaces.
	if types.Implements(source.local.Type(), writerTo) {
		q.mode = stockCopyWriteTo
	} else if types.Implements(dest.local.Type(), readerFrom) {
		q.mode = stockCopyReadFrom
	}
	return &stockExternalReadWriterPlan{pkg: p, owner: ioPkg, unit: root, copyUnit: q}
}

func (e Emitter) defineStockExternalCopyBuffer(n *ast.AssignStmt) string {
	s := e.c.stockExternalUnit
	if s == nil || s.pkg != e.p || s.copyUnit == nil || !e.test || e.genericName != "" {
		return ""
	}
	if invalid := s.copyUnit.invalidCount; invalid != nil {
		src := e.object(s.copyUnit.source.local, s.copyUnit.source.local.Name())
		switch n {
		case s.copyUnit.source.decl:
			e.markStreamIO(byteBuffer)
			return "let mut " + src + " = crate::go_io::BytesBuffer::new();\n"
		case invalid.rebind:
			e.markStreamIO(byteBuffer)
			return src + " = crate::go_io::BytesBuffer::new();\n"
		}
		return ""
	}
	for _, owner := range [2]stockCopyOwner{s.copyUnit.dest, s.copyUnit.source} {
		if n == owner.decl {
			e.markStreamIO(byteBuffer)
			if observer := s.copyUnit.writerToObserver; observer != nil && owner.local == s.copyUnit.source.local {
				return "let " + e.object(owner.local, owner.local.Name()) + " = " + name(observer.owner.Obj().Name()) +
					" { " + name(observer.buffer.Name()) + ": crate::go_io::BytesBuffer::new(), " +
					name(observer.observed.Name()) + ": std::cell::Cell::new(false) };\n"
			}
			return "let " + e.object(owner.local, owner.local.Name()) + " = crate::go_io::BytesBuffer::new();\n"
		}
	}
	return ""
}

func (e Emitter) stockExternalCopyCall(n *ast.CallExpr, q *stockCopyUnit) (string, bool) {
	if !e.test || e.genericName != "" {
		e.reject(n, "checked external native Copy requires the original test body")
	}
	if q.valuePair != nil {
		return e.emitStockCopyValueErrors(n, q)
	}
	if q.invalidCount != nil {
		return e.emitStockCopyInvalidCount(n, q)
	}
	src := e.object(q.source.local, q.source.local.Name())
	dst := e.object(q.dest.local, q.dest.local.Name())
	if site, ok := q.limited[n]; ok {
		return e.emitStockLimitedCopy(n, q, site, src, dst), true
	}
	if q.limitedReads[n] {
		e.markStreamIO(byteBuffer)
		return dst + ".string()", true
	}
	switch n {
	case q.writeText:
		e.markStreamIO(byteBuffer)
		if observer := q.writerToObserver; observer != nil {
			src += "." + name(observer.buffer.Name())
		}
		return src + ".write_copy_text(" + e.eval(n.Args[0], types.Typ[types.String]) + ")", true
	case q.inspectText:
		e.markStreamIO(byteBuffer)
		return dst + ".string()", true
	case q.call:
		if stockCopyIdent(e.p.Info, n.Fun, false) != q.operation {
			e.reject(n, "checked native Copy lost the exact dot-import object")
		}
		e.markStreamIO(byteBuffer)
		e.markStreamIO(streamReader)
		e.markStreamIO(streamWriter)
		e.c.usesShortWrite = true
		if observer := q.writerToObserver; observer != nil {
			return src + "." + name(observer.method.Name.Name) + "(&" + dst + ")", true
		}
		scratch := "crate::go_slice::Slice::<u8>::default()"
		if len(n.Args) == 3 {
			scratch = e.eval(n.Args[2], types.NewSlice(types.Typ[types.Uint8]))
		}
		switch q.mode {
		case stockCopyPlain:
			e.c.usesPlainCopy = e.c.usesPlainCopy || q.operation.Name() == "Copy"
			e.c.usesCopyBuffer = e.c.usesCopyBuffer || q.operation.Name() == "CopyBuffer"
			return "crate::go_io::copy_buffer(" + dst + ".as_writer(), " + src + ".as_reader(), " + scratch + ")", true
		case stockCopyReadFrom, stockCopyWriteTo:
			// Preserve explicit scratch evaluation even when the chosen
			// stock interface bypasses the ordinary byte-copy loop.
			method := "read_from_private_copy_source"
			receiver, arg := dst, src
			if q.mode == stockCopyWriteTo {
				method, receiver, arg = "write_to_private_copy_dest", src, dst
			}
			return "{ let _g_scratch = " + scratch + "; " + receiver + "." + method + "(&" + arg + ") }", true
		}
		e.reject(n, "checked native Copy lost its typed optional dispatch")
	}
	return "", false
}

func (c *Compiler) appendStockExternalCopy(rt []byte, provided []string) ([]byte, []string) {
	r := c.stockExternalUnit
	if r == nil || r.copyUnit == nil {
		return rt, provided
	}
	if r.copyUnit.valuePair != nil {
		if c.usesErrorValues() || !c.stockRegularReadIO || !pinnedStockCopyTextErrors(c.root) {
			fail("stdlib-profile", "stock external value-endpoint Copy requires pinned errors.New and native error identity")
		}
		return rt, append(provided, "stock external io.Copy (retained value Reader and Writer methods)")
	}
	if c.usesByteBufferViews || c.usesErrorValues() || !c.stockRegularReadIO {
		fail("stdlib-profile", "stock external Copy needs two closed private buffers")
	}
	rt = append(rt, stockExternalCopyRuntime...)
	if r.copyUnit.invalidCount != nil {
		if !pinnedStockCopyTextErrors(c.root) {
			fail("stdlib-profile", "stock external invalid-count Copy requires pinned errors.New and native error identity")
		}
		return append(rt, stockExternalInvalidWriteRuntime...), append(provided, "stock external io.Copy (live invalid-count Writer and sentinel)")
	}
	if c.stockLimitedCopyNeeded() {
		return append(rt, stockExternalLimitedCopyRuntime...), append(provided, "stock external io.CopyN and LimitedReader ("+r.copyUnit.mode.String()+")")
	}
	return rt, append(provided, "stock external io."+r.copyUnit.operation.Name()+" ("+r.copyUnit.mode.String()+")")
}

const stockExternalCopyRuntime = `
impl BytesBuffer {
    pub(crate) fn write_copy_text(&self, text: Str) -> WriteResult {
        self.write(Slice::literal(text.bytes().to_vec()))
    }

    // Both endpoint payloads are distinct private stock buffers. The
    // admitted source may only execute stock Buffer.Read: no foreign
    // Reader, backing Slice or capacity observer can see this spare view.
    pub(crate) fn read_from_private_copy_source(&self, src: &BytesBuffer) -> (i64, GError) {
        self.read_from_private_copy_read(|buffer| src.read(buffer))
    }

    fn read_from_private_copy_read(&self, mut read_source: impl FnMut(Slice<u8>) -> ReadResult) -> (i64, GError) {
        const MIN_READ: usize = 512;
        let mut total = 0i64;
        loop {
            let spare = self.0.with_mut(|dst| {
                if dst.off == dst.data.len() {
                    dst.data.clear();
                    dst.off = 0;
                }
                dst.data.reserve(MIN_READ);
                dst.data.capacity() - dst.data.len()
            });
            let window = Slice::make(spare, None);
            let (read, error) = read_source(window.clone());
            assert!(read >= 0 && (read as usize) <= spare, "invalid Buffer.Read count");
            if read > 0 {
                let (wrote, status) = self.write(window.view(Some(0), Some(read as usize), None));
                debug_assert!(wrote == read && status.is_none());
                total = total.wrapping_add(read);
            }
            if error.is_some() {
                return (total, if is_eof(&error) { None } else { error });
            }
        }
    }

    // Go Buffer.WriteTo makes a single Write of its unread bytes, then
    // resets the live source on success. Retain that behavior without
    // holding a source borrow across even this proved concrete call.
    pub(crate) fn write_to_private_copy_dest(&self, dst: &BytesBuffer) -> (i64, GError) {
        let unread = self.0.with(|src| src.data[src.off..].to_vec());
        let wanted = unread.len() as i64;
        let n = if wanted == 0 {
            0
        } else {
            let (n, status) = dst.write(Slice::literal(unread));
            assert!(n >= 0 && n <= wanted, "bytes.Buffer: invalid Write count");
            self.0.with_mut(|src| src.off += n as usize);
            if status.is_some() {
                return (n, status);
            }
            if n != wanted {
                return (n, short_write());
            }
            n
        };
        self.0.with_mut(|src| {
            src.data.clear();
            src.off = 0;
        });
        (n, None)
    }
}
`

func (c *Compiler) stockExternalCopyProjection(p *Package, spec *ast.TypeSpec) bool {
	q := c.stockExternalUnit
	return q != nil && q.pkg == p && q.copyUnit != nil && q.copyUnit.projections[spec]
}

const stockExternalInvalidWriteRuntime = `
pub(crate) fn stock_external_copy_invalid_write() -> GError {
    INVALID_WRITE.with(|e| Some(e.clone()))
}
`
