package compiler

import "go/types"

// Retain only the canonical scalar Exp2 handled by the same qualified native
// provider as direct calls. Unlike Exp/Pow, Exp2 does not read the command CPU
// mode. This immutable preview does not install an import or mark a runtime.
func (q *preparedNativeStockIEEE) retainedExp2(c *Compiler, f *types.Func, arity int) *ordinaryRetainedNativeFloat {
	if arity != 1 || q.operation(c, f) != "exp2" {
		return nil
	}
	if _, width := ordinaryFloat64Callable(f.Type()); width != arity {
		return nil
	}
	const path = "crate::go_native_exp2::exp2"
	return &ordinaryRetainedNativeFloat{
		compiler: c, fn: f, arity: arity,
		describe: func(args []string) string {
			if len(args) != 1 || q.operation(c, f) != "exp2" {
				return ""
			}
			return path + "(" + args[0] + ")"
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || c.nativeStockIEEE != q || q.operation(c, f) != "exp2" {
				return false
			}
			// Keep both exact modules, Exp2 and its stock Ldexp dependency,
			// at the same emitted Go production or test visibility.
			return q.renderProvedFunction(e, f, "exp2") == path
		},
	}
}
