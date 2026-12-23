package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
)

// This is the original live noColor setup. It does not replace the
// palette, the terminal provider or any of the CLI's output calls.
type nativeCLIColorBootstrap struct {
	flags *nativeCLIPositionalFlagSources
	io *preparedNativeCommandIO
	file *ast.File
	noColor *types.Var
	restore *ast.DeferStmt
	override, environment, palette *ast.IfStmt
	getenv [3]*ast.CallExpr
	terminal *inheritedTerminalAssertion
	set *ast.CallExpr
	setColor *types.Func
}

func nativeCLIColorFlag(p *Package, x ast.Expr, v *types.Var, long, short string) bool {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil || nativeInputUse(p, sel.X) != v {
		return false
	}
	s := p.Info.Selections[sel]
	st, _ := v.Type().Underlying().(*types.Struct)
	if s == nil || s.Kind() != types.FieldVal || s.Indirect() || len(s.Index()) != 1 || st == nil {
		return false
	}
	i := s.Index()[0]
	if i < 0 || i >= st.NumFields() || st.Field(i) != s.Obj() || !types.Identical(st.Field(i).Type(), types.Typ[types.Bool]) {
		return false
	}
	tag := reflect.StructTag(st.Tag(i))
	return tag.Get("long") == long && tag.Get("short") == short
}

func nativeCLIColorEnv(p *Package, io *preparedNativeCommandIO, x ast.Expr, key string) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if io.aux.binding == nil || io.aux.binding.binding == nil || io.aux.binding.binding.Imported() == nil {
		return nil
	}
	os := io.aux.binding.binding.Imported()
	getenv, _ := os.Scope().Lookup("Getenv").(*types.Func)
	if os.Path() != "os" || !nativeCLIProcessImportFunction(p, call, getenv, 1) ||
		!io.aux.getenv[call] || !nativeEnvironStringConstant(p, call.Args[0], key) {
		return nil
	}
	bindingID := nativeInputIdent(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	if p.Info.Uses[bindingID] != io.aux.binding.binding {
		return nil
	}
	return call
}

func nativeCLIColorStore(p *Package, stmt ast.Stmt, target *types.Var) ast.Expr {
	s, _ := stmt.(*ast.AssignStmt)
	if s == nil || s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 ||
		nativeInputUse(p, s.Lhs[0]) != target {
		return nil
	}
	return s.Rhs[0]
}

func nativeCLIColorRestore(p *Package, s ast.Stmt, g *types.Var) *ast.DeferStmt {
	deferStmt, _ := s.(*ast.DeferStmt)
	if deferStmt == nil || deferStmt.Call == nil || deferStmt.Call.Ellipsis.IsValid() ||
		len(deferStmt.Call.Args) != 1 || nativeInputUse(p, deferStmt.Call.Args[0]) != g {
		return nil
	}
	closure, _ := ast.Unparen(deferStmt.Call.Fun).(*ast.FuncLit)
	if closure == nil || closure.Body == nil || len(closure.Body.List) != 1 {
		return nil
	}
	sig, _ := p.Info.TypeOf(closure).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Bool]) ||
		nativeInputUse(p, nativeCLIColorStore(p, closure.Body.List[0], g)) != sig.Params().At(0) {
		return nil
	}
	return deferStmt
}

func prepareNativeCLIColorBootstrap(flags *nativeCLIPositionalFlagSources, io *preparedNativeCommandIO,
	file *ast.File, set *types.Func, terminalPackage *types.Package, output *types.Var,
) *nativeCLIColorBootstrap {
	if flags == nil || flags.pkg == nil || flags.options == nil || flags.run == nil ||
		io == nil || io.aux == nil || io.aux.pkg != flags.pkg || io.compiler == nil || io.argv == nil ||
		io.argv.owner == nil || io.argv.owner.p != flags.pkg || io.argv.binding == nil ||
		set == nil || set.Pkg() != flags.pkg.Type || set.Parent() != flags.pkg.Type.Scope() ||
		file == nil || !slices.Contains(flags.pkg.Files, file) || terminalPackage == nil || output == nil ||
		nativeInputCanonical(output.Type(), "io", "Writer") == nil {
		return nil
	}
	ps, _ := set.Type().(*types.Signature)
	if ps == nil || ps.Recv() != nil || ps.Variadic() || ps.Params().Len() != 1 || ps.Results().Len() != 1 ||
		!types.Identical(ps.Params().At(0).Type(), types.Typ[types.String]) ||
		!nativeCLIProcessError(ps.Results().At(0).Type()) {
		return nil
	}
	p := flags.pkg
	run := logicalDecl(p, flags.run)
	sig, recv := nativeInputOwner(p, run)
	if sig == nil || recv == nil || !slices.Contains(file.Decls, ast.Decl(run)) {
		return nil
	}
	stdout := 0
	for _, role := range io.argv.binding.fields {
		if role.field == output && role.role == borrowedProcessStdout {
			stdout++
		}
	}
	if stdout != 1 {
		return nil
	}

	var out *nativeCLIColorBootstrap
	body := run.Body.List
	for i := 1; i+1 < len(body); i++ {
		choose, _ := body[i].(*ast.IfStmt)
		palette, _ := body[i+1].(*ast.IfStmt)
		if choose == nil || choose.Init != nil || len(choose.Body.List) != 1 ||
			palette == nil || palette.Init != nil || palette.Else != nil || len(palette.Body.List) != 1 {
			continue
		}
		force := terminalBinary(choose.Cond, token.LOR)
		if force == nil || !nativeCLIColorFlag(p, force.X, flags.options, "color-output", "C") ||
			!nativeCLIColorFlag(p, force.Y, flags.options, "monochrome-output", "M") {
			continue
		}
		env, _ := choose.Else.(*ast.IfStmt)
		if env == nil || env.Init != nil || len(env.Body.List) != 1 {
			return nil
		}
		tty, _ := env.Else.(*ast.BlockStmt)
		if tty == nil || len(tty.List) != 2 {
			return nil
		}
		inherited := planInheritedTerminalAssertion(p, file, tty, 0, terminalPackage, output)
		if inherited == nil || !nativeCLIProcessField(p, inherited.writer, recv, output) {
			return nil
		}
		g := inherited.result
		if g.Pkg() != p.Type || g.Parent() != p.Type.Scope() || !types.Identical(g.Type(), types.Typ[types.Bool]) ||
			!nativeCLIColorFlag(p, nativeCLIColorStore(p, choose.Body.List[0], g), flags.options, "monochrome-output", "M") ||
			!nativeCLIProcessBuiltin(p, nativeCLIColorStore(p, env.Body.List[0], g), "true") {
			return nil
		}
		restore := nativeCLIColorRestore(p, body[i-1], g)
		lookup := terminalBinary(env.Cond, token.LOR)
		if restore == nil || lookup == nil {
			return nil
		}
		no := terminalBinary(lookup.X, token.NEQ)
		dumb := terminalBinary(lookup.Y, token.EQL)
		if no == nil || dumb == nil || !nativeEnvironStringConstant(p, no.Y, "") || !nativeEnvironStringConstant(p, dumb.Y, "dumb") {
			return nil
		}
		noColor := nativeCLIColorEnv(p, io, no.X, "NO_COLOR")
		term := nativeCLIColorEnv(p, io, dumb.X, "TERM")
		not, _ := ast.Unparen(palette.Cond).(*ast.UnaryExpr)
		custom, _ := palette.Body.List[0].(*ast.IfStmt)
		if noColor == nil || term == nil || not == nil || not.Op != token.NOT || nativeInputUse(p, not.X) != g ||
			custom == nil || custom.Else != nil || len(custom.Body.List) != 1 {
			return nil
		}
		got := nativeCLIProcessShort(custom.Init, 1)
		if got == nil {
			return nil
		}
		colors := nativeInputDef(p, got.Lhs[0])
		get := nativeCLIColorEnv(p, io, got.Rhs[0], "GOJQ_COLORS")
		nonempty := terminalBinary(custom.Cond, token.NEQ)
		if colors == nil || get == nil || nonempty == nil || nativeInputUse(p, nonempty.X) != colors ||
			!nativeEnvironStringConstant(p, nonempty.Y, "") {
			return nil
		}
		apply, _ := custom.Body.List[0].(*ast.IfStmt)
		if apply == nil || apply.Else != nil || len(apply.Body.List) != 1 {
			return nil
		}
		do := nativeCLIProcessShort(apply.Init, 1)
		if do == nil {
			return nil
		}
		errLocal := nativeInputDef(p, do.Lhs[0])
		setCall, _ := ast.Unparen(do.Rhs[0]).(*ast.CallExpr)
		if errLocal == nil || !nativeCLIProcessError(errLocal.Type()) || !nativeCLIProcessNotNil(p, apply.Cond, errLocal) ||
			nativeInputUse(p, nativeCLIProcessPlainReturn(apply.Body.List[0])) != errLocal ||
			setCall == nil || setCall.Ellipsis.IsValid() || len(setCall.Args) != 1 ||
			nativeCLIPositionalIdentFunc(p.Info, setCall.Fun) != set || nativeInputUse(p, setCall.Args[0]) != colors ||
			out != nil {
			return nil
		}
		out = &nativeCLIColorBootstrap{flags, io, file, g, restore, choose, env, palette,
			[3]*ast.CallExpr{noColor, term, get}, inherited, setCall, set}
	}
	return out
}

type nativeCLIColorAuthorities struct {
	terminal func(*Package, *ast.File, *inheritedTerminalAssertion, *borrowedProcessIOPlan) bool
	restore func(*Package, *ast.DeferStmt, *types.Var) bool
	palette func(*Package, *ast.CallExpr, *types.Func) bool
}

// The same native stdout Writer (including a genuinely failed Fd assertion
// when a producer does not expose one) belongs to the terminal provider.
// This function does not convert arbitrary io.Writer values to a descriptor.
func (q *nativeCLIColorBootstrap) ready(c *Compiler, init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	a nativeCLIColorAuthorities,
) bool {
	if q == nil || q.flags == nil || q.io == nil || c == nil || init == nil || io == nil || io.init != init || io.prepare != q.io ||
		c.closedPackageInit != init || !c.closedInitGlobal(q.noColor) ||
		io.process == nil || io.process.argv == nil || io.process.argv != q.io.argv || io.process.io == nil ||
		c.processInput == nil || c.processInput != io.process.argv.input || c.borrowedProcessIO != io.process.io ||
		a.terminal == nil || a.restore == nil || a.palette == nil ||
		!a.terminal(q.flags.pkg, q.file, q.terminal, io.process.io) ||
		!a.restore(q.flags.pkg, q.restore, q.noColor) || !a.palette(q.flags.pkg, q.set, q.setColor) {
		return false
	}
	for _, getenv := range q.getenv {
		if !c.processInput.getenv[getenv] {
			return false
		}
	}
	return true
}
