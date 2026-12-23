package compiler

import "go/types"

// The existing stock stdout Example scope is never the native command
// startup authority. This prospective provider owes both the exact math
// source and a prepared process-owned Exp slot from this same compiler.
type preparedNativeCommandHyperbolic struct {
	compiler *Compiler
	expSource *preparedNativeCommandExpSource
	expFn     *types.Func
}

func prepareNativeCommandHyperbolicSource(c *Compiler, exp *preparedNativeCommandExpSource) *preparedNativeCommandHyperbolic {
	if !exp.compatible(c) || !pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockHyperbolicPins) {
		return nil
	}
	expFn, _ := exp.stock.Scope().Lookup("Exp").(*types.Func)
	op, ok := exp.operation(c, expFn)
	if !ok || op.name != "command_exp" || op.arity != 1 {
		return nil
	}
	return &preparedNativeCommandHyperbolic{compiler: c, expSource: exp, expFn: expFn}
}

// This identity/name check is independent of scheduling. In particular,
// describe is repeated at emission, after the origin's pre-init check is
// no longer true. The separate final token, not this check, owns startup.
func (q *preparedNativeCommandHyperbolic) operation(c *Compiler, fn *types.Func) string {
	if q == nil || c == nil || q.compiler != c || !q.expSource.compatible(c) || fn == nil ||
		fn.Pkg() != q.expSource.stock || q.expSource.stock.Scope().Lookup(fn.Name()) != fn {
		return ""
	}
	exp, ok := nativeCommandExpFunction(q.expSource.stock, q.expFn)
	if !ok || exp.name != "command_exp" || exp.arity != 1 {
		return ""
	}
	if _, arity := ordinaryFloat64Callable(fn.Type()); arity != 1 {
		return ""
	}
	switch fn.Name() {
	case "Sinh":
		return "sinh"
	case "Cosh":
		return "cosh"
	case "Tanh":
		return "tanh"
	}
	return ""
}

// Only the app's final emission transaction can supply this exact completed
// once-before-init token. Matching package names or a second prepared CPU
// adapter cannot stand in for that token.
type emittedNativeCommandHyperbolic struct {
	plan *preparedNativeCommandHyperbolic
	exp  *emittedNativeCommandExp
	used bool
}

func (q *preparedNativeCommandHyperbolic) afterExpStartup(c *Compiler, exp *emittedNativeCommandExp) *emittedNativeCommandHyperbolic {
	if q == nil || c == nil || q.compiler != c || q.expSource == nil ||
		exp == nil || exp.plan == nil || exp.plan.early == nil || exp.plan.source != q.expSource ||
		exp.startup == "" || exp.plan.early.origin != q.expSource.origin ||
		exp.plan.early.init != c.closedPackageInit {
		return nil
	}
	if op, ok := exp.plan.operation(c, q.expFn); !ok || op.name != "command_exp" || op.arity != 1 {
		return nil
	}
	return &emittedNativeCommandHyperbolic{plan: q, exp: exp}
}

func (q *preparedNativeCommandHyperbolic) retainedFloat(c *Compiler, fn *types.Func, arity int,
	current func(*Compiler) *emittedNativeCommandHyperbolic,
) *ordinaryRetainedNativeFloat {
	op := q.operation(c, fn)
	if op == "" || arity != 1 || current == nil {
		return nil
	}
	if supplied, ok := q.expSource.operation(c, q.expFn); !ok || supplied.name != "command_exp" || supplied.arity != 1 {
		return nil
	}
	return &ordinaryRetainedNativeFloat{
		compiler: c, fn: fn, arity: arity,
		describe: func(args []string) string {
			if q.operation(c, fn) != op || len(args) != 1 {
				return ""
			}
			return "crate::go_native_hyperbolic::" + op + "(" + args[0] +
				", crate::go_native_exponential_command::command_exp)"
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || q.operation(c, fn) != op {
				return false
			}
			owner := current(c)
			if owner == nil || owner.plan != q || owner.exp == nil || owner.exp.plan == nil ||
				owner.exp.plan.source != q.expSource {
				return false
			}
			// This rechecks the committed package/entry and real startup
			// owner and records using its runtime. It does not call Exp.
			if owner.exp.retainedRust(e, q.expFn) != "crate::go_native_exponential_command::command_exp" {
				return false
			}
			e.c.exactFloatMath[fn.Name()] = true
			owner.used = true
			return true
		},
	}
}

// Publication of the module and notice is the caller's exact emission
// responsibility after a real original site invoked the marker. The app
// can deduplicate these same bytes alongside its installed Exp leaves.
func (q *emittedNativeCommandHyperbolic) runtimeLeaf() (nativeCommandExpRuntimeLeaf, []byte, bool) {
	if q == nil || !q.used {
		return nativeCommandExpRuntimeLeaf{}, nil, false
	}
	return nativeCommandExpRuntimeLeaf{
		path: "src/go_native_hyperbolic.rs", declaration: "mod go_native_hyperbolic;\n",
		source: nativeStockHyperbolicRuntime,
	}, nativeStockHyperbolicNotice, true
}
