package compiler

import (
	"go/ast"
	"go/types"
)

// A stateless logarithm test is not a second startup owner. It may use
// the exact native float64 logarithm body and the two scalar peers used
// in its selected root; the complete source graph still has to pass
// the existing inert-initializer and closed-test census.
func (q *stockExternalMathPlan) noteStockExternalLogCall(c *Compiler, n *ast.CallExpr, f *types.Func) bool {
	if q == nil || q.logCalls == nil || q.logPeers == nil ||
		externalCanonicalMathCall(q.pkg, q.stock, n) != f || f == nil {
		return false
	}
	switch f.Name() {
	case "Abs":
		if externalMathGoSignature(f, []types.BasicKind{types.Float64}, types.Float64) {
			q.logPeers[n] = f
			return true
		}
	case "Log10", "Log2", "Logb":
		if !externalMathGoSignature(f, []types.BasicKind{types.Float64}, types.Float64) ||
			c == nil || !c.standardMathPredicates || c.heapProfileName != heapMode {
			return false
		}
		if q.logVariant == "" {
			if !pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockIEEESourcePins) ||
				!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins) ||
				!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogVariantSources) {
				return false
			}
			q.logVariant = f.Name()
		}
		if q.logVariant != f.Name() {
			return false
		}
		q.logCalls[n] = f
		return true
	}
	return false
}

func (q *stockExternalMathPlan) completeStockExternalMathFamily() bool {
	if len(q.erfInverses)!=0{return q.completeStockExternalErfinv()}
	if q.fma != nil {
		return len(q.order) == 1 && q.order[0] == q.fma.table && q.ranges[q.fma.loop] == q.fma.table &&
			q.gamma == nil && len(q.powers) == 0 && len(q.erfs) == 0 && len(q.besselCalls) == 0 &&
			len(q.lgammaCalls) == 0 && len(q.scaleCalls) == 0 && len(q.logCalls) == 0 && len(q.logPeers) == 0
	}
	if len(q.scaleCalls) != 0 {
		return q.scaleOperation != "" && q.gamma == nil && len(q.erfs) == 0 &&
			len(q.besselCalls) == 0 && len(q.powers) == 0 && len(q.lgammaCalls) == 0 &&
			len(q.logCalls) == 0 && len(q.logPeers) == 0
	}
	if len(q.lgammaCalls) != 0 {
		return q.gamma == nil && len(q.erfs) == 0 && len(q.besselCalls) == 0 && len(q.powers) == 0 && len(q.logCalls) == 0 && len(q.logPeers) == 0
	}
	if len(q.keptRowTypes) != 0 {
		return false
	}
	if len(q.besselCalls) != 0 {
		if q.besselOp == "" || q.gamma != nil || len(q.erfs) != 0 || len(q.powers) != 0 || len(q.logCalls) != 0 {
			return false
		}
		for _, f := range q.logPeers {
			if f.Name() != "Abs" {
				return false
			}
		}
		return true
	}
	if len(q.erfs) != 0 {
		return q.gamma == nil && len(q.powers) == 0 && len(q.logCalls) == 0 && len(q.logPeers) == 0
	}
	if q.gamma != nil {
		return len(q.powers) == 0 && len(q.logCalls) == 0 && len(q.logPeers) == 0
	}
	if len(q.logCalls) == 0 {
		return len(q.powers) != 0 && len(q.logPeers) == 0
	}
	if len(q.powers) != 0 {
		return false
	}
	for _, f := range q.logPeers {
		switch f.Name() {
		case "Ldexp":
			if q.logVariant != "Log2" {
				return false
			}
		case "Abs":
			if q.logVariant == "Logb" {
				return false
			}
		default:
			return false
		}
	}
	return q.logVariant != ""
}
