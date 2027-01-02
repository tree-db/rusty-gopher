package compiler

// Optional selected-failure inventory only. The collector observes the
// existing checked source and actual driver rows. It grants neither
// callable nor startup authority, and never invokes an importer/provider.
import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"reflect"
	"slices"
	"sort"
	"strconv"
)

const typedIRStartupDiagnosticMaxBytes = 8 << 20
const typedIRStartupDiagnosticMaxRows = 1024
const typedIRStartupDiagnosticMaxEdges = 8192
const typedIRStartupDiagnosticMaxContacts = 32768

type typedIRDiagnosticStartupCapture struct {
	raw                  []byte
	env                  typedIRGoEnvironment
	limit                string
	planner              *typedIRInterfacePlanner
	bindings             *typedIRInstanceBindings
	final                bool
	preInventorySeen     bool
	preInventoryBindings *typedIRInstanceBindings
	preInventory         *typedIRDiagnosticPreInventoryProcessReport
}
type typedIRDiagnosticStartupNode struct {
	Package   string   `json:"package"`
	Kind      string   `json:"kind"`
	Direct    []string `json:"direct_selected_dependencies"`
	Rank      *int     `json:"native_rank,omitempty"`
	Inventory string   `json:"inventory_state"`
}
type typedIRDiagnosticStartupEdge struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	File     string `json:"file"`
	Span     IRSpan `json:"span"`
	Spelling string `json:"spelling"`
	Alias    string `json:"alias,omitempty"`
	Kind     string `json:"kind"`
	Ledger   string `json:"observed_standard_use"`
}
type typedIRDiagnosticStartupContact struct {
	Source            string  `json:"source"`
	Target            string  `json:"target"`
	Name              string  `json:"name"`
	Kind              string  `json:"kind"`
	Span              IRSpan  `json:"span"`
	SourceFile        string  `json:"source_file,omitempty"`
	SourceContext     string  `json:"source_context,omitempty"`
	ContextSpan       *IRSpan `json:"context_span,omitempty"`
	SourceKeySpelling string  `json:"source_key_spelling,omitempty"`
}
type typedIRDiagnosticStartupTrace struct {
	Owner       string `json:"owner"`
	NativeIndex int    `json:"native_index"`
	Start       int    `json:"start"`
	End         int    `json:"end"`
	SHA256      string `json:"sha256"`
}
type typedIRDiagnosticStartupObligationReport struct {
	Schema                       string                                      `json:"schema"`
	DiagnosticOnly               bool                                        `json:"diagnostic_only"`
	ProviderAuthority            bool                                        `json:"provider_authority"`
	EmissionAuthority            bool                                        `json:"emission_authority"`
	NormalFailure                Reject                                      `json:"normal_failure"`
	SelectedSHA256               string                                      `json:"selected_sha256"`
	CheckedGraphState            string                                      `json:"checked_graph_state"`
	NativeOrderState             string                                      `json:"native_order_state"`
	NativeOrder                  []string                                    `json:"native_order,omitempty"`
	LocalProjection              []string                                    `json:"local_projection,omitempty"`
	Nodes                        []typedIRDiagnosticStartupNode              `json:"nodes"`
	Edges                        []typedIRDiagnosticStartupEdge              `json:"checked_source_edges"`
	Contacts                     []typedIRDiagnosticStartupContact           `json:"observed_physical_symbol_contacts"`
	SourceStreamContacts         []typedIRDiagnosticStartupContact           `json:"checked_inherited_stream_source_contacts"`
	PreInventoryProcess          *typedIRDiagnosticPreInventoryProcessReport `json:"pre_inventory_process,omitempty"`
	ActionState                  string                                      `json:"action_state"`
	ExistingTraceSHA256          string                                      `json:"existing_trace_sha256,omitempty"`
	Actions                      []typedIRDiagnosticStartupTrace             `json:"observed_emitted_stock_spans,omitempty"`
	GoLanguage                   string                                      `json:"main_language,omitempty"`
	DefaultGODEBUG               string                                      `json:"main_default_godebug,omitempty"`
	HistoricalCompatibilityState string                                      `json:"historical_compatibility_state"`
	Limits                       []string                                    `json:"limits"`
}

func (t *typedIRDiagnosticTxn) captureStartupSelection(raw []byte, env typedIRGoEnvironment) {
	if t == nil || t.opts.Scope != "selected" || !t.opts.StartupObligations || t.startup != nil {
		return
	}
	c := &typedIRDiagnosticStartupCapture{env: env}
	t.startup = c
	if len(raw) == 0 || len(raw) > typedIRStartupDiagnosticMaxBytes {
		c.limit = "actual selected rows exceed diagnostic byte budget"
		return
	}
	c.raw = bytes.Clone(raw)
}

func (t *typedIRDiagnosticTxn) observeStartupPlanner(q *typedIRInterfacePlanner, b *typedIRInstanceBindings, final bool) {
	if t == nil || t.startup == nil || t.startup.limit != "" {
		return
	}
	c := t.startup
	c.planner, c.bindings, c.final = nil, nil, false
	if t.program == nil || q == nil || q.program != t.program || q.inventoryPending || b == nil || b.Program != t.program ||
		b.Graph == nil || b.Graph.expanded != len(b.Graph.instances) || !t.graphCurrent || t.bindings != b {
		return
	}
	if final && (q.stock == nil || q.stock.bindings != b || !q.stock.matches(t.program, q)) {
		return
	}
	c.planner, c.bindings, c.final = q, b, final
}

// Observe exactly the first actual lowered inventory attempt. A later graph
// rebuild or another failure cannot inherit a pre-inventory observation.
func (t *typedIRDiagnosticTxn) observeStartupPreInventoryResult(b *typedIRInstanceBindings, failure error) {
	if t == nil || t.startup == nil || t.startup.limit != "" || !t.opts.StartupObligations || t.startup.preInventorySeen {
		return
	}
	c := t.startup
	c.preInventorySeen = true
	defer func() {
		if recover() != nil {
			c.preInventoryBindings, c.preInventory = nil, nil
		}
	}()
	if failure == nil || failure.Error() != typedIRDiagnosticPreInventoryProcessGate || t.stage != "interface" ||
		t.program == nil || t.program.archiveSource == nil || b == nil || b.Program != t.program || b.Graph == nil ||
		b.Graph.expanded != len(b.Graph.instances) || !t.graphCurrent || t.bindings != b {
		return
	}
	c.preInventoryBindings = b
	c.preInventory = captureTypedIRDiagnosticPreInventoryProcess(t.program, b)
	// Explicit opt-in only, at this same exact initial archived refusal.
	// Geometry failure is a detached bounded observation, not a change
	// to the already collected initial diagnostic or ordinary failure.
	if c.preInventory != nil && c.preInventory.Complete {
		c.preInventory.CarrierGeometry = captureTypedIRDiagnosticInheritedCarrierGeometry(t.program, b)
	}
}

func (t *typedIRDiagnosticTxn) startupGraphPending() {
	if t != nil && t.startup != nil {
		t.startup.planner, t.startup.bindings, t.startup.final = nil, nil, false
		t.startup.preInventoryBindings, t.startup.preInventory = nil, nil
	}
}

func typedIRDiagnosticStartupEligible(p *IRProgram) bool {
	return p != nil && p.Compiler != nil && p.Entry != 0 && len(p.TestRoots) == 0 && p.TestingPackage == nil && p.TestingType == nil &&
		p.StockProfile != nil && p.manualPlan == nil && p.ownedV7 == nil && p.manualOrdinaryResources == nil &&
		p.localSourceDisposition == nil && p.selectedSourceDispositions == nil && p.manualUnsafeRegions == nil &&
		p.externalPlan == nil && p.dependencyCapsuleInput == nil && p.privateBoundedValueAppend == nil &&
		p.privateBoundedValueAppendPhases == nil && !p.constantEarlyReturnExplicitAppend && !p.exampleSourceProofMode
}

func typedIRDiagnosticStartupRows(raw []byte) (map[string]typedIRSelectedListPackage, error) {
	if len(raw) == 0 || len(raw) > typedIRStartupDiagnosticMaxBytes {
		return nil, fmt.Errorf("different bounded actual startup diagnostic selection")
	}
	rows := map[string]typedIRSelectedListPackage{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var row typedIRSelectedListPackage
		if err := dec.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		if row.ImportPath == "" || rows[row.ImportPath].ImportPath != "" || row.ForTest != "" || len(rows) == typedIRStartupDiagnosticMaxRows {
			return nil, fmt.Errorf("duplicate, test, or oversized actual startup diagnostic row")
		}
		rows[row.ImportPath] = row
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("missing actual selected startup rows")
	}
	return rows, nil
}

func (t *typedIRDiagnosticTxn) startupObligationReport(normal Reject) (report *typedIRDiagnosticStartupObligationReport, failure error) {
	// Isolate unexpected diagnostic invariant failure from the older report.
	defer func() {
		if x := recover(); x != nil {
			report = nil
			failure = fmt.Errorf("startup diagnostic observation stopped: %v", x)
		}
	}()
	if t == nil || t.startup == nil || !t.opts.StartupObligations || t.maintenanceExpected || !typedIRDiagnosticStartupEligible(t.program) {
		return nil, nil
	}
	c, p := t.startup, t.program
	if c.limit != "" {
		return nil, fmt.Errorf("%s", c.limit)
	}
	rows, err := typedIRDiagnosticStartupRows(c.raw)
	if err != nil {
		return nil, err
	}
	// Exactly the already checked/source-selected program. No second import.
	if p.archiveSource != nil {
		a := p.archiveSource
		if a.graph == nil || a.graph.checker == nil || a.graph.checker.c != p.Compiler || a.root != t.root ||
			len(a.rows) != len(rows) {
			return nil, fmt.Errorf("different actual archived startup selection")
		}
		for _, row := range a.rows {
			if !reflect.DeepEqual(rows[row.ImportPath], row) {
				return nil, fmt.Errorf("different actual archived selected row")
			}
		}
	}
	profile := p.StockProfile
	if c.env.GOROOT != profile.GoRoot || c.env.GOVERSION != profile.GoVersion || c.env.GOOS != profile.GoOS ||
		c.env.GOARCH != profile.GoArch || c.env.GOAMD64 != profile.GoAMD64 || c.env.GOFLAGS != profile.GoFlags ||
		c.env.GOEXPERIMENT != profile.GoExperiment {
		return nil, fmt.Errorf("different actual diagnostic driver profile")
	}
	r := &typedIRDiagnosticStartupObligationReport{
		Schema: "go2rust-typed-ir-selected-startup-obligations/v1", DiagnosticOnly: true, NormalFailure: normal,
		SelectedSHA256: externalSHA(c.raw), CheckedGraphState: "checked_source_only", NativeOrderState: "metadata_only",
		Nodes: []typedIRDiagnosticStartupNode{}, Edges: []typedIRDiagnosticStartupEdge{}, Contacts: []typedIRDiagnosticStartupContact{}, SourceStreamContacts: []typedIRDiagnosticStartupContact{},
		ActionState: "not_observed", HistoricalCompatibilityState: "not_re_evaluated",
		Limits: []string{"Selected rows and checked source edges are observations; no new operation, startup or emission authority.",
			"Non-call and direct-call symbol contacts are lower bounds only; absence is not proof of dormancy.",
			"Observed standard-use ledger may be provisional; no import is admitted by this report.",
			"Checked inherited-stream source contacts include unentered declarations; no writer/reader flow, execution or provider scope is inferred."},
	}
	locals := map[string]IRPackageID{}
	for _, pkg := range p.Packages[1:] {
		if pkg.ID == 0 || pkg.Source == nil || pkg.Source.Type == nil || pkg.Source.Info == nil ||
			p.packageIDs[pkg.Source.Type] != pkg.ID || p.Compiler.pkgs[pkg.Path] != pkg.Source ||
			pkg.Path != pkg.Source.Type.Path() || locals[pkg.Path] != 0 {
			return nil, fmt.Errorf("different checked startup source owner")
		}
		locals[pkg.Path] = pkg.ID
	}
	keys := make([]string, 0, len(rows))
	for path := range rows {
		keys = append(keys, path)
	}
	sort.Strings(keys)
	edges := map[string][]string{}
	total := 0
	main := ""
	for _, path := range keys {
		row := rows[path]
		direct, err := typedIRArchivedDirect(row, rows)
		if err != nil {
			return nil, err
		}
		total += len(direct)
		if total > typedIRStartupDiagnosticMaxEdges {
			return nil, fmt.Errorf("actual selected startup graph exceeds diagnostic edge budget")
		}
		edges[path] = direct
		n := typedIRDiagnosticStartupNode{Package: path, Direct: direct, Inventory: "metadata_only"}
		if row.Standard && row.Goroot {
			if !p.StockPaths[path] || !reflect.DeepEqual(profile.packages[path], row.GoPackage) ||
				!slices.Equal(profile.compiledGoFiles[path], row.CompiledGoFiles) || locals[path] != 0 {
				return nil, fmt.Errorf("different actual selected stock startup metadata: %s", path)
			}
			n.Kind = "stock"
		} else {
			id := locals[path]
			if id == 0 || p.Packages[id].Name != row.Name {
				return nil, fmt.Errorf("different selected local startup package: %s", path)
			}
			n.Kind = "checked_source"
			n.Inventory = "checked_source_snapshot"
			if row.Name == "main" && !row.DepOnly {
				if main != "" {
					return nil, fmt.Errorf("different selected command entry")
				}
				main = path
				if row.Module != nil {
					r.GoLanguage = row.Module.GoVersion
				}
				r.DefaultGODEBUG = row.DefaultGODEBUG
			}
		}
		r.Nodes = append(r.Nodes, n)
	}
	if len(rows) != len(locals)+len(profile.packages) || len(profile.packages) != len(p.StockPaths) || main == "" ||
		int(p.Entry) >= len(p.Symbols) || p.Symbols[p.Entry].Package != locals[main] {
		return nil, fmt.Errorf("different actual command startup root roster")
	}
	q, b := c.planner, c.bindings
	current := q != nil && q.program == p && !q.inventoryPending && b != nil && b == t.bindings && b.Program == p &&
		b.Graph != nil && b.Graph.expanded == len(b.Graph.instances) && t.graphCurrent && t.inventoryComplete
	if c.preInventory != nil && c.preInventorySeen && c.preInventoryBindings != nil &&
		t.graphCurrent && t.bindings == c.preInventoryBindings && t.stage == "interface" &&
		normal.Code == "typed-ir-unsupported" && normal.Detail == typedIRDiagnosticPreInventoryProcessGate {
		r.PreInventoryProcess = c.preInventory
	}
	if current {
		r.CheckedGraphState = "provisional_current_planner"
		if c.final && q.stock != nil && q.stock.bindings == b && q.stock.matches(p, q) {
			r.CheckedGraphState = "final_bound_planner"
		}
	}
	for _, pkg := range p.Packages[1:] {
		src := pkg.Source
		seen := map[*types.Package]bool{}
		streamUses := map[*ast.Ident]bool{}
		direct := map[*types.Package]bool{}
		for _, dep := range src.Type.Imports() {
			if dep == nil || direct[dep] {
				return nil, fmt.Errorf("different checked source direct import roster")
			}
			direct[dep] = true
		}
		for _, fid := range pkg.Files {
			if fid == 0 || int(fid) >= len(p.Files) || p.Files[fid].Package != pkg.ID || p.Files[fid].AST == nil {
				return nil, fmt.Errorf("different actual checked import source file")
			}
			file := p.Files[fid]
			if err := typedIRDiagnosticStartupStreamSource(p, r, src, pkg.Path, fid, direct, streamUses); err != nil {
				return nil, err
			}
			for _, im := range file.AST.Imports {
				name := src.Info.PkgNameOf(im)
				if name == nil || name.Imported() == nil {
					return nil, fmt.Errorf("missing checked import object")
				}
				dep := name.Imported()
				if !direct[dep] {
					return nil, fmt.Errorf("different checked physical import owner")
				}
				spelling, err := strconv.Unquote(im.Path.Value)
				if err != nil {
					return nil, err
				}
				path := spelling
				if mapped := src.ImportMap[spelling]; mapped != "" {
					path = mapped
				}
				if path != dep.Path() || !slices.Contains(edges[pkg.Path], path) {
					return nil, fmt.Errorf("different selected source import path")
				}
				span := p.Span(fid, im)
				if span.File != fid || span.Start < 0 || span.End <= span.Start || span.End > len(file.Source) {
					return nil, fmt.Errorf("different checked import source span")
				}
				seen[dep] = true
				row := typedIRDiagnosticStartupEdge{Source: pkg.Path, Target: path, File: file.Path, Span: span, Spelling: spelling, Ledger: "not_observed"}
				if im.Name != nil {
					row.Alias = im.Name.Name
				}
				if id := p.packageIDs[dep]; id != 0 {
					if id != locals[path] || p.Packages[id].Source.Type != dep {
						return nil, fmt.Errorf("different checked local import target")
					}
					row.Kind = "local"
				} else {
					if !p.StockPaths[path] || rows[path].Name != dep.Name() || !dep.Complete() {
						return nil, fmt.Errorf("different checked stock import target")
					}
					row.Kind = "stock"
					if current && q.standardUses[src.Type][dep] {
						row.Ledger = "observed_only"
					}
				}
				if len(r.Edges) == typedIRStartupDiagnosticMaxEdges {
					return nil, fmt.Errorf("checked startup source edge budget exceeded")
				}
				r.Edges = append(r.Edges, row)
			}
		}
		for id, obj := range src.Info.Uses {
			if typedIRDiagnosticInheritedStreamVariable(p, obj) != nil && !streamUses[id] {
				return nil, fmt.Errorf("different checked inherited-stream source contact roster")
			}
		}
		if len(seen) != len(direct) || len(seen) != len(edges[pkg.Path]) {
			return nil, fmt.Errorf("incomplete checked physical source import roster")
		}
	}
	if current {
		for _, fn := range p.Functions {
			if fn == nil || fn.Package == 0 || int(fn.Package) >= len(p.Packages) {
				return nil, fmt.Errorf("different observed physical function")
			}
			for _, block := range fn.Blocks[1:] {
				for _, in := range block.Instrs {
					if in.Symbol == 0 {
						continue
					}
					if int(in.Symbol) >= len(p.Symbols) {
						return nil, fmt.Errorf("different observed physical symbol")
					}
					symbol := p.Symbols[in.Symbol]
					obj := symbol.Object
					if obj == nil || obj.Pkg() == nil || p.packageIDs[obj.Pkg()] != 0 || !p.StockPaths[obj.Pkg().Path()] {
						continue
					}
					kind := "other_symbol_contact"
					if in.Op == IRCall {
						kind = "call_instruction_symbol"
					}
					if len(r.Contacts) == typedIRStartupDiagnosticMaxContacts {
						return nil, fmt.Errorf("physical symbol contact budget exceeded")
					}
					r.Contacts = append(r.Contacts, typedIRDiagnosticStartupContact{Source: p.Packages[fn.Package].Path, Target: obj.Pkg().Path(), Name: obj.Name(), Kind: kind, Span: in.Span})
				}
			}
		}
	}
	// The existing runtime/main scheduler computes metadata reachability;
	// only the pinned SDK/source projection can promote the order observation.
	roots, orderErr := typedIRArchivedRuntimeRootPlan(rows, edges, main)
	if orderErr == nil {
		r.NativeOrder = slices.Clone(roots.EffectiveOrder)
		var projected []IRPackageID
		for i, path := range r.NativeOrder {
			for j := range r.Nodes {
				if r.Nodes[j].Package == path {
					rank := i
					r.Nodes[j].Rank = &rank
					break
				}
			}
			if id := locals[path]; id != 0 {
				projected = append(projected, id)
				r.LocalProjection = append(r.LocalProjection, path)
			}
		}
		if p.archiveSource != nil {
			a := p.archiveSource
			if a.graph.runtimeRoots != nil && reflect.DeepEqual(a.graph.runtimeRoots, roots) && slices.Equal(projected, p.InitPackages) {
				r.NativeOrderState = "authenticated_archive_order_observation"
			}
		} else if slices.Equal(projected, p.InitPackages) && typedIRAuthenticateArchivedRuntimeRoots(c.env, rows, roots) == nil {
			r.NativeOrderState = "authenticated_ordinary_shadow_order_observation"
		}
	} else {
		r.Limits = append(r.Limits, "native order metadata unavailable: "+orderErr.Error())
	}
	if p.archiveSource != nil && p.archiveSource.compatibility != nil {
		r.HistoricalCompatibilityState = "actual_historical_settings_present_not_re_evaluated"
	}
	if current && c.final && q.stock != nil && q.stock.bindings == b && q.stock.matches(p, q) {
		r.ActionState = "final_prepared_registry_no_emission_assertion"
		if p.archiveSource != nil && r.NativeOrderState == "authenticated_archive_order_observation" {
			raw := p.Compiler.files["go2rust-ordinary-archive-stock-actions.json"]
			if len(raw) != 0 {
				traces, err := typedIRDiagnosticStartupExistingTrace(p, r, raw, locals, len(q.stock.initializationActions()))
				if err != nil {
					r.Limits = append(r.Limits, "existing emitted trace unavailable: "+err.Error())
				} else {
					r.ActionState = "existing_emitted_span_observation"
					r.ExistingTraceSHA256 = externalSHA(raw)
					r.Actions = traces
				}
			}
		}
	}
	return r, nil
}

// Checked source observations only: this does not call the stream provider,
// inspect its authority, infer lexical execution, or authorize retaining a stream.
func typedIRDiagnosticInheritedStreamVariable(p *IRProgram, obj types.Object) *types.Var {
	v, _ := obj.(*types.Var)
	if v == nil || v.Pkg() == nil || v.Pkg().Path() != "os" || !p.StockPaths["os"] || p.packageIDs[v.Pkg()] != 0 {
		return nil
	}
	switch v.Name() {
	case "Stdin", "Stdout", "Stderr":
		return v
	}
	return nil
}

// Require the actual physical identifier's checked lexical binding. A copied
// Uses row on a same-spelling local field is not a checked os stream contact.
func typedIRDiagnosticStreamLiveBinding(src *Package, id *ast.Ident, obj types.Object) bool {
	if id == nil || obj == nil || id.Name != obj.Name() || src.Info.Uses[id] != obj {
		return false
	}
	scope := src.Type.Scope().Innermost(id.Pos())
	if scope == nil {
		return false
	}
	_, live := scope.LookupParent(id.Name, id.Pos())
	return live == obj
}
func typedIRDiagnosticStreamSourceBinding(src *Package, file *ast.File, parent ast.Node, id *ast.Ident, v *types.Var) bool {
	if sel, ok := parent.(*ast.SelectorExpr); ok && sel.Sel == id {
		qualifier, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok || src.Info.Selections[sel] != nil {
			return false
		}
		name, ok := src.Info.Uses[qualifier].(*types.PkgName)
		if !ok || name == nil || name.Pkg() != src.Type || name.Imported() != v.Pkg() ||
			!typedIRDiagnosticStreamLiveBinding(src, qualifier, name) || !types.Identical(src.Info.TypeOf(sel), v.Type()) {
			return false
		}
		count := 0
		for _, im := range file.Imports {
			if src.Info.PkgNameOf(im) == name {
				count++
			}
		}
		return count == 1
	}
	if !typedIRDiagnosticStreamLiveBinding(src, id, v) {
		return false
	}
	count := 0
	for _, im := range file.Imports {
		if im.Name != nil && im.Name.Name == "." {
			name := src.Info.PkgNameOf(im)
			if name != nil && name.Pkg() == src.Type && name.Imported() == v.Pkg() {
				count++
			}
		}
	}
	return count == 1
}

func typedIRDiagnosticStartupStreamSource(p *IRProgram, r *typedIRDiagnosticStartupObligationReport, src *Package, path string, fid IRFileID, direct map[*types.Package]bool, seen map[*ast.Ident]bool) error {
	file := p.Files[fid]
	parents := parentNodes(file.AST)
	var failure error
	ast.Inspect(file.AST, func(n ast.Node) bool {
		if failure != nil {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v := typedIRDiagnosticInheritedStreamVariable(p, src.Info.Uses[id])
		if v == nil {
			return true
		}
		dep := v.Pkg()
		fileType, isType := dep.Scope().Lookup("File").(*types.TypeName)
		span := p.Span(fid, id)
		if seen[id] || !direct[dep] || !dep.Complete() || dep.Scope().Lookup(v.Name()) != v || !isType ||
			!types.Identical(v.Type(), types.NewPointer(fileType.Type())) || !typedIRDiagnosticStreamSourceBinding(src, file.AST, parents[id], id, v) ||
			span.File != fid || span.Start < 0 || span.End <= span.Start || span.End > len(file.Source) ||
			string(file.Source[span.Start:span.End]) != id.Name || len(r.SourceStreamContacts) == typedIRStartupDiagnosticMaxContacts {
			failure = fmt.Errorf("different or oversized checked inherited-stream source contact")
			return false
		}
		context, contextSpan, key := typedIRDiagnosticStreamSourceContext(p, fid, parents, id)
		if contextSpan.File != fid || contextSpan.Start < 0 || contextSpan.Start > span.Start ||
			contextSpan.End < span.End || contextSpan.End > len(file.Source) {
			failure = fmt.Errorf("different checked inherited-stream source context span")
			return false
		}
		seen[id] = true
		r.SourceStreamContacts = append(r.SourceStreamContacts, typedIRDiagnosticStartupContact{Source: path, Target: dep.Path(), Name: v.Name(), Kind: "checked_source_identifier_only", Span: span, SourceFile: file.Path, SourceContext: context, ContextSpan: &contextSpan, SourceKeySpelling: key})
		return true
	})
	return failure
}

// Source syntax only. A key spelling is not proof of the field identity,
// a store, a receiver, or any transfer/escape of the inherited capability.
func typedIRDiagnosticStreamSourceContext(p *IRProgram, fid IRFileID, parents map[ast.Node]ast.Node, id *ast.Ident) (string, IRSpan, string) {
	var expression ast.Expr = id
	if selector, ok := parents[id].(*ast.SelectorExpr); ok && selector.Sel == id {
		expression = selector
	}
	for {
		parent, ok := parents[expression].(*ast.ParenExpr)
		if !ok || parent.X != expression {
			break
		}
		expression = parent
	}
	parent := parents[expression]
	role, key := "other_checked_source_parent", ""
	switch x := parent.(type) {
	case *ast.KeyValueExpr:
		if x.Value == expression {
			role = "keyed_value"
			if name, ok := x.Key.(*ast.Ident); ok {
				key = name.Name
			}
		}
	case *ast.ReturnStmt:
		for _, value := range x.Results {
			if value == expression {
				role = "return_operand"
			}
		}
	case *ast.CallExpr:
		for _, value := range x.Args {
			if value == expression {
				role = "call_argument"
			}
		}
	}
	if parent == nil {
		return "", IRSpan{}, ""
	}
	return role, p.Span(fid, parent), key
}

// Only already emitted, byte-matched spans are observed. No action API,
// startupOwner, provider revalidation or second emitter invocation.
func typedIRDiagnosticStartupExistingTrace(p *IRProgram, r *typedIRDiagnosticStartupObligationReport, raw []byte, locals map[string]IRPackageID, actionCount int) ([]typedIRDiagnosticStartupTrace, error) {
	var receipt struct {
		Schema, Root, RustSHA256 string
		EffectiveNativeOrder     []string
		Start, End               int
		Steps                    []typedIRArchivedStartupTraceRow
	}
	if len(raw) > typedIRStartupDiagnosticMaxBytes || json.Unmarshal(raw, &receipt) != nil ||
		receipt.Schema != "go2rust-ordinary-archive-stock-actions/v1" || receipt.Root != "src/main.rs" ||
		!slices.Equal(receipt.EffectiveNativeOrder, r.NativeOrder) {
		return nil, fmt.Errorf("different existing startup trace identity")
	}
	body := p.Compiler.files[receipt.Root]
	if len(body) == 0 || externalSHA(body) != receipt.RustSHA256 || receipt.Start < 0 || receipt.End < receipt.Start || receipt.End > len(body) ||
		len(receipt.Steps) > typedIRStartupDiagnosticMaxRows {
		return nil, fmt.Errorf("different actual emitted root/span custody")
	}
	at, last := receipt.Start, -1
	seen := map[string]bool{}
	srcs := []IRPackageID{}
	indices := map[int]bool{}
	var out []typedIRDiagnosticStartupTrace
	for _, row := range receipt.Steps {
		if row.NativeIndex <= last || row.NativeIndex < 0 || row.NativeIndex >= len(r.NativeOrder) ||
			r.NativeOrder[row.NativeIndex] != row.Owner || seen[row.Owner] || row.Start != at || row.End < row.Start || row.End > receipt.End ||
			externalSHA(body[row.Start:row.End]) != row.SHA256 {
			return nil, fmt.Errorf("different actual startup step owner/rank/span")
		}
		seen[row.Owner] = true
		last = row.NativeIndex
		at = row.End
		switch row.Kind {
		case "source":
			if locals[row.Owner] == 0 || locals[row.Owner] != row.Source || row.ActionIndex != -1 {
				return nil, fmt.Errorf("different emitted source initializer")
			}
			srcs = append(srcs, row.Source)
		case "stock-action":
			if locals[row.Owner] != 0 || !p.StockPaths[row.Owner] || row.Source != 0 || row.ActionIndex < 0 || indices[row.ActionIndex] || row.End == row.Start {
				return nil, fmt.Errorf("different emitted stock action span")
			}
			indices[row.ActionIndex] = true
			out = append(out, typedIRDiagnosticStartupTrace{row.Owner, row.NativeIndex, row.Start, row.End, row.SHA256})
		default:
			return nil, fmt.Errorf("unknown emitted startup step")
		}
	}
	if at != receipt.End || !slices.Equal(srcs, p.InitPackages) || actionCount != len(indices) {
		return nil, fmt.Errorf("different complete emitted startup trace")
	}
	for i := 0; i < len(indices); i++ {
		if !indices[i] {
			return nil, fmt.Errorf("different emitted action indices")
		}
	}
	return out, nil
}
