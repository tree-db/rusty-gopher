package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

type unicodeRuneOperation uint16

const (
	unicodeRuneIsLetter unicodeRuneOperation = 1 << iota
	unicodeRuneIsNumber
	unicodeRuneToLower
	unicodeRuneIsLower
	unicodeRuneIsUpper
	unicodeRuneIsDigit
	unicodeRuneIsPunct
	unicodeRuneIsSymbol
	unicodeRuneIsHan
	unicodeRuneIsHiragana
	unicodeRuneIsKatakana
)

const unicodeRuneScriptOps = unicodeRuneIsHan | unicodeRuneIsHiragana | unicodeRuneIsKatakana

// The host Rust Unicode version is not a Go compatibility profile. For the
// supported Go toolchain the emitted deterministic data is fingerprinted,
// including the cases where Rust's Alphabetic and full lowercase differ.
const runeUnicodeGo = "go1.26.3"
const runeUnicodeVersion = "15.0.0"

var runeUnicodeSources = []struct{ path, hash string }{
	{"unicode/casetables.go", "b70c5009086ffaef3d8191924481b9b2a39108afb42d9f2b979ecf670c77670c"},
	{"unicode/digit.go", "dfb14dbbcb918a6c7ee9be15293327d022f9d64a4c1a90f9c8049b682e799761"},
	{"unicode/graphic.go", "46a43107a87c88cf17a05a557e00dbf6b0f4bb53ebcd7d3035e02f1e67c428be"},
	{"unicode/letter.go", "b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
	{"unicode/tables.go", "6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1"},
}

func (c *Compiler) checkRuneUnicodeTarget() {
	// Go export data names types and functions but not their implementation.
	// Match the actual target files, and don't claim equivalence for a Go
	// build overlay that could substitute unseen library or client source.
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	out, err := cmd.Output()
	var env map[string]string
	if err != nil || json.Unmarshal(out, &env) != nil || env["GOVERSION"] != runeUnicodeGo ||
		env["GOFLAGS"] != "" || env["GOEXPERIMENT"] != "" {
		fail("go-unicode-rune", "requires the pinned target Go "+runeUnicodeGo+" with empty GOFLAGS and GOEXPERIMENT")
	}
	pkg := c.opaqueStandardUnicode
	if pkg == nil || len(pkg.GoFiles) != len(runeUnicodeSources) ||
		len(pkg.CgoFiles)+len(pkg.SFiles)+len(pkg.CFiles)+len(pkg.HFiles)+len(pkg.CXXFiles)+len(pkg.MFiles)+
			len(pkg.FFiles)+len(pkg.SwigFiles)+len(pkg.SwigCXXFiles)+len(pkg.SysoFiles)+len(pkg.EmbedFiles) != 0 {
		fail("go-unicode-rune", "target Go Unicode production file set differs")
	}
	selected := map[string]int{}
	for _, f := range pkg.GoFiles {
		selected[f]++
	}
	for _, f := range runeUnicodeSources {
		base := filepath.Base(f.path)
		if selected[base] != 1 {
			fail("go-unicode-rune", "target Go Unicode production file set differs")
		}
		data, err := os.ReadFile(filepath.Join(pkg.Dir, base))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != f.hash {
			fail("go-unicode-rune", "target Go Unicode source differs: "+f.path)
		}
	}
	// The Go ranges are mutable exported variables. Direct uses already
	// require supported source lowering; don't overlook a linker alias in
	// the selected sources that could otherwise modify them invisibly.
	for _, key := range c.keys() {
		for _, f := range c.pkgs[key].Files {
			for _, g := range f.Comments {
				for _, comment := range g.List {
					if !strings.HasPrefix(comment.Text, "//go:linkname ") {
						continue
					}
					parts := strings.Fields(comment.Text)
					if len(parts) == 3 && strings.HasPrefix(parts[2], "unicode.") {
						c.bad(comment.Pos(), "go-unicode-rune", "linker alias could change pinned Go Unicode data")
					}
				}
			}
		}
	}
}

func (c *Compiler) exactRuneUnicode(p *Package, call *ast.CallExpr) unicodeRuneOperation {
	if c.opaqueStandardUnicode == nil || call.Ellipsis.IsValid() {
		return 0
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != "unicode" || f.Pkg().Scope().Lookup(f.Name()) != f {
		return 0
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Results().Len() != 1 {
		return 0
	}
	result := sig.Results().At(0).Type()
	if f.Name() == "Is" {
		if len(call.Args) != 2 || sig.Params().Len() != 2 ||
			!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Rune]) ||
			!types.Identical(result, types.Typ[types.Bool]) {
			return 0
		}
		return exactUnicodeScriptTable(p, f.Pkg(), sig.Params().At(0).Type(), call.Args[0])
	}
	if len(call.Args) != 1 || sig.Params().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Rune]) {
		return 0
	}
	switch f.Name() {
	case "IsLetter":
		if types.Identical(result, types.Typ[types.Bool]) {
			return unicodeRuneIsLetter
		}
	case "IsNumber":
		if types.Identical(result, types.Typ[types.Bool]) {
			return unicodeRuneIsNumber
		}
	case "IsLower":
		if types.Identical(result, types.Typ[types.Bool]) {
			return unicodeRuneIsLower
		}
	case "IsUpper":
		if types.Identical(result, types.Typ[types.Bool]) {
			return unicodeRuneIsUpper
		}
	case "IsDigit":
		if types.Identical(result, types.Typ[types.Bool]) {
			return unicodeRuneIsDigit
		}
	case "IsPunct":
		if types.Identical(result, types.Typ[types.Bool]) {
			return unicodeRuneIsPunct
		}
	case "IsSymbol":
		if types.Identical(result, types.Typ[types.Bool]) {
			return unicodeRuneIsSymbol
		}
	case "ToLower":
		if types.Identical(result, types.Typ[types.Rune]) {
			return unicodeRuneToLower
		}
	}
	return 0
}

// Accept exactly a qualified read of one pinned script table. A table value
// stored in a local, selected through a map, or returned by a call is not a
// compile-time argument to this specialization.
func exactUnicodeScriptTable(p *Package, stock *types.Package, argument types.Type, expr ast.Expr) unicodeRuneOperation {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return 0
	}
	qualifier, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return 0
	}
	name, ok := p.Info.Uses[qualifier].(*types.PkgName)
	if !ok || name.Imported() != stock {
		return 0
	}
	table, ok := stock.Scope().Lookup("RangeTable").(*types.TypeName)
	if !ok || !types.Identical(argument, types.NewPointer(table.Type())) {
		return 0
	}
	value, ok := p.Info.Uses[sel.Sel].(*types.Var)
	if !ok || stock.Scope().Lookup(sel.Sel.Name) != value || !types.Identical(value.Type(), argument) {
		return 0
	}
	switch value.Name() {
	case "Han":
		return unicodeRuneIsHan
	case "Hiragana":
		return unicodeRuneIsHiragana
	case "Katakana":
		return unicodeRuneIsKatakana
	}
	return 0
}

func (c *Compiler) checkUnicodeScriptUses() {
	// The Go package exports variables, not immutable table values. When a
	// static script test is used, allow only the proven direct reads of these
	// stock variables within the selected source graph. Never expose a
	// material table pointer or another alias to the same mutable stock data.
	allowed := map[*ast.Ident]bool{}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		usesIs := false
		for _, obj := range p.Info.Uses {
			f, ok := obj.(*types.Func)
			if ok && f.Pkg() != nil && f.Pkg().Path() == "unicode" && f.Name() == "Is" {
				usesIs = true
				break
			}
		}
		if !usesIs {
			continue
		}
		for _, file := range p.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok && c.exactRuneUnicode(p, call)&unicodeRuneScriptOps != 0 {
					allowed[ast.Unparen(call.Args[0]).(*ast.SelectorExpr).Sel] = true
				}
				return true
			})
		}
	}
	if len(allowed) == 0 {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		var first *ast.Ident
		for id, obj := range p.Info.Uses {
			v, ok := obj.(*types.Var)
			if ok && v.Pkg() != nil && v.Pkg().Path() == "unicode" &&
				v.Pkg().Scope().Lookup(v.Name()) == v && !allowed[id] &&
				(first == nil || id.Pos() < first.Pos()) {
				first = id
			}
		}
		if first != nil {
			c.bad(first.Pos(), "go-unicode-rune", "pinned script checks require direct stock table reads only")
		}
	}
}

func (c *Compiler) collectRuneUnicodeOrder() {
	if c.opaqueStandardUnicode == nil {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.runeUnicodeOrder {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && c.exactRuneUnicode(p, call) != 0 {
					c.runeUnicodeOrder = true
					return false
				}
				return true
			})
			if c.runeUnicodeOrder {
				c.checkRuneUnicodeTarget()
				c.checkUnicodeScriptUses()
				return
			}
		}
	}
}

func (e Emitter) runeUnicodeCall(n *ast.CallExpr) string {
	kind := e.c.exactRuneUnicode(e.p, n)
	if kind == 0 {
		return ""
	}
	if !e.c.runeUnicodeOrder {
		e.reject(n, "Unicode rune adapter requires checked Go operand order")
	}
	e.c.runeUnicodeOps |= kind
	fn := "is_letter"
	arg := 0
	if kind == unicodeRuneIsNumber {
		fn = "is_number"
	} else if kind == unicodeRuneToLower {
		fn = "to_lower"
	} else if kind == unicodeRuneIsLower {
		fn = "is_lower"
	} else if kind == unicodeRuneIsUpper {
		fn = "is_upper"
	} else if kind == unicodeRuneIsDigit {
		fn = "is_digit"
	} else if kind == unicodeRuneIsPunct {
		fn = "is_punct"
	} else if kind == unicodeRuneIsSymbol {
		fn = "is_symbol"
	} else if kind&unicodeRuneScriptOps != 0 {
		arg = 1 // Argument zero is a proven direct, fixed table read.
		switch kind {
		case unicodeRuneIsHan:
			fn = "is_han"
		case unicodeRuneIsHiragana:
			fn = "is_hiragana"
		case unicodeRuneIsKatakana:
			fn = "is_katakana"
		}
	}
	return "crate::go_unicode_rune::" + fn + "(" + e.lowerUnicodeCallOperand(n, kind) + e.eval(n.Args[arg], types.Typ[types.Rune]) + ")"
}

func runeMembershipTable(name string, set *unicode.RangeTable) (string, int) {
	var b strings.Builder
	fmt.Fprintf(&b, "const %s: &[(i32,i32,i32)] = &[\n", name)
	for _, r := range set.R16 {
		fmt.Fprintf(&b, "(%d,%d,%d),\n", r.Lo, r.Hi, r.Stride)
	}
	for _, r := range set.R32 {
		fmt.Fprintf(&b, "(%d,%d,%d),\n", r.Lo, r.Hi, r.Stride)
	}
	b.WriteString("];\n")
	return b.String(), len(set.R16) + len(set.R32)
}

type runeUnicodeTable struct {
	op         unicodeRuneOperation
	name, hash string
	data       func() (string, int)
	code       string
}

// Both emitters consume the same table generators and pinned digest list.
func runeUnicodeTables() []runeUnicodeTable {
	return []runeUnicodeTable{
		{unicodeRuneIsLetter, "unicode.IsLetter", "eb8164aa4600cdedb2a5d4dcc78d96b5eee3e6c7a8bd2b8471c8971f373b599f",
			func() (string, int) { return runeMembershipTable("GO_LETTER_RANGES", unicode.Letter) },
			unicodeIsLetterRuntime},
		{unicodeRuneIsNumber, "unicode.IsNumber", "e38f21eb6da4a9ec3704271527fd25c43ad1dd5d53090a5f3cc3d41dc9095461",
			func() (string, int) { return runeMembershipTable("GO_NUMBER_RANGES", unicode.Number) },
			unicodeIsNumberRuntime},
		{unicodeRuneIsLower, "unicode.IsLower", "e859c66bd513e695d170ced6e09cb7909f1732893856d6315e9d284dcf94b8a7",
			func() (string, int) { return runeMembershipTable("GO_LOWER_RANGES", unicode.Lower) },
			unicodeIsLowerRuntime},
		{unicodeRuneIsUpper, "unicode.IsUpper", "b4485c216b90e5ed8019ffa15808da1c3a90069d86781b8bf05c9107f695f769",
			func() (string, int) { return runeMembershipTable("GO_UPPER_RANGES", unicode.Upper) },
			unicodeIsUpperRuntime},
		{unicodeRuneIsDigit, "unicode.IsDigit", "07a1543c8033be20634b4ba2a044e0eb28f4596b2f425d81f2c65949e405b423",
			func() (string, int) { return runeMembershipTable("GO_DIGIT_RANGES", unicode.Digit) },
			unicodeIsDigitRuntime},
		{unicodeRuneIsPunct, "unicode.IsPunct", "466b743b58447bd3205094f6bceebe8e5079d8b255096b7f735189240dbd4e99",
			func() (string, int) { return runeMembershipTable("GO_PUNCT_RANGES", unicode.Punct) },
			unicodeIsPunctRuntime},
		{unicodeRuneIsSymbol, "unicode.IsSymbol", "ae932f5ff707fa4fbf987e442afded2508bb8653e453a904843db551a29e6711",
			func() (string, int) { return runeMembershipTable("GO_SYMBOL_RANGES", unicode.Symbol) },
			unicodeIsSymbolRuntime},
		{unicodeRuneIsHan, "unicode.Is(unicode.Han)", "0f3ea24e23d1f35f71f0813218bd6a991f8c5242c7548771c866ba7c1dc24c61",
			func() (string, int) { return runeMembershipTable("GO_HAN_RANGES", unicode.Han) },
			unicodeIsHanRuntime},
		{unicodeRuneIsHiragana, "unicode.Is(unicode.Hiragana)", "2a16177e145b9f027d16fa03ce472425f3fd3708516dba690b2029e3cf6f6dbc",
			func() (string, int) { return runeMembershipTable("GO_HIRAGANA_RANGES", unicode.Hiragana) },
			unicodeIsHiraganaRuntime},
		{unicodeRuneIsKatakana, "unicode.Is(unicode.Katakana)", "f1ac1cc494e5a6417a66646b5cf6ead843719336c711674f20342f9b8e6a3f80",
			func() (string, int) { return runeMembershipTable("GO_KATAKANA_RANGES", unicode.Katakana) },
			unicodeIsKatakanaRuntime},
		{unicodeRuneToLower, "unicode.ToLower", "5ba30fc08480548bb3dd42925e82702dc62bc0a215ef949d7054687ddb57026c",
			goSimpleLowerTable, simpleGoLowerRuntime + unicodeToLowerRuntime},
	}
}

func (c *Compiler) emitRuneUnicode(top *strings.Builder) {
	if c.runeUnicodeOps == 0 {
		return
	}
	if runtime.Version() != runeUnicodeGo || unicode.Version != runeUnicodeVersion {
		fail("go-unicode-rune", "requires Go "+runeUnicodeGo+" compiler Unicode "+runeUnicodeVersion)
	}
	const adapterManifest = "go2rust-stdlib-adapters.json"
	var adapters struct {
		Provided []string `json:"provided"`
	}
	if old := c.files[adapterManifest]; len(old) != 0 {
		if err := json.Unmarshal(old, &adapters); err != nil {
			fail("stdlib-manifest", err.Error())
		}
	}
	type tableEvidence struct {
		Operation string `json:"operation"`
		SHA256    string `json:"sha256"`
		Ranges    int    `json:"ranges"`
	}
	receipt := struct {
		Go      string            `json:"go_toolchain"`
		Unicode string            `json:"go_unicode_version"`
		Sources map[string]string `json:"go_source_sha256"`
		Tables  []tableEvidence   `json:"generated_tables"`
	}{Go: runeUnicodeGo, Unicode: runeUnicodeVersion, Sources: map[string]string{}}
	for _, f := range runeUnicodeSources {
		receipt.Sources[f.path] = f.hash
	}
	var b strings.Builder
	b.WriteString("// Go 1.26.3 Unicode table data; see LICENSE-Go and PATENTS-Go.\n")
	if c.runeUnicodeOps&(unicodeRuneIsLetter|unicodeRuneIsNumber|unicodeRuneIsLower|unicodeRuneIsUpper|unicodeRuneIsDigit|unicodeRuneIsPunct|unicodeRuneIsSymbol|unicodeRuneScriptOps) != 0 {
		b.WriteString(unicodeMembershipRuntime)
	}
	for _, item := range runeUnicodeTables() {
		if c.runeUnicodeOps&item.op == 0 {
			continue
		}
		data, ranges := item.data()
		if fmt.Sprintf("%x", sha256.Sum256([]byte(data))) != item.hash {
			fail("go-unicode-rune", "Unicode table differs from pinned Go data: "+item.name)
		}
		adapters.Provided = append(adapters.Provided, item.name)
		receipt.Tables = append(receipt.Tables, tableEvidence{item.name, item.hash, ranges})
		b.WriteString(data)
		b.WriteString(item.code)
	}
	top.WriteString("mod go_unicode_rune;\n")
	c.files["src/go_unicode_rune.rs"] = []byte(b.String())
	c.emitGo1263Licenses()
	stamp, err := json.Marshal(adapters)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[adapterManifest] = append(stamp, '\n')
	evidence, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		fail("go-unicode-rune", err.Error())
	}
	c.files["go2rust-unicode-rune.json"] = append(evidence, '\n')
}

const unicodeMembershipRuntime = `
fn go_rune_member(r: i32, ranges: &[(i32, i32, i32)]) -> bool {
    let i = ranges.partition_point(|&(_, hi, _)| hi < r);
    ranges.get(i).is_some_and(|&(lo, _, stride)| r >= lo && (r-lo) % stride == 0)
}
`
const unicodeIsLetterRuntime = `
pub(crate) fn is_letter(r: i32) -> bool {
    if (0..128).contains(&r) { return (r as u8).is_ascii_alphabetic(); }
    go_rune_member(r, GO_LETTER_RANGES)
}
`
const unicodeIsNumberRuntime = `
pub(crate) fn is_number(r: i32) -> bool {
    if (0..128).contains(&r) { return (r as u8).is_ascii_digit(); }
    go_rune_member(r, GO_NUMBER_RANGES)
}
`
const unicodeToLowerRuntime = `
pub(crate) fn to_lower(r: i32) -> i32 { simple_go_lower(r) }
`

const unicodeIsLowerRuntime = `
pub(crate) fn is_lower(r: i32) -> bool {
    if (0..128).contains(&r) { return (r as u8).is_ascii_lowercase(); }
    go_rune_member(r, GO_LOWER_RANGES)
}
`

const unicodeIsUpperRuntime = `
pub(crate) fn is_upper(r: i32) -> bool {
    if (0..128).contains(&r) { return (r as u8).is_ascii_uppercase(); }
    go_rune_member(r, GO_UPPER_RANGES)
}
`

const unicodeIsDigitRuntime = `
pub(crate) fn is_digit(r: i32) -> bool {
    if (0..128).contains(&r) { return (r as u8).is_ascii_digit(); }
    go_rune_member(r, GO_DIGIT_RANGES)
}
`

const unicodeIsPunctRuntime = `
pub(crate) fn is_punct(r: i32) -> bool { go_rune_member(r, GO_PUNCT_RANGES) }
`

const unicodeIsSymbolRuntime = `
pub(crate) fn is_symbol(r: i32) -> bool { go_rune_member(r, GO_SYMBOL_RANGES) }
`

const unicodeIsHanRuntime = `
pub(crate) fn is_han(r: i32) -> bool { go_rune_member(r, GO_HAN_RANGES) }
`

const unicodeIsHiraganaRuntime = `
pub(crate) fn is_hiragana(r: i32) -> bool { go_rune_member(r, GO_HIRAGANA_RANGES) }
`

const unicodeIsKatakanaRuntime = `
pub(crate) fn is_katakana(r: i32) -> bool { go_rune_member(r, GO_KATAKANA_RANGES) }
`
