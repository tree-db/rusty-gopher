package compiler

import (
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// This gate is only for a linked opaque stock archive: a physical,
// pinned GOROOT source import must resolve to precisely its conventional
// stdlib vendor path. No alias becomes visible to source emission.
type stockOpaqueVendorAlias struct {
	packagePath, sourcePath, sourceFile string
	vendorFiles                         []string
}

func authenticateOpaqueStockVendorImports(root, owner string, pinned map[string][]byte,
	ordinary, tested map[string]GoPackage, allowed []stockOpaqueVendorAlias,
) (map[string]GoPackage, map[string]GoPackage, map[string]string, error) {
	if len(allowed) == 0 {
		return ordinary, tested, nil, nil
	}
	o, t := maps.Clone(ordinary), maps.Clone(tested)
	verified := map[string]string{}
	for _, alias := range allowed {
		canonical := "vendor/" + alias.sourcePath
		physical := alias.packagePath + "/" + alias.sourceFile
		key := alias.packagePath + ":" + alias.sourcePath
		if !mixedStockCanonicalPath(alias.packagePath) || !mixedStockCanonicalPath(alias.sourcePath) ||
			!strings.Contains(strings.Split(alias.sourcePath, "/")[0], ".") ||
			filepath.Base(alias.sourceFile) != alias.sourceFile || len(alias.vendorFiles) == 0 ||
			len(pinned[physical]) == 0 || verified[key] != "" {
			return nil, nil, nil, fmt.Errorf("unbound or duplicate physical GOROOT vendor import")
		}
		seen := map[string]bool{}
		for _, name := range alias.vendorFiles {
			if filepath.Base(name) != name || !strings.HasSuffix(name, ".go") || seen[name] || len(pinned[canonical+"/"+name]) == 0 {
				return nil, nil, nil, fmt.Errorf("unbound or duplicate GOROOT vendor provider source")
			}
			seen[name] = true
		}
		f, err := parser.ParseFile(token.NewFileSet(), physical, pinned[physical], parser.ImportsOnly|parser.SkipObjectResolution)
		count := 0
		if err == nil {
			for _, im := range f.Imports {
				if s, e := strconv.Unquote(im.Path.Value); e == nil && s == alias.sourcePath {
					count++
				}
			}
		}
		if count != 1 {
			return nil, nil, nil, fmt.Errorf("no exact physical GOROOT vendor import: %s", key)
		}
		want := ordinary[canonical]
		got := tested[canonical]
		physicalVendor := func(row GoPackage) bool {
			return row.ImportPath == canonical && row.ForTest == "" && row.Standard && row.Goroot &&
				row.Module == nil && row.Dir == filepath.Join(root, filepath.FromSlash(canonical)) &&
				slices.Equal(row.GoFiles, alias.vendorFiles) && len(row.CgoFiles)+len(row.SFiles)+
					len(row.CFiles)+len(row.CXXFiles)+len(row.HFiles)+len(row.MFiles)+len(row.FFiles)+
					len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns) == 0
		}
		if !physicalVendor(want) || !physicalVendor(got) || !sameRebuiltFmtInputFiles(want, got) {
			return nil, nil, nil, fmt.Errorf("wrong pinned GOROOT vendor archive provider: %s", canonical)
		}
		normalize := func(rows map[string]GoPackage, id, variant string) bool {
			row := rows[id]
			if row.ImportPath != id || row.ForTest != variant || !row.Standard || !row.Goroot ||
				row.Module != nil || row.Dir != filepath.Join(root, filepath.FromSlash(alias.packagePath)) ||
				!slices.Contains(row.GoFiles, alias.sourceFile) || !slices.Contains(row.Imports, canonical) ||
				row.ImportMap[alias.sourcePath] != canonical {
				return false
			}
			// Imports already contains the canonical archive edge. Drop
			// exactly this separately authenticated raw spelling from a
			// copy of metadata; the ordinary mixed-archive checker
			// still owns the complete other source/remapping graph.
			row.ImportMap = maps.Clone(row.ImportMap)
			delete(row.ImportMap, alias.sourcePath)
			rows[id] = row
			return true
		}
		if !normalize(o, alias.packagePath, "") {
			return nil, nil, nil, fmt.Errorf("wrong GOROOT vendor remap in ordinary Go archive metadata: %s", key)
		}
		variant := alias.packagePath + " [" + owner + ".test]"
		variants := map[string]string{alias.packagePath: "", variant: owner}
		found := false
		for id, forTest := range variants {
			if t[id].ImportPath != "" {
				if !normalize(t, id, forTest) {
					return nil, nil, nil, fmt.Errorf("wrong GOROOT vendor remap in exact Go test archives: %s", key)
				}
				found = true
			}
		}
		if !found {
			return nil, nil, nil, fmt.Errorf("missing vendored stock test archive import owner: %s", key)
		}
		verified[key] = canonical
	}
	return o, t, verified, nil
}
