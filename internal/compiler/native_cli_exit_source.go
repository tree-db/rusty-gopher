package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Preserve the last physical boundary of a CLI command. The selected status
// is still returned to the separately proved original os.Exit entry.
type nativeCLIExitSource struct {
	home *preparedNativeCommandIO
	flags *nativeCLIPositionalFlagSources
	process *nativeCLIProcessSource
	launcher, run *ast.FuncDecl
	runCall, inner, format, status, causeStatus *ast.CallExpr
	readArgs *ast.SelectorExpr
	marker, code, causeCode *ast.TypeAssertExpr
	statusMethod, causeMethod *types.Func
	silentType, statusType *types.Interface
	fallback, success *types.Const
}

func nativeCLIExitCallAssert(p *Package, s *ast.IfStmt, outer *types.Var,
	methodName string, result types.Type, negative bool,
) (*ast.TypeAssertExpr, *types.Var, *types.Interface, *types.Func) {
	if s == nil || s.Else != nil || outer == nil {
		return nil, nil, nil, nil
	}
	a := nativeCLIProcessShort(s.Init, 2)
	if a == nil {
		return nil, nil, nil, nil
	}
	n, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	ok := nativeInputDef(p, a.Lhs[1])
	if n == nil || n.Type == nil || ok == nil || !types.Identical(ok.Type(), types.Typ[types.Bool]) {
		return nil, nil, nil, nil
	}
	t := p.Info.TypeOf(n.Type)
	lit, _ := ast.Unparen(n.Type).(*ast.InterfaceType)
	if t == nil || lit == nil || lit.Methods == nil || len(lit.Methods.List) != 1 ||
		len(lit.Methods.List[0].Names) != 1 || lit.Methods.List[0].Names[0].Name != methodName {
		return nil, nil, nil, nil
	}
	i, _ := t.(*types.Interface)
	if i == nil || !i.IsMethodSet() || i.NumMethods() != 1 {
		return nil, nil, nil, nil
	}
	fn := i.Method(0)
	sig, _ := fn.Type().(*types.Signature)
	if fn.Pkg() != p.Type || fn.Name() != methodName || sig == nil || sig.Variadic() || sig.Params().Len() != 0 {
		return nil, nil, nil, nil
	}
	var v *types.Var
	if negative {
		id := nativeInputIdent(a.Lhs[0])
		nok, _ := ast.Unparen(s.Cond).(*ast.UnaryExpr)
		if result != nil || sig.Results().Len() != 0 || id == nil || id.Name != "_" ||
			nativeInputUse(p, n.X) != outer || nok == nil || nok.Op != token.NOT || nativeInputUse(p, nok.X) != ok {
			return nil, nil, nil, nil
		}
	} else {
		v = nativeInputDef(p, a.Lhs[0])
		if result == nil || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), result) ||
			v == nil || !types.Identical(v.Type(), i) || nativeInputUse(p, s.Cond) != ok {
			return nil, nil, nil, nil
		}
	}
	return n, v, i, fn
}

func nativeCLIExitConst(p *Package, stmt ast.Stmt) *types.Const {
	id := nativeInputIdent(nativeCLIProcessPlainReturn(stmt))
	k, _ := p.Info.Uses[id].(*types.Const)
	if k == nil || k.Pkg() != p.Type || k.Parent() != p.Type.Scope() || k.Val().Kind() != constant.Int ||
		!types.Identical(types.Default(k.Type()), types.Typ[types.Int]) {
		return nil
	}
	return k
}

func prepareNativeCLIExitSource(flags *nativeCLIPositionalFlagSources, process *nativeCLIProcessSource,
	io *preparedNativeCommandIO, run, emptyExit *ast.FuncDecl,
) *nativeCLIExitSource {
	if flags == nil || process == nil || io == nil || io.compiler == nil || io.aux == nil || io.argv == nil ||
		io.argv.entry == nil || io.argv.input == nil || io.argv.binding == nil || !io.argv.entry.exclusiveInvocation(io.compiler) ||
		process.pkg != flags.pkg || process.pkg != io.aux.pkg || io.argv.entry.launcher != process.pkg ||
		run == nil || emptyExit == nil {
		return nil
	}
	p := process.pkg
	rs, receiver := nativeInputOwner(p, run)
	cs, wrapped := nativeInputOwner(p, emptyExit)
	if rs == nil || receiver == nil || rs.Variadic() || rs.Params().Len() != 1 || rs.Results().Len() != 1 ||
		cs == nil || wrapped == nil || cs.Variadic() || cs.Params().Len() != 0 || cs.Results().Len() != 1 ||
		!types.Identical(rs.Params().At(0).Type(), types.NewSlice(types.Typ[types.String])) ||
		!types.Identical(rs.Results().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(cs.Results().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(wrapped.Type(), types.NewPointer(process.ops.printed)) ||
		len(run.Body.List) != 2 || len(emptyExit.Body.List) != 2 {
		return nil
	}
	fn, _ := p.Info.Defs[run.Name].(*types.Func)
	emptyFn, _ := p.Info.Defs[emptyExit.Name].(*types.Func)
	if fn == nil || emptyFn == nil {
		return nil
	}
	q := &nativeCLIExitSource{home: io, flags: flags, process: process, run: run}
	q.launcher = logicalDecl(p, io.argv.entry.producer)
	if q.launcher == nil || q.launcher.Body == nil || len(q.launcher.Body.List) != 1 {
		return nil
	}
	q.runCall, _ = ast.Unparen(nativeCLIProcessPlainReturn(q.launcher.Body.List[0])).(*ast.CallExpr)
	if q.runCall == nil || q.runCall.Ellipsis.IsValid() || len(q.runCall.Args) != 1 {
		return nil
	}
	method, _ := ast.Unparen(q.runCall.Fun).(*ast.SelectorExpr)
	if method == nil {
		return nil
	}
	s := p.Info.Selections[method]
	newCLI, _ := ast.Unparen(method.X).(*ast.UnaryExpr)
	if s == nil || s.Kind() != types.MethodVal || s.Obj() != fn || !types.Identical(s.Recv(), receiver.Type()) ||
		newCLI == nil || newCLI.Op != token.AND || !types.Identical(p.Info.TypeOf(newCLI), receiver.Type()) {
		return nil
	}
	lit, _ := ast.Unparen(newCLI.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 3 {
		return nil
	}
	for i, e := range lit.Elts {
		kv, _ := e.(*ast.KeyValueExpr)
		if kv == nil {
			return nil
		}
		sel, _ := ast.Unparen(kv.Value).(*ast.SelectorExpr)
		found, ok := io.argv.binding.fields[sel]
		role := [3]borrowedProcessFileRole{borrowedProcessStdin, borrowedProcessStdout, borrowedProcessStderr}[i]
		if !ok || found.role != role || found.field == nil ||
			role == borrowedProcessStderr && found.field != process.ops.stderr {
			return nil
		}
	}
	args, _ := ast.Unparen(q.runCall.Args[0]).(*ast.SliceExpr)
	if args == nil || args.Low == nil || args.Slice3 || args.High != nil || args.Max != nil {
		return nil
	}
	lo := p.Info.Types[args.Low].Value
	q.readArgs, _ = ast.Unparen(args.X).(*ast.SelectorExpr)
	if lo == nil || lo.Kind() != constant.Int || !constant.Compare(lo, token.EQL, constant.MakeInt64(1)) ||
		q.readArgs == nil || !io.argv.input.args[q.readArgs] {
		return nil
	}
	guard, _ := run.Body.List[0].(*ast.IfStmt)
	if guard == nil || guard.Else != nil || len(guard.Body.List) != 3 {
		return nil
	}
	a := nativeCLIProcessShort(guard.Init, 1)
	if a == nil {
		return nil
	}
	errLocal := nativeInputDef(p, a.Lhs[0])
	q.inner = nativeCLIProcessMethod(p, a.Rhs[0], receiver, flags.run, 1)
	if errLocal == nil || !nativeCLIProcessError(errLocal.Type()) || !nativeCLIProcessNotNil(p, guard.Cond, errLocal) ||
		q.inner == nil || q.inner.Ellipsis.IsValid() || nativeInputUse(p, q.inner.Args[0]) != rs.Params().At(0) {
		return nil
	}

	silent, _ := guard.Body.List[0].(*ast.IfStmt)
	q.marker, _, q.silentType, _ = nativeCLIExitCallAssert(p, silent, errLocal, "isEmptyError", nil, true)
	if q.marker == nil || len(silent.Body.List) != 1 {
		return nil
	}
	var label *types.Const
	q.format, label = nativeCLIProcessFormat(p, silent.Body.List[0], receiver, process.ops.stderr, errLocal, process.ops.format)
	if label == nil || process.formats[0] == nil || len(process.formats[0].Args) != 4 ||
		p.Info.Uses[nativeInputIdent(process.formats[0].Args[2])] != label {
		return nil
	}
	choose, _ := guard.Body.List[1].(*ast.IfStmt)
	var statusView *types.Var
	q.code, statusView, q.statusType, q.statusMethod = nativeCLIExitCallAssert(p, choose, errLocal, "ExitCode", types.Typ[types.Int], false)
	if statusView == nil || nativeInputUse(p, q.code.X) != errLocal || len(choose.Body.List) != 1 {
		return nil
	}
	methodSet := types.NewMethodSet(wrapped.Type())
	witness := methodSet.Lookup(q.statusMethod.Pkg(), q.statusMethod.Name())
	if witness == nil || witness.Obj() != emptyFn || !types.Implements(wrapped.Type(), q.silentType) {
		return nil
	}
	q.status = nativeCLIProcessMethod(p, nativeCLIProcessPlainReturn(choose.Body.List[0]), statusView, q.statusMethod, 0)
	q.fallback, q.success = nativeCLIExitConst(p, guard.Body.List[2]), nativeCLIExitConst(p, run.Body.List[1])
	if q.status == nil || q.status.Ellipsis.IsValid() || q.fallback == nil || q.success == nil ||
		!constant.Compare(q.success.Val(), token.EQL, constant.MakeInt64(0)) || constant.Sign(q.fallback.Val()) <= 0 {
		return nil
	}

	// The suppress-duplicate pointer still asks its live underlying cause
	// for a status. It must not become a constant success or a copied code.
	cause, _ := emptyExit.Body.List[0].(*ast.IfStmt)
	var causeType *types.Interface
	q.causeCode, statusView, causeType, q.causeMethod = nativeCLIExitCallAssert(p, cause, wrapped, "ExitCode", types.Typ[types.Int], false)
	shape, _ := process.ops.printed.Underlying().(*types.Struct)
	if statusView == nil || shape == nil || shape.NumFields() != 1 || len(cause.Body.List) != 1 ||
		!types.Identical(causeType, q.statusType) || !nativeCLIProcessField(p, q.causeCode.X, wrapped, shape.Field(0)) ||
		nativeCLIExitConst(p, emptyExit.Body.List[1]) != q.fallback {
		return nil
	}
	q.causeStatus = nativeCLIProcessMethod(p, nativeCLIProcessPlainReturn(cause.Body.List[0]), statusView, q.causeMethod, 0)
	if q.causeStatus == nil || q.causeStatus.Ellipsis.IsValid() {
		return nil
	}
	return q
}

type nativeCLIStatusRow struct {
	silent bool
	exit *types.Func
}

// Resolve only a real runtime variant from the already-checked nominal
// error owner. A no-method row is different from an unowned dynamic type,
// and the presence of a nil pointer in the variant does not remove methods.
func (q *nativeCLIExitSource) statusFor(t types.Type,
	ownsDynamic func(*Package, types.Type) bool,
) (nativeCLIStatusRow, bool) {
	if q == nil || q.process == nil || t == nil || q.silentType == nil || q.statusType == nil || q.statusMethod == nil ||
		ownsDynamic == nil || !ownsDynamic(q.process.pkg, t) || !types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nativeCLIStatusRow{}, false
	}
	if _, unknown := t.Underlying().(*types.Interface); unknown {
		return nativeCLIStatusRow{}, false
	}
	row := nativeCLIStatusRow{silent: types.Implements(t, q.silentType)}
	if types.Implements(t, q.statusType) {
		s := types.NewMethodSet(t).Lookup(q.statusMethod.Pkg(), q.statusMethod.Name())
		if s == nil {
			return nativeCLIStatusRow{}, false
		}
		row.exit, _ = s.Obj().(*types.Func)
		if row.exit == nil {
			return nativeCLIStatusRow{}, false
		}
	}
	return row, true
}

type nativeCLIExitAuthorities struct {
	process func(*nativeCLIProcessSource) bool
	runInternal, stderr func(*Package, *ast.CallExpr, *types.Func) bool
	nominalMethods func(*nativeCLIExitSource) bool
}

func (q *nativeCLIExitSource) ready(c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	a nativeCLIExitAuthorities,
) bool {
	return q != nil && q.home != nil && q.flags != nil && q.process != nil &&
		c != nil && init != nil && io != nil && io.init == init && io.prepare == q.home &&
		c.closedPackageInit == init && io.process != nil && io.process.argv != nil &&
		io.process.argv == q.home.argv && c.terminalExit != nil && c.terminalExit == io.process.argv.terminal &&
		io.process.io != nil && c.borrowedProcessIO == io.process.io &&
		c.processInput != nil && c.processInput == io.process.argv.input && c.processInput.args[q.readArgs] &&
		a.process != nil && a.runInternal != nil && a.stderr != nil && a.nominalMethods != nil &&
		a.process(q.process) && a.runInternal(q.process.pkg, q.inner, q.flags.run) &&
		a.stderr(q.process.pkg, q.format, q.process.ops.format) && a.nominalMethods(q)
}
