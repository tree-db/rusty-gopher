package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"sort"
	"strconv"

	"example.invalid/go2rust/licenses"
)

const nativeRunewidthPath = "github.com/mattn/go-runewidth"
const nativeUnisegPath = "github.com/rivo/uniseg"

type nativeRunewidthImportSite struct {
	pkg     *Package
	file    *ast.File
	binding *types.PkgName
}

type preparedNativeRunewidth struct {
	compiler *Compiler
	source   *nativeRunewidthSourceSeal
	imports  map[*ast.ImportSpec]nativeRunewidthImportSite
	calls    map[*ast.CallExpr]*Package
	origin   *types.Package
}

func isExactNativeRunewidthCall(p *Package, site *ast.CallExpr, bindings map[*types.PkgName]bool,
) (*types.PkgName, *ast.Ident) {
	if site == nil || len(site.Args) != 1 || site.Ellipsis.IsValid() {
		return nil, nil
	}
	sel, _ := ast.Unparen(site.Fun).(*ast.SelectorExpr)
	if sel == nil || p.Info.Selections[sel] != nil {
		return nil, nil
	}
	name, _ := ast.Unparen(sel.X).(*ast.Ident)
	if name == nil {
		return nil, nil
	}
	binding, _ := p.Info.ObjectOf(name).(*types.PkgName)
	f, _ := p.Info.ObjectOf(sel.Sel).(*types.Func)
	if binding == nil || !bindings[binding] || f == nil || f.Pkg() != binding.Imported() ||
		f.Pkg().Scope().Lookup("StringWidth") != f {
		return nil, nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil, nil
	}
	return binding, name
}

// The prepared import authority is limited to exact direct checked calls in
// production source. No other API, package global, alternate initialization,
// first-class function, or direct uniseg consumer is claimed by this role.
func (c *Compiler) prepareNativeRunewidth(source *nativeRunewidthSourceSeal) *preparedNativeRunewidth {
	if c == nil || source == nil || !c.stockProcessOS || c.pkgs[nativeRunewidthPath] != nil ||
		c.pkgs[nativeUnisegPath] != nil || len(source.profile.Roles) != 2 ||
		source.origin == nil || source.origin.Path() != nativeRunewidthPath {
		return nil
	}
	q := &preparedNativeRunewidth{compiler: c, source: source, origin: source.origin,
		imports: map[*ast.ImportSpec]nativeRunewidthImportSite{}, calls: map[*ast.CallExpr]*Package{}}
	for key, p := range c.pkgs {
		if p == nil || p.Type == nil || p.Info == nil || p.ForTest != "" || c.testOnly[key] {
			return nil
		}
		if !q.scanPackage(p) {
			return nil
		}
	}
	if len(q.calls) == 0 || q.origin == nil {
		return nil
	}
	return q
}

func (q *preparedNativeRunewidth) scanPackage(p *Package) bool {
	bindings := map[*types.PkgName]bool{}
	allowed := map[*ast.Ident]bool{}
	seen := map[*types.PkgName]int{}
	for _, file := range p.Files {
		local := map[*types.PkgName]bool{}
		for _, im := range file.Imports {
			path, err := strconv.Unquote(im.Path.Value)
			if err != nil {
				return false
			}
			if path == nativeUnisegPath {
				return false
			}
			if path != nativeRunewidthPath {
				continue
			}
			b := checkedInitImport(p, im)
			if b == nil || b.Imported().Path() != nativeRunewidthPath || bindings[b] ||
				(im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_")) ||
				q.origin != b.Imported() {
				return false
			}
			bindings[b], local[b] = true, true
			q.imports[im] = nativeRunewidthImportSite{pkg: p, file: file, binding: b}
		}
		if len(local) == 0 {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			site, _ := n.(*ast.CallExpr)
			if b, id := isExactNativeRunewidthCall(p, site, local); b != nil {
				allowed[id] = true
				seen[b]++
				q.calls[site] = p
			}
			return true
		})
	}
	for _, dep := range p.Type.Imports() {
		if dep.Path() == nativeUnisegPath ||
			(dep.Path() == nativeRunewidthPath && (len(bindings) == 0 || q.origin != dep)) {
			return false
		}
	}
	for id, obj := range p.Info.Uses {
		b, _ := obj.(*types.PkgName)
		if b != nil && b.Imported().Path() == nativeRunewidthPath && (!bindings[b] || !allowed[id]) {
			return false
		}
	}
	for b := range bindings {
		if seen[b] == 0 {
			return false
		}
	}
	return true
}

func (q *preparedNativeRunewidth) owns(c *Compiler, p *Package, file *ast.File, im *ast.ImportSpec) bool {
	if q == nil || c != q.compiler || p == nil || file == nil || im == nil ||
		!slices.Contains(p.Files, file) || !slices.Contains(file.Imports, im) {
		return false
	}
	s, ok := q.imports[im]
	return ok && s.pkg == p && s.file == file && s.binding == checkedInitImport(p, im)
}

// nativeRunewidthPhase is a single eager callback placement in the actual
// authenticated whole-Go command order. Other opaque dependency providers must
// still claim their original effects. No unspecified initialization is
// authorized by omitting an irrelevant pure node from the emit list.
type nativeRunewidthPhase struct {
	owner     *preparedNativeRunewidth
	ordinal   int
	insertAt  int
	after     string
	before    string
	graphHash string
}

// Input is a canonical selected production Go import graph, with aliases
// already resolved, and the ordering of the enclosing checked scheduler's
// retained packages. Sorting only translated packages would not establish
// the Go dependency order of an extra opaque native initialization.
func (q *preparedNativeRunewidth) planEagerPhase(root string, graph map[string][]string,
	retained []string,
) (*nativeRunewidthPhase, error) {
	if q == nil || q.source == nil || q.compiler == nil || len(q.calls) == 0 {
		return nil, fmt.Errorf("Runewidth phase needs its checked Go source binding")
	}
	p := q.source.profile.Graph
	if root == "" || root != p.Root || len(graph) == 0 || len(graph) > 256 ||
		len(graph) != p.Packages || len(retained) == 0 || len(retained) >= len(graph) {
		return nil, fmt.Errorf("Runewidth phase needs the pinned whole command Go import census")
	}
	normalized := make(map[string][]string, len(graph))
	names := make([]string, 0, len(graph))
	for name, imports := range graph {
		if name == "" || len(imports) > len(graph) {
			return nil, fmt.Errorf("invalid Runewidth startup graph node")
		}
		keys := append([]string{}, imports...)
		sort.Strings(keys)
		for i, dep := range keys {
			if _, exists := graph[dep]; !exists || dep == name || i != 0 && keys[i-1] == dep {
				return nil, fmt.Errorf("invalid Runewidth startup graph edge")
			}
		}
		names = append(names, name)
		normalized[name] = keys
	}
	if _, found := normalized[root]; !found {
		return nil, fmt.Errorf("missing Runewidth startup command")
	}
	seen := map[string]bool{}
	work := []string{root}
	for len(work) != 0 {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		if !seen[n] {
			seen[n] = true
			work = append(work, normalized[n]...)
		}
	}
	if len(seen) != len(graph) {
		return nil, fmt.Errorf("Runewidth startup graph is not precisely command-reachable")
	}
	raw, err := json.Marshal(normalized)
	if err != nil || runewidthDigest(raw) != p.SHA256 {
		return nil, fmt.Errorf("Runewidth startup graph differs from the verified native dependency graph")
	}
	keep := make(map[string]bool, len(retained))
	for _, name := range retained {
		if !seen[name] || keep[name] || name == nativeRunewidthPath || name == nativeUnisegPath {
			return nil, fmt.Errorf("invalid retained packages at Runewidth startup")
		}
		keep[name] = true
	}
	for _, pkg := range q.compiler.pkgs {
		if pkg == nil || pkg.Type == nil || !keep[pkg.Type.Path()] {
			return nil, fmt.Errorf("Runewidth startup must retain all verified compiler package owners")
		}
	}
	sort.Strings(names)
	ready := map[string]bool{}
	projected := make([]string, 0, len(retained))
	pos := &nativeRunewidthPhase{owner: q, graphHash: p.SHA256, insertAt: -1}
	for len(ready) < len(names) {
		progress := false
		for _, name := range names {
			if ready[name] {
				continue
			}
			readyImports := true
			for _, dep := range normalized[name] {
				if !ready[dep] {
					readyImports = false
					break
				}
			}
			if !readyImports {
				continue
			}
			ready[name], progress = true, true
			if name == nativeRunewidthPath {
				pos.ordinal, pos.insertAt = len(ready), len(projected)
			}
			if keep[name] {
				projected = append(projected, name)
			}
			break // first lexically sorted package whose imports are ready
		}
		if !progress {
			return nil, fmt.Errorf("Runewidth startup dependency cycle")
		}
	}
	if pos.ordinal != p.Ordinal || pos.insertAt < 0 || !slices.Equal(retained, projected) {
		return nil, fmt.Errorf("Runewidth startup placement differs from the original Go package order")
	}
	if pos.insertAt > 0 {
		pos.after = projected[pos.insertAt-1]
	}
	if pos.insertAt < len(projected) {
		pos.before = projected[pos.insertAt]
	}
	return pos, nil
}

// Deployment remains separate from prepare. A prospective import owner has
// not captured environment state; it is not permission to emit a call by
// itself. The selected startup owner must install this exact eager operation
// once at runewidth's original dependency phase. A first-call/lazy check would
// observe later changes made by code using the package.
type nativeRunewidthEmission struct {
	initStatement string
	module        string
	rustFiles     map[string][]byte
	prepared      *preparedNativeRunewidth
	phase         *nativeRunewidthPhase
}

func (q *preparedNativeRunewidth) prepareEmission(phase *nativeRunewidthPhase) (*nativeRunewidthEmission, error) {
	if q == nil || len(q.calls) == 0 || q.source == nil || phase == nil || phase.owner != q ||
		phase.graphHash != q.source.profile.Graph.SHA256 || phase.ordinal != q.source.profile.Graph.Ordinal {
		return nil, fmt.Errorf("native Runewidth emission needs the exact eager phase for its checked owner")
	}
	goLicense, goPatents := licenses.Go1263()
	files := map[string][]byte{
		"src/go_native_runewidth.rs":      []byte(nativeRunewidthBridge),
		"src/go_runewidth_core.rs":        bytes.Clone(nativeRunewidthCore),
		"src/go_runewidth_data.rs":        bytes.Clone(nativeRunewidthData),
		"LICENSE-Go":                     goLicense,
		"PATENTS-Go":                     goPatents,
	}
	notice := licenses.Runewidth()
	// The two MIT notices are physically pinned module files in the source seal.
	for i, name := range []string{"go-runewidth-MIT", "uniseg-MIT"} {
		var want string
		for _, pin := range q.source.profile.Roles[i].Files {
			if pin.Role == "license" {
				want = pin.SHA256
			}
		}
		if want == "" || runewidthDigest(notice[name]) != want {
			return nil, fmt.Errorf("native Runewidth MIT notice mismatch: %s", name)
		}
	}
	for _, name := range []string{"Unicode-13-notice", "Unicode-15-notice"} {
		if want := q.source.profile.Runtime.Notices[name]; want == "" || runewidthDigest(notice[name]) != want {
			return nil, fmt.Errorf("native Runewidth Unicode notice mismatch: %s", name)
		}
	}
	for name, body := range notice {
		files["licenses/native-runewidth/"+name] = body
	}
	receipt, err := json.Marshal(struct {
		Schema    string             `json:"schema"`
		Provider  json.RawMessage    `json:"provider"`
		Calls     int                `json:"direct_checked_calls"`
		InitPhase string             `json:"initialization"`
		Ordinal   int                `json:"full_go_package_ordinal"`
		InsertAt  int                `json:"retained_package_insertion_index"`
		After     string             `json:"retained_predecessor,omitempty"`
		Before    string             `json:"retained_successor,omitempty"`
	}{
		"go2rust-native-runewidth/v1", json.RawMessage(nativeRunewidthPin), len(q.calls),
		"eager original dependency phase, not lazy first use",
		phase.ordinal, phase.insertAt, phase.after, phase.before,
	})
	if err != nil {
		return nil, err
	}
	files["go2rust-native-runewidth.json"] = append(receipt, '\n')
	for name, body := range files {
		if got, present := q.compiler.files[name]; present && !bytes.Equal(got, body) {
			return nil, fmt.Errorf("native Runewidth planned output already has different bytes: %s", name)
		}
	}
	return &nativeRunewidthEmission{prepared: q, phase: phase, rustFiles: files,
		initStatement: "crate::go_native_runewidth::initialize_default();", module: "mod go_native_runewidth;\n"}, nil
}

func (r *nativeRunewidthEmission) render(e Emitter, call *ast.CallExpr) string {
	if r == nil || r.prepared == nil || r.phase == nil || r.phase.owner != r.prepared ||
		e.c != r.prepared.compiler || r.prepared.calls[call] != e.p || e.p == nil {
		return ""
	}
	// One real Go string argument, evaluated once with the ordinary expression
	// renderer. The native bytes API does not require valid UTF-8.
	return "crate::go_native_runewidth::string_width(" + e.eval(call.Args[0], types.Typ[types.String]) + ")"
}

const nativeRunewidthBridge = `
use crate::go_string::Str;
use std::sync::OnceLock;

include!("go_runewidth_core.rs");

static STARTUP: OnceLock<StartupWidth> = OnceLock::new();

pub(crate) fn initialize_default() {
    assert!(STARTUP.set(StartupWidth::capture_posix()).is_ok(), "duplicate Runewidth startup");
}

pub(crate) fn string_width(input: Str) -> i64 {
    STARTUP.get().expect("qualified eager Runewidth startup").string_width(input.bytes())
}
`
