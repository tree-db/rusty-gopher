package compiler

import (
	_ "embed"
	"go/types"
	"path/filepath"
)

// A native bounded Split leaf is only a provider ticket. The enclosing
// typed call site must separately prove its canonical owner and arguments
// within the admitted allocation envelope before using this function.
type nativeStockStringSplitLimit struct {
	compiler *Compiler
	stock    *types.Package
	goRoot   string
}

func (c *Compiler) prepareNativeStockStringSplitLimit(stock *types.Package) *nativeStockStringSplitLimit {
	if c == nil || stock == nil || stock.Path() != "strings" || c.pkgs["strings"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		!pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src"), nativeBoundedStockSplitPins) {
		return nil
	}
	return &nativeStockStringSplitLimit{c, stock, c.heapGoRoot}
}

func (q *nativeStockStringSplitLimit) operation(c *Compiler, f *types.Func) (string, int) {
	if q == nil || c == nil || f == nil || q.compiler != c || q.goRoot != c.heapGoRoot ||
		q.stock != f.Pkg() || f.Origin() != f || q.stock.Scope().Lookup(f.Name()) != f {
		return "", 0
	}
	target, arity := "", 0
	switch f.Name() {
	case "Split":
		target, arity = "strings_split_n", 2
	case "SplitN":
		target, arity = "strings_split_n", 3
	case "SplitAfter":
		target, arity = "strings_split_after_n", 2
	case "SplitAfterN":
		target, arity = "strings_split_after_n", 3
	default:
		return "", 0
	}
	str, integer := types.Typ[types.String], types.Typ[types.Int]
	args := []types.Type{str, str}
	if arity == 3 {
		args = append(args, integer)
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != arity || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.NewSlice(str)) {
		return "", 0
	}
	for i, want := range args {
		if !types.Identical(sig.Params().At(i).Type(), want) {
			return "", 0
		}
	}
	return target, arity
}

// Requires the genuine go_std root with byte_window_index and the shared
// byte string representation, not a competing standalone substring engine.
func (q *nativeStockStringSplitLimit) appendRuntime(c *Compiler, shared bool) {
	if q == nil || q.compiler != c {
		return
	}
	p := "src/go_std.rs"
	if !shared || len(c.files[p]) == 0 {
		fail("codegen", "native SplitN requires the checked shared string and byte-search runtime")
	}
	c.files[p] = append(c.files[p], nativeBoundedStockSplitRuntime...)
	c.emitGo1263Licenses()
}

var nativeBoundedStockSplitPins = map[string]nativeStockMathSourcePin{
	"strings/strings.go": {33374, "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
	"unicode/utf8/utf8.go": {17440, "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
	"internal/stringslite/strings.go": {3001, "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
	"runtime/malloc.go": {90694, "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f"},
	"runtime/slice.go": {18967, "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0"},
}

//go:embed runtime/go_native_strings_split_n.rs
var nativeBoundedStockSplitRuntime []byte
