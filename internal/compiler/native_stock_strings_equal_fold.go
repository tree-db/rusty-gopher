package compiler

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"go/types"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

// Keep canonical stock Unicode folding separate from any optional regexp
// or strings activation. No host case-folding or normalization is used.
type nativeStockEqualFold struct {
	compiler *Compiler
	stock    *types.Package
	root     string
	table    string
}

func (c *Compiler) prepareNativeStockEqualFold(stock *types.Package) *nativeStockEqualFold {
	if c == nil || stock == nil || stock.Path() != "strings" || c.pkgs["strings"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		runtime.Version() != "go1.26.3" || unicode.Version != "15.0.0" ||
		!pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src"), nativeStockEqualFoldPins) {
		return nil
	}
	table, n := nativeStockSimpleFoldTable()
	// Cross-check the built compiler's complete mapping against the
	// independent rendering of the pinned ASCII, special and CaseRanges tables.
	if n != 2878 || fmt.Sprintf("%x", sha256.Sum256([]byte(table))) != "13559654fe246ca1d01ce42a4b9fce70aefb8ef2d7f13543d25d779170cfeaec" {
		return nil
	}
	return &nativeStockEqualFold{c, stock, c.heapGoRoot, table}
}

func (q *nativeStockEqualFold) owns(c *Compiler, f *types.Func) bool {
	if q == nil || c == nil || f == nil || q.compiler != c || q.root != c.heapGoRoot ||
		q.table == "" || f.Pkg() != q.stock || f.Name() != "EqualFold" || f.Origin() != f || q.stock.Scope().Lookup("EqualFold") != f {
		return false
	}
	s, _ := f.Type().(*types.Signature)
	str, bit := types.Typ[types.String], types.Typ[types.Bool]
	return s != nil && s.Recv() == nil && !s.Variadic() && s.TypeParams().Len() == 0 &&
		s.Params().Len() == 2 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), str) && types.Identical(s.Params().At(1).Type(), str) &&
		types.Identical(s.Results().At(0).Type(), bit)
}

func nativeStockSimpleFoldTable() (string, int) {
	// unicode.SimpleFold here is the same canonical package built into
	// the pinned Go compiler, not Rust lowercase or full Unicode folding.
	var out strings.Builder
	out.WriteString("\nconst GO_SIMPLE_FOLD: &[(i32, i32)] = &[\n")
	entries := 0
	for runeValue := rune(0); runeValue <= unicode.MaxRune; runeValue++ {
		if next := unicode.SimpleFold(runeValue); next != runeValue {
			fmt.Fprintf(&out, "    (0x%x, 0x%x),\n", runeValue, next)
			entries++
		}
	}
	out.WriteString("];\n")
	return out.String(), entries
}

// The enclosing exact typed scope controls when to add this leaf. The
// optional regexp path may only reuse the checked rune mapping, not infer
// permission to compile or execute arbitrary regular expressions.
func (q *nativeStockEqualFold) appendRuntime(c *Compiler) {
	const path = "src/go_std.rs"
	if q == nil || c == nil || q.compiler != c || q.root != c.heapGoRoot || q.table == "" ||
		!c.usesStd || len(c.files[path]) == 0 {
		fail("codegen", "stock EqualFold lost its checked Unicode string dependencies")
	}
	c.files[path] = append(c.files[path], nativeStockEqualFoldRuntime...)
	c.files[path] = append(c.files[path], q.table...)
	c.emitGo1263Licenses()
}

var nativeStockEqualFoldPins = map[string]nativeStockMathSourcePin{
	"strings/strings.go": {33374, "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
	"unicode/letter.go": {10702, "b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
	"unicode/tables.go": {243953, "6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1"},
	"unicode/utf8/utf8.go": {17440, "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
}

//go:embed runtime/go_native_strings_equal_fold.rs
var nativeStockEqualFoldRuntime []byte
