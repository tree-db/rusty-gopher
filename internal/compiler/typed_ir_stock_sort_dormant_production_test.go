package compiler

import (
	"encoding/json"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const dormantSortReceiverlessBase = `package base
import order "sort"
type numbers []int
func (s numbers) Len()int{return len(s)}
func (s numbers) Less(i,j int)bool{return s[i]<s[j]}
func (s numbers) Swap(i,j int){s[i],s[j]=s[j],s[i]}
func Unentered(){order.Sort(numbers{4,1})}
func Value()int{return 7}
`
const dormantSortReceiverBase = `package base
import "sort"
type ordered []int
func(s ordered) Len()int{return len(s)}
func(s ordered) Less(i,j int)bool{return s[i]<s[j]}
func(s ordered) Swap(i,j int){s[i],s[j]=s[j],s[i]}
type Record struct{N int}
func New()*Record{return &Record{N:13}}
func(r *Record) Value()int{return r.N}
func(r *Record) Reorder(){sort.Sort(ordered{r.N,1})}
`
const dormantSortMiddleValue = `package middle
import "example.test/base"
func Value()int{return base.Value()+1}
`
const dormantSortMiddleBox = `package middle
import "example.test/base"
func Value()int{r:=base.New();var x any=r;_=x;return r.Value()}
`
const dormantSortMain = `package main
import "example.test/middle"
func main(){println(middle.Value())}
`

// Obtain the real archive source, exact lowered graph and checked
// interface planner before stock authority. This mirrors the existing
// ordinary local-interface-demand fixed point, stopping before any
// stock operation or startup permission.
func typedIRDormantSortSourceFixture(t *testing.T, variation archiveTestVariation) (*IRProgram, *preparedTypedIRStock, *types.Package, map[*types.Package]bool) {
	t.Helper()
	archiveTestProfile(t)
	app := archiveTestMakeFixture(t, variation)
	p, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
	if err != nil || p == nil || p.archiveSource == nil {
		t.Fatal("actual selected archived source", err)
	}
	b, err := prepareTypedIRReachableFunctions(p)
	if err != nil {
		t.Fatal("actual initial archived function graph", err)
	}
	var q *typedIRInterfacePlanner
	for {
		if err = lowerTypedIRInstances(p, b); err != nil {
			t.Fatal("actual archived IR lowering", err)
		}
		inv, e := collectTypedIRInterfaceInventory(p, b)
		if e != nil {
			t.Fatal("actual interface inventory", e)
		}
		roots, e := inv.localRoots()
		if e != nil {
			t.Fatal("actual local demand", e)
		}
		ni, nc := len(b.Graph.instances), len(b.Graph.closures)
		if b.Graph.expanded != ni {
			t.Fatal("incomplete initial actual graph")
		}
		if e = b.Graph.AddRoots(roots); e != nil {
			t.Fatal("actual additional local demand", e)
		}
		if b.Graph.expanded != len(b.Graph.instances) || len(b.Graph.instances) < ni || len(b.Graph.closures) < nc {
			t.Fatal("different actual local demand graph")
		}
		if len(b.Graph.instances) != ni || len(b.Graph.closures) != nc {
			if e = b.AddConcreteBodies(); e != nil {
				t.Fatal("actual additional concrete bodies", e)
			}
			continue
		}
		q, e = inv.finishWithDiagnostics(nil)
		if e != nil || q == nil {
			t.Fatal("actual interface source proof", e)
		}
		break
	}
	dep, err := q.actualStockPackage("sort")
	if err != nil || dep == nil {
		t.Fatal("actual canonical selected sort", err)
	}
	imported := map[*types.Package]bool{}
	for _, row := range p.Packages[1:] {
		for _, im := range row.Source.Type.Imports() {
			if im == dep {
				imported[row.Source.Type] = true
			}
		}
	}
	if len(imported) != 1 {
		t.Fatal("actual one independently selected sort importer")
	}
	return p, &preparedTypedIRStock{program: p, owner: q, bindings: b, profile: p.StockProfile}, dep, imported
}

func TestTypedIRDormantSortArchiveSourceDemandAndCopiedBindings(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, s, dep, imported := typedIRDormantSortSourceFixture(t, archiveTestVariation{base: dormantSortReceiverBase, middle: dormantSortMiddleBox, main: dormantSortMain})
	r, err := prepareTypedIRDormantSortSource(s, dep, imported)
	if err != nil || r == nil || len(r.owners) != 1 || len(r.calls) != 1 || r.calls[0].function.Name() != "Reorder" ||
		r.calls[0].source != r.owners[0] || len(s.bindings.Graph.byOrigin[r.calls[0].function]) != 0 ||
		p.symbolIDs[r.calls[0].function] != 0 || s.owner.stock != nil {
		t.Fatal("different actual dormant checked source", err)
	}
	call := r.calls[0]
	restore := func() {
		t.Helper()
		now, e := prepareTypedIRDormantSortSource(s, dep, imported)
		if e != nil || !r.same(now) {
			t.Fatal("actual source proof did not restore", e)
		}
	}
	orig := call.source.Info.Uses[call.qualifierUse]
	call.source.Info.Uses[call.qualifierUse] = types.NewPkgName(call.qualifier.Pos(), call.qualifier.Pkg(), call.qualifier.Name(), dep)
	_, bad := prepareTypedIRDormantSortSource(s, dep, imported)
	call.source.Info.Uses[call.qualifierUse] = orig
	if bad == nil {
		t.Fatal("copied same-spelling import binding inherited actual source proof")
	}
	restore()
	oldMember := call.source.Info.Uses[call.memberUse]
	call.source.Info.Uses[call.memberUse] = types.NewFunc(r.sortFunction.Pos(), dep, r.sortFunction.Name(), r.sortFunction.Type().(*types.Signature))
	_, bad = prepareTypedIRDormantSortSource(s, dep, imported)
	call.source.Info.Uses[call.memberUse] = oldMember
	if bad == nil {
		t.Fatal("copied same-type stock member inherited actual source proof")
	}
	restore()
	// Complete method metadata for a genuinely boxed live receiver is
	// not demand. A newly demanded method ID must invalidate this
	// source result before the graph could admit execution.
	witnessed := false
	for _, d := range s.owner.dynamic {
		if d == nil || !s.owner.boxed[d.ID] {
			continue
		}
		for _, m := range d.Methods {
			if m.Method == nil || m.Method.Origin() != call.function {
				continue
			}
			prior, exists := s.owner.demanded[m.ID]
			if witnessed || prior || s.owner.fmtNestedMethods[d.ID] == m.ID {
				t.Fatal("different actual dormant dynamic method metadata")
			}
			witnessed = true
			s.owner.demanded[m.ID] = true
			_, bad = prepareTypedIRDormantSortSource(s, dep, imported)
			if exists {
				s.owner.demanded[m.ID] = prior
			} else {
				delete(s.owner.demanded, m.ID)
			}
			if bad == nil || !strings.Contains(bad.Error(), "actual dynamic dormant method") {
				t.Fatal("actual new dynamic demand inherited dormant source proof", bad)
			}
			restore()
		}
	}
	if !witnessed {
		t.Fatal("no genuine boxed dormant method metadata control")
	}
	// A distinct actual source declaration with a retained lexical
	// function reference or another stock operation cannot inherit the
	// direct dormant call classification, even with no live IR use.
	for _, row := range []struct{ name, extra string }{
		{"retained-callable", "func Other(){_ = Unentered}\n"},
		{"retained-stock-member", "func Other(){_ = order.Sort}\n"},
		{"other-stock-operation", "func Other(){order.Ints([]int{2,1})}\n"},
		{"stock-type-contact", "func Other(x order.Interface){}\n"},
		{"nested-callback", "func Other(){_ = func(){order.Sort(numbers{3,2})}}\n"},
	} {
		t.Run(row.name, func(t *testing.T) {
			_, s, dep, imported := typedIRDormantSortSourceFixture(t, archiveTestVariation{base: dormantSortReceiverlessBase + row.extra, middle: dormantSortMiddleValue, main: dormantSortMain})
			if got, e := prepareTypedIRDormantSortSource(s, dep, imported); e == nil || got != nil {
				t.Fatal("unproved additional source contact acquired dormant sort proof", e)
			}
		})
	}
}

// Independent source and actual prepared startup effect receipts must
// survive the complete ordinary graph and final dynamic-method bind.
// A historical language archive still cannot borrow the distinct final
// compatibility receipt from this source-only startup edge.
func TestTypedIRDormantSortArchiveFinalStartupAndHistoricalHold(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	archiveTestProfile(t)
	app := archiveTestMakeFixture(t, archiveTestVariation{base: dormantSortReceiverlessBase, middle: dormantSortMiddleValue, main: dormantSortMain, language: "1.24"})
	p, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
	if err != nil || p == nil || p.archiveSource == nil || p.archiveSource.compatibility == nil {
		t.Fatal("actual historical archive source", err)
	}
	q, s, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || s == nil || s.sortInts == nil || s.sortInts.dormant == nil || verifyTypedIR(p) != nil {
		t.Fatal("actual final dormant source/startup preparation", err)
	}
	provider, d := s.sortInts, s.sortInts.dormant
	if d.source == nil || len(d.source.owners) != 1 || len(d.source.calls) != 1 || len(d.owners) != 1 || d.archive != p.archiveSource ||
		d.startup != s.iterStartup || len(d.inventories) != len(typedIRStockSortIntsSpecs()) ||
		d.iterIndex < 0 || d.sortIndex <= d.iterIndex || d.sortIndex >= len(d.nativeOrder) || d.nativeOrder[d.iterIndex] != "iter" || d.nativeOrder[d.sortIndex] != "sort" ||
		provider.origin != nil || len(provider.owners) != 0 || len(provider.receipts) != 0 || len(provider.sites) != 0 || len(provider.operands) != 0 {
		t.Fatal("different actual independent sort startup-only receipt")
	}
	src := d.source.owners[0].Type
	if q.standardUses[src][d.dep] || !q.ownsStandardImport(src, d.dep) || provider.revalidate(s) != nil {
		t.Fatal("different actual dormant import ownership")
	}
	for _, name := range []string{"Sort", "Ints", "Strings"} {
		if f, _ := provider.operation(d.dep.Scope().Lookup(name)); f != nil {
			t.Fatal("dormant startup transferred operation authority", name)
		}
	}
	check := func() {
		t.Helper()
		if e := provider.revalidate(s); e != nil || !q.ownsStandardImport(src, d.dep) || q.standardUses[src][d.dep] {
			t.Fatal("actual final startup did not restore", e)
		}
	}
	idx := d.iterIndex
	d.iterIndex = d.sortIndex
	bad := provider.revalidate(s)
	d.iterIndex = idx
	if bad == nil {
		t.Fatal("copied wrong iter schedule inherited startup")
	}
	check()
	ix := d.sortIndex
	d.nativeOrder[idx], d.nativeOrder[ix] = d.nativeOrder[ix], d.nativeOrder[idx]
	bad = provider.revalidate(s)
	d.nativeOrder[idx], d.nativeOrder[ix] = d.nativeOrder[ix], d.nativeOrder[idx]
	if bad == nil {
		t.Fatal("copied wrong native order inherited startup")
	}
	check()
	inv := d.inventories
	d.inventories = nil
	bad = provider.revalidate(s)
	d.inventories = inv
	if bad == nil {
		t.Fatal("missing actual stock source inventory inherited startup")
	}
	check()
	digest := d.archiveDigest
	d.archiveDigest = "different source digest"
	bad = provider.revalidate(s)
	d.archiveDigest = digest
	if bad == nil {
		t.Fatal("copied archive digest inherited startup")
	}
	check()
	due := d.due
	d.due = nil
	bad = provider.revalidate(s)
	d.due = due
	if bad == nil {
		t.Fatal("missing actual iter consumers inherited startup")
	}
	check()
	owners := d.owners
	d.owners = nil
	bad = provider.revalidate(s)
	d.owners = owners
	if bad == nil {
		t.Fatal("missing actual dormant owner inherited startup")
	}
	check()
	if _, e := p.archiveSource.compatibilityReceipt(p); e == nil || !strings.Contains(e.Error(), "historical GODEBUG runtime compatibility not proved for direct stock import: sort") {
		t.Fatal("distinct final historical archive compatibility gate changed", e)
	}
	if e := p.archiveSource.appendReceipt(p); e == nil || !strings.Contains(e.Error(), "historical GODEBUG runtime compatibility not proved for direct stock import: sort") || p.Compiler.files["go2rust-ordinary-archive-source.json"] != nil {
		t.Fatal("dormant source/startup borrowed a historical archive compatibility grant", e)
	}
}

// Two independent archived donor source shapes, native original Go
// and actual Go-free Rust D/R. One includes the live boxed receiver;
// the other uses a dormant receiverless function. Check the retained
// original source map and actual single iter action at its native rank.
func TestTypedIRDormantSortArchiveNativeParity(t *testing.T) {
	for _, row := range []struct{ name, base, middle, stderr string }{
		{"receiverless", dormantSortReceiverlessBase, dormantSortMiddleValue, "8\n"},
		{"boxed-live-receiver", dormantSortReceiverBase, dormantSortMiddleBox, "13\n"},
	} {
		t.Run(row.name, func(t *testing.T) {
			typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 1, "", &row.stderr, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
				archiveTestProfile(t)
				variation := archiveTestVariation{base: row.base, middle: row.middle, main: dormantSortMain}
				app := archiveTestMakeFixture(t, variation)
				cache := os.Getenv("GOMODCACHE")
				sum, e := os.ReadFile(filepath.Join(app, "go.sum"))
				if e != nil || len(sum) == 0 {
					t.Fatal("actual archive module lock", e)
				}
				inputs := map[string][]byte{filepath.Join(app, "go.mod"): []byte(variation.mainMod()), filepath.Join(app, "go.sum"): sum,
					filepath.Join(app, "same.go"):                              []byte(dormantSortMain),
					filepath.Join(cache, "example.test/base@v1.0.0/same.go"):   []byte(row.base),
					filepath.Join(cache, "example.test/middle@v1.0.0/same.go"): []byte(row.middle)}
				sourceRows := map[string]string{"same.go": dormantSortMain, "@modules/example.test/base@v1.0.0/same.go": row.base, "@modules/example.test/middle@v1.0.0/same.go": row.middle}
				return typedIRNumericParityArchiveFixture{root: app, inputs: inputs, mainRust: "src/go/same.rs",
					linkedRust: []string{"src/go/same.rs", "src/go/@modules/example.test/base@v1.0.0/same.rs", "src/go/@modules/example.test/middle@v1.0.0/same.rs"},
					verifyEmission: func(t *testing.T, gen string) {
						t.Helper()
						manifestRaw, e := os.ReadFile(filepath.Join(gen, "go2rust-manifest.json"))
						var manifest struct {
							Schema, Backend string
							Files           []Entry
							NotSelected     []string `json:"not_selected"`
						}
						if e != nil || json.Unmarshal(manifestRaw, &manifest) != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" ||
							len(manifest.Files) != len(sourceRows) || len(manifest.NotSelected) != 0 {
							t.Fatal("different complete original archive source map", e)
						}
						seen := map[string]bool{}
						for _, entry := range manifest.Files {
							src, ok := sourceRows[entry.Go]
							if !ok || seen[entry.Go] || entry.Role != "production" || entry.SHA256 != externalSHA([]byte(src)) || entry.Rust != "src/go/"+strings.TrimSuffix(entry.Go, ".go")+".rs" {
								t.Fatal("different exact retained archive source mapping", entry)
							}
							seen[entry.Go] = true
						}
						receiptRaw, e := os.ReadFile(filepath.Join(gen, "go2rust-ordinary-archive-source.json"))
						var receipt struct {
							Schema, GoModSHA, GoSumSHA string
							Modules                    []typedIRArchivedModulePin
							Sources                    []struct{ Go, Package, SHA256 string }
						}
						if e != nil || json.Unmarshal(receiptRaw, &receipt) != nil || receipt.Schema != "go2rust-ordinary-archive-source/v1" || receipt.GoModSHA != externalSHA([]byte(variation.mainMod())) || receipt.GoSumSHA != externalSHA(sum) || len(receipt.Modules) != 2 || len(receipt.Sources) != 2 {
							t.Fatal("different actual archived source lock receipt", e)
						}
						checksums := map[string]string{}
						for _, line := range strings.Split(strings.TrimSuffix(string(sum), "\n"), "\n") {
							fields := strings.Fields(line)
							if len(fields) != 3 || checksums[fields[0]+" "+fields[1]] != "" {
								t.Fatal("different actual fixture lock row", line)
							}
							checksums[fields[0]+" "+fields[1]] = fields[2]
						}
						if len(checksums) != 4 {
							t.Fatal("different actual module lock roster")
						}
						for i, m := range receipt.Modules {
							name := []string{"example.test/base", "example.test/middle"}[i]
							if m.Path != name || m.Version != "v1.0.0" || m.Language != variation.moduleLanguage() || len(m.Packages) != 1 || m.Packages[0] != name ||
								m.Sum != checksums[name+" v1.0.0"] || m.GoModSum != checksums[name+" v1.0.0/go.mod"] {
								t.Fatal("different actual archived module receipt", m)
							}
						}
						donorSeen := map[string]bool{}
						for _, f := range receipt.Sources {
							src, ok := sourceRows[f.Go]
							wantPkg := "example.test/base"
							if f.Go == "@modules/example.test/middle@v1.0.0/same.go" {
								wantPkg = "example.test/middle"
							}
							if !ok || f.Go == "same.go" || donorSeen[f.Go] || f.Package != wantPkg || f.SHA256 != externalSHA([]byte(src)) {
								t.Fatal("different exact archived donor source receipt", f)
							}
							donorSeen[f.Go] = true
						}
						startupRaw, e := os.ReadFile(filepath.Join(gen, "go2rust-ordinary-archive-stock-actions.json"))
						var startup struct {
							Schema, Root, RustSHA256 string
							EffectiveNativeOrder     []string
							Start, End               int
							Steps                    []typedIRArchivedStartupTraceRow
						}
						if e != nil || json.Unmarshal(startupRaw, &startup) != nil || startup.Schema != "go2rust-ordinary-archive-stock-actions/v1" || startup.Root != "src/main.rs" {
							t.Fatal("actual archive startup trace", e)
						}
						root, e := os.ReadFile(filepath.Join(gen, startup.Root))
						if e != nil || startup.RustSHA256 != externalSHA(root) || startup.Start < 0 || startup.End < startup.Start || startup.End > len(root) {
							t.Fatal("different actual startup root bytes", e)
						}
						rank := map[string]int{}
						for i, p := range startup.EffectiveNativeOrder {
							if _, ok := rank[p]; ok {
								t.Fatal("duplicate native rank owner", p)
							}
							rank[p] = i
						}
						iter, okI := rank["iter"]
						sort, okS := rank["sort"]
						base, okB := rank["example.test/base"]
						if !okI || !okS || !okB || !(iter < sort && sort < base) {
							t.Fatal("different actual sort/iter/donor native order")
						}
						at, prev, actions := startup.Start, -1, 0
						for _, step := range startup.Steps {
							nativeRank, present := rank[step.Owner]
							if !present || step.Start != at || step.End < at || step.End > startup.End || step.NativeIndex <= prev || nativeRank != step.NativeIndex || step.SHA256 != externalSHA(root[step.Start:step.End]) {
								t.Fatal("different actual startup physical span", step)
							}
							at, prev = step.End, step.NativeIndex
							if step.Kind == "stock-action" {
								if step.Owner != "iter" || step.NativeIndex != iter || step.End == step.Start {
									t.Fatal("unexpected stock action", step)
								}
								actions++
							}
						}
						if actions != 1 || at != startup.End {
							t.Fatal("different actual single iter action trace")
						}
					}}
			})
		})
	}
}

// Rejoin a genuinely entered donor method before asking whether the
// dormant proof could be borrowed. Keep the ordinary full refusal
// below as a separate gate. This does not demand a stock sort body.
func typedIRDormantSortAssertEnteredGraph(t *testing.T, middle string, dynamic bool) {
	t.Helper()
	p, s, dep, imported := typedIRDormantSortSourceFixture(t, archiveTestVariation{base: dormantSortReceiverBase, middle: middle, main: dormantSortMain})
	var method *types.Func
	for pkg := range imported {
		record, ok := pkg.Scope().Lookup("Record").(*types.TypeName)
		if !ok {
			t.Fatal("missing actual checked donor Record")
		}
		sel := types.NewMethodSet(types.NewPointer(record.Type())).Lookup(pkg, "Reorder")
		if sel == nil || method != nil {
			t.Fatal("different selected donor receiver method")
		}
		method, _ = sel.Obj().(*types.Func)
	}
	if method == nil || method.Origin() != method {
		t.Fatal("missing actual canonical donor Reorder")
	}
	instances := s.bindings.Graph.byOrigin[method]
	if len(instances) != 1 || p.symbolIDs[method] == 0 {
		t.Fatal("actual selected donor method is not concretely entered")
	}
	id := instances[0]
	symbol := s.bindings.functions[id]
	frame := p.Function(symbol)
	if frame == nil || frame.Instance != id || frame.Symbol != symbol || symbol != p.symbolIDs[method] {
		t.Fatal("different actual entered donor method frame")
	}
	origin, _ := dep.Scope().Lookup("Sort").(*types.Func)
	count := 0
	for _, block := range frame.Blocks[1:] {
		for j, op := range block.Instrs {
			if op.Symbol != 0 && int(op.Symbol) < len(p.Symbols) && p.Symbols[op.Symbol].Object == origin {
				if op.Op != IRCall || op.Instance == 0 || checkTypedIRStockExternalInstance(p, s.bindings, op) != nil {
					t.Fatal("different actual direct canonical sort.Sort in entered donor", j)
				}
				count++
			}
		}
	}
	if count != 1 {
		t.Fatal("missing one actual entered stock Sort operation")
	}
	if dynamic {
		witnessed := false
		for _, d := range s.owner.dynamic {
			if d == nil || !s.owner.boxed[d.ID] {
				continue
			}
			for _, m := range d.Methods {
				if m.Method != nil && m.Method.Origin() == method && s.owner.demanded[m.ID] {
					witnessed = true
				}
			}
		}
		if !witnessed {
			t.Fatal("missing actual boxed and demanded donor method after local graph growth")
		}
	}
	if got, e := prepareTypedIRDormantSortSource(s, dep, imported); e == nil || got != nil ||
		!strings.Contains(e.Error(), "sort contact not in an actual undemanded callable") {
		t.Fatal("actual entered donor method did not hit exact dormant source refusal", e)
	}
	if len(p.Compiler.files) != 0 || s.owner.stock != nil {
		t.Fatal("entered source-only negative emitted or acquired a stock provider")
	}
}

func TestTypedIRDormantSortArchiveActuallyEnteredRefusals(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	archiveTestProfile(t)
	for _, row := range []struct{ name, middle string }{
		{"direct", "package middle\nimport \"example.test/base\"\nfunc Value()int{x:=base.New();x.Reorder();return x.Value()}\n"},
		{"bound-method", "package middle\nimport \"example.test/base\"\nfunc Value()int{x:=base.New();f:=x.Reorder;f();return x.Value()}\n"},
		{"method-expression", "package middle\nimport \"example.test/base\"\nfunc Value()int{x:=base.New();f:=(*base.Record).Reorder;f(x);return x.Value()}\n"},
		{"dynamic-interface", "package middle\nimport \"example.test/base\"\nfunc Value()int{var x interface{Reorder()}=base.New();x.Reorder();return 1}\n"},
	} {
		t.Run(row.name, func(t *testing.T) {
			if row.name == "direct" || row.name == "dynamic-interface" {
				typedIRDormantSortAssertEnteredGraph(t, row.middle, row.name == "dynamic-interface")
			}
			app := archiveTestMakeFixture(t, archiveTestVariation{base: dormantSortReceiverBase, middle: row.middle, main: dormantSortMain})
			p, e := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
			if e != nil || p == nil || p.archiveSource == nil {
				t.Fatal("valid adjacent checked archive source", e)
			}
			q, _, e := typedIRErrorsJoinPrepareOrdinary(p)
			if e == nil && q != nil {
				e = emitTypedIR(p, q)
			}
			if e == nil {
				t.Fatal("actually entered sort operation obtained dormant startup authority")
			}
		})
	}
}
