package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// Only original closed roots whose result headers stay in their
// own observation are admitted here. This is not an Unread adapter.
type stockBufioReadLineUnit struct {
	recv *ast.Ident
	call *ast.CallExpr
	readAll *ast.CallExpr // optional exact prior ReadAll of the same host
}

func stockBufioReadLineStep(p *Package, stmt ast.Stmt, host *types.Var,
	f stockBufioConstructionFamily,
) (*stockBufioReadLineUnit, [3]*types.Var) {
	return stockBufioReadLineStepWithStatus(p, stmt, host, f, nil)
}

// A real := may introduce line/prefix while retaining the original
// status variable from a previous ReadAll. Match that object explicitly.
func stockBufioReadLineStepWithStatus(p *Package, stmt ast.Stmt, host *types.Var,
	f stockBufioConstructionFamily, reusedStatus *types.Var,
) (*stockBufioReadLineUnit, [3]*types.Var) {
	var vars [3]*types.Var
	info := p.Info
	as, _ := stmt.(*ast.AssignStmt)
	if as == nil || as.Tok != token.DEFINE || len(as.Lhs) != 3 || len(as.Rhs) != 1 {
		return nil, vars
	}
	call := stockCopyCall(as.Rhs[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return nil, vars
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || stockCopyIdent(info, sel.X, false) != host {
		return nil, vars
	}
	got, want := info.Selections[sel], types.NewMethodSet(types.NewPointer(f.typ)).Lookup(nil, "ReadLine")
	if got == nil || want == nil || got.Kind() != types.MethodVal || !f.ptr(got.Recv()) ||
		got.Obj() != want.Obj() || !slices.Equal(got.Index(), want.Index()) {
		return nil, vars
	}
	for i, x := range as.Lhs {
		if i == 2 && reusedStatus != nil {
			vars[i], _ = stockCopyIdent(info, x, false).(*types.Var)
			if vars[i] != reusedStatus { return nil, vars }
			continue
		}
		vars[i], _ = stockCopyIdent(info, x, true).(*types.Var)
	}
	r, _ := ast.Unparen(sel.X).(*ast.Ident)
	if vars[0] == nil || vars[2] == nil || !goBytes(vars[0].Type()) || !goError(vars[2].Type()) ||
		(vars[1] != nil && !types.Identical(vars[1].Type(), types.Typ[types.Bool])) || r == nil {
		return nil, vars
	}
	return &stockBufioReadLineUnit{recv: r, call: call}, vars
}

func stockBufioLineEOF(info *types.Info, x ast.Expr) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil || !goError(info.TypeOf(s)) {
		return false
	}
	pkg, _ := stockCopyIdent(info, s.X, false).(*types.PkgName)
	return pkg != nil && pkg.Imported() != nil && pkg.Imported().Path() == "io" &&
		info.Uses[s.Sel] != nil && info.Uses[s.Sel] == pkg.Imported().Scope().Lookup("EOF")
}

func stockBufioLineInt(info *types.Info, x ast.Expr, want int64) bool {
	got, ok := stockSectionConstInt(info, x)
	return ok && got == want
}

func stockBufioLineByteSeed(info *types.Info, x ast.Expr) bool {
	n := stockCopyCall(x)
	return n != nil && !n.Ellipsis.IsValid() && len(n.Args) == 1 &&
		stockCopyIdent(info, n.Fun, false) == types.Universe.Lookup("new") &&
		info.Types[n.Args[0]].IsType() && stockSectionNamedPointer(info.TypeOf(n), "bytes", "Buffer") != nil
}

func planStockBufioReadLineUnit(p *Package, tester *types.Var, root *ast.FuncDecl,
	f stockBufioConstructionFamily, out *stockBufioConstructionUnit,
) bool {
	if root == nil || root.Body == nil || f.kind != "Reader" || f.typ == nil {
		return false
	}
	info, b := p.Info, root.Body.List
	// Distinguish the closed forms by their control-flow shapes, never
	// the name of a selected test. Each form then proves every operand.
	empty := len(b) == 3
	if !empty && len(b) != 2 {
		return false
	}
	host, ctor := stockCopyInit(info, b[0])
	make := f.ctor(info, ctor, empty)
	if host == nil || make == nil || !f.ptr(host.Type()) {
		return false
	}
	var q *stockBufioReadLineUnit
	if empty {
		count, ok := stockSectionConstInt(info, ctor.Args[1])
		if !ok || count != 16 || !stockBufioLineByteSeed(info, ctor.Args[0]) {
			return false
		}
		r, v := stockBufioReadLineStep(p, b[1], host, f)
		guard, _ := b[2].(*ast.IfStmt)
		report := stockSectionTestReport(info, guard, tester, "Errorf", "expected EOF from ReadLine, got '%s' %t %s")
		if r == nil || v[1] == nil || report == nil || guard.Init != nil || len(report.Args) != 4 {
			return false
		}
		if term := stockSectionNE(info, guard.Cond, v[2]); term == nil || !stockBufioLineEOF(info, term) {
			return false
		}
		for i, x := range report.Args[1:] {
			if stockCopyIdent(info, x, false) != v[i] {
				return false
			}
		}
		q = r
	} else {
		if !f.initialConcrete(info, ctor.Args[0]) {
			return false
		}
		loop, _ := b[1].(*ast.ForStmt)
		if loop == nil || loop.Body == nil || len(loop.Body.List) != 2 {
			return false
		}
		init, _ := loop.Init.(*ast.AssignStmt)
		step, _ := loop.Post.(*ast.IncDecStmt)
		cond, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
		if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 ||
			step == nil || step.Tok != token.INC || cond == nil || cond.Op != token.LSS {
			return false
		}
		i, _ := stockCopyIdent(info, init.Lhs[0], true).(*types.Var)
		if i == nil || stockCopyIdent(info, cond.X, false) != i || stockCopyIdent(info, step.X, false) != i ||
			!stockBufioLineInt(info, init.Rhs[0], 0) || !stockBufioLineInt(info, cond.Y, 2) {
			return false
		}
		r, v := stockBufioReadLineStep(p, loop.Body.List[0], host, f)
		as, _ := loop.Body.List[0].(*ast.AssignStmt)
		guard, _ := loop.Body.List[1].(*ast.IfStmt)
		report := stockSectionTestReport(info, guard, tester, "Fatalf",
			"on line %d/2; ReadLine=%#v, %v; want non-nil line or Error, but not both")
		if r == nil || report == nil || guard.Init != nil || len(report.Args) != 4 {
			return false
		}
		blank, _ := ast.Unparen(as.Lhs[1]).(*ast.Ident)
		both, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
		which, _ := ast.Unparen(report.Args[1]).(*ast.BinaryExpr)
		if blank == nil || blank.Name != "_" || both == nil || both.Op != token.LAND ||
			stockCopyIdent(info, stockSectionNE(info, both.X, v[0]), false) != types.Universe.Lookup("nil") ||
			stockCopyIdent(info, stockSectionNE(info, both.Y, v[2]), false) != types.Universe.Lookup("nil") ||
			which == nil || which.Op != token.ADD || stockCopyIdent(info, which.X, false) != i ||
			!stockBufioLineInt(info, which.Y, 1) ||
			stockCopyIdent(info, report.Args[2], false) != v[0] || stockCopyIdent(info, report.Args[3], false) != v[2] {
			return false
		}
		q = r
	}
	for id, obj := range info.Uses {
		if obj == host && id != q.recv {
			return false
		}
	}
	out.ctors[ctor], out.readLine = make, q
	return true
}

// ReadAll and ReadLine may operate on one original cursor. The earlier
// call must really drain it before the subsequent EOF observation; the
// blank byte result is not a permission to skip ReadAll.
func planStockBufioReadLinesAfterAll(p *Package, tester *types.Var, root *ast.FuncDecl,
	f stockBufioConstructionFamily, out *stockBufioConstructionUnit,
) bool {
	if root == nil || root.Body == nil || len(root.Body.List) != 5 || f.kind != "Reader" || f.typ == nil {
		return false
	}
	info, b := p.Info, root.Body.List
	host, makeCall := stockCopyInit(info, b[0])
	mk := f.ctor(info, makeCall, true)
	if host == nil || mk == nil || !f.ptr(host.Type()) || !stockBufioLineInt(info, makeCall.Args[1], 16) {
		return false
	}
	seed := stockCopyCall(makeCall.Args[0])
	if seed == nil || !stockSectionQualified(info, seed, "bytes", "NewReader") ||
		len(seed.Args) != 1 || stockSectionNamedPointer(info.TypeOf(seed), "bytes", "Reader") == nil {
		return false
	}
	bytes := stockCopyCall(seed.Args[0])
	if bytes == nil || bytes.Ellipsis.IsValid() || len(bytes.Args) != 1 ||
		!info.Types[bytes.Fun].IsType() || !goBytes(info.TypeOf(bytes)) ||
		!stockBufioBoundedString(info, bytes.Args[0], 4096) {
		return false
	}
	as, _ := b[1].(*ast.AssignStmt)
	if as == nil || as.Tok != token.DEFINE || len(as.Lhs) != 2 || len(as.Rhs) != 1 {
		return false
	}
	blank, _ := ast.Unparen(as.Lhs[0]).(*ast.Ident)
	status, _ := stockCopyIdent(info, as.Lhs[1], true).(*types.Var)
	drain := stockCopyCall(as.Rhs[0])
	if blank == nil || blank.Name != "_" || status == nil || !goError(status.Type()) ||
		drain == nil || !stockSectionQualified(info, drain, "io", "ReadAll") || len(drain.Args) != 1 ||
		stockCopyIdent(info, drain.Args[0], false) != host {
		return false
	}
	results, _ := info.TypeOf(drain).(*types.Tuple)
	if results == nil || results.Len() != 2 || !goBytes(results.At(0).Type()) || !goError(results.At(1).Type()) {
		return false
	}
	failed, _ := b[2].(*ast.IfStmt)
	if failed == nil || failed.Init != nil || failed.Else != nil || failed.Body == nil ||
		len(failed.Body.List) != 2 ||
		stockCopyIdent(info, stockSectionNE(info, failed.Cond, status), false) != types.Universe.Lookup("nil") {
		return false
	}
	report := stockCopyExpression(failed.Body.List[0])
	ret, _ := failed.Body.List[1].(*ast.ReturnStmt)
	if report == nil || report.Ellipsis.IsValid() || len(report.Args) != 1 ||
		stockCopyIdent(info, report.Args[0], false) != status || ret == nil || len(ret.Results) != 0 {
		return false
	}
	sel, _ := ast.Unparen(report.Fun).(*ast.SelectorExpr)
	if sel == nil || stockCopyIdent(info, sel.X, false) != tester {
		return false
	}
	got, want := info.Selections[sel], types.NewMethodSet(tester.Type()).Lookup(nil, "Error")
	if got == nil || want == nil || got.Kind() != types.MethodVal || got.Obj() != want.Obj() ||
		!slices.Equal(got.Index(), want.Index()) {
		return false
	}
	line, values := stockBufioReadLineStepWithStatus(p, b[3], host, f, status)
	end, _ := b[4].(*ast.IfStmt)
	last := stockSectionTestReport(info, end, tester, "Errorf", "expected EOF from ReadLine, got '%s' %t %s")
	if line == nil || values[1] == nil || last == nil || end.Init != nil || len(last.Args) != 4 {
		return false
	}
	if term := stockSectionNE(info, end.Cond, status); term == nil || !stockBufioLineEOF(info, term) {
		return false
	}
	for i, x := range last.Args[1:] {
		if stockCopyIdent(info, x, false) != values[i] {
			return false
		}
	}
	for id, obj := range info.Uses {
		if obj == host && id != line.recv && id != ast.Unparen(drain.Args[0]) {
			return false
		}
	}
	line.readAll = drain
	out.ctors[makeCall], out.readLine = mk, line
	return true
}

func (e Emitter) stockExternalBufioReadAllBeforeLine(call *ast.CallExpr) string {
	p := e.c.stockExternalUnit
	if p == nil || p.pkg != e.p || p.bufioConstruction == nil || !e.test || e.genericName != "" {
		return ""
	}
	line := p.bufioConstruction.readLine
	if line == nil || line.readAll != call {
		return ""
	}
	// Use the same forced-local stock driver as the authenticated
	// external loader; an inherited GOTOOLCHAIN cannot select a
	// different toolchain during emission.
	if !literalNumericProfileWithDriver(e.c.stockExternalUnitDriver) || e.c.heapProfileName != heapMode || e.c.heapClasses == "" {
		e.reject(call, "closed original Bufio ReadAll followed by ReadLine requires the pinned heap profile")
	}
	e.c.usesReadAll, e.c.usesReaderIO = true, true
	e.markStreamIO(bufferedReader)
	return "crate::go_io::read_all((" + e.eval(call.Args[0], nil) + ").as_reader())"
}

func (e Emitter) stockExternalBufioReadLine(call *ast.CallExpr) string {
	p := e.c.stockExternalUnit
	if p == nil || p.pkg != e.p || p.bufioConstruction == nil ||
		!e.test || e.genericName != "" || p.bufioConstruction.readLine == nil {
		return ""
	}
	q := p.bufioConstruction.readLine
	if q.call != call {
		return ""
	}
	e.markStreamIO(bufferedReader)
	return "(" + e.object(e.p.Info.Uses[q.recv], q.recv.Name) + ").stock_read_line_no_unread()"
}

const stockBufioReadLineNative = `
impl BufferedReader {
    pub(crate) fn stock_read_line_no_unread(&self) -> (Slice<u8>, bool, GError) {
        let (line, err) = self.read_slice(b'\n');
        let len = line.len() as usize;
        let full = BUFFER_FULL.with(|want| err.as_ref().is_some_and(|status| Rc::ptr_eq(status, want)));
        if full {
            if len > 0 && line.get(len - 1) == b'\r' {
                let mut q = self.0.as_ref().expect("nil *bufio.Reader").borrow_mut();
                assert!(q.r > 0, "bufio: tried to rewind past start of buffer");
                // Leave the CR in the same backing array for the next
                // ReadSlice. Return the shorter live prefix header.
                q.r -= 1;
                return (view(&line, 0, len - 1), true, None);
            }
            return (line, true, None);
        }
        if len == 0 {
            return (if err.is_some() { Slice::default() } else { line }, false, err);
        }
        let drop = if line.get(len - 1) == b'\n' {
            if len > 1 && line.get(len - 2) == b'\r' { 2 } else { 1 }
        } else {
            0
        };
        // A non-empty line hides the consumed read error exactly as Go
        // does, including a final line that has no newline terminator.
        (view(&line, 0, len - drop), false, None)
    }
}
`
