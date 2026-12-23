package compiler

import "go/types"

// A stock retained function needs an actual code-emission obligation in
// addition to the same-load type and expression proof. A preview must not
// mark a module used before that original stock value is really emitted.
type ordinaryRetainedNativeFloat struct {
	compiler *Compiler
	fn       *types.Func
	arity    int
	describe func([]string) string
	markUsed func(Emitter) bool
}

func (r *ordinaryRetainedNativeFloat) preview(f *types.Func, args []string) string {
	if r == nil || r.compiler == nil || f != r.fn || len(args) != r.arity ||
		r.describe == nil || r.markUsed == nil {
		return ""
	}
	return r.describe(args)
}

func (r *ordinaryRetainedNativeFloat) emit(e Emitter, f *types.Func, args []string) string {
	desc := r.preview(f, args)
	if desc == "" || e.c != r.compiler || !r.markUsed(e) {
		return ""
	}
	return desc
}

func (q *preparedNativeStockTrig) retainedFloat(c *Compiler, f *types.Func, arity int) *ordinaryRetainedNativeFloat {
	if q.operation(c, f) == "" {
		return nil
	}
	if _, n := ordinaryFloat64Callable(f.Type()); n == 0 || n != arity {
		return nil // The two-result Sincos provider is not a scalar callback.
	}
	return &ordinaryRetainedNativeFloat{
		compiler: c,
		fn:       f,
		arity:    arity,
		describe: func(args []string) string { return q.expression(c, f, args) },
		markUsed: func(e Emitter) bool {
			// Preserve the existing module ownership. The app installer
			// must commit this exact prepared provider, not another q
			// that happens to know the same stock function spelling.
			return e.c == c && c.nativeStockTrig == q && q.markUse(e, f)
		},
	}
}
