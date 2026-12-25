package compiler

// Held fixed-artifact native init projection prerequisite. Not a general
// linker reconstruction, archive reader, effect proof, loader or renderer.
// Its inputs must be built/revalidated by the actual complete selected
// source-owner graph, linked native ELF reader and effect-owner receipts.
// No raw manifest-supplied graph or effect ID grants an operation or import.

import (
	"encoding/json"
	"fmt"
	"go/types"
	"reflect"
	"sort"
	"strings"
)

// Stable actual selected source-graph ID, not IRPackageID for stock,
// external, explicit local source-only or implicit native baseline
// owners. Only true generated local source has a nonzero IRPackageID.
type typedIRFixedInitOwnerID uint32

// Actual B source/effect observer receipt for one exact non-emitting
// original source row of a generated-subset owner. This is not a task.
type typedIRFixedInitSubsetUnit struct {
	unit, proofSHA, observerSHA string
}

type typedIRFixedInitOwner struct {
	id            typedIRFixedInitOwnerID
	path          string
	checker       *types.Package // actual canonical checker object when applicable
	local         IRPackageID // actual generated local package, not physical locality
	sourceOnly    bool // actual explicit main-module local source-only owner
	imports       []typedIRFixedInitOwnerID // authenticated direct source graph
	sourceSHA     string // actual selected source/owner receipt
	censusSHA     string // complete independently checked ordered effect-unit census
	effectUnits   []string // ordered IDs from that actual census, not caller selection
	subsetSourceOnly []typedIRFixedInitSubsetUnit // exact source-only subset rows in owner effect order
}

type typedIRFixedInitGraph struct {
	receiptSHA string
	localDisposition *typedIRDependencyCapsuleLocalDisposition // actual bound local checker cut
	subsetUse *typedIRSelectedSubsetUseProof // exact completed v4 actual source/IR/observer proof only
	main, runtime typedIRFixedInitOwnerID
	owners []typedIRFixedInitOwner
}

type typedIRFixedInitPhase uint8

const (
	typedIRFixedInitUnknownPhase typedIRFixedInitPhase = iota
	typedIRFixedInitStatic // separate pre-task pure storage/value materialization
	typedIRFixedInitStaticRead // actual represented static value at checked by-value read, no root action
	typedIRFixedInitTask   // actual linked executable owner task
	typedIRFixedInitLazy   // real effect accounted at its actual operation boundary
	typedIRFixedInitSourceOnly // original source census omission, no runtime-phase claim
)

type typedIRFixedInitDisposition uint8

const (
	typedIRFixedInitUnknownEffect typedIRFixedInitDisposition = iota
	typedIRFixedInitRepresented
	typedIRFixedInitExplicitlyUnrepresented
)

type typedIRFixedInitRef struct {
	owner typedIRFixedInitOwnerID
	unit  string
}

// Unit is an independently authenticated ordered source/effect group.
// It need not be one source initializer per native function, since the
// Go compiler groups and statically elides source actions. Every actual
// unit from the complete owner census must be present exactly once.
type typedIRFixedInitUnit struct {
	id          string
	phase       typedIRFixedInitPhase
	disposition typedIRFixedInitDisposition
	proofSHA    string // actual effect/action/operation source-owner proof
	action      string // actual emitter action identity; NEVER Rust source text
	pureSHA     string // actual pre-task pure materialization or static by-value source-read proof
	nativeTaskGroupSHA string // nonempty only for the exact independently linked omitted native owner task
	observerSHA string // exact scoped unrepresented-effect observer proof
	reason      string // explicit outside-supported-observation reason
	after       []typedIRFixedInitRef // earlier completed represented root effects only
}

type typedIRFixedInitOwnerEffects struct {
	owner          typedIRFixedInitOwnerID
	sourceSHA      string
	censusSHA      string
	noEffectsSHA   string // actual complete source zero-work proof if no units
	task           *typedIRNativeELFTask // independently bound actual complete linked task
	taskCoverageSHA string // actual complete task function/source/effect group proof
	units          []typedIRFixedInitUnit
}

type typedIRFixedInitTaskProjection struct {
	owner        typedIRFixedInitOwnerID
	runtimePhase bool
	task         typedIRNativeELFTask
	units        []typedIRFixedInitRef // represented AND explicitly unrepresented task units
}

type typedIRFixedInitProjection struct {
	graphSHA, nativeReceiptSHA, binarySHA string
	main typedIRFixedInitOwnerID
	static []typedIRFixedInitRef
	staticRead []typedIRFixedInitRef // represented value at actual checked read; not omitted or startup action
	sourceOnly []typedIRFixedInitRef // explicit original source omissions without runtime-phase attribution
	tasks  []typedIRFixedInitTaskProjection // order from actual binary; retains omitted-only task owners
	actions []typedIRFixedInitRef // actual once-only represented root emission order
	lazy []typedIRFixedInitRef
	unrepresented []typedIRFixedInitRef
	noLinkedInvocation []typedIRFixedInitOwnerID // NOT authenticated archive absence
}

type typedIRFixedInitCheckedGraph struct {
	owners map[typedIRFixedInitOwnerID]*typedIRFixedInitOwner
	ordered []typedIRFixedInitOwnerID
	transitive map[typedIRFixedInitOwnerID]map[typedIRFixedInitOwnerID]bool
}

// Structural cross-check of the actual authenticated source graph. A
// separate actual selected-owner receipt must establish completeness,
// canonical external/stock/runtime authorities and original physical source.
func typedIRCheckFixedInitGraph(p *IRProgram, graph *typedIRFixedInitGraph) (*typedIRFixedInitCheckedGraph, error) {
	return typedIRCheckFixedInitGraphWithEffects(p, graph, true)
}

// The actual v4 binder first joins the source graph and real linked
// task owners before it can authenticate effects. This preliminary
// check has no unit/action authority, and cannot be used to project
// startup. Only the entirely unbound actual source graph qualifies.
func typedIRCheckFixedInitSourceGraph(p *IRProgram, graph *typedIRFixedInitGraph) (*typedIRFixedInitCheckedGraph, error) {
	if p == nil || graph == nil || graph.localDisposition == nil ||
		graph.localDisposition.loader == nil || graph.localDisposition.loader.capsulePlan == nil ||
		!graph.localDisposition.loader.capsulePlan.localV4() {
		return nil, fmt.Errorf("missing actual preliminary generated subset source graph")
	}
	for _, owner := range graph.owners {
		if len(owner.effectUnits) != 0 || len(owner.subsetSourceOnly) != 0 || owner.censusSHA != owner.sourceSHA {
			return nil, fmt.Errorf("different unbound actual preliminary subset source census")
		}
	}
	return typedIRCheckFixedInitGraphWithEffects(p, graph, false)
}

func typedIRCheckFixedInitGraphWithEffects(p *IRProgram, graph *typedIRFixedInitGraph, requireEffects bool) (*typedIRFixedInitCheckedGraph, error) {
	if p == nil || graph == nil || !typedIRManualCanonicalDigest(graph.receiptSHA) ||
		p.Entry == 0 || int(p.Entry) >= len(p.Symbols) || len(p.TestRoots) != 0 {
		return nil, fmt.Errorf("missing actual fixed-profile command/source graph")
	}
	d:=graph.localDisposition
	if d!=p.localSourceDisposition {
		return nil, fmt.Errorf("different actual fixed initialization local source disposition")
	}
	if d!=nil {
		if err:=d.revalidate();err!=nil{return nil,err}
		if d.compiler!=p.Compiler{return nil,fmt.Errorf("different actual fixed initialization local checker")}
	}
	if graph.subsetUse != p.selectedSubsetUse {
		return nil, fmt.Errorf("different actual fixed generated subset source observer proof")
	}
	if use := graph.subsetUse; use != nil {
		if d == nil || use.program != p || use.bindings == nil || use.bindings.Program != p ||
			use.partition != p.privateInitializerPartition || use.foreign != p.selectedSourceDispositions {
			return nil, fmt.Errorf("missing actual fixed generated subset canonical source observer")
		}
		if err := use.revalidate(); err != nil { return nil, err }
	}
	out := &typedIRFixedInitCheckedGraph{
		owners: map[typedIRFixedInitOwnerID]*typedIRFixedInitOwner{},
		transitive: map[typedIRFixedInitOwnerID]map[typedIRFixedInitOwnerID]bool{},
	}
	paths := map[string]bool{}
	checkers := map[*types.Package]bool{}
	local := map[IRPackageID]bool{}
	for j := range graph.owners {
		o := &graph.owners[j]
		if o.id == 0 || out.owners[o.id] != nil || o.path == "" || paths[o.path] ||
			!typedIRManualCanonicalDigest(o.sourceSHA) || !typedIRManualCanonicalDigest(o.censusSHA) {
			return nil, fmt.Errorf("different actual fixed initialization source owner")
		}
		if o.checker != nil {
			if checkers[o.checker] || o.checker.Path() != o.path || p.packageIDs[o.checker] != o.local {
				return nil, fmt.Errorf("different actual canonical fixed initialization checker owner")
			}
			checkers[o.checker] = true
		}
		if o.local != 0 {
			if o.checker == nil || int(o.local) >= len(p.Packages) || local[o.local] ||
				p.Packages[o.local].ID != o.local || p.Packages[o.local].Path != o.path ||
				p.SourcePackage(o.local) == nil || p.SourcePackage(o.local).Type != o.checker {
				return nil, fmt.Errorf("different actual local fixed initialization package ID")
			}
			local[o.local] = true
		}
		if d==nil {
			if o.sourceOnly{return nil,fmt.Errorf("local source-only initialization owner without actual checked disposition")}
		} else if _,physicalLocal:=d.roles[o.path];physicalLocal {
			source:=d.checked(o.path)
			if source==nil||source.Type!=o.checker||o.sourceOnly!=d.sourceOnly(o.path)||
				(o.local!=0)!=d.generated(source)||
				(o.local!=0&&p.SourcePackage(o.local)!=source)||
				(o.sourceOnly&&o.local!=0) {
				return nil,fmt.Errorf("different actual checked local initialization source role: %s",o.path)
			}
		} else if o.local!=0||o.sourceOnly {
			return nil,fmt.Errorf("unknown local initialization source owner: %s",o.path)
		}
		if _, err := typedIRNativeInitUniqueStrings(o.effectUnits); err != nil {
			return nil, err
		}
		isSubset := d != nil && d.roles[o.path] == typedIRDependencyCapsuleGeneratedSubset
		if isSubset {
			use := graph.subsetUse
			if o.local == 0 || o.sourceOnly || use == nil || !use.coversOwner(p.SourcePackage(o.local)) ||
				d.loader == nil || d.loader.capsulePlan == nil || d.loader.capsulePlan.localDisposition != d ||
				!d.loader.capsulePlan.localV4() {
				return nil, fmt.Errorf("missing actual generated subset local source effect authority")
			}
			spec := d.loader.capsulePlan.localSubsetSpecs()[o.path]
			if spec == nil || spec.ForeignSource == nil {
				return nil, fmt.Errorf("missing exact generated subset source effect declaration")
			}
			// Structural source-row count only: actual private original
			// initializer rows and explicit assembly/declaration/directive
			// metadata. No native task count or completion is inferred.
			if requireEffects {
				count := len(spec.PrivateInitializers) + len(spec.ForeignSource.AssemblyFiles) + 2*len(spec.ForeignSource.BodylessFunctions)
				if count == 0 || len(o.subsetSourceOnly) != count {
					return nil, fmt.Errorf("incomplete actual generated subset source-only effect receipt")
				}
				order := map[string]int{}
				for i, unit := range o.effectUnits { order[unit] = i+1 }
				previous := 0
				for _, unit := range o.subsetSourceOnly {
					at := order[unit.unit]
					if at <= previous || !typedIRManualCanonicalDigest(unit.proofSHA) ||
						!typedIRManualCanonicalDigest(unit.observerSHA) {
						return nil, fmt.Errorf("different ordered generated subset source-only effect receipt")
					}
					previous = at
				}
			}
		} else if len(o.subsetSourceOnly) != 0 {
			return nil, fmt.Errorf("unexpected source-only effect receipt on an ordinary generated or omitted owner")
		}
		out.owners[o.id], paths[o.path] = o, true
		out.ordered = append(out.ordered, o.id)
	}
	if len(local) != len(p.Packages)-1 {
		return nil, fmt.Errorf("incomplete actual local source owner census")
	}
	if d!=nil {
		for path:=range d.roles {
			if !paths[path]{return nil,fmt.Errorf("missing actual selected local initialization source owner: %s",path)}
		}
	}
	// Both generated and explicit source-only ordinary local checkers
	// have the actual direct import objects. Do not use independent
	// export package imports or infer source absence from a zero IR ID.
	for _, o := range out.owners {
		if o.local == 0 && !o.sourceOnly {
			continue
		}
		actual := o.checker.Imports()
		if len(actual) != len(o.imports) {
			return nil, fmt.Errorf("different actual local direct source imports")
		}
		byChecker := map[*types.Package]bool{}
		for _, id := range o.imports {
			dep := out.owners[id]
			if dep == nil || dep.checker == nil || byChecker[dep.checker] {
				return nil, fmt.Errorf("different actual local source import owner")
			}
			byChecker[dep.checker] = true
		}
		for _, dep := range actual {
			if dep == nil || !byChecker[dep] {
				return nil, fmt.Errorf("different actual local checked direct import identity")
			}
			delete(byChecker, dep)
		}
	}
	main, runtime := out.owners[graph.main], out.owners[graph.runtime]
	if main == nil || runtime == nil || main == runtime || main.local == 0 ||
		main.checker.Name() != "main" || p.Symbols[p.Entry].Package != main.local ||
		runtime.path != "runtime" || runtime.local != 0 {
		return nil, fmt.Errorf("different actual fixed-profile source roots")
	}
	sort.Slice(out.ordered, func(i, j int) bool { return out.ordered[i] < out.ordered[j] })
	visiting := map[typedIRFixedInitOwnerID]bool{}
	var collect func(typedIRFixedInitOwnerID) (map[typedIRFixedInitOwnerID]bool, error)
	collect = func(id typedIRFixedInitOwnerID) (map[typedIRFixedInitOwnerID]bool, error) {
		if prior := out.transitive[id]; prior != nil {
			return prior, nil
		}
		o := out.owners[id]
		if o == nil || visiting[id] {
			return nil, fmt.Errorf("unresolved or cyclic actual fixed source dependency")
		}
		visiting[id] = true
		all, direct := map[typedIRFixedInitOwnerID]bool{}, map[typedIRFixedInitOwnerID]bool{}
		for _, dep := range o.imports {
			if dep == id || direct[dep] {
				return nil, fmt.Errorf("duplicate actual fixed source dependency")
			}
			direct[dep], all[dep] = true, true
			children, err := collect(dep)
			if err != nil {
				return nil, err
			}
			for child := range children {
				all[child] = true
			}
		}
		delete(visiting, id)
		out.transitive[id] = all
		return all, nil
	}
	if _, err := collect(graph.main); err != nil {
		return nil, err
	}
	if _, err := collect(graph.runtime); err != nil {
		return nil, err
	}
	for _, id := range out.ordered {
		if id != graph.main && id != graph.runtime &&
			!out.transitive[graph.main][id] && !out.transitive[graph.runtime][id] {
			return nil, fmt.Errorf("unexpected fixed-profile source/launch owner")
		}
	}
	return out, nil
}

// The linked artifact already contains the actual native execution arrays.
// Do NOT re-sort all source packages, invent edge-only records, or infer a
// no-task archive claim from a missing linked invocation in this profile.
func typedIRFixedInitLinkedTasks(graph *typedIRFixedInitGraph, checked *typedIRFixedInitCheckedGraph,
	native *typedIRNativeELFInitEvidence) ([]typedIRFixedInitTaskProjection, map[typedIRFixedInitOwnerID]typedIRNativeELFTask, error) {
	bySymbol := map[string]typedIRFixedInitOwnerID{}
	for _, id := range checked.ordered {
		o := checked.owners[id]
		symbol := typedIRNativeInitExpectedSymbol(o.path, checked.owners[graph.main].path)
		if bySymbol[symbol] != 0 {
			return nil, nil, fmt.Errorf("ambiguous actual native task/source owner")
		}
		bySymbol[symbol] = id
	}
	byOwner := map[typedIRFixedInitOwnerID]typedIRNativeELFTask{}
	byAddress := map[uint64]typedIRFixedInitOwnerID{}
	ordinal := map[typedIRFixedInitOwnerID]int{}
	order := []typedIRFixedInitTaskProjection{}
	for phase, list := range []typedIRNativeELFList{native.Runtime, native.Main} {
		if list.Tasks == nil || list.Len != uint64(len(list.Tasks)) || list.Cap != list.Len {
			return nil, nil, fmt.Errorf("different actual observed native linked init list")
		}
		seen := map[typedIRFixedInitOwnerID]bool{}
		for _, task := range list.Tasks {
			id := bySymbol[task.Symbol]
			if id == 0 || seen[id] || task.Record.Address == 0 ||
				task.State != 0 || task.Nfns == 0 || uint64(task.Nfns) != uint64(len(task.Functions)) ||
				task.Record.Size != 8+8*uint64(task.Nfns) ||
				!typedIRManualCanonicalDigest(task.Record.SHA256) {
				return nil, nil, fmt.Errorf("different actual linked executable task owner")
			}
			seen[id] = true
			if prior, exists := byOwner[id]; exists {
				if !reflect.DeepEqual(prior, task) || byAddress[task.Record.Address] != id {
					return nil, nil, fmt.Errorf("different actual repeated native task identity")
				}
				continue // runtime already completed this actual task
			}
			if byAddress[task.Record.Address] != 0 {
				return nil, nil, fmt.Errorf("aliased actual native task owners")
			}
			task.Functions = append([]typedIRNativeELFFunctionPC(nil), task.Functions...)
			byOwner[id], byAddress[task.Record.Address] = task, id
			ordinal[id] = len(order)
			order = append(order, typedIRFixedInitTaskProjection{
				owner: id, runtimePhase: phase == 0, task: task, units: []typedIRFixedInitRef{},
			})
		}
	}
	for id, now := range ordinal {
		for dep := range checked.transitive[id] {
			if before, exists := ordinal[dep]; exists && before >= now {
				return nil, nil, fmt.Errorf("linked init order disagrees with actual selected source dependency")
			}
		}
	}
	return order, byOwner, nil
}

// Bind a native omission group to the same independently authenticated
// complete linked record, the actual owner/source receipt and the native
// artifact. Do not infer an executable source-row phase from this group.
// The observer/effect and complete census proofs remain separate and are
// established by the actual owner transaction; this digest avoids a
// circular dependency on the eventual unit census.
func typedIRFixedInitNativeTaskGroupSHA(o *typedIRFixedInitOwner, task *typedIRNativeELFTask,
	nativeReceiptSHA, binarySHA string) (string, error) {
	if o == nil || o.local != 0 || o.path == "" || task == nil ||
		!typedIRManualCanonicalDigest(o.sourceSHA) ||
		!typedIRManualCanonicalDigest(nativeReceiptSHA) || !typedIRManualCanonicalDigest(binarySHA) {
		return "", fmt.Errorf("missing actual nonlocal native omission group owner")
	}
	// An explicit local source-only owner has no generated IR ID, but
	// must retain its actual canonical checker identity. The complete
	// selected role is revalidated in the graph before projection.
	if o.sourceOnly&&(o.checker==nil||o.checker.Path()!=o.path) {
		return "",fmt.Errorf("missing actual local source-only native omission group owner")
	}
	raw, err := json.Marshal(struct {
		Domain, Path, SourceSHA, NativeReceiptSHA, BinarySHA string
		Task *typedIRNativeELFTask
	}{"go2rust-fixed-linked-native-omission-group/v1", o.path, o.sourceSHA, nativeReceiptSHA, binarySHA, task})
	if err != nil {
		return "", err
	}
	return typedIRNativeELFDigest(raw), nil
}

// Only represented pre-task/root units enter actions. The actual effect
// group source order, trusted scoped omitted-effect proof, static
// materialization purity and lazy operation binding must be checked by
// the independent owner transaction BEFORE passing this structural input.
// The static order is separately authenticated, never called native task order.
func typedIRPlanFixedLinkedInit(p *IRProgram, graph *typedIRFixedInitGraph,
	native *typedIRNativeELFInitEvidence, nativeReceiptSHA, actualBinarySHA string,
	effects []typedIRFixedInitOwnerEffects, staticOrder []typedIRFixedInitRef) (*typedIRFixedInitProjection, error) {
	checked, err := typedIRCheckFixedInitGraph(p, graph)
	if err != nil {
		return nil, err
	}
	if native == nil || native.BinaryBytes <= 0 || native.GoVersion != "go1.26.3" ||
		native.BuildPath != checked.owners[graph.main].path ||
		!typedIRManualCanonicalDigest(nativeReceiptSHA) ||
		!typedIRManualCanonicalDigest(actualBinarySHA) || native.BinarySHA256 != actualBinarySHA {
		return nil, fmt.Errorf("missing same authenticated native linked init artifact")
	}
	tasks, byOwner, err := typedIRFixedInitLinkedTasks(graph, checked, native)
	if err != nil {
		return nil, err
	}
	out := &typedIRFixedInitProjection{
		graphSHA: graph.receiptSHA, nativeReceiptSHA: nativeReceiptSHA, binarySHA: actualBinarySHA,
		main: graph.main, tasks: tasks, static: []typedIRFixedInitRef{}, staticRead: []typedIRFixedInitRef{}, sourceOnly: []typedIRFixedInitRef{}, actions: []typedIRFixedInitRef{},
		lazy: []typedIRFixedInitRef{}, unrepresented: []typedIRFixedInitRef{}, noLinkedInvocation: []typedIRFixedInitOwnerID{},
	}
	effectOwners := map[typedIRFixedInitOwnerID]*typedIRFixedInitOwnerEffects{}
	units := map[typedIRFixedInitRef]*typedIRFixedInitUnit{}
	indices := map[typedIRFixedInitRef]int{}
	actions := map[string]bool{}
	for j := range effects {
		e := &effects[j]
		o := checked.owners[e.owner]
		if o == nil || effectOwners[e.owner] != nil || e.sourceSHA != o.sourceSHA ||
			e.censusSHA != o.censusSHA || len(e.units) != len(o.effectUnits) {
			return nil, fmt.Errorf("different actual complete fixed source/effect census")
		}
		effectOwners[e.owner] = e
		if task, invoked := byOwner[e.owner]; invoked {
			if e.task == nil || !reflect.DeepEqual(*e.task, task) ||
				!typedIRManualCanonicalDigest(e.taskCoverageSHA) {
				return nil, fmt.Errorf("missing complete actual native task source/effect binding")
			}
		} else if e.task != nil || e.taskCoverageSHA != "" {
			return nil, fmt.Errorf("unlinked owner claims executable native task")
		}
		taskUnits, nativeOmissionGroups := 0, 0
		subsetRemaining := map[string]typedIRFixedInitSubsetUnit{}
		for _, unit := range o.subsetSourceOnly { subsetRemaining[unit.unit] = unit }
		for i := range e.units {
			u := &e.units[i]
			if u.id != o.effectUnits[i] || !typedIRManualCanonicalDigest(u.proofSHA) ||
				(u.phase != typedIRFixedInitStatic && u.phase != typedIRFixedInitStaticRead && u.phase != typedIRFixedInitTask && u.phase != typedIRFixedInitLazy && u.phase != typedIRFixedInitSourceOnly) {
				return nil, fmt.Errorf("different actual checked source effect unit")
			}
			// The only allowed generated local source-only rows are
			// the exact actual B effect/observer receipts already
			// authorized by the same complete E no-observer graph.
			subset, isSubsetSourceOnly := subsetRemaining[u.id]
			if isSubsetSourceOnly {
				if u.phase != typedIRFixedInitSourceOnly || u.disposition != typedIRFixedInitExplicitlyUnrepresented ||
					u.proofSHA != subset.proofSHA || u.observerSHA != subset.observerSHA {
					return nil, fmt.Errorf("different actual generated subset non-emitting effect")
				}
				delete(subsetRemaining, u.id)
			}
			ref := typedIRFixedInitRef{e.owner, u.id}
			units[ref], indices[ref] = u, i
			if u.phase == typedIRFixedInitTask {
				taskUnits++
			}
			switch u.disposition {
			case typedIRFixedInitRepresented:
				if u.phase == typedIRFixedInitSourceOnly || u.nativeTaskGroupSHA != "" || u.observerSHA != "" || u.reason != "" {
					return nil, fmt.Errorf("represented effect has unrepresented-source role")
				}
				if u.phase == typedIRFixedInitStaticRead {
					if u.action != "" || !typedIRManualCanonicalDigest(u.pureSHA) || len(u.after) != 0 {
						return nil, fmt.Errorf("missing actual pure static by-value read representation")
					}
				} else if u.phase == typedIRFixedInitLazy {
					if u.action != "" || u.pureSHA != "" || len(u.after) != 0 {
						return nil, fmt.Errorf("lazy operation is not a completed root action")
					}
				} else {
					if strings.TrimSpace(u.action) == "" || actions[u.action] ||
						(u.phase == typedIRFixedInitStatic && !typedIRManualCanonicalDigest(u.pureSHA)) ||
						(u.phase == typedIRFixedInitTask && u.pureSHA != "") {
						return nil, fmt.Errorf("missing unique actual represented root action proof")
					}
					actions[u.action] = true
				}
			case typedIRFixedInitExplicitlyUnrepresented:
				if u.phase == typedIRFixedInitStaticRead || (u.phase == typedIRFixedInitSourceOnly && o.local != 0 && !isSubsetSourceOnly) ||
					u.action != "" || u.pureSHA != "" || len(u.after) != 0 ||
					strings.TrimSpace(u.reason) == "" || !typedIRManualCanonicalDigest(u.observerSHA) {
					return nil, fmt.Errorf("unrepresented effect lacks explicit scoped observer proof")
				}
				if u.phase == typedIRFixedInitTask {
					// A source declaration is not evidence of a native
					// executable phase. Only the actual linked task
					// group can account for an omitted owner invocation.
					digest, err := typedIRFixedInitNativeTaskGroupSHA(o, e.task, nativeReceiptSHA, actualBinarySHA)
					if err != nil || u.nativeTaskGroupSHA != digest || u.id != "native-linked-task-group:"+digest {
						if o.sourceOnly{return nil,fmt.Errorf("unrepresented task is not an actual linked local source-only omission group")}
						return nil, fmt.Errorf("unrepresented task is not an actual linked nonlocal omission group")
					}
					nativeOmissionGroups++
				} else if u.nativeTaskGroupSHA != "" {
					return nil, fmt.Errorf("non-task source effect claims linked native omission group")
				}
			default:
				return nil, fmt.Errorf("unowned actual fixed initialization effect")
			}
		}
		if len(subsetRemaining) != 0 {
			return nil, fmt.Errorf("missing actual generated subset source-only effect unit")
		}
		_, invoked := byOwner[e.owner]
		if invoked != (taskUnits != 0) ||
			(nativeOmissionGroups != 0 && (nativeOmissionGroups != 1 || taskUnits != 1)) {
			return nil, fmt.Errorf("different actual linked task effect inventory")
		}
		if (len(e.units) == 0 && !typedIRManualCanonicalDigest(e.noEffectsSHA)) ||
			(len(e.units) != 0 && e.noEffectsSHA != "") {
			return nil, fmt.Errorf("missing or inconsistent actual zero-work source proof")
		}
	}
	if len(effectOwners) != len(checked.owners) {
		return nil, fmt.Errorf("incomplete actual fixed initialization effect owner coverage")
	}

	completed := map[typedIRFixedInitRef]bool{}
	emit := func(ref typedIRFixedInitRef, phase typedIRFixedInitPhase) error {
		u := units[ref]
		if u == nil || completed[ref] || u.phase != phase || u.disposition != typedIRFixedInitRepresented {
			return fmt.Errorf("duplicate or unowned actual represented initialization action")
		}
		seen := map[typedIRFixedInitRef]bool{}
		for _, before := range u.after {
			if seen[before] || !completed[before] ||
				(before.owner != ref.owner && !checked.transitive[ref.owner][before.owner]) {
				return fmt.Errorf("actual effect prerequisite is not a represented earlier source dependency")
			}
			seen[before] = true
		}
		completed[ref] = true
		out.actions = append(out.actions, ref)
		return nil
	}
	// Pre-task roots have their own actual pure-static proof and order,
	// and cannot satisfy a runtime prerequisite with an omitted/lazy effect.
	lastStatic := map[typedIRFixedInitOwnerID]int{}
	for _, ref := range staticOrder {
		if prior, exists := lastStatic[ref.owner]; exists && indices[ref] <= prior {
			return nil, fmt.Errorf("different actual static source-owner action order")
		}
		if err := emit(ref, typedIRFixedInitStatic); err != nil {
			return nil, err
		}
		lastStatic[ref.owner] = indices[ref]
		out.static = append(out.static, ref)
	}
	for _, id := range checked.ordered {
		if _, invoked := byOwner[id]; !invoked {
			out.noLinkedInvocation = append(out.noLinkedInvocation, id)
		}
		e := effectOwners[id]
		for _, u := range e.units {
			ref := typedIRFixedInitRef{id, u.id}
			if u.disposition == typedIRFixedInitExplicitlyUnrepresented {
				out.unrepresented = append(out.unrepresented, ref)
				if u.phase == typedIRFixedInitSourceOnly {
					out.sourceOnly = append(out.sourceOnly, ref)
				}
			} else if u.phase == typedIRFixedInitStaticRead {
				out.staticRead = append(out.staticRead, ref)
			} else if u.phase == typedIRFixedInitLazy {
				out.lazy = append(out.lazy, ref)
			} else if u.phase == typedIRFixedInitStatic && !completed[ref] {
				return nil, fmt.Errorf("missing actual represented pre-task static effect")
			}
		}
	}
	for j := range out.tasks {
		step := &out.tasks[j]
		e := effectOwners[step.owner]
		for _, u := range e.units {
			if u.phase != typedIRFixedInitTask {
				continue
			}
			ref := typedIRFixedInitRef{step.owner, u.id}
			step.units = append(step.units, ref)
			if u.disposition == typedIRFixedInitRepresented {
				if err := emit(ref, typedIRFixedInitTask); err != nil {
					return nil, err
				}
			}
		}
	}
	if len(completed) != len(actions) {
		return nil, fmt.Errorf("missing required actual represented fixed startup action")
	}
	return out, nil
}
