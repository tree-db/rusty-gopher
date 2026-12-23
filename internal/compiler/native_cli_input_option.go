package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The actual CLI WithInputIter argument is the iterator captured at the
// Compile call. In particular, InputNull can replace the CLI local
// later, and it must not replace the stored Go compiler option.
type nativeCLIInputOptionSource struct {
	cli      *nativeCLIArgumentValues
	core     *nativeRetainedInputOption
	carrier  *types.Named
	ctor     *ast.CallExpr
	live     *types.Var
	close    *ast.DeferStmt
	compile  *ast.CallExpr
	option   *ast.CallExpr
	capture  *ordinaryRetainedLiteral
}

func prepareNativeCLIInputOptionSource(cli *nativeCLIArgumentValues, core *nativeRetainedInputOption,
	compile, create *types.Func, carrier *types.Named) *nativeCLIInputOptionSource {
	if cli == nil || cli.p == nil || cli.run == nil || cli.withVars == nil || core == nil || core.pkg == nil ||
		core.apply == nil || core.parameter == nil || core.factory == nil || core.bind.protocol == nil ||
		compile == nil || create == nil || carrier == nil || !types.AssignableTo(carrier, core.bind.protocol) {
		return nil
	}
	p := cli.p
	if p.Info == nil || p.Type == nil || carrier.Obj().Pkg() != p.Type ||
		create.Pkg() != p.Type || compile.Pkg() != core.pkg.Type || core.bind.factory.Pkg() != core.pkg.Type {
		return nil
	}
	d := logicalDecl(p, cli.run)
	if d == nil || d.Body == nil {
		return nil
	}
	par := parentNodes(d.Body)
	c, _ := closedCallableParent(par, cli.withVars).(*ast.CallExpr)
	if c == nil || !nativeCLIArgumentImportedCall(p, c, compile) {
		return nil
	}
	bind, _ := closedCallableParent(par, c).(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 2 || len(bind.Rhs) != 1 || ast.Unparen(bind.Rhs[0]) != c {
		return nil
	}
	var option *ast.CallExpr
	for _, arg := range c.Args {
		call, _ := ast.Unparen(arg).(*ast.CallExpr)
		if call == nil || !nativeCLIArgumentImportedCall(p, call, core.bind.factory) {
			continue
		}
		if option != nil || len(call.Args) != 1 {
			return nil
		}
		option = call
	}
	if option == nil {
		return nil
	}
	live := ordinaryIteratorVariable(p.Info, option.Args[0])
	if live == nil || !types.Identical(live.Type(), carrier) {
		return nil
	}
	var created *ast.CallExpr
	var close *ast.DeferStmt
	for i, stmt := range d.Body.List {
		if stmt != bind || i < 2 {
			continue
		}
		first := nativeVMF64Assignment(d.Body.List[i-2], token.DEFINE, 1, 1)
		closer, _ := d.Body.List[i-1].(*ast.DeferStmt)
		if first == nil || closer == nil || closer.Call == nil || !types.Identical(live.Type(), carrier) ||
			ordinaryKeysDefined(p.Info, first.Lhs[0]) != live {
			return nil
		}
		call, sel := nativeRetainedInputMethod(p, first.Rhs[0], create, 1)
		end, _ := ast.Unparen(closer.Call.Fun).(*ast.SelectorExpr)
		if call == nil || !nativeVMWireStackRef(p, sel.X, cli.owner) ||
			end == nil || closer.Call.Ellipsis.IsValid() || len(closer.Call.Args) != 0 ||
			!nativeVMWireStackRef(p, end.X, live) {
			return nil
		}
		s := p.Info.Selections[end]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 ||
			!types.Identical(s.Recv(), carrier) {
			return nil
		}
		m, _ := s.Obj().(*types.Func)
		if m == nil || m.Name() != "Close" {
			return nil
		}
		cs := m.Type().(*types.Signature)
		if cs.Params().Len() != 0 || cs.Results().Len() != 1 || !goError(cs.Results().At(0).Type()) {
			return nil
		}
		created, close = call, closer
	}
	if created == nil || close == nil {
		return nil
	}
	owned := map[*types.Var]ordinaryRetainedCaptureKind{core.parameter: ordinaryRetainedValue}
	capture := planOrdinaryRetainedLiteral(core.pkg, core.factory, core.apply, owned)
	if capture == nil || len(capture.captures) != 1 || capture.captures[0].object != core.parameter ||
		capture.captures[0].kind != ordinaryRetainedValue {
		return nil
	}
	return &nativeCLIInputOptionSource{cli, core, carrier, created, live, close, c, option, capture}
}

type nativeCLIInputOptionReady struct {
	source *nativeCLIInputOptionSource
	c      *Compiler
	init   *closedPackageInitPlan
	pull   *ordinaryOwnedPullProtocol
}

// The concrete CLI InputIter must be the same already-prepared live
// receiver, and actual normalization must leave error payloads intact
// and still use the genuine core numeric/collection providers.
func (q *nativeCLIInputOptionSource) finish(c *Compiler, init *closedPackageInitPlan, pull *ordinaryOwnedPullProtocol,
	ownsCLI func(*Package, *types.Named, *ast.CallExpr, *ast.DeferStmt, *types.Var, *ast.CallExpr, *ordinaryOwnedPullProtocol) bool,
	ownsNormalizedPull func(*Package, *ast.CallExpr, *ast.CallExpr, *ast.CallExpr) bool) *nativeCLIInputOptionReady {
	if q == nil || c == nil || init == nil || pull == nil || pull.iface != q.core.bind.protocol ||
		!pull.calls[q.core.next] || !pull.pkgs[q.core.pkg] || ownsCLI == nil || ownsNormalizedPull == nil ||
		!ownsCLI(q.cli.p, q.carrier, q.ctor, q.close, q.live, q.option, pull) ||
		!ownsNormalizedPull(q.core.pkg, q.core.next, q.core.normalized, q.core.exhausted) {
		return nil
	}
	return &nativeCLIInputOptionReady{q, c, init, pull}
}

func (q *nativeCLIInputOptionReady) active(c *Compiler) bool {
	if q == nil || c == nil || q.c != c || c.closedPackageInit != q.init || c.ordinaryOwnedPull != q.pull ||
		!c.hasOrdinaryAnyDataRole(q.source.core.pkg) || !c.hasOrdinaryAnyDataRole(q.source.cli.p) {
		return false
	}
	g := c.ordinaryRetainedOptions[q.source.core.pkg.Type]
	return g != nil && g.input == q && g.literals[q.source.core.apply] == q.source.capture
}

func (q *nativeCLIInputOptionReady) cliRust(e Emitter, site *ast.CallExpr) string {
	if !q.active(e.c) || e.p != q.source.cli.p || e.test || e.genericName != "" || site != q.source.option {
		return ""
	}
	fn := q.source.core.bind.factory
	old := e.eval(site.Args[0], q.source.carrier)
	// Share the canonical retained Pull descriptor, not a new
	// wrapper around Next. The existing adapter distinguishes a nil
	// interface from a typed-nil owner.
	return "{ let _g_cli_iter = " + old + "; " + e.object(fn, fn.Name()) +
		"(_g_cli_iter.as_pull()) }"
}

func (q *nativeCLIInputOptionReady) exhaustedRust(e Emitter, expr ast.Expr, want types.Type) string {
	if !q.active(e.c) || e.p != q.source.core.pkg || e.test || e.genericName != "" ||
		ast.Unparen(expr) != q.source.core.exhausted || !e.ordinaryAnyType(want) || !e.c.usesErrorValues() {
		return ""
	}
	code := e.eval(expr, e.p.Info.TypeOf(expr))
	e.c.usesOrdinaryIteratorErrors = true
	return "match " + code + " { Some(_g_error) => " + ordinaryAnyRustType +
		"::Error(_g_error), None => " + ordinaryAnyRustType + "::Nil }"
}
