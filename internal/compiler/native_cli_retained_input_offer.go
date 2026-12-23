package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeCLIInputOfferBindings struct {
	run, makeIter, nullIter, process, compile, withFunction *types.Func
	closer, filename                                        *types.Func
	protocol                                                *types.Named
	inputNull                                               *types.Var
}

// The two actual Go option arguments see the old interface at Compile time.
// The local used by the later process call may instead receive a fresh null
// iterator. The original deferred Close also has its receiver evaluated
// before this rebind. None of these handles may be reconstructed from a
// later flags value or from a new Reader.
type nativeCLIInputOffer struct {
	pkg          *Package
	core         *nativeRetainedInputOption
	bind         nativeCLIInputOfferBindings
	owner        *ast.FuncDecl
	iterator     *types.Var
	creator      *ast.CallExpr
	close        *ast.DeferStmt
	compile      *ast.CallExpr
	input        *ast.CallExpr
	filename     *ast.CallExpr
	nameCapture  *ast.CallExpr
	nameReceiver *types.Var
	nameCall     *ast.CallExpr
	replacement  *ast.AssignStmt
	process      *ast.CallExpr
}

func prepareNativeCLIInputOffer(p *Package, core *nativeRetainedInputOption,
	b nativeCLIInputOfferBindings,
) *nativeCLIInputOffer {
	if p == nil || p.Info == nil || p.Type == nil || core == nil || core.pkg == nil ||
		b.protocol == nil || b.protocol.Obj().Pkg() != p.Type || b.inputNull == nil || !b.inputNull.IsField() ||
		!types.Identical(b.inputNull.Type(), types.Typ[types.Bool]) ||
		b.compile == nil || b.withFunction == nil || b.closer == nil || b.filename == nil ||
		b.compile.Pkg() != core.pkg.Type || b.withFunction.Pkg() != core.pkg.Type {
		return nil
	}
	for _, f := range []*types.Func{b.run, b.makeIter, b.nullIter, b.process} {
		if f == nil || f.Pkg() != p.Type {
			return nil
		}
	}
	coreProtocol, _ := core.bind.protocol.Underlying().(*types.Interface)
	if coreProtocol == nil || !types.Implements(b.protocol, coreProtocol) {
		return nil
	}
	d := nativeCallAddressDecl(p, b.run)
	r := &nativeCLIInputOffer{pkg: p, core: core, bind: b, owner: d}
	if d == nil || !r.checkOwner() || !r.completeCapture() {
		return nil
	}
	return r
}

func (r *nativeCLIInputOffer) importedCall(x ast.Expr, fn *types.Func, argc int) *ast.CallExpr {
	p := r.pkg
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || (argc >= 0 && len(n.Args) != argc) {
		return nil
	}
	s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if s == nil || p.Info.Selections[s] != nil || p.Info.Uses[s.Sel] != fn {
		return nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	m, _ := p.Info.Uses[id].(*types.PkgName)
	if m == nil || m.Imported() != fn.Pkg() {
		return nil
	}
	return n
}

func (r *nativeCLIInputOffer) protocolMethod(x ast.Expr, fn *types.Func, receiver *types.Var) *ast.CallExpr {
	p := r.pkg
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != 0 {
		return nil
	}
	s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	m := p.Info.Selections[s]
	if s == nil || m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 ||
		m.Obj() != fn || !types.Identical(m.Recv(), r.bind.protocol) ||
		!nativeCallAddressRef(p, s.X, receiver) {
		return nil
	}
	return n
}

func (r *nativeCLIInputOffer) checkOwner() bool {
	p, d := r.pkg, r.owner
	b := d.Body.List
	if len(b) < 6 || len(d.Type.Params.List) != 1 || len(d.Type.Params.List[0].Names) != 1 {
		return false
	}
	recv := nativeCallAddressReceiver(p, d)
	args, _ := p.Info.Defs[d.Type.Params.List[0].Names[0]].(*types.Var)
	b = b[len(b)-6:]
	store := nativeCallAddressSingleAssign(b[0], token.DEFINE)
	close, _ := b[1].(*ast.DeferStmt)
	compile, _ := b[2].(*ast.AssignStmt)
	if recv == nil || args == nil || store == nil || close == nil || close.Call == nil || compile == nil ||
		compile.Tok != token.DEFINE || len(compile.Lhs) != 2 || len(compile.Rhs) != 1 {
		return false
	}
	iter := nativeCallAddressGetVar(p, store.Lhs[0], true)
	code := nativeCallAddressGetVar(p, compile.Lhs[0], true)
	created, creator := nativeCallAddressCall(p, store.Rhs[0], r.bind.makeIter, 1)
	if iter == nil || !types.Identical(iter.Type(), r.bind.protocol) || code == nil ||
		created == nil || !nativeCallAddressRef(p, creator.X, recv) || !nativeCallAddressRef(p, created.Args[0], args) ||
		r.protocolMethod(close.Call, r.bind.closer, iter) != close.Call {
		return false
	}
	makeCode := r.importedCall(compile.Rhs[0], r.bind.compile, -1)
	if makeCode == nil || len(makeCode.Args) < 3 {
		return false
	}
	failed, _ := b[3].(*ast.IfStmt)
	null, _ := b[4].(*ast.IfStmt)
	ret := nativeBuiltinIterReturn(b[5], 1)
	if failed == nil || failed.Init != nil || failed.Else != nil || failed.Body == nil || len(failed.Body.List) == 0 ||
		null == nil || null.Init != nil || null.Else != nil || null.Body == nil || len(null.Body.List) != 1 || ret == nil {
		return false
	}
	compileErr := nativeCallAddressGetVar(p, compile.Lhs[1], false)
	failedCond, _ := ast.Unparen(failed.Cond).(*ast.BinaryExpr)
	failReturn := nativeBuiltinIterReturn(failed.Body.List[len(failed.Body.List)-1], 1)
	if compileErr == nil || !types.Identical(compileErr.Type(), types.Universe.Lookup("error").Type()) ||
		failedCond == nil || failedCond.Op != token.NEQ || !nativeCallAddressRef(p, failedCond.X, compileErr) ||
		!nativeBuiltinIterUniversal(p, failedCond.Y, "nil") || failReturn == nil {
		return false
	}
	flag, _ := ast.Unparen(null.Cond).(*ast.SelectorExpr)
	replace := nativeCallAddressSingleAssign(null.Body.List[0], token.ASSIGN)
	if !nativeCallAddressField(p, flag, r.bind.inputNull) || replace == nil ||
		!nativeCallAddressRef(p, replace.Lhs[0], iter) {
		return false
	}
	replaceCall, _ := ast.Unparen(replace.Rhs[0]).(*ast.CallExpr)
	if replaceCall == nil || replaceCall.Ellipsis.IsValid() || len(replaceCall.Args) != 0 {
		return false
	}
	replaceFun, _ := ast.Unparen(replaceCall.Fun).(*ast.Ident)
	process, consumer := nativeCallAddressCall(p, ret.Results[0], r.bind.process, 2)
	if replaceFun == nil || p.Info.Uses[replaceFun] != r.bind.nullIter ||
		!types.Identical(p.Info.TypeOf(replaceCall), r.bind.protocol) ||
		process == nil || !nativeCallAddressRef(p, consumer.X, recv) ||
		!nativeCallAddressRef(p, process.Args[0], iter) || !nativeCallAddressRef(p, process.Args[1], code) {
		return false
	}
	r.iterator, r.creator, r.close, r.compile, r.replacement, r.process = iter, created, close, makeCode, replace, process
	for _, a := range makeCode.Args[1:] {
		if w := r.importedCall(a, r.core.bind.factory, 1); w != nil {
			if r.input != nil || !nativeCallAddressRef(p, w.Args[0], iter) {
				return false
			}
			r.input = w
		}
		if w := r.importedCall(a, r.bind.withFunction, 4); w != nil && nativeRetainedInputString(p, w.Args[0], "input_filename") {
			if r.filename != nil || !nativeCallAddressPlainSmall(w.Args[1], "0") || !nativeCallAddressPlainSmall(w.Args[2], "0") ||
				!r.checkFilename(w.Args[3], flag, args) {
				return false
			}
			r.filename = w
		}
	}
	return r.input != nil && r.filename != nil && makeCode.Args[len(makeCode.Args)-1] == r.input &&
		r.filename.End() < r.input.Pos()
}

func (r *nativeCLIInputOffer) checkFilename(expr ast.Expr, flag *ast.SelectorExpr, args *types.Var) bool {
	p := r.pkg
	capture, _ := ast.Unparen(expr).(*ast.CallExpr)
	if capture == nil || capture.Ellipsis.IsValid() || len(capture.Args) != 1 ||
		!nativeCallAddressRef(p, capture.Args[0], r.iterator) {
		return false
	}
	factory, _ := ast.Unparen(capture.Fun).(*ast.FuncLit)
	if factory == nil || len(factory.Type.Params.List) != 1 || len(factory.Type.Params.List[0].Names) != 1 ||
		len(factory.Body.List) != 1 {
		return false
	}
	saved, _ := p.Info.Defs[factory.Type.Params.List[0].Names[0]].(*types.Var)
	ret := nativeBuiltinIterReturn(factory.Body.List[0], 1)
	if saved == nil || !types.Identical(saved.Type(), r.bind.protocol) || saved == r.iterator || ret == nil {
		return false
	}
	f, _ := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
	if f == nil || ordinaryVMCallableSignature(p.Info.TypeOf(f)) == nil || len(f.Body.List) != 2 {
		return false
	}
	check, _ := f.Body.List[0].(*ast.IfStmt)
	nothing := nativeBuiltinIterReturn(f.Body.List[1], 1)
	if check == nil || check.Else != nil || check.Body == nil || len(check.Body.List) != 1 || nothing == nil ||
		!nativeBuiltinIterUniversal(p, nothing.Results[0], "nil") {
		return false
	}
	store := nativeCallAddressSingleAssign(check.Init, token.DEFINE)
	yes := nativeBuiltinIterReturn(check.Body.List[0], 1)
	if store == nil || yes == nil {
		return false
	}
	fname := nativeCallAddressGetVar(p, store.Lhs[0], true)
	name := r.protocolMethod(store.Rhs[0], r.bind.filename, saved)
	cond, _ := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	if fname == nil || name == nil || !nativeCallAddressRef(p, yes.Results[0], fname) || cond == nil || cond.Op != token.LAND {
		return false
	}
	nonempty, _ := ast.Unparen(cond.X).(*ast.BinaryExpr)
	enabled, _ := ast.Unparen(cond.Y).(*ast.BinaryExpr)
	if nonempty == nil || nonempty.Op != token.NEQ || !nativeCallAddressRef(p, nonempty.X, fname) ||
		!nativeRetainedInputString(p, nonempty.Y, "") || enabled == nil || enabled.Op != token.LOR {
		return false
	}
	nargs, _ := ast.Unparen(enabled.X).(*ast.BinaryExpr)
	nflag, _ := ast.Unparen(enabled.Y).(*ast.UnaryExpr)
	if nargs == nil || nargs.Op != token.GTR || !nativeCallAddressPlainSmall(nargs.Y, "0") ||
		nflag == nil || nflag.Op != token.NOT {
		return false
	}
	lenArgs := nativeCallAddressBuiltin(p, nargs.X, "len", 1)
	oldFlag, _ := ast.Unparen(nflag.X).(*ast.SelectorExpr)
	opts := nativeCallAddressGetVar(p, flag.X, false)
	if lenArgs == nil || !nativeCallAddressRef(p, lenArgs.Args[0], args) ||
		!nativeCallAddressField(p, oldFlag, r.bind.inputNull) || !nativeCallAddressRef(p, oldFlag.X, opts) {
		return false
	}
	r.nameReceiver, r.nameCall, r.nameCapture = saved, name, capture
	return true
}

func (r *nativeCLIInputOffer) completeCapture() bool {
	// No rebinds/address captures after declaring the original handle,
	// except the checked NullInput replacement after Compile and Close
	// receiver capture. The nominated filename formal is a different Go
	// variable, initialized by value with that same dynamic handle.
	close, _ := ast.Unparen(r.close.Call.Fun).(*ast.SelectorExpr)
	if close == nil || r.nameCapture == nil {
		return false
	}
	seen := make(map[*ast.Ident]bool)
	for _, expr := range []ast.Expr{close.X, r.input.Args[0], r.nameCapture.Args[0], r.replacement.Lhs[0], r.process.Args[0]} {
		id, _ := ast.Unparen(expr).(*ast.Ident)
		if id == nil || seen[id] || r.pkg.Info.Uses[id] != r.iterator {
			return false
		}
		seen[id] = true
	}
	for id, obj := range r.pkg.Info.Uses {
		if obj == r.iterator && !seen[id] {
			return false
		}
	}
	return true
}
