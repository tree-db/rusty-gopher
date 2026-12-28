package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "slices"
)

type typedIRArchiveRootMapIR struct {
    MapFieldOrdinal int `json:"map_field_ordinal"`
    MapField IRPlaceID `json:"map_field"`
    MapIndex IRPlaceID `json:"map_index"`
    MapValue IRValueID `json:"map_value"`
    KeyValue IRValueID `json:"key_value"`
    Element IRValueID `json:"element"`
    OK IRValueID `json:"ok"`
    ElementLocal IRSymbolID `json:"element_local"`
    OKLocal IRSymbolID `json:"ok_local"`
    NilGuard IRBlockID `json:"nil_guard"`
    Lookup IRBlockID `json:"lookup"`
    AbsentGuard IRBlockID `json:"absent_guard"`
    NilReturn IRBlockID `json:"nil_return"`
    AbsentReturn IRBlockID `json:"absent_return"`
    CutReturn IRBlockID `json:"cut_return"`
    NilTargets []IRBlockID `json:"nil_targets"`
    AbsentTargets []IRBlockID `json:"absent_targets"`
    GlobalError IRSymbolID `json:"caller_error_symbol"`
    GlobalErrorLoad IRValueID `json:"caller_error_load"`
    ErrorRecord IRValueID `json:"fresh_error_record"`
    ErrorBox IRValueID `json:"fresh_error_box"`
    ErrorKeys [][]int `json:"fresh_error_keys"`
    ErrorInputs []IRValueID `json:"fresh_error_inputs"`
    GlobalErrorFile string `json:"caller_error_file"`
    GlobalErrorFileSHA string `json:"caller_error_file_sha256"`
    GlobalErrorDeclarationSHA string `json:"caller_error_declaration_sha256"`
    GlobalErrorStart int `json:"caller_error_start"`
    GlobalErrorEnd int `json:"caller_error_end"`
}

type typedIRArchiveRootMapPoint struct{ block IRBlockID; index int }
// When the physical lookup and absence read share a block, the
// comma-ok locals must already contain the actual sampled pair. The
// caller separately authenticates the unique CFG path for distinct blocks.
func typedIRArchiveRootMapStoresBeforeStatus(lookup,guard IRBlockID,lookupAt,elementStoreAfter,okStoreAfter,statusLoadAt int)bool{
    if lookup==0||guard==0||lookupAt<0||elementStoreAfter<=lookupAt||okStoreAfter<=elementStoreAfter||statusLoadAt<0{return false}
    return lookup!=guard||(lookupAt<statusLoadAt&&elementStoreAfter<=statusLoadAt&&okStoreAfter<=statusLoadAt)
}
func typedIRArchiveRootMapCopyKeys(in [][]int)[][]int{out:=make([][]int,len(in));for i,x:=range in{out[i]=append([]int{},x...)};return out}
// Canonical source slots are instance-local identities, not just
// matching checker objects. Collect the actual two declaration IDs at
// their checked assignment before any place/read/store can be admitted.
func typedIRArchiveRootMapCanonicalSlots(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,sig *types.Signature,
    assignment IRSpan,element,okLocal *types.Var,global *types.Var)(map[types.Object]IRSymbolID,error){
    fail:=func(reason string)(map[types.Object]IRSymbolID,error){return nil,fmt.Errorf("focused checked map root slots: %s",reason)}
    if p==nil||b==nil||b.Program!=p||f==nil||sig==nil||sig.Recv()==nil||element==nil||okLocal==nil||element==okLocal||
        f.Instance==0||len(f.Params)!=sig.Params().Len(){return fail("actual instance and checked source slots")}
    actual:=map[types.Object]IRSymbolID{}
    ids:=map[IRSymbolID]bool{}
    locals:=b.locals[f.Instance]
    add:=func(who types.Object,id IRSymbolID,g bool)bool{
        if who==nil||id==0||int(id)>=len(p.Symbols)||actual[who]!=0||ids[id]{return false}
        sym:=p.Symbols[id]
        if sym.ID!=id||sym.Object!=who||sym.Kind!=IRSymbolVar||sym.Global!=g||sym.External||sym.Package!=f.Package||
            sym.Type==0||int(sym.Type)>=len(p.Types)||p.Types[sym.Type].Go==nil||!types.Identical(p.Types[sym.Type].Go,who.Type()){return false}
        if g{if p.symbolIDs[who]!=id{return false}}else if locals[who]!=id{return false}
        actual[who]=id;ids[id]=true;return true
    }
    if !add(sig.Recv(),f.Receiver,false){return fail("exact actual receiver symbol")}
    for j,id:=range f.Params{if !add(sig.Params().At(j),id,false){return fail("exact actual ordered parameter symbols")}}
    owned:=map[IRSymbolID]bool{}
    for _,id:=range f.Locals{if id==0||int(id)>=len(p.Symbols)||owned[id]||ids[id]{return fail("distinct actual local ownership")};owned[id]=true}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op!=IRDeclare||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        who:=p.Symbols[op.Symbol].Object
        if who!=element&&who!=okLocal{continue}
        if op.Span!=assignment||!owned[op.Symbol]||!add(who,op.Symbol,false){return fail("exact declared actual comma-ok local slot")}
    }}
    if actual[element]==0||actual[okLocal]==0{return fail("complete actual two comma-ok declaration symbol IDs")}
    if global!=nil&&!add(global,p.symbolIDs[global],true){return fail("exact actual caller-owned global symbol")}
    return actual,nil
}
func typedIRArchiveRootMapPlaceSlotCustody(p *IRProgram,f *IRFunction,actual map[types.Object]IRSymbolID)error{
    if p==nil||f==nil||len(actual)<3{return fmt.Errorf("missing actual map slot custody")}
    for _,place:=range f.Places[1:]{
        if place.Kind!=IRPlaceSymbol{continue}
        if place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return fmt.Errorf("invalid actual map symbol place")}
        if id:=actual[p.Symbols[place.Symbol].Object];id!=0&&place.Symbol!=id{
            return fmt.Errorf("different actual map source slot symbol ID")
        }
    }
    return nil
}
func typedIRArchiveRootMapIRProof(s *typedIRArchiveFocusRootCutPlan,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootCutIRReport,error){
    fail:=func(reason string)(*typedIRArchiveRootCutIRReport,error){return nil,fmt.Errorf("focused checked map root-cut physical IR: %s",reason)}
    if s==nil||s.mapPlan==nil||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||!s.matchesGraph(b.Graph,s.root)||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=1||p.Functions[0]!=f||p.Function(f.Symbol)!=f||
        f.Decl!=s.root.decl||f.Body!=s.root.decl.Body||f.Receiver==0||f.InitOwner||f.Closure!=0||
        len(p.Types)>4097||len(p.Symbols)>8193||typedIRFocusedLocalExtent(f)!=nil{return fail("exact bounded verified private root")}
    m:=s.mapPlan;info:=s.root.owner.Info;sig:=m.signature
    canonical,slotErr:=typedIRArchiveRootMapCanonicalSlots(p,b,f,sig,p.SpanNode(m.assignment),m.elementLocal,m.okLocal,m.global)
    if slotErr!=nil{return fail(slotErr.Error())}
    if slotErr=typedIRArchiveRootMapPlaceSlotCustody(p,f,canonical);slotErr!=nil{return fail(slotErr.Error())}
    if len(f.Locals)!=2||(f.Locals[0]!=canonical[m.elementLocal]&&f.Locals[1]!=canonical[m.elementLocal])||
        (f.Locals[0]!=canonical[m.okLocal]&&f.Locals[1]!=canonical[m.okLocal]){return fail("only two actual selected map local storage slots")}
    gt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    vt:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return gt(f.Values[id].Type)}
    same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
    obj:=func(id IRSymbolID)types.Object{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return nil};return p.Symbols[id].Object}
    if obj(f.Receiver)!=sig.Recv()||!same(gt(p.Symbols[f.Receiver].Type),sig.Recv().Type())||len(f.Params)!=sig.Params().Len()||len(f.Results)!=sig.Results().Len(){return fail("actual root receiver/formal slots")}
    locals:=map[types.Object]bool{sig.Recv():true,m.elementLocal:true,m.okLocal:true}
    for j,id:=range f.Params{v:=sig.Params().At(j);if obj(id)!=v||!same(gt(p.Symbols[id].Type),v.Type()){return fail("actual ordered checked root formals")};locals[v]=true}
    for j,id:=range f.Results{v:=sig.Results().At(j);if obj(id)!=v||!same(gt(p.Symbols[id].Type),v.Type()){return fail("actual ordered checked anonymous result slots")}}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    producers:=map[IRValueID]IRInstr{}
    known:=map[typedIRArchiveRootMapPoint]bool{}
    mark:=func(q typedIRArchiveRootCutProducer)bool{k:=typedIRArchiveRootMapPoint{q.block,q.index};if known[k]{return false};known[k]=true;return true}
    // The ordinary verifier has already checked the complete CFG and
    // typed SSA. This pass separately authenticates the source operands,
    // place identities and every actual effect in the admitted profile.
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        for _,v:=range op.Results{if points[v].block!=0{return fail("unique physical producer")};points[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j};producers[v]=op}
    }}
    if len(points)!=len(f.Values)-1{return fail("complete physical SSA producer census")}
    exactPoint:=func(v IRValueID,node ast.Node,op IROp,block IRBlockID,after,before int)(typedIRArchiveRootCutProducer,bool){
        q,ok:=points[v];if !ok||q.block!=block||q.index<=after||q.index>=before||q.op.Op!=op||
            q.op.Span!=p.SpanNode(node)||len(q.op.Results)!=1||q.op.Results[0]!=v{return q,false}
        return q,true
    }
    plainOp:=func(op IRInstr)bool{return op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&len(op.FieldPath)==0&&
        !op.Spread&&!op.Ellipsis&&op.BoundMask==0&&len(op.SelectCases)==0&&!op.SelectDefault&&op.Index==0&&
        (op.Op==IRComposite||len(op.CompositeKeys)==0)&&(op.Op==IRConst||op.Constant==nil)&&
        (op.Op==IRIsNil||op.Op==IRUnary||op.Token==token.ILLEGAL)}
    slot:=func(id IRPlaceID,who types.Object,span IRSpan,global bool)bool{
        if id==0||int(id)>=len(f.Places)||who==nil{return false};pl:=f.Places[id]
        if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Span!=span||obj(pl.Symbol)!=who||canonical[who]!=pl.Symbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
            !same(gt(pl.Type),who.Type())||p.Symbols[pl.Symbol].Kind!=IRSymbolVar||p.Symbols[pl.Symbol].Global!=global||p.Symbols[pl.Symbol].External{return false}
        return true
    }
    loadVar:=func(v IRValueID,node ast.Node,who types.Object,global bool,block IRBlockID,after,before int)(int,bool){
        q,ok:=exactPoint(v,node,IRLoad,block,after,before)
        if !ok||!plainOp(q.op)||len(q.op.Inputs)!=0||len(q.op.Places)!=1||!slot(q.op.Places[0],who,p.SpanNode(node),global)||
            !same(vt(v),who.Type())||!mark(q){return -1,false}
        return q.index,true
    }
    keyFields:=map[IRSpan]typedIRArchiveRootMapKey{}
    if m.key.field!=nil{keyFields[p.SpanNode(m.key.expr)]=m.key}
    for _,x:=range m.errorFields{if x.key!=nil&&x.key.field!=nil{keyFields[p.SpanNode(x.key.expr)]=*x.key}}
    usedPlaces:=map[IRPlaceID]bool{}
    var mapPlace IRPlaceID
    var mapProof typedIRArchiveReceiverFieldPhysical
    verifiedKeyFields:=map[IRPlaceID]typedIRArchiveRootMapKey{}
    seenKeyFields:=map[IRSpan]bool{}
    for _,pl:=range f.Places[1:]{
        switch pl.Kind{
        case IRPlaceSymbol:
            who:=obj(pl.Symbol);global:=who==m.global
            if (!global&&!locals[who])||!slot(pl.ID,who,pl.Span,global){return fail("actual lexical private storage or caller error read")}
        case IRPlaceField:
            if pl.Span==p.SpanNode(m.mapExpr){
                if mapPlace!=0{return fail("unique actual map field")}
                proof,e:=typedIRArchiveCheckedDirectReceiverFieldPhysical(p,f,m.mapField,pl.ID,producers);if e!=nil{return fail(e.Error())}
                mapPlace=pl.ID;mapProof=proof;usedPlaces[proof.Deref]=true
            }else{
                key,ok:=keyFields[pl.Span]
                if !ok||seenKeyFields[pl.Span]||pl.Parent==0||pl.Base!=0||pl.Index!=0||pl.Symbol!=0||len(pl.Field)!=1||pl.Field[0]!=key.ordinal||
                    !same(gt(pl.Type),key.field.Type()){return fail("exact checked by-value formal key field place")}
                x,ok:=key.expr.(*ast.SelectorExpr);if !ok||!slot(pl.Parent,key.formal,p.SpanNode(ast.Unparen(x.X)),false){return fail("actual key formal parent storage")}
                verifiedKeyFields[pl.ID]=key;seenKeyFields[pl.Span]=true
            }
        case IRPlaceDeref,IRPlaceIndex:
        default:return fail("unproved root map place kind")
        }
    }
    if mapPlace==0||len(seenKeyFields)!=len(keyFields){return fail("complete selected map/key field roster")}
    keyValue:=func(id IRValueID,key typedIRArchiveRootMapKey,block IRBlockID,after,before int)(int,bool){
        if key.field==nil{return loadVar(id,key.expr,key.formal,false,block,after,before)}
        q,ok:=exactPoint(id,key.expr,IRLoad,block,after,before)
        if !ok||len(q.op.Places)!=1||len(q.op.Inputs)!=0||!plainOp(q.op)||verifiedKeyFields[q.op.Places[0]].expr!=key.expr||
            !same(vt(id),key.field.Type())||!mark(q){return -1,false}
        return q.index,true
    }
    var mapPoint typedIRArchiveRootCutProducer
    var indexPlace IRPlaceID
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if op.Op==IRMapLookup{
            if mapPoint.block!=0||op.Span!=p.SpanNode(m.index)||len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=2||!plainOp(op)||
                !same(vt(op.Results[0]),m.elementLocal.Type())||!same(vt(op.Results[1]),m.okLocal.Type()){return fail("unique actual typed comma-ok map lookup")}
            id:=op.Places[0];if id==0||int(id)>=len(f.Places){return fail("actual map pseudo-place")}
            pl:=f.Places[id]
            if pl.Kind!=IRPlaceIndex||pl.Span!=p.SpanNode(m.index)||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||pl.Base==0||pl.Index==0||
                !same(gt(pl.Type),m.mapType.Elem())||!same(vt(pl.Base),info.TypeOf(m.mapExpr))||!same(vt(pl.Index),m.mapType.Key()){return fail("actual checked map descriptor/key pseudo-place")}
            base,ok:=exactPoint(pl.Base,m.mapExpr,IRLoad,block.ID,-1,j)
            receiver,ok2:=points[mapProof.ReceiverValue]
            if !ok||!ok2||!plainOp(base.op)||len(base.op.Inputs)!=0||len(base.op.Places)!=1||base.op.Places[0]!=mapPlace||
                receiver.block!=block.ID||receiver.index>=base.index||!mark(receiver)||!mark(base){return fail("actual receiver sampled map field before lookup")}
            if _,ok:=keyValue(pl.Index,m.key,block.ID,base.index,j);!ok{return fail("actual ordered checked lookup key")}
            mapPoint=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j};indexPlace=id
            if !mark(mapPoint){return fail("unique lookup coordinate")};usedPlaces[id]=true
        }
    }}
    if mapPoint.block==0{return fail("missing actual comma-ok map producer")}
    for _,pl:=range f.Places[1:]{if (pl.Kind==IRPlaceDeref||pl.Kind==IRPlaceIndex)&&!usedPlaces[pl.ID]{return fail("unproved pointer/map pseudo-place")}}
    element,okValue:=mapPoint.op.Results[0],mapPoint.op.Results[1]
    mapSlots:=map[types.Object]IRValueID{m.elementLocal:element,m.okLocal:okValue}
    localSpans:=map[types.Object]IRSpan{m.elementLocal:p.SpanNode(ast.Unparen(m.assignment.Lhs[0])),m.okLocal:p.SpanNode(ast.Unparen(m.assignment.Lhs[1]))}
    declared:=map[types.Object]int{};stored:=map[types.Object]int{};localSymbols:=map[types.Object]IRSymbolID{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        q:=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
        switch op.Op{
        case IRDeclare:
            who:=obj(op.Symbol)
            meta:=op;meta.Symbol=0
            if mapSlots[who]==0||canonical[who]!=op.Symbol||declared[who]!=0||block.ID!=mapPoint.block||j<=mapPoint.index||op.Span!=p.SpanNode(m.assignment)||
                len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||!plainOp(meta)||!same(gt(op.Type),who.Type())||!same(gt(p.Symbols[op.Symbol].Type),who.Type())||!mark(q){return fail("two actual checked local declarations")}
            declared[who]=j+1;localSymbols[who]=op.Symbol
        case IRStore:
            if len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0||!plainOp(op)||op.Places[0]==0||int(op.Places[0])>=len(f.Places)||block.ID!=mapPoint.block{return fail("only checked map result local stores")}
            pl:=f.Places[op.Places[0]];who:=obj(pl.Symbol)
            if mapSlots[who]==0||localSymbols[who]!=pl.Symbol||!slot(pl.ID,who,localSpans[who],false){return fail("no caller/map/receiver write; actual map result LHS place")}
            if op.Span!=p.SpanNode(m.assignment)||op.Inputs[0]!=mapSlots[who]||stored[who]!=0||declared[who]==0||j+1<=declared[who]||!mark(q){return fail("one actual ordered comma-ok local store")}
            stored[who]=j+1
        }
    }}
    if len(declared)!=2||len(stored)!=2||len(localSymbols)!=2||declared[m.elementLocal]>=declared[m.okLocal]||declared[m.okLocal]>=stored[m.elementLocal]||stored[m.elementLocal]>=stored[m.okLocal]{return fail("complete actual ordered two local declaration/result stores")}
    var nilBranch,absentBranch,nilRet,absentRet,cutRet IRBlockID
    for _,block:=range f.Blocks[1:]{
        term:=block.Term
        switch term.Kind{
        case IRBranch:
            if len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{return fail("exact checked branch geometry")}
            if term.Span==p.SpanNode(m.nilGuard){if nilBranch!=0{return fail("duplicate nil guard")};nilBranch=block.ID
            }else if term.Span==p.SpanNode(m.absentGuard){if absentBranch!=0{return fail("duplicate absent guard")};absentBranch=block.ID
            }else{return fail("unproved additional branch")}
        case IRReturn:
            if term.UseResultSlots||len(term.Inputs)!=2{return fail("actual unnamed returned tuple")}
            switch term.Span{
            case p.SpanNode(m.nilReturn):if nilRet!=0{return fail("duplicate nil return")};nilRet=block.ID
            case p.SpanNode(m.absentReturn):if absentRet!=0{return fail("duplicate absent return")};absentRet=block.ID
            case p.SpanNode(m.cutReturn):if cutRet!=0{return fail("duplicate cut return")};cutRet=block.ID
            default:return fail("unproved additional return")
            }
        case IRJump,IRUnreachable:
        default:return fail("unproved root terminator")
        }
    }
    if nilBranch==0||absentBranch==0||nilRet==0||absentRet==0||cutRet==0{return fail("complete nil/map/absent/cut CFG")}
    nb,ab:=f.Blocks[nilBranch],f.Blocks[absentBranch]
    ncond:=nb.Term.Inputs[0];np,ok:=exactPoint(ncond,ast.Unparen(m.nilGuard.Cond),IRIsNil,nilBranch,-1,len(nb.Instrs))
    if !ok||np.op.Token!=token.EQL||len(np.op.Inputs)!=1||len(np.op.Places)!=0||!plainOp(np.op)||!mark(np){return fail("actual receiver nil equality")}
    if _,ok:=loadVar(np.op.Inputs[0],m.nilIdent,sig.Recv(),false,nilBranch,-1,np.index);!ok{return fail("actual nil comparison receiver operand")}
    acond:=ab.Term.Inputs[0];ap,ok:=exactPoint(acond,ast.Unparen(m.absentGuard.Cond),IRUnary,absentBranch,-1,len(ab.Instrs))
    if !ok||ap.op.Token!=token.NOT||len(ap.op.Inputs)!=1||len(ap.op.Places)!=0||!plainOp(ap.op)||!mark(ap){return fail("actual map absence predicate")}
    statusLoad,ok:=loadVar(ap.op.Inputs[0],m.okIdent,m.okLocal,false,absentBranch,-1,ap.index);if !ok{return fail("actual comma-ok status read")}
    // For this bounded straight-line-with-two-guards source, each
    // physical arm must follow a unique chain of jumps to its checked
    // next branch or return, and no chain may bypass the lookup.
    seenPath:=map[IRBlockID]bool{}
    path:=func(start,end,required IRBlockID)bool{
        seen:=map[IRBlockID]bool{};found:=required==0
        for start!=0&&int(start)<len(f.Blocks)&&!seen[start]{
            if seenPath[start]&&start!=end{return false};seen[start]=true;seenPath[start]=true
            if start==required{found=true}
            if start==end{return found}
            term:=f.Blocks[start].Term
            if term.Kind!=IRJump||len(term.Targets)!=1{return false};start=term.Targets[0]
        }
        return false
    }
    if !path(f.Entry,nilBranch,0)||!path(nb.Term.Targets[0],nilRet,0)||!path(nb.Term.Targets[1],absentBranch,mapPoint.block)||
        !path(ab.Term.Targets[0],absentRet,0)||!path(ab.Term.Targets[1],cutRet,0){return fail("nil safety, absence and presence paths with actual map producer")}
    if !typedIRArchiveRootMapStoresBeforeStatus(mapPoint.block,absentBranch,mapPoint.index,stored[m.elementLocal],stored[m.okLocal],statusLoad){return fail("lookup and both actual result-local stores before status read")}
    // The map header and both local stores are in one verified lookup
    // block; check no instruction effect is hidden in an unreachable
    // block when we finish marking the complete source effect roster.
    proveConst:=func(v IRValueID,node ast.Expr,want constant.Value,t types.Type,block IRBlockID,before int)bool{
        if want==nil||!same(vt(v),t){return false};q,ok:=points[v]
        if !ok||q.block!=block||q.index>=before{return false}
        if q.op.Op==IRConvert{
            if !plainOp(q.op)||len(q.op.Inputs)!=1||len(q.op.Places)!=0||
                (q.op.Span!=p.SpanNode(node)&&q.op.Span!=p.SpanNode(m.nilReturn)&&q.op.Span!=p.SpanNode(m.absentReturn))||!mark(q){return false}
            before=q.index;v=q.op.Inputs[0];q,ok=points[v]
            if !ok||q.block!=block||q.index>=before||vt(v)==nil||!types.AssignableTo(vt(v),t){return false}
        }
        return q.op.Op==IRConst&&q.op.Span==p.SpanNode(ast.Unparen(node))&&q.op.Constant!=nil&&q.op.Constant.Kind()==want.Kind()&&
            constant.Compare(q.op.Constant,token.EQL,want)&&len(q.op.Places)==0&&len(q.op.Inputs)==0&&plainOp(q.op)&&mark(q)
    }
    falseVal:=constant.MakeBool(false)
    termN,termA,termC:=f.Blocks[nilRet].Term,f.Blocks[absentRet].Term,f.Blocks[cutRet].Term
    if !proveConst(termN.Inputs[0],m.nilReturn.Results[0],falseVal,types.Typ[types.Bool],nilRet,len(f.Blocks[nilRet].Instrs))||
        !proveConst(termA.Inputs[0],m.absentReturn.Results[0],falseVal,types.Typ[types.Bool],absentRet,len(f.Blocks[absentRet].Instrs)){return fail("actual distinct early false results")}
    globalValue:=termN.Inputs[1]
    if _,ok:=loadVar(globalValue,m.globalUse,m.global,true,nilRet,-1,len(f.Blocks[nilRet].Instrs));!ok{return fail("actual caller-owned error read on nil return only")}
    globalPoint:=points[globalValue];globalSymbol:=f.Places[globalPoint.op.Places[0]].Symbol
    box:=termA.Inputs[1];bp,ok:=exactPoint(box,m.absentReturn,IRBox,absentRet,-1,len(f.Blocks[absentRet].Instrs))
    if !ok||!plainOp(bp.op)||len(bp.op.Inputs)!=1||len(bp.op.Places)!=0||!same(vt(box),types.Universe.Lookup("error").Type())||!mark(bp){return fail("actual canonical error boxing")}
    record:=bp.op.Inputs[0];rp,ok:=exactPoint(record,m.errorLiteral,IRComposite,absentRet,-1,bp.index)
    if !ok||!plainOp(rp.op)||len(rp.op.Places)!=0||len(rp.op.Inputs)!=len(m.errorFields)||len(rp.op.CompositeKeys)!=len(m.errorFields)||
        !same(vt(record),types.NewPointer(m.errorRecord))||!mark(rp){return fail("actual fresh concrete keyed error pointer")}
    after:=-1
    for j,field:=range m.errorFields{
        if len(rp.op.CompositeKeys[j])!=1||rp.op.CompositeKeys[j][0]!=field.ordinal{return fail("exact checked error field ordinal")}
        id:=rp.op.Inputs[j]
        if !same(vt(id),field.field.Type()){return fail("actual error field typed argument")}
        if field.key!=nil{
            n,ok:=keyValue(id,*field.key,absentRet,after,rp.index);if !ok{return fail("actual repeated lookup key in error")};after=n
        }else{
            if !proveConst(id,field.value,field.constant,field.field.Type(),absentRet,rp.index)||points[id].index<=after{return fail("actual keyed error scalar")}
            after=points[id].index
        }
    }
    row:=s.calls[m.cut];target:=row.target.origin
    ref,ok:=b.Graph.Resolve(f.Instance,m.cut.Fun)
    if !ok||ref.Origin!=target||ref.Kind!=typedIRBoundMethod||ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0||
        ref.Selection==nil||ref.Selection.Obj()!=target||!typedIRArchiveClosureSelectionMatches(ref.Selection,row.site.Site)||ref.Signature==nil||!types.Identical(ref.Signature,target.Type()){return fail("exact unexpanded checked method instance")}
    symbol,e:=b.FunctionSymbol(ref.Instance);if e!=nil||symbol==0||obj(symbol)!=target||p.Function(symbol)!=nil{return fail("actual checked cut symbol no implementation")}
    cp,ok:=points[termC.Inputs[0]]
    if !ok||cp.block!=cutRet||cp.op.Op!=IRCall||cp.op.Span!=p.SpanNode(m.cut)||!slices.Equal(cp.op.Results,termC.Inputs)||len(cp.op.Inputs)!=len(m.cut.Args)||len(cp.op.Places)!=0||
        cp.op.Symbol!=0||cp.op.Instance!=0||cp.op.Callee==0||!same(gt(cp.op.Type),ref.Signature)||cp.op.Spread||cp.op.Ellipsis||!mark(cp){return fail("actual direct cut tuple return")}
    callMeta:=cp.op;callMeta.Callee=0;if !plainOp(callMeta){return fail("exact physical cut call metadata")}
    methodValue:=cp.op.Callee;mp,ok:=exactPoint(methodValue,m.method,IRMethodRef,cutRet,-1,cp.index)
    if !ok||mp.op.Symbol!=symbol||mp.op.Instance!=ref.Instance||mp.op.Receiver!=IRReceiverPointer||len(mp.op.FieldPath)!=0||len(mp.op.Inputs)!=1||
        len(mp.op.Places)!=0||!same(gt(mp.op.Type),ref.Signature)||!mark(mp){return fail("actual sampled pointer cut method")}
    methodMeta:=mp.op;methodMeta.Symbol=0;methodMeta.Instance=0;methodMeta.Receiver=IRReceiverNone;if !plainOp(methodMeta){return fail("exact physical cut method metadata")}
    recv:=mp.op.Inputs[0]
    // The ordinary checked bound-method lowerer samples its actual
    // receiver place at the whole callable selector span; the place
    // itself retains the direct element identifier source span.
    recvPoint,ok:=exactPoint(recv,m.method,IRLoad,cutRet,-1,mp.index)
    if !ok||!plainOp(recvPoint.op)||len(recvPoint.op.Inputs)!=0||len(recvPoint.op.Places)!=1||
        !slot(recvPoint.op.Places[0],m.elementLocal,p.SpanNode(ast.Unparen(m.method.X)),false)||
        !same(vt(recv),m.elementLocal.Type())||!mark(recvPoint){return fail("actual map element sampled receiver")}
    after=mp.index
    for j,x:=range m.cut.Args{
        n,ok:=loadVar(cp.op.Inputs[j],ast.Unparen(x),sig.Params().At(j),false,cutRet,after,cp.index)
        if !ok||!same(vt(cp.op.Inputs[j]),ref.Signature.Params().At(j).Type()){return fail("actual checked ordered forwarded cut formal")};after=n
    }
    for j,v:=range termC.Inputs{if !same(vt(v),sig.Results().At(j).Type()){return fail("actual cut result type")}}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if !known[typedIRArchiveRootMapPoint{block.ID,j}]||!seenPath[block.ID]{return fail(fmt.Sprintf("unproved actual root map operation %d at block %d instruction %d",op.Op,block.ID,j))}
    }}
    out:=&typedIRArchiveRootCutIRReport{Schema:"go2rust-archive-diagnostic-root-cut-local-ir/v1",Root:s.root.row.ID,Status:"local_ir_checked",Declaration:&s.root.row,
        TypeRows:len(p.Types)-1,Blocks:len(f.Blocks)-1,Values:len(f.Values)-1,Places:len(f.Places)-1,Operations:map[string]int{},
        Calls:[]typedIRArchiveRootCutIRCallRow{},Fields:[]typedIRArchiveRootCutFieldRow{},FormalRows:[]typedIRArchiveLocalIRFormal{},ValueRows:[]typedIRArchiveLocalIRValue{},
        PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
    out.MapLookup=&typedIRArchiveRootMapIR{MapFieldOrdinal:m.mapField.ordinal,MapField:mapPlace,MapIndex:indexPlace,MapValue:f.Places[indexPlace].Base,KeyValue:f.Places[indexPlace].Index,
        Element:element,OK:okValue,ElementLocal:localSymbols[m.elementLocal],OKLocal:localSymbols[m.okLocal],NilGuard:nilBranch,Lookup:mapPoint.block,AbsentGuard:absentBranch,
        NilReturn:nilRet,AbsentReturn:absentRet,CutReturn:cutRet,NilTargets:append([]IRBlockID{},nb.Term.Targets...),AbsentTargets:append([]IRBlockID{},ab.Term.Targets...),
        GlobalError:globalSymbol,GlobalErrorLoad:globalValue,ErrorRecord:record,ErrorBox:box,ErrorKeys:typedIRArchiveRootMapCopyKeys(rp.op.CompositeKeys),ErrorInputs:append([]IRValueID{},rp.op.Inputs...),
        GlobalErrorFile:m.globalDecl.path,GlobalErrorFileSHA:m.globalDecl.fileSHA,GlobalErrorDeclarationSHA:m.globalDecl.declSHA,GlobalErrorStart:m.globalDecl.span[0],GlobalErrorEnd:m.globalDecl.span[1]}
    out.Calls=append(out.Calls,typedIRArchiveRootCutIRCallRow{Declaration:row.target.row,Site:row.site.Site,Instance:ref.Instance,Symbol:symbol,Block:cutRet,Instruction:cp.index,MethodValue:methodValue,ReceiverValue:recv,Inputs:append([]IRValueID{},cp.op.Inputs...),Results:append([]IRValueID{},cp.op.Results...)})
    span:=func(sp IRSpan)typedIRArchiveLocalIRSpan{return typedIRArchiveLocalIRSpan{Known:sp.File!=0,Start:sp.Start,End:sp.End}}
    fieldText,e:=budget.typeText(m.mapField.field.Type());if e!=nil{return fail(e.Error())}
    out.Fields=append(out.Fields,typedIRArchiveRootCutFieldRow{Span:span(f.Places[mapPlace].Span),Name:m.mapField.field.Name(),Ordinal:m.mapField.ordinal,Type:fieldText,Place:mapPlace,Parent:f.Places[mapPlace].Parent,DirectReceiver:true})
    // Stable physical order, not map iteration order in source receipts.
    for _,pl:=range f.Places[1:]{if key,ok:=verifiedKeyFields[pl.ID];ok{
        display,e:=budget.typeText(key.field.Type());if e!=nil{return fail(e.Error())}
        out.Fields=append(out.Fields,typedIRArchiveRootCutFieldRow{Span:span(pl.Span),Name:key.field.Name(),Ordinal:key.ordinal,Type:display,Place:pl.ID,Parent:pl.Parent})
    }}
    if e=budget.spendReceipt(len(out.MapLookup.ErrorInputs)+len(out.MapLookup.ErrorKeys)+len(out.MapLookup.NilTargets)+len(out.MapLookup.AbsentTargets),m.globalDecl.path,m.globalDecl.fileSHA,m.globalDecl.declSHA,fieldText);e!=nil{return fail(e.Error())}
    return typedIRArchiveRootCutReportRows(s,p,f,budget,out)
}
