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
}

func stockBufioReadLineStep(p *Package, stmt ast.Stmt, host *types.Var,
	f stockBufioConstructionFamily,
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
