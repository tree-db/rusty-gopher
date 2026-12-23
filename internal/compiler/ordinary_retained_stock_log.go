package compiler

import "go/types"

// Keep the already qualified stateless stock Log independent of the
// modeful Exp/Pow command startup. A physical use can ask about this item
// without activating or marking any runtime module.
func (q *preparedNativeStockIEEE) retainedLog(c *Compiler, fn *types.Func, arity int) *ordinaryRetainedNativeFloat {
	const item = "crate::go_native_log::log_amd64"
	if arity != 1 || q.operation(c, fn) != "log_amd64" {
		return nil
	}
	return &ordinaryRetainedNativeFloat{
		compiler: c, fn: fn, arity: arity,
		describe: func(args []string) string {
			if len(args) != 1 || q.operation(c, fn) != "log_amd64" {
				return ""
			}
			return item + "(" + args[0] + ")"
		},
		markUsed: func(e Emitter) bool {
			return e.c == c && c.nativeStockIEEE == q &&
				q.operation(c, fn) == "log_amd64" && q.renderFunction(e, fn) == item
		},
	}
}
