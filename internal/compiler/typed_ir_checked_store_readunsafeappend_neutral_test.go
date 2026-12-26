package compiler

import (
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

type typedIRStoreAppendNeutralPhysical struct {
    Bytes int    `json:"bytes"`
    SHA256 string `json:"sha256"`
}

// Both positive and negative controls use actual ordinary source checking
// and common graph/IR lowering. No archived source or hand/provider grant.
func typedIRStoreAppendNeutralLoad(t *testing.T, mod,main []byte, explicitHeap bool) (*IRProgram,*typedIRInstanceBindings,*IRFunction,*types.Func,[]byte) {
    t.Helper()
    dir:=t.TempDir()
    for name,data:=range map[string][]byte{"go.mod":mod,"main.go":main}{
        if e:=os.WriteFile(filepath.Join(dir,name),data,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{
        t.Fatal("actual ordinary Store control source",e)
    }
    var heapReceipt []byte
    if explicitHeap{
        var flag string
        p.Compiler.heapClasses,heapReceipt,flag,p.Compiler.heapGoRoot=loadHeapProfile(p.Compiler.root,heapMode)
        if p.Compiler.heapClasses==""||len(heapReceipt)==0||flag!=heapBuildFlag||p.Compiler.heapGoRoot==""{t.Fatal("actual explicit existing heap-capacity profile")}
        p.Compiler.heapProfileName=heapMode
    }
    pkg:=p.Compiler.pkgs["example.test/storeappend"]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual checked Store package")}
    owner,ok:=pkg.Type.Scope().Lookup("Store").Type().(*types.Named)
    if !ok{t.Fatal("actual nominal Store type")}
    methods:=map[string]*types.Func{}
    for i:=0;i<owner.NumMethods();i++{m:=owner.Method(i);methods[m.Name()]=m}
    if methods["ReadUnsafeAppend"]==nil||methods["readTo"]==nil{t.Fatal("actual original-shaped Store/lower method pair")}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary Store method graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual common ordinary Store lowering",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary Store verifier",e)}
    ids:=b.Graph.byOrigin[methods["ReadUnsafeAppend"]]
    if len(ids)!=1{t.Fatal("actual unique ordinary Store caller")}
    f:=p.Function(b.functions[ids[0]])
    if f==nil||f.Decl==nil||f.Decl.Body==nil||len(f.Decl.Body.List)!=3{t.Fatal("actual checked source method frame")}
    return p,b,f,methods["readTo"],heapReceipt
}

func typedIRStoreAppendNeutralTuple(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,lower *types.Func)(*typedIRCheckedTupleBlankAssignmentIR,error){
    t.Helper()
    assign,ok:=f.Decl.Body.List[0].(*ast.AssignStmt)
    if !ok{t.Fatal("actual three-result entry declaration")}
    return typedIRCheckedTupleBlankAssignmentIRFor(p,p,b,f,assign,lower,1,true)
}

func TestTypedIRStoreReadUnsafeAppendOrdinaryActualSource(t *testing.T){
    dir:=filepath.Join("..","..","testdata","typed_ir","store_readunsafeappend_neutral")
    mod,e:=os.ReadFile(filepath.Join(dir,"go.mod.txt"));if e!=nil||len(mod)!=43||typedIRManualDigest(mod)!="7e454ebd47eead8b556f4c3f7a8f2862a16abd9a9f4b4c41655b9625f2ffe84f"{t.Fatal("exact Store neutral module",e)}
    main,e:=os.ReadFile(filepath.Join(dir,"main.go.txt"));if e!=nil||len(main)!=2464||typedIRManualDigest(main)!="5bdfb4035c5360b2c027a7028b4e29e618d369b41ad62053bb7ad5dd5bcc25c8"{t.Fatal("exact Store neutral source",e)}
    qualificationOut:=os.Getenv("RG_STORE_READUNSAFEAPPEND_OUT")
    p,b,f,lower,heapReceipt:=typedIRStoreAppendNeutralLoad(t,mod,main,qualificationOut!="")
    tuple,e:=typedIRStoreAppendNeutralTuple(t,p,b,f,lower)
    if e!=nil||tuple==nil||tuple.SourceAuthority||tuple.BlankIndex!=1||len(tuple.Slots)!=3||tuple.Slots[0]==0||tuple.Slots[1]!=0||tuple.Slots[2]==0||
        len(tuple.Method.ResultTypes)!=3||len(tuple.Method.Arguments)!=3||tuple.Method.Results[1]!=tuple.BlankValue{t.Fatal("actual checked triple tuple/blank bool",e)}
    byteSlice:=types.NewSlice(types.Typ[types.Uint8])
    errType:=types.Universe.Lookup("error").Type()
    expected:=[]types.Type{byteSlice,types.Typ[types.Bool],errType}
    for i,id:=range tuple.Method.ResultTypes{if id==0||int(id)>=len(p.Types)||!types.Identical(p.Types[id].Go,expected[i]){t.Fatal("different actual ordered tuple slot type",i)}}
    instance:=b.Graph.Instance(f.Instance)
    info:=instance.Package.Info
    checked,e:=typedIRCheckedTerminalByteSpreadSourceFor(info,f.Decl,instance.Origin,lower)
    if e!=nil||checked==nil||checked.SourceAuthority{t.Fatal("actual complete source terminal byte-spread shape",e)}
    semantic,e:=typedIRCheckedTerminalByteSpreadIRFor(p,p,b,f,checked)
    if e!=nil||semantic==nil||semantic.SourceAuthority||semantic.CapacityAuthority||!semantic.ConditionalNilDestination||
        semantic.Tuple.BlankValue!=tuple.BlankValue||semantic.Tuple.Method.Target!=tuple.Method.Target||
        semantic.ErrorReturn==semantic.SuccessReturn||semantic.Append.Block!=semantic.SuccessReturn{t.Fatal("actual complete common terminal byte-spread IR",e)}
    observe,ok:=instance.Package.Type.Scope().Lookup("observe").(*types.Func)
    if !ok{t.Fatal("actual neutral observer source")}
    ids:=b.Graph.byOrigin[observe]
    if len(ids)!=1{t.Fatal("actual unique ordinary observer method call")}
    caller:=p.Function(b.functions[ids[0]])
    if caller==nil||caller.Decl==nil||caller.Decl.Body==nil{t.Fatal("actual ordinary observer frame")}
    callerInfo:=b.Graph.Instance(caller.Instance).Package.Info
    var selected *ast.CallExpr
    seen:=0
    ast.Inspect(caller.Decl.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr);if !ok{return true}
        selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
        selection:=callerInfo.Selections[selector]
        if selection!=nil&&selection.Obj()==instance.Origin{selected=call;seen++}
        return true
    })
    if seen!=1{t.Fatal("actual selected ordinary Store nil caller")}
    nilCaller,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,caller,selected,semantic)
    if e!=nil||nilCaller==nil{t.Fatal("actual selected literal nil caller proof",e)}
    for _,spec:=range []struct{old,new,want string}{
        {"func (s *Store) readTo(ptr ValuePtr, dst []byte, forceCopy bool)","func (s *Store) readTo(ptr ValuePtr, dst []int, forceCopy bool)","literal nil byte-slice"},
        {"s.readTo(ptr, nil, false)","s.readTo(ptr, []byte{}, false)","boolean constant argument"},
    }{
        source:=string(main)
        if strings.Count(source,spec.old)!=1{t.Fatal("exact adjacent source control substitution")}
        changed:=[]byte(strings.Replace(source,spec.old,spec.new,1))
        np,nb,nf,nlower,_:=typedIRStoreAppendNeutralLoad(t,mod,changed,false)
        if proof,err:=typedIRStoreAppendNeutralTuple(t,np,nb,nf,nlower);err==nil||proof!=nil||!strings.Contains(err.Error(),spec.want){
            t.Fatal("actual adjacent argument scope must refuse exact neutral proof",spec.want,err)
        }
    }
    // Ordinary test runs prove source and IR without the pinned heap
    // profile. Only explicit hosted qualification requests emission.
    if qualificationOut==""{return}
    // Common ordinary production emitter. No custom Store renderer.
    inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{t.Fatal(e)}
    roots,e:=inventory.localRoots();if e!=nil||len(roots)!=0{t.Fatal("actual ordinary control local roots",e)}
    planner,e:=inventory.finish();if e!=nil{t.Fatal(e)}
    stock,e:=prepareTypedIRStock(planner,b);if e!=nil||stock==nil{t.Fatal("actual ordinary stock operations",e)}
    roots,e=planner.dynamicMethodRoots();if e!=nil||len(roots)!=0{t.Fatal("actual ordinary control dynamic roots",e)}
    if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual ordinary generic Store Rust emission",e)}
    if _,ok:=p.Compiler.files["go2rust-append-profile.json"];ok{t.Fatal("unexpected existing explicit profile file")}
    p.Compiler.files["go2rust-append-profile.json"]=heapReceipt
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary Rust component")}
    physical:=map[string]typedIRStoreAppendNeutralPhysical{};names:=[]string{}
    for name,code:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different exact actual emitted source path",name)}
        physical[name]=typedIRStoreAppendNeutralPhysical{len(code),typedIRManualDigest([]byte(code))}
        names=append(names,name)
    }
    receipt:=struct{
        Schema,Status string
        SourceFiles map[string]typedIRStoreAppendNeutralPhysical
        Tuple *typedIRCheckedTupleBlankAssignmentIR
        TerminalProof *typedIRCheckedTerminalByteSpreadIR
        NilCaller *typedIRCheckedTerminalByteSpreadNilCaller
        Append typedIRArchivedNilAppendGetIRPoint
        ErrorReturn,SuccessReturn IRBlockID
        OtherSliceNilRefused,NonliteralSliceRefused,GeneratedWholeNeutral,RuntimeExecuted bool
        HeapProfile json.RawMessage
        PhysicalFiles map[string]typedIRStoreAppendNeutralPhysical
    }{"typed-ir-ordinary-store-readunsafeappend-neutral-source-ir-emission/v1","checked_actual_ordinary_store_tuple_error_append_source_ir_emitted_not_executed",
        map[string]typedIRStoreAppendNeutralPhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        tuple,semantic,nilCaller,semantic.Append,semantic.ErrorReturn,semantic.SuccessReturn,true,true,true,false,json.RawMessage(heapReceipt),physical}
    sort.Strings(names)
    if out:=qualificationOut;out!=""{
        if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute generic control output")}
        parent,e:=filepath.EvalSymlinks(filepath.Dir(out));if e!=nil||parent!=filepath.Dir(out){t.Fatal("exact ordinary control output parent",e)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("ordinary control output already exists")}
        if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("ordinary control receipt exists")}
        if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
        for _,name:=range names{
            target:=filepath.Join(out,filepath.FromSlash(name))
            if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
            if e=os.WriteFile(target,[]byte(p.Compiler.files[name]),0600);e!=nil{t.Fatal(e)}
        }
        raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{t.Fatal(e)}
        if e=os.WriteFile(out+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
    }
}

 // This separate source/IR test does not emit or run the prior fixture.
 // The first source call contributes independent dominating same-type SSA
 // operands; replacing the second call's checked operands remains ordinary
 // structurally valid SSA but loses its source provenance.
func TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance(t *testing.T){
    dir:=filepath.Join("..","..","testdata","typed_ir","store_readunsafeappend_neutral")
    mod,e:=os.ReadFile(filepath.Join(dir,"go.mod.txt"));if e!=nil||typedIRManualDigest(mod)!="7e454ebd47eead8b556f4c3f7a8f2862a16abd9a9f4b4c41655b9625f2ffe84f"{t.Fatal("exact neutral module",e)}
    main,e:=os.ReadFile(filepath.Join(dir,"main.go.txt"));if e!=nil||typedIRManualDigest(main)!="5bdfb4035c5360b2c027a7028b4e29e618d369b41ad62053bb7ad5dd5bcc25c8"{t.Fatal("exact neutral source",e)}
    old:="s:=&Store{}"
    changed:=`s:=&Store{}
    provenanceControl(s,&Store{},ValuePtr{Offset:123,Length:1,FileID:3},ValuePtr{Offset:124,Length:1,FileID:3})
    mutableControl(s,&Store{},ValuePtr{Offset:125,Length:1,FileID:3})
    s.receiverControl(&Store{},ValuePtr{Offset:126,Length:1,FileID:3})`
    added:=`
func provenanceControl(s,other *Store,ptr,otherPtr ValuePtr){
    _,_=other.ReadUnsafeAppend(otherPtr,nil)
    _,_=s.ReadUnsafeAppend(ptr,nil)
}
func mutableControl(s,other *Store,ptr ValuePtr){
    s=other
    _,_=s.ReadUnsafeAppend(ptr,nil)
}
func(s *Store) receiverControl(other *Store,ptr ValuePtr){
    _,_=s.ReadUnsafeAppend(ptr,nil)
}
`
    if strings.Count(string(main),old)!=1{t.Fatal("exact adjacent observer source")}
    p,b,f,lower,_:=typedIRStoreAppendNeutralLoad(t,mod,[]byte(strings.Replace(string(main),old,changed,1)+added),false)
    inst:=b.Graph.Instance(f.Instance)
    checked,e:=typedIRCheckedTerminalByteSpreadSourceFor(inst.Package.Info,f.Decl,inst.Origin,lower)
    if e!=nil{t.Fatal(e)}
    semantic,e:=typedIRCheckedTerminalByteSpreadIRFor(p,p,b,f,checked)
    if e!=nil{t.Fatal(e)}
    callerForOrigin:=func(origin *types.Func)(*IRFunction,[]*ast.CallExpr){
        if origin==nil{t.Fatal("checked caller origin")}
        ids:=b.Graph.byOrigin[origin]
        if len(ids)!=1{t.Fatal("unique caller instance",origin.Name())}
        caller:=p.Function(b.functions[ids[0]])
        if caller==nil{t.Fatal("actual caller",origin.Name())}
        info:=b.Graph.Instance(caller.Instance).Package.Info
        var calls []*ast.CallExpr
        ast.Inspect(caller.Body,func(n ast.Node)bool{
            call,ok:=n.(*ast.CallExpr);if !ok{return true}
            sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
            if s:=info.Selections[sel];s!=nil&&s.Obj()==inst.Origin{calls=append(calls,call)}
            return true
        })
        return caller,calls
    }
    callerFor:=func(name string)(*IRFunction,[]*ast.CallExpr){
        origin,ok:=inst.Package.Type.Scope().Lookup(name).(*types.Func)
        if !ok{t.Fatal("checked caller origin",name)}
        return callerForOrigin(origin)
    }
    caller,calls:=callerFor("provenanceControl")
    if len(calls)!=2{t.Fatal("two actual source calls")}
    first,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,caller,calls[0],semantic)
    if e!=nil||first==nil{t.Fatal("first actual original operand proof",e)}
    second,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,caller,calls[1],semantic)
    if e!=nil||second==nil{t.Fatal("second actual original operand proof",e)}
    if first.Call.Block!=second.Call.Block||first.Call.Instruction>=second.Method.Instruction{t.Fatal("same block independent dominating actual operand samples")}
    firstMethod:=&caller.Blocks[first.Method.Block].Instrs[first.Method.Instruction]
    secondMethod:=&caller.Blocks[second.Method.Block].Instrs[second.Method.Instruction]
    firstCall:=&caller.Blocks[first.Call.Block].Instrs[first.Call.Instruction]
    secondCall:=&caller.Blocks[second.Call.Block].Instrs[second.Call.Instruction]
    for _,row:=range []struct{name,want string; from,to *IRInstr}{
        {"receiver","actual original checked receiver SSA sample",firstMethod,secondMethod},
        {"forwarded","actual original checked forwarded argument SSA sample",firstCall,secondCall},
    }{
        t.Run(row.name,func(t *testing.T){
            prior,alternate:=row.to.Inputs[0],row.from.Inputs[0]
            if prior==alternate||!types.Identical(typedIRMethodSiteValueType(p,caller,prior),typedIRMethodSiteValueType(p,caller,alternate)){t.Fatal("actual distinct same-type SSA samples")}
            // Replace the input slice, rather than mutate the shared backing
            // storage, and restore the exact checked original IR afterwards.
            original:=row.to.Inputs
            defer func(){row.to.Inputs=original}()
            row.to.Inputs=append([]IRValueID{},original...)
            row.to.Inputs[0]=alternate
            if e:=verifyTypedIRFunction(p,caller);e!=nil{t.Fatal("adverse same-type dominating operand should remain structurally valid",e)}
            if proof,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,caller,calls[1],semantic);proof!=nil||e==nil||!strings.Contains(e.Error(),row.want){t.Fatal("must reject actual source operand substitution",row.want,e)}
        })
    }
    if _,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,caller,calls[1],semantic);e!=nil{t.Fatal("restored original source and IR",e)}
    if len(caller.Params)!=4{t.Fatal("actual four checked ordinary formals")}
    for _,row:=range []struct{name string; a,z int}{
        {"same_type_receiver_parameter_ordinal",0,1},
        {"same_type_forwarded_parameter_ordinal",2,3},
    }{
        t.Run(row.name,func(t *testing.T){
            original:=caller.Params
            a,z:=original[row.a],original[row.z]
            if a==z||!types.Identical(p.Types[p.Symbols[a].Type].Go,p.Types[p.Symbols[z].Type].Go){t.Fatal("actual distinct same-type formal slots")}
            defer func(){caller.Params=original}()
            caller.Params=append([]IRSymbolID{},original...)
            caller.Params[row.a],caller.Params[row.z]=z,a
            if e:=verifyTypedIRFunction(p,caller);e!=nil{t.Fatal("same-type formal permutation must remain structurally valid",e)}
            if proof,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,caller,calls[1],semantic);proof!=nil||e==nil||!strings.Contains(e.Error(),"exact checked ordered caller formals and separate receiver"){t.Fatal("wrong actual checked formal ordinal must refuse",e)}
        })
    }
    t.Run("separate_method_receiver_ordinal",func(t *testing.T){
        sig,ok:=inst.Origin.Type().(*types.Signature)
        if !ok||sig.Recv()==nil{t.Fatal("actual Store receiver type")}
        sel:=types.NewMethodSet(sig.Recv().Type()).Lookup(inst.Package.Type,"receiverControl")
        if sel==nil{t.Fatal("actual source receiver method")}
        origin,ok:=sel.Obj().(*types.Func)
        if !ok{t.Fatal("actual receiver control origin")}
        method,mcalls:=callerForOrigin(origin)
        if len(mcalls)!=1||method.Receiver==0||len(method.Params)!=2{t.Fatal("actual source receiver and formals")}
        if _,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,method,mcalls[0],semantic);e!=nil{t.Fatal("actual separate source receiver binding",e)}
        original,recv:=method.Params,method.Receiver
        other:=original[0]
        if other==recv||!types.Identical(p.Types[p.Symbols[recv].Type].Go,p.Types[p.Symbols[other].Type].Go){t.Fatal("actual distinct same-type receiver and parameter")}
        defer func(){method.Receiver=recv;method.Params=original}()
        method.Params=append([]IRSymbolID{},original...)
        method.Receiver,method.Params[0]=other,recv
        if e:=verifyTypedIRFunction(p,method);e!=nil{t.Fatal("same-type receiver/formal permutation must remain structurally valid",e)}
        if proof,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,method,mcalls[0],semantic);proof!=nil||e==nil||!strings.Contains(e.Error(),"exact checked ordered caller formals and separate receiver"){t.Fatal("actual source receiver is separate from incoming parameter",e)}
    })
    t.Run("same receiver load moved across reaching write",func(t *testing.T){
        mutable,calls:=callerFor("mutableControl")
        if len(calls)!=1||len(mutable.Params)!=3{t.Fatal("actual mutable caller")}
        slot:=mutable.Params[0]
        // The real source write means this shape is conservatively out of
        // scope even before mutation. The former slot-only proof admitted it.
        if proof,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,mutable,calls[0],semantic);proof!=nil||e==nil||!strings.Contains(e.Error(),"immutable checked operand source formals"){t.Fatal("actual mutable source formal must refuse",e)}
        var callPoint typedIRArchivedNilAppendGetActualInstr
        var methodPoint typedIRArchivedNilAppendGetActualInstr
        count:=0
        for _,bb:=range mutable.Blocks[1:]{for j,i:=range bb.Instrs{
            if i.Op==IRCall&&i.Span==p.SpanNode(calls[0]){
                callPoint=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span},i};count++
            }
        }}
        if count!=1{t.Fatal("unique mutable actual call")}
        count=0
        for _,bb:=range mutable.Blocks[1:]{for j,i:=range bb.Instrs{
            if i.Op==IRMethodRef&&len(i.Results)==1&&i.Results[0]==callPoint.op.Callee{
                methodPoint=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span},i};count++
            }
        }}
        if count!=1||methodPoint.point.Block!=callPoint.point.Block||len(methodPoint.op.Inputs)!=1{t.Fatal("actual mutable method reference")}
        receiver:=methodPoint.op.Inputs[0]
        block:=&mutable.Blocks[methodPoint.point.Block]
        loadIndex,storeIndex:=-1,-1
        for j,i:=range block.Instrs{
            if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(mutable.Places){continue}
            place:=mutable.Places[i.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol!=slot{continue}
            if i.Op==IRStore{if storeIndex!=-1{t.Fatal("multiple reaching writes")};storeIndex=j}
            if i.Op==IRLoad&&len(i.Results)==1&&i.Results[0]==receiver{if loadIndex!=-1{t.Fatal("multiple receiver loads")};loadIndex=j}
        }
        if storeIndex<0||loadIndex<=storeIndex||loadIndex>=methodPoint.point.Instruction{t.Fatal("actual original store then receiver load")}
        original:=block.Instrs
        defer func(){block.Instrs=original}()
        block.Instrs=append([]IRInstr{},original...)
        sample:=block.Instrs[loadIndex]
        copy(block.Instrs[storeIndex+1:loadIndex+1],block.Instrs[storeIndex:loadIndex])
        block.Instrs[storeIndex]=sample
        if e:=verifyTypedIRFunction(p,mutable);e!=nil{t.Fatal("same SSA/span receiver moved before reaching write remains structurally valid",e)}
        if proof,e:=typedIRCheckedTerminalByteSpreadNilCallerFor(p,p,b,mutable,calls[0],semantic);proof!=nil||e==nil||!strings.Contains(e.Error(),"immutable checked operand source formals"){t.Fatal("moved original receiver load across same-slot write must refuse",e)}
    })
}
