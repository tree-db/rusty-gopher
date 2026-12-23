package compiler

import (
	"bytes"
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

// This ticket is confined to the already selected external stock test
// root. It is installed after the other native collectors and used only
// for its canonical tuple calls, with the same pinned scalar providers.
type stockExternalMathLgamma struct {
	trig               *preparedNativeStockTrig
	scalars            *preparedNativeStockIEEE
	sin, cos, log, modf *types.Func
	used               bool
}

var stockExternalMathLgammaPins = map[string]nativeStockMathSourcePin{
	"lgamma.go": {11290, "c07c6b7b6d57e97f47531abca86accbd23e0a0d49d8d5cb60c226e87df9c6804"},
}

func (q *stockExternalMathPlan) noteExternalMathLgamma(c *Compiler, n *ast.CallExpr, f *types.Func) bool {
	if c == nil || q == nil || f == nil || c.heapProfileName != heapMode || !c.standardMathPredicates ||
		f.Name() != "Lgamma" || externalCanonicalMathCall(q.pkg, q.stock, n) != f {
		return false
	}
	s, _ := f.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), types.Typ[types.Float64]) ||
		s.Results().Len() != 2 || !types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) ||
		!types.Identical(s.Results().At(1).Type(), types.Typ[types.Int]) {
		return false
	}
	if len(q.lgammaCalls) == 0 && (!pinnedNativeStockMathLeaves(c.heapGoRoot, stockExternalMathLgammaPins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockIEEESourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins) ||
		!pinnedNativeTrigSources(c.heapGoRoot)) {
		return false
	}
	q.lgammaCalls[n] = f
	return true
}

func (q *stockExternalMathLgamma) exact(c *Compiler) bool {
	return q != nil && q.trig != nil && q.scalars != nil && q.trig.stock == q.scalars.stock &&
		q.trig.operation(c, q.sin) == "sin" && q.trig.operation(c, q.cos) == "cos" &&
		q.scalars.operation(c, q.log) == "log_amd64" && q.scalars.operation(c, q.modf) == "modf"
}

func (c *Compiler) prepareStockExternalLgamma() {
	q := c.stockExternalMath
	if q == nil || len(q.lgammaCalls) == 0 {
		return
	}
	if q.pkg == nil || c.pkgs[q.pkg.ImportPath] != q.pkg || !c.testOnly[q.pkg.ImportPath] ||
		c.nativeStockExpExample != nil || !pinnedNativeStockMathLeaves(c.heapGoRoot, stockExternalMathLgammaPins) {
		fail(stockExternalUnitMode, "selected Lgamma lost its pinned external root or provider")
	}
	trig, scalars := c.nativeStockTrig, c.nativeStockIEEE
	if trig == nil {
		trig = c.prepareNativeStockTrig(q.stock)
	}
	if scalars == nil {
		scalars = c.prepareNativeStockIEEE(q.stock)
	}
	item := func(name string) *types.Func {
		f, _ := q.stock.Scope().Lookup(name).(*types.Func)
		return f
	}
	ready := &stockExternalMathLgamma{trig: trig, scalars: scalars,
		sin: item("Sin"), cos: item("Cos"), log: item("Log"), modf: item("Modf")}
	if !ready.exact(c) || ready.trig.stock != q.stock {
		fail(stockExternalUnitMode, "selected Lgamma requires exact original Log, Modf, Sin and Cos providers")
	}
	c.nativeStockTrig, c.nativeStockIEEE, q.lgamma = trig, scalars, ready
}

func (e Emitter) externalMathLgamma(n *ast.CallExpr, f *types.Func) string {
	q := e.c.stockExternalMath
	// At this point the caller has proven the exact retained call in q.
	r := q.lgamma
	if !e.test || q.pkg != e.p || r == nil || r.trig != e.c.nativeStockTrig || r.scalars != e.c.nativeStockIEEE ||
		q.lgammaCalls[n] != f || externalCanonicalMathCall(e.p, q.stock, n) != f || !r.exact(e.c) {
		e.reject(n, "selected stock Lgamma lost the same native Log/Modf/Sin/Cos owners")
	}
	e.checkSiblingTrapOrder(n.Args, "selected stock Lgamma mixes calls with potentially trapping operands")
	if !r.trig.markUse(e, r.sin) || !r.trig.markUse(e, r.cos) ||
		r.scalars.renderProvedFunction(e, r.log, "log_amd64") == "" ||
		r.scalars.renderProvedFunction(e, r.modf, "modf") == "" {
		e.reject(n, "selected stock Lgamma lost its exact dependency routing")
	}
	r.used = true
	e.c.exactFloatMath["Lgamma"] = true
	return "{ let _g_stock_lgamma_x: f64 = " + e.eval(n.Args[0], types.Typ[types.Float64]) +
		"; crate::go_native_lgamma::lgamma(_g_stock_lgamma_x, crate::go_native_trig::sin, crate::go_native_trig::cos) }"
}

//go:embed runtime/go_native_lgamma.rs
var stockExternalMathLgammaRuntime []byte

func (c *Compiler) emitExternalMathLgammaRuntime(out *strings.Builder) {
	q := c.stockExternalMath
	if q == nil || q.lgamma == nil || !q.lgamma.used {
		return
	}
	if !bytes.Equal(c.files["src/go_native_trig.rs"], nativeStockTrigRuntime) ||
		!bytes.Equal(c.files["src/go_native_log.rs"], nativeStockLogRuntime) ||
		!bytes.Equal(c.files["src/go_ieee_scalar.rs"], nativeStockIEEERuntime) {
		fail(stockExternalUnitMode, "selected Lgamma lost its emitted native dependencies")
	}
	c.files["src/go_native_lgamma.rs"] = stockExternalMathLgammaRuntime
	out.WriteString("#[cfg(test)] mod go_native_lgamma;\n")
}
