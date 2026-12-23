package compiler

import (
	"bytes"
	"go/ast"
	"go/token"
	"go/types"
)

// This reusable offer does not qualify an import, install a phase, or
// select a named/synthetic application body. The same package and standard
// dependency objects are required after the real command plan commits.
type preparedNativeCommandLgammaSource struct {
	compiler *Compiler
	pkg *Package
	stock *types.Package
	fn *types.Func
	math *stockExternalMathLgamma
	sites map[*ast.CallExpr]*ast.FuncDecl
}

type emittedNativeCommandLgamma struct {
	source *preparedNativeCommandLgammaSource
	init *closedPackageInitPlan
	used bool
	rendered map[*ast.CallExpr]bool
}

func nativeLgammaSingleResultWrapper(p *Package, d *ast.FuncDecl) *ast.CallExpr {
	if p == nil || p.Info == nil || d == nil || d.Recv != nil || d.Body == nil || len(d.Body.List) != 2 {
		return nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type {
		return nil
	}
	s, _ := f.Type().(*types.Signature)
	if s == nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.Float64]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return nil
	}
	move, _ := d.Body.List[0].(*ast.AssignStmt)
	ret, _ := d.Body.List[1].(*ast.ReturnStmt)
	if move == nil || move.Tok != token.ASSIGN || len(move.Lhs) != 2 || len(move.Rhs) != 1 ||
		ret == nil || len(ret.Results) != 1 {
		return nil
	}
	dst, _ := ast.Unparen(move.Lhs[0]).(*ast.Ident)
	drop, _ := ast.Unparen(move.Lhs[1]).(*ast.Ident)
	read, _ := ast.Unparen(ret.Results[0]).(*ast.Ident)
	call, _ := ast.Unparen(move.Rhs[0]).(*ast.CallExpr)
	if dst == nil || drop == nil || drop.Name != "_" || read == nil || call == nil ||
		call.Ellipsis.IsValid() || len(call.Args) != 1 || p.Info.Uses[dst] != s.Params().At(0) ||
		p.Info.Uses[read] != s.Params().At(0) {
		return nil
	}
	arg, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
	if arg == nil || p.Info.Uses[arg] != s.Params().At(0) {
		return nil
	}
	return call
}

func (c *Compiler) prepareNativeCommandLgammaSource(p *Package, stock *types.Package,
	trig *preparedNativeStockTrig, scalars *preparedNativeStockIEEE) *preparedNativeCommandLgammaSource {
	if c == nil || p == nil || p.Type == nil || p.Info == nil || p.ForTest != "" ||
		c.pkgs[p.ImportPath] != p || c.heapProfileName != heapMode || stock == nil || stock.Path() != "math" ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, stockExternalMathLgammaPins) {
		return nil
	}
	item := func(name string) *types.Func {
		f, _ := stock.Scope().Lookup(name).(*types.Func)
		return f
	}
	fn := item("Lgamma")
	if fn == nil {
		return nil
	}
	sg, _ := fn.Type().(*types.Signature)
	if sg == nil || sg.Recv() != nil || sg.TypeParams().Len() != 0 || sg.Variadic() ||
		sg.Params().Len() != 1 || !types.Identical(sg.Params().At(0).Type(), types.Typ[types.Float64]) ||
		sg.Results().Len() != 2 || !types.Identical(sg.Results().At(0).Type(), types.Typ[types.Float64]) ||
		!types.Identical(sg.Results().At(1).Type(), types.Typ[types.Int]) {
		return nil
	}
	m := &stockExternalMathLgamma{trig:trig, scalars:scalars,
		sin:item("Sin"),cos:item("Cos"),log:item("Log"),modf:item("Modf")}
	if !m.exact(c) || trig.stock != stock {
		return nil
	}
	prepared := &preparedNativeCommandLgammaSource{compiler:c,pkg:p,stock:stock,fn:fn,math:m,
		sites:map[*ast.CallExpr]*ast.FuncDecl{}}
	seen := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			f, _ := decl.(*ast.FuncDecl)
			call := nativeLgammaSingleResultWrapper(p, f)
			if call == nil || c.standardImportedFunc(p, call) != fn {
				continue
			}
			sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if sel == nil || p.Info.Selections[sel] != nil || p.Info.Uses[sel.Sel] != fn {
				return nil
			}
			seen[sel.Sel] = true
			prepared.sites[call] = f
		}
	}
	if len(prepared.sites) == 0 {
		return nil
	}
	for _, file := range p.Files {
		ok := true
		ast.Inspect(file, func(n ast.Node) bool {
			if id, yes := n.(*ast.Ident); yes && p.Info.Uses[id] == fn && !seen[id] {
				ok = false
			}
			return ok
		})
		if !ok {
			return nil
		}
	}
	return prepared
}

func (q *preparedNativeCommandLgammaSource) owns(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	return q != nil && p == q.pkg && fn == q.fn && q.sites[call] != nil &&
		nativeLgammaSingleResultWrapper(p,q.sites[call]) == call && q.compiler.standardImportedFunc(p,call) == fn
}

// The final outer owner uses this only after the actual initializer plan
// and the same native scalar providers were committed. An unavailable
// dependency is not permission to rewrite the original numerical call.
func (q *preparedNativeCommandLgammaSource) afterInit(c *Compiler, init *closedPackageInitPlan) *emittedNativeCommandLgamma {
	if q == nil || c == nil || q.compiler != c || q.math == nil || init == nil || init.stockTestOnly || c.closedPackageInit != init ||
		c.nativeStockTrig != q.math.trig || c.nativeStockIEEE != q.math.scalars || !q.math.exact(c) {
		return nil
	}
	owners:=0
	for _, u := range init.units {if u.pkg==q.pkg{owners++}}
	if owners!=1{return nil}
	return &emittedNativeCommandLgamma{source:q,init:init,rendered:make(map[*ast.CallExpr]bool)}
}

func (q *emittedNativeCommandLgamma) render(e Emitter, call *ast.CallExpr) string {
	if q == nil || q.source == nil || q.rendered==nil || e.c == nil || !e.production() || e.genericName!="" ||
		q.source.compiler != e.c || q.init != e.c.closedPackageInit || !q.source.owns(e.p,call,q.source.fn) {
		return ""
	}
	m := q.source.math
	if e.c.nativeStockTrig != m.trig || e.c.nativeStockIEEE != m.scalars || !m.exact(e.c) ||
		!m.trig.markUse(e,m.sin) || !m.trig.markUse(e,m.cos) ||
		m.scalars.renderProvedFunction(e,m.log,"log_amd64") == "" ||
		m.scalars.renderProvedFunction(e,m.modf,"modf") == "" {
		return ""
	}
	q.used = true
	q.rendered[call]=true
	e.c.exactFloatMath["Lgamma"] = true
	return "crate::go_native_lgamma::lgamma("+e.eval(call.Args[0],types.Typ[types.Float64])+
		", crate::go_native_trig::sin, crate::go_native_trig::cos)"
}

// The phase owner emits this once with its real production module flags;
// the selected stock unit has its separate cfg(test) renderer.
func (q *emittedNativeCommandLgamma) runtime() ([]byte, bool) {
	if q == nil || !q.used || q.source == nil || q.source.compiler == nil || q.source.compiler.closedPackageInit != q.init || len(q.rendered)!=len(q.source.sites) {
		return nil, false
	}
	for call:=range q.source.sites{if !q.rendered[call]{return nil,false}}
	c := q.source.compiler
	m := q.source.math
	if c.nativeStockTrig != m.trig || c.nativeStockIEEE != m.scalars ||
		!m.trig.production || !m.scalars.production || !m.scalars.logProd || !m.exact(c) ||
		!bytes.Equal(c.files["src/go_native_trig.rs"],nativeStockTrigRuntime)||
		!bytes.Equal(c.files["src/go_native_log.rs"],nativeStockLogRuntime)||
		!bytes.Equal(c.files["src/go_ieee_scalar.rs"],nativeStockIEEERuntime)||
		c.files["src/go_native_lgamma.rs"]!=nil {
		return nil, false
	}
	return stockExternalMathLgammaRuntime, true
}
