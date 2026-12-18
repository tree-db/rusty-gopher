package main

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
)

var auditedStdlibCalls = [...]struct {
	symbol, kind, rust string
}{
	stdlibBitsLen64:         {"math/bits.Len64", "rust-primitive", "bits_len64"},
	stdlibRuneCountInString: {"unicode/utf8.RuneCountInString", "compatibility-shim", "string_rune_count"},
	stdlibUnicodeIsLetter:   {"unicode.IsLetter", "compatibility-shim", "is_letter"},
	stdlibUnicodeIsNumber:   {"unicode.IsNumber", "compatibility-shim", "is_number"},
	stdlibUnicodeToLower:    {"unicode.ToLower", "compatibility-shim", "to_lower"},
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
	}
	return ""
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
