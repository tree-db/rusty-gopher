package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// This only certifies an omitted standard-library initialization effect in
// the explicit process profile. It grants no io value, function, dynamic
// Reader origin, or runtime import permission beyond existing emitters.
func (c *Compiler) preparedProcessIOTypeImport(p *preparedBorrowedProcessArgv, pkg *Package,
	file *ast.File, spec *ast.ImportSpec) bool {
	if c == nil || p == nil || !p.pinned || p.compiler != c || p.entry == nil ||
		p.profile != heapMode || c.heapProfileName != p.profile || c.closedPackageInit != nil ||
		c.processInput != nil || c.terminalExit != nil || pkg != p.entry.launcher ||
		c.pkgs["io"] != nil || !c.stockRegularReadIO || !p.entry.exclusiveInvocation(c) {
		return false
	}
	return stockIOTypeOnlyFieldBinding(pkg, file, spec) && pinnedStartupIOTypeSources(c.heapGoRoot)
}

func stockIOTypeOnlyFieldBinding(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	if p == nil || p.Type == nil || p.Info == nil || file == nil || spec == nil ||
		spec.Name != nil && (spec.Name.Name == "." || spec.Name.Name == "_") {
		return false
	}
	var physicalFile, physicalSpec bool
	for _, candidate := range p.Files {
		physicalFile = physicalFile || candidate == file
	}
	for _, candidate := range file.Imports {
		physicalSpec = physicalSpec || candidate == spec
	}
	if !physicalFile || !physicalSpec {
		return false
	}
	binding := checkedInitImport(p, spec)
	if binding == nil || binding.Pkg() != p.Type || binding.Imported() == nil ||
		binding.Imported().Path() != "io" {
		return false
	}
	parent := parentNodes(file)
	seen := make(map[*ast.Ident]bool)
	clean := true
	ast.Inspect(file, func(n ast.Node) bool {
		if !clean {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok || p.Info.Uses[id] != binding {
			return true
		}
		sel, _ := parent[id].(*ast.SelectorExpr)
		if sel == nil || sel.X != id || p.Info.Selections[sel] != nil {
			clean = false
			return false
		}
		// The initial bridge needs typed field/parameter/result declarations,
		// not interface conversions, call sites, package state or aliases.
		field, _ := parent[sel].(*ast.Field)
		obj, _ := p.Info.Uses[sel.Sel].(*types.TypeName)
		if field == nil || field.Type != sel || obj == nil ||
			obj.Pkg() != binding.Imported() || binding.Imported().Scope().Lookup(obj.Name()) != obj {
			clean = false
			return false
		}
		if obj.Name() != "Reader" && obj.Name() != "Writer" {
			clean = false
			return false
		}
		named, _ := types.Unalias(obj.Type()).(*types.Named)
		in, _ := obj.Type().Underlying().(*types.Interface)
		if named == nil || named.Obj() != obj || in == nil || in.NumMethods() != 1 ||
			!types.Identical(p.Info.TypeOf(sel), obj.Type()) {
			clean = false
			return false
		}
		seen[id] = true
		return true
	})
	return clean && len(seen) != 0
}

// These are all the non-test Go 1.26.3 io implementation files. Their
// startup only installs unused private/stock values and sentinel data in
// this type-only role; it doesn't call Read, Write or start a Pipe. The
// surrounding prepared process still checks the exact pinned toolchain
// and closed single-threaded initialization before launching the program.
func pinnedStartupIOTypeSources(root string) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	dir := filepath.Join(root, "src", "io")
	rows, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	pins := map[string]struct {
		size int64
		sha string
	}{
		"io.go": {23003, "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"},
		"multi.go": {3419, "acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e"},
		"pipe.go": {5239, "75ef56f505592fcffb188bf7660c6ea6abede3f2701b500d6946fa519c37e233"},
	}
	var visited int
	for _, row := range rows {
		name := row.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		pin, ok := pins[name]
		info, err := row.Info()
		if !ok || err != nil || !info.Mode().IsRegular() || info.Size() != pin.size {
			return false
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return false
		}
		opened, statErr := f.Stat()
		if statErr != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() || opened.Size() != pin.size {
			_ = f.Close()
			return false
		}
		body, readErr := io.ReadAll(io.LimitReader(f, pin.size+1))
		closeErr := f.Close()
		if readErr != nil || closeErr != nil || int64(len(body)) != pin.size || fmt.Sprintf("%x", sha256.Sum256(body)) != pin.sha {
			return false
		}
		visited++
	}
	return visited == len(pins)
}
