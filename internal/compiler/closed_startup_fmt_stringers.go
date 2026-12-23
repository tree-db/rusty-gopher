package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type startupFmtStringerSite struct {
	pkg    *Package
	arg    ast.Expr
	method *types.Func
}

type startupFmtNominalPanic struct {
	pkg   *Package
	named *types.Named
}

type startupFmtStringerPlan struct {
	calls  map[*ast.CallExpr]startupFmtStringerSite
	panics map[*ast.CallExpr]startupFmtNominalPanic
}

func newStartupFmtStringerPlan() *startupFmtStringerPlan {
	return &startupFmtStringerPlan{
		calls: map[*ast.CallExpr]startupFmtStringerSite{}, panics: map[*ast.CallExpr]startupFmtNominalPanic{},
	}
}

func (p *startupFmtStringerPlan) add(q *startupFmtStringerPlan) {
	for call, site := range q.calls {
		p.calls[call] = site
	}
	for call, site := range q.panics {
		p.panics[call] = site
	}
}

// Only one literal bare string directive (and any literal %% escapes).
// The original formatBytes and fresh error renderer do all real formatting.
func (c *Compiler) startupErrorfStringVerb(p *Package, call *ast.CallExpr, provider *types.Package) byte {
	if len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return 0
	}
	fn := c.standardImportedFunc(p, call)
	if fn == nil || fn.Pkg() != provider || fn.Name() != "Errorf" || provider.Scope().Lookup("Errorf") != fn {
		return 0
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || !sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!goError(sig.Results().At(0).Type()) {
		return 0
	}
	v := p.Info.Types[call.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		return 0
	}
	var verb byte
	form := constant.StringVal(v)
	for i := 0; i < len(form); i++ {
		if form[i] != '%' {
			continue
		}
		i++
		if i >= len(form) {
			return 0
		}
		switch form[i] {
		case '%':
		case 's', 'q':
			if verb != 0 {
				return 0
			}
			verb = form[i]
		default:
			return 0
		}
	}
	return verb
}

// Match fmt's actual direct Stringer method preference, not GoString, a
// promoted receiver, an Error method or a custom Formatter.
func (e Emitter) startupFmtStringerMethod(t types.Type) (*types.Func, *ast.FuncDecl) {
	if t == nil {
		return nil, nil
	}
	set := types.NewMethodSet(t)
	if set.Lookup(nil, "Format") != nil || set.Lookup(nil, "Error") != nil {
		return nil, nil
	}
	s := set.Lookup(nil, "String")
	if s == nil || len(s.Index()) != 1 {
		return nil, nil
	}
	fn, _ := s.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != e.p.Type {
		return nil, nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), t) ||
		sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil, nil
	}
	d, ok := e.staticFormatBody(fn, true)
	if d == nil || !ok {
		return nil, nil
	}
	return fn, d
}

// A literal switch either returns an exact constant Go string or panics
// with its own signed nominal value. fmt catches the latter and retries
// the same Stringer while printing its panic value. It then rethrows the
// same payload. Both attempted switch bodies are pure, so directly
// propagating the original typed panic preserves all observable effects.
func (e Emitter) startupFmtSelfPanic(method *types.Func, d *ast.FuncDecl) (*ast.CallExpr, *types.Named) {
	sig := method.Type().(*types.Signature)
	recv := sig.Recv()
	t, _ := types.Unalias(recv.Type()).(*types.Named)
	if t == nil || t.Obj().Pkg() != e.p.Type || !types.Identical(t.Underlying(), types.Typ[types.Int]) ||
		len(d.Body.List) != 1 {
		return nil, nil
	}
	sw, _ := d.Body.List[0].(*ast.SwitchStmt)
	if sw == nil || sw.Init != nil || sw.Tag == nil || !e.recoverRef(sw.Tag, recv) || len(sw.Body.List) < 2 {
		return nil, nil
	}
	var found *ast.CallExpr
	for _, node := range sw.Body.List {
		arm, _ := node.(*ast.CaseClause)
		if arm == nil || len(arm.Body) != 1 {
			return nil, nil
		}
		if len(arm.List) != 0 {
			for _, key := range arm.List {
				v := e.p.Info.Types[key].Value
				if v == nil || v.Kind() != constant.Int {
					return nil, nil
				}
			}
			ret, _ := arm.Body[0].(*ast.ReturnStmt)
			if ret == nil || len(ret.Results) != 1 {
				return nil, nil
			}
			v := e.p.Info.Types[ret.Results[0]].Value
			if v == nil || v.Kind() != constant.String {
				return nil, nil
			}
			continue
		}
		stmt, _ := arm.Body[0].(*ast.ExprStmt)
		if stmt == nil || found != nil {
			return nil, nil
		}
		n, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
		if n == nil || !e.recoverBuiltin(n, "panic", 1) || !e.recoverRef(n.Args[0], recv) {
			return nil, nil
		}
		found = n
	}
	return found, t
}

type startupFmtFieldGuard struct {
	field *types.Var
	kind  byte
}

func startupFmtDirectField(p *Package, x ast.Expr, recv *types.Var) *types.Var {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil {
		return nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	m := p.Info.Selections[sel]
	if id == nil || p.Info.Uses[id] != recv || m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 ||
		!types.Identical(m.Recv(), recv.Type()) {
		return nil
	}
	field, _ := m.Obj().(*types.Var)
	return field
}

// Deliberately admit only side-effect-free direct field predicates, whose
// false-branch facts remain valid until the exact formatter call. In particular
// a caller's false field read already proves this receiver was nonnil.
func startupFmtGuard(p *Package, expr ast.Expr, recv *types.Var) startupFmtFieldGuard {
	e := ast.Unparen(expr)
	if f := startupFmtDirectField(p, e, recv); f != nil && types.Identical(f.Type(), types.Typ[types.Bool]) {
		return startupFmtFieldGuard{f, 'b'}
	}
	b, _ := e.(*ast.BinaryExpr)
	if b == nil {
		return startupFmtFieldGuard{}
	}
	if b.Op == token.NEQ {
		f := startupFmtDirectField(p, b.X, recv)
		if f == nil {
			return startupFmtFieldGuard{}
		}
		if v := p.Info.Types[b.Y].Value; v != nil && types.Identical(f.Type(), types.Typ[types.String]) &&
			v.Kind() == constant.String && constant.StringVal(v) == "" {
			return startupFmtFieldGuard{f, 's'}
		}
		if id, _ := ast.Unparen(b.Y).(*ast.Ident); id != nil {
			if _, nilID := p.Info.Uses[id].(*types.Nil); nilID {
				if _, ok := types.Unalias(f.Type()).(*types.Pointer); ok {
					return startupFmtFieldGuard{f, 'p'}
				}
			}
		}
	}
	if b.Op == token.GTR {
		n, _ := ast.Unparen(b.X).(*ast.CallExpr)
		v := p.Info.Types[b.Y].Value
		if n == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() ||
			v == nil || v.Kind() != constant.Int || constant.Sign(v) != 0 {
			return startupFmtFieldGuard{}
		}
		id, _ := ast.Unparen(n.Fun).(*ast.Ident)
		f := startupFmtDirectField(p, n.Args[0], recv)
		if id != nil && p.Info.Uses[id] == types.Universe.Lookup("len") && f != nil {
			if _, slice := f.Type().Underlying().(*types.Slice); slice {
				return startupFmtFieldGuard{f, 'l'}
			}
		}
	}
	return startupFmtFieldGuard{}
}

func (e Emitter) startupFmtCallerFalseGuards(arg ast.Expr, n *ast.CallExpr, parents map[ast.Node]ast.Node) []startupFmtFieldGuard {
	id, _ := ast.Unparen(arg).(*ast.Ident)
	if id == nil {
		return nil
	}
	recv, _ := e.p.Info.Uses[id].(*types.Var)
	if recv == nil || recv.Pkg() != e.p.Type || recv.Parent() == e.p.Type.Scope() {
		return nil
	}
	ret, _ := parents[fixtureOuter(n, parents)].(*ast.ReturnStmt)
	if ret == nil {
		return nil
	}
	for _, x := range ret.Results {
		if ast.Unparen(x) == n || e.p.Info.Types[x].Value != nil || e.nilLiteral(x) {
			continue
		}
		return nil
	}
	last, _ := parents[ret].(*ast.BlockStmt)
	if last == nil || len(last.List) != 1 || last.List[0] != ret {
		return nil
	}
	var backwards []startupFmtFieldGuard
	for current := ast.Stmt(last); ; {
		branch, _ := parents[current].(*ast.IfStmt)
		if branch == nil || branch.Else != current {
			break
		}
		if branch.Init != nil {
			return nil
		}
		g := startupFmtGuard(e.p, branch.Cond, recv)
		if g.field == nil {
			return nil
		}
		backwards = append(backwards, g)
		current = branch
	}
	for l, r := 0, len(backwards)-1; l < r; l, r = l+1, r-1 {
		backwards[l], backwards[r] = backwards[r], backwards[l]
	}
	return backwards
}

// The exact pointer Stringer uses a fresh, zero stock Builder, calls its
// own Write helper and returns the Builder's String. On this exact caller
// branch every helper guard was just false on the same live receiver;
// no recursively formatting, store, or panicking branch can execute.
func (e Emitter) startupFmtEmptyBuilderStringer(arg ast.Expr, call *ast.CallExpr, parents map[ast.Node]ast.Node,
	method *types.Func, d *ast.FuncDecl) bool {
	recv := method.Type().(*types.Signature).Recv()
	if _, ptr := types.Unalias(recv.Type()).(*types.Pointer); !ptr || !e.c.stockStringByte || len(d.Body.List) != 3 {
		return false
	}
	caller := e.startupFmtCallerFalseGuards(arg, call, parents)
	if len(caller) == 0 {
		return false
	}
	ds, _ := d.Body.List[0].(*ast.DeclStmt)
	middle, _ := d.Body.List[1].(*ast.ExprStmt)
	last, _ := d.Body.List[2].(*ast.ReturnStmt)
	if ds == nil || middle == nil || last == nil || len(last.Results) != 1 {
		return false
	}
	g, _ := ds.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return false
	}
	spec, _ := g.Specs[0].(*ast.ValueSpec)
	if spec == nil || len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil {
		return false
	}
	local, _ := e.p.Info.Defs[spec.Names[0]].(*types.Var)
	if local == nil {
		return false
	}
	builder, _ := types.Unalias(local.Type()).(*types.Named)
	if builder == nil || builder.Obj().Name() != "Builder" || builder.Obj().Pkg() == nil ||
		builder.Obj().Pkg().Path() != "strings" || builder.Obj().Pkg().Scope().Lookup("Builder") != builder.Obj() {
		return false
	}
	write, _ := ast.Unparen(middle.X).(*ast.CallExpr)
	done, _ := ast.Unparen(last.Results[0]).(*ast.CallExpr)
	if write == nil || done == nil || len(write.Args) != 1 || len(done.Args) != 0 ||
		write.Ellipsis.IsValid() || done.Ellipsis.IsValid() {
		return false
	}
	wsel, _ := ast.Unparen(write.Fun).(*ast.SelectorExpr)
	rsel, _ := ast.Unparen(done.Fun).(*ast.SelectorExpr)
	addr, _ := ast.Unparen(write.Args[0]).(*ast.UnaryExpr)
	if wsel == nil || rsel == nil || addr == nil || addr.Op != token.AND ||
		!e.recoverRef(wsel.X, recv) || !e.recoverRef(addr.X, local) || !e.recoverRef(rsel.X, local) {
		return false
	}
	wm, rm := e.p.Info.Selections[wsel], e.p.Info.Selections[rsel]
	canonical := types.NewMethodSet(types.NewPointer(builder)).Lookup(nil, "String")
	if wm == nil || wm.Kind() != types.MethodVal || len(wm.Index()) != 1 ||
		rm == nil || rm.Kind() != types.MethodVal || len(rm.Index()) != 1 || canonical == nil || rm.Obj() != canonical.Obj() {
		return false
	}
	wr, _ := wm.Obj().(*types.Func)
	if wr == nil || wr.Pkg() != e.p.Type {
		return false
	}
	ws := wr.Type().(*types.Signature)
	if ws.Recv() == nil || !types.Identical(ws.Recv().Type(), recv.Type()) ||
		ws.Variadic() || ws.Params().Len() != 1 || ws.Results().Len() != 0 ||
		!types.Identical(ws.Params().At(0).Type(), types.NewPointer(builder)) {
		return false
	}
	body, production := e.staticFormatBody(wr, true)
	if body == nil || !production || len(body.Body.List) != 1 {
		return false
	}
	for next, _ := body.Body.List[0].(*ast.IfStmt); ; {
		if next == nil || len(caller) == 0 || next.Init != nil ||
			startupFmtGuard(e.p, next.Cond, ws.Recv()) != caller[0] {
			return false
		}
		caller = caller[1:]
		if next.Else == nil {
			return len(caller) == 0
		}
		next, _ = next.Else.(*ast.IfStmt)
	}
}

func (c *Compiler) prepareStartupErrorfImport(p *Package, file *ast.File, im *ast.ImportSpec, command bool) *startupFmtStringerPlan {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil || c.rustLayout != nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	binding := checkedInitImport(p, im)
	if binding == nil || binding.Imported().Path() != "fmt" {
		return nil
	}
	e := Emitter{c: c, p: p}
	parents := parentNodes(file)
	matched := map[*ast.Ident]bool{}
	out := newStartupFmtStringerPlan()
	ast.Inspect(file, func(node ast.Node) bool {
		call, _ := node.(*ast.CallExpr)
		if call == nil {
			return true
		}
		sel, _ := call.Fun.(*ast.SelectorExpr)
		if sel == nil {
			return true
		}
		base, _ := sel.X.(*ast.Ident)
		if base == nil || p.Info.Uses[base] != binding {
			return true
		}
		verb := c.startupErrorfStringVerb(p, call, binding.Imported())
		if verb == 0 {
			return true
		}
		arg := call.Args[1]
		t := p.Info.TypeOf(arg)
		if b, _ := t.(*types.Basic); b != nil && (b.Kind() == types.String || b.Kind() == types.UntypedString) {
			matched[base] = true
			return true
		}
		if !command || verb != 's' {
			return true
		}
		fn, d := e.startupFmtStringerMethod(t)
		if fn == nil {
			return true
		}
		if pan, named := e.startupFmtSelfPanic(fn, d); pan != nil {
			out.panics[pan] = startupFmtNominalPanic{p, named}
		} else if !e.startupFmtEmptyBuilderStringer(arg, call, parents, fn, d) {
			return true
		}
		matched[base] = true
		out.calls[call] = startupFmtStringerSite{p, arg, fn}
		return true
	})
	for id, use := range p.Info.Uses {
		if use == binding && !matched[id] {
			return nil
		}
	}
	if len(matched) == 0 {
		return nil
	}
	return out
}

func (e Emitter) startupFmtNativeStringer(call *ast.CallExpr, arg ast.Expr, nameArg string) string {
	p := e.c.closedPackageInit
	if p == nil || p.fmtStringers == nil {
		return ""
	}
	site := p.fmtStringers.calls[call]
	if site.pkg == nil {
		return ""
	}
	if site.pkg != e.p || site.arg != arg || !e.production() || e.example || e.genericName != "" {
		e.reject(call, "closed startup fmt.Stringer lost its original checked call site")
	}
	recv := site.method.Type().(*types.Signature).Recv().Type()
	if v := e.flatReceiver(recv); v != nil {
		return "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, site.method.Name()) + "(" + nameArg + ")"
	}
	if el := e.ptrElem(recv); el != nil {
		return e.receiverType(el, call) + "::" + name(site.method.Name()) + "(" + nameArg + ")"
	}
	e.reject(call, "checked fmt.Stringer requires its original native direct method")
	return ""
}

func (e Emitter) startupFmtNominalPanic(call *ast.CallExpr) string {
	p := e.c.closedPackageInit
	if p == nil || p.fmtStringers == nil {
		return ""
	}
	site := p.fmtStringers.panics[call]
	if site.pkg == nil {
		return ""
	}
	if site.pkg != e.p || !e.production() || e.example || e.genericName != "" ||
		len(call.Args) != 1 || !types.Identical(e.p.Info.TypeOf(call.Args[0]), site.named) {
		e.reject(call, "closed fmt.Stringer lost its original named integer panic")
	}
	id := site.named.Obj()
	e.c.usesTerminalTextPanic, e.c.usesStartupFmtNominalPanic = true, true
	return "crate::go_terminal_text_panic::raise_fmt_self_panic(" +
		rustByteLiteral(id.Pkg().Path()+"."+id.Name()) + ", " +
		rustByteLiteral(id.Pkg().Name()+"."+id.Name()) + ", " + e.eval(call.Args[0], nil) + ")"
}

const startupFmtNominalPanicRuntime = `
struct FmtSelfPanic {
    identity: &'static [u8],
    name: &'static [u8],
    value: i64,
}

pub(crate) fn raise_fmt_self_panic(identity: &'static [u8], name: &'static [u8], value: i64) -> ! {
    std::panic::resume_unwind(Box::new(FmtSelfPanic { identity, name, value }));
}

fn terminal_fmt_self_panic(value: &FmtSelfPanic) -> ! {
    let _original_payload = (value.identity, value.value);
    let _ = std::io::stdout().lock().flush();
    let mut stderr = std::io::stderr().lock();
    let _ = stderr.write_all(b"fatal error: panic while printing panic value: type ");
    let _ = stderr.write_all(value.name);
    let _ = stderr.write_all(b"\n");
    let _ = stderr.flush();
    std::process::exit(2);
}
`
