package compiler

// Held local startup action binding for the future explicit fixed
// native-artifact dependency capsule. Construct actual local source
// function groups from the final verified program, never a guessed
// native function count or package-shaped Rust startup statement.
// Native task/source-effect coverage remains a separate actual owner
// transaction, deliberately without a default implementation here.

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"strconv"
)

type typedIRFixedLocalInitGroup struct {
	source   *Package
	symbol   IRSymbolID
	function *IRFunction
	instance *typedIRInstance
	rows     []*types.Initializer // represented original InitOrder rows, synthetic owner only
	ordinals []int // actual full original InitOrder indices, never compacted
	omitted  []*typedIRSelectedPrivateInitializerReceipt // exact non-emitting original rows, separate source metadata
	spans    []IRSpan
	decl     *ast.FuncDecl // actual explicit init declaration, if any
}

func (a typedIRFixedLocalInitGroup) same(b typedIRFixedLocalInitGroup) bool {
	if a.source != b.source || a.symbol != b.symbol || a.function != b.function ||
		a.instance != b.instance || a.decl != b.decl ||
		len(a.rows) != len(b.rows) || len(a.ordinals) != len(b.ordinals) ||
		len(a.omitted) != len(b.omitted) || len(a.spans) != len(b.spans) {
		return false
	}
	for i := range a.rows {
		if a.rows[i] != b.rows[i] {
			return false
		}
	}
	for i := range a.ordinals {
		if a.ordinals[i] != b.ordinals[i] { return false }
	}
	for i := range a.omitted {
		if a.omitted[i] != b.omitted[i] { return false }
	}
	for i := range a.spans {
		if a.spans[i] != b.spans[i] {
			return false
		}
	}
	return true
}

type typedIRFixedLocalInitGroupCoverage struct {
	group typedIRFixedLocalInitGroup
	unit  string // actual independently source/effect-checked unit ID
}

// The actual future selected owner/effect authority must independently
// bind complete original source and actual linked task function coverage,
// including source rows folded/combined by gc or pure static materialization,
// and each unit's proof, observer policy and earlier effect prerequisites.
// No caller-supplied native task label, count, checksum or source guess
// creates such authority. Every original local initializer function group
// remains represented; it cannot be dropped as a private external effect.
type typedIRFixedLocalInitCoverage struct {
	program          *IRProgram
	bindings         *typedIRInstanceBindings
	owner            *typedIRFixedInitOwner
	source           *Package
	task             *typedIRNativeELFTask
	sourceSHA        string
	censusSHA        string
	taskCoverageSHA  string
	noEffectsSHA     string
	groups           []typedIRFixedLocalInitGroupCoverage
	units            []typedIRFixedInitUnit // action fields empty; binder assigns real local actions only
}

type typedIRFixedLocalInitScopeAuthority interface {
	checkedFixedLocalInit(*IRProgram, *typedIRInstanceBindings, *typedIRFixedInitOwner,
		*typedIRNativeELFTask, []typedIRFixedLocalInitGroup) (*typedIRFixedLocalInitCoverage, error)
}

func typedIRFixedLocalInitFunction(p *IRProgram, b *typedIRInstanceBindings, source *Package,
	symbol IRSymbolID, instance *typedIRInstance) (*IRFunction, error) {
	if symbol == 0 || int(symbol) >= len(p.Symbols) || instance == nil ||
		instance.Package != source || instance.External || len(instance.Args) != 0 ||
		b.Graph.Instance(instance.ID) != instance || b.functions[instance.ID] != symbol {
		return nil, fmt.Errorf("different actual local startup instance/symbol")
	}
	f := p.Function(symbol)
	s := p.Symbols[symbol]
	packageID := p.packageIDs[source.Type]
	if f == nil || f.Symbol != symbol || f.Instance != instance.ID ||
		f.Package != packageID || f.Closure != 0 || f.Receiver != 0 ||
		len(f.Params) != 0 || len(f.Results) != 0 || len(f.Captures) != 0 ||
		s.ID != symbol || s.Kind != IRSymbolFunc || s.Package != packageID ||
		s.External || f.Signature != s.Type || f.Signature == 0 ||
		int(f.Signature) >= len(p.Types) || f.ManualAdapter != 0 {
		return nil, fmt.Errorf("different actual local startup callable ABI")
	}
	sig, _ := p.Types[f.Signature].Go.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() ||
		typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 ||
		sig.Params().Len() != 0 || sig.Results().Len() != 0 {
		return nil, fmt.Errorf("different actual local noarg startup signature")
	}
	return f, nil
}

// Reconcile actual graph synthetic InitOwner and original explicit init
// declarations with the exact lowered local package slots. Inspection is
// non-mutating: do not call FunctionSymbol or intern missing instances.
func typedIRFixedLocalInitGroups(p *IRProgram, b *typedIRInstanceBindings,
	owner *typedIRFixedInitOwner) (*Package, []typedIRFixedLocalInitGroup, error) {
	if p == nil || b == nil || b.Program != p || b.Graph == nil ||
		owner == nil || owner.id == 0 || owner.local == 0 ||
		int(owner.local) >= len(p.Packages) || owner.checker == nil ||
		p.packageIDs[owner.checker] != owner.local {
		return nil, nil, fmt.Errorf("missing actual fixed local startup owner")
	}
	row := &p.Packages[owner.local]
	source := p.SourcePackage(owner.local)
	if row.ID != owner.local || source == nil || source != row.Source ||
		source.Type != owner.checker || source.Type.Path() != owner.path ||
		row.Path != owner.path || source.Info == nil ||
		b.Graph.packages[source.Type] != source || len(row.Files) != len(source.Files) ||
		len(row.InitOrder) != len(source.Info.InitOrder) {
		return nil, nil, fmt.Errorf("different actual checked local startup package")
	}
	// The original source checker and IR package keep the entire
	// original initializer census. Only a bound generated-subset owner
	// with the completed actual no-entry/no-observer proof may supply
	// non-emitting rows to this represented startup group.
	var selected *typedIRSelectedPrivateInitializerOwner
	if p.privateInitializerPartition != nil {
		selected = p.privateInitializerPartition.owners[owner.path]
	}
	isSubset := p.localSourceDisposition != nil && p.localSourceDisposition.roles[owner.path] == typedIRDependencyCapsuleGeneratedSubset
	if isSubset {
		use := p.selectedSubsetUse
		if use == nil || use.program != p || use.bindings != b ||
			use.partition != p.privateInitializerPartition || use.foreign != p.selectedSourceDispositions ||
			!use.coversOwner(source) {
			return nil, nil, fmt.Errorf("missing actual generated subset initializer no-observer proof")
		}
		if err := use.revalidate(); err != nil { return nil, nil, err }
		if selected != nil && (selected.pkg != source || selected.info != source.Info ||
			selected.checked != source.Type || len(selected.initializers) != len(row.InitOrder)) {
			return nil, nil, fmt.Errorf("different actual checked private initializer partition owner")
		}
	} else if selected != nil {
		return nil, nil, fmt.Errorf("private initializer partition attached to an ordinary local source owner")
	}
	physical := map[*ast.File]IRFileID{}
	for i, file := range source.Files {
		fid := row.Files[i]
		if file == nil || fid == 0 || int(fid) >= len(p.Files) ||
			physical[file] != 0 || p.fileIDs[file] != fid ||
			p.Files[fid].ID != fid || p.Files[fid].Package != owner.local ||
			p.Files[fid].AST != file || p.Files[fid].Source == nil {
			return nil, nil, fmt.Errorf("different actual physical local startup file order")
		}
		physical[file] = fid
	}
	validSpan := func(span IRSpan) bool {
		return span.File != 0 && int(span.File) < len(p.Files) &&
			p.Files[span.File].Package == owner.local &&
			physical[p.Files[span.File].AST] == span.File &&
			span.Start >= 0 && span.End > span.Start && span.End <= len(p.Files[span.File].Source)
	}
	groups := []typedIRFixedLocalInitGroup{}
	seen := map[IRSymbolID]bool{}
	synthetic := b.Graph.initOwners[source.Type]
	if len(row.InitOrder) == 0 {
		if synthetic != 0 || row.InitFunction != 0 {
			return nil, nil, fmt.Errorf("unexpected synthetic local startup owner")
		}
	} else {
		if synthetic == 0 || row.InitFunction == 0 {
			return nil, nil, fmt.Errorf("missing actual local package InitOrder owner")
		}
		inst := b.Graph.Instance(synthetic)
		f, err := typedIRFixedLocalInitFunction(p, b, source, row.InitFunction, inst)
		if err != nil {
			return nil, nil, err
		}
		if !inst.InitOwner || inst.Origin != nil || inst.Signature != nil || inst.Decl != nil ||
			!f.InitOwner || f.Decl != nil || f.Body != nil || p.Symbols[f.Symbol].Object != nil {
			return nil, nil, fmt.Errorf("different actual synthetic local initializer source owner")
		}
		g := typedIRFixedLocalInitGroup{source: source, symbol: f.Symbol,
			function: f, instance: inst, rows: []*types.Initializer{}, ordinals: []int{}, spans: []IRSpan{}}
		for j, init := range row.InitOrder {
			if init == nil || init != source.Info.InitOrder[j] || init.Rhs == nil || len(init.Lhs) == 0 {
				return nil, nil, fmt.Errorf("different actual ordered local initializer row")
			}
			for _, lhs := range init.Lhs {
				if lhs == nil || lhs.Pkg() != source.Type {
					return nil, nil, fmt.Errorf("different actual local initializer destination")
				}
			}
			span := p.SpanNode(init.Rhs)
			if !validSpan(span) || (j == 0 && f.File != span.File) {
				return nil, nil, fmt.Errorf("missing actual physical initializer RHS")
			}
			if selected != nil {
				original := selected.initializers[j]
				if original.ordinal != j || original.initializer != init {
					return nil, nil, fmt.Errorf("different actual original selected initializer ordinal")
				}
				if original.omitted != nil {
					omitted := original.omitted
					if omitted.pkg != source || omitted.initializer != init || omitted.ordinal != j ||
						!p.privateInitializerPartition.omitsInitializer(source, init, j) ||
						!p.selectedSubsetUse.omitsInitializer(source, init, j) {
						return nil, nil, fmt.Errorf("missing actual non-emitting original initializer source proof")
					}
					g.omitted = append(g.omitted, omitted)
					continue
				}
			}
			if p.privateInitializerPartition != nil && p.privateInitializerPartition.omitsInitializer(source, init, j) {
				return nil, nil, fmt.Errorf("different actual represented original initializer row")
			}
			g.rows, g.spans = append(g.rows, init), append(g.spans, span)
			g.ordinals = append(g.ordinals, j)
		}
		if len(g.rows) == 0 || len(g.rows) != len(g.ordinals) || len(g.rows) != len(g.spans) ||
			len(g.rows)+len(g.omitted) != len(row.InitOrder) {
			return nil, nil, fmt.Errorf("different complete actual represented/omitted original initializer partition")
		}
		groups = append(groups, g)
		seen[f.Symbol] = true
	}
	explicit := 0
	for _, file := range source.Files {
		for _, node := range file.Decls {
			decl, ok := node.(*ast.FuncDecl)
			if !ok || decl.Recv != nil || decl.Name == nil || decl.Name.Name != "init" {
				continue
			}
			origin, _ := source.Info.Defs[decl.Name].(*types.Func)
			if decl.Body == nil || origin == nil || origin.Name() != "init" ||
				origin.Pkg() != source.Type || origin.Origin() != origin ||
				explicit >= len(row.InitFuncs) {
				return nil, nil, fmt.Errorf("different actual original explicit init declaration")
			}
			ownerDecl, exists := b.Graph.decls[origin]
			id, concrete := b.Graph.concreteOrigin(origin, nil)
			if !exists || ownerDecl.p != source || ownerDecl.decl != decl || !concrete {
				return nil, nil, fmt.Errorf("missing actual original explicit init instance")
			}
			inst := b.Graph.Instance(id)
			symbol := row.InitFuncs[explicit]
			explicit++
			f, err := typedIRFixedLocalInitFunction(p, b, source, symbol, inst)
			if err != nil {
				return nil, nil, err
			}
			if seen[symbol] || inst.InitOwner || inst.Origin != origin ||
				inst.Decl != decl || inst.Signature == nil || !types.Identical(inst.Signature, origin.Type()) ||
				f.InitOwner || f.Decl != decl || f.Body != decl.Body || f.File != physical[file] ||
				p.Symbols[symbol].Object != origin {
				return nil, nil, fmt.Errorf("different actual explicit local init root")
			}
			span := p.SpanNode(decl)
			if !validSpan(span) || span.File != f.File {
				return nil, nil, fmt.Errorf("missing physical explicit local init source")
			}
			seen[symbol] = true
			groups = append(groups, typedIRFixedLocalInitGroup{source: source, symbol: symbol,
				function: f, instance: inst, decl: decl, spans: []IRSpan{span}})
		}
	}
	if explicit != len(row.InitFuncs) {
		return nil, nil, fmt.Errorf("different complete actual local explicit init order")
	}
	for _, f := range p.Functions {
		if f != nil && f.Package == owner.local && f.InitOwner && !seen[f.Symbol] {
			return nil, nil, fmt.Errorf("unowned synthetic local startup function")
		}
	}
	return source, groups, nil
}

func typedIRFixedLocalInitGroupCopy(g typedIRFixedLocalInitGroup) typedIRFixedLocalInitGroup {
	g.rows = append([]*types.Initializer(nil), g.rows...)
	g.ordinals = append([]int(nil), g.ordinals...)
	g.omitted = append([]*typedIRSelectedPrivateInitializerReceipt(nil), g.omitted...)
	g.spans = append([]IRSpan(nil), g.spans...)
	return g
}

// Called after the ordinary final shared verification/selected capsule
// provider transaction, never recursively from verifyTypedIR. Recheck
// that existing common/manual validation and the actual source/Graph
// owner proof remain true. The returned map binds only real local
// function symbols; F's common projected writer uses e.symbol exactly
// once per represented action, not a hand-supplied Rust expression.
func prepareTypedIRFixedLocalInitEffects(p *IRProgram, b *typedIRInstanceBindings,
	owner *typedIRFixedInitOwner, task *typedIRNativeELFTask,
	a typedIRFixedLocalInitScopeAuthority) (*typedIRFixedInitOwnerEffects, map[typedIRFixedInitRef][]IRSymbolID, error) {
	if a == nil || reflect.ValueOf(a).Kind() != reflect.Ptr || reflect.ValueOf(a).IsNil() {
		return nil, nil, fmt.Errorf("missing actual fixed local init scope authority")
	}
	if err := verifyTypedIR(p); err != nil {
		return nil, nil, err
	}
	if p.Entry == 0 || int(p.Entry) >= len(p.Symbols) || len(p.TestRoots) != 0 {
		return nil, nil, fmt.Errorf("missing actual fixed-profile ordinary command")
	}
	entryPackage := p.Symbols[p.Entry].Package
	if entryPackage == 0 || int(entryPackage) >= len(p.Packages) {
		return nil, nil, fmt.Errorf("missing actual fixed-profile entry source owner")
	}
	source, groups, err := typedIRFixedLocalInitGroups(p, b, owner)
	if err != nil {
		return nil, nil, err
	}
	if task != nil {
		if len(groups) == 0 || task.Symbol != typedIRNativeInitExpectedSymbol(owner.path, p.Packages[entryPackage].Path) ||
			task.State != 0 || task.Nfns == 0 || uint64(task.Nfns) != uint64(len(task.Functions)) ||
			task.Record.Size != 8+8*uint64(task.Nfns) || !typedIRManualCanonicalDigest(task.Record.SHA256) {
			return nil, nil, fmt.Errorf("different actual linked local initializer task owner")
		}
	}
	offered := make([]typedIRFixedLocalInitGroup, len(groups))
	for i, g := range groups {
		offered[i] = typedIRFixedLocalInitGroupCopy(g)
	}
	scope, err := a.checkedFixedLocalInit(p, b, owner, task, offered)
	if err != nil {
		return nil, nil, err
	}
	if scope == nil || scope.program != p || scope.bindings != b || scope.owner != owner ||
		scope.source != source || !reflect.DeepEqual(scope.task, task) ||
		scope.sourceSHA != owner.sourceSHA || scope.censusSHA != owner.censusSHA ||
		!typedIRManualCanonicalDigest(scope.sourceSHA) || !typedIRManualCanonicalDigest(scope.censusSHA) ||
		len(scope.groups) != len(groups) || len(scope.units) != len(owner.effectUnits) ||
		(task != nil && !typedIRManualCanonicalDigest(scope.taskCoverageSHA)) ||
		(task == nil && scope.taskCoverageSHA != "") {
		return nil, nil, fmt.Errorf("different actual complete local startup scope")
	}
	if (len(scope.units) == 0 && !typedIRManualCanonicalDigest(scope.noEffectsSHA)) ||
		(len(scope.units) != 0 && scope.noEffectsSHA != "") {
		return nil, nil, fmt.Errorf("different actual local source zero-work proof")
	}
	units := make([]typedIRFixedInitUnit, len(scope.units))
	index := map[string]int{}
	for i, u := range scope.units {
		if u.id == "" || u.id != owner.effectUnits[i] || u.action != "" ||
			!typedIRManualCanonicalDigest(u.proofSHA) {
			return nil, nil, fmt.Errorf("different actual local source effect unit")
		}
		if _, exists := index[u.id]; exists {
			return nil, nil, fmt.Errorf("duplicate actual local source effect unit")
		}
		index[u.id] = i
		u.after = append([]typedIRFixedInitRef(nil), u.after...)
		units[i] = u
	}
	bound := map[typedIRFixedInitRef][]IRSymbolID{}
	previous := -1
	for i, receipt := range scope.groups {
		g := groups[i]
		at, exists := index[receipt.unit]
		if !receipt.group.same(g) || !exists || at <= previous {
			return nil, nil, fmt.Errorf("different actual local source startup group ordering")
		}
		previous = at
		u := &units[at]
		if u.disposition != typedIRFixedInitRepresented || u.observerSHA != "" || u.reason != "" ||
			(task != nil && (u.phase != typedIRFixedInitTask || u.pureSHA != "")) ||
			(task == nil && (u.phase != typedIRFixedInitStatic || !typedIRManualCanonicalDigest(u.pureSHA))) {
			return nil, nil, fmt.Errorf("original local initializer group lacks actual represented source action")
		}
		ref := typedIRFixedInitRef{owner.id, u.id}
		u.action = "local-init-symbol-" + strconv.Itoa(int(g.symbol))
		bound[ref] = []IRSymbolID{g.symbol}
	}
	// All real original local generated startup functions are bound.
	// Extra source effect receipts may document actual represented reads,
	// lazy operations or explicit unrepresented scoped implementation
	// internals, never a fabricated local initializer/root action.
	for _, u := range units {
		ref := typedIRFixedInitRef{owner.id, u.id}
		if len(bound[ref]) != 0 {
			continue
		}
		switch u.disposition {
		case typedIRFixedInitRepresented:
			if u.phase != typedIRFixedInitStaticRead && u.phase != typedIRFixedInitLazy {
				return nil, nil, fmt.Errorf("unbound represented local startup action")
			}
		case typedIRFixedInitExplicitlyUnrepresented:
			if u.phase == typedIRFixedInitStaticRead || !typedIRManualCanonicalDigest(u.observerSHA) {
				return nil, nil, fmt.Errorf("missing actual non-emitted local implementation-effect scope")
			}
		default:
			return nil, nil, fmt.Errorf("unowned actual local startup effect")
		}
	}
	// Actual authoritative snapshot copied; independent projection checks
	// complete task inventory, phase roles and prerequisites again.
	out := &typedIRFixedInitOwnerEffects{owner: owner.id, sourceSHA: scope.sourceSHA,
		censusSHA: scope.censusSHA, noEffectsSHA: scope.noEffectsSHA, taskCoverageSHA: scope.taskCoverageSHA,
		units: units}
	if task != nil {
		t := *task
		t.Functions = append([]typedIRNativeELFFunctionPC(nil), t.Functions...)
		out.task = &t
	}
	return out, bound, nil
}
