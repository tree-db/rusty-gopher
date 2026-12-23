package compiler

import (
	"bytes"
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

// Only the checked retained testing root may consume this shape. The
// Gamma kernel is shared with the separately admitted command provider;
// this owner takes the selected testing root's early Exp/Pow mode rather
// than fabricating or lazily evaluating a command CPU state.
type stockExternalMathGamma struct {
	fn, sin *types.Func
	calls   map[*ast.CallExpr]bool
	trig    *preparedNativeStockTrig
}

var stockExternalMathGammaPins = map[string]nativeStockMathSourcePin{
	"gamma.go": {5658, "627e52bb7a984ab2da61da481729f317eae7a320a2980c72aa6077ca9e6bd03b"},
}

func (q *stockExternalMathPlan) noteGamma(c *Compiler, n *ast.CallExpr, f *types.Func) bool {
	if c == nil || q == nil || f == nil || c.heapProfileName != heapMode || !c.standardMathPredicates ||
		f.Pkg() != q.stock || f.Name() != "Gamma" || externalCanonicalMathCall(q.pkg, q.stock, n) != f ||
		!externalMathGoSignature(f, []types.BasicKind{types.Float64}, types.Float64) {
		return false
	}
	if q.gamma == nil {
		sin, _ := q.stock.Scope().Lookup("Sin").(*types.Func)
		if !externalMathGoSignature(sin, []types.BasicKind{types.Float64}, types.Float64) ||
			!pinnedNativeStockMathLeaves(c.heapGoRoot, stockExternalMathGammaPins) ||
			!pinnedNativeTrigSources(c.heapGoRoot) {
			return false
		}
		q.gamma = &stockExternalMathGamma{fn: f, sin: sin, calls: map[*ast.CallExpr]bool{}}
	}
	if q.gamma.fn != f {
		return false
	}
	q.gamma.calls[n] = true
	return true
}

func (q *stockExternalMathPlan) gammaCallCount() int {
	if q == nil || q.gamma == nil {
		return 0
	}
	return len(q.gamma.calls)
}

func (c *Compiler) prepareExternalMathGamma(q *stockExternalMathPlan) bool {
	if q == nil || q.gamma == nil {
		return true
	}
	if q != c.stockExternalMath || c.pkgs[q.pkg.ImportPath] != q.pkg || c.nativeStockTrig != nil ||
		c.nativeStockExpExample == nil || c.nativeStockExpExample.pkg != q.pkg ||
		c.nativeStockExpExample.root != q.pkg.Info.Defs[q.root.Name] {
		return false
	}
	// Nothing is published by loading a selected external unit. Refuse
	// before any output if the provider changed after typed discovery.
	trig := c.prepareNativeStockTrig(q.stock)
	if trig == nil || trig.operation(c, q.gamma.sin) != "sin" {
		return false
	}
	q.gamma.trig = trig
	c.nativeStockTrig = trig
	return true
}

func (e Emitter) externalMathGamma(n *ast.CallExpr, fn *types.Func) string {
	q := e.c.stockExternalMath
	if !e.test || q == nil || q.pkg != e.p || q.gamma == nil || !q.gamma.calls[n] {
		return ""
	}
	p := q.gamma
	if p.trig == nil || p.trig != e.c.nativeStockTrig || fn != p.fn ||
		externalCanonicalMathCall(e.p, q.stock, n) != fn || !p.trig.markUse(e, p.sin) {
		e.reject(n, "selected Gamma lost ownership of the checked native dependency")
	}
	e.checkSiblingTrapOrder(n.Args, nativeStockExpExampleOrder)
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath["Gamma"] = true
	return "{ let _g_stock_gamma_x: f64 = " + e.eval(n.Args[0], types.Typ[types.Float64]) +
		"; crate::go_native_gamma::gamma(_g_stock_gamma_x, |_gx| _g_stock_exp_startup.exp(_gx), " +
		"|_gx, _gy| _g_stock_exp_startup.pow(_gx, _gy), crate::go_native_trig::sin) }"
}

//go:embed runtime/go_native_gamma.rs
var stockExternalMathGammaRuntime []byte

func (c *Compiler) emitExternalMathGammaRuntime(out *strings.Builder) {
	q := c.stockExternalMath
	if q == nil || q.gamma == nil || !c.exactFloatMath["Gamma"] {
		return
	}
	if !bytes.Equal(c.files["src/go_native_trig.rs"], nativeStockTrigRuntime) {
		fail(stockExternalUnitMode, "selected Gamma lost its emitted stock Sin dependency")
	}
	for _, module := range []struct {
		name string
		code []byte
	}{
		{"go_ieee_scalar", nativeStockIEEERuntime},
		{"go_native_log", nativeStockLogRuntime},
		{"go_native_exponential", nativeStockExponentialRuntime},
		{"go_native_gamma", stockExternalMathGammaRuntime},
	} {
		path := "src/" + module.name + ".rs"
		if actual := c.files[path]; actual != nil {
			if !bytes.Equal(actual, module.code) {
				fail(stockExternalUnitMode, "conflicting selected Gamma dependency: "+module.name)
			}
			continue
		}
		c.files[path] = module.code
		out.WriteString("#[cfg(test)] mod " + module.name + ";\n")
	}
}
