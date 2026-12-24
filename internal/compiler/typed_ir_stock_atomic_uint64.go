package compiler

// Sequential typed semantics for five actual canonical sync/atomic
// uint64 primitive functions and three canonical methods each on Int64 and Bool. The current generic backend has no Go
// goroutines or concurrent shared-storage execution. These are not
// cross-thread atomics, synchronization, atomic.Value, or a separate
// native atomic-object carrier. They operate on the same original Go Place.

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
)

type typedIRAtomicUint64Source struct {
	root, dir string
}

// Authenticate the actual selected stock package and non-race
// Linux/amd64 implementation, not a user package with the same name.
// The enabled operations use only the documented value semantics;
// no Go assembly is copied or executed in the generated Rust project.
func authenticateTypedIRAtomicUint64Source(profile *typedIRStockProfile) (*typedIRAtomicUint64Source, error) {
	if profile == nil || profile.GoVersion != "go1.26.3" ||
		profile.GoOS != "linux" || profile.GoArch != "amd64" || !filepath.IsAbs(profile.GoRoot) {
		return nil, fmt.Errorf("sequential uint64 atomic adapter requires the selected stock Go1.26.3 linux/amd64 source")
	}
	m, ok := profile.packages["sync/atomic"]
	if !ok || !m.Standard || !m.Goroot || m.ImportPath != "sync/atomic" || !filepath.IsAbs(m.Dir) {
		return nil, fmt.Errorf("sequential uint64 atomic adapter lacks actual selected package metadata")
	}
	root, err := filepath.EvalSymlinks(profile.GoRoot)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, "src", "sync", "atomic")
	actual, err := filepath.EvalSymlinks(m.Dir)
	if err != nil || actual != dir {
		return nil, fmt.Errorf("sequential uint64 atomic stock package directory differs")
	}
	if len(m.GoFiles) != 4 || len(m.SFiles) != 1 || m.SFiles[0] != "asm.s" ||
		len(m.CgoFiles)+len(m.CFiles)+len(m.CXXFiles)+len(m.MFiles)+len(m.FFiles)+
			len(m.SwigFiles)+len(m.SwigCXXFiles)+len(m.SysoFiles)+len(m.EmbedFiles)+len(m.EmbedPatterns) != 0 {
		return nil, fmt.Errorf("sequential uint64 atomic stock non-race source inventory differs")
	}
	pins := map[string]string{
		"doc.go": "fb448dacfc6b4d5c74ae203224dc31088c2cf45fc42391a4fdb04a47ccc62413",
		"doc_64.go": "0434f660a650bc6a1eaf9b8c48205ed0ce8c18b53001e949dde7662d04bde9ea",
		"type.go": "448abbf2d0dfe655fc8d096d2aed2fa37e43b10558c2132f1d0b17c8e4de69b9",
		"value.go": "e87f0ad5c37b11b69effbb2c58b34b3fd7d4d4300b9e83a63847ff3b4835b8cc",
	}
	check := func(path, digest string) error {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("sequential uint64 atomic source is not regular: %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
			return fmt.Errorf("sequential uint64 atomic stock source differs: %s", path)
		}
		return nil
	}
	for _, name := range m.GoFiles {
		digest, ok := pins[name]
		if !ok {
			return nil, fmt.Errorf("unexpected selected sync/atomic source: %s", name)
		}
		if err = check(filepath.Join(dir, name), digest); err != nil {
			return nil, err
		}
		delete(pins, name)
	}
	if len(pins) != 0 {
		return nil, fmt.Errorf("missing selected stock sync/atomic Go source")
	}
	if err = check(filepath.Join(dir, "asm.s"), "0d82e9b2a1e68008568b03a6eda89769a33d141beac22d20124e89e951d452d4"); err != nil {
		return nil, err
	}
	// This is a provenance check on the installed target source.
	// The assembly trampoline is not necessarily a go-list Go import.
	// The exact stock doc/type/value source has no observable package
	// initializer for this domain: no native atomic-object state is used.
	if err = check(filepath.Join(root, "src", "internal", "runtime", "atomic", "atomic_amd64.s"),
		"5b8ab1a7f5ef5aef1dc268d1a29b9cac53feaa271b995b99613506f3dc20371c"); err != nil {
		return nil, err
	}
	return &typedIRAtomicUint64Source{root: root, dir: dir}, nil
}

type typedIRAtomicUint64Op uint8

const (
	atomicUint64Add typedIRAtomicUint64Op = iota + 1
	atomicUint64Load
	atomicUint64Store
	atomicUint64Swap
	atomicUint64CAS
)

type typedIRAtomicUint64Plan struct {
	op typedIRAtomicUint64Op
	params []types.Type
	results []types.Type
}

type typedIRAtomicUint64Provider struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	profile *typedIRStockProfile
	stock *types.Package
	int64Owner *typedIRAtomicInt64Owner
	boolOwner *typedIRAtomicBoolOwner
	source *typedIRAtomicUint64Source
	owners map[*types.Package]bool
	usedBy map[*IRFunction]map[IRSymbolID]bool
}

func (q *typedIRAtomicUint64Provider) symbol(id IRSymbolID) types.Object {
	if q == nil || q.program == nil || id == 0 || int(id) >= len(q.program.Symbols) {
		return nil
	}
	return q.program.Symbols[id].Object
}

func (q *typedIRAtomicUint64Provider) valueMatches(f *IRFunction, id IRValueID, expected types.Type) bool {
	if f == nil || id == 0 || int(id) >= len(f.Values) {
		return false
	}
	t := f.Values[id].Type
	return t != 0 && int(t) < len(q.program.Types) && q.program.Types[t].Go != nil &&
		types.Identical(q.program.Types[t].Go, expected)
}

// A concrete promoted MethodVal already sampled its declaring pointer.
// A constraint MethodVal samples the submitted T instead and projects
// the declaring receiver in the shared dictionary wrapper on invocation.
// Rebind the original checked selection and actual concrete graph choice
// in either case; never project a concrete bound receiver again.
func (q *typedIRAtomicUint64Provider) checkPromotedSampledRef(f *IRFunction, i IRInstr, fn *types.Func, ptr *types.Pointer, sig *types.Signature) error {
	constraint := i.Receiver == IRReceiverConstraint
	if !constraint && len(i.FieldPath) == 0 {
		return nil
	}
	fail := func() error {
		return irUnsupported(i.Span, "typed sequential atomic: different checked promoted pointer method")
	}
	if q.bindings == nil || q.bindings.Program != q.program || q.bindings.Graph == nil ||
		q.program.Compiler == nil || f == nil || fn == nil || ptr == nil || sig == nil ||
		i.Op != IRMethodRef || (i.Receiver != IRReceiverPointer && !constraint) || len(i.Inputs) != 1 ||
		len(i.Results) != 1 || i.Span.File == 0 || int(i.Span.File) >= len(q.program.Files) {
		return fail()
	}
	graph := q.bindings.Graph
	owner := graph.Instance(f.Instance)
	method := graph.Instance(i.Instance)
	source := q.program.SourcePackage(f.Package)
	file := q.program.Files[i.Span.File]
	if source == nil || source.Info == nil || owner == nil || owner.Package != source ||
		file.Package != f.Package || file.AST == nil || method == nil || !method.External ||
		method.Origin != fn || method.Signature == nil || method.Signature.Recv() == nil ||
		!types.Identical(method.Signature.Recv().Type(), ptr) ||
		q.bindings.functions[i.Instance] != i.Symbol ||
		!typedIRStockBoundSignatureMatches(method.Signature, sig) {
		return fail()
	}
	// Source intervals here identify the already checked expression object,
	// not a spelling or a source-body admission rule. A parenthesized
	// selector is still the exact original graph selection.
	var selected *ast.SelectorExpr
	ast.Inspect(file.AST, func(n ast.Node) bool {
		if n == nil || selected != nil {
			return false
		}
		span := q.program.Span(file.ID, n)
		if span.Start > i.Span.Start || span.End < i.Span.End {
			return false
		}
		if span != i.Span {
			return true
		}
		if expr, ok := n.(ast.Expr); ok {
			selected, _ = ast.Unparen(expr).(*ast.SelectorExpr)
		}
		return selected == nil
	})
	if selected == nil {
		return fail()
	}
	ref, ok := graph.Resolve(f.Instance, selected)
	if !ok || ref.Kind != typedIRBoundMethod || ref.DynamicInterface ||
		ref.Selection == nil || ref.Selection != source.Info.Selections[selected] ||
		ref.Selection.Kind() != types.MethodVal ||
		(constraint && ref.ReceiverMode != typedIRConstraintReceiver) ||
		(!constraint && ref.ReceiverMode != typedIRPointerReceiver) ||
		ref.ReceiverBase != selected.X || ref.ReceiverType == nil || ref.DeclaredReceiver == nil ||
		ref.Origin != fn || ref.Instance != i.Instance ||
		!types.Identical(ref.DeclaredReceiver, ptr) ||
		!typedIRStockBoundSignatureMatches(ref.Signature, sig) {
		return fail()
	}
	_, isTypeParameter := types.Unalias(ref.Selection.Recv()).(*types.TypeParam)
	if isTypeParameter != constraint {
		return fail()
	}
	actualReceiver, err := graph.ActualType(f.Instance, source.Info.TypeOf(selected.X))
	if err != nil || actualReceiver == nil || !types.Identical(actualReceiver, ref.ReceiverType) {
		return fail()
	}
	// Keep the original source selection above for identity. Monomorphized
	// constraint methods use exactly the graph's actual chosen concrete
	// selection, not the interface declaration's field/method path.
	chosen, concreteMethod, concreteReceiver, err := typedIRConcreteMethodSelection(owner, ref.Selection)
	if err != nil || chosen == nil || concreteMethod == nil || concreteMethod.Origin() != fn ||
		concreteReceiver == nil || !types.Identical(concreteReceiver, ref.ReceiverType) ||
		chosen.Indirect() != ref.Indirect {
		return fail()
	}
	root, declaring, fields, dynamic, err := typedIRRootForConcreteSelection(chosen, concreteReceiver)
	if err != nil || dynamic || root.Func != fn || len(root.TypeArgs) != 0 ||
		!types.Identical(declaring, ptr) || len(fields) != len(i.FieldPath) ||
		len(ref.ReceiverPath) != len(fields) {
		return fail()
	}
	for j, field := range fields {
		if i.FieldPath[j] != field || ref.ReceiverPath[j] != field {
			return fail()
		}
	}
	// A constraint method value binds the submitted T value, not
	// its declaring receiver. Its dictionary method wrapper performs
	// promotion each time the bound function is invoked. Keep the
	// actual source sample and exact declaring type separate.
	if constraint {
		if i.DeclaringReceiver == 0 || int(i.DeclaringReceiver) >= len(q.program.Types) ||
			q.program.Types[i.DeclaringReceiver].Go == nil ||
			!types.Identical(q.program.Types[i.DeclaringReceiver].Go, ptr) ||
			!q.valueMatches(f, i.Inputs[0], ref.ReceiverType) {
			return fail()
		}
		receiverSpan := q.program.SpanNode(ast.Unparen(ref.ReceiverBase))
		if receiverSpan.File == 0 || f.Values[i.Inputs[0]].Span != receiverSpan {
			return fail()
		}
		// The ordinary frontend sampled the original receiver expression
		// immediately before MethodRef, without creating a declaring
		// receiver projection. Require that actual SSA producer and
		// source interval, rather than evaluating the expression again.
		for _, block := range f.Blocks[1:] {
			for j, instr := range block.Instrs {
				if instr.Op != IRMethodRef || len(instr.Results) != 1 || instr.Results[0] != i.Results[0] {
					continue
				}
				if j == 0 {
					return fail()
				}
				sample := block.Instrs[j-1]
				if sample.Span != receiverSpan || len(sample.Results) != 1 ||
					sample.Results[0] != i.Inputs[0] {
					return fail()
				}
				return nil
			}
		}
		return fail()
	}
	if i.DeclaringReceiver != 0 {
		return fail()
	}
	reached, err := typedIRSelectedReceiver(ref.ReceiverType, fields)
	if err != nil || !q.valueMatches(f, i.Inputs[0], ptr) {
		return fail()
	}
	// The final source projection is either the load of an embedded
	// pointer or the address of an embedded value. Both are already
	// captured by the ordinary frontend immediately before MethodRef.
	// Check this exact SSA producer and typed field place, rather than
	// replaying the embedding path in the native adapter.
	op := IRLoad
	if !types.Identical(reached, ptr) {
		if !types.Identical(reached, ptr.Elem()) {
			return fail()
		}
		op = IRAddress
	}
	for _, block := range f.Blocks[1:] {
		for j, instr := range block.Instrs {
			if instr.Op != IRMethodRef || len(instr.Results) != 1 || instr.Results[0] != i.Results[0] {
				continue
			}
			if j == 0 {
				return fail()
			}
			sample := block.Instrs[j-1]
			if sample.Op != op || sample.Span != i.Span ||
				len(sample.Results) != 1 || sample.Results[0] != i.Inputs[0] ||
				len(sample.Places) != 1 || sample.Places[0] == 0 ||
				int(sample.Places[0]) >= len(f.Places) {
				return fail()
			}
			place := f.Places[sample.Places[0]]
			if place.Kind != IRPlaceField || place.Span != i.Span ||
				len(place.Field) != 1 || place.Field[0] != fields[len(fields)-1] ||
				place.Type == 0 || int(place.Type) >= len(q.program.Types) ||
				q.program.Types[place.Type].Go == nil ||
				!types.Identical(q.program.Types[place.Type].Go, reached) {
				return fail()
			}
			return nil
		}
	}
	return fail()
}

// The concrete bound method already holds the original declaring Ptr.
// A constraint-bound method instead holds the submitted actual T value
// and invokes the shared typed dictionary receiver projector on each
// call. This is a generic receiver operation; the atomic storage
// adapter still operates only on the final actual canonical Ptr.
func (q *typedIRAtomicUint64Provider) atomicMethodReceiver(e irRustEmitter, i IRInstr) (IRTypeID, string, string, error) {
	sampled, ok := e.memoryValueType(i.Inputs[0])
	if !ok {
		return 0, "", "", irUnsupported(i.Span, "typed sequential atomic: missing sampled method receiver")
	}
	switch i.Receiver {
	case IRReceiverPointer:
		if i.DeclaringReceiver != 0 {
			return 0, "", "", irUnsupported(i.Span, "unexpected declaring receiver on concrete atomic method")
		}
		return sampled, fmt.Sprintf("let receiver = (%s).clone(); ", e.value(i.Inputs[0])), "", nil
	case IRReceiverConstraint:
		projected, err := e.callableConstraintReceiver(i, "submitted")
		if err != nil {
			return 0, "", "", err
		}
		return i.DeclaringReceiver, fmt.Sprintf("let submitted = (%s).clone(); ", e.value(i.Inputs[0])),
			"let receiver = " + projected + "; ", nil
	default:
		return 0, "", "", irUnsupported(i.Span, "unsupported atomic method receiver mode")
	}
}

// Only direct calls to canonical actual receiverless stock functions.
// Same-named user declarations and stock typed atomic owners do not
// select these bindings. A discarded ordinary call result is legal.
func (q *typedIRAtomicUint64Provider) checkCall(f *IRFunction, i IRInstr) (*typedIRAtomicUint64Plan, error) {
	if q == nil || q.program == nil || q.stock == nil {
		return nil, irUnsupported(i.Span, "missing actual sequential uint64 atomic owner")
	}
	fn, _ := q.symbol(i.Symbol).(*types.Func)
	if fn == nil || fn.Pkg() != q.stock || fn.Origin() != fn ||
		q.stock.Scope().Lookup(fn.Name()) != fn || i.Op != IRCall ||
		i.Callee != 0 || i.Instance == 0 || i.Receiver != IRReceiverNone ||
		i.Closure != 0 || len(i.Places) != 0 || len(i.FieldPath) != 0 ||
		i.Spread || i.Ellipsis || i.Type == 0 || int(i.Type) >= len(q.program.Types) {
		return nil, irUnsupported(i.Span, "sequential uint64 atomic call is not a canonical direct stock function")
	}
	u := types.Typ[types.Uint64]
	ptr := types.NewPointer(u)
	p := &typedIRAtomicUint64Plan{}
	switch fn.Name() {
	case "AddUint64":
		p.op, p.params, p.results = atomicUint64Add, []types.Type{ptr, u}, []types.Type{u}
	case "LoadUint64":
		p.op, p.params, p.results = atomicUint64Load, []types.Type{ptr}, []types.Type{u}
	case "StoreUint64":
		p.op, p.params = atomicUint64Store, []types.Type{ptr, u}
	case "SwapUint64":
		p.op, p.params, p.results = atomicUint64Swap, []types.Type{ptr, u}, []types.Type{u}
	case "CompareAndSwapUint64":
		p.op, p.params, p.results = atomicUint64CAS, []types.Type{ptr, u, u}, []types.Type{types.Typ[types.Bool]}
	default:
		return nil, irUnsupported(i.Span, "stock sync/atomic operation is outside sequential direct uint64 scope")
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 ||
		!irStdSignature(sig, false, p.params, p.results) ||
		!typedIRStockBoundSignatureMatches(q.program.Types[i.Type].Go, sig) ||
		len(i.Inputs) != len(p.params) || (len(i.Results) != 0 && len(i.Results) != len(p.results)) {
		return nil, irUnsupported(i.Span, "sequential uint64 atomic call differs from its checked signature")
	}
	for j, t := range p.params {
		if !q.valueMatches(f, i.Inputs[j], t) {
			return nil, irUnsupported(i.Span, "sequential uint64 atomic actual argument type differs")
		}
	}
	for j, v := range i.Results {
		if !q.valueMatches(f, v, p.results[j]) {
			return nil, irUnsupported(i.Span, "sequential uint64 atomic actual result type differs")
		}
	}
	return p, nil
}

func (q *typedIRAtomicUint64Provider) rejectsStockType(t types.Type) bool {
	if q.int64Owner.ownsRecordType(t) || q.boolOwner.ownsRecordType(t) {
		return false
	}
	switch n := t.(type) {
	case *types.Named:
		return n.Obj() != nil && n.Obj().Pkg() == q.stock
	case *types.Alias:
		return n.Obj() != nil && n.Obj().Pkg() == q.stock
	}
	return false
}

func prepareTypedIRAtomicUint64Provider(p *IRProgram, profile *typedIRStockProfile, bindings *typedIRInstanceBindings) (*typedIRAtomicUint64Provider, error) {
	if p == nil || len(p.Packages) == 0 || profile == nil || p.StockProfile != profile ||
		bindings == nil || bindings.Program != p || bindings.Graph == nil {
		return nil, fmt.Errorf("missing actual selected sequential typed atomic program/profile")
	}
	q := &typedIRAtomicUint64Provider{program: p, profile: profile, bindings: bindings,
		owners: map[*types.Package]bool{}, usedBy: map[*IRFunction]map[IRSymbolID]bool{}}
	imported := map[*types.Package]bool{}
	for _, pkg := range p.Packages[1:] {
		if pkg.Source == nil || pkg.Source.Type == nil {
			return nil, fmt.Errorf("missing actual sequential typed atomic source package")
		}
		for _, dep := range pkg.Source.Type.Imports() {
			if dep.Path() != "sync/atomic" || !p.StockPaths[dep.Path()] || p.packageIDs[dep] != 0 {
				continue
			}
			if q.stock != nil && q.stock != dep {
				return nil, fmt.Errorf("conflicting actual checked stock sync/atomic package identities")
			}
			q.stock = dep
			imported[pkg.Source.Type] = true
		}
	}
	if q.stock == nil {
		return q, nil
	}
	if p.IntBits != 64 {
		return nil, fmt.Errorf("sequential uint64 atomic adapter requires the checked 64-bit typed route")
	}
	var ownerErr error
	q.int64Owner, ownerErr = typedIRAtomicInt64CheckedOwner(q.stock)
	if ownerErr != nil {
		return nil, ownerErr
	}
	q.boolOwner, ownerErr = typedIRAtomicBoolCheckedOwner(q.stock, q.int64Owner)
	if ownerErr != nil {
		return nil, ownerErr
	}
	for _, t := range p.Types[1:] {
		if q.rejectsStockType(t.Go) {
			return nil, fmt.Errorf("typed sequential atomic adapter does not own this stock named storage")
		}
	}
	for _, f := range p.Functions {
		source := p.SourcePackage(f.Package)
		if source == nil || source.Type == nil {
			return nil, fmt.Errorf("sequential uint64 atomic call lacks actual source owner")
		}
		for _, place := range f.Places[1:] {
			if obj := q.symbol(place.Symbol); obj != nil && obj.Pkg() == q.stock {
				return nil, irUnsupported(place.Span, "stock atomic storage is not an approved uint64 direct function")
			}
		}
		for _, block := range f.Blocks[1:] {
			for _, i := range block.Instrs {
				obj := q.symbol(i.Symbol)
				if obj == nil || obj.Pkg() != q.stock {
					continue
				}
				if !imported[source.Type] {
					return nil, irUnsupported(i.Span, "sequential uint64 atomic call lacks the actual caller import")
				}
				if i.Op == IRMethodRef {
					if q.boolOwner.methodCandidate(obj) {
						if _, err := q.checkBoolRef(f, i); err != nil {
							return nil, err
						}
					} else if _, err := q.checkInt64Ref(f, i); err != nil {
						return nil, err
					}
				} else if _, err := q.checkCall(f, i); err != nil {
					return nil, err
				}
				q.owners[source.Type] = true
				if q.usedBy[f] == nil {
					q.usedBy[f] = map[IRSymbolID]bool{}
				}
				q.usedBy[f][i.Symbol] = true
			}
		}
	}
	if len(q.owners) != 0 {
		var err error
		q.source, err = authenticateTypedIRAtomicUint64Source(profile)
		if err != nil {
			return nil, err
		}
	}
	return q, nil
}

func (q *typedIRAtomicUint64Provider) ownsStandardImport(source, dep *types.Package) bool {
	return q != nil && q.stock != nil && q.source != nil && dep == q.stock && q.owners[source]
}

func (q *typedIRAtomicUint64Provider) recheckSource() error {
	if q == nil || len(q.owners) == 0 {
		return nil
	}
	if q.program == nil || q.program.StockProfile != q.profile || q.source == nil {
		return fmt.Errorf("sequential uint64 atomic adapter lost its actual selected source")
	}
	current, err := authenticateTypedIRAtomicUint64Source(q.profile)
	if err != nil {
		return err
	}
	if *current != *q.source {
		return fmt.Errorf("sequential uint64 atomic adapter stock source root differs")
	}
	return nil
}

// With no goroutine/concurrent execution in this typed route, no
// observer can interleave these scalar operations. The sampled Ptr
// is the original stable Go location. Never create a second Rust
// atomic/slot, reinterpret bytes or substitute an independent global.
// The generic nil-deref boundary retains its existing limitations.
func (q *typedIRAtomicUint64Provider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	if q == nil || q.program != e.p || q.stock == nil || e.fn == nil {
		return "", false, nil
	}
	obj := q.symbol(i.Symbol)
	if obj == nil || obj.Pkg() != q.stock {
		return "", false, nil
	}
	source := q.program.SourcePackage(e.fn.Package)
	if source == nil || !q.ownsStandardImport(source.Type, obj.Pkg()) ||
		!q.usedBy[e.fn][i.Symbol] {
		return "", true, irUnsupported(i.Span, "sequential uint64 atomic operation has no prepared actual owner")
	}
	if i.Op == IRMethodRef {
		if q.boolOwner.methodCandidate(obj) {
			return q.boolInstruction(e, i)
		}
		return q.int64Instruction(e, i)
	}
	p, err := q.checkCall(e.fn, i)
	if err != nil {
		return "", true, err
	}
	for j, v := range i.Inputs {
		t, err := e.valueType(v)
		if err != nil {
			return "", true, err
		}
		rt, err := e.rustType(t)
		if err != nil {
			return "", true, err
		}
		want := "u64"
		if j == 0 {
			want = "crate::go_memory::Ptr<u64>"
		}
		if rt != want {
			return "", true, irUnsupported(i.Span, "sequential uint64 atomic actual memory carrier differs")
		}
	}
	if len(i.Results) != 0 {
		t, err := e.valueType(i.Results[0])
		if err != nil {
			return "", true, err
		}
		rt, err := e.rustType(t)
		if err != nil {
			return "", true, err
		}
		want := "u64"
		if p.op == atomicUint64CAS {
			want = "bool"
		}
		if rt != want {
			return "", true, irUnsupported(i.Span, "sequential uint64 atomic actual result carrier differs")
		}
	}
	arg := func(j int) string { return "(" + e.value(i.Inputs[j]) + ")" }
	expr := "{ let __rg_atomic_slot = " + arg(0) + ".deref_place(); "
	switch p.op {
	case atomicUint64Add:
		expr += "let next = __rg_atomic_slot.load().wrapping_add(" + arg(1) + "); __rg_atomic_slot.store(next); next }"
	case atomicUint64Load:
		expr += "__rg_atomic_slot.load() }"
	case atomicUint64Store:
		expr += "__rg_atomic_slot.store(" + arg(1) + "); () }"
	case atomicUint64Swap:
		expr += "let previous = __rg_atomic_slot.load(); __rg_atomic_slot.store(" + arg(1) + "); previous }"
	case atomicUint64CAS:
		expr += "let matched = __rg_atomic_slot.load() == " + arg(1) + "; if matched { __rg_atomic_slot.store(" + arg(2) + "); } matched }"
	default:
		return "", true, irUnsupported(i.Span, "unexpected sequential uint64 atomic operation")
	}
	if len(i.Results) == 0 {
		return "let _ = " + expr + ";\n", true, nil
	}
	return e.value(i.Results[0]) + " = " + expr + ";\n", true, nil
}
