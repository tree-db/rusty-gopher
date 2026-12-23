package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"testing"
)

// This is a positive source-custody and typed whole-package test, not an
// external replay. The Go module Hash1 values were computed independently.
func TestWholeExternalModuleMaterializesAllProductionFiles(t *testing.T) {
	const module, v, lang = "example.invalid/whole", "v1.2.3", "1.20"
	const prefix = module + "@" + v + "/"
	pin := wholeExternalModulePin{
		Schema: wholeExternalModuleSchema, Module: module, Version: v, GoVersion: lang,
		ModuleSum: "h1:WDI+vwYnbhYlX8DmDd27mnTj8gso7qWYeQ2W0b+q9PU=",
		GoModSum: "h1:Ft7p1VpCb0z2Cx1V8YmG0J2N3+/9Q1ahHsYOI/RPhvA=",
		Files: []wholeExternalFilePin{
			{Path: "LICENSE", SHA256: "4b05210d4e900cf98bac10298cfdddf904f2e30585741f99454d0521c55dea7b", Role: "inert"},
			{Path: "Makefile", SHA256: "fab69427cce00f05aa7584e5846c051d98d7933d5ba1df54e21657132f5b2d0d", Role: "inert"},
			{Path: "README.md", SHA256: "650bd82f738196b20de8b3cac82087970d9d3d9ac4da04b3688d7da73b45c2c1", Role: "inert"},
			{Path: "format.go", SHA256: "a2f2f22265e20c1d107513d236081381c3fb179024160dbbcacbc1a41bfd1381", Role: "production"},
			{Path: "go.mod", SHA256: "a5d89b07612ef802ab29ac75e8eae4cd91179ded670bc53f943ab6031816f93d", Role: "inert"},
			{Path: "label_test.go", SHA256: "dea01d9f7a289752db1a17378d9944f5ab477b1fbf7e35ff085ff23888e03f1f", Role: "inactive-test"},
			{Path: "stamp.go", SHA256: "b3c4b732e55a9c96b8207632dfadfe5205ee9162969e3263a1e70d29182843f4", Role: "production"},
		},
	}
	archive := map[string][]byte{
		prefix + "format.go": []byte("package whole\nvar modes = []string{\"light\", \"dark\"}\n"),
		prefix + "stamp.go": []byte("package whole\ntype Stamp int\nfunc (s Stamp) Label() string { return modes[int(s)] }\n"),
		prefix + "label_test.go": []byte("package whole_test\n"),
		prefix + "README.md": []byte("Fixture documentation.\n"),
		prefix + "LICENSE": []byte("Fixture notice.\n"),
		prefix + "Makefile": []byte("# An inert, unexecuted module asset.\n"),
		prefix + "go.mod": []byte("module example.invalid/whole\n\ngo 1.20\n"),
	}
	mod := bytes.Clone(archive[prefix+"go.mod"])
	appSum := []byte(module + " " + v + " " + pin.ModuleSum + "\n" +
		module + " " + v + "/go.mod " + pin.GoModSum + "\n")
	snapshot, err := verifyWholeExternalModule(pin, archive, mod, appSum)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range pin.Files {
		names = append(names, file.Path)
	}
	if err := snapshot.verifyExtracted(names, func(p string) ([]byte, error) { return archive[prefix+p], nil }); err != nil {
		t.Fatal(err)
	}
	original := bytes.Clone(archive[prefix+"format.go"])
	archive[prefix+"format.go"][0] = 'X' // The sealed snapshot owns its bytes.
	cache := filepath.Join(t.TempDir(), "modcache")
	dir := filepath.Join(cache, filepath.FromSlash(module+"@"+v))
	obj := map[string]any{
		"ImportPath": module, "Name": "whole", "Dir": dir, "DepOnly": true,
		"Module": map[string]any{"Dir": dir, "GoVersion": lang},
		"GoFiles": []string{"stamp.go", "format.go"}, "XTestGoFiles": []string{"label_test.go"},
	}
	data, err := json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	var row GoPackage
	if err := json.Unmarshal(data, &row); err != nil {
		t.Fatal(err)
	}
	id := wholeExternalModuleIdentity{
		Path: module, Version: v, GoVersion: lang, Dir: dir,
		Sum: pin.ModuleSum, GoModSum: pin.GoModSum,
	}
	fset := token.NewFileSet()
	root := filepath.Join(t.TempDir(), "app")
	m, err := snapshot.materialize(fset, root, cache, row, id, func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if m.lang != "go1.20" || len(m.raw) != 2 || len(m.pkg.Files) != 2 ||
		!slices.Equal(m.pkg.GoFiles, []string{"stamp.go", "format.go"}) || len(m.pkg.XTestGoFiles) != 0 ||
		!bytes.Equal(m.raw[filepath.Join(root, filepath.FromSlash("@modules/"+prefix+"format.go"))], original) {
		t.Fatal("lost package language, original file bytes, dependency test role, or native Go file order")
	}
	for i, file := range m.pkg.Files {
		want := filepath.Join(root, filepath.FromSlash("@modules/"+prefix+m.pkg.GoFiles[i]))
		if fset.File(file.Pos()).Name() != want {
			t.Fatalf("file %d lost its original versioned source identity", i)
		}
	}
	m.pkg.Info = &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := &types.Config{GoVersion: m.lang, Sizes: types.SizesFor("gc", "amd64")}
	m.pkg.Type, err = conf.Check(module, fset, m.pkg.Files, m.pkg.Info)
	if err != nil {
		t.Fatal(err)
	}
	stamp := m.pkg.Type.Scope().Lookup("Stamp")
	if stamp == nil || types.NewMethodSet(stamp.Type()).Lookup(nil, "Label") == nil {
		t.Fatal("entire source method declaration was not retained")
	}
	plan, err := m.readOnlyInitialization()
	if err != nil || plan == nil || len(plan.decls) != 1 || len(plan.reads) != 1 {
		t.Fatalf("usable authenticated table initialization did not reach existing typed proof: %v", err)
	}
}
