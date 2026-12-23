package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

type stockLimitedCopySite struct {
	operation *types.Func
	limit ast.Expr
}

// Admit only a fresh concrete LimitedReader whose sole Reader and signed
// count come directly from the original two private-buffer owners. Its Read
// keeps the source's identity but must hide any source WriterTo method.
func stockLimitedCopyLiteral(p *Package, ioPkg *types.Package, x ast.Expr, source *types.Var) ast.Expr {
	addr, _ := ast.Unparen(x).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil
	}
	li, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	tn, _ := ioPkg.Scope().Lookup("LimitedReader").(*types.TypeName)
	if li == nil || tn == nil || tn.IsAlias() || len(li.Elts) != 2 ||
		!types.Identical(p.Info.TypeOf(li), tn.Type()) ||
		!types.Identical(p.Info.TypeOf(addr), types.NewPointer(tn.Type())) {
		return nil
	}
	typ, _ := tn.Type().Underlying().(*types.Struct)
	reader := stockCopyIface(ioPkg, "Reader")
	if typ == nil || typ.NumFields() != 2 || reader == nil ||
		!types.Identical(typ.Field(0).Type(), ioPkg.Scope().Lookup("Reader").Type()) ||
		!types.Identical(typ.Field(1).Type(), types.Typ[types.Int64]) ||
		!types.Implements(types.NewPointer(tn.Type()), reader) ||
		types.NewMethodSet(types.NewPointer(tn.Type())).Lookup(nil, "WriteTo") != nil {
		return nil
	}
	r, _ := li.Elts[0].(*ast.KeyValueExpr)
	n, _ := li.Elts[1].(*ast.KeyValueExpr)
	if r == nil || n == nil || stockCopyIdent(p.Info, r.Key, false) != typ.Field(0) ||
		stockCopyIdent(p.Info, n.Key, false) != typ.Field(1) ||
		stockCopyIdent(p.Info, r.Value, false) != source {
		return nil
	}
	return n.Value
}

func stockLimitedCopyCount(info *types.Info, x ast.Expr) bool {
	v := info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	_, fits := constant.Int64Val(v)
	return fits
}

func stockLimitedCopyStep(p *Package, ioPkg *types.Package, stmt ast.Stmt,
	dst, src *types.Var,
) (*ast.CallExpr, stockLimitedCopySite, ast.Expr) {
	var miss stockLimitedCopySite
	call := stockCopyExpression(stmt)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) < 2 ||
		stockCopyIdent(p.Info, call.Args[0], false) != dst {
		return nil, miss, nil
	}
	op, _ := stockCopyIdent(p.Info, call.Fun, false).(*types.Func)
	if op == nil || op.Pkg() != ioPkg {
		return nil, miss, nil
	}
	var limit, read ast.Expr
	switch {
	case op == ioPkg.Scope().Lookup("CopyN") && len(call.Args) == 3:
		read, limit = call.Args[1], call.Args[2]
	case op == ioPkg.Scope().Lookup("Copy") && len(call.Args) == 2:
		limit = stockLimitedCopyLiteral(p, ioPkg, call.Args[1], src)
		if limit == nil {
			return nil, miss, nil
		}
		ptr := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
		li := ast.Unparen(ptr.X).(*ast.CompositeLit)
		read = li.Elts[0].(*ast.KeyValueExpr).Value
	default:
		return nil, miss, nil
	}
	if stockCopyIdent(p.Info, read, false) != src || !stockLimitedCopyCount(p.Info, limit) {
		return nil, miss, nil
	}
	return call, stockLimitedCopySite{operation: op, limit: limit}, read
}

func stockLimitedCopyAssertion(info *types.Info, stmt ast.Stmt, testingT, dest *types.Var,
	buffer *types.Named,
) (*ast.CallExpr, *ast.Ident) {
	f, _ := stmt.(*ast.IfStmt)
	if f == nil || f.Init != nil || f.Else != nil || f.Body == nil || len(f.Body.List) != 1 {
		return nil, nil
	}
	cmp, _ := ast.Unparen(f.Cond).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.NEQ {
		return nil, nil
	}
	read := stockCopyCall(cmp.X)
	sel := stockCopyMethod(info, read, dest, buffer, "String")
	want := info.Types[cmp.Y].Value
	if sel == nil || len(read.Args) != 0 || want == nil || want.Kind() != constant.String {
		return nil, nil
	}
	call := stockCopyExpression(f.Body.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil, nil
	}
	errSel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if errSel == nil || stockCopyIdent(info, errSel.X, false) != testingT {
		return nil, nil
	}
	got, wantErr := info.Selections[errSel], types.NewMethodSet(testingT.Type()).Lookup(nil, "Errorf")
	if got == nil || wantErr == nil || got.Kind() != types.MethodVal || got.Obj() != wantErr.Obj() ||
		!slices.Equal(got.Index(), wantErr.Index()) {
		return nil, nil
	}
	text := info.Types[call.Args[0]].Value
	if text == nil || text.Kind() != constant.String {
		return nil, nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	return read, id
}

func planStockExternalLimitedCopy(p *Package, ioPkg, bytesPkg *types.Package,
	root *ast.FuncDecl, f *ast.File,
) *stockExternalReadWriterPlan {
	if p == nil || p.Info == nil || root == nil || f == nil || ioPkg == nil || bytesPkg == nil ||
		ioPkg.Path() != "io" || bytesPkg.Path() != "bytes" || exactStockDotOwner(p, f, ioPkg) == nil ||
		root.Recv != nil || root.Body == nil || (len(root.Body.List) != 5 && len(root.Body.List) != 7) {
		return nil
	}
	owner, _ := p.Info.Defs[root.Name].(*types.Func)
	bufferName, _ := bytesPkg.Scope().Lookup("Buffer").(*types.TypeName)
	if owner == nil || owner.Pkg() != p.Type || bufferName == nil || bufferName.IsAlias() {
		return nil
	}
	sig, _ := owner.Type().(*types.Signature)
	buffer, _ := bufferName.Type().(*types.Named)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		!standardTestT(sig.Params().At(0).Type()) || sig.Results().Len() != 0 || buffer == nil {
		return nil
	}
	info, b := p.Info, root.Body.List
	source, dest := stockCopyBufferOwner(p, f, b[0], buffer, ioPkg), stockCopyBufferOwner(p, f, b[1], buffer, ioPkg)
	reader, writer := stockCopyIface(ioPkg, "Reader"), stockCopyIface(ioPkg, "Writer")
	readerFrom := stockCopyIface(ioPkg, "ReaderFrom")
	if source.local == nil || dest.local == nil || source.local == dest.local ||
		source.decl == dest.decl || source.allocate == dest.allocate || reader == nil || writer == nil ||
		readerFrom == nil || !types.Implements(source.local.Type(), reader) ||
		!types.Implements(dest.local.Type(), writer) {
		return nil
	}
	write := stockCopyExpression(b[2])
	writeSel := stockCopyMethod(info, write, source.local, buffer, "WriteString")
	if writeSel == nil || len(write.Args) != 1 {
		return nil
	}
	text := info.Types[write.Args[0]].Value
	if text == nil || text.Kind() != constant.String {
		return nil
	}
	q := &stockCopyUnit{
		mode: stockCopyPlainLimited, writeText: write, source: source, dest: dest,
		projections: make(map[*ast.TypeSpec]bool),
		limited: make(map[*ast.CallExpr]stockLimitedCopySite), limitedReads: make(map[*ast.CallExpr]bool),
	}
	if types.Implements(dest.local.Type(), readerFrom) {
		q.mode = stockCopyReadFromLimited
	}
	for _, end := range [2]stockCopyOwner{source, dest} {
		if end.projection != nil {
			q.projections[end.projection] = true
		}
	}
	sourceWrite, _ := ast.Unparen(writeSel.X).(*ast.Ident)
	actual := map[*ast.Ident]bool{sourceWrite: true}
	for k := 3; k < len(b); k += 2 {
		call, step, read := stockLimitedCopyStep(p, ioPkg, b[k], dest.local, source.local)
		observed, readDest := stockLimitedCopyAssertion(info, b[k+1], sig.Params().At(0), dest.local, buffer)
		if call == nil || observed == nil || readDest == nil {
			return nil
		}
		// With a ReaderFrom destination only CopyN is selected here. The
		// explicit LimitedReader literal is a plain Copy case.
		if q.mode == stockCopyReadFromLimited && step.operation.Name() != "CopyN" {
			return nil
		}
		// These exact original bodies select N once, or compare the explicit
		// bounded Copy and CopyN with distinct still-live assertions.
		if len(b) == 5 && step.operation.Name() != "CopyN" ||
			len(b) == 7 && (k == 3) != (step.operation.Name() == "Copy") {
			return nil
		}
		dst, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
		src, _ := ast.Unparen(read).(*ast.Ident)
		actual[dst], actual[src], actual[readDest] = true, true, true
		q.limited[call] = step
		q.limitedReads[observed] = true
	}
	for node := range ast.Preorder(root.Body) {
		if id, ok := node.(*ast.Ident); ok && (info.Uses[id] == source.local || info.Uses[id] == dest.local) && !actual[id] {
			return nil
		}
	}
	return &stockExternalReadWriterPlan{pkg: p, owner: ioPkg, unit: root, copyUnit: q}
}

func (e Emitter) emitStockLimitedCopy(n *ast.CallExpr, q *stockCopyUnit, r stockLimitedCopySite,
	source, dest string,
) string {
	if stockCopyIdent(e.p.Info, n.Fun, false) != r.operation {
		e.reject(n, "checked bounded Copy lost its exact stock dot-import object")
	}
	e.markStreamIO(byteBuffer)
	e.markStreamIO(streamReader)
	e.markStreamIO(streamWriter)
	e.c.usesShortWrite = true
	reader := source + ".as_reader()"
	count := e.eval(r.limit, types.Typ[types.Int64])
	if q.mode == stockCopyReadFromLimited {
		return dest + ".copy_n_from_private_limited_reader(" + reader + ", " + count + ")"
	}
	name := "copy_from_private_limited_reader"
	if r.operation.Name() == "CopyN" {
		name = "copy_n_from_private_limited_reader"
	}
	return "crate::go_io::" + name + "(" + dest + ".as_writer(), " + reader + ", " + count + ")"
}

func (c *Compiler) stockLimitedCopyNeeded() bool {
	return c.stockExternalUnit != nil && c.stockExternalUnit.copyUnit != nil &&
		len(c.stockExternalUnit.copyUnit.limited) != 0
}

const stockExternalLimitedCopyRuntime = `
struct PrivateLimitedReader {
    reader: Reader,
    remaining: std::cell::Cell<i64>,
}

impl PrivateLimitedReader {
    fn new(reader: Reader, remaining: i64) -> Self {
        Self { reader, remaining: std::cell::Cell::new(remaining) }
    }

    fn read(&self, buffer: Slice<u8>) -> ReadResult {
        let remaining = self.remaining.get();
        if remaining <= 0 {
            return (0, eof());
        }
        let window = if buffer.len() > remaining {
            buffer.view(Some(0), Some(remaining as usize), None)
        } else {
            buffer
        };
        let (n, error) = self.reader.read(window);
        self.remaining.set(self.remaining.get().wrapping_sub(n));
        (n, error)
    }
}

pub(crate) fn copy_from_private_limited_reader(dst: Writer, src: Reader, limit: i64) -> (i64, GError) {
    let reader = PrivateLimitedReader::new(src, limit);
    // io.copyBuffer uses a special default scratch length for the exact
    // LimitedReader. Other ordinary Copy paths keep their own decision.
    let scratch = Slice::make(limit.clamp(1, 32 * 1024) as usize, None);
    copy_buffer(dst, Reader::from_fn(move |buffer| reader.read(buffer)), scratch)
}

fn private_copy_n_result(result: (i64, GError), wanted: i64) -> (i64, GError) {
    let (n, error) = result;
    if n == wanted {
        (n, None)
    } else if n < wanted && error.is_none() {
        (n, eof())
    } else {
        (n, error)
    }
}

pub(crate) fn copy_n_from_private_limited_reader(dst: Writer, src: Reader, wanted: i64) -> (i64, GError) {
    private_copy_n_result(copy_from_private_limited_reader(dst, src, wanted), wanted)
}

impl BytesBuffer {
    pub(crate) fn copy_n_from_private_limited_reader(&self, src: Reader, wanted: i64) -> (i64, GError) {
        let reader = PrivateLimitedReader::new(src, wanted);
        private_copy_n_result(self.read_from_private_copy_read(|buffer| reader.read(buffer)), wanted)
    }
}
`
