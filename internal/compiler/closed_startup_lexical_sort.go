package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// This is a prospective binding proof for the existing lexical pointer sorter.
// It does not install a sorter, certify another use of sort, or select startup.
func (c *Compiler) checkedStartupLexicalSortImport(p *Package, file *ast.File, im *ast.ImportSpec) bool {
	if c == nil || c.heapProfileName != heapMode || c.heapClasses == "" ||
		c.rustLayout != nil || !filepath.IsAbs(c.heapGoRoot) {
		return false
	}
	return c.closedLexicalSortBinding(p, file, im) && pinnedStartupLexicalSort(c.heapGoRoot)
}

func (c *Compiler) closedLexicalSortBinding(p *Package, file *ast.File, im *ast.ImportSpec) bool {
	if c == nil || p == nil || p.Type == nil || p.Info == nil || p.ForTest != "" ||
		c.testOnly[p.ImportPath] || c.pkgs["sort"] != nil || c.pkgs[p.ImportPath] != p ||
		file == nil || im == nil || !slices.Contains(p.Files, file) ||
		!slices.Contains(file.Imports, im) ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return false
	}
	binding := checkedInitImport(p, im)
	if binding == nil || binding.Imported().Path() != "sort" {
		return false
	}
	sliceFn, _ := binding.Imported().Scope().Lookup("Slice").(*types.Func)
	if sliceFn == nil || sliceFn.Pkg() != binding.Imported() {
		return false
	}
	var matched map[*ast.Ident]bool
	for _, raw := range file.Decls {
		f, _ := raw.(*ast.FuncDecl)
		if f == nil || f.Body == nil || planLexicalOwnedRecords(p, f) != nil {
			continue // Match the actual emitter's plan precedence.
		}
		q := planClosedLexicalPointerSort(c, p, f)
		if q == nil || q.ptrType == nil || q.sortCall == nil || q.sortSite == nil ||
			c.indexedSortSlices[q.sortCall] != nil {
			continue
		}
		sel, _ := ast.Unparen(q.sortCall.Fun).(*ast.SelectorExpr)
		if sel == nil || p.Info.Uses[sel.Sel] != sliceFn {
			continue
		}
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		if base == nil || p.Info.Uses[base] != binding {
			continue
		}
		if matched == nil {
			matched = map[*ast.Ident]bool{}
		}
		matched[base] = true
	}
	for id, obj := range p.Info.Uses {
		if obj == binding && !matched[id] {
			return false
		}
	}
	return len(matched) != 0
}

// The selected provider files contain no sort startup code. The ignored
// generator is pinned as well so it cannot silently enter the stock file set.
// Keep the existing emitted sort-profile check on its algorithm sources.
var startupLexicalSortSources = map[string]string{
	"src/internal/reflectlite/asm.s":       "f92c821a60f978ed528d1bfe5846212b5047eba1628f7735abcd95e9f444e9e5",
	"src/internal/reflectlite/swapper.go":  "9e94a5d672db8bf6e0b3a4dba575e0345e069a0d2fefafc7c98ac9a93e126f64",
	"src/internal/reflectlite/type.go":     "5ce048cf76070f0c0734694bc5c15e96886bd44f726c32f5f72ca33a1c5f94dd",
	"src/internal/reflectlite/value.go":    "37526f8c1c775bf455060cd93c6cfcc2518ba0de38f63d78cdd1def75b597212",
	"src/sort/gen_sort_variants.go":        "0c2986c0c298521ccace8efceb71d6d3703f58b1b2aaefea1c335b87054dc207",
	"src/sort/search.go":                   "78418580ae0329bd5e5b33e91223f62c42010a3d16c17f37ff953ac094611686",
	"src/sort/slice.go":                    "842b1095d5a97a239e0d88726de1e7a7bbcf5bb7417e2d6a4dd7706dd6645ae9",
	"src/sort/sort.go":                     "100e49103d23dd6b8335a50b17ae6e9db2b056cb1217d964dcf58852c3c6f8a1",
	"src/sort/zsortfunc.go":                "35cdbcbc3a63372e12eebc815c249adfd420e9d783a99b0405998a7ccb00ac1a",
	"src/sort/zsortinterface.go":           "8978a49cc4174b0c35a84a2ddf73175d41254eb340ebeda29f21d3e546088a3b",
}

func pinnedStartupLexicalSort(root string) bool {
	matched := 0
	for _, dir := range []string{"src/sort", "src/internal/reflectlite"} {
		path := filepath.Join(root, filepath.FromSlash(dir))
		st, err := os.Lstat(path)
		if err != nil || !st.IsDir() {
			return false
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return false
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			sha := startupLexicalSortSources[dir+"/"+name]
			if sha == "" || !entry.Type().IsRegular() {
				return false
			}
			raw, err := os.ReadFile(filepath.Join(path, name))
			if err != nil {
				return false
			}
			digest := sha256.Sum256(raw)
			if hex.EncodeToString(digest[:]) != sha {
				return false
			}
			matched++
		}
	}
	return matched == len(startupLexicalSortSources)
}
