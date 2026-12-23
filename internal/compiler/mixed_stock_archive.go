package compiler

import (
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// mixedStockArchiveSet is a private import universe for an external stock
// test using native adapters. The tested owner is opaque in this universe,
// not the locally type-checked package used for full source translation.
// This is a metadata plan, not an adapter, source digest, or init proof.
// Callers must separately authenticate the pinned Go toolchain, original
// source inputs, cache artifacts, and the scope of their native adapters.
type mixedStockArchiveSet struct {
	owner    GoPackage
	external GoPackage
	archives map[string]GoPackage // canonical path -> exact export row
}

// planMixedStockArchives validates the original external test closure. The
// ordinary listing includes the owner and its original test imports as
// ordinary package roots. The second listing is Go's actual -deps -test
// -export view. Launcher-only variants are never placed in the importer.
// Ordinary source import maps are intentionally outside this first scope:
// raw vendor/remapped dependency paths need a separate certificate.
func planMixedStockArchives(root, ownerPath string, ordinary, listed map[string]GoPackage) (*mixedStockArchiveSet, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) != root || !mixedStockCanonicalPath(ownerPath) {
		return nil, fmt.Errorf("invalid stock source root or owner")
	}
	g := mixedStockArchivePlanner{
		root: root, ownerPath: ownerPath, suffix: " [" + ownerPath + ".test]",
		ordinary: ordinary, listed: listed,
		need: map[string]bool{}, walkingPlain: map[string]bool{}, walkingTest: map[string]bool{},
		checked: map[string]GoPackage{},
	}
	p, err := g.ordinaryRow(ownerPath)
	if err != nil {
		return nil, err
	}
	inTest, ok := listed[ownerPath]
	if !ok || !g.stockRow(inTest, ownerPath, ownerPath, "") || p.DepOnly || inTest.DepOnly ||
		!sameRebuiltFmtInputFiles(p, inTest) || !sameTestImportMultiset(p.Imports, inTest.Imports) ||
		len(inTest.ImportMap) != 0 || !slices.Equal(p.TestGoFiles, inTest.TestGoFiles) ||
		!slices.Equal(p.XTestGoFiles, inTest.XTestGoFiles) ||
		!sameTestImportMultiset(p.TestImports, inTest.TestImports) ||
		!sameTestImportMultiset(p.XTestImports, inTest.XTestImports) {
		return nil, fmt.Errorf("ordinary test owner metadata differs: %s", ownerPath)
	}
	if len(p.GoFiles) == 0 || len(p.TestGoFiles) == 0 || len(p.XTestGoFiles) == 0 ||
		!mixedStockSourcePartition(p.GoFiles, p.TestGoFiles, p.XTestGoFiles) {
		return nil, fmt.Errorf("expected original production, internal and external stock source files")
	}
	g.owner = p
	xID := ownerPath + "_test" + g.suffix
	x := listed[xID]
	if x.ImportPath != xID || x.ForTest != ownerPath || x.Name != p.Name+"_test" ||
		x.Dir != p.Dir || x.Module != nil || x.DepOnly || !x.Goroot || x.Standard || x.Export == "" ||
		!slices.Equal(x.GoFiles, p.XTestGoFiles) || len(x.TestGoFiles)+len(x.XTestGoFiles) != 0 ||
		len(x.CgoFiles)+len(x.SFiles)+len(x.EmbedFiles)+len(x.EmbedPatterns) != 0 {
		return nil, fmt.Errorf("unexpected original external stock test row: %s", xID)
	}
	launcherID := ownerPath + ".test"
	launcher := listed[launcherID]
	augmentedID := ownerPath + g.suffix
	if launcher.ImportPath != launcherID || launcher.Name != "main" || launcher.ForTest != "" ||
		launcher.Dir != p.Dir || launcher.Module != nil || launcher.DepOnly ||
		len(launcher.GoFiles) != 1 || launcher.GoFiles[0] == "" ||
		!slices.Contains(launcher.Imports, augmentedID) || !slices.Contains(launcher.Imports, xID) {
		return nil, fmt.Errorf("expected the generated stock test launcher")
	}
	if !slices.Contains(p.XTestImports, ownerPath) {
		return nil, fmt.Errorf("external stock test does not import its augmented owner")
	}
	if err := g.checkEdges(x, p.XTestImports); err != nil {
		return nil, err
	}
	return &mixedStockArchiveSet{owner: g.checked[ownerPath], external: x, archives: g.checked}, nil
}

type mixedStockArchivePlanner struct {
	root, ownerPath, suffix   string
	owner                     GoPackage
	ordinary, listed          map[string]GoPackage
	need                      map[string]bool
	walkingPlain, walkingTest map[string]bool
	checked                   map[string]GoPackage
}

func mixedStockCanonicalPath(name string) bool {
	return name != "" && name != "." && !strings.HasPrefix(name, "/") && !strings.HasPrefix(name, ".") && path.Clean(name) == name &&
		!strings.ContainsAny(name, " :\t\r\n\\[]") && !slices.Contains(strings.Split(name, "/"), "..")
}

func mixedStockSourcePartition(sets ...[]string) bool {
	seen := map[string]bool{}
	for i, set := range sets {
		for _, f := range set {
			if f == "" || filepath.Base(f) != f || strings.ContainsAny(f, "\\/") ||
				!strings.HasSuffix(f, ".go") || strings.HasSuffix(f, "_test.go") != (i != 0) || seen[f] {
				return false
			}
			seen[f] = true
		}
	}
	return true
}

func (g *mixedStockArchivePlanner) stockRow(row GoPackage, canonical, id, forTest string) bool {
	return row.ImportPath == id && row.ForTest == forTest && row.Name != "" &&
		row.Name != "main" && row.Standard && row.Goroot && row.Module == nil &&
		row.Dir == filepath.Join(g.root, filepath.FromSlash(canonical)) && len(row.CgoFiles) == 0
}

func (g *mixedStockArchivePlanner) ordinaryRow(name string) (GoPackage, error) {
	row := g.ordinary[name]
	if !mixedStockCanonicalPath(name) || !g.stockRow(row, name, name, "") || len(row.ImportMap) != 0 {
		return GoPackage{}, fmt.Errorf("unsupported ordinary stock metadata: %s", name)
	}
	return row, nil
}

func (g *mixedStockArchivePlanner) needsVariant(name string) (bool, error) {
	if v, ok := g.need[name]; ok {
		return v, nil
	}
	if g.walkingPlain[name] {
		return false, fmt.Errorf("cycle in ordinary stock metadata at %s", name)
	}
	row, err := g.ordinaryRow(name)
	if err != nil {
		return false, err
	}
	g.walkingPlain[name] = true
	defer delete(g.walkingPlain, name)
	need := name == g.ownerPath
	for _, dep := range row.Imports {
		v, err := g.needsVariant(dep)
		if err != nil {
			return false, err
		}
		need = need || v
	}
	g.need[name] = need
	return need, nil
}

func (g *mixedStockArchivePlanner) canonicalID(name string) (id, owner string, err error) {
	need, err := g.needsVariant(name)
	if err != nil {
		return "", "", err
	}
	if need {
		return name + g.suffix, g.ownerPath, nil
	}
	return name, "", nil
}

func (g *mixedStockArchivePlanner) checkEdges(row GoPackage, normalImports []string) error {
	want := make([]string, 0, len(normalImports))
	remaps := map[string]string{}
	for _, dep := range normalImports {
		id, _, err := g.canonicalID(dep)
		if err != nil {
			return err
		}
		want = append(want, id)
		if id != dep {
			remaps[dep] = id
		}
	}
	if !sameTestImportMultiset(row.Imports, want) || !maps.Equal(row.ImportMap, remaps) {
		return fmt.Errorf("stock test import edges differ: %s", row.ImportPath)
	}
	for _, dep := range normalImports {
		if err := g.checkArchive(dep); err != nil {
			return err
		}
	}
	return nil
}


func (g *mixedStockArchivePlanner) checkArchive(name string) error {
	if _, ok := g.checked[name]; ok {
		return nil
	}
	if g.walkingTest[name] {
		return fmt.Errorf("cycle in augmented stock metadata at %s", name)
	}
	id, forTest, err := g.canonicalID(name)
	if err != nil {
		return err
	}
	plain := g.ordinary[name]
	actual := g.listed[id]
	if !g.stockRow(actual, name, id, forTest) || actual.Name != plain.Name ||
		name != "unsafe" && actual.Export == "" {
		return fmt.Errorf("missing exact stock export row: %s", id)
	}
	want := plain
	if name == g.ownerPath {
		want.GoFiles = append(slices.Clone(plain.GoFiles), g.owner.TestGoFiles...)
		want.Imports = append(slices.Clone(g.owner.TestImports), plain.Imports...)
		if actual.DepOnly || actual.Export == g.listed[g.ownerPath].Export ||
			!slices.Equal(actual.TestGoFiles, g.owner.TestGoFiles) ||
			!slices.Equal(actual.XTestGoFiles, g.owner.XTestGoFiles) ||
			!sameTestImportMultiset(actual.TestImports, g.owner.TestImports) ||
			!sameTestImportMultiset(actual.XTestImports, g.owner.XTestImports) {
			return fmt.Errorf("unexpected augmented owner inputs: %s", id)
		}
	}
	if !sameRebuiltFmtInputFiles(actual, want) {
		return fmt.Errorf("active stock export inputs differ: %s", id)
	}
	g.walkingTest[name] = true
	defer delete(g.walkingTest, name)
	if err := g.checkEdges(actual, want.Imports); err != nil {
		return err
	}
	g.checked[name] = actual
	return nil
}

// Use one importer for the full canonical universe. Its private type cache
// must not be shared with the ordinary/source-translated package universe.
// The caller opens only the already authenticated export described by row.
func (s *mixedStockArchiveSet) importer(fset *token.FileSet, open func(row GoPackage) (io.ReadCloser, error)) types.Importer {
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		row, ok := s.archives[path]
		if !ok || path == "unsafe" || row.Export == "" {
			return nil, fmt.Errorf("no certified stock test export for %s", path)
		}
		return open(row)
	})
}
