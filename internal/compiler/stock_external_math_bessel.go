package compiler

import (
	"bytes"
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

// The selected root supplies only calls to one canonical Bessel operation.
// Both the actual combined stock Sincos and the same Cos and Log providers
// are required. No independent host trig or single-precision shortcut is used.
type preparedNativeStockBessel struct {
	trig *preparedNativeStockTrig
	log *preparedNativeStockIEEE
	sincos, cos, logarithm *types.Func
	used bool
}

var stockNativeBesselSources = map[string]nativeStockMathSourcePin{
	"j0.go": {13931, "8d226442c38eeb79e5273980fc5d94f0ba9d4c4407d0e9a7e8db45838fc128f8"},
	"j1.go": {13623, "599ddf54522dd0cf19e3cdcee1298a5ca98eaa529e6e647fb8311373f5bef1fa"},
	"jn.go": {7351, "b588c5389aa3ac04eeb72b29a610bef4af02b8ee7faf3d50717d2da2219bc144"},
}

func stockBesselOperation(f *types.Func) string {
	if f == nil {
		return ""
	}
	switch f.Name() {
	case "J0", "J1", "Y0", "Y1":
		if !externalMathGoSignature(f, []types.BasicKind{types.Float64}, types.Float64) {
			return ""
		}
	case "Jn", "Yn":
		if !externalMathGoSignature(f, []types.BasicKind{types.Int, types.Float64}, types.Float64) {
			return ""
		}
	default:
		return ""
	}
	return strings.ToLower(f.Name())
}

func (q *stockExternalMathPlan) noteExternalMathBessel(c *Compiler, n *ast.CallExpr, f *types.Func) bool {
	if c == nil || q == nil || f == nil || c.heapProfileName != heapMode || !c.standardMathPredicates ||
		externalCanonicalMathCall(q.pkg, q.stock, n) != f {
		return false
	}
	if stockBesselOperation(f) == "" || q.besselOp != "" && q.besselOp != f.Name() {
		return false
	}
	if q.besselOp == "" && (!pinnedNativeStockMathLeaves(c.heapGoRoot, stockNativeBesselSources) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockIEEESourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins) ||
		!pinnedNativeTrigSources(c.heapGoRoot)) {
		return false
	}
	q.besselOp, q.besselCalls[n] = f.Name(), f
	return true
}

func (q *preparedNativeStockBessel) exact(c *Compiler, stock *types.Package) bool {
	return q != nil && q.trig != nil && q.log != nil && q.trig.stock == stock && q.log.stock == stock &&
		q.trig.operation(c, q.sincos) == "sincos" && q.trig.operation(c, q.cos) == "cos" &&
		q.log.operation(c, q.logarithm) == "log_amd64"
}

func (c *Compiler) prepareStockExternalBessel() {
	q := c.stockExternalMath
	if q == nil || len(q.besselCalls) == 0 {
		return
	}
	if q.pkg == nil || c.pkgs[q.pkg.ImportPath] != q.pkg || !c.testOnly[q.pkg.ImportPath] ||
		c.nativeStockExpExample != nil || !pinnedNativeStockMathLeaves(c.heapGoRoot, stockNativeBesselSources) {
		fail(stockExternalUnitMode, "selected Bessel lost its pinned external root or provider")
	}
	trig, log := c.nativeStockTrig, c.nativeStockIEEE
	if trig == nil {
		trig = c.prepareNativeStockTrig(q.stock)
	}
	if log == nil {
		log = c.prepareNativeStockIEEE(q.stock)
	}
	item := func(name string) *types.Func {
		f, _ := q.stock.Scope().Lookup(name).(*types.Func)
		return f
	}
	ready := &preparedNativeStockBessel{trig: trig, log: log,
		sincos: item("Sincos"), cos: item("Cos"), logarithm: item("Log")}
	if !ready.exact(c, q.stock) {
		fail(stockExternalUnitMode, "selected Bessel needs the exact original paired Sincos, Cos and Log")
	}
	c.nativeStockTrig, c.nativeStockIEEE, q.bessel = trig, log, ready
}

func (e Emitter) externalMathBessel(n *ast.CallExpr, f *types.Func) string {
	q := e.c.stockExternalMath
	r := q.bessel
	op := stockBesselOperation(f)
	if !e.test || q.pkg != e.p || r == nil || r.trig != e.c.nativeStockTrig || r.log != e.c.nativeStockIEEE ||
		op == "" || q.besselOp != f.Name() || q.besselCalls[n] != f || externalCanonicalMathCall(e.p, q.stock, n) != f ||
		!r.exact(e.c, q.stock) {
		e.reject(n, "selected Bessel lost the same canonical native dependencies")
	}
	e.checkSiblingTrapOrder(n.Args, "selected Bessel arguments mix calls with potentially trapping operands")
	if !r.trig.markUse(e, r.sincos) || !r.trig.markUse(e, r.cos) ||
		r.log.renderProvedFunction(e, r.logarithm, "log_amd64") == "" {
		e.reject(n, "selected Bessel lost its exact dependency routing")
	}
	r.used = true
	e.c.exactFloatMath[f.Name()] = true
	leaf := "crate::go_native_bessel_bindings::" + op
	if len(n.Args) == 1 {
		return leaf+"("+e.eval(n.Args[0], types.Typ[types.Float64])+")"
	}
	return "{ let _g_bessel_order: i64 = "+e.eval(n.Args[0], types.Typ[types.Int])+
		"; let _g_bessel_x: f64 = "+e.eval(n.Args[1], types.Typ[types.Float64])+
		"; "+leaf+"(_g_bessel_order, _g_bessel_x) }"
}

//go:embed runtime/go_native_bessel.rs
var stockExternalMathBesselRuntime []byte

const nativeStockBesselBindings = `
const TRIG: crate::go_native_bessel::BesselTrigonometry = crate::go_native_bessel::BesselTrigonometry {
    sincos: crate::go_native_trig::sincos,
    cos: crate::go_native_trig::cos,
};

pub(crate) fn j0(x: f64) -> f64 { crate::go_native_bessel::j0(x, &TRIG) }
pub(crate) fn j1(x: f64) -> f64 { crate::go_native_bessel::j1(x, &TRIG) }
pub(crate) fn y0(x: f64) -> f64 { crate::go_native_bessel::y0(x, &TRIG) }
pub(crate) fn y1(x: f64) -> f64 { crate::go_native_bessel::y1(x, &TRIG) }
pub(crate) fn jn(n: i64, x: f64) -> f64 { crate::go_native_bessel::jn(n, x, &TRIG) }
pub(crate) fn yn(n: i64, x: f64) -> f64 { crate::go_native_bessel::yn(n, x, &TRIG) }
`

func (c *Compiler) emitExternalMathBesselRuntime(out *strings.Builder) {
	q := c.stockExternalMath
	if q == nil || q.bessel == nil || !q.bessel.used {
		return
	}
	if !bytes.Equal(c.files["src/go_native_trig.rs"], nativeStockTrigRuntime) ||
		!bytes.Equal(c.files["src/go_native_log.rs"], nativeStockLogRuntime) {
		fail(stockExternalUnitMode, "selected Bessel lost its exact emitted paired trigonometry and Log")
	}
	c.files["src/go_native_bessel.rs"] = stockExternalMathBesselRuntime
	c.files["src/go_native_bessel_bindings.rs"] = []byte(nativeStockBesselBindings)
	out.WriteString("#[cfg(test)] mod go_native_bessel;\n#[cfg(test)] mod go_native_bessel_bindings;\n")
}
