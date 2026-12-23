//go:build rg_original_marker_mapset

package compiler

import (
	"crypto/sha1"
	"fmt"
	"go/ast"
	"go/doc"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type pinnedMarkerMapsetImports struct {
	pins  map[string]*types.Package
	stock types.Importer
}

func (m pinnedMarkerMapsetImports) Import(path string) (*types.Package, error) {
	if p := m.pins[path]; p != nil {
		return p, nil
	}
	if m.stock != nil && (path == "fmt" || path == "math/rand" || path == "testing") {
		return m.stock.Import(path)
	}
	return nil, fmt.Errorf("unplanned dependency in exact marker-map probe: %s", path)
}

func TestPinnedZyedidiaMapsetSharesTheOriginalExpMapBacking(t *testing.T) {
	exact := func(env string, bytes int, hash string) string {
		t.Helper()
		path := os.Getenv(env)
		if path == "" {
			t.Fatalf("%s must point to its exact upstream source, not a replacement package", env)
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		h := sha1.New()
		fmt.Fprintf(h, "blob %d%c", len(src), 0)
		h.Write(src)
		if len(src) != bytes || fmt.Sprintf("%x", h.Sum(nil)) != hash {
			t.Fatalf("%s: Git content or size differs from immutable receipt", env)
		}
		return string(src)
	}
	goSet := exact("GO2RUST_PINNED_ZYEDIDIA_MAPSET_GO", 1169, "3005b69ebf6c8ff3dd831cf21c7a9f44bfa05d9c")
	goSetTests := exact("GO2RUST_PINNED_ZYEDIDIA_MAPSET_TEST", 1751, "d1bfdf362d9782c72a3dfb4dfdc98082cbd315de")
	goExpMaps := exact("GO2RUST_PINNED_EXP_MAPS_GO", 2279, "fc27cd11d245649b663dddddb3ebc8dfc8ee45d6")
	const mapsPath = "golang.org/x/exp/maps"
	const setPath = "github.com/zyedidia/generic/mapset"
	parse := func(path, file, src string, imports types.Importer) *Package {
		t.Helper()
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, file, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
			Instances: map[*ast.Ident]types.Instance{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
		cfg := types.Config{Importer: imports, GoVersion: "go1.18"}
		p, err := cfg.Check(path, fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{Name: p.Name(), ImportPath: p.Path()}, Type: p, Info: info, Files: []*ast.File{f}}
	}
	method := func(p *Package, name string) *ast.FuncDecl {
		for _, raw := range p.Files[0].Decls {
			if f, ok := raw.(*ast.FuncDecl); ok && f.Name.Name == name {
				return f
			}
		}
		return nil
	}
	importMap := parse(mapsPath, "maps.go", goExpMaps, nil)
	set := parse(setPath, "set.go", goSet, pinnedMarkerMapsetImports{pins: map[string]*types.Package{mapsPath: importMap.Type}})
	xt := parse(setPath+"_test", "set_test.go", goSetTests,
		pinnedMarkerMapsetImports{pins: map[string]*types.Package{setPath: set.Type}, stock: importer.Default()})
	tests := map[string]bool{}
	for _, item := range xt.Files[0].Decls {
		if d, ok := item.(*ast.FuncDecl); ok && d.Recv == nil && strings.HasPrefix(d.Name.Name, "Test") {
			tests[d.Name.Name] = true
		}
	}
	ex := doc.Examples(xt.Files[0])
	if len(tests) != 2 || !tests["TestCrossCheck"] || !tests["TestOf"] || len(ex) != 1 ||
		ex[0].Name != "" || ex[0].Unordered ||
		strings.TrimSpace(ex[0].Output) != "foo true\nquux false\nfoo false\nbar true\nfoo false\nbar false" {
		t.Fatal("unexpected compiled-inventory shape for the two original tests and sole runnable original Example")
	}
	instantiate := func(k *types.Basic) *closedMarkerMapRecord {
		t.Helper()
		v, err := types.Instantiate(nil, set.Type.Scope().Lookup("Set").Type(), []types.Type{k}, true)
		if err != nil {
			t.Fatal(err)
		}
		return checkedClosedMarkerMapRecord(v.(*types.Named), "ProbeSet")
	}
	for _, k := range []*types.Basic{types.Typ[types.String], types.Typ[types.Int]} {
		probe := instantiate(k)
		if probe == nil {
			t.Fatalf("the original value record should retain one typed marker map at %v", k)
		}
		d := prepareClosedMarkerMapDeleteRange(importMap, method(importMap, "Clear"),
			probe.slot.Type().(*types.Map), "g_Clear_checked")
		if d == nil || d.fn != importMap.Type.Scope().Lookup("Clear") {
			t.Fatal("the actual imported generic Clear body must provide this operation")
		}
		assertMarkerMapOrder(t, probe.rustDecl(), "#[derive(Clone", "struct ProbeSet", "g_m: crate::go_map::Map")
		assertMarkerMapOrder(t, probe.rustNew(set, method(set, "New"), "g_New_checked"),
			"fn g_New_checked", "-> ProbeSet", "g_m: <crate::go_map::Map", "::literal(Vec::new())")
		assertMarkerMapOrder(t, probe.rustPut(set, method(set, "Put")), "fn g_Put", "g_m.put(_g_key, ())")
		assertMarkerMapOrder(t, probe.rustPresence(set, method(set, "Has")), "fn g_Has", "-> bool", "g_m.get_ok(&_g_key).1")
		assertMarkerMapOrder(t, probe.rustRemove(set, method(set, "Remove")), "fn g_Remove", "g_m.delete(&_g_key)")
		assertMarkerMapOrder(t, probe.rustSize(set, method(set, "Size")), "fn g_Size", "-> i64", "g_m.len()")
		assertMarkerMapOrder(t, probe.rustVariadicOf(set, method(set, "Of"), method(set, "New"), method(set, "Put"),
			"g_New_checked", "g_Of_checked"), "g_Of_checked(_g_vals: crate::go_slice::Slice<",
			"let _g_set = g_New_checked()", "0.._g_vals.len()", "_g_vals.get(", "ProbeSet::g_Put(_g_set.clone(), _g_key)")
		assertMarkerMapOrder(t, probe.rustEach(set, method(set, "Each")), "fn g_Each", "Option<&mut dyn FnMut(",
			"let _g_map = _g_owner.g_m", ".keys_at_range_start()", ".get_ok(&_g_key).1", "as_deref_mut()", "(_g_key)")
		assertMarkerMapOrder(t, d.rust(), "g_Clear_checked", "keys_at_range_start", "get_ok", ".delete(&_g_key)")
		assertMarkerMapOrder(t, probe.lowerDeleteRangeWrapper(set, method(set, "Clear"), d, "crate::actual_maps::g_Clear_checked"),
			"impl ProbeSet", "fn g_Clear(_g_owner: ProbeSet)", "crate::actual_maps::g_Clear_checked(_g_owner.g_m.clone())")
	}
	if instantiate(types.Typ[types.Float64]) != nil {
		t.Fatal("this typed reflexive-key contract may not authorize arbitrary comparable keys")
	}
	bad := strings.Replace(goExpMaps, "delete(m, k)", "_ = k", 1)
	if bad == goExpMaps {
		t.Fatal("expected a distinct authored producer body variant")
	}
	badProvider := parse(mapsPath, "maps.go", bad, nil)
	mapType := instantiate(types.Typ[types.String]).slot.Type().(*types.Map)
	if prepareClosedMarkerMapDeleteRange(badProvider, method(badProvider, "Clear"), mapType, "g_Clear_checked") != nil {
		t.Fatal("the named imported API cannot replace an actual changed dependency body")
	}
}

func assertMarkerMapOrder(t *testing.T, rust string, want ...string) {
	t.Helper()
	for _, atom := range want {
		start := strings.Index(rust, atom)
		if start < 0 {
			t.Fatalf("missing original map body marker %q in %q", atom, rust)
		}
		rust = rust[start+len(atom):]
	}
}

func TestPinnedMapsetOriginalExampleLoaderAndPhysicalDependency(t *testing.T) {
	module := os.Getenv("GO2RUST_PINNED_ZYEDIDIA_GENERIC_ROOT")
	pin := os.Getenv("GO2RUST_PINNED_EXP_MAPS_MODULE_RECEIPT")
	if module == "" || pin == "" {
		t.Fatal("this explicit original-source probe needs both the immutable module root and archived dependency receipt")
	}
	c := load(module, "", "./mapset", "", "examples", false, nil, false, false,
		[]string{"Example"}, nil, nil, nil, pin)
	c.emit()
	// This is the actually checked parse snapshot. Both consumer leaves
	// must be available from that source record, not a later disk read.
	for _, path := range []string{"mapset/set.go", "mapset/set_test.go"} {
		raw := c.parsedOriginalInputs[filepath.Join(c.root, filepath.FromSlash(path))]
		if len(raw) == 0 {
			t.Fatalf("original consumer leaf was not captured at parse time: %s", path)
		}
	}
	if err := c.checkParsedOriginalSources(); err != nil {
		t.Fatal(err)
	}
	p := c.markerExample
	if p == nil || p.dep.ImportPath != "golang.org/x/exp/maps" || len(p.bodies) != 8 ||
		len(p.steps) != 11 || len(p.depFns) != 8 || len(p.dormant) != 1 {
		t.Fatal("the authentic caller must link both whole typed sources with only its closed dedicated root")
	}
	dependency := "src/ported/@modules/golang.org/x/exp@v0.0.0-20220218215828-6cf2b201936e/maps/maps.rs"
	generated := string(c.files[dependency])
	assertMarkerMapOrder(t, generated, "fn g_Clear_closed", "keys_at_range_start", ".get_ok", ".delete")
	if len(c.files["src/ported/mapset/set.rs"]) == 0 || len(c.files["src/ported/mapset/set_test.rs"]) == 0 {
		t.Fatal("the original full production and test files must each have their physical generated counterpart")
	}
}
