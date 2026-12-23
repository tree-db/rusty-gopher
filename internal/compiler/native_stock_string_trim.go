package compiler

import (
	_ "embed"
	"go/types"
	"path/filepath"
	"strings"
)

// This prepared provider contains the pinned direct callable only. It
// does not authorize an ordinary call, retained variable, or import until
// the caller proves that exact source declaration and use graph.
type nativeStockStringTrim struct {
	compiler *Compiler
	stock    *types.Package
	root     string
}

func (c *Compiler) prepareNativeStockStringTrim(pkg *types.Package) *nativeStockStringTrim {
	if c == nil || pkg == nil || pkg.Path() != "strings" || c.heapProfileName != heapMode ||
		c.heapClasses == "" || c.pkgs["strings"] != nil || !filepath.IsAbs(c.heapGoRoot) ||
		!pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src"), nativeStockStringTrimPins) {
		return nil
	}
	return &nativeStockStringTrim{compiler: c, stock: pkg, root: c.heapGoRoot}
}

func (q *nativeStockStringTrim) operation(c *Compiler, fn *types.Func) string {
	if q == nil || c == nil || fn == nil || q.compiler != c || q.root != c.heapGoRoot ||
		q.stock == nil || q.stock != fn.Pkg() || fn.Origin() != fn ||
		q.stock.Scope().Lookup(fn.Name()) != fn ||
		!externalMathGoSignature(fn, []types.BasicKind{types.String, types.String}, types.String) {
		return ""
	}
	switch fn.Name() {
	case "Trim":
		return "trim"
	case "TrimLeft":
		return "trim_left"
	case "TrimRight":
		return "trim_right"
	case "TrimPrefix":
		return "trim_prefix"
	case "TrimSuffix":
		return "trim_suffix"
	default:
		return ""
	}
}

func (q *nativeStockStringTrim) provedFunction(c *Compiler, f *types.Func) string {
	if kind := q.operation(c, f); kind != "" {
		return "crate::go_native_strings_trim::" + kind
	}
	return ""
}

// The actual transaction must choose shared immutable string storage prior
// to calling this helper. The ordinary base layout copies views; a live
// native stock trim should keep its input range/backing for nonempty slices.
func (q *nativeStockStringTrim) emitRuntime(c *Compiler, out *strings.Builder, testOnly, shared bool) {
	if q == nil || c != q.compiler || out == nil {
		return
	}
	if !shared {
		fail("codegen", "native stock trim requires shared immutable string storage")
	}
	if testOnly {
		out.WriteString("#[cfg(test)]\n")
	}
	out.WriteString("mod go_native_strings_trim;\n")
	c.files["src/go_native_strings_trim.rs"] = append(append([]byte(nil), nativeStockStringTrimRuntime...), []byte(utf8SuffixRuntime)...)
	c.emitGo1263Licenses()
}

var nativeStockStringTrimPins = map[string]nativeStockMathSourcePin{
	"strings/strings.go":              {33374, "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
	"internal/stringslite/strings.go": {3001, "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
	"unicode/utf8/utf8.go":             {17440, "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
}

//go:embed runtime/go_native_strings_trim.rs
var nativeStockStringTrimRuntime []byte
