package compiler

import (
    "fmt"
    "go/types"
    "maps"
    "reflect"
    "slices"
)

// Discovery owns checked identities and method demands only. It does
// not own a native formatter operation, argument domain, stock import
// or deferred lifetime. The graph coordinator must discard this
// inventory on any local body growth and prepare a new one.
type typedIRInterfaceInventory struct{
    q *typedIRInterfacePlanner
    bindings *typedIRInstanceBindings
    directKeys map[typedIRMethodID]bool
    bodies []typedIRInterfaceInventoryBody
    pending []typedIRInterfacePendingProof
    types []IRType
    symbols []IRSymbol
    graph *typedIRInstanceGraph
    instances []*typedIRInstance
    closures []*typedIRClosure
    expanded int
    boundFunctions map[IRInstanceID]IRSymbolID
    boundClosures map[IRClosureID]IRSymbolID
    finished bool
}
type typedIRInterfaceInventoryBody struct{
    function *IRFunction
    actual IRFunction // private same-body receipt; never installed or lowered
}
type typedIRInterfacePendingProof struct{
    function *IRFunction
    block,index int
    actual IRInstr
    plan *typedIRStdCallPlan // actual checked declaration identity only
}

// Capture complete typed IR instruction and body slices so the final
// proof cannot silently borrow a stale physical source operation or
// a different value/place type, body, CFG or interface demand.
func typedIRInterfaceInventoryCloneInstruction(i IRInstr)IRInstr{
    out:=i
    out.Inputs=slices.Clone(i.Inputs)
    out.Results=slices.Clone(i.Results)
    out.Places=slices.Clone(i.Places)
    out.FieldPath=slices.Clone(i.FieldPath)
    out.SelectCases=slices.Clone(i.SelectCases)
    out.CompositeKeys=slices.Clone(i.CompositeKeys)
    for j,key:=range i.CompositeKeys{out.CompositeKeys[j]=slices.Clone(key)}
    return out
}
func typedIRInterfaceInventoryCloneBody(f *IRFunction)IRFunction{
    out:=*f
    out.Captures=slices.Clone(f.Captures)
    out.CapturedCells=slices.Clone(f.CapturedCells)
    out.Params=slices.Clone(f.Params)
    out.Results=slices.Clone(f.Results)
    out.Locals=slices.Clone(f.Locals)
    out.Values=slices.Clone(f.Values)
    out.Places=slices.Clone(f.Places)
    for j,place:=range f.Places{out.Places[j].Field=slices.Clone(place.Field)}
    out.Blocks=slices.Clone(f.Blocks)
    for j,block:=range f.Blocks{
        out.Blocks[j].Instrs=slices.Clone(block.Instrs)
        for k,i:=range block.Instrs{out.Blocks[j].Instrs[k]=typedIRInterfaceInventoryCloneInstruction(i)}
        out.Blocks[j].Term.Inputs=slices.Clone(block.Term.Inputs)
        out.Blocks[j].Term.Targets=slices.Clone(block.Term.Targets)
    }
    return out
}
func(i *typedIRInterfaceInventory) addPending(f *IRFunction,block,index int,op IRInstr,plan *typedIRStdCallPlan){
    var saved *typedIRStdCallPlan
    if plan!=nil{copy:=*plan;saved=&copy}
    i.pending=append(i.pending,typedIRInterfacePendingProof{function:f,block:block,index:index,
        actual:typedIRInterfaceInventoryCloneInstruction(op),plan:saved})
}
func(i *typedIRInterfaceInventory) sealTables(){
    p:=i.q.program
    i.types=slices.Clone(p.Types)
    for j,t:=range p.Types{
        i.types[j].Fields=slices.Clone(t.Fields)
        i.types[j].Params=slices.Clone(t.Params)
        i.types[j].Results=slices.Clone(t.Results)
    }
    i.symbols=slices.Clone(p.Symbols)
    if i.bindings!=nil{
        i.graph=i.bindings.Graph
        i.instances=slices.Clone(i.graph.instances)
        i.closures=slices.Clone(i.graph.closures)
        i.expanded=i.graph.expanded
        i.boundFunctions=maps.Clone(i.bindings.functions)
        i.boundClosures=maps.Clone(i.bindings.closures)
    }
}
func(i *typedIRInterfaceInventory) validate()error{
    if i==nil||i.finished||i.q==nil||i.q.program==nil||!i.q.inventoryPending||i.q.familyBindings!=i.bindings{
        return fmt.Errorf("missing, finished or different actual interface inventory")
    }
    q,p:=i.q,i.q.program
    if q.stock!=nil||q.directFamilies!=nil||len(q.standardUses)!=0||len(q.fmtPieces)!=0||
        len(q.deferredFmt)!=0||len(q.errorfWraps)!=0{
        return fmt.Errorf("interface inventory gained a provisional native proof or startup use")
    }
    if i.bindings!=nil{
        b:=i.bindings
        if b.Program!=p||b.Graph==nil||b.Graph!=i.graph||b.Graph.expanded!=i.expanded||
            !slices.Equal(b.Graph.instances,i.instances)||!slices.Equal(b.Graph.closures,i.closures)||
            !maps.Equal(b.functions,i.boundFunctions)||!maps.Equal(b.closures,i.boundClosures){
            return fmt.Errorf("different actual interface inventory binding graph; rebuild after growth")
        }
    }
    if len(i.bodies)!=len(p.Functions)||!reflect.DeepEqual(i.types,p.Types)||!reflect.DeepEqual(i.symbols,p.Symbols){
        return fmt.Errorf("different typed interface inventory program; rebuild after growth")
    }
    for j,saved:=range i.bodies{
        if saved.function!=p.Functions[j]||!reflect.DeepEqual(saved.actual,*saved.function){
            return fmt.Errorf("different actual interface inventory body; rebuild after growth")
        }
    }
    return nil
}

// Only local actual direct-call keys may cause provisional root
// discovery. Existing stock prepare, all other method demands and
// final binding still have their prior complete authority checks.
func(i *typedIRInterfaceInventory) localRoots()([]typedIRRoot,error){
    if err:=i.validate();err!=nil{return nil,err}
    return typedIRLocalInterfaceDemandRoots(i.q,i.directKeys)
}

// Recheck and finish the exact original physical sites in their old
// program/block/instruction order. Nothing pending becomes a use
// receipt before its actual old domain/lifetime proof succeeds; no
// native provider is prepared here. Failure leaves this inventory
// consumed; the coordinator may not reuse a partially authorized q.
func(i *typedIRInterfaceInventory) finish()(*typedIRInterfacePlanner,error){
    return i.finishWithDiagnostics(nil)
}
func(i *typedIRInterfaceInventory) finishWithDiagnostics(diagnostics *typedIRDiagnosticTxn)(*typedIRInterfacePlanner,error){
    if err:=i.validate();err!=nil{return nil,err}
    i.finished=true
    q:=i.q
    defer func(){
        i.bodies=nil;i.pending=nil;i.types=nil;i.symbols=nil
        i.instances=nil;i.closures=nil;i.boundFunctions=nil;i.boundClosures=nil
    }()
    // The inventory is scoped to the same complete lowered body
    // set and q. A subsequent dynamic demand expansion creates a new
    // inventory/q and re-proves these source/IR candidates; never keep
    // an earlier guard across a changed graph.
    if input:=q.program.dependencyCapsuleInput;input!=nil&&input.plan!=nil&&input.plan.localV5(){
        if q.guardedResourceWrap!=nil||q.familyBindings!=i.bindings||q.program.manualResourcePlan==nil{
            return nil,fmt.Errorf("different actual explicit selected guarded resource wrap inventory")
        }
        var err error
        q.guardedResourceWrap,err=prepareTypedIRGuardedResourceErrorWrap(q.program,i.bindings,q,q.program.manualResourcePlan,
            input.plan.manifest.GuardedResourceErrorWrap)
        if err!=nil{return nil,err}
        if q.guardedResourceWrap==nil{return nil,fmt.Errorf("missing actual explicit guarded resource wrap proof")}
    }
    if err:=q.processStreams.prepareFormats();err!=nil{return nil,err}
    if err:=q.inheritedFile.prepareUses(i);err!=nil{return nil,err}
    ordinaryLog,err:=prepareTypedIROrdinaryLog(q);if err!=nil{return nil,err};q.ordinaryLog=ordinaryLog
    sprintPhase:=newTypedIRDirectSprintPhase(q)
    for pendingIndex,pending:=range i.pending{
        f:=pending.function
        if f==nil||pending.block<0||pending.block>=len(f.Blocks)||
            pending.index<0||pending.index>=len(f.Blocks[pending.block].Instrs){
            return nil,fmt.Errorf("missing actual pending interface proof site")
        }
        op:=f.Blocks[pending.block].Instrs[pending.index]
        if !reflect.DeepEqual(op,pending.actual){
            return nil,fmt.Errorf("different actual pending interface proof operation")
        }
        switch op.Op{
        case IRCall:
            plan,err:=q.standardInterfaceCall(op.Symbol);if err!=nil{return nil,err}
            if (plan==nil)!=(pending.plan==nil)||plan!=nil&&*plan!=*pending.plan{
                return nil,fmt.Errorf("different actual checked native call plan in final interface proof")
            }
            if plan!=nil{
                q.demandStandardMethods(plan)
                if plan.kind==typedIRStdIOWriteString{if err:=q.proveOrdinaryIOWriteString(f,op);err!=nil{return nil,err}}
                if err:=q.withNativeReturnFamilyProof(func()error{return q.proveNativeFmtDomainWithSprintPhase(f,op,plan,sprintPhase)});err!=nil{
                    if diagnostics!=nil{diagnostics.noteInterfaceFmtFailure(i,pendingIndex,err)}
                    return nil,err
                }
                if err:=q.recordStandardUse(f.Package,op.Symbol);err!=nil{return nil,err}
            }
        case IRDefer:
            if err:=q.withNativeReturnFamilyProof(func()error{return q.planDeferredFmt(f,op)});err!=nil{return nil,err}
        case IRLoad,IRStore:
            for _,id:=range op.Places{
                if id==0||int(id)>=len(f.Places){continue}
                slot:=f.Places[id];if slot.Kind!=IRPlaceSymbol{continue}
                variant,_,err:=q.standardIOError(slot.Symbol);if err!=nil{return nil,err}
                if variant!=""{if err:=q.recordStandardUse(f.Package,slot.Symbol);err!=nil{return nil,err}}
            }
        default:
            return nil,fmt.Errorf("unexpected pending interface proof operation")
        }
    }
    // Only an independently nominated canonical ParseUint original-unit
    // effect transaction may contribute the existing testing Errorf
    // formatter proof before native stock rejoin. Others keep old order.
    if err:=typedIRNumErrorUnitInventoryFinish(q);err!=nil{return nil,err}
    q.inventoryPending=false
    return q,nil
}

func collectTypedIRInterfaceInventory(p *IRProgram,bindings ...*typedIRInstanceBindings) (*typedIRInterfaceInventory,error) {
    q:=newTypedIRInterfacePlanner(p)
    if q==nil {return nil,fmt.Errorf("missing typed interface program")}
    if len(bindings)>1{return nil,fmt.Errorf("multiple actual interface binding graphs")}
    if len(bindings)==1{
        b:=bindings[0]
        if b==nil||b.Program!=p||b.Graph==nil{return nil,fmt.Errorf("missing matching checked interface binding graph")}
        // Final native fmt may solve direct and dynamic families
        // before the stock transaction. Keep the actual already
        // lowered graph, not a newly reconstructed binding receipt.
        q.familyBindings=b
    }
    q.inventoryPending=true
    streams,err:=observeTypedIRProcessStreams(q)
    if err!=nil{
        retained,proofErr:=prepareTypedIRInheritedFileNeutral(q)
        if proofErr!=nil{return nil,proofErr}
        if retained==nil{return nil,err}
        q.inheritedFile=retained
    }else{q.processStreams=streams}
    inventory:=&typedIRInterfaceInventory{q:q,bindings:q.familyBindings,
        directKeys:map[typedIRMethodID]bool{}}
    for _,f:=range p.Functions{
        if f==nil{return nil,fmt.Errorf("missing actual typed interface source body")}
        inventory.bodies=append(inventory.bodies,typedIRInterfaceInventoryBody{function:f,actual:typedIRInterfaceInventoryCloneBody(f)})
        for bi,b:=range f.Blocks{
            for oi,i:=range b.Instrs{
                switch i.Op{
                case IRManualInvoke:
                    if p.ownedV7!=nil&&p.ownedV7.manifest.Schema==typedIROwnedV10Schema{
                        if _,err:=p.ownedV7.derivedInventoryBox(p,q,f,i);err!=nil{return nil,err}
                    }
                case IRBox,IRTypeAssert:
                    if len(i.Inputs)!=1 || i.Type==0 || int(i.Type)>=len(p.Types) {
                        return nil,fmt.Errorf("malformed typed interface conversion or assertion")
                    }
                    src,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil,err}
                    dst:=p.Types[i.Type].Go
                    if i.Op==IRBox {
                        // A proved nonescaping inherited writer has its own private
                        // stock token, not a general dynamic io.Writer value.
                        if q.processStreams.ownsInventoryBox(f,IRBlockID(bi),oi,i){continue}
                        if _,err=q.Box(src,dst);err!=nil{return nil,err}
                    }else{
                        if _,err=q.Assert(src,dst);err!=nil{return nil,err}
                    }
                case IRCall:
                    plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return nil,err}
                    if plan!=nil{
                        // Register checked method identities only. No
                        // argument proof or stock startup/operation use
                        // can be granted until the local graph is stable.
                        q.demandStandardMethods(plan)
                    }
                    inventory.addPending(f,bi,oi,i,plan)
                case IRDefer:
                    // The real deferred lifetime proof and exact native
                    // use are deliberately final, not a provisional call.
                    inventory.addPending(f,bi,oi,i,nil)
                case IRLoad,IRStore:
                    // Preserve the actual canonical variable check and
                    // method identity, but defer every import receipt.
                    for _,id:=range i.Places{
                        if id==0||int(id)>=len(f.Places){continue}
                        slot:=f.Places[id];if slot.Kind!=IRPlaceSymbol{continue}
                        if _,_,err:=q.standardIOError(slot.Symbol);err!=nil{return nil,err}
                    }
                    inventory.addPending(f,bi,oi,i,nil)
                case IRCallInterface,IRMethodRef:
                    if i.Receiver==IRReceiverConstraintInterface{
                        // T was sampled at method-value creation. The
                        // actual promoted runtime interface is reached
                        // only at invocation, so demand its checked
                        // method before dynamic root expansion.
                        method,err:=q.constraintInterfaceMethod(f,i);if err!=nil{return nil,err}
                        q.demanded[method.Method]=true
                        continue
                    }
                    if len(i.Inputs)==0 {
                        if i.Op!=IRMethodRef||len(i.Results)!=1{continue}
                        src,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,err}
                        sig,_:=src.Underlying().(*types.Signature)
                        if sig==nil||sig.Params().Len()==0{continue}
                        root:=sig.Params().At(0).Type()
                        reached,err:=typedIRSelectedReceiver(root,i.FieldPath);if err!=nil{return nil,err}
                        if _,iface:=typedIRRuntimeInterface(reached);!iface{continue}
                        // A promoted interface method expression has an
                        // explicit outer record/pointer argument. Its
                        // dynamic receiver is the checked embedded
                        // interface reached at invocation, not the outer
                        // static function parameter's method set.
                        p.TypeID(root);p.TypeID(reached)
                        fn,err:=irInterfaceMethodObject(p,i.Symbol);if err!=nil{return nil,err}
                        method,err:=q.MethodFor(reached,fn);if err!=nil{return nil,err};q.demanded[method.Method]=true
                        continue
                    }
                    src,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil,err}
                    if _,ok:=typedIRRuntimeInterface(src);!ok {
                        if i.Op==IRCallInterface{return nil,fmt.Errorf("interface call has non-interface receiver")}
                        continue
                    }
                    fn,err:=irInterfaceMethodObject(p,i.Symbol);if err!=nil{return nil,err}
                    method,err:=q.MethodFor(src,fn);if err!=nil{return nil,err};q.demanded[method.Method]=true
                    // This discovery subset does not include dynamic
                    // bound references, native/formatter callbacks or
                    // promoted/constraint receiver adaptation. Full
                    // demanded-method checking still happens later.
                    if i.Op==IRCallInterface&&i.Receiver==IRReceiverInterface&&i.Callee==0&&
                        i.Instance==0&&i.Closure==0&&i.DeclaringReceiver==0&&len(i.FieldPath)==0&&len(i.Places)==0{
                        inventory.directKeys[method.Method]=true
                    }
                }
            }
        }
    }
    inventory.sealTables()
    return inventory,nil
}
