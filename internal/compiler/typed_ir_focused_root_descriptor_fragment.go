package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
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
    if err:=typedIRFocusedRootDescriptorRenderedProof(raw,externalSHA([]byte(raw)),typesRust,externalSHA([]byte(typesRust)),p,f,records,writes);err!=nil{return nil,err}
    if err:=typedIRFocusedRootCutFinalDeclaration(l,plan.root,budget);err!=nil{return nil,err}
    combined,err:=typedIRRustCodeOnly(raw+typesRust);if err!=nil{return fail("different lexical private descriptor source")}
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

 // Independent compact postcondition for the same ordinary verified
 // descriptor emitter. Exact source/IR operands have already been
 // authenticated. This joins the generated direct-arm branch polarity,
 // ordered field stores and return values to that actual CFG and
 // independently rebuilds the entire retained projected record module.
 func typedIRFocusedRootDescriptorRenderedProof(raw,rawSHA,typesRust,typesSHA string,p *IRProgram,f *IRFunction,
    records []typedIRFocusedRootCutRecord,writes []typedIRFocusedRootCutWrite)error{
    fail:=func()error{return fmt.Errorf("different rendered private descriptor CFG or projected record")}
    if f==nil||len(records)==0||len(raw)==0||len(raw)>128<<10||len(typesRust)==0||len(typesRust)>96<<10||
        externalSHA([]byte(raw))!=rawSHA||externalSHA([]byte(typesRust))!=typesSHA{return fail()}
    recordsByType,e:=typedIRFocusedRootDescriptorRecordProof(typesRust,typesSHA,records);if e!=nil{return e}
    if p==nil||p.IntBits!=64||f.Receiver==0||len(f.Results)!=1{return fail()}
    e0:=irRustEmitter{p:p,fn:f}
    validValue:=func(id IRValueID)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id}
    validPlace:=func(id IRPlaceID)bool{return id!=0&&int(id)<len(f.Places)&&f.Places[id].ID==id}
    val:=func(id IRValueID)string{return fmt.Sprintf("t_%d",id)}
    ty:=func(id IRTypeID)(string,error){if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{return "",fail()};return e0.rustType(id)}
    integer:=func(id IRValueID)bool{return validValue(id)&&f.Values[id].Type!=0&&int(f.Values[id].Type)<len(p.Types)&&typedIRArchiveRootCutInteger(p.Types[f.Values[id].Type].Go)}
    slice:=func(id IRValueID)bool{return validValue(id)&&f.Values[id].Type!=0&&int(f.Values[id].Type)<len(p.Types)&&typedIRArchiveRootDescriptorSlice(p.Types[f.Values[id].Type].Go)}
    actualArgs:=append([]IRSymbolID{f.Receiver},f.Params...)
    args:=map[IRSymbolID]bool{}
    for _,id:=range actualArgs{if id==0||int(id)>=len(p.Symbols)||args[id]||p.Symbols[id].Global||p.Symbols[id].External{return fail()};args[id]=true}
    placeExpr:=func(id IRPlaceID)(string,error){
        if !validPlace(id){return "",fail()}
        pl:=f.Places[id]
        if pl.Kind==IRPlaceSymbol{
            if !args[pl.Symbol]||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return "",fail()}
            return "("+e0.local(pl.Symbol)+")",nil
        }
        if pl.Kind!=IRPlaceField||!validPlace(pl.Parent)||len(pl.Field)!=1{return "",fail()}
        parent:=f.Places[pl.Parent];record:=recordsByType[parent.Type];ordinal:=pl.Field[0]
        if parent.Kind!=IRPlaceDeref||!validValue(parent.Base)||record.Type==0||ordinal<0||ordinal>=len(record.Fields){return "",fail()}
        member:=record.Fields[ordinal]
        if member.RustName==""||member.RustType==""{return "",fail()}
        return fmt.Sprintf("(((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s))",parent.Base,ordinal,member.RustName,member.RustName),nil
    }
    type site struct{block IRBlockID;index int}
    writeSites:=map[site]typedIRFocusedRootCutWrite{}
    seenPlaces:=map[IRPlaceID]bool{}
    for _,w:=range writes{
        k:=site{w.Block,w.Instruction}
        if w.Block==0||int(w.Block)>=len(f.Blocks)||w.Instruction<0||w.Instruction>=len(f.Blocks[w.Block].Instrs)||
            !validPlace(w.Field.Place)||seenPlaces[w.Field.Place]||writeSites[k].Value!=0||!validValue(w.Value){return fail()}
        pl:=f.Places[w.Field.Place]
        if pl.Kind!=IRPlaceField||!validPlace(pl.Parent)||len(pl.Field)!=1||pl.Field[0]!=w.Field.Ordinal{return fail()}
        record:=recordsByType[f.Places[pl.Parent].Type]
        if record.Type==0||w.Field.Ordinal<0||w.Field.Ordinal>=len(record.Fields){return fail()}
        field:=record.Fields[w.Field.Ordinal]
        if field.GoName!=w.Field.Name||field.GoType!=w.Field.Type||field.RustName==""{return fail()}
        writeSites[k]=w;seenPlaces[w.Field.Place]=true
    }
    expected:=map[IRBlockID][]string{}
    seenValues:=map[IRValueID]bool{}
    seenWrites:=map[site]bool{}
    for _,block:=range f.Blocks[1:]{
        expected[block.ID]=[]string{}
        for at,op:=range block.Instrs{
            k:=site{block.ID,at}
            if op.Op==IRStore{
                w,ok:=writeSites[k]
                if !ok||seenWrites[k]||len(op.Results)!=0||len(op.Places)!=1||op.Places[0]!=w.Field.Place||
                    len(op.Inputs)!=1||op.Inputs[0]!=w.Value||!slice(w.Value){return fail()}
                pl,x:=placeExpr(op.Places[0]);if x!=nil{return fail()}
                expected[block.ID]=append(expected[block.ID],pl+".store(("+val(w.Value)+").clone());")
                seenWrites[k]=true;continue
            }
            if len(op.Results)!=1||!validValue(op.Results[0])||seenValues[op.Results[0]]||writeSites[k].Value!=0{return fail()}
            id:=op.Results[0];seenValues[id]=true
            for _,input:=range op.Inputs{if !validValue(input){return fail()}}
            rt,x:=ty(f.Values[id].Type);if x!=nil{return fail()}
            expression:=""
            switch op.Op{
            case IRLoad:
                if len(op.Inputs)!=0||len(op.Places)!=1{return fail()}
                pl,x:=placeExpr(op.Places[0]);if x!=nil{return fail()};expression=pl+".load()"
            case IRConst:
                if !integer(id)||len(op.Inputs)!=0||len(op.Places)!=0||op.Constant==nil||op.Constant.Kind()!=constant.Int{return fail()}
                if strings.HasPrefix(rt,"i"){n,ok:=constant.Int64Val(op.Constant);if !ok{return fail()};expression=fmt.Sprintf("(%d%s)",n,rt)
                }else if strings.HasPrefix(rt,"u"){n,ok:=constant.Uint64Val(op.Constant);if !ok{return fail()};expression=fmt.Sprintf("(%d%s)",n,rt)
                }else{return fail()}
            case IRConvert:
                if len(op.Inputs)!=1||len(op.Places)!=0||!integer(id)||!integer(op.Inputs[0]){return fail()}
                from,x:=ty(f.Values[op.Inputs[0]].Type);if x!=nil{return fail()}
                if from==rt{expression=val(op.Inputs[0])+".clone()"}else{expression="("+val(op.Inputs[0])+" as "+rt+")"}
            case IRCap:
                if len(op.Inputs)!=1||len(op.Places)!=0||!integer(id)||!slice(op.Inputs[0]){return fail()}
                expression="("+val(op.Inputs[0])+").cap()"
            case IRBinary:
                if len(op.Inputs)!=2||len(op.Places)!=0||rt!="bool"||!integer(op.Inputs[0])||!integer(op.Inputs[1]){return fail()}
                switch op.Token{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return fail()}
                expression=fmt.Sprintf("(t_%d %s t_%d)",op.Inputs[0],op.Token.String(),op.Inputs[1])
            case IRZero:
                if !slice(id)||op.Symbol!=0||op.Callee!=0||len(op.Inputs)!=0||len(op.Places)!=0{return fail()}
                expression="<"+rt+">::default()"
            case IRComposite:
                if !slice(id)||len(op.Inputs)!=0||len(op.Places)!=0||len(op.CompositeKeys)!=0||op.Index!=0{return fail()}
                expression="{ let __rg_composite: "+rt+" = crate::go_memory::Slice::make(0, 0); __rg_composite }"
            case IRMake:
                if !slice(id)||len(op.Inputs)!=1||len(op.Places)!=0||!integer(op.Inputs[0]){return fail()}
                size:="i64::try_from("+val(op.Inputs[0])+".clone()).unwrap_or(-1)"
                expression="crate::go_memory::Slice::make("+size+", "+size+")"
            case IRSliceView:
                if !slice(id)||len(op.Inputs)!=2||len(op.Places)!=0||op.BoundMask!=2||!slice(op.Inputs[0])||!integer(op.Inputs[1]){return fail()}
                size:="i64::try_from("+val(op.Inputs[1])+".clone()).unwrap_or(-1)"
                expression="("+val(op.Inputs[0])+").view(None, Some("+size+"), None)"
            default:return fail()
            }
            expected[block.ID]=append(expected[block.ID],val(id)+" = "+expression+";")
        }
        term:=block.Term
        switch term.Kind{
        case IRJump:
            if len(term.Inputs)!=0||len(term.Targets)!=1{return fail()}
            expected[block.ID]=append(expected[block.ID],fmt.Sprintf("pc = %d;",term.Targets[0]))
        case IRBranch:
            if len(term.Inputs)!=1||len(term.Targets)!=2||!validValue(term.Inputs[0]){return fail()}
            expected[block.ID]=append(expected[block.ID],fmt.Sprintf("pc = if t_%d { %d } else { %d };",term.Inputs[0],term.Targets[0],term.Targets[1]))
        case IRReturn:
            if term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=0||!slice(term.Inputs[0]){return fail()}
            expected[block.ID]=append(expected[block.ID],fmt.Sprintf("return t_%d.clone();",term.Inputs[0]))
        default:return fail()
        }
    }
    if len(seenValues)!=len(f.Values)-1||len(seenWrites)!=len(writeSites){return fail()}
    // Reconstruct the bounded private memory-frame prelude from actual
    // IR symbols and types. Every other code-bearing line, including a
    // branch-skipping continue or an outer rebind, must be absent.
    params:=[]string{}
    for _,id:=range actualArgs{rt,x:=ty(p.Symbols[id].Type);if x!=nil{return fail()};params=append(params,"mut "+e0.local(id)+": "+rt)}
    resultType,x:=ty(p.Symbols[f.Results[0]].Type);if x!=nil{return fail()}
    outside:=[]string{"pub fn "+e0.unqualified(f.Symbol)+"("+strings.Join(params,", ")+") -> "+resultType+" {"}
    for _,id:=range actualArgs{name:=e0.local(id);outside=append(outside,"let mut "+name+" = crate::go_memory::Place::new("+name+");")}
    seenSlots:=map[IRSymbolID]bool{}
    for id:=range args{seenSlots[id]=true}
    for _,id:=range append(append([]IRSymbolID{},f.Results...),f.Locals...){
        if seenSlots[id]{continue};seenSlots[id]=true
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Global||p.Symbols[id].External{return fail()}
        rt,x:=ty(p.Symbols[id].Type);if x!=nil{return fail()}
        z,x:=e0.zero(p.Symbols[id].Type);if x!=nil{return fail()}
        outside=append(outside,"let mut "+e0.local(id)+": crate::go_memory::Place<"+rt+"> = crate::go_memory::Place::new("+z+");")
    }
    for _,v:=range f.Values[1:]{rt,x:=ty(v.Type);if x!=nil{return fail()};z,x:=e0.zero(v.Type);if x!=nil{return fail()}
        outside=append(outside,"let mut "+val(v.ID)+": "+rt+" = "+z+";")
    }
    outside=append(outside,fmt.Sprintf("let mut pc: u32 = %d;",f.Entry),"loop {","_ => unreachable!(\"invalid Go IR program counter\"),","}","}","}")
    return typedIRFocusedRootDescriptorDispatchProof(raw,rawSHA,len(f.Blocks)-1,f.Entry,expected,outside)
 }

 func typedIRFocusedRootDescriptorRecordProof(typesRust,typesSHA string,records []typedIRFocusedRootCutRecord)(map[IRTypeID]typedIRFocusedRootCutRecord,error){
    fail:=func()error{return fmt.Errorf("different rendered private descriptor record module")}
    if len(records)==0||len(typesRust)==0||len(typesRust)>96<<10||externalSHA([]byte(typesRust))!=typesSHA{return nil,fail()}
    recordsByType:=map[IRTypeID]typedIRFocusedRootCutRecord{}
    var module strings.Builder
    for _,r:=range records{
        if r.Type==0||recordsByType[r.Type].Type!=0||r.RustName==""||len(r.Fields)==0{return nil,fail()}
        recordsByType[r.Type]=r
        var buf strings.Builder
        fmt.Fprintf(&buf,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",r.RustName)
        for ordinal,field:=range r.Fields{
            if ordinal!=field.Ordinal||field.GoName==""||field.GoType==""{return nil,fail()}
            if field.Disposition=="omitted_nonobserved"{
                if field.RustName!=""||field.RustType!=""{return nil,fail()};continue
            }
            if (field.Disposition!="root_projected"&&field.Disposition!="complete_checked_data")||field.RustName==""||field.RustType==""{return nil,fail()}
            fmt.Fprintf(&buf,"    pub %s: %s,\n",field.RustName,field.RustType)
        }
        buf.WriteString("}\n");one:=buf.String()
        if externalSHA([]byte(one))!=r.RustSHA256{return nil,fail()}
        module.WriteString(one);module.WriteByte('\n')
    }
    if module.String()!=typesRust{return nil,fail()}
    return recordsByType,nil
 }

 func typedIRFocusedRootDescriptorDispatchProof(raw,rawSHA string,count int,entry IRBlockID,expected map[IRBlockID][]string,expectedOutside []string)error{
    fail:=func()error{return fmt.Errorf("different rendered private descriptor dispatch")}
    if len(raw)==0||len(raw)>128<<10||externalSHA([]byte(raw))!=rawSHA||count<=0||len(expected)!=count||len(expectedOutside)==0{return fail()}
    dispatch,outside,err:=typedIRFocusedRootCutDispatchLines(raw,count,entry);if err!=nil{return fail()}
    actualOutside:=[]string{}
    for _,row:=range outside{if row.code!=""{actualOutside=append(actualOutside,row.raw)}}
    if !reflect.DeepEqual(actualOutside,expectedOutside){return fail()}
    for id,want:=range expected{
        lines,ok:=dispatch[id];if !ok||len(lines)==0||len(want)==0{return fail()}
        got:=[]string{}
        for _,row:=range lines{if row.code!=""{if !row.direct{return fail()};got=append(got,row.raw)}}
        if !reflect.DeepEqual(got,want){return fail()}
    }
    return nil
 }
