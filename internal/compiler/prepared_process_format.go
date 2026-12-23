package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The complete physical fmt binding is a separate startup obligation.
// A borrowed output call being representable never blesses Sprintf,
// another alias or any unsupported stock fmt operation.
func (q *borrowedProcessConsolePlan) ownsFormatImport(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	if q == nil || p == nil || p.Type == nil || p.Info == nil || file == nil ||
		spec == nil || !slices.Contains(p.Files, file) || !slices.Contains(file.Imports, spec) {
		return false
	}
	b := checkedInitImport(p, spec)
	if b == nil || b.Pkg() != p.Type || b.Name() == "." || b.Name() == "_" ||
		b.Imported() == nil || b.Imported().Path() != "fmt" {
		return false
	}
	parents := parentNodes(file)
	count := 0
	for node := range ast.Preorder(file) {
		id, _ := node.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != b {
			continue
		}
		sel, _ := parents[id].(*ast.SelectorExpr)
		if sel == nil || sel.X != id || p.Info.Selections[sel] != nil {
			return false
		}
		host := fixtureOuter(sel, parents)
		call, _ := parents[host].(*ast.CallExpr)
		fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
		if call == nil || call.Fun != host || fn == nil || fn.Pkg() != b.Imported() ||
			b.Imported().Scope().Lookup(fn.Name()) != fn {
			return false
		}
		switch fn.Name() {
		case "Printf":
			if q.printfs[call] != p {
				return false
			}
		case "Sprintf":
			if q.sprintfs[call] != p {
				return false
			}
		default:
			return false
		}
		count++
	}
	return count > 0
}

// These are the complete pinned fmt implementation files. Their own
// startup is formatter/scanner-local pools, constants and private errors.
// The closed role exposes no address, state, formatter interface method,
// scanner or ambient side effect from any of those initial values.
func pinnedBorrowedFormatSources(root string) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	dir := filepath.Join(root, "src", "fmt")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	pins := map[string]struct {
		size int64
		sha  string
	}{
		"doc.go":    {15827, "400732eb804a960f2c1bdfbd88a5cb183e11e7a46bbb44f2b0784d0b1b171a05"},
		"errors.go": {2299, "01fd304868493a3aa1198cc79a56274930f687353e9405211ca063c1b8195ea6"},
		"format.go": {14069, "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335"},
		"print.go":  {32546, "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1"},
		"scan.go":   {32669, "ac416ad4fba7f9901c737a203950d5d57220d1401e4bc7f0a2420389b88a86cd"},
	}
	seen := 0
	for _, entry := range entries {
		n := entry.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		pin, ok := pins[n]
		info, err := entry.Info()
		if !ok || err != nil || !info.Mode().IsRegular() || info.Size() != pin.size {
			return false
		}
		f, err := os.Open(filepath.Join(dir, n))
		if err != nil {
			return false
		}
		opened, err := f.Stat()
		if err != nil || !os.SameFile(info, opened) || opened.Size() != pin.size {
			_ = f.Close()
			return false
		}
		raw, err := io.ReadAll(io.LimitReader(f, pin.size+1))
		closed := f.Close()
		if err != nil || closed != nil || int64(len(raw)) != pin.size || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.sha {
			return false
		}
		seen++
	}
	return seen == len(pins)
}
