package compiler

import "go/types"

type preparedNativeCommandErf struct {
	compiler  *Compiler
	expSource *preparedNativeCommandExpSource
	expFn     *types.Func
}

func prepareNativeCommandErfSource(c *Compiler, exp *preparedNativeCommandExpSource) *preparedNativeCommandErf {
	if c == nil || exp == nil || !exp.compatible(c) || !pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockErfPins) {
		return nil
	}
	expFn, _ := exp.stock.Scope().Lookup("Exp").(*types.Func)
	if op, ok := exp.operation(c, expFn); !ok || op.name != "command_exp" || op.arity != 1 {
		return nil
	}
	return &preparedNativeCommandErf{compiler: c, expSource: exp, expFn: expFn}
}

// Recheck exact typed identities even when the first-slot preflight is no
// longer available because closed package initialization has been committed.
func (q *preparedNativeCommandErf) operation(c *Compiler, fn *types.Func) string {
	if q == nil || c == nil || q.compiler != c || q.expSource == nil || !q.expSource.compatible(c) {
		return ""
	}
	if op, ok := nativeCommandExpFunction(q.expSource.stock, q.expFn); !ok || op.name != "command_exp" || op.arity != 1 {
		return ""
	}
	return nativeStockErfOperation(q.expSource.stock, fn)
}

type emittedNativeCommandErf struct {
	plan *preparedNativeCommandErf
	exp  *emittedNativeCommandExp
	used bool
}

func (q *preparedNativeCommandErf) afterExpStartup(c *Compiler, exp *emittedNativeCommandExp) *emittedNativeCommandErf {
	if q == nil || c == nil || q.compiler != c || q.expSource == nil || !q.expSource.compatible(c) ||
		exp == nil || exp.plan == nil || exp.plan.early == nil || exp.plan.source != q.expSource ||
		exp.startup == "" || exp.plan.early.origin != q.expSource.origin || exp.plan.early.init != c.closedPackageInit {
		return nil
	}
	if op, ok := exp.plan.operation(c, q.expFn); !ok || op.name != "command_exp" || op.arity != 1 {
		return nil
	}
	return &emittedNativeCommandErf{plan: q, exp: exp}
}

func (q *preparedNativeCommandErf) retainedFloat(c *Compiler, fn *types.Func, arity int,
	current func(*Compiler) *emittedNativeCommandErf,
) *ordinaryRetainedNativeFloat {
	op := q.operation(c, fn)
	if op == "" || arity != 1 || current == nil {
		return nil
	}
	if supplied, ok := q.expSource.operation(c, q.expFn); !ok || supplied.name != "command_exp" || supplied.arity != 1 {
		return nil
	}
	return &ordinaryRetainedNativeFloat{
		compiler: c, fn: fn, arity: 1,
		describe: func(args []string) string {
			if q.operation(c, fn) != op || len(args) != 1 {
				return ""
			}
			return "crate::go_native_erf::" + op + "(" + args[0] +
				", crate::go_native_exponential_command::command_exp)"
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || q.operation(c, fn) != op {
				return false
			}
			owner := current(c)
			if owner == nil || owner.plan != q || owner.exp == nil ||
				owner.exp.plan == nil || owner.exp.plan.early == nil || owner.exp.plan.source != q.expSource ||
				owner.exp.plan.early.origin != q.expSource.origin || owner.exp.plan.early.init != c.closedPackageInit ||
				owner.exp.startup == "" ||
				owner.exp.retainedRust(e, q.expFn) != "crate::go_native_exponential_command::command_exp" {
				return false
			}
			if e.c.exactFloatMath == nil {
				e.c.exactFloatMath = make(map[string]bool)
			}
			e.c.exactFloatMath[fn.Name()] = true
			owner.used = true
			return true
		},
	}
}

func (q *emittedNativeCommandErf) runtimeLeaf() (nativeCommandExpRuntimeLeaf, []byte, bool) {
	if q == nil || !q.used {
		return nativeCommandExpRuntimeLeaf{}, nil, false
	}
	return nativeCommandExpRuntimeLeaf{
		path: "src/go_native_erf.rs", declaration: "mod go_native_erf;\n",
		source: nativeStockErfRuntime,
	}, nativeStockErfNotice, true
}
