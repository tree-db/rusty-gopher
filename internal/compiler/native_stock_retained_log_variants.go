package compiler

import "go/types"

// A stateless retained Log variant uses the same installed stock IEEE
// owner as its direct call. Describing an original argument during math
// import planning never marks, installs, or emits a module.
func (q *preparedNativeStockIEEE) retainedLogVariant(c *Compiler, f *types.Func, arity int) *ordinaryRetainedNativeFloat {
	op := q.operation(c, f)
	switch op {
	case "log10", "log2", "logb":
	default:
		return nil
	}
	if _, n := ordinaryFloat64Callable(f.Type()); n != 1 || arity != n {
		return nil
	}
	target := "crate::go_native_log_variants::" + op
	return &ordinaryRetainedNativeFloat{
		compiler: c,
		fn:       f,
		arity:    1,
		describe: func(args []string) string {
			if len(args) != 1 || q.operation(c, f) != op {
				return ""
			}
			return target + "(" + args[0] + ")"
		},
		markUsed: func(e Emitter) bool {
			// Commit comes from the caller's complete actual startup and
			// callback ledger, independently of this description.
			if e.c != c || c.nativeStockIEEE != q || q.operation(c, f) != op {
				return false
			}
			return q.renderFunction(e, f) == target
		},
	}
}
