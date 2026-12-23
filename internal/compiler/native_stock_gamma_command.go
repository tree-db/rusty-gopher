package compiler

import (
	_ "embed"
	"go/types"
)

// A physical Gamma binding can be inspected before startup admission.
// The retained stock item needs both canonical native Exp/Pow functions
// from this command's source ticket and the same native Sin provider.
type preparedNativeCommandGammaSource struct {
	compiler *Compiler
	expSource *preparedNativeCommandExpSource
	trig *preparedNativeStockTrig
	gamma, exp, pow, sin *types.Func
}

func prepareNativeCommandGammaSource(c *Compiler, exp *preparedNativeCommandExpSource,
	trig *preparedNativeStockTrig,
) *preparedNativeCommandGammaSource {
	if c == nil || !exp.compatible(c) || trig == nil || trig.stock != exp.stock ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeCommandGammaSourcePins) {
		return nil
	}
	fn := func(name string) *types.Func {
		f, _ := exp.stock.Scope().Lookup(name).(*types.Func)
		return f
	}
	q := &preparedNativeCommandGammaSource{compiler:c, expSource:exp, trig:trig,
		gamma:fn("Gamma"), exp:fn("Exp"), pow:fn("Pow"), sin:fn("Sin")}
	if !q.compatible(c, q.gamma) || !q.beforeStartup(c) {
		return nil
	}
	return q
}

// Registration is only before startup. Description at emission may still
// inspect the identities after the earlier prospective Origin check closes.
func (q *preparedNativeCommandGammaSource) beforeStartup(c *Compiler) bool {
	if q == nil || !q.compatible(c, q.gamma) {
		return false
	}
	e, okExp := q.expSource.operation(c, q.exp)
	p, okPow := q.expSource.operation(c, q.pow)
	return okExp && okPow && e.name == "command_exp" && e.arity == 1 &&
		p.name == "command_pow" && p.arity == 2
}

func (q *preparedNativeCommandGammaSource) compatible(c *Compiler, fn *types.Func) bool {
	if q == nil || c == nil || c != q.compiler || !q.expSource.compatible(c) ||
		q.trig == nil || q.trig.stock != q.expSource.stock || fn == nil || fn != q.gamma ||
		fn.Name() != "Gamma" || fn.Pkg() != q.expSource.stock ||
		q.expSource.stock.Scope().Lookup("Gamma") != fn || q.trig.operation(c, q.sin) != "sin" {
		return false
	}
	if _, arity := ordinaryFloat64Callable(fn.Type()); arity != 1 {
		return false
	}
	exp, okExp := nativeCommandExpFunction(q.expSource.stock, q.exp)
	pow, okPow := nativeCommandExpFunction(q.expSource.stock, q.pow)
	return okExp && okPow && exp.name == "command_exp" && exp.arity == 1 &&
		pow.name == "command_pow" && pow.arity == 2
}

type emittedNativeCommandGamma struct {
	plan *preparedNativeCommandGammaSource
	exp *emittedNativeCommandExp
	used bool
}

// The completed token is separate from physical binding admission.
// The actual command's immutable CPU/GODEBUG slot and native Sin must
// already be installed under the exact source tickets that were checked.
func (q *preparedNativeCommandGammaSource) afterExpStartup(c *Compiler,
	exp *emittedNativeCommandExp,
) *emittedNativeCommandGamma {
	if q == nil || !q.compatible(c, q.gamma) || c.nativeStockTrig != q.trig ||
		exp == nil || exp.plan == nil || exp.plan.early == nil || exp.startup == "" ||
		exp.plan.source != q.expSource || exp.plan.early.origin != q.expSource.origin ||
		exp.plan.early.init != c.closedPackageInit || c.closedPackageInit == nil {
		return nil
	}
	e, okExp := exp.plan.operation(c, q.exp)
	p, okPow := exp.plan.operation(c, q.pow)
	if !okExp || !okPow || e.name != "command_exp" || e.arity != 1 ||
		p.name != "command_pow" || p.arity != 2 {
		return nil
	}
	return &emittedNativeCommandGamma{plan:q, exp:exp}
}

func (q *preparedNativeCommandGammaSource) retainedFloat(c *Compiler, f *types.Func, arity int,
	current func(*Compiler) *emittedNativeCommandGamma,
) *ordinaryRetainedNativeFloat {
	if !q.compatible(c, f) || !q.beforeStartup(c) || arity != 1 || current == nil {
		return nil
	}
	return &ordinaryRetainedNativeFloat{
		compiler:c, fn:f, arity:1,
		describe: func(args []string) string {
			if !q.compatible(c, f) || len(args) != 1 {
				return ""
			}
			return "crate::go_native_gamma::gamma(" + args[0] +
				", crate::go_native_exponential_command::command_exp" +
				", crate::go_native_exponential_command::command_pow" +
				", crate::go_native_trig::sin)"
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || !q.compatible(c, f) || c.nativeStockTrig != q.trig {
				return false
			}
			final := current(c)
			if final == nil || final.plan != q || final.exp == nil ||
				final.exp.plan == nil || final.exp.plan.early == nil ||
				final.exp.plan.source != q.expSource || final.exp.plan.early.origin != q.expSource.origin ||
				final.exp.plan.early.init != c.closedPackageInit || final.exp.startup == "" {
				return false
			}
			// Record real use of the same already installed dependencies.
			// These are identity/ownership markers, never early function calls.
			if final.exp.retainedRust(e,q.exp) != "crate::go_native_exponential_command::command_exp" ||
				final.exp.retainedRust(e,q.pow) != "crate::go_native_exponential_command::command_pow" ||
				!q.trig.markUse(e,q.sin) {
				return false
			}
			e.c.exactFloatMath[f.Name()] = true
			final.used = true
			return true
		},
	}
}

func (q *emittedNativeCommandGamma) runtimeLeaf() (nativeCommandExpRuntimeLeaf, bool) {
	if q == nil || q.plan == nil || q.exp == nil || !q.used {
		return nativeCommandExpRuntimeLeaf{}, false
	}
	return nativeCommandExpRuntimeLeaf{
		path:"src/go_native_gamma.rs",
		declaration:"mod go_native_gamma;\n",
		source:nativeCommandGammaRuntime,
	}, true
}

var nativeCommandGammaSourcePins = map[string]nativeStockMathSourcePin{
	"gamma.go": {5658, "627e52bb7a984ab2da61da481729f317eae7a320a2980c72aa6077ca9e6bd03b"},
}

//go:embed runtime/go_native_gamma.rs
var nativeCommandGammaRuntime []byte
