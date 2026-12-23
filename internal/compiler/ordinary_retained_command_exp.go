package compiler

import (
	"go/types"
	"strings"
)

// Description is intentionally usable in the real original-source census
// before startup can complete. The same exact source receipt is mandatory
// again in the emitted command's native initializer and actual marker.
func (q *preparedNativeCommandExpSource) retainedFloat(c *Compiler, fn *types.Func, arity int,
	current func(*Compiler) *emittedNativeCommandExp,
) *ordinaryRetainedNativeFloat {
	op, ok := q.operation(c, fn)
	if !ok || op.arity != arity || current == nil {
		return nil
	}
	item := "crate::go_native_exponential_command::" + op.name
	return &ordinaryRetainedNativeFloat{
		compiler: c, fn: fn, arity: arity,
		describe: func(args []string) string {
			checked, ok := nativeCommandExpFunction(q.stock, fn)
			if !q.compatible(c) || !ok || checked != op || len(args) != op.arity {
				return ""
			}
			return item + "(" + strings.Join(args, ", ") + ")"
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || !q.compatible(c) {
				return false
			}
			owner := current(c)
			return owner != nil && owner.plan != nil && owner.plan.source == q &&
				owner.retainedRust(e, fn) == item
		},
	}
}
