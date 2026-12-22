package compiler

import "go/ast"

// A feature may choose its own reachability boundary without replacing the
// existing evaluation-order checks. Share that choice between ordinary
// function bodies and emitted package initializer RHSs.
type checkedFeatureOrder string

const (
	seekFeatureOrder         checkedFeatureOrder = "separate buffered I/O or Unicode adapter operands that mix calls with a possible trap"
	byteSortFeatureOrder     checkedFeatureOrder = "byte-slice SortFunc graph mixes calls with potentially trapping operands"
	countedYieldFeatureOrder checkedFeatureOrder = scopedIntYieldFeature + " mixes calls with potentially trapping operands"
)

func (e Emitter) needsCheckedFeatureOrder(feature checkedFeatureOrder, group []ast.Expr) bool {
	if len(group) < 2 {
		return false
	}
	switch feature {
	case seekFeatureOrder:
		return e.stringReaderSeekOrderOperands(group)
	case byteSortFeatureOrder:
		return e.byteSliceSortOrderOperands(group)
	case countedYieldFeatureOrder:
		plan := e.c.countedIntYields
		return plan != nil && e.checkedOrderOperands(group, plan.callees, unknownMayReachCountedIntYield)
	}
	return false
}
