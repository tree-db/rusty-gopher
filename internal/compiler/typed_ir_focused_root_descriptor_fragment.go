package compiler

import (
    "fmt"
    "go/ast"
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
    if err:=typedIRFocusedRootDescriptorRenderedProof(raw,externalSHA([]byte(raw)),typesRust,externalSHA([]byte(typesRust)),f,records,writes);err!=nil{return nil,err}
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
 func typedIRFocusedRootDescriptorRenderedProof(raw,rawSHA,typesRust,typesSHA string,f *IRFunction,
    records []typedIRFocusedRootCutRecord,writes []typedIRFocusedRootCutWrite)error{
    fail:=func()error{return fmt.Errorf("different rendered private descriptor CFG or projected record")}
    if f==nil||len(records)==0||len(raw)==0||len(raw)>128<<10||len(typesRust)==0||len(typesRust)>96<<10||
        externalSHA([]byte(raw))!=rawSHA||externalSHA([]byte(typesRust))!=typesSHA{return fail()}
    recordsByType,e:=typedIRFocusedRootDescriptorRecordProof(typesRust,typesSHA,records);if e!=nil{return e}
    expected:=map[IRBlockID][]string{}
    predicates:=map[IRValueID]bool{}
    lastStore:=map[IRBlockID]int{}
    seen:=map[IRPlaceID]bool{}
    for _,write:=range writes{
        place:=write.Field.Place
        if place==0||int(place)>=len(f.Places)||seen[place]||write.Block==0||int(write.Block)>=len(f.Blocks){return fail()}
        seen[place]=true
        field:=f.Places[place]
        if field.Kind!=IRPlaceField||field.Parent==0||int(field.Parent)>=len(f.Places)||len(field.Field)!=1||field.Field[0]!=write.Field.Ordinal{return fail()}
        parent:=f.Places[field.Parent];record:=recordsByType[parent.Type]
        ordinal:=write.Field.Ordinal
        if parent.Kind!=IRPlaceDeref||parent.Base==0||record.Type==0||ordinal<0||ordinal>=len(record.Fields){return fail()}
        member:=record.Fields[ordinal]
        if member.GoName!=write.Field.Name||member.GoType!=write.Field.Type||member.RustName==""||write.Value==0{return fail()}
        block:=f.Blocks[write.Block]
        if write.Instruction<0||write.Instruction>=len(block.Instrs){return fail()}
        op:=block.Instrs[write.Instruction]
        if op.Op!=IRStore||len(op.Places)!=1||op.Places[0]!=place||len(op.Inputs)!=1||op.Inputs[0]!=write.Value{return fail()}
        if prev,ok:=lastStore[write.Block];ok&&prev>=write.Instruction{return fail()}
        lastStore[write.Block]=write.Instruction
        expected[write.Block]=append(expected[write.Block],fmt.Sprintf("(((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s)).store((t_%d).clone());",
            parent.Base,ordinal,member.RustName,member.RustName,write.Value))
    }
    for _,block:=range f.Blocks[1:]{
        term:=block.Term
        switch term.Kind{
        case IRJump:
            if len(term.Inputs)!=0||len(term.Targets)!=1{return fail()}
            expected[block.ID]=append(expected[block.ID],fmt.Sprintf("pc = %d;",term.Targets[0]))
        case IRBranch:
            if len(term.Inputs)!=1||len(term.Targets)!=2{return fail()}
            value:=term.Inputs[0]
            if value==0||int(value)>=len(f.Values)||predicates[value]{return fail()}
            predicates[value]=true
            found:=-1
            var producer IRInstr
            for index,op:=range block.Instrs{for _,v:=range op.Results{if v==value{
                if found>=0||len(op.Results)!=1{return fail()};found=index;producer=op
            }}}
            if found<0{return fail()}
            if prior,ok:=lastStore[block.ID];ok&&found<=prior{return fail()}
            var expression string
            switch producer.Op{
            case IRBinary:
                if len(producer.Inputs)!=2||len(producer.Places)!=0{return fail()}
                for _,id:=range producer.Inputs{if id==0||int(id)>=len(f.Values){return fail()}}
                switch producer.Token{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return fail()}
                expression=fmt.Sprintf("(t_%d %s t_%d)",producer.Inputs[0],producer.Token.String(),producer.Inputs[1])
            case IRLoad:
                if len(producer.Inputs)!=0||len(producer.Places)!=1{return fail()}
                place:=producer.Places[0]
                if place==0||int(place)>=len(f.Places){return fail()}
                field:=f.Places[place]
                if field.Kind!=IRPlaceField||field.Parent==0||int(field.Parent)>=len(f.Places)||len(field.Field)!=1{return fail()}
                parent:=f.Places[field.Parent];record:=recordsByType[parent.Type];ordinal:=field.Field[0]
                if parent.Kind!=IRPlaceDeref||parent.Base==0||record.Type==0||ordinal<0||ordinal>=len(record.Fields){return fail()}
                member:=record.Fields[ordinal]
                if member.GoType!="bool"||member.RustType!="bool"||member.RustName==""{return fail()}
                expression=fmt.Sprintf("(((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s)).load()",parent.Base,ordinal,member.RustName,member.RustName)
            default:return fail()
            }
            expected[block.ID]=append(expected[block.ID],fmt.Sprintf("t_%d = %s;",value,expression),fmt.Sprintf("pc = if t_%d { %d } else { %d };",value,term.Targets[0],term.Targets[1]))
        case IRReturn:
            if term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=0{return fail()}
            expected[block.ID]=append(expected[block.ID],fmt.Sprintf("return t_%d.clone();",term.Inputs[0]))
        default:return fail()
        }
    }
    return typedIRFocusedRootDescriptorDispatchProof(raw,rawSHA,len(f.Blocks)-1,f.Entry,expected,predicates)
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

 func typedIRFocusedRootDescriptorDispatchProof(raw,rawSHA string,count int,entry IRBlockID,expected map[IRBlockID][]string,predicates map[IRValueID]bool)error{
    fail:=func()error{return fmt.Errorf("different rendered private descriptor dispatch")}
    if len(raw)==0||len(raw)>128<<10||externalSHA([]byte(raw))!=rawSHA||count<=0||len(expected)!=count||len(predicates)==0{return fail()}
    dispatch,outside,err:=typedIRFocusedRootCutDispatchLines(raw,count,entry);if err!=nil{return fail()}
    effect:=func(code string)bool{
        if strings.Contains(code,".store(")||strings.HasPrefix(code,"pc = ")||strings.HasPrefix(code,"return "){return true}
        for value:=range predicates{if value==0||strings.HasPrefix(code,fmt.Sprintf("t_%d = ",value)){return true}}
        return false
    }
    for _,row:=range outside{if effect(row.code){return fail()}}
    for id:=range expected{
        lines,ok:=dispatch[id];if !ok||len(lines)==0{return fail()}
        got:=[]string{}
        for _,row:=range lines{if effect(row.code){if !row.direct{return fail()};got=append(got,row.raw)}}
        want:=expected[id]
        if len(want)==0||len(got)!=len(want)||lines[len(lines)-1].raw!=want[len(want)-1]{return fail()}
        for j:=range want{if got[j]!=want[j]{return fail()}}
    }
    return nil
 }
