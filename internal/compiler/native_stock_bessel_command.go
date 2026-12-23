package compiler

import (
	"go/ast"
	"go/types"
)

type preparedNativeCommandBesselSource struct {
	compiler *Compiler
	pkg *Package
	stock *types.Package
	math *preparedNativeStockBessel
	direct map[*ast.CallExpr]nativeCommandBesselDirect
}

type nativeCommandBesselDirect struct {
	owner *ast.FuncDecl
	cast *ast.CallExpr
	fn *types.Func
}

type emittedNativeCommandBessel struct {
	source *preparedNativeCommandBesselSource
	init *closedPackageInitPlan
	used bool
}

// Retain the original wrapper's actual stock signed conversion and its
// argument order. No host saturation, guessed order, or arithmetic replacement
// follows from merely knowing a two-argument numerical callback signature.
func nativeBesselDirectWrapper(p *Package, d *ast.FuncDecl) (*ast.CallExpr,*ast.CallExpr) {
	if p == nil || p.Info == nil || d == nil || d.Recv != nil || d.Body == nil || len(d.Body.List) != 1 {
		return nil,nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || !externalMathGoSignatureForLocalBessel(f) {
		return nil,nil
	}
	s := f.Type().(*types.Signature)
	ret, _ := d.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil,nil
	}
	call, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return nil,nil
	}
	cast, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if cast == nil || typedStockFloatCast(p,cast) != floatToSigned64 ||
		!types.Identical(p.Info.TypeOf(cast),types.Typ[types.Int]) {
		return nil,nil
	}
	l, _ := ast.Unparen(cast.Args[0]).(*ast.Ident)
	r, _ := ast.Unparen(call.Args[1]).(*ast.Ident)
	if l == nil || r == nil || p.Info.Uses[l] != s.Params().At(0) || p.Info.Uses[r] != s.Params().At(1) {
		return nil,nil
	}
	return call,cast
}

func externalMathGoSignatureForLocalBessel(f *types.Func) bool {
	s, _ := f.Type().(*types.Signature)
	return s != nil && s.Recv() == nil && s.TypeParams().Len() == 0 && !s.Variadic() &&
		s.Params().Len() == 2 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(),types.Typ[types.Float64]) &&
		types.Identical(s.Params().At(1).Type(),types.Typ[types.Float64]) &&
		types.Identical(s.Results().At(0).Type(),types.Typ[types.Float64])
}

// The pure phase offers a provider only from the same exact checked compiler,
// authentic stock bytes and the real paired SinCos/Log handles. The final
// numeric registry and source import owners still have to consume it.
func (c *Compiler) prepareNativeCommandBesselSource(p *Package, stock *types.Package,
	trig *preparedNativeStockTrig, log *preparedNativeStockIEEE) *preparedNativeCommandBesselSource {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || c.pkgs[p.ImportPath] != p ||
		p.ForTest != "" || stock == nil || stock.Path() != "math" || c.heapProfileName != heapMode ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot,stockNativeBesselSources) {
		return nil
	}
	item := func(name string) *types.Func {
		f, _ := stock.Scope().Lookup(name).(*types.Func)
		return f
	}
	m := &preparedNativeStockBessel{trig:trig,log:log,sincos:item("Sincos"),cos:item("Cos"),logarithm:item("Log")}
	if !m.exact(c,stock) {
		return nil
	}
	q := &preparedNativeCommandBesselSource{compiler:c, pkg:p, stock:stock, math:m,
		direct:map[*ast.CallExpr]nativeCommandBesselDirect{}}
	for _, file := range p.Files {
		for _, syntax := range file.Decls {
			d, _ := syntax.(*ast.FuncDecl)
			call, cast := nativeBesselDirectWrapper(p,d)
			if call == nil {
				continue
			}
			f := c.standardImportedFunc(p,call)
			if q.op(f) == "jn" || q.op(f) == "yn" {
				q.direct[call] = nativeCommandBesselDirect{owner:d,cast:cast,fn:f}
			}
		}
	}
	return q
}

func (q *preparedNativeCommandBesselSource) op(f *types.Func) string {
	if q == nil || q.compiler == nil || q.math == nil || q.pkg == nil || !q.math.exact(q.compiler,q.stock) ||
		f == nil || f.Pkg() != q.stock || q.stock.Scope().Lookup(f.Name()) != f {
		return ""
	}
	return stockBesselOperation(f)
}

func (q *preparedNativeCommandBesselSource) ownsDirect(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	op := q.op(fn)
	if (op != "jn" && op != "yn") || call == nil || p != q.pkg || q.compiler.standardImportedFunc(p,call) != fn {
		return false
	}
	t := q.direct[call]
	if t.owner == nil || t.fn != fn {
		return false
	}
	actual, cast := nativeBesselDirectWrapper(p,t.owner)
	return actual == call && cast == t.cast
}

func (q *preparedNativeCommandBesselSource) afterInit(c *Compiler, i *closedPackageInitPlan) *emittedNativeCommandBessel {
	if q == nil || c == nil || q.compiler != c || i == nil || c.closedPackageInit != i || q.math == nil ||
		c.nativeStockTrig != q.math.trig || c.nativeStockIEEE != q.math.log || !q.math.exact(c,q.stock) {
		return nil
	}
	for _, u := range i.units {
		if u.pkg == q.pkg {
			return &emittedNativeCommandBessel{source:q,init:i}
		}
	}
	return nil
}

func (q *emittedNativeCommandBessel) mark(e Emitter, f *types.Func) bool {
	if q == nil || q.source == nil || e.c == nil || q.source.compiler != e.c || q.init == nil ||
		q.init != e.c.closedPackageInit || q.source.pkg != e.p || !e.production() || q.source.op(f) == "" {
		return false
	}
	m := q.source.math
	if e.c.nativeStockTrig != m.trig || e.c.nativeStockIEEE != m.log ||
		!m.trig.markUse(e,m.sincos) || !m.trig.markUse(e,m.cos) ||
		m.log.renderProvedFunction(e,m.logarithm,"log_amd64") == "" {
		return false
	}
	e.c.exactFloatMath[f.Name()] = true
	q.used = true
	return true
}

func (q *preparedNativeCommandBesselSource) retainedFloat(c *Compiler, f *types.Func, arity int,
	current func(*Compiler) *emittedNativeCommandBessel,
) *ordinaryRetainedNativeFloat {
	op := q.op(f)
	if op == "" || op == "jn" || op == "yn" || c != q.compiler || arity != 1 || current == nil {
		return nil
	}
	return &ordinaryRetainedNativeFloat{
		compiler:c,fn:f,arity:1,
		describe:func(args []string) string {
			if len(args) != 1 || q.op(f) != op {
				return ""
			}
			return "crate::go_native_bessel_bindings::"+op+"("+args[0]+")"
		},
		markUsed:func(e Emitter) bool {
			if e.c != c { return false }
			actual := current(c)
			return actual != nil && actual.source == q && actual.mark(e,f)
		},
	}
}

func (q *emittedNativeCommandBessel) direct(e Emitter, call *ast.CallExpr) string {
	if q == nil || q.source == nil || call == nil {
		return ""
	}
	exact := q.source.direct[call]
	if !q.source.ownsDirect(e.p,call,exact.fn) || e.c == nil || e.c.stockFloatCastSites[exact.cast] != floatToSigned64 ||
		!q.mark(e,exact.fn) {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args,"native Bessel arguments mix calls with potentially trapping operands")
	return "{ let _g_bessel_order: i64 = "+e.eval(call.Args[0],types.Typ[types.Int])+
		"; let _g_bessel_x: f64 = "+e.eval(call.Args[1],types.Typ[types.Float64])+
		"; crate::go_native_bessel_bindings::"+q.source.op(exact.fn)+"(_g_bessel_order, _g_bessel_x) }"
}

func (q *emittedNativeCommandBessel) runtimeLeaves() ([]nativeCommandExpRuntimeLeaf,bool) {
	if q == nil || !q.used || q.source == nil || q.source.compiler == nil ||
		q.source.compiler.closedPackageInit != q.init {
		return nil,false
	}
	m,c := q.source.math,q.source.compiler
	if c.nativeStockTrig != m.trig || c.nativeStockIEEE != m.log || !m.trig.production || !m.log.logProd {
		return nil,false
	}
	return []nativeCommandExpRuntimeLeaf{
		{path:"src/go_native_bessel.rs",declaration:"mod go_native_bessel;\n",source:stockExternalMathBesselRuntime},
		{path:"src/go_native_bessel_bindings.rs",declaration:"mod go_native_bessel_bindings;\n",source:[]byte(nativeStockBesselBindings)},
	},true
}
