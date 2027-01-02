package compiler

// Sequential typed semantics for actual canonical sync/atomic uint64
// primitive functions and checked typed Int64, Bool and Uint64 owners,
// plus exact instantiated Pointer[T] private typed owners in a separate
// closed ordinary sequential source/IR domain. No ordinary unsafe.Pointer carrier.
// This provider's checked sequential route has no concurrent shared-storage
// observers. These are not cross-thread atomics, synchronization,
// atomic.Value, or a separate native atomic-object carrier. They operate
// on the same original Go Place. The separately sealed int32 plan below
// owns only its exact direct checked global atomic/local field sites.

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
    "reflect"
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
	typedUint64Owner *typedIRAtomicTypedUint64Owner
	pointerOwners map[IRTypeID]*typedIRAtomicPointerOwner
    int32Plan *typedIRAtomicInt32Plan
    namedInt32Owner *typedIRAtomicNamedInt32Owner
	source *typedIRAtomicUint64Source
	owners map[*types.Package]bool
	startupOnlyOwners map[*types.Package]bool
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

// Share the exact checked native receiver source proof with other pointer providers.
func(q *typedIRAtomicUint64Provider) checkPromotedSampledRef(f *IRFunction,i IRInstr,fn *types.Func,ptr *types.Pointer,sig *types.Signature)error{
    if q==nil||q.program==nil||
        ((i.Receiver==IRReceiverConstraint||len(i.FieldPath)!=0)&&(q.bindings==nil||q.bindings.Program!=q.program)){
        return irUnsupported(i.Span,"missing actual sequential atomic receiver owner")
    }
    return typedIRCheckNativePointerMethodRef(q.bindings,f,i,fn,ptr,sig)
}

func(q *typedIRAtomicUint64Provider) atomicMethodReceiver(e irRustEmitter,i IRInstr)(IRTypeID,string,string,error){
    return e.nativePointerMethodReceiver(i)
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
	if q.int64Owner.ownsRecordType(t) || q.boolOwner.ownsRecordType(t) || q.typedUint64Owner.ownsRecordType(t) || q.namedInt32Owner.ownsRecordType(t) || q.pointerOwnerType(t)!=nil {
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
		owners: map[*types.Package]bool{}, startupOnlyOwners: map[*types.Package]bool{}, usedBy: map[*IRFunction]map[IRSymbolID]bool{}}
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
	// Only a genuinely demanded selected canonical Uint64 type creates
	// the new typed owner. Programs using the old primitive or Int64/Bool
	// paths keep the previous storage and startup checks unchanged.
	if obj,ok:=q.stock.Scope().Lookup("Uint64").(*types.TypeName);ok&&obj!=nil{
		for _,t:=range p.Types[1:]{
			if t.Go==nil||!types.Identical(types.Unalias(t.Go),types.Unalias(obj.Type())){continue}
			q.typedUint64Owner,ownerErr=typedIRAtomicTypedUint64CheckedOwner(q.stock,q.int64Owner)
			if ownerErr!=nil{return nil,ownerErr}
			break
		}
	}
	if err:=q.preparePointerOwners();err!=nil{return nil,err}
    q.int32Plan,ownerErr=typedIRAtomicInt32Prepare(q);if ownerErr!=nil{return nil,ownerErr}
    q.namedInt32Owner,ownerErr=prepareTypedIRAtomicNamedInt32Owner(q);if ownerErr!=nil{return nil,ownerErr}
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
			for index, i := range block.Instrs {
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
					} else if q.typedUint64Owner.methodCandidate(obj) {
						if _,err:=q.checkTypedUint64Ref(f,i);err!=nil{return nil,err}
					} else if q.namedInt32Owner.methodCandidate(obj) {
                        if len(i.Results)!=1||q.namedInt32Owner.sites[i.Results[0]].receipt==nil{return nil,irUnsupported(i.Span,"different actual named Int32 method receipt")}
                    } else if q.pointerMethodCandidate(obj) {
						if _,err:=q.checkPointerRef(f,i);err!=nil{return nil,err}
					} else if _, err := q.checkInt64Ref(f, i); err != nil {
						return nil, err
					}
				} else if q.int32Plan.name(obj)!="" {
                    if !q.int32Plan.ownsInstruction(f,block.ID,index,i){return nil,irUnsupported(i.Span,"different checked int32 atomic site")}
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
	// A reduced ordinary graph can legitimately have no remaining active
	// canonical atomic call. Independently rejoin the actual checked
	// original reduction and its emitted no-effect IR before authenticating
	// the exact selected stock initialization source. This does not create
	// an operation owner, a usedBy entry, an external callable instance or
	// a named-storage authority. Every active operation above is unchanged.
	if err := q.rejoinStartupOnlyOwners(imported,true); err != nil { return nil,err }
	if len(q.owners)+len(q.startupOnlyOwners) != 0 {
		var err error
		q.source, err = authenticateTypedIRAtomicUint64Source(profile)
		if err != nil {
			return nil, err
		}
	}
	return q, nil
}

// A startup-only import owner must be the exact original importer
// whose own checked unreachable tail actually referred to a canonical
// atomic callable. A type name, blank import, or unrelated reduction
// elsewhere in the program cannot establish this source edge.
func typedIRCheckedConstantEarlyReturnAtomicTailRef(proof *typedIRCheckedConstantEarlyReturnSource,stock *types.Package)bool{
    if proof==nil||proof.info==nil||stock==nil||proof.origin==nil{return false}
    found:=false
    for _,stmt:=range proof.tail{
        ast.Inspect(stmt,func(n ast.Node)bool{
            if found{return false}
            id,ok:=n.(*ast.Ident)
            if !ok{return true}
            fn,ok:=proof.info.Uses[id].(*types.Func)
            if !ok||fn.Pkg()!=stock||fn.Origin()!=fn{return true}
            sig,ok:=fn.Type().(*types.Signature)
            if !ok{return true}
            if sig.Recv()==nil{
                found=stock.Scope().Lookup(fn.Name())==fn
                return !found
            }
            recv:=types.Unalias(sig.Recv().Type())
            if ptr,ok:=recv.(*types.Pointer);ok{recv=types.Unalias(ptr.Elem())}
            named,ok:=recv.(*types.Named)
            if !ok||named.Obj()==nil||named.Obj().Pkg()!=stock||stock.Scope().Lookup(named.Obj().Name())!=named.Obj(){return true}
            selected:=types.NewMethodSet(sig.Recv().Type()).Lookup(fn.Pkg(),fn.Name())
            if selected!=nil{
                if method,ok:=selected.Obj().(*types.Func);ok&&method.Origin()==fn{found=true}
            }
            return !found
        })
        if found{return true}
    }
    return false
}

// Rejoin only the checked ordinary reduced program and every actual source
// importing the same selected canonical stock package. The authenticated
// package initialization profile is independent of call execution.
func(q *typedIRAtomicUint64Provider) rejoinStartupOnlyOwners(imported map[*types.Package]bool,install bool)error{
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Program!=q.program||q.bindings.Graph==nil{
        return fmt.Errorf("missing actual atomic startup source program")
    }
    if !q.bindings.Graph.constantEarlyReturnOrdinaryGraph(){
        if len(q.startupOnlyOwners)!=0{return fmt.Errorf("unexpected atomic startup-only ownership outside ordinary graph")}
        return nil
    }
    eligible:=map[*types.Package]bool{}
    for _,f:=range q.program.Functions{
        if f==nil{continue}
        x:=q.bindings.Graph.Instance(f.Instance)
        if x==nil||x.constantEarlyReturn==nil{continue}
        proof,e:=typedIRCheckedConstantEarlyReturnIRFor(q.program,q.bindings,f)
        if e!=nil{return e}
        if proof==nil||!proof.TailUnreachable||proof.TailOperationsEmitted||
            proof.Status!="checked_actual_ordinary_constant_return_source_graph_ir_unreachable_tail"{
            return fmt.Errorf("missing checked actual reduced ordinary startup source")
        }
        owner:=q.program.SourcePackage(f.Package)
        if owner==nil||owner!=x.Package||owner.Type==nil{return fmt.Errorf("different actual reduced source importer")}
        for _,dep:=range owner.Type.Imports(){
            if dep==q.stock&&q.program.StockPaths[dep.Path()]&&q.program.packageIDs[dep]==0&&
                typedIRCheckedConstantEarlyReturnAtomicTailRef(x.constantEarlyReturn,dep){
                eligible[owner.Type]=true
            }
        }
    }
    actual:=map[*types.Package]bool{}
    for _,pkg:=range q.program.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return fmt.Errorf("missing checked atomic source importer")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep==q.stock&&q.program.StockPaths[dep.Path()]&&q.program.packageIDs[dep]==0&&
                eligible[pkg.Source.Type]&&!q.owners[pkg.Source.Type]{
                actual[pkg.Source.Type]=true
            }
        }
    }
    if install{
        if len(q.startupOnlyOwners)!=0{return fmt.Errorf("duplicate atomic startup-only ownership")}
        for owner:=range actual{
            if !imported[owner]{return fmt.Errorf("different actual checked canonical atomic importer")}
            q.startupOnlyOwners[owner]=true
        }
        return nil
    }
    if len(q.startupOnlyOwners)!=len(actual){return fmt.Errorf("different actual atomic startup-only importer census")}
    for owner:=range actual{if !q.startupOnlyOwners[owner]{return fmt.Errorf("different actual atomic startup-only source owner")}}
    return nil
}

func (q *typedIRAtomicUint64Provider) ownsStandardImport(source, dep *types.Package) bool {
	return q != nil && q.stock != nil && q.source != nil && dep == q.stock && (q.owners[source] || q.startupOnlyOwners[source])
}

func (q *typedIRAtomicUint64Provider) recheckSource() error {
	if q == nil || len(q.owners)+len(q.startupOnlyOwners) == 0 {
		return nil
	}
	if q.program == nil || q.program.StockProfile != q.profile || q.source == nil {
		return fmt.Errorf("sequential uint64 atomic adapter lost its actual selected source")
	}
	if err:=q.rejoinStartupOnlyOwners(nil,false);err!=nil{return err}
	if len(q.pointerOwners)!=0{if err:=q.checkPointerOwnerProgram();err!=nil{return err}}
    if err:=q.revalidateNamedInt32();err!=nil{return err}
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
	if code,handled,err:=q.int32Plan.instruction(e,i);handled||err!=nil{return code,handled,err}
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
		if q.typedUint64Owner.methodCandidate(obj){return q.typedUint64Instruction(e,i)}
		if q.pointerMethodCandidate(obj){return q.pointerInstruction(e,i)}
        if q.namedInt32Owner.methodCandidate(obj){return q.namedInt32Instruction(e,i)}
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

func(q *typedIRAtomicUint64Provider) revalidateInt32Plan()error{
    if q==nil||q.int32Plan==nil{return nil}
    now,err:=typedIRAtomicInt32Prepare(q);if err!=nil{return err}
    if !reflect.DeepEqual(now,q.int32Plan){return fmt.Errorf("different actual checked int32 atomic receipt")}
    return nil
}
