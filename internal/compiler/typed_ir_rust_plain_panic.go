package compiler

import (
	"fmt"
	"go/types"
)

// The current ordinary defer owner deliberately implements normal exits only.
// An immediate unrecovered panic may terminate the process only when no
// current/ancestor source frame can have a pending defer or recover the panic,
// and no hand/native body could hide either operation. For a graph with
// registrations, an independent conservative entered call-context proof
// is required. Leave all other panic cases explicit until the actual
// unwind owner supports them.
// The existing UTF-8 provider proves an import-free static startup, exact
// selected SDK bytes and direct scalar/byte-slice calls with no callbacks.
// Rejoin that same prepared transaction; never grant an opaque import by name.
func typedIRPlainPanicUTF8Leaf(p *IRProgram, q *typedIRInterfacePlanner, imported *types.Package) bool {
	if q == nil || q.program != p || q.stock == nil || q.stock.program != p ||
		q.stock.owner != q || q.stock.utf8 == nil || imported == nil {
		return false
	}
	u := q.stock.utf8
	if u.transaction != q.stock || u.owner != imported || imported.Path() != typedIRUTF8Path ||
		!imported.Complete() || imported.Name() != "utf8" || len(imported.Imports()) != 0 ||
		u.inventory == nil || u.sdk.packageSource == ([32]byte{}) || u.sdk.runtimeRange == ([32]byte{}) {
		return false
	}
	active := false
	for _, f := range p.Functions {
		if f == nil || len(f.Blocks) == 0 {
			return false
		}
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				if !u.matchesSymbol(i.Symbol) {
					continue
				}
				if _, err := u.operation(f, i); err != nil {
					return false
				}
				active = true
			}
		}
	}
	// The asset owner reauthenticates both SDK snapshots and selected
	// stock inventory before any generated publication.
	return active
}

// A prepared canonical fmt.Sprintf site may format a direct checked
// builtin integer box without dispatching into any generated callback.
// This does NOT admit the general native formatter family: named values,
// interface loads, other fmt APIs, first-class functions and dynamic
// arguments retain the conservative no-unwind refusal.
func typedIRPlainPanicFmtLeaf(p *IRProgram, q *typedIRInterfacePlanner, source, imported *types.Package) bool {
	if q == nil || q.stock == nil || !q.stock.matches(p, q) || imported == nil ||
		imported.Path() != "fmt" || !imported.Complete() || !q.ownsStandardImport(source, imported) {
		return false
	}
	actual, err := q.actualStockPackage("fmt")
	if err != nil || actual != imported {
		return false
	}
	fn, _ := imported.Scope().Lookup("Sprintf").(*types.Func)
	if fn == nil || fn.Pkg() != imported || fn.Origin() != fn {
		return false
	}
	sig, _ := fn.Type().(*types.Signature)
	if !irStdSignature(sig, true, []types.Type{types.Typ[types.String], types.NewSlice(types.Universe.Lookup("any").Type())}, []types.Type{types.Typ[types.String]}) {
		return false
	}
	active := false
	for _, f := range p.Functions {
		if f == nil || len(f.Blocks) == 0 {
			return false
		}
		proof := &typedIRFmtDomain{q:q, fn:f, defs:map[IRValueID]IRInstr{}, uses:map[IRValueID]int{}}
		for _, place := range f.Places {
			if place.Base != 0 { proof.uses[place.Base]++ }
			if place.Index != 0 { proof.uses[place.Index]++ }
		}
		for _, b := range f.Blocks {
			for _, v := range b.Term.Inputs { proof.uses[v]++ }
			for _, i := range b.Instrs {
				for _, v := range i.Inputs { proof.uses[v]++ }
				if i.Callee != 0 { proof.uses[i.Callee]++ }
				for _, v := range i.Results {
					if _, exists := proof.defs[v]; exists { return false }
					proof.defs[v] = i
				}
			}
		}
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				if i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) { continue }
				obj := p.Symbols[i.Symbol].Object
				if obj == nil || obj.Pkg() != imported { continue }
				if obj != fn || i.Op != IRCall || i.Callee != 0 || i.Closure != 0 ||
					i.Receiver != IRReceiverNone || i.Spread || i.Ellipsis ||
					len(i.Inputs) != 2 || len(i.Results) > 1 || len(i.Places) != 0 {
					return false
				}
				pieces, ok := q.fmtPieces[typedIRFmtSite{fn:f, format:i.Inputs[0], pack:i.Inputs[1], symbol:i.Symbol}]
				if !ok { return false }
				values, err := proof.packedValues(i.Inputs[1])
				if err != nil { return false }
				defaultInts := map[int]bool{}
				for _, piece := range pieces {
					if piece.index < 0 { continue }
					if piece.index >= len(values) || (piece.spec.verb != 'd' && piece.spec.verb != 'v') ||
						piece.spec.flags != 0 || piece.spec.width != -1 || piece.spec.precision != -1 {
						return false
					}
					// The existing ordinary default integer renderer is
					// callback-free for the exact predeclared int. Do
					// not extend the old wider decimal-integer domain
					// to default formatting of other dynamic types.
					if piece.spec.verb == 'v' { defaultInts[piece.index] = true }
				}
				// Check every actual packed operand, including extras:
				// Go can format extra arguments in its diagnostic suffix.
				for index, value := range values {
					box, ok := proof.defs[value]
					if !ok || box.Op != IRBox || len(box.Inputs) != 1 || len(box.Results) != 1 ||
						box.Results[0] != value { return false }
					t, err := irInterfaceValueType(p, f, box.Inputs[0])
					if err != nil || t == nil { return false }
					basic, ok := types.Unalias(t).(*types.Basic)
					if !ok || basic.Info()&types.IsInteger == 0 || basic.Info()&types.IsUntyped != 0 { return false }
					if defaultInts[index] && !types.Identical(t, types.Typ[types.Int]) { return false }
					target, err := irInterfaceValueType(p, f, value)
					if err != nil { return false }
					checked, err := q.Box(t, target)
					if err != nil || checked.Nil || checked.Dynamic == nil ||
						!types.Identical(checked.Dynamic.Go, t) { return false }
				}
				active = true
			}
		}
	}
	// Any real stock initialization actions remain owned by the
	// existing checked startup transaction and final asset revalidation;
	// no generated callback can be invoked by these builtin integer boxes.
	return active
}

// The only additional opaque-free fmt import leaf is the independently
// checked direct complex scalar formatter. Every actual fmt operation
// in the complete selected graph must be a canonical direct Sprintf or
// discarded-result Printf with precisely the proved scalar argument
// boxes. The separate ordinary no-unwind call graph is still required.
func typedIRPlainPanicComplexFmtLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if p==nil||q==nil||q.stock==nil||!q.stock.matches(p,q)||imported==nil||
        imported.Path()!="fmt"||!imported.Complete()||!q.ownsStandardImport(source,imported)||
        !typedIRComplexOrdinaryStockImports(p,q,false){return false}
    actual,err:=q.actualStockPackage("fmt")
    if err!=nil||actual!=imported{return false}
    sprintf,_:=imported.Scope().Lookup("Sprintf").(*types.Func)
    printf,_:=imported.Scope().Lookup("Printf").(*types.Func)
    if sprintf==nil||printf==nil||sprintf.Pkg()!=imported||printf.Pkg()!=imported||
        sprintf.Origin()!=sprintf||printf.Origin()!=printf{return false}
    args:=[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())}
    ss,_:=sprintf.Type().(*types.Signature);ps,_:=printf.Type().(*types.Signature)
    if !irStdSignature(ss,true,args,[]types.Type{types.Typ[types.String]})||
        !irStdSignature(ps,true,args,[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}){return false}
    boxes:=typedIRComplexDirectFmtBoxes(p,q)
    if len(boxes)==0{return false}
    active:=false
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0{return false}
        var proof *typedIRFmtDomain
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            switch op.Op{case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return false}
            if op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[op.Symbol].Object
            if obj==nil||obj.Pkg()!=imported{continue}
            if (obj!=sprintf&&obj!=printf)||op.Op!=IRCall||op.Callee!=0||op.Closure!=0||
                op.Receiver!=IRReceiverNone||op.Spread||op.Ellipsis||len(op.Places)!=0||
                len(op.Inputs)!=2||len(op.Results)>1||obj==printf&&len(op.Results)!=0||
                q.stock.checkExternalInstance(op)!=nil{return false}
            if _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:op.Inputs[0],pack:op.Inputs[1],symbol:op.Symbol}];!ok{return false}
            if proof==nil{proof,err=q.nativeFmtDomainCensus(f);if err!=nil||proof==nil{return false}}
            values,err:=proof.packedValues(op.Inputs[1])
            if err!=nil||len(values)==0{return false}
            for _,v:=range values{if !boxes[f][v]{return false}}
            active=true
        }}
    }
    return active
}

// The ordinary generated worker profile maps only independently authenticated
// direct runtime.Gosched calls to an advisory OS-thread yield. That leaf has
// no generated callback, Go defer, or recover edge. Rejoin the actual stock
// source and concrete IR transaction; this does not admit opaque runtime
// operations, a target-only import, or any additional unwind authority.
func typedIRPlainPanicSchedulerLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if p==nil||q==nil||q.stock==nil||!q.stock.matches(p,q)||source==nil||imported==nil||
        imported.Path()!="runtime"||imported.Name()!="runtime"||!imported.Complete()||
        !typedIRChannelOrdinaryOwnership(p)||!q.ownsStandardImport(source,imported){return false}
    target:=q.stock.runtimeTarget
    if target==nil||target.program!=p||target.stock!=imported||target.profile!=p.StockProfile||
        target.bindings==nil||target.bindings.Program!=p||target.scheduler==nil||
        !target.ownsConcurrencyLeaf(p,source,imported){return false}
    actual,err:=q.actualStockPackage("runtime")
    if err!=nil||actual!=imported{return false}
    receipt,ok:=target.owners[source]
    if !ok||receipt.imports==0||receipt.gosched==0||target.revalidate(p,p.StockProfile)!=nil{return false}
    active,worker:=false,false
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0{return false}
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            switch op.Op{
            case IRGo:worker=true
            case IRGoMethod,IRGoClosure,IRGoIndirect:return false
            }
            if !target.schedulerSymbol(op.Symbol){continue}
            if target.checkSchedulerCall(f,op)!=nil{return false}
            active=true
        }}
    }
    return active&&worker
}

// The checked private global WaitGroup batch and direct int32 atomic
// plan execute no imported Go callback: their exact direct native
// operations, startup closure, and source/physical sites are already
// independently owned. Rejoin those actual receipts without granting
// any other sync/atomic operation, or any Go unwind/defer authority.
func typedIRPlainPanicWaitGroupAtomicLeaves(p *IRProgram,q *typedIRInterfacePlanner,source *types.Package)(*types.Package,*types.Package,bool){
    fail:=func()(*types.Package,*types.Package,bool){return nil,nil,false}
    if p==nil||q==nil||source==nil||q.stock==nil||!q.stock.matches(p,q)||!typedIRChannelOrdinaryOwnership(p){return fail()}
    s:=q.stock
    group,atomics:=s.waitGroup,s.atomics
    if group==nil||group.transaction!=s||atomics==nil||atomics.program!=p||atomics.profile!=p.StockProfile||
        atomics.bindings!=s.bindings||atomics.int32Plan==nil{return fail()}
    plan:=atomics.int32Plan
    if plan.program!=p||plan.bindings!=s.bindings||plan.stock!=atomics.stock||len(plan.calls)==0{return fail()}
    syncOwner,atomicOwner:=group.stock,atomics.stock
    if syncOwner==nil||atomicOwner==nil||syncOwner.Path()!="sync"||syncOwner.Name()!="sync"||!syncOwner.Complete()||
        atomicOwner.Path()!="sync/atomic"||atomicOwner.Name()!="atomic"||!atomicOwner.Complete()||
        !group.owns(source,syncOwner)||!atomics.ownsStandardImport(source,atomicOwner)||
        !q.ownsStandardImport(source,syncOwner)||!q.ownsStandardImport(source,atomicOwner){return fail()}
    actual,e:=q.actualStockPackage("sync")
    if e!=nil||actual!=syncOwner{return fail()}
    actual,e=q.actualStockPackage("sync/atomic")
    if e!=nil||actual!=atomicOwner{return fail()}
    syncImports,atomicImports:=0,0
    for _,dep:=range source.Imports(){
        switch dep{case syncOwner:syncImports++;case atomicOwner:atomicImports++;default:return fail()}
    }
    if syncImports!=1||atomicImports!=1||group.revalidate(s)!=nil||atomics.revalidateInt32Plan()!=nil||atomics.recheckSource()!=nil{return fail()}
    // No other entered source or native callable can borrow these
    // leaves. In particular a copied defer/recover edge is not covered
    // by the existing ordinary no-active-defer extension.
    if len(p.Packages)!=2||p.Packages[1].Source==nil||p.Packages[1].Source.Type!=source{return fail()}
    groupMethods,atomicCalls:=0,0
    for _,f:=range p.Functions{
        if f==nil||f.RangeDeferOwner!=0||f.ManualAdapter!=0||f.localResource!=nil{return fail()}
        for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
            if op.Op==IRDefer{return fail()}
            if op.Symbol==0{continue}
            if int(op.Symbol)>=len(p.Symbols){return fail()}
            obj:=p.Symbols[op.Symbol].Object
            if obj==types.Universe.Lookup("recover"){return fail()}
            if obj==nil{continue}
            switch obj.Pkg(){
            case syncOwner:
                site,ok:=group.sites[typedIRRecoverSite{owner:f,block:b.ID,index:j}]
                if !ok||op.Op!=IRMethodRef||(site.kind!="Add"&&site.kind!="Done"&&site.kind!="Wait")||
                    !typedIRRecoverExactInstruction(p,typedIRRecoverSite{owner:f,block:b.ID,index:j},op)||s.checkExternalInstance(op)!=nil{return fail()}
                groupMethods++
            case atomicOwner:
                if plan.name(obj)==""||op.Op!=IRCall||!plan.ownsInstruction(f,b.ID,j,op)||s.checkExternalInstance(op)!=nil{return fail()}
                atomicCalls++
            }
        }}
    }
    if groupMethods<3||groupMethods*3!=len(group.sites)||atomicCalls!=len(plan.calls){return fail()}
    return syncOwner,atomicOwner,true
}

func typedIRPlainStringPanicScope(p *IRProgram, q *typedIRInterfacePlanner, panicOwners ...*IRFunction) error {
    return typedIRPlainStringPanicScopeWithTransaction(p,q,nil,panicOwners...)
}

func typedIRPlainStringPanicScopeWithTransaction(p *IRProgram,q *typedIRInterfacePlanner,transaction *typedIRPanicDeferContextTransaction,panicOwners ...*IRFunction) error {
	if p == nil || p.Entry == 0 || p.Function(p.Entry) == nil ||
		len(p.TestRoots) != 0 || p.TestingPackage != nil || p.TestingType != nil ||
		p.manualPlan != nil || p.manualOrdinaryResources != nil ||
		p.manualResourcePlan != nil || p.manualLocalResourceSource != nil ||
		p.manualLocalResourcePlan != nil || p.manualUnsafeRegions != nil ||
		p.externalPlan != nil || p.externalValueStartup != nil ||
		p.externalValueEmission != nil || p.externalManualProvider != nil ||
		len(p.externalManualEmissions) != 0 || len(p.manualBodies) != 0 ||
		len(p.manualInitializers) != 0 ||
		p.dependencyCapsuleInput != nil || p.dependencyCapsuleProgram != nil ||
		p.localSourceDisposition != nil || p.selectedSourceDispositions != nil || p.privateInitializerPartition != nil ||
		p.selectedSubsetUse != nil {
		return fmt.Errorf("builtin panic requires an ordinary generated command without explicit body/resource/effect substitutions")
	}
	// Opaque stock/native code may call a generated callback while its own
	// defers are active. The initial no-unwind proof must own every imported
	// callable package; merely finding no local IRDefer is insufficient.
	if len(p.Packages) < 2 {
		return fmt.Errorf("builtin panic requires the complete checked source package graph")
	}
	owners := map[*types.Package]bool{}
	for _, owner := range p.Packages[1:] {
		if owner.Source == nil || owner.Source.Type == nil || owners[owner.Source.Type] {
			return fmt.Errorf("builtin panic requires the complete checked source package graph")
		}
		owners[owner.Source.Type] = true
	}
	for _, owner := range p.Packages[1:] {
        waitGroupOwner,atomicOwner,waitGroupAtomic:=typedIRPlainPanicWaitGroupAtomicLeaves(p,q,owner.Source.Type)
		for _, imported := range owner.Source.Type.Imports() {
			if imported == nil {
				return fmt.Errorf("builtin panic requires the complete checked source package graph")
			}
			if !owners[imported] && !typedIRPlainPanicUTF8Leaf(p, q, imported) &&
				!typedIRPlainPanicFmtLeaf(p, q, owner.Source.Type, imported) &&
                !typedIRPlainPanicComplexFmtLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicSchedulerLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicSimpleSprintfLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicCaseStringLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicNaNLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicSortIntsLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicErrorsNewLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicTotalFmtLeaf(p,q,owner.Source.Type,imported) &&
                !typedIRPlainPanicItoaLeaf(p,q,owner.Source.Type,imported) &&
                !(waitGroupAtomic&&(imported==waitGroupOwner||imported==atomicOwner)) &&
                !typedIRPlainPanicContextFmtImport(p,q,transaction,owner.Source.Type,imported) {
				return fmt.Errorf("builtin panic with opaque imported package %s requires the unwind owner", imported.Path())
			}
		}
	}
	const deferReason = "builtin panic with an actual deferred registration requires the unwind owner"
	const recoverReason = "builtin panic with recover requires the unwind owner"
	hasDefer,hasRecover:=false,false
	firstUnwindReason:=""
	for _, f := range p.Functions {
		if f == nil || len(f.Blocks) == 0 || f.ManualAdapter != 0 || f.localResource != nil {
			return fmt.Errorf("builtin panic requires the complete entered generated source graph")
		}
		if f.RangeDeferOwner != 0 {
			hasDefer=true
			if firstUnwindReason==""{firstUnwindReason=deferReason}
		}
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				if i.Op == IRDefer {
					hasDefer=true
					if firstUnwindReason==""{firstUnwindReason=deferReason}
				}
				if i.Symbol != 0 && int(i.Symbol) < len(p.Symbols) &&
					p.Symbols[i.Symbol].Object == types.Universe.Lookup("recover") {
					hasRecover=true
					if firstUnwindReason==""{firstUnwindReason=recoverReason}
				}
			}
		}
	}
	if hasRecover{return fmt.Errorf("%s",firstUnwindReason)}
	if hasDefer&&(len(panicOwners)!=1||!typedIRPlainPanicNoActiveDefer(p,q,panicOwners[0],transaction)){
		return fmt.Errorf("%s",deferReason)
	}
	return nil
}

func (e irRustEmitter) plainStringPanicCall(i IRInstr, s IRSymbol) (string, error) {
	if e.p == nil || e.fn == nil || e.p.Function(e.fn.Symbol) != e.fn ||
		s.Object != types.Universe.Lookup("panic") || s.Kind != IRSymbolBuiltin ||
		i.Op != IRCall || i.Symbol != s.ID || i.Callee != 0 || i.Instance != 0 ||
		i.Closure != 0 || i.Receiver != IRReceiverNone || i.DeclaringReceiver != 0 ||
		len(i.FieldPath) != 0 || i.Spread || i.Ellipsis ||
		len(i.Inputs) != 1 || len(i.Results) != 0 || len(i.Places) != 0 {
		return "", irUnsupported(i.Span, "invalid direct checked builtin panic")
	}
	if err := typedIRPlainStringPanicScopeWithTransaction(e.p,e.interfaces,e.panicDeferContext,e.fn); err != nil {
		return "", irUnsupported(i.Span, "%s", err)
	}
	id, err := e.valueType(i.Inputs[0])
	if err != nil {
		return "", irUnsupported(i.Span, "%s", err)
	}
	t, err := e.typ(id)
	if err != nil || t.Go == nil {
		return "", irUnsupported(i.Span, "builtin panic currently requires the exact ordinary string operand")
	}
	if !types.Identical(t.Go, types.Typ[types.String]) &&
		!types.Identical(t.Go, types.Typ[types.UntypedString]) {
        // Exact predeclared complex scalar kinds use the already
        // qualified width-specific Go formatter. Nominal named complex
        // panic payloads and unprepared boxing have no authority here.
        if e.complexScalars&&(types.Identical(t.Go,types.Typ[types.Complex64])||types.Identical(t.Go,types.Typ[types.Complex128])){
            if e.frozenArrays.worker(e.fn){return "",irUnsupported(i.Span,"direct frozen-array worker does not admit panic")}
            return "{ let mut go_panic_message = b\"panic: \".to_vec();\n"+
                "go_panic_message.extend_from_slice(&"+e.value(i.Inputs[0])+".clone().print_bytes());\n"+
                "go_panic_message.push(b'\\n');\nlet _ = std::io::Write::write_all(&mut std::io::stderr().lock(), &go_panic_message);\nstd::process::exit(2);\n}\n",nil
        }
        // Exact predeclared float32/float64 use the same already qualified
        // width-specific Go 1.26.3 shortest diagnostics as the corresponding
        // runtime.printpanicval arms. The ordinary no-unwind scope above
        // remains mandatory; no named, boxed or recovered payload is admitted.
        if types.Identical(t.Go,types.Typ[types.Float32])||types.Identical(t.Go,types.Typ[types.Float64]){
            if e.recoverPlan!=nil||e.sharedPointers!=nil||e.frozenArrays.worker(e.fn){
                return "",irUnsupported(i.Span,"builtin floating-point panic requires the ordinary no-unwind scalar owner")
            }
            operand,err:=e.printOperand(i.Inputs[0])
            if err!=nil{return "",irUnsupported(i.Span,"%s",err)}
            return "{ let mut go_panic_message = b\"panic: \".to_vec();\n"+
                "go_panic_message.extend_from_slice("+operand+");\n"+
                "go_panic_message.push(b'\\n');\ncrate::typed_ir_runtime::write_bytes(&go_panic_message);\nstd::process::exit(2);\n}\n",nil
        }
		if code, handled, failure := e.plainIntegerPanicOperand(id, t.Go, e.value(i.Inputs[0])); handled {
			if failure != nil { return "", irUnsupported(i.Span, "%s", failure) }
			return code, nil
		}
		if code, handled, failure := e.plainDescriptorPanicOperand(i, id, t.Go); handled {
			if failure != nil { return "", irUnsupported(i.Span, "%s", failure) }
			return code, nil
		}
		return "", irUnsupported(i.Span, "builtin panic currently requires the exact ordinary string operand")
	}
	// Match the canonical Go panic message, including indentation after
	// every embedded newline and the raw byte-string carrier. No stack
	// traceback parity is claimed; normal Go fatal process status is 2.
	// The original checked operand has already been evaluated exactly once.
	v := e.value(i.Inputs[0])
	return "{ let mut go_panic_message = b\"panic: \".to_vec();\n" +
		"for &go_panic_byte in " + v + ".iter() { go_panic_message.push(go_panic_byte); if go_panic_byte == b'\\n' { go_panic_message.push(b'\\t'); } }\n" +
		"go_panic_message.push(b'\\n');\ncrate::typed_ir_runtime::write_bytes(&go_panic_message);\nstd::process::exit(2);\n}\n", nil
}
