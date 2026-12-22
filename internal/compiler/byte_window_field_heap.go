package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
)

const byteWindowFieldHeapFeature = "profiled dynamic byte copy passed to an ordinary function field"

var byteWindowFieldHeapSources = [...]struct{ path, sha string }{
	{"cmd/compile/internal/escape/call.go", "432bd8e8472364ac5124c402402146b10e3190338373935e4b7db531e58e03ca"},
	{"cmd/compile/internal/ir/expr.go", "a2f3c1809dfde0fbdd5d4c814b35ca6671b71709bc0a5a7d79ef8a7ed2e8fd50"},
	{"cmd/compile/internal/walk/convert.go", "dff79da5df66cd29cb7352291d09a457b4a81e4575028fc4537a227f565156b5"},
	{"cmd/compile/internal/walk/expr.go", "6741044782783f9ad9930d3f6111e6f6c4fe16993ad158d285e3233e8c55ef62"},
	{"runtime/string.go", "ba5aca9b7febcacdbe0e49c308768d79e09da1b2ddd4184e973d9f0c33b95c75"},
	{"cmd/compile/internal/inline/interleaved/interleaved.go", "4eb8d4491bcddaca927fb07be5317e7b34110f56b82a1bda85374d828e61c33f"},
	{"cmd/compile/internal/devirtualize/pgo.go", "729e8549b22068b3ed1953f49560aaa0f056457f7193457eb30004f67b999baf"},
	{"cmd/go/internal/load/pkg.go", "8ab6cf53b1674ef93d500b1ab07df3dc650fe003374ce14c31d992f899f4d339"},
}

// At this exact opaque function field the argument's byte-slice header is
// observable by arbitrary Go callers, not just by contents-only adapters.
// Reuse the qualified standalone heap-copy runtime; default-profile capacity
// fencing and the existing order check on the argument stay in force.
func (e Emitter) byteWindowFieldHeapOperand(call *ast.CallExpr, sig *types.Signature) string {
	if !e.c.heapNoInline || e.genericName != "" || e.test || !ordinaryByteWindowSignature(sig) {
		return ""
	}
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return ""
	}
	fun, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	sel := e.p.Info.Selections[fun]
	if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || !sel.Indirect() {
		return ""
	}
	if !e.byteWindowHeapLocal(fun.X) {
		return ""
	}
	recv := e.ptrElem(e.p.Info.TypeOf(fun.X))
	if recv == nil || recv.Obj().Pkg() != e.p.Type {
		return ""
	}
	if _, record := recv.Underlying().(*types.Struct); !record {
		return ""
	}
	conv, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok || !dynamicStringBytes(e.p.Info, conv) ||
		!types.Identical(e.p.Info.TypeOf(conv), types.NewSlice(types.Typ[types.Byte])) {
		return ""
	}
	input := conv.Args[0]
	if !e.byteWindowHeapString(input) {
		return ""
	}
	kind := "plain"
	if add, ok := ast.Unparen(input).(*ast.BinaryExpr); ok && add.Op == token.ADD {
		kind = "concat"
	}
	if e.c.byteWindowFieldHeapArgs == nil {
		e.c.checkByteWindowFieldHeapProfile(call)
		e.c.byteWindowFieldHeapArgs = map[*ast.CallExpr]string{}
	}
	e.c.byteWindowFieldHeapArgs[conv] = kind
	e.c.usesSlice = true
	return "crate::go_slice::stored_string_bytes(" + e.eval(input, types.Typ[types.String]) + ")"
}

func (e Emitter) byteWindowHeapLocal(x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	return ok && v.Pkg() == e.p.Type && v.Parent() != nil &&
		v.Parent() != e.p.Type.Scope() && e.slotVar(id) == nil
}

// Only immutable local string values, string constants, exact Itoa, and
// native string concatenation are admitted here. Do not hide an effect
// in a more general expression, or loosen function handle call ordering.
func (e Emitter) byteWindowHeapString(x ast.Expr) bool {
	x = ast.Unparen(x)
	tv := e.p.Info.Types[x]
	if tv.Value != nil {
		return tv.Value.Kind() == constant.String
	}
	if !types.Identical(tv.Type, types.Typ[types.String]) {
		return false
	}
	switch n := x.(type) {
	case *ast.Ident:
		return e.byteWindowHeapLocal(n)
	case *ast.BinaryExpr:
		return n.Op == token.ADD && e.byteWindowHeapString(n.X) && e.byteWindowHeapString(n.Y)
	case *ast.CallExpr:
		return e.decimalItoaArg(n) != nil
	default:
		return false
	}
}

func (c *Compiler) checkByteWindowFieldHeapProfile(call *ast.CallExpr) {
	if c.heapProfileName != heapNoInlineMode || c.heapGoRoot == "" {
		c.bad(call.Pos(), "byte-heap-profile", byteWindowFieldHeapFeature+" requires the exact no-inline heap profile")
	}
	// GOFLAGS are already pinned empty by the profile. An automatic PGO
	// input can still devirtualize a call despite -l. Rule it out in every
	// selected package directory before using Go's unknown-callee escape rule.
	dirs := map[string]bool{c.root: true}
	for _, key := range c.keys() {
		dir := c.pkgs[key].Dir
		if !filepath.IsAbs(dir) {
			c.bad(call.Pos(), "byte-heap-profile", byteWindowFieldHeapFeature+" requires checked local package directories")
		}
		dirs[dir] = true
	}
	var paths []string
	for dir := range dirs {
		paths = append(paths, dir)
	}
	sort.Strings(paths)
	for _, dir := range paths {
		if _, err := os.Lstat(filepath.Join(dir, "default.pgo")); !os.IsNotExist(err) {
			c.bad(call.Pos(), "byte-heap-profile", byteWindowFieldHeapFeature+" excludes automatic PGO input")
		}
	}
	for _, src := range byteWindowFieldHeapSources {
		raw, err := os.ReadFile(filepath.Join(c.heapGoRoot, "src", filepath.FromSlash(src.path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != src.sha {
			c.bad(call.Pos(), "byte-heap-profile", "toolchain source differs: "+src.path)
		}
	}
}

func (c *Compiler) emitByteWindowFieldHeapProof() {
	type site struct {
		Go     string `json:"go"`
		Line   int    `json:"line"`
		Column int    `json:"column"`
		Kind   string `json:"kind"`
	}
	var sites []site
	for conv, kind := range c.byteWindowFieldHeapArgs {
		at := c.fs.PositionFor(conv.Pos(), false)
		file, err := filepath.Rel(c.root, at.Filename)
		if err != nil || !filepath.IsLocal(file) {
			c.bad(conv.Pos(), "byte-heap-profile", "byte-window conversion is outside original sources")
		}
		sites = append(sites, site{filepath.ToSlash(file), at.Line, at.Column, kind})
	}
	sort.Slice(sites, func(i, j int) bool {
		a, b := sites[i], sites[j]
		if a.Go != b.Go {
			return a.Go < b.Go
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})
	pins := make(map[string]string, len(byteWindowFieldHeapSources))
	for _, src := range byteWindowFieldHeapSources {
		pins[src.path] = src.sha
	}
	data, err := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Scope   string            `json:"scope"`
		Sources map[string]string `json:"go_source_sha256"`
		Sites   []site            `json:"sites"`
	}{heapNoInlineMode, byteWindowFieldHeapFeature, pins, sites}, "", "  ")
	if err != nil {
		fail("byte-heap-profile", err.Error())
	}
	c.files["go2rust-byte-window-field-heap.json"] = append(data, '\n')
	c.emitGo1263Licenses()
}
