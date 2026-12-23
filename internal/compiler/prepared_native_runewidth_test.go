package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

type runewidthTestImporter struct{ pkg *types.Package }

func (i runewidthTestImporter) Import(path string) (*types.Package, error) {
	if path != i.pkg.Path() {
		panic("unexpected typed Runewidth test import")
	}
	return i.pkg, nil
}

func TestPrepareNativeRunewidthOwnsOnlyDirectTypedBinding(t *testing.T) {
	// Hermetic typed fixture, not an original GoJQ compile. The verified
	// native and Rust provider comparison is the separate merged proof.
	const source = `package sample
import cells "github.com/mattn/go-runewidth"
func width(s string, offset int) int { return cells.StringWidth(s[:offset]) }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "ordinary.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	ext := types.NewPackage(nativeRunewidthPath, "runewidth")
	param := types.NewVar(token.NoPos, ext, "s", types.Typ[types.String])
	result := types.NewVar(token.NoPos, ext, "", types.Typ[types.Int])
	sig := types.NewSignatureType(nil, nil, nil, types.NewTuple(param), types.NewTuple(result), false)
	ext.Scope().Insert(types.NewFunc(token.NoPos, ext, "StringWidth", sig))
	ext.MarkComplete()
	info := &types.Info{
		Defs:      map[*ast.Ident]types.Object{},
		Uses:      map[*ast.Ident]types.Object{},
		Types:     map[ast.Expr]types.TypeAndValue{},
		Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	config := types.Config{Importer: runewidthTestImporter{ext}}
	pkg, err := config.Check("example.test/width", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{pkgs: map[string]*Package{pkg.Path(): p}, stockProcessOS: true, files: map[string][]byte{}}
	pin, err := nativeRunewidthPins()
	if err != nil {
		t.Fatal(err)
	}
	const earlier = "example.test/earlier"
	graph := map[string][]string{
		earlier:            {},
		pkg.Path():         {earlier, nativeRunewidthPath},
		nativeRunewidthPath: {nativeUnisegPath},
		nativeUnisegPath:    {},
	}
	graphBytes, err := json.Marshal(graph)
	if err != nil {
		t.Fatal(err)
	}
	pin.Graph.Root, pin.Graph.Packages, pin.Graph.Ordinal = pkg.Path(), 4, 3
	pin.Graph.SHA256 = runewidthDigest(graphBytes)
	seal := &nativeRunewidthSourceSeal{profile: pin, origin: ext}
	plan := c.prepareNativeRunewidth(seal)
	if plan == nil || len(plan.calls) != 1 || !plan.owns(c, p, f, f.Imports[0]) ||
		plan.owns(c, p, &ast.File{}, f.Imports[0]) {
		t.Fatalf("missing exact file/scope bind: %+v", plan)
	}
	if _, err := plan.prepareEmission(nil); err == nil {
		t.Fatal("generated an unplaced Runewidth provider")
	}
	phase, err := plan.planEagerPhase(pkg.Path(), graph, []string{earlier, pkg.Path()})
	if err != nil || phase == nil || phase.after != earlier || phase.before != pkg.Path() || phase.insertAt != 1 {
		t.Fatalf("missing exact sorted original phase: %v", err)
	}
	if _, err := plan.planEagerPhase(pkg.Path(), graph, []string{pkg.Path(), earlier}); err == nil {
		t.Fatal("Runewidth initialization accepted a changed retained Go order")
	}
	pending, err := plan.prepareEmission(phase)
	if err != nil || pending == nil || pending.initStatement != "crate::go_native_runewidth::initialize_default();" {
		t.Fatalf("missing separate eager activation outcome: %v", err)
	}
	if len(c.files) != 0 || !bytes.Equal(pending.rustFiles["src/go_runewidth_core.rs"], nativeRunewidthCore) ||
		!bytes.Equal(pending.rustFiles["src/go_runewidth_data.rs"], nativeRunewidthData) ||
		!strings.Contains(string(pending.rustFiles["src/go_native_runewidth.rs"]), "input.bytes()") ||
		!strings.Contains(string(pending.rustFiles["src/go_native_runewidth.rs"]), "STARTUP.get()") {
		t.Fatal("preparation changed compiler files or emitted a different provider")
	}
	if len(pending.rustFiles["licenses/native-runewidth/go-runewidth-MIT"]) == 0 ||
		len(pending.rustFiles["licenses/native-runewidth/uniseg-MIT"]) == 0 ||
		len(pending.rustFiles["licenses/native-runewidth/Unicode-13-notice"]) == 0 ||
		len(pending.rustFiles["licenses/native-runewidth/Unicode-15-notice"]) == 0 {
		t.Fatal("missing exact native Runewidth output notices")
	}
	// Metadata-only controls: same spelling cannot replace a compiler-bound
	// package pointer and an unclaimed first-class use cannot share its import.
	binding := checkedInitImport(p, f.Imports[0])
	extra := ast.NewIdent("cells")
	info.Uses[extra] = binding
	if c.prepareNativeRunewidth(seal) != nil {
		t.Fatal("an unclaimed use shared the direct-call binding")
	}
	delete(info.Uses, extra)
	other := types.NewPackage(nativeRunewidthPath, "runewidth")
	if c.prepareNativeRunewidth(&nativeRunewidthSourceSeal{profile: pin, origin: other}) != nil {
		t.Fatal("a package with equal spelling but a different object shared the binding")
	}
}

func TestNativeRunewidthRoleMatchesOnlyExactMetadataAndFiles(t *testing.T) {
	const meta = `{"ImportPath":"example.test/width","Dir":"/controlled-width","Name":"width",
"GoFiles":["width.go"],"Imports":["os"],"DepOnly":true,"Module":{"Dir":"/controlled-width","GoVersion":"1.18"}}`
	var row GoPackage
	if err := json.Unmarshal([]byte(meta), &row); err != nil {
		t.Fatal(err)
	}
	body := []byte("package width\n")
	pin := runewidthRolePin{Path: row.ImportPath, Name: row.Name, Version: "v1.0.0", Lang: "1.18",
		ModuleSum: "exact-module", GoModSum: "exact-mod", Imports: []string{"os"},
		Files: []runewidthFilePin{{Path: "width.go", Role: "production", Bytes: len(body), SHA256: runewidthDigest(body)}},
	}
	in := runewidthNativeRoleEvidence{row: row, path: pin.Path, version: pin.Version,
		moduleSum: pin.ModuleSum, goModSum: pin.GoModSum, snapshot: map[string][]byte{"width.go": body}}
	if err := validateRunewidthRole(pin, in); err != nil {
		t.Fatal(err)
	}
	in.snapshot["width.go"] = bytes.Repeat([]byte(" "), len(body))
	if validateRunewidthRole(pin, in) == nil {
		t.Fatal("different same-size source passed the role pin")
	}
	in.snapshot["width.go"] = body
	in.row.Imports = []string{"fmt", "os"}
	if validateRunewidthRole(pin, in) == nil {
		t.Fatal("an unrecognized initialization dependency passed the role pin")
	}
	in.row.Imports = row.Imports
	in.row.SFiles = []string{"ordinary.s"}
	if validateRunewidthRole(pin, in) == nil {
		t.Fatal("unexpected assembly passed the role pin")
	}
}
