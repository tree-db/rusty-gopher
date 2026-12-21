package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strconv"
)

const stdlibCallSiteFile = "go2rust-stdlib-call-sites.json"

// Actual generated Rust literals escape every byte zero. This sentinel can
// only be introduced internally. It is attached within a lowering's fragment,
// removed from the accepted leaves before publish (and before rustfmt/Cargo),
// and never written to disk. A fragment that gets discarded cannot count.
const stdlibCallSiteMarker = "\x00GO2RUST_STDLIB_CALL_SITE:"

type auditedStdlibCall uint8

const (
	stdlibBitsLen64 auditedStdlibCall = iota + 1
	stdlibRuneCountInString
	stdlibUnicodeIsLetter
	stdlibUnicodeIsNumber
	stdlibUnicodeToLower
	stdlibBitsRotateLeft64
	stdlibLittleEndianUint16
	stdlibLittleEndianUint32
	stdlibLittleEndianUint64
	stdlibBitsTrailingZeros8
	stdlibBitsOnesCount8
	stdlibBitsLen
	stdlibBitsRotateLeft32
	stdlibSlicesBackward
	stdlibSlicesAll
	stdlibSlicesValues
	stdlibUnicodeIsLower
	stdlibUnicodeIsUpper
	stdlibUnicodeIsDigit
	stdlibUnicodeIsPunct
	stdlibUnicodeIsSymbol
	stdlibUnicodeIsScript
)

var auditedStdlibCalls = [...]struct {
	symbol, kind, rust string
}{
	stdlibBitsLen64:          {"math/bits.Len64", "rust-primitive", "bits_len64"},
	stdlibRuneCountInString:  {"unicode/utf8.RuneCountInString", "compatibility-shim", "string_rune_count"},
	stdlibUnicodeIsLetter:    {"unicode.IsLetter", "compatibility-shim", "is_letter"},
	stdlibUnicodeIsNumber:    {"unicode.IsNumber", "compatibility-shim", "is_number"},
	stdlibUnicodeToLower:     {"unicode.ToLower", "compatibility-shim", "to_lower"},
	stdlibUnicodeIsLower:     {"unicode.IsLower", "compatibility-shim", "is_lower"},
	stdlibUnicodeIsUpper:     {"unicode.IsUpper", "compatibility-shim", "is_upper"},
	stdlibUnicodeIsDigit:     {"unicode.IsDigit", "compatibility-shim", "is_digit"},
	stdlibUnicodeIsPunct:     {"unicode.IsPunct", "compatibility-shim", "is_punct"},
	stdlibUnicodeIsSymbol:    {"unicode.IsSymbol", "compatibility-shim", "is_symbol"},
	stdlibUnicodeIsScript:    {"unicode.Is", "compatibility-shim", ""},
	stdlibBitsRotateLeft64:   {"math/bits.RotateLeft64", "rust-primitive", ""},
	stdlibLittleEndianUint16: {"encoding/binary.LittleEndian.Uint16", "compatibility-shim", "read_le16"},
	stdlibLittleEndianUint32: {"encoding/binary.LittleEndian.Uint32", "compatibility-shim", "read_le32"},
	stdlibLittleEndianUint64: {"encoding/binary.LittleEndian.Uint64", "compatibility-shim", "read_le64"},
	stdlibBitsTrailingZeros8: {"math/bits.TrailingZeros8", "rust-primitive", ""},
	stdlibBitsOnesCount8:     {"math/bits.OnesCount8", "rust-primitive", ""},
	stdlibBitsRotateLeft32:   {"math/bits.RotateLeft32", "rust-primitive", ""},
	stdlibBitsLen:            {"math/bits.Len", "rust-primitive", ""},
	stdlibSlicesBackward:     {"slices.Backward", "compatibility-shim", ""},
	stdlibSlicesAll:          {"slices.All", "compatibility-shim", ""},
	stdlibSlicesValues:       {"slices.Values", "compatibility-shim", ""},
}

type stdlibCallSite struct {
	Package string `json:"package"`
	Go      string `json:"go"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Symbol  string `json:"symbol"`
	Kind    string `json:"kind"`
}

type stdlibCallSiteAudit struct {
	// IDs are used only in temporary fragments. Do not serialize token.Pos:
	// it depends on how much unrelated Go source was parsed in this run.
	candidates map[token.Pos]stdlibCallSite
}

func (c *Compiler) noteAuditedStdlibOrigin(p *GoPackage) {
	if !p.Goroot || !p.Standard || p.ForTest != "" {
		return
	}
	switch p.ImportPath {
	case "math/bits":
		c.hasStandardAuditBits = true
	case "unicode/utf8":
		c.hasStandardAuditUTF8 = true
	case "encoding/binary":
		c.hasStandardAuditBinary = true
	case "internal/bytealg":
		c.hasStandardBytealg = true
	}
}

func (e Emitter) lowerStdlibCallOperand(n *ast.CallExpr, rustName string) string {
	if e.c.stdlibCallAudit == nil {
		return ""
	}
	// Inspect provenance only inside the branch that is returning an
	// already supported Rust call. Never record an import or a wrapper
	// merely supplied along with some other operation's runtime.
	var call auditedStdlibCall
	var input, result types.Type
	wantPath, wantName := "", ""
	switch rustName {
	case auditedStdlibCalls[stdlibBitsLen64].rust:
		if !e.c.hasStandardAuditBits {
			return ""
		}
		call, wantPath, wantName = stdlibBitsLen64, "math/bits", "Len64"
		input, result = types.Typ[types.Uint64], types.Typ[types.Int]
	case auditedStdlibCalls[stdlibRuneCountInString].rust:
		if !e.c.hasStandardAuditUTF8 {
			return ""
		}
		call, wantPath, wantName = stdlibRuneCountInString, "unicode/utf8", "RuneCountInString"
		input, result = types.Typ[types.String], types.Typ[types.Int]
	default:
		return ""
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != wantPath || f.Name() != wantName || f.Pkg().Scope().Lookup(wantName) != f {
		return ""
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 1 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), input) || !types.Identical(sig.Results().At(0).Type(), result) {
		return ""
	}
	return e.markStdlibCallSite(n, call)
}

func (e Emitter) lowerUnicodeCallOperand(n *ast.CallExpr, kind unicodeRuneOperation) string {
	if e.c.stdlibCallAudit == nil {
		return ""
	}
	// The existing Unicode lowering already checked the genuine stdlib
	// origin, exact signature and operation-specific compatibility data.
	switch kind {
	case unicodeRuneIsLetter:
		return e.markStdlibCallSite(n, stdlibUnicodeIsLetter)
	case unicodeRuneIsNumber:
		return e.markStdlibCallSite(n, stdlibUnicodeIsNumber)
	case unicodeRuneToLower:
		return e.markStdlibCallSite(n, stdlibUnicodeToLower)
	case unicodeRuneIsLower:
		return e.markStdlibCallSite(n, stdlibUnicodeIsLower)
	case unicodeRuneIsUpper:
		return e.markStdlibCallSite(n, stdlibUnicodeIsUpper)
	case unicodeRuneIsDigit:
		return e.markStdlibCallSite(n, stdlibUnicodeIsDigit)
	case unicodeRuneIsPunct:
		return e.markStdlibCallSite(n, stdlibUnicodeIsPunct)
	case unicodeRuneIsSymbol:
		return e.markStdlibCallSite(n, stdlibUnicodeIsSymbol)
	case unicodeRuneIsHan, unicodeRuneIsHiragana, unicodeRuneIsKatakana:
		return e.markStdlibCallSite(n, stdlibUnicodeIsScript)
	}
	return ""
}

func (e Emitter) lowerBitsRotateOperand(n *ast.CallExpr, width int) string {
	if e.c.stdlibCallAudit == nil || !e.c.hasStandardAuditBits {
		return ""
	}
	// Only emitBitsRotate calls this, after exactBitsRotateWidth matched
	// the opaque package function and its two-argument signature.
	if width == 32 {
		return e.markStdlibCallSite(n, stdlibBitsRotateLeft32)
	}
	return e.markStdlibCallSite(n, stdlibBitsRotateLeft64)
}

func (e Emitter) lowerEndianReadOperand(n *ast.CallExpr, recv *ast.SelectorExpr, sel *types.Selection, pkg *types.Package, rustName string) string {
	if e.c.stdlibCallAudit == nil || !e.c.hasStandardAuditBinary ||
		pkg.Path() != "encoding/binary" || e.c.pkgs[pkg.Path()] != nil ||
		len(n.Args) != 1 || n.Ellipsis.IsValid() || sel.Kind() != types.MethodVal || sel.Indirect() || len(sel.Index()) != 1 {
		return ""
	}
	// A native byte primitive still needs this checked Go slice shim.
	// Audit only LittleEndian reads, not the bundled BigEndian/Put helpers.
	var kind auditedStdlibCall
	var result types.BasicKind
	var name string
	switch rustName {
	case auditedStdlibCalls[stdlibLittleEndianUint16].rust:
		kind, result, name = stdlibLittleEndianUint16, types.Uint16, "Uint16"
	case auditedStdlibCalls[stdlibLittleEndianUint32].rust:
		kind, result, name = stdlibLittleEndianUint32, types.Uint32, "Uint32"
	case auditedStdlibCalls[stdlibLittleEndianUint64].rust:
		kind, result, name = stdlibLittleEndianUint64, types.Uint64, "Uint64"
	default:
		return ""
	}
	value, ok := e.p.Info.Uses[recv.Sel].(*types.Var)
	if !ok || value.Pkg() != pkg || value != pkg.Scope().Lookup("LittleEndian") {
		return ""
	}
	t, _ := types.Unalias(value.Type()).(*types.Named)
	if t == nil || t.Obj().Pkg() != pkg || t.Obj().Name() != "littleEndian" || !types.Identical(sel.Recv(), t) {
		return ""
	}
	f, ok := sel.Obj().(*types.Func)
	if !ok || f.Pkg() != pkg || f.Name() != name {
		return ""
	}
	s := f.Type().(*types.Signature)
	if s.Recv() == nil || !types.Identical(s.Recv().Type(), t) || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != 1 || !goBytes(s.Params().At(0).Type()) || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[result]) {
		return ""
	}
	return e.markStdlibCallSite(n, kind)
}

func (e Emitter) markStdlibCallSite(n *ast.CallExpr, kind auditedStdlibCall) string {
	id := n.Pos()
	pos := e.c.fs.PositionFor(id, false)
	rel, err := filepath.Rel(e.c.root, pos.Filename)
	if !pos.IsValid() || err != nil || !in(e.c.root, pos.Filename) {
		e.reject(n, "stdlib callsite has no physical source within the selected module")
	}
	k := auditedStdlibCalls[kind]
	site := stdlibCallSite{e.p.ImportPath, filepath.ToSlash(rel), pos.Line, pos.Column, k.symbol, k.kind}
	audit := e.c.stdlibCallAudit
	if old, ok := audit.candidates[id]; ok && old != site {
		e.reject(n, "stdlib callsite identity differs across emitted instances")
	}
	audit.candidates[id] = site
	return stdlibCallSiteMarker + strconv.Itoa(int(id)) + "\x00"
}

func (c *Compiler) finishStdlibCallSites() {
	if c.stdlibCallAudit == nil {
		return
	}
	type summary struct {
		Symbol string `json:"symbol"`
		Kind   string `json:"kind"`
		Count  int    `json:"count"`
	}
	seen := map[token.Pos]bool{}
	sites := []stdlibCallSite{}
	for _, leaf := range c.manifest {
		source := c.files[leaf.Rust]
		if !bytes.Contains(source, []byte(stdlibCallSiteMarker)) {
			continue
		}
		out := make([]byte, 0, len(source))
		for {
			start := bytes.IndexByte(source, 0)
			if start < 0 {
				out = append(out, source...)
				break
			}
			out = append(out, source[:start]...)
			if !bytes.HasPrefix(source[start:], []byte(stdlibCallSiteMarker)) {
				fail("stdlib-call-sites", "unrecognized internal marker in a generated source file")
			}
			tail := source[start+len(stdlibCallSiteMarker):]
			end := bytes.IndexByte(tail, 0)
			if end < 0 {
				fail("stdlib-call-sites", "unterminated internal callsite marker")
			}
			index, err := strconv.Atoi(string(tail[:end]))
			id := token.Pos(index)
			site, known := c.stdlibCallAudit.candidates[id]
			if err != nil || !known {
				fail("stdlib-call-sites", "internal callsite marker has no typed source site")
			}
			if !seen[id] {
				seen[id] = true
				sites = append(sites, site)
			}
			source = tail[end+1:]
		}
		c.files[leaf.Rust] = out
	}
	// The scan must not silently bypass other generated Rust. Invariant
	// violations fail before anything (including the output ledger) is staged.
	for path, b := range c.files {
		if filepath.Ext(path) == ".rs" && bytes.IndexByte(b, 0) >= 0 {
			fail("stdlib-call-sites", "internal marker leaked outside accepted source leaves")
		}
	}
	sort.Slice(sites, func(i, j int) bool {
		a, b := sites[i], sites[j]
		if a.Go != b.Go {
			return a.Go < b.Go
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		return a.Symbol < b.Symbol
	})
	covered, counts := []string{}, []summary{}
	bySymbol := map[string]int{}
	for _, site := range sites {
		bySymbol[site.Symbol]++
	}
	for _, op := range auditedStdlibCalls[1:] {
		covered = append(covered, op.symbol)
		if count := bySymbol[op.symbol]; count > 0 {
			counts = append(counts, summary{op.symbol, op.kind, count})
		}
	}
	data, err := json.MarshalIndent(struct {
		Schema  string           `json:"schema"`
		Covered []string         `json:"covered_symbols"`
		Sites   []stdlibCallSite `json:"sites"`
		Counts  []summary        `json:"counts"`
	}{"go2rust-stdlib-call-sites/v1", covered, sites, counts}, "", "  ")
	if err != nil {
		fail("stdlib-call-sites", err.Error())
	}
	c.files[stdlibCallSiteFile] = append(data, '\n')
}
