package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// Pointer marker authority is a separate direct checked receiver shape.
// It does not authorize addressing/copying aggregates or invoking a
// promoted value receiver through a nil pointer.
func typedIRFmtPointerReceiver(t types.Type)(*types.Pointer,*types.Named,bool){
    if t==nil{return nil,nil,false}
    pointer,ok:=types.Unalias(t).(*types.Pointer)
    if !ok{return nil,nil,false}
    named,ok:=types.Unalias(pointer.Elem()).(*types.Named)
    if !ok||named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0{return nil,nil,false}
    if !typedIRFmtRecoveryScalar(named){
        if _,ok:=named.Underlying().(*types.Struct);!ok{return nil,nil,false}
    }
    return pointer,named,true
}
type typedIRFmtPointerSourcePlan struct{
    receiver *types.Var
    pointer *types.Pointer
    named *types.Named
    samples map[*ast.Ident]bool
    fields map[*ast.Ident]bool
    nils map[*ast.Ident]bool
    access map[ast.Expr]*ast.Ident
    compare map[*ast.BinaryExpr]*ast.Ident
}
func typedIRFmtPointerSource(decl *ast.FuncDecl,pkg *Package)(*typedIRFmtPointerSourcePlan,bool){
    if decl==nil||pkg==nil||pkg.Info==nil||decl.Recv==nil||len(decl.Recv.List)!=1{return nil,false}
    obj,_:=pkg.Info.Defs[decl.Name].(*types.Func)
    if obj==nil{return nil,false}
    sig,_:=obj.Type().(*types.Signature)
    if sig==nil||sig.Recv()==nil{return nil,false}
    pointer,named,ok:=typedIRFmtPointerReceiver(sig.Recv().Type())
    if !ok{return nil,false}
    receiver:=sig.Recv()
    out:=&typedIRFmtPointerSourcePlan{receiver:receiver,pointer:pointer,named:named,samples:map[*ast.Ident]bool{},
        fields:map[*ast.Ident]bool{},nils:map[*ast.Ident]bool{},access:map[ast.Expr]*ast.Ident{},compare:map[*ast.BinaryExpr]*ast.Ident{}}
    ident:=func(x ast.Expr)*ast.Ident{
        id,ok:=ast.Unparen(x).(*ast.Ident)
        if !ok||pkg.Info.Uses[id]!=receiver{return nil};return id
    }
    nilIdent:=func(x ast.Expr)*ast.Ident{
        id,ok:=ast.Unparen(x).(*ast.Ident)
        if !ok||pkg.Info.Uses[id]!=types.Universe.Lookup("nil"){return nil};return id
    }
    good:=true
    nodes:=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if !good||n==nil{return false};nodes++;if nodes>256{good=false;return false}
        switch x:=n.(type){
        case *ast.StarExpr:
            id:=ident(x.X)
            if id==nil||!typedIRFmtRecoveryScalar(named)||!types.Identical(pkg.Info.TypeOf(x),pointer.Elem()){good=false;break}
            out.samples[id]=true;out.access[x]=id
        case *ast.SelectorExpr:
            id:=ident(x.X);sel:=pkg.Info.Selections[x]
            record,ok:=named.Underlying().(*types.Struct)
            if id==nil||!ok||sel==nil||sel.Kind()!=types.FieldVal||!sel.Indirect()||
                !types.Identical(sel.Recv(),pointer)||len(sel.Index())!=1{good=false;break}
            field:=sel.Index()[0]
            if field<0||field>=record.NumFields()||record.Field(field)!=sel.Obj()||
                pkg.Info.Uses[x.Sel]!=sel.Obj()||!typedIRFmtRecoveryScalar(record.Field(field).Type())||
                !types.Identical(pkg.Info.TypeOf(x),record.Field(field).Type()){good=false;break}
            out.samples[id]=true;out.fields[x.Sel]=true;out.access[x]=id
        case *ast.BinaryExpr:
            left,right:=nilIdent(x.X),nilIdent(x.Y)
            if left==nil&&right==nil{break}
            var id,nilID *ast.Ident
            if left!=nil{id,nilID=ident(x.Y),left}else{id,nilID=ident(x.X),right}
            if (x.Op!=token.EQL&&x.Op!=token.NEQ)||id==nil||nilID==nil{good=false;break}
            out.samples[id]=true;out.nils[nilID]=true;out.compare[x]=id
        }
        return good
    })
    return out,good
}

type typedIRFmtPointerTrap struct{
    pointer IRValueID
    place IRPlaceID
    deref IRPlaceID
    producer typedIRRecoverSite
    sample IRInstr
    load IRInstr
    samplePlace IRPlace
    placeRow IRPlace
    derefRow IRPlace
    source ast.Expr
    receiver *types.Var
    ident *ast.Ident
}
type typedIRFmtPointerFrame struct{
    values map[IRValueID]bool
    places map[IRPlaceID]bool
    nilChecks map[typedIRRecoverSite]bool
    traps map[typedIRRecoverSite]typedIRFmtPointerTrap
}
// Rejoin every checked pointer receiver source occurrence to the canonical
// receiver slot and actual sampled SSA, then census exact direct nil tests
// and scalar dereference/field loads. A pointer cannot be stored, returned,
// addressed, copied, captured, boxed or reused by another consumer.
func typedIRFmtPointerFrameProof(p *IRProgram,f *IRFunction,source *typedIRFmtPointerSourcePlan,pkg *Package,b *typedIRInstanceBindings)(*typedIRFmtPointerFrame,bool){
    if p==nil||f==nil||source==nil||pkg==nil||b==nil||b.Program!=p||f.Receiver==0||
        int(f.Receiver)>=len(p.Symbols)||b.locals[f.Instance][source.receiver]!=f.Receiver{return nil,false}
    sym:=p.Symbols[f.Receiver]
    if sym.ID!=f.Receiver||sym.Object!=source.receiver||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.Global||sym.External||
        sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,source.pointer){return nil,false}
    frame:=&typedIRFmtPointerFrame{values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},nilChecks:map[typedIRRecoverSite]bool{},traps:map[typedIRRecoverSite]typedIRFmtPointerTrap{}}
    sampleSpans:=map[IRSpan]*ast.Ident{}
    accessSpans:=map[IRSpan]ast.Expr{}
    compareSpans:=map[IRSpan]*ast.BinaryExpr{}
    for id:=range source.samples{sp:=p.SpanNode(id);if sp.File==0||sampleSpans[sp]!=nil{return nil,false};sampleSpans[sp]=id}
    for expr:=range source.access{sp:=p.SpanNode(expr);if sp.File==0||accessSpans[sp]!=nil{return nil,false};accessSpans[sp]=expr}
    for expr:=range source.compare{sp:=p.SpanNode(expr);if sp.File==0||compareSpans[sp]!=nil{return nil,false};compareSpans[sp]=expr}
    type samplePoint struct{site typedIRRecoverSite;op IRInstr;place IRPlace;source *ast.Ident}
    samples:=map[IRValueID]samplePoint{}
    sourceSeen:=map[*ast.Ident]bool{}
    placeUses:=map[IRPlaceID]int{}
    valueUses:=map[IRValueID]int{}
    for _,block:=range f.Blocks[1:]{
        for row,op:=range block.Instrs{
            for _,v:=range op.Inputs{valueUses[v]++}
            if op.Callee!=0{valueUses[op.Callee]++}
            for _,pl:=range op.Places{placeUses[pl]++}
            for _,v:=range op.Results{
                if v==0||int(v)>=len(f.Values){return nil,false}
                val:=f.Values[v]
                if val.Type!=sym.Type{continue}
                id:=sampleSpans[op.Span]
                if id==nil||sourceSeen[id]||samples[v].site.owner!=nil||op.Op!=IRLoad||op.Type!=sym.Type||
                    len(op.Results)!=1||len(op.Inputs)!=0||len(op.Places)!=1||op.Symbol!=0||op.Callee!=0||
                    val.ID!=v||val.Span!=op.Span{return nil,false}
                plID:=op.Places[0]
                if plID==0||int(plID)>=len(f.Places)||frame.places[plID]{return nil,false}
                pl:=f.Places[plID]
                if pl.ID!=plID||pl.Kind!=IRPlaceSymbol||pl.Symbol!=f.Receiver||pl.Type!=sym.Type||
                    pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Span!=op.Span{return nil,false}
                samples[v]=samplePoint{site:typedIRRecoverSite{owner:f,block:block.ID,index:row},
                    op:typedIRRecoverCopiedInstruction(op),place:pl,source:id}
                frame.values[v]=true;frame.places[plID]=true;sourceSeen[id]=true
            }
        }
        for _,v:=range block.Term.Inputs{valueUses[v]++}
    }
    for _,pl:=range f.Places[1:]{if pl.Parent!=0{placeUses[pl.Parent]++};if pl.Base!=0{valueUses[pl.Base]++};if pl.Index!=0{valueUses[pl.Index]++}}
    if len(sourceSeen)!=len(source.samples){return nil,false}
    for _,v:=range f.Values[1:]{
        if v.Type==sym.Type{if !frame.values[v.ID]{return nil,false}}else if v.Type==0||int(v.Type)>=len(p.Types)||!typedIRFmtRecoveryScalar(p.Types[v.Type].Go){return nil,false}
    }
    for v,pt:=range samples{if valueUses[v]!=1||placeUses[pt.place.ID]!=1{return nil,false}}
    sampleAt:=func(v IRValueID,id *ast.Ident,block IRBlockID,index int)(samplePoint,bool){
        pt,ok:=samples[v]
        return pt,ok&&id!=nil&&pt.source==id&&pt.site.block==block&&pt.site.index<index
    }
    seenAccess:=map[ast.Expr]bool{}
    seenCompare:=map[*ast.BinaryExpr]bool{}
    for _,block:=range f.Blocks[1:]{for row,op:=range block.Instrs{
        site:=typedIRRecoverSite{owner:f,block:block.ID,index:row}
        if op.Op==IRIsNil{
            expr:=compareSpans[op.Span]
            if expr==nil||seenCompare[expr]||op.Token!=expr.Op||len(op.Inputs)!=1||len(op.Results)!=1||len(op.Places)!=0||
                op.Symbol!=0||op.Callee!=0||op.Results[0]==0||int(op.Results[0])>=len(f.Values){return nil,false}
            if _,ok:=sampleAt(op.Inputs[0],source.compare[expr],block.ID,row);!ok{return nil,false}
            v:=f.Values[op.Results[0]]
            if v.Type==0||int(v.Type)>=len(p.Types)||v.Span!=op.Span||op.Type!=v.Type||
                !types.Identical(p.Types[v.Type].Go,pkg.Info.TypeOf(expr)){return nil,false}
            frame.nilChecks[site]=true;seenCompare[expr]=true
        }
        if op.Op!=IRLoad||len(op.Places)!=1{continue}
        id:=op.Places[0]
        if id==0||int(id)>=len(f.Places){return nil,false}
        pl:=f.Places[id]
        if pl.Kind!=IRPlaceDeref&&pl.Kind!=IRPlaceField{continue}
        expr:=accessSpans[op.Span]
        if expr==nil||seenAccess[expr]||len(op.Results)!=1||len(op.Inputs)!=0||op.Symbol!=0||op.Callee!=0||
            pl.ID!=id||pl.Span!=op.Span||pl.Type==0||int(pl.Type)>=len(p.Types)||placeUses[id]!=1||frame.places[id]||
            op.Type!=pl.Type||f.Values[op.Results[0]].Type!=pl.Type||f.Values[op.Results[0]].Span!=op.Span||
            !types.Identical(p.Types[pl.Type].Go,pkg.Info.TypeOf(expr)){return nil,false}
        deref:=pl
        switch x:=expr.(type){
        case *ast.StarExpr:
            if pl.Kind!=IRPlaceDeref{return nil,false}
        case *ast.SelectorExpr:
            sel:=pkg.Info.Selections[x]
            if pl.Kind!=IRPlaceField||pl.Parent==0||int(pl.Parent)>=len(f.Places)||len(pl.Field)!=1||
                sel==nil||len(sel.Index())!=1||pl.Field[0]!=sel.Index()[0]||
                pl.Base!=0||pl.Index!=0||pl.Symbol!=0{return nil,false}
            deref=f.Places[pl.Parent]
            if deref.ID!=pl.Parent||frame.places[deref.ID]||placeUses[deref.ID]!=1{return nil,false}
        default:return nil,false
        }
        if deref.Kind!=IRPlaceDeref||deref.Parent!=0||deref.Symbol!=0||deref.Index!=0||len(deref.Field)!=0||
            deref.Span!=op.Span||deref.Type==0||int(deref.Type)>=len(p.Types)||
            !types.Identical(p.Types[deref.Type].Go,source.pointer.Elem()){return nil,false}
        pt,ok:=sampleAt(deref.Base,source.access[expr],block.ID,row)
        if !ok{return nil,false}
        rowCopy:=pl;rowCopy.Field=append([]int(nil),pl.Field...)
        frame.traps[site]=typedIRFmtPointerTrap{pointer:deref.Base,place:id,deref:deref.ID,producer:pt.site,
            sample:pt.op,load:typedIRRecoverCopiedInstruction(op),samplePlace:pt.place,placeRow:rowCopy,derefRow:deref,source:expr,receiver:source.receiver,ident:pt.source}
        frame.places[id]=true;frame.places[deref.ID]=true;seenAccess[expr]=true
    }}
    if len(seenAccess)!=len(source.access)||len(seenCompare)!=len(source.compare){return nil,false}
    for _,pl:=range f.Places[1:]{
        if pl.Kind!=IRPlaceSymbol||pl.Symbol==f.Receiver{if !frame.places[pl.ID]{return nil,false}}
    }
    // Each pointer sample's sole physical use must be one admitted nil
    // test or dereference; the source roster uses every checked sample.
    if len(samples)!=len(frame.nilChecks)+len(frame.traps){return nil,false}
    return frame,true
}

func(t typedIRFmtPointerTrap) current(p *IRProgram,f *IRFunction,site typedIRRecoverSite,i IRInstr)bool{
    if f==nil||!reflect.DeepEqual(i,t.load)||!typedIRRecoverExactInstruction(p,site,i)||len(i.Places)!=1||i.Places[0]!=t.place||t.place==0||int(t.place)>=len(f.Places)||
        t.deref==0||int(t.deref)>=len(f.Places)||t.pointer==0||int(t.pointer)>=len(f.Values)||
        t.producer.owner!=f||t.producer.block!=site.block||t.producer.index>=site.index||
        len(t.sample.Places)!=1||t.sample.Places[0]==0||int(t.sample.Places[0])>=len(f.Places)||
        !reflect.DeepEqual(f.Places[t.place],t.placeRow)||!reflect.DeepEqual(f.Places[t.deref],t.derefRow)||
        !reflect.DeepEqual(f.Places[t.sample.Places[0]],t.samplePlace)||
        !typedIRRecoverExactInstruction(p,t.producer,t.sample)||p.SpanNode(t.source)!=i.Span{return false}
    pkg:=p.SourcePackage(f.Package)
    if pkg==nil||pkg.Info==nil||t.ident==nil||t.receiver==nil||f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||
        p.Symbols[f.Receiver].Object!=t.receiver||pkg.Info.Uses[t.ident]!=t.receiver||p.SpanNode(t.ident)!=t.sample.Span||
        t.placeRow.Type==0||int(t.placeRow.Type)>=len(p.Types)||!types.Identical(pkg.Info.TypeOf(t.source),p.Types[t.placeRow.Type].Go){return false}
    switch expr:=t.source.(type){
    case *ast.StarExpr:
        if ast.Unparen(expr.X)!=t.ident||t.place!=t.deref{return false}
    case *ast.SelectorExpr:
        sel:=pkg.Info.Selections[expr]
        if ast.Unparen(expr.X)!=t.ident||sel==nil||sel.Kind()!=types.FieldVal||!sel.Indirect()||
            !types.Identical(sel.Recv(),t.receiver.Type())||len(sel.Index())!=1||len(t.placeRow.Field)!=1||
            sel.Index()[0]!=t.placeRow.Field[0]||pkg.Info.Uses[expr.Sel]!=sel.Obj(){return false}
    default:return false
    }
    return f.Values[t.pointer].ID==t.pointer&&f.Values[t.pointer].Type==t.sample.Type&&
        f.Values[t.pointer].Span==t.sample.Span&&f.Places[t.deref].Base==t.pointer
}

// Reuse the independently checked direct receiver-load trap for an
// actual scalar argument to panic or integer division/remainder. Each
// argument ends at its own preceding source sample, and a projected
// operand includes its exact receiver load immediately before the
// projected load. Reverse walking these complete intervals preserves
// source evaluation order, including two distinct receiver projections.
// Ordinary constant/identifier operands keep the existing sampler.
func typedIRFmtPointerSampledScalars(p *IRProgram,f *IRFunction,key typedIRRecoverSite,i IRInstr,args []ast.Expr,expected []types.Type,traps map[typedIRRecoverSite]typedIRFmtPointerTrap)bool{
    if p==nil||f==nil||key.owner!=f||len(traps)==0||len(args)!=len(expected)||len(i.Inputs)!=len(args)||
        key.block==0||int(key.block)>=len(f.Blocks)||!typedIRRecoverExactInstruction(p,key,i){return false}
    pkg:=p.SourcePackage(f.Package)
    if pkg==nil||pkg.Info==nil{return false}
    block:=f.Blocks[key.block]
    cursor:=key.index
    projected:=false
    for j:=len(args)-1;j>=0;j--{
        if cursor<=0||cursor>=len(block.Instrs){return false}
        at:=typedIRRecoverSite{owner:f,block:key.block,index:cursor-1}
        trap,ok:=traps[at]
        if !ok{
            sampleEnd:=typedIRRecoverSite{owner:f,block:key.block,index:cursor}
            if !typedIRRecoverSampledScalarValues(p,f,sampleEnd,i.Inputs[j:j+1],args[j:j+1],expected[j:j+1]){return false}
            cursor--;continue
        }
        op:=block.Instrs[at.index]
        expr:=ast.Unparen(args[j]);v:=i.Inputs[j]
        if !typedIRFmtRecoveryScalar(expected[j])||expr==nil||trap.source!=expr||
            !types.Identical(pkg.Info.TypeOf(expr),expected[j])||
            v==0||int(v)>=len(f.Values)||op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=v||
            op.Type==0||int(op.Type)>=len(p.Types)||!types.Identical(p.Types[op.Type].Go,expected[j])||
            f.Values[v].ID!=v||f.Values[v].Type!=op.Type||f.Values[v].Span!=op.Span||
            trap.producer.index!=at.index-1||!trap.current(p,f,at,op){return false}
        // The projected value is the exact current checked result,
        // not another same-type load using the same source receiver.
        definitions:=0
        for _,body:=range f.Blocks[1:]{for _,row:=range body.Instrs{for _,result:=range row.Results{if result==v{definitions++}}}}
        if definitions!=1{return false}
        projected=true
        cursor=trap.producer.index
    }
    return projected
}

func typedIRFmtPointerIntegerDivision(p *IRProgram,key typedIRRecoverSite,i IRInstr,traps map[typedIRRecoverSite]typedIRFmtPointerTrap)bool{
    if len(traps)==0||i.Token!=token.QUO&&i.Token!=token.REM{return false}
    source,actual,_,ok:=typedIRRecoverCheckedIntegerBinary(p,key,i)
    return ok&&typedIRFmtPointerSampledScalars(p,key.owner,key,i,[]ast.Expr{source.X,source.Y},[]types.Type{actual,actual},traps)
}

// Keep actual checked panic source and scalar string operand identity
// joined at sealing and emission. No other panic payload or opaque
// method effect gains authority from the pointer receipt.
func typedIRFmtRecoveryStringPanicSample(p *IRProgram,key typedIRRecoverSite,i IRInstr,traps map[typedIRRecoverSite]typedIRFmtPointerTrap)bool{
    f:=key.owner
    if p==nil||f==nil||len(i.Inputs)!=1||!typedIRRecoverBuiltinSource(p,f,i,types.Universe.Lookup("panic"))||
        !typedIRRecoverExactInstruction(p,key,i){return false}
    source:=typedIRRecoverSourceCall(p,f,i,false)
    arg,err:=irInterfaceValueType(p,f,i.Inputs[0])
    if source==nil||len(source.Args)!=1||err!=nil||arg==nil||
        !types.Identical(arg,types.Typ[types.String])&&!types.Identical(arg,types.Typ[types.UntypedString]){return false}
    expected:=[]types.Type{arg}
    return typedIRRecoverSampledScalars(p,f,key,i,source.Args,expected)||
        typedIRFmtPointerSampledScalars(p,f,key,i,source.Args,expected,traps)
}

func typedIRFmtRecoveryOrdinaryCommand(p *IRProgram)bool{
    if p==nil{return false}
    if p.archiveSource==nil{return typedIRMathPureOrdinaryCommand(p,p.StockProfile)}
    // Plain original archive only. Existing stock/provider startup and
    // historical compatibility checks remain independent at final seal.
    archive:=p.archiveSource
    if archive.ownedAuthor||archive.resourceForeignUse!=nil||archive.graph==nil||
        archive.graph.ownedSource!=nil||archive.graph.resourceForeign!=nil||
        p.StockProfile==nil||p.Entry==0||int(p.Entry)>=len(p.Symbols)||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||len(p.TestingProfile)!=0||
        p.TestingGoVersion!=""||p.TestingGoRoot!=""||p.manualPlan!=nil||p.ownedV7!=nil||
        p.manualOrdinaryResources!=nil||p.localSourceDisposition!=nil||p.selectedSourceDispositions!=nil||
        p.manualUnsafeRegions!=nil||p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||
        p.selectedSourceUse!=nil||p.privateInitializerPartition!=nil||p.selectedSubsetUse!=nil||p.selectedSubsetEndian!=nil||
        p.manualResourcePlan!=nil||p.manualLocalResourceSource!=nil||p.manualLocalResourcePlan!=nil||
        p.externalValueStartup!=nil||p.externalValueEmission!=nil||p.externalManualProvider!=nil||
        p.dependencyCapsuleProgram!=nil||p.capsuleProgress!=nil||p.privateBoundedValueAppend!=nil||
        p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||
        len(p.manualBodies)!=0||len(p.manualInitializers)!=0||len(p.externalManualEmissions)!=0{return false}
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Symbol!=p.Entry||entry.Instance==0||entry.Entry==0{return false}
    obj,ok:=p.Symbols[p.Entry].Object.(*types.Func)
    source:=p.SourcePackage(entry.Package)
    return ok&&obj!=nil&&source!=nil&&source.Type!=nil&&source.Type.Name()=="main"&&
        obj.Name()=="main"&&obj.Pkg()==source.Type&&source.Type.Scope().Lookup("main")==obj
}
