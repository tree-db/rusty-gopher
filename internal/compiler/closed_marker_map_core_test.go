package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

type coreMarkerTestImport map[string]*types.Package

func (p coreMarkerTestImport) Import(path string) (*types.Package, error) {
	if v := p[path]; v != nil {
		return v, nil
	}
	return nil, fmt.Errorf("unexpected core marker fixture import %s", path)
}

// This untagged compiler test is deliberately offline and authored. The
// immutable third-party package and actual linked Rust remain separately
// qualified by the original Mapset replay.
func TestCoreMarkerMapLoweringKeepsOneLiveBacking(t *testing.T) {
	const depPath = "example.invalid/core-markers/deletion"
	const ownerPath = "example.invalid/core-markers/owner"
	const deletion = `package deletion
func Wipe[M ~map[K]V, K comparable, V any](m M) {
    for k := range m { delete(m, k) }
}
`
	const owner = `package owner
import helper "example.invalid/core-markers/deletion"
type Holder[K comparable] struct { live map[K]struct{} }
func New[K comparable]() Holder[K] { return Holder[K]{live: make(map[K]struct{})} }
func (h Holder[K]) Insert(k K) { h.live[k] = struct{}{} }
func (h Holder[K]) Query(k K) bool { _, ok := h.live[k]; return ok }
func (h Holder[K]) Clear() { helper.Wipe(h.live) }
`
	parse := func(path, source string, importer coreMarkerTestImport) (*Package, map[string]*ast.FuncDecl) {
		t.Helper()
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "core_marker_fixture.go", source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			Instances: map[*ast.Ident]types.Instance{}}
		p, err := (&types.Config{GoVersion: "go1.18", Importer: importer}).Check(path, fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		defs := map[string]*ast.FuncDecl{}
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok {
				defs[f.Name.Name] = f
			}
		}
		return &Package{GoPackage: GoPackage{ImportPath: path, Name: p.Name()}, Type: p, Info: info,
			Files: []*ast.File{file}}, defs
	}
	dep, depFns := parse(depPath, deletion, nil)
	p, methods := parse(ownerPath, owner, coreMarkerTestImport{depPath: dep.Type})
	lookalike, otherFns := parse(depPath, deletion, nil)
	changed, changedFns := parse(depPath, strings.Replace(deletion, "delete(m, k)", "_ = k", 1), nil)

	for _, key := range []*types.Basic{types.Typ[types.Int], types.Typ[types.String]} {
		n, err := types.Instantiate(nil, p.Type.Scope().Lookup("Holder").Type(), []types.Type{key}, true)
		if err != nil {
			t.Fatal(err)
		}
		layout := checkedClosedMarkerMapRecord(n.(*types.Named), "CoreHolder")
		if layout == nil {
			t.Fatal("the authored value record should own one ordinary marker-map header")
		}
		m := layout.slot.Type().(*types.Map)
		wipe := prepareClosedMarkerMapDeleteRange(dep, depFns["Wipe"], m, "wipe_core")
		if wipe == nil || wipe.fn != dep.Type.Scope().Lookup("Wipe") {
			t.Fatal("the separate typed helper must supply the real range/delete body")
		}
		qualified := "crate::checked_dependency::wipe_core"
		for _, step := range []struct {
			rust string
			want string
		}{
			{layout.rustDecl(), "g_live: crate::go_map::Map<"},
			{layout.rustNew(p, methods["New"], "new_core"), "::literal(Vec::new())"},
			{layout.rustPut(p, methods["Insert"]), "g_live.put(_g_key, ())"},
			{layout.rustPresence(p, methods["Query"]), "g_live.get_ok(&_g_key).1"},
			{layout.lowerDeleteRangeWrapper(p, methods["Clear"], wipe, qualified),
				qualified + "(_g_owner.g_live.clone())"},
			{wipe.rust(), "_g_map.get_ok(&_g_key).1 { _g_map.delete(&_g_key);"},
		} {
			if !strings.Contains(step.rust, step.want) {
				t.Fatalf("%v: emitted owner/helper lost exact shared-header operation %q in %q", key, step.want, step.rust)
			}
		}
		foreign := prepareClosedMarkerMapDeleteRange(lookalike, otherFns["Wipe"], m, "wipe_core")
		if foreign == nil || layout.lowerDeleteRangeWrapper(p, methods["Clear"], foreign, qualified) != "" ||
			prepareClosedMarkerMapDeleteRange(changed, changedFns["Wipe"], m, "wipe_core") != nil {
			t.Fatal("lookalike import or changed body gained the checked helper's authority")
		}
	}
	// Tie the typed .clone() and .delete() above to the actual shared
	// runtime carrier rather than accidentally testing a deep-copy map.
	runtime := strings.Join(strings.Fields(goMapRuntime), "")
	if !strings.Contains(runtime, "#[derive(Clone,Debug)]pubstructMap<K,V>(Option<Rc<RefCell<BTreeMap<K,V>>>>);") ||
		!strings.Contains(runtime, "m.borrow_mut().remove(k)") {
		t.Fatal("the marker-map header clone and delete no longer refer to the same backing representation")
	}
}
