package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"math"
)

// Admit the same canonical binary64 scaling functions as the direct native
// IEEE adapter. Typing a local function with the same spelling is not enough.
func (q *stockExternalMathPlan) noteStockExternalScaleCall(c *Compiler, call *ast.CallExpr, f *types.Func) bool {
	if q == nil || q.scaleCalls == nil || c == nil || c.heapProfileName != heapMode ||
		!c.standardMathPredicates || f == nil || externalCanonicalMathCall(q.pkg, q.stock, call) != f {
		return false
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || call.Ellipsis.IsValid() ||
		len(call.Args) != sig.Params().Len() {
		return false
	}
	if f.Name() == "Copysign" {
		if !externalMathGoSignature(f, []types.BasicKind{types.Float64, types.Float64}, types.Float64) {
			return false
		}
		// Only a proved numeric constant sign is needed by the unchanged
		// selected unit. Do not widen arbitrary retained NaN bit exposure.
		v := q.pkg.Info.Types[ast.Unparen(call.Args[1])].Value
		if v == nil || (v.Kind() != constant.Int && v.Kind() != constant.Float) {
			return false
		}
		sign, _ := constant.Float64Val(v)
		if math.IsNaN(sign) || math.IsInf(sign, 0) {
			return false
		}
	} else if f.Name() == "Ldexp" {
		if !externalMathGoSignature(f, []types.BasicKind{types.Float64, types.Int}, types.Float64) {
			return false
		}
	} else {
		var second types.Type
		switch f.Name() {
		case "Frexp":
			second = types.Typ[types.Int]
		case "Modf":
			second = types.Typ[types.Float64]
		default:
			return false
		}
		if sig.Params().Len() != 1 || sig.Results().Len() != 2 ||
			!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Float64]) ||
			!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Float64]) ||
			!types.Identical(sig.Results().At(1).Type(), second) {
			return false
		}
	}
	q.scaleCalls[call] = f
	return true
}

func (q *stockExternalMathPlan) classifyStockExternalScale() bool {
	if len(q.scaleCalls) == 0 {
		return true
	}
	var operation string
	for _, f := range q.scaleCalls {
		if operation == "" {
			operation = f.Name()
		} else if operation != f.Name() {
			return false
		}
	}
	if q.logVariant == "Log2" && operation == "Ldexp" {
		// Already qualified original TestLog2 consumes these calls under
		// its native logarithm family, not the independent scaling scope.
		for call, f := range q.scaleCalls {
			q.logPeers[call] = f
		}
		q.scaleCalls = nil
		return true
	}
	q.scaleOperation = operation
	return true
}

// Live stock table constants and Signbit, plus the ordinary Nextafter
// initializer already classified inert before any original root is selected.
var stockExternalScaleExtraPins = map[string]nativeStockMathSourcePin{
	"const.go":     {2828, "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c"},
	"nextafter.go": {1239, "f52cd1442fadfca48ff5f3ea8620293655180486e3ad1f88288568c797f29e15"},
	"signbit.go":   {300, "4680ea79d079fdf40773678c72027558ba6af61d649fe51e73d1214bb905783f"},
}
