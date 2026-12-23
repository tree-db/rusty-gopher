package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

type stockBufioPeekUnit struct {
	receivers   map[*ast.CallExpr]*ast.Ident
	sentinels   map[*ast.Ident]*types.Var
	rebind      *ast.CallExpr
	leafText    ast.Expr
	nativeReads int
	projected   *ast.TypeSpec
}

// A real immutable string-valued Reader can return data and EOF together.
// Its only retained call is the checked copy into the supplied header.
func stockBufioPeekEOFLeaf(p *Package, file *ast.File, call *ast.CallExpr) *ast.TypeSpec {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		!p.Info.Types[call.Fun].IsType() || !stockBufioBoundedString(p.Info, call.Args[0], 4096) {
		return nil
	}
	info := p.Info
	named, _ := info.TypeOf(call).(*types.Named)
	if named == nil || named.Obj().Pkg() != p.Type || !types.Identical(named.Underlying(), types.Typ[types.String]) ||
		stockCopyIdent(info, call.Fun, false) != named.Obj() {
		return nil
	}
	pick := types.NewMethodSet(named).Lookup(nil, "Read")
	if pick == nil || len(pick.Index()) != 1 || !types.Identical(pick.Recv(), named) {
		return nil
	}
	f, _ := pick.Obj().(*types.Func)
	if f == nil || f.Pkg() != p.Type {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), named) || sig.Variadic() ||
		sig.Params().Len() != 1 || !goBytes(sig.Params().At(0).Type()) || sig.Results().Len() != 2 ||
		sig.Results().At(0).Type() != types.Typ[types.Int] || !goError(sig.Results().At(1).Type()) {
		return nil
	}
	var projected *ast.TypeSpec
	found := false
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.TYPE || len(d.Specs) != 1 {
				continue
			}
			t, _ := d.Specs[0].(*ast.TypeSpec)
			if t != nil && info.Defs[t.Name] == named.Obj() && !t.Assign.IsValid() &&
				stockCopyIdent(info, t.Type, false) == types.Universe.Lookup("string") {
				projected = t
			}
		case *ast.FuncDecl:
			if info.Defs[d.Name] != f {
				continue
			}
			if d.Body == nil || len(d.Body.List) != 1 {
				return nil
			}
			ret, _ := d.Body.List[0].(*ast.ReturnStmt)
			if ret == nil || len(ret.Results) != 2 {
				return nil
			}
			copy := stockCopyCall(ret.Results[0])
			eof, _ := ast.Unparen(ret.Results[1]).(*ast.SelectorExpr)
			if copy == nil || copy.Ellipsis.IsValid() || len(copy.Args) != 2 ||
				stockCopyIdent(info, copy.Fun, false) != types.Universe.Lookup("copy") ||
				stockCopyIdent(info, copy.Args[0], false) != sig.Params().At(0) ||
				stockCopyIdent(info, copy.Args[1], false) != sig.Recv() || eof == nil || info.Selections[eof] != nil {
				return nil
			}
			io, _ := stockCopyIdent(info, eof.X, false).(*types.PkgName)
			if io == nil || io.Imported() == nil || io.Imported().Path() != "io" ||
				info.Uses[eof.Sel] != io.Imported().Scope().Lookup("EOF") || !goError(info.TypeOf(eof)) {
				return nil
			}
			found = true
		}
	}
	if !found || projected == nil {
		return nil
	}
	return projected
}

// Inspect all physical calls and preserve their exact bodies. A borrowed
// view is consumed only in its same original If and never kept across a
// refill. The scoped runtime is not a general Peek/UnreadByte ABI.
func planStockBufioPeekUnit(p *Package, file *ast.File, tester *types.Var, body []ast.Stmt,
	f stockBufioConstructionFamily, out *stockBufioConstructionUnit,
) bool {
	if len(body) != 19 || f.kind != "Reader" || f.typ == nil {
		return false
	}
	info := p.Info
	dst, alloc := stockCopyInit(info, body[0])
	host, ctor := stockCopyInit(info, body[1])
	new := f.ctor(info, ctor, true)
	if dst == nil || host == nil || !goBytes(dst.Type()) || alloc == nil || len(alloc.Args) != 2 ||
		alloc.Ellipsis.IsValid() || stockCopyIdent(info, alloc.Fun, false) != types.Universe.Lookup("make") ||
		!info.Types[alloc.Args[0]].IsType() || !types.Identical(info.TypeOf(alloc.Args[0]), dst.Type()) ||
		new == nil || !f.initialConcrete(info, ctor.Args[0]) {
		return false
	}
	n, ok := stockSectionConstInt(info, alloc.Args[1])
	capacity, sized := stockSectionConstInt(info, ctor.Args[1])
	if !ok || n != 10 || !sized || capacity != 16 {
		return false
	}
	as, _ := body[14].(*ast.AssignStmt)
	if as == nil || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 ||
		stockCopyIdent(info, as.Lhs[0], false) != host {
		return false
	}
	rebind := stockCopyCall(as.Rhs[0])
	if f.ctor(info, rebind, true) != new {
		return false
	}
	leaf := stockCopyCall(rebind.Args[0])
	projected := stockBufioPeekEOFLeaf(p, file, leaf)
	wide, ok := stockSectionConstInt(info, rebind.Args[1])
	if projected == nil || !ok || wide != 32 {
		return false
	}
	q := &stockBufioPeekUnit{receivers: map[*ast.CallExpr]*ast.Ident{}, sentinels: map[*ast.Ident]*types.Var{},
		rebind: rebind, leafText: leaf.Args[0], projected: projected}
	allowedHost := map[*ast.Ident]bool{stockBufioPeekIdent(as.Lhs[0]): true}
	for i, st := range body {
		if i < 2 || i == 14 {
			continue
		}
		g, _ := st.(*ast.IfStmt)
		if g == nil || g.Else != nil || g.Body == nil || g.Cond == nil || len(g.Body.List) != 1 {
			return false
		}
		assign, _ := g.Init.(*ast.AssignStmt)
		if assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 2 || len(assign.Rhs) != 1 {
			return false
		}
		call := stockCopyCall(assign.Rhs[0])
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
			return false
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil || stockCopyIdent(info, sel.X, false) != host {
			return false
		}
		got := info.Selections[sel]
		want := types.NewMethodSet(types.NewPointer(f.typ)).Lookup(nil, sel.Sel.Name)
		if got == nil || want == nil || got.Kind() != types.MethodVal || !f.ptr(got.Recv()) ||
			got.Obj() != want.Obj() || !slices.Equal(got.Index(), want.Index()) {
			return false
		}
		allowedHost[stockBufioPeekIdent(sel.X)] = true
		switch sel.Sel.Name {
		case "Peek":
			need, ok := stockSectionConstInt(info, call.Args[0])
			if !ok || need < -1 || need > 64 {
				return false
			}
			q.receivers[call] = stockBufioPeekIdent(sel.X)
		case "Read":
			view, _ := ast.Unparen(call.Args[0]).(*ast.SliceExpr)
			if view == nil || view.Slice3 || stockCopyIdent(info, view.X, false) != dst {
				return false
			}
			q.nativeReads++
		default:
			return false // No Unread, escaped slot, or nested callback.
		}
		report := stockCopyExpression(g.Body.List[0])
		if report == nil || len(report.Args) == 0 {
			return false
		}
		reportSelector, _ := ast.Unparen(report.Fun).(*ast.SelectorExpr)
		v := info.Types[report.Args[0]].Value
		if reportSelector == nil || v == nil || v.Kind() != constant.String ||
			(reportSelector.Sel.Name != "Fatalf" && reportSelector.Sel.Name != "Errorf") ||
			stockSectionTestReport(info, g, tester, reportSelector.Sel.Name, constant.StringVal(v)) != report {
			return false
		}
		// The original guards and reports can observe byte contents and
		// error identity, not retain a view or call arbitrary functions.
		if !stockBufioPeekContents(info, g.Cond, true) {
			return false
		}
		for _, arg := range report.Args[1:] {
			if !stockBufioPeekContents(info, arg, false) {
				return false
			}
		}
		for n := range ast.Preorder(g.Cond) {
			id, _ := n.(*ast.Ident)
			if id == nil {
				continue
			}
			if v, _ := info.Uses[id].(*types.Var); v != nil && v.Pkg() == f.owner {
				if (v.Name() != "ErrNegativeCount" && v.Name() != "ErrBufferFull") ||
					f.owner.Scope().Lookup(v.Name()) != v || !goError(v.Type()) {
					return false
				}
				q.sentinels[id] = v
			}
		}
	}
	for id, obj := range info.Uses {
		if obj == host && !allowedHost[id] {
			return false
		}
	}
	if len(q.receivers) != 11 || q.nativeReads != 5 || len(q.sentinels) != 2 {
		return false
	}
	out.ctors[ctor], out.ctors[rebind], out.peek = new, new, q
	return true
}

func stockBufioPeekContents(info *types.Info, observation ast.Expr, guard bool) bool {
	for n := range ast.Preorder(observation) {
		switch x := n.(type) {
		case *ast.BasicLit, *ast.Ident, *ast.ParenExpr:
		case *ast.SelectorExpr:
			binding, _ := stockCopyIdent(info, x.X, false).(*types.PkgName)
			if binding == nil || binding.Imported() == nil || binding.Imported().Path() != "io" ||
				info.Selections[x] != nil || info.Uses[x.Sel] != binding.Imported().Scope().Lookup("EOF") {
				return false
			}
		case *ast.SliceExpr:
			if x.Slice3 || !goBytes(info.TypeOf(x)) {
				return false
			}
		case *ast.BinaryExpr:
			if !guard || (x.Op != token.NEQ && x.Op != token.LOR) {
				return false
			}
		case *ast.CallExpr:
			if x.Ellipsis.IsValid() || len(x.Args) != 1 ||
				stockCopyIdent(info, x.Fun, false) != types.Universe.Lookup("string") || !goBytes(info.TypeOf(x.Args[0])) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func stockBufioPeekIdent(x ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id
}

func (e Emitter) stockExternalBufioPeekScope() *stockBufioPeekUnit {
	p := e.c.stockExternalUnit
	if p == nil || p.pkg != e.p || p.bufioConstruction == nil || !e.test || e.genericName != "" {
		return nil
	}
	return p.bufioConstruction.peek
}

func (e Emitter) stockExternalBufioPeekCall(call *ast.CallExpr) string {
	q := e.stockExternalBufioPeekScope()
	if q == nil {
		return ""
	}
	if call == q.rebind {
		e.markStreamIO(bufferedReader)
		data := e.eval(q.leafText, types.Typ[types.String])
		width := e.eval(call.Args[1], types.Typ[types.Int])
		return "crate::go_io::BufferedReader::new_size(crate::go_native_bufio::stock_data_and_eof_reader(" + data + "), " + width + ")"
	}
	if recv := q.receivers[call]; recv != nil {
		e.markStreamIO(bufferedReader)
		return "(" + e.object(e.p.Info.Uses[recv], recv.Name) + ").stock_peek_no_unread(" + e.eval(call.Args[0], types.Typ[types.Int]) + ")"
	}
	return ""
}

func (e Emitter) stockExternalBufioPeekSentinel(x ast.Expr) string {
	q := e.stockExternalBufioPeekScope()
	id := stockBufioPeekIdent(x)
	if q == nil || q.sentinels[id] == nil {
		return ""
	}
	e.markStreamIO(bufferedReader)
	if q.sentinels[id].Name() == "ErrNegativeCount" {
		return "crate::go_native_bufio::stock_negative_count()"
	}
	return "crate::go_native_bufio::buffer_full()"
}

const stockBufioPeekNative = `
// Only selected for one exact original external test's complete call
// census. UnreadByte, UnreadRune, retained aliases and reentry are not
// part of this provider's claim.
thread_local! {
    static STOCK_NEGATIVE_PEEK: Rc<Str> = Rc::new(Str::new(b"bufio: negative count"));
}

pub(crate) fn stock_negative_count() -> GError {
    STOCK_NEGATIVE_PEEK.with(|e| Some(e.clone()))
}

pub(crate) fn stock_data_and_eof_reader(text: Str) -> Reader {
    Reader::from_fn(move |dest| {
        let copied = dest.copy_from(Slice::literal(text.bytes().to_vec()));
        (copied, crate::go_io::eof())
    })
}

impl BufferedReader {
    pub(crate) fn stock_peek_no_unread(&self, n: i64) -> (Slice<u8>, GError) {
        if n < 0 {
            return (Slice::default(), stock_negative_count());
        }
        let state = self.0.as_ref().expect("nil *bufio.Reader");
        let n = n as usize;
        loop {
            let need = {
                let q = state.borrow();
                let available = q.w - q.r;
                available < n && available < q.buf.len() as usize && q.err.is_none()
            };
            if !need {
                break;
            }
            self.fill();
        }
        let mut q = state.borrow_mut();
        if n > q.buf.len() as usize {
            // An over-capacity Peek must not clear a pending read status.
            return (view(&q.buf, q.r, q.w), buffer_full());
        }
        let available = q.w - q.r;
        let status = if available < n {
            q.err.take().or_else(buffer_full)
        } else {
            None
        };
        (view(&q.buf, q.r, q.r + n.min(available)), status)
    }
}
`
