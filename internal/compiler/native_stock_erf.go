package compiler

import (
	_ "embed"
	"go/types"
)

// Both public functions select the portable implementation on the admitted
// linux/amd64 Go toolchain. Each tail calls that toolchain's Exp twice.
var nativeStockErfPins = map[string]nativeStockMathSourcePin{
	"erf.go": {11785, "31cba8a8f66d6081eb393b85e6a0d2a3737ebb3fc3fb192867e393a2907c0c8c"},
	"stubs.go": {2634, "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015"},
}

//go:embed runtime/go_native_erf.rs
var nativeStockErfRuntime []byte

//go:embed runtime/go_native_erf.LICENSE
var nativeStockErfNotice []byte

func nativeStockErfOperation(stock *types.Package, fn *types.Func) string {
	if stock == nil || stock.Path() != "math" || fn == nil || fn.Pkg() != stock ||
		stock.Scope().Lookup(fn.Name()) != fn {
		return ""
	}
	if sig, arity := ordinaryNativeTrigSig(fn.Type()); arity != 1 || sig.Results().Len() != 1 {
		return ""
	}
	switch fn.Name() {
	case "Erf":
		return "erf_with_exp"
	case "Erfc":
		return "erfc_with_exp"
	}
	return ""
}

func nativeStockErfName(operation string) string {
	switch operation {
	case "erf_with_exp":
		return "Erf"
	case "erfc_with_exp":
		return "Erfc"
	}
	return ""
}
