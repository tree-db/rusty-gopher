package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strings"
)

// Render only the same locally verified no-cut descriptor body, through
// ordinary checked Rust memory operations. The projection is private and
// has no cut trait, provider, full layout, or application authority.
func typedIRObserveFocusedRootDescriptorFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(out *typedIRFocusedRootCutFragmentReceipt){
    root:="";if plan!=nil&&plan.root!=nil{root=plan.root.row.ID}
    refuse:=func(reason string)*typedIRFocusedRootCutFragmentReceipt{return &typedIRFocusedRootCutFragmentReceipt{
        Schema:"go2rust-focused-root-cut-rust-fragment/v1",Root:root,Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private root descriptor renderer interrupted")}}()
    receipt,err:=typedIREmitFocusedRootDescriptorFragment(l,entries,physical,p,b,f,plan,local,budget)
    if err!=nil{return refuse(err.Error())}
    return receipt
}

func typedIREmitFocusedRootDescriptorFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedRootCutFragmentReceipt,error){return nil,fmt.Errorf("unproved private root descriptor Rust fragment: %s",reason)}
    if l==nil||p==nil||l.c!=p.Compiler||p.IntBits!=64||b==nil||b.Program!=p||f==nil||plan==nil||plan.descriptor==nil||local==nil||budget==nil||
        !plan.matchesGraph(b.Graph,plan.root)||local.Status!="local_ir_checked"||local.Declaration==nil||*local.Declaration!=plan.root.row||
        local.StartupExpanded||local.EmissionAuthority||local.ProviderAuthority||local.ReceiverDescriptor==nil||local.ReceiverDescriptor.EmissionAuthority||
        len(p.Functions)!=1||p.Functions[0]!=f||p.Entry!=0||len(p.InitPackages)!=0||p.manualPlan!=nil||p.externalPlan!=nil||p.archiveSource!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||f.Receiver==0||len(f.Captures)!=0||len(f.CapturedCells)!=0||len(plan.targets)!=0||len(local.Calls)!=0||
        len(plan.readIndexes)!=0||len(plan.errorReads)!=0||local.Instructions<=0||local.Blocks!=len(f.Blocks)-1||local.Places!=len(f.Places)-1||local.Values!=len(f.Values)-1{
        return fail("same actual ordinary verified no-cut root")
    }
    if err:=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    checked,err:=typedIRArchiveFocusRootCutSource(l,entries,physical,plan.root,plan.focus,map[string]*typedIRArchiveFocusDecl{},budget)
    if err!=nil{return nil,err}
    if checked==nil||checked.descriptor==nil||!reflect.DeepEqual(checked.descriptor,plan.descriptor)||
        !reflect.DeepEqual(checked.fields,plan.fields)||!reflect.DeepEqual(checked.calls,plan.calls){return fail("same independent checked descriptor source plan")}
    exact,err:=checked.verifiedIR(p,b,f,budget);if err!=nil{return nil,err}
    if exact==nil||!reflect.DeepEqual(exact,local){return fail("same exact rejoined physical descriptor IR")}
    writes,err:=typedIRFocusedRootCutWrites(p,f,checked,local);if err!=nil{return nil,err}
    if len(writes)!=local.ReceiverDescriptor.DescriptorStores{return fail("complete checked receiver descriptor write set")}
    e:=irRustEmitter{p:p,fn:f}
    // The reused nominal-record projection's existing optional error
    // set is empty: no error/call rendering hook is used for this body.
    pe:=irRustEmitter{p:p,fn:f,focusedRootCutFragment:&typedIRFocusedRootCutFragment{p:p,f:f,errors:map[IRTypeID]bool{}}}
    q:=&typedIRFocusedRootCutTypeProjection{l:l,p:p,f:f,e:pe,entries:entries,physical:physical,fields:map[IRTypeID]map[int]bool{},
        full:map[IRTypeID]bool{},opaqueAllowed:map[IRTypeID]bool{},seen:map[IRTypeID]uint8{},records:map[IRTypeID]bool{},owners:map[*types.Package]bool{}}
    for _,field:=range local.Fields{
        if field.Place==0||int(field.Place)>=len(f.Places){return fail("actual descriptor field place")}
        pl:=f.Places[field.Place]
        if pl.Kind!=IRPlaceField||pl.Parent!=field.Parent||pl.Parent==0||int(pl.Parent)>=len(f.Places)||len(pl.Field)!=1||pl.Field[0]!=field.Ordinal{return fail("checked descriptor field projection")}
        parent:=f.Places[pl.Parent].Type
        if q.fields[parent]==nil{q.fields[parent]=map[int]bool{}}
        q.fields[parent][field.Ordinal]=true
    }
    abi:=func(id IRTypeID)(typedIRFocusedMethodFragmentABI,error){
        if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{return typedIRFocusedMethodFragmentABI{},fmt.Errorf("missing checked descriptor ABI type")}
        goText,err:=budget.typeText(p.Types[id].Go);if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        rt,err:=e.rustType(id);if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        if err=budget.spendReceipt(0,goText,rt);err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rt},nil
    }
    for _,id:=range append(append(append([]IRSymbolID{f.Receiver},f.Params...),f.Results...),f.Locals...){
        if id==0||int(id)>=len(p.Symbols){return fail("actual descriptor storage symbol")}
        if err=q.demand(p.Symbols[id].Type,false);err!=nil{return nil,err}
    }
    for _,v:=range f.Values[1:]{if err=q.demand(v.Type,false);err!=nil{return nil,err}}
    for _,pl:=range f.Places[1:]{if err=q.demand(pl.Type,false);err!=nil{return nil,err}}
    if err=q.demand(f.Signature,false);err!=nil{return nil,err}
    typesRust,records,err:=q.renderRecords(budget);if err!=nil{return nil,err}
    receiver,err:=abi(p.Symbols[f.Receiver].Type);if err!=nil{return nil,err}
    params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{item,e:=abi(p.Symbols[id].Type);if e!=nil{return nil,e};params=append(params,item)}
    signature:=p.Types[f.Signature]
    if signature.Kind!=IRTypeSignature||len(signature.Results)!=1{return fail("same exact descriptor result signature")}
    for _,id:=range signature.Results{item,e:=abi(id);if e!=nil{return nil,e};results=append(results,item)}
    if len(results)!=1{return fail("same exact descriptor result ABI")}
    raw,err:=e.function(f);if err!=nil{return nil,err}
    if len(raw)==0||len(raw)>128<<10||!strings.HasPrefix(raw,"pub fn "+e.unqualified(f.Symbol)+"(")||
        strings.Contains(raw,"RootCuts")||strings.Contains(raw,"go_root_cut_abi"){return fail("actual ordinary descriptor renderer without cut trait")}
    if err:=typedIRFocusedRootCutFinalDeclaration(l,plan.root,budget);err!=nil{return nil,err}
    combined:=raw+typesRust
    needed:=false
    for at:=0;;{
        j:=strings.Index(combined[at:],"crate::");if j<0{break}
        at+=j+len("crate::");tail:=combined[at:];end:=strings.Index(tail,"::");if end<0{return fail("different actual private module reference")}
        switch tail[:end]{case "go_memory_types":case "go_memory":needed=true;default:return fail("unproved private descriptor module "+tail[:end])}
        at+=end+2
    }
    if !needed{return fail("missing actual ordinary descriptor memory")}
    assets:=[]typedIRFocusedMethodFragmentAsset{{Path:"go_memory.rs",SHA256:externalSHA([]byte(genericMemoryRuntime))}}
    if err=budget.spendReceipt(len(records)+len(writes),raw,typesRust);err!=nil{return nil,err}
    return &typedIRFocusedRootCutFragmentReceipt{Schema:"go2rust-focused-root-cut-rust-fragment/v1",Status:"fragment_rendered",Root:plan.root.row.ID,
        RustSymbol:e.unqualified(f.Symbol),Rust:raw,RustSHA256:externalSHA([]byte(raw)),TypesRust:typesRust,TypesRustSHA256:externalSHA([]byte(typesRust)),
        Receiver:receiver,Params:params,Results:results,Records:records,Writes:writes,RuntimeAssets:assets,FullRootControl:true},nil
}
