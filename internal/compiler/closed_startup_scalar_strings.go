package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/constant"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type startupStringTrim struct {
	pkg *Package
	fn  *types.Func
}

// The complete physical import is licensed only for direct byte-string
// calls with a constant separator. Other APIs, function values, and
// arbitrary strings package values cannot inherit that permission.
func (c *Compiler) prepareStartupScalarStrings(p *Package, file *ast.File, index int,
	im *ast.ImportSpec) map[*ast.CallExpr]startupStringTrim {
	if c == nil || p == nil || p.Info == nil || im == nil || im.Path == nil ||
		!c.stockStringByte || c.pkgs["strings"] != nil || c.rustLayout != nil || c.stdlibCallAudit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) {
		return nil
	}
	path, err := strconv.Unquote(im.Path.Value)
	if err != nil || path != "strings" || !c.explicitInitSelectedFile(p, index, file) {
		return nil
	}
	prefixes := startupScalarStringCalls(p, file, im)
	if prefixes == nil || !pinnedStartupScalarStringSources(c.heapGoRoot) {
		return nil
	}
	return prefixes
}

func startupScalarStringCall(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "strings" || fn.Origin() != fn ||
		fn.Pkg().Scope().Lookup(fn.Name()) != fn || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return false
	}
	sig := fn.Type().(*types.Signature)
	str, boolean := types.Typ[types.String], types.Typ[types.Bool]
	prefix := p.Info.Types[call.Args[1]].Value
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), str) || !types.Identical(sig.Params().At(1).Type(), str) ||
		prefix == nil || prefix.Kind() != constant.String {
		return false
	}
	out := sig.Results()
	switch fn.Name() {
	case "HasPrefix":
		return out.Len() == 1 && types.Identical(out.At(0).Type(), boolean)
	case "TrimPrefix":
		return out.Len() == 1 && types.Identical(out.At(0).Type(), str)
	case "Cut":
		return out.Len() == 3 && types.Identical(out.At(0).Type(), str) &&
			types.Identical(out.At(1).Type(), str) && types.Identical(out.At(2).Type(), boolean)
	}
	return false
}

func startupScalarStringOrdinaryBody(p *Package, call *ast.CallExpr, parents map[ast.Node]ast.Node) bool {
	for node := parents[call]; node != nil; node = parents[node] {
		switch d := node.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			return false
		case *ast.FuncDecl:
			f, _ := p.Info.Defs[d.Name].(*types.Func)
			return f != nil && f.Pkg() == p.Type && f.Origin() == f && d.Body != nil && d.Name.Name != "init" &&
				!p.externalInitDecls[d] && d.Body.Lbrace < call.Pos() && call.End() <= d.Body.Rbrace &&
				f.Type().(*types.Signature).TypeParams().Len() == 0 &&
				f.Type().(*types.Signature).RecvTypeParams().Len() == 0
		}
	}
	return false
}

func startupScalarStringCalls(p *Package, file *ast.File, im *ast.ImportSpec) map[*ast.CallExpr]startupStringTrim {
	if p == nil || p.Info == nil || p.Type == nil || file == nil || im == nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	bind := checkedInitImport(p, im)
	if bind == nil || bind.Pkg() != p.Type || bind.Imported() == nil || bind.Imported().Path() != "strings" {
		return nil
	}
	found := false
	for _, spec := range file.Imports {
		found = found || spec == im
	}
	if !found {
		return nil
	}
	out := map[*ast.CallExpr]startupStringTrim{}
	parents := parentNodes(file)
	discharged := 0
	for n := range ast.Preorder(file) {
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != bind {
			continue
		}
		sel, _ := parents[id].(*ast.SelectorExpr)
		if sel == nil || sel.X != id || p.Info.Selections[sel] != nil {
			return nil
		}
		call, _ := parents[sel].(*ast.CallExpr)
		fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
		if call == nil || call.Fun != sel || fn == nil || fn.Pkg() != bind.Imported() ||
			!startupScalarStringCall(p, call, fn) || !startupScalarStringOrdinaryBody(p, call, parents) {
			return nil
		}
		if fn.Name() == "TrimPrefix" {
			out[call] = startupStringTrim{p, fn}
		}
		discharged++
	}
	if discharged == 0 {
		return nil
	}
	for _, obj := range p.Info.Uses {
		if obj == bind {
			discharged--
		}
	}
	if discharged != 0 {
		return nil
	}
	return out
}

func (e Emitter) emitClosedStartupTrimPrefix(n *ast.CallExpr) string {
	init := e.c.closedPackageInit
	if init == nil || init.scalarInitTasks == nil || !e.production() || e.genericName != "" {
		return ""
	}
	site, ok := init.scalarInitTasks.stringTrims[n]
	if !ok || site.pkg != e.p {
		return ""
	}
	if call := e.c.standardImportedFunc(e.p, n); call != site.fn || !startupScalarStringCall(e.p, n, site.fn) {
		e.reject(n, "closed startup TrimPrefix lost its checked stock string binding")
	}
	// Evaluate the original Go string once. An empty or absent prefix
	// returns that view; a present prefix advances by bytes, not runes.
	str := types.Typ[types.String]
	return "{ let _g_trim_host = " + e.eval(n.Args[0], str) + "; let _g_trim_prefix = " + e.eval(n.Args[1], str) +
		"; let _g_trim_len = _g_trim_prefix.bytes().len(); if _g_trim_len != 0 && _g_trim_host.bytes().starts_with(_g_trim_prefix.bytes()) { " +
		"_g_trim_host.view(Some(_g_trim_len), None) } else { _g_trim_host } }"
}

var startupScalarStringsSources = map[string]struct {
	size int64
	sha  string
}{
	"strings/builder.go": {3577, "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b"},
	"strings/clone.go": {809, "5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b"},
	"strings/compare.go": {630, "af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85"},
	"strings/iter.go": {3456, "067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a"},
	"strings/reader.go": {3940, "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
	"strings/replace.go": {14875, "fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba"},
	"strings/search.go": {4227, "4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1"},
	"strings/strings.go": {33374, "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
	"internal/stringslite/strings.go": {3001, "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
}

// This is the complete pinned production file inventory of both direct
// providers. Their only strings package initializer is an inert internal
// literal table, not used by this three-operation byte-string subset.
func pinnedStartupScalarStringSources(root string) bool {
	count := 0
	for _, rel := range []string{"strings", "internal/stringslite"} {
		dir := filepath.Join(root, "src", filepath.FromSlash(rel))
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			return false
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, "_test.go") && entry.Type().IsRegular() {
				continue
			}
			pin, ok := startupScalarStringsSources[rel+"/"+name]
			meta, err := entry.Info()
			if !ok || !entry.Type().IsRegular() || err != nil || !meta.Mode().IsRegular() || meta.Size() != pin.size {
				return false
			}
			fd, err := os.Open(filepath.Join(dir, name))
			if err != nil {
				return false
			}
			opened, err := fd.Stat()
			if err != nil || !os.SameFile(meta, opened) || !opened.Mode().IsRegular() || opened.Size() != pin.size {
				fd.Close()
				return false
			}
			raw, readErr := io.ReadAll(io.LimitReader(fd, pin.size+1))
			closeErr := fd.Close()
			hash := sha256.Sum256(raw)
			if readErr != nil || closeErr != nil || int64(len(raw)) != pin.size || hex.EncodeToString(hash[:]) != pin.sha {
				return false
			}
			count++
		}
	}
	return count == len(startupScalarStringsSources)
}
