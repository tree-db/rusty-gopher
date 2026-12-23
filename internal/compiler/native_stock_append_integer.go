package compiler

import (
	_ "embed"
	"go/types"
	"path/filepath"
)

type nativeStockAppendInteger struct {
	compiler *Compiler
	stock    *types.Package
	root     string
}

func (c *Compiler) prepareNativeStockAppendInteger(stock *types.Package) *nativeStockAppendInteger {
	if c == nil || stock == nil || stock.Path() != "strconv" || c.pkgs["strconv"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		!pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src"), nativeAppendIntegerPins) {
		return nil
	}
	return &nativeStockAppendInteger{c, stock, c.heapGoRoot}
}

func (q *nativeStockAppendInteger) operation(c *Compiler, f *types.Func) (string, types.Type) {
	if q == nil || c == nil || f == nil || q.compiler != c || q.root != c.heapGoRoot ||
		f.Pkg() != q.stock || f.Origin() != f || q.stock.Scope().Lookup(f.Name()) != f {
		return "", nil
	}
	var entry string
	var integer types.Type
	switch f.Name() {
	case "AppendInt":
		entry, integer = "append_int", types.Typ[types.Int64]
	case "AppendUint":
		entry, integer = "append_uint", types.Typ[types.Uint64]
	default:
		return "", nil
	}
	s, _ := f.Type().(*types.Signature)
	bytes := types.NewSlice(types.Typ[types.Byte])
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != 3 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), bytes) ||
		!types.Identical(s.Params().At(1).Type(), integer) ||
		!types.Identical(s.Params().At(2).Type(), types.Typ[types.Int]) ||
		!types.Identical(s.Results().At(0).Type(), bytes) {
		return "", nil
	}
	return entry, integer
}

var nativeAppendIntegerPins = map[string]nativeStockMathSourcePin{
	"strconv/number.go": {11360, "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e"},
	"internal/strconv/itoa.go": {6171, "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5"},
	"runtime/slice.go": {18967, "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0"},
	"runtime/malloc.go": {90694, "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f"},
	"runtime/msize.go": {1383, "0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd"},
}

//go:embed runtime/go_native_append_integer.rs
var nativeAppendIntegerRuntime []byte
