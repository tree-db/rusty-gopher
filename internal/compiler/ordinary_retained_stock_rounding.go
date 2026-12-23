package compiler

import "go/types"

// These attach only the reviewed Rust implementation to an exact stock
// function and shape. Preparing or describing the value does not install
// a provider, activate a stock import, or mark any runtime module.
func (q *preparedNativeStockRounding) retainedFloat(c *Compiler, f *types.Func, arity int) *ordinaryRetainedNativeFloat {
	op := q.operation(c, f)
	if arity != 1 || op == "" {
		return nil
	}
	return &ordinaryRetainedNativeFloat{
		compiler: c, fn: f, arity: arity,
		describe: func(args []string) string {
			if len(args) != 1 || q.operation(c, f) != op {
				return ""
			}
			return "crate::go_native_rounding::" + op + "(" + args[0] + ")"
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || c.nativeStockRound != q || q.operation(c, f) != op {
				return false
			}
			markRetainedF64Use(e, f)
			q.used = true
			q.production = q.production || e.production()
			return true
		},
	}
}

func markRetainedF64Use(e Emitter, f *types.Func) {
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath[f.Name()] = true
}
