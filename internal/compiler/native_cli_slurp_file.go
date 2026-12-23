package compiler

import (
	_ "embed"
	"go/ast"
	"go/token"
	"go/types"
)

//go:embed runtime/cli_slurp_file.rs
var nativeCLISlurpFileRuntime []byte

// This supplier is separate from the original recurring main-input
// chooser. Its nil stdin must stay nil even for a filename exactly "-".
type nativeCLISlurpFileSource struct {
	source  *nativeCLIInputIterSource
	live    *liveLogicalInputRuntime
	files   *nativeCLIFilesInput
	slurp   *nativeCLISlurpInput
	fn      *types.Func
	caller  *ast.CallExpr
	decl    *ast.FuncDecl
	name    *types.Var
	plain   *types.Func
	names   *ast.CompositeLit
	file    *ast.CallExpr
	wrap    *ast.CallExpr
	pull    *ast.CallExpr
	close   *ast.CallExpr
	assert  *ast.TypeAssertExpr
	err     *types.Var
	failure *ast.ReturnStmt
	success *ast.ReturnStmt
}

func prepareNativeCLISlurpFile(src *nativeCLIInputIterSource, live *liveLogicalInputRuntime,
	files *nativeCLIFilesInput, slurp *nativeCLISlurpInput, fn *types.Func,
) *nativeCLISlurpFileSource {
	if src == nil || src.cli == nil || src.cli.Info == nil || src.cli.Type == nil || src.roster == nil ||
		live == nil || live.pkg != src.cli || live.files == nil || live.ingress == nil || live.ingress.plain == nil ||
		live.ingress.pkg != src.cli || live.ingress.next == nil ||
		files == nil || files.src != src || files.factory == nil || files.factory.fn == nil || files.io == nil ||
		live.files.binding != files.io || slurp == nil || slurp.source != src ||
		slurp.factory == nil || slurp.factory.fn == nil || slurp.factory.owner == nil || slurp.factory.address == nil ||
		src.roster.factories[slurp.factory.fn] != slurp.factory || src.box[slurp.factory.address] != slurp.factory ||
		slurp.port.owner != slurp.factory.owner || slurp.append == nil || slurp.finish == nil ||
		slurp.slice == nil || !types.Identical(slurp.slice, types.NewSlice(types.Universe.Lookup("any").Type())) ||
		fn == nil || fn.Pkg() != src.cli.Type {
		return nil
	}
	p := src.cli
	sig, _ := fn.Type().(*types.Signature)
	d := logicalDecl(p, fn)
	if d == nil || d.Recv != nil || d.Body == nil || len(d.Body.List) != 5 ||
		sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		sig.Results().Len() != 2 || !exactRecursiveEmptyInterface(sig.Results().At(0).Type()) ||
		!goError(sig.Results().At(1).Type()) {
		return nil
	}
	plain := live.ingress.plain.constructor
	seed := src.roster.factories[plain]
	if plain == nil || seed == nil || seed.owner == nil || seed.address == nil || src.box[seed.address] != seed ||
		src.ports[seed.owner].nextBody == nil ||
		p.Info.Defs[src.ports[seed.owner].nextBody.Name] != live.ingress.next {
		return nil
	}
	if _, ok := live.ingress.plainValueFamily(live.producer, plain); !ok {
		return nil
	}
	info, b := p.Info, d.Body.List
	bind, _ := b[0].(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 {
		return nil
	}
	iter, _ := logicalID(info, bind.Lhs[0], true).(*types.Var)
	wrap := logicalCall(bind.Rhs[0])
	if iter == nil || !types.Identical(iter.Type(), src.carrier) || wrap == nil ||
		wrap.Ellipsis.IsValid() || len(wrap.Args) != 1 || logicalID(info, wrap.Fun, false) != slurp.factory.fn ||
		!types.Identical(info.TypeOf(wrap), src.carrier) {
		return nil
	}
	factory := logicalCall(wrap.Args[0])
	if factory == nil || factory.Ellipsis.IsValid() || len(factory.Args) != 3 ||
		logicalID(info, factory.Fun, false) != files.factory.fn ||
		logicalID(info, factory.Args[0], false) != plain ||
		files.make == nil || !types.Identical(plain.Type(), files.make.Type()) ||
		!nativeCLINullIsNil(info, factory.Args[2]) {
		return nil
	}
	names, _ := ast.Unparen(factory.Args[1]).(*ast.CompositeLit)
	name := sig.Params().At(0)
	if names == nil || len(names.Elts) != 1 || !types.Identical(info.TypeOf(names), types.NewSlice(types.Typ[types.String])) ||
		logicalID(info, names.Elts[0], false) != name {
		return nil
	}
	deferred, _ := b[1].(*ast.DeferStmt)
	result, _ := b[2].(*ast.AssignStmt)
	if deferred == nil || result == nil || result.Tok != token.DEFINE || len(result.Lhs) != 2 || len(result.Rhs) != 1 {
		return nil
	}
	pull := logicalCall(result.Rhs[0])
	value, _ := logicalID(info, result.Lhs[0], true).(*types.Var)
	blank, _ := ast.Unparen(result.Lhs[1]).(*ast.Ident)
	if value == nil || !exactRecursiveEmptyInterface(value.Type()) || blank == nil || blank.Name != "_" ||
		!nativeCLISlurpFilePort(info, deferred.Call, iter, src.close) ||
		!nativeCLISlurpFilePort(info, pull, iter, src.next) {
		return nil
	}
	guard, _ := b[3].(*ast.IfStmt)
	if guard == nil || guard.Else != nil || guard.Body == nil || len(guard.Body.List) != 1 {
		return nil
	}
	checked, _ := guard.Init.(*ast.AssignStmt)
	if checked == nil || checked.Tok != token.DEFINE || len(checked.Lhs) != 2 || len(checked.Rhs) != 1 {
		return nil
	}
	err, _ := logicalID(info, checked.Lhs[0], true).(*types.Var)
	ok, _ := logicalID(info, checked.Lhs[1], true).(*types.Var)
	test, _ := ast.Unparen(checked.Rhs[0]).(*ast.TypeAssertExpr)
	bad, _ := guard.Body.List[0].(*ast.ReturnStmt)
	good, _ := b[4].(*ast.ReturnStmt)
	if err == nil || !goError(err.Type()) || ok == nil || !types.Identical(ok.Type(), types.Typ[types.Bool]) ||
		test == nil || test.Type == nil || !goError(info.TypeOf(test.Type)) ||
		logicalID(info, test.X, false) != value || logicalID(info, guard.Cond, false) != ok ||
		bad == nil || len(bad.Results) != 2 || !nativeCLINullIsNil(info, bad.Results[0]) ||
		logicalID(info, bad.Results[1], false) != err || good == nil || len(good.Results) != 2 ||
		logicalID(info, good.Results[0], false) != value || !nativeCLINullIsNil(info, good.Results[1]) {
		return nil
	}
	var caller *ast.CallExpr
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			call, _ := n.(*ast.CallExpr)
			if call == nil || logicalID(info, call.Fun, false) != fn {
				continue
			}
			if caller != nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
				!types.Identical(info.TypeOf(call.Args[0]), types.Typ[types.String]) {
				return nil
			}
			caller = call
		}
	}
	if caller == nil {
		return nil
	}
	checkedCaller, _ := ast.Unparen(caller.Fun).(*ast.Ident)
	for id, obj := range info.Uses {
		if obj == fn && id != checkedCaller {
			return nil
		}
	}
	return &nativeCLISlurpFileSource{
		source: src, live: live, files: files, slurp: slurp, fn: fn, caller: caller, decl: d, name: name,
		plain: plain, names: names, file: factory, wrap: wrap, pull: pull, close: deferred.Call,
		assert: test, err: err, failure: bad, success: good,
	}
}

func nativeCLISlurpFilePort(info *types.Info, call *ast.CallExpr, receiver *types.Var, want *types.Func) bool {
	if want == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return false
	}
	s, got := logicalSelector(info, call.Fun, types.MethodVal, receiver)
	return s != nil && got != nil && got.Obj() == want
}

type nativeCLISlurpFileProviders struct {
	files    nativeCLIFilesProviders
	slurp    nativeCLISlurpProviders
	boxError func(*Package, *ast.TypeAssertExpr, *ast.ReturnStmt, *types.Var) bool
	// Supplies only the real atom for the exact original numbered
	// factory and this call's proved read-only lease ports.
	operands func(*Package, *types.Func, *ast.CallExpr, *ast.CompositeLit, *nativeInputFileBinding) (factory, ports string)
	// The stored deferred Close is the actual nonpanicking chain:
	// Slurp Close -> same Files Close -> nil or the exact owned lease.
	// A generic user callback or an unclassified Rust unwind is not a proof.
	deferClose func(*Package, *ast.CallExpr, *ast.CallExpr, *nativeCLISlurpInput, *nativeCLIFilesInput) bool
}

type preparedNativeCLISlurpFile struct {
	p      *nativeCLISlurpFileSource
	c      *Compiler
	init   *closedPackageInitPlan
	atom   string
	ports  string
}

func (q *nativeCLISlurpFileSource) prepare(c *Compiler, init *closedPackageInitPlan,
	ports nativeCLISlurpFileProviders,
) *preparedNativeCLISlurpFile {
	if q == nil || c == nil || init == nil || q.source == nil || q.live == nil ||
		!q.live.matchesStartup(c, init, q.live.files) || ports.boxError == nil ||
		ports.operands == nil || ports.deferClose == nil ||
		!q.files.ready(q.source, q.files.factory.fn, ports.files) ||
		!q.slurp.ready(c, q.source, q.slurp.factory.fn, ports.slurp) {
		return nil
	}
	p := q.source.cli
	if !ports.boxError(p, q.assert, q.failure, q.err) ||
		!ports.deferClose(p, q.close, q.wrap, q.slurp, q.files) {
		return nil
	}
	make, filePorts := ports.operands(p, q.plain, q.file, q.names, q.files.io)
	if make == "" || filePorts == "" {
		return nil
	}
	return &preparedNativeCLISlurpFile{p: q, c: c, init: init, atom: make, ports: filePorts}
}

func (r *preparedNativeCLISlurpFile) installed(c *Compiler) bool {
	return r != nil && r.p != nil && r.c == c && c != nil &&
		c.closedPackageInit == r.init && c.liveLogicalInput == r.p.live &&
		c.usesErrorValues() && c.pkgs[r.p.source.cli.Type.Path()] == r.p.source.cli
}

// The optional E argument owner can recognize its real call without
// recomputing the source body or accidentally accepting another supplier.
func (r *preparedNativeCLISlurpFile) owns(c *Compiler, p *Package, call *ast.CallExpr, fn *types.Func) bool {
	return r.installed(c) && p == r.p.source.cli && fn == r.p.fn && call != nil && call == r.p.caller &&
		!call.Ellipsis.IsValid() && len(call.Args) == 1 &&
		logicalID(p.Info, call.Fun, false) == fn
}

func (r *preparedNativeCLISlurpFile) renderBody(e Emitter, d *ast.FuncDecl) string {
	if !r.installed(e.c) || e.p != r.p.source.cli || d != r.p.decl ||
		!e.production() || e.genericName != "" {
		return ""
	}
	name := e.object(r.p.name, r.p.name.Name())
	return "return crate::go_cli_slurp_file::slurp_file(" + name + ", " + r.atom + ", " + r.ports + ");\n"
}
