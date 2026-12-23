package compiler

import (
	"fmt"
	"go/token"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func mixedStockArchiveFixture() (root string, ordinary, tested map[string]GoPackage) {
	root = "/goroot/src"
	makeRow := func(name string, deps ...string) GoPackage {
		return GoPackage{
			ImportPath: name, Name: name, Dir: filepath.Join(root, name),
			GoFiles: []string{"lib.go"}, Imports: deps, Export: "/cache/ordinary-" + name,
			Standard: true, Goroot: true, DepOnly: name != "io",
		}
	}
	ordinary = map[string]GoPackage{
		"io": makeRow("io", "plain"), "plain": makeRow("plain"),
		"left": makeRow("left", "io"), "right": makeRow("right", "left", "io"),
		"joined": makeRow("joined", "left", "right"), "runner": makeRow("runner", "io"),
	}
	p := ordinary["io"]
	p.TestGoFiles, p.XTestGoFiles = []string{"export_test.go"}, []string{"lib_test.go"}
	p.TestImports, p.XTestImports = []string{"plain"}, []string{"io", "joined", "plain"}
	ordinary["io"] = p
	a := p
	a.GoFiles = append(slices.Clone(p.GoFiles), p.TestGoFiles...)
	a.Imports = append(slices.Clone(p.TestImports), p.Imports...)
	a.ImportPath, a.Export, a.ForTest = "io [io.test]", "/cache/augmented-io", "io"
	tested = map[string]GoPackage{"io": p, a.ImportPath: a, "plain": ordinary["plain"]}
	for _, name := range []string{"left", "right", "joined", "runner"} {
		row := ordinary[name]
		row.ImportPath, row.Export, row.ForTest = name+" [io.test]", "/cache/tested-"+name, "io"
		row.Imports = slices.Clone(row.Imports)
		row.ImportMap = map[string]string{}
		for i, dep := range row.Imports {
			row.Imports[i] = dep + " [io.test]"
			row.ImportMap[dep] = row.Imports[i]
		}
		tested[row.ImportPath] = row
	}
	tested["io_test [io.test]"] = GoPackage{
		ImportPath: "io_test [io.test]", Name: "io_test", Dir: p.Dir, ForTest: "io",
		GoFiles: slices.Clone(p.XTestGoFiles), Export: "/cache/real-external", Goroot: true,
		Imports:   []string{"io [io.test]", "joined [io.test]", "plain"},
		ImportMap: map[string]string{"io": "io [io.test]", "joined": "joined [io.test]"},
	}
	tested["io.test"] = GoPackage{
		ImportPath: "io.test", Name: "main", Dir: p.Dir, GoFiles: []string{"/cache/generated-test-main"},
		Imports: []string{"io [io.test]", "io_test [io.test]", "runner [io.test]"},
	}
	return root, ordinary, tested
}

func TestPlanMixedStockArchives(t *testing.T) {
	root, ordinary, tested := mixedStockArchiveFixture()
	s, err := planMixedStockArchives(root, "io", ordinary, tested)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for name, row := range s.archives {
		got[name] = row.ImportPath
	}
	want := map[string]string{
		"io": "io [io.test]", "plain": "plain", "left": "left [io.test]",
		"right": "right [io.test]", "joined": "joined [io.test]",
	}
	if !maps.Equal(got, want) || s.external.ImportPath != "io_test [io.test]" ||
		s.owner.Export != "/cache/augmented-io" {
		t.Fatalf("wrong private importer scope: %#v", got)
	}
	opened := false
	imports := s.importer(token.NewFileSet(), func(GoPackage) (io.ReadCloser, error) {
		opened = true
		return nil, fmt.Errorf("lookup must not fall outside the approved scope")
	})
	if _, err := imports.Import("runner"); err == nil || opened {
		t.Fatalf("the generated launcher's dependency escaped the private import map")
	}
}

func TestMixedStockArchiveMetadataBoundaries(t *testing.T) {
	cases := []struct {
		name        string
		change      func(ordinary, tested map[string]GoPackage)
		diagnostic string
	}{
		{"lost-ordinary-copy", func(_, tested map[string]GoPackage) { delete(tested, "io") }, "ordinary test owner"},
		{"wrong-for-test", func(_, tested map[string]GoPackage) {
			row := tested["left [io.test]"]
			row.ForTest = "elsewhere"
			tested[row.ImportPath] = row
		}, "missing exact stock export row"},
		{"ordinary-shadow", func(ordinary, tested map[string]GoPackage) {
			delete(tested, "left [io.test]")
			tested["left"] = ordinary["left"]
		}, "missing exact stock export row"},
		{"substituted-owner-archive", func(_, tested map[string]GoPackage) {
			row := tested["io [io.test]"]
			row.Export = tested["io"].Export
			tested[row.ImportPath] = row
		}, "unexpected augmented owner inputs"},
		{"changed-variant-files", func(_, tested map[string]GoPackage) {
			row := tested["right [io.test]"]
			row.GoFiles = []string{"other.go"}
			tested[row.ImportPath] = row
		}, "active stock export inputs differ"},
		{"lost-multiset-member", func(_, tested map[string]GoPackage) {
			row := tested["io [io.test]"]
			row.Imports = []string{"plain"}
			tested[row.ImportPath] = row
		}, "stock test import edges differ"},
		{"aliased-canonical-binding", func(_, tested map[string]GoPackage) {
			row := tested["io_test [io.test]"]
			row.ImportMap["joined"] = "joined"
			tested[row.ImportPath] = row
		}, "stock test import edges differ"},
		{"unmodeled-normal-remap", func(ordinary, _ map[string]GoPackage) {
			row := ordinary["right"]
			row.ImportMap = map[string]string{"other": "left"}
			ordinary[row.ImportPath] = row
		}, "unsupported ordinary stock metadata"},
		{"launcher-role", func(_, tested map[string]GoPackage) {
			row := tested["io.test"]
			row.ForTest = "io"
			tested[row.ImportPath] = row
		}, "generated stock test launcher"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root, ordinary, tested := mixedStockArchiveFixture()
			c.change(ordinary, tested)
			if _, err := planMixedStockArchives(root, "io", ordinary, tested); err == nil ||
				!strings.Contains(err.Error(), c.diagnostic) {
				t.Fatalf("expected exact metadata refusal containing %q, got %v", c.diagnostic, err)
			}
		})
	}
}
