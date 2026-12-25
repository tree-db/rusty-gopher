package compiler

// Explicit selected local opaque operation owns only its original
// function body. The surrounding package, parameters and caller use
// ordinary typed IR. One exact sampled formal sequence, one distinct
// local resource invocation and one ordinary ordered return are the
// entire replacement shell. No raw layout operation or fallback.

import (
    "fmt"
    "go/types"
)

type typedIRManualLocalResourceBinding struct{
    plan *typedIRManualLocalResourcePlan
    bindings *typedIRInstanceBindings
    function *IRFunction
    member *typedIRManualLocalResourceMember
    formals []IRSymbolID
    formalTypes []IRTypeID
    results []IRTypeID
    span IRSpan
}

func(r *typedIRManualLocalResourcePlan) bindShell(b *typedIRInstanceBindings,f *IRFunction)(*typedIRManualLocalResourceBinding,error){
    fail:=func()(*typedIRManualLocalResourceBinding,error){return nil,fmt.Errorf("different actual checked local resource operation shell")}
    if r==nil||r.program==nil||r.source==nil||r.program.localResourcePlanForSource(r.source)!=r||!r.source.matchesProgram(r.program)||
        b==nil||b.Program!=r.program||b.Graph==nil||b.Graph.selectedSourceProgram!=r.program||f==nil||
        f.localResource==nil||f.ManualAdapter!=0||f.Symbol==0||f.Instance==0||f.Closure!=0||f.InitOwner||
        f.RangeDeferOwner!=0||len(f.Locals)!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        r.program.Function(f.Symbol)!=f||b.functions[f.Instance]!=f.Symbol{return fail()}
    p:=r.program
    m:=f.localResource
    inst:=b.Graph.Instance(f.Instance)
    exact,err:=b.Graph.checkedLocalResourceInstance(inst)
    if err!=nil{return nil,err}
    if inst==nil||exact!=m||m.Signature==nil||m.Decl==nil||
        f.Decl!=m.Decl||f.Body!=m.Decl.Body||m.Package!=r.owner||
        p.SourcePackage(f.Package)!=r.owner||f.File==0||int(f.File)>=len(p.Files)||
        p.Files[f.File].Package!=f.Package||p.Files[f.File].Path!=m.GoFile||
        p.Files[f.File].Source==nil||f.Signature==0||int(f.Signature)>=len(p.Types)||
        p.Types[f.Signature].ID!=f.Signature||p.Types[f.Signature].Kind!=IRTypeSignature||
        p.Types[f.Signature].Go==nil||!types.Identical(p.Types[f.Signature].Go,m.Signature)||
        int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].ID!=f.Symbol||
        p.Symbols[f.Symbol].Object!=m.Origin||p.Symbols[f.Symbol].Kind!=IRSymbolFunc||
        p.Symbols[f.Symbol].Type!=f.Signature||p.Symbols[f.Symbol].External{return fail()}
    span:=p.Span(f.File,f.Decl)
    raw:=p.Files[f.File].Source
    if span.File!=f.File||span.Start!=m.DeclarationStart||span.End!=m.DeclarationEnd||
        span.Start<0||span.End<=span.Start||span.End>len(raw)||
        typedIRManualDigest(raw)!=m.Operation.GoSHA256||
        typedIRManualDigest(raw[span.Start:span.End])!=m.Operation.DeclarationSHA256{return fail()}
    sig:=m.Signature
    if sig.Params().Len()!=len(f.Params)||sig.Results().Len()!=len(f.Results)||sig.Results().Len()>2||
        (m.Mode=="operation_void"&&sig.Results().Len()!=0)||
        ((m.Mode=="construct_checked"||m.Mode=="read_view")&&sig.Results().Len()!=2)||
        (m.Mode!="operation_void"&&m.Mode!="construct_checked"&&m.Mode!="read_view"&&sig.Results().Len()!=1)||
        (sig.Recv()==nil)!=(f.Receiver==0){return fail()}
    bound:=&typedIRManualLocalResourceBinding{plan:r,bindings:b,function:f,member:m,span:span}
    seen:=map[IRSymbolID]bool{}
    formal:=func(v *types.Var,id IRSymbolID)(IRTypeID,bool){
        if v==nil||id==0||int(id)>=len(p.Symbols)||seen[id]||b.locals[f.Instance][v]!=id{return 0,false}
        row:=p.Symbols[id]
        if row.ID!=id||row.Object!=v||row.Kind!=IRSymbolVar||row.Global||row.External||row.Package!=f.Package||
            row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].ID!=row.Type||
            p.Types[row.Type].Go==nil||!types.Identical(p.Types[row.Type].Go,v.Type()){return 0,false}
        seen[id]=true
        return row.Type,true
    }
    add:=func(v *types.Var,id IRSymbolID)bool{
        ty,ok:=formal(v,id)
        if !ok{return false}
        bound.formals=append(bound.formals,id)
        bound.formalTypes=append(bound.formalTypes,ty)
        return true
    }
    if sig.Recv()!=nil&&!add(sig.Recv(),f.Receiver){return fail()}
    for j,id:=range f.Params{if !add(sig.Params().At(j),id){return fail()}}
    for j,id:=range f.Results{
        ty,ok:=formal(sig.Results().At(j),id)
        if !ok{return fail()}
        bound.results=append(bound.results,ty)
    }
    return bound,nil
}

func lowerTypedIRManualLocalResourceBody(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)error{
    if p==nil||f==nil{return fmt.Errorf("missing actual selected local resource body owner")}
    r:=p.localResourcePlanForMember(f.localResource)
    if r==nil{return fmt.Errorf("missing actual selected local resource body owner")}
    bound,err:=r.bindShell(b,f)
    if err!=nil{return err}
    if f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=f.Entry||len(f.Values)!=1||len(f.Places)!=1||
        f.Blocks[1].Term.Kind!=IRTermInvalid||len(f.Blocks[1].Instrs)!=0||r.shells[f.Symbol]!=nil{
        return fmt.Errorf("local resource operation is not the actual pristine checked shell")
    }
    inputs:=make([]IRValueID,0,len(bound.formals))
    for j,id:=range bound.formals{
        ty:=bound.formalTypes[j]
        place:=f.NewPlace(IRPlace{Kind:IRPlaceSymbol,Type:ty,Symbol:id,Span:bound.span})
        value:=f.NewValue(ty,bound.span)
        f.Emit(f.Entry,IRInstr{Op:IRLoad,Type:ty,Places:[]IRPlaceID{place},Results:[]IRValueID{value},Span:bound.span})
        inputs=append(inputs,value)
    }
    results:=make([]IRValueID,0,len(bound.results))
    for _,ty:=range bound.results{results=append(results,f.NewValue(ty,bound.span))}
    f.Emit(f.Entry,IRInstr{Op:IRManualLocalResourceInvoke,Type:f.Signature,Symbol:f.Symbol,Instance:f.Instance,
        Inputs:inputs,Results:results,Span:bound.span})
    f.Terminate(f.Entry,IRTerminator{Kind:IRReturn,Inputs:append([]IRValueID(nil),results...),Span:bound.span})
    if r.shells==nil{r.shells=map[IRSymbolID]*typedIRManualLocalResourceBinding{}}
    r.shells[f.Symbol]=bound
    return verifyTypedIRManualLocalResourceBody(p,f)
}

func verifyTypedIRManualLocalResourceBody(p *IRProgram,f *IRFunction)error{
    if p==nil||f==nil{return fmt.Errorf("missing actual local resource body verification owner")}
    fail:=func(msg string)error{return irUnsupported(IRSpan{File:f.File},"invalid typed local resource operation: "+msg)}
    r:=p.localResourcePlanForMember(f.localResource)
    if f.localResource==nil{
        var sources []*typedIRManualLocalResourceSource
        if ordinary:=p.manualOrdinaryResources;ordinary!=nil{sources=ordinary.sources
        }else if p.manualLocalResourceSource!=nil{sources=[]*typedIRManualLocalResourceSource{p.manualLocalResourceSource}}
        for _,source:=range sources{
            plan:=p.localResourcePlanForSource(source)
            if plan==nil||plan.shells[f.Symbol]!=nil{return fail("ordinary body has explicit operation receipt")}
            if f.Symbol!=0&&int(f.Symbol)<len(p.Symbols){
                fn,_:=p.Symbols[f.Symbol].Object.(*types.Func)
                if fn!=nil&&(source.members[fn]!=nil||source.ownedBodies[fn]!=nil){return fail("selected original resource body has ordinary entry")}
            }
        }
        for _,block:=range f.Blocks{for _,i:=range block.Instrs{
            if i.Op==IRManualLocalResourceInvoke{return fail("ordinary body contains local opaque operation invocation")}
        }}
        return nil
    }
    if r==nil||r.source==nil||f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=1{return fail("missing actual resource wrapper authority")}
    old:=r.shells[f.Symbol]
    if old==nil||old.plan!=r||old.function!=f||old.member!=f.localResource||old.bindings==nil{return fail("different actual retained shell binding")}
    now,err:=r.bindShell(old.bindings,f)
    if err!=nil{return err}
    if now.member!=old.member||now.span!=old.span||len(now.formals)!=len(old.formals)||
        !typedIRManualSameTypeIDs(now.formalTypes,old.formalTypes)||!typedIRManualSameTypeIDs(now.results,old.results){
        return fail("different actual checked operation ABI")
    }
    for j,id:=range now.formals{if id!=old.formals[j]{return fail("different actual original formal symbol")}}
    n:=len(now.formals)
    block:=f.Blocks[1]
    if len(block.Instrs)!=n+1||len(f.Places)!=n+1||len(f.Values)!=n+1+len(now.results)||len(f.Results)!=len(now.results){
        return fail("different exact operation body census")
    }
    inputs:=make([]IRValueID,n)
    for j,ty:=range now.formalTypes{
        placeID,valueID:=IRPlaceID(j+1),IRValueID(j+1)
        place,value:=f.Places[placeID],f.Values[valueID]
        if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Type!=ty||place.Symbol!=now.formals[j]||
            place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=now.span||
            value.ID!=valueID||value.Type!=ty||value.Span!=now.span{return fail("different actual sampled formal storage")}
        want:=IRInstr{Op:IRLoad,Type:ty,Places:[]IRPlaceID{placeID},Results:[]IRValueID{valueID},Span:now.span}
        if !typedIRSameManualInstruction(block.Instrs[j],want){return fail("formal not sampled exactly once in ABI order")}
        inputs[j]=valueID
    }
    results:=make([]IRValueID,0,len(now.results))
    for j,ty:=range now.results{
        result:=IRValueID(n+1+j)
        if v:=f.Values[result];v.ID!=result||v.Type!=ty||v.Span!=now.span{return fail("different actual owned operation result")}
        results=append(results,result)
    }
    invoke:=IRInstr{Op:IRManualLocalResourceInvoke,Type:f.Signature,Symbol:f.Symbol,Instance:f.Instance,
        Inputs:inputs,Results:results,Span:now.span}
    term:=block.Term
    if !typedIRSameManualInstruction(block.Instrs[n],invoke)||term.Kind!=IRReturn||term.UseResultSlots||
        len(term.Targets)!=0||term.Span!=now.span||!typedIRManualSameValueIDs(term.Inputs,results){
        return fail("different sole operation invocation and ordinary return")
    }
    return nil
}

func verifyTypedIRManualLocalResourceProgram(p *IRProgram)error{
    if p==nil{return fmt.Errorf("missing actual local resource program")}
    ordinary:=p.manualOrdinaryResources
    if ordinary!=nil{
        if p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||
            ordinary.program!=p||len(ordinary.sources)==0||len(ordinary.plans)!=len(ordinary.sources){
            return fmt.Errorf("different actual ordinary local resource input plan")
        }
    }else if p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil{
        r,source:=p.manualLocalResourcePlan,p.manualLocalResourceSource
        if r==nil||source==nil||r.program!=p||r.source!=source||r.ordinary!=nil||
            r.input==nil||r.input!=p.dependencyCapsuleInput||r.input.plan==nil||!r.input.plan.localV5()||
            !source.matchesProgram(p)||p.localResourcePlanForSource(source)!=r{
            return fmt.Errorf("different actual selected capsule local resource input plan")
        }
    }
    seen:=map[IRSymbolID]*typedIRManualLocalResourcePlan{}
    for _,f:=range p.Functions{
        if err:=verifyTypedIRManualLocalResourceBody(p,f);err!=nil{return err}
        if f.localResource!=nil{
            r:=p.localResourcePlanForMember(f.localResource)
            if r==nil||seen[f.Symbol]!=nil{return fmt.Errorf("unowned local resource shell receipt")}
            seen[f.Symbol]=r
        }
    }
    n:=0
    if ordinary!=nil{
        for _,source:=range ordinary.sources{
            r:=ordinary.plans[source]
            if r==nil||r.program!=p||r.source!=source||r.ordinary!=ordinary{return fmt.Errorf("different actual ordinary resource shell owner")}
            for sym,bound:=range r.shells{
                if seen[sym]!=r||bound==nil||p.Function(sym)!=bound.function{return fmt.Errorf("unowned local resource shell receipt")}
                n++
            }
        }
    }
    if ordinary==nil&&p.manualLocalResourcePlan!=nil{
        r:=p.manualLocalResourcePlan
        for sym,bound:=range r.shells{
            if seen[sym]!=r||bound==nil||p.Function(sym)!=bound.function{return fmt.Errorf("unowned selected capsule local resource shell receipt")}
            n++
        }
    }
    if len(seen)!=n{return fmt.Errorf("different actual selected local resource shell census")}
    return nil
}
