package compiler

// A bounded physical reaching-definition fact for an ordinary lexical
// error slot. This is not a returned-family provider, does not refine
// nilness itself, and never makes an external call non-returning.

import (
    "go/ast"
    "go/types"
)

type typedIRLocalErrorWriteObservation struct {
    Block IRBlockID
    Row, Ordinal int
    Value IRValueID
}
type typedIRLocalErrorFlow struct{
    kind uint8 // 0 unreachable; 1 initial/reset; 2 one physical store; 3 non-singleton
    write typedIRLocalErrorWriteObservation
}
func typedIRLocalErrorFlowJoin(a,b typedIRLocalErrorFlow)typedIRLocalErrorFlow{
    switch{
    case a.kind==0:return b
    case b.kind==0||a==b:return a
    default:return typedIRLocalErrorFlow{kind:3}
    }
}

func typedIRObserveLocalErrorWrite(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,obj *types.Var,load IRValueID)(typedIRLocalErrorWriteObservation,bool){
    var none typedIRLocalErrorWriteObservation
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||obj==nil||f.InitOwner||
        f.Instance==0||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||
        f.Decl==nil||f.Body==nil||f.Receiver!=0||f.Closure!=0||
        f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Blocks)>256||len(f.Values)>16384||len(f.Places)>16384||
        load==0||int(load)>=len(f.Values){return none,false}
    src:=p.SourcePackage(f.Package)
    if src==nil||src.Info==nil||src.Type==nil||obj.Pkg()!=src.Type||obj.Parent()==src.Type.Scope()||
       !types.Identical(obj.Type(),types.Universe.Lookup("error").Type()){return none,false}
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols){return none,false}
    owned:=0;for _,s:=range f.Locals{if s==slot{owned++}}
    if owned!=1{return none,false}
    for _,g:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
        for _,s:=range g{if s==slot{return none,false}}
    }
    for _,other:=range p.Functions{
        if other==nil{return none,false}
        if other!=f{
            for _,group:=range [][]IRSymbolID{other.Captures,other.CapturedCells,other.Params,other.Results,other.Locals}{
                for _,s:=range group{if s==slot{return none,false}}
            }
        }
    }
    sym:=p.Symbols[slot]
    if sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.External||sym.Global||
        sym.Type==0||int(sym.Type)>=len(p.Types)||p.Types[sym.Type].Go==nil||
        !types.Identical(p.Types[sym.Type].Go,obj.Type()){return none,false}

    // First bind the real place to the actual checked lexical identifier.
    // This is a source membership check, not a spelling comparison.
    ids:=map[IRSpan]int{}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok&&(src.Info.Uses[id]==obj||src.Info.Defs[id]==obj){ids[p.SpanNode(id)]++}
        // A local declaration without initializer lowers its generated
        // zero-store place at the actual ValueSpec, not the identifier.
        if spec,ok:=n.(*ast.ValueSpec);ok&&len(spec.Names)==1&&len(spec.Values)==0&&src.Info.Defs[spec.Names[0]]==obj{
            ids[p.SpanNode(spec)]++
        }
        return true
    })
    targets:=map[IRPlaceID]bool{}
    for j:=1;j<len(f.Places);j++{
        place:=f.Places[j]
        if place.ID!=IRPlaceID(j){return none,false}
        if place.Symbol!=slot{continue}
        if place.Kind!=IRPlaceSymbol||place.Type!=sym.Type||place.Parent!=0||place.Base!=0||place.Index!=0||
            len(place.Field)!=0||ids[place.Span]!=1{return none,false}
        targets[place.ID]=true
    }
    if len(targets)==0{return none,false}
    // No derived addressable place can indirectly write or expose the cell.
    for _,place:=range f.Places[1:]{
        if place.Parent!=0&&(int(place.Parent)>=len(f.Places)||targets[place.Parent]){return none,false}
    }
    effects:=map[IRBlockID]map[int]typedIRLocalErrorFlow{}
    var foundBlock IRBlockID
    foundRow:=-1;instructions:=0
    for j:=1;j<len(f.Blocks);j++{
        block:=f.Blocks[j]
        if block.ID!=IRBlockID(j){return none,false}
        switch block.Term.Kind{
        case IRJump:if len(block.Term.Targets)!=1{return none,false}
        case IRBranch:if len(block.Term.Targets)!=2{return none,false}
        case IRReturn,IRUnreachable:if len(block.Term.Targets)!=0{return none,false}
        default:return none,false
        }
        for _,to:=range block.Term.Targets{if to==0||int(to)>=len(f.Blocks){return none,false}}
        changes:=map[int]typedIRLocalErrorFlow{};effects[block.ID]=changes
        for row,op:=range block.Instrs{
            instructions++;if instructions>8192{return none,false}
            ord:=-1
            for k,id:=range op.Places{
                if id==0||int(id)>=len(f.Places){return none,false}
                if targets[id]{if ord>=0{return none,false};ord=k}
            }
            if op.Symbol==slot{
                if op.Op!=IRDeclare||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||op.Type!=sym.Type{return none,false}
                changes[row]=typedIRLocalErrorFlow{kind:1}
            }
            if ord>=0{
                if op.Symbol!=0{return none,false}
                switch op.Op{
                case IRStore:
                    if len(op.Places)!=len(op.Inputs)||len(op.Results)!=0{return none,false}
                    v:=op.Inputs[ord]
                    if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Type!=sym.Type{return none,false}
                    changes[row]=typedIRLocalErrorFlow{kind:2,write:typedIRLocalErrorWriteObservation{block.ID,row,ord,v}}
                case IRLoad:
                    if len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=1||op.Type!=sym.Type{return none,false}
                    if op.Results[0]==load{
                        if foundRow>=0||f.Values[load].ID!=load||f.Values[load].Type!=sym.Type||
                            f.Places[op.Places[0]].Span!=op.Span{return none,false}
                        foundBlock,foundRow=block.ID,row
                    }
                default:
                    // Addresses, captures or any unmodeled place-write
                    // refuse, even in an ordinary-unreachable block.
                    return none,false
                }
            }
            for _,v:=range op.Results{if v==load&&(op.Op!=IRLoad||ord<0){return none,false}}
        }
    }
    if foundRow<0{return none,false}
    // Use every physical normal edge. Do NOT identify a stock Exit call
    // by name or infer a nil guard. Loops retain the current write Site,
    // not a single historical evaluation of that store's Value ID.
    in:=make([]typedIRLocalErrorFlow,len(f.Blocks))
    in[f.Entry]=typedIRLocalErrorFlow{kind:1}
    for round:=0;round<=2*len(in)+1;round++{
        changed:=false
        for j:=1;j<len(f.Blocks);j++{
            state:=in[j];if state.kind==0{continue}
            block:=f.Blocks[j]
            for row:=range block.Instrs{if w,ok:=effects[block.ID][row];ok{state=w}}
            for _,to:=range block.Term.Targets{
                next:=typedIRLocalErrorFlowJoin(in[to],state)
                if next!=in[to]{in[to]=next;changed=true}
            }
        }
        if changed{continue}
        state:=in[foundBlock];if state.kind==0{return none,false}
        for row:=0;row<foundRow;row++{if w,ok:=effects[foundBlock][row];ok{state=w}}
        if state.kind!=2{return none,false}
        return state.write,true
    }
    return none,false
}

// Ordinary nonarchive authority is shared by both consuming family
// proofs. The structural reaching-write observer itself is not an
// authority issuer. A disposable archive graph deliberately has
// archiveSource and ownedV7 nil and therefore needs this explicit veto.
func typedIRLocalErrorOrdinaryProfile(p *IRProgram,b *typedIRInstanceBindings)bool{
    return p!=nil&&b!=nil&&b.Program==p&&b.Graph!=nil&&
        b.Graph.archiveCutObservation==nil&&b.Graph.selectedSourceProgram==nil&&b.Graph.manualPlan==nil&&
        p.Entry!=0&&len(p.TestRoots)==0&&p.archiveSource==nil&&p.ownedV7==nil&&
        p.archiveDisposableTerminal==nil&&p.archiveStartupPreview==nil&&
        p.TestingPackage==nil&&p.TestingType==nil&&p.Compiler!=nil&&
        !p.Compiler.typedIRReadableLocals&&!p.Compiler.typedIRReadableModules&&
        typedIRNativeReturnedOrdinaryProfile(p)&&len(p.Functions)<=128
}

// Install only the existing last-write lattice input at a load whose
// ordinary lexical error slot has exactly one proved reaching store.
// Unproved, capped, already same-block, escaped, or other profile sites
// retain the old conservative initial-nil/formal/all-writes fallback.
// The source proof chooses a physical value, never its dynamic family,
// and does not install a native provider or grant startup or emission.
func typedIRRefineDirectLocalErrorLoads(q *typedIRInterfacePlanner,m *typedIRDirectFunctionFamily){
    if q==nil||q.program==nil||q.familyBindings==nil||m==nil||m.f==nil{return}
    p,b,f:=q.program,q.familyBindings,m.f
    if !typedIRLocalErrorOrdinaryProfile(p,b)||
        f.Decl==nil||f.Body==nil||f.InitOwner||f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0{return}
    type candidate struct{load IRValueID;slot IRSymbolID;obj *types.Var}
    var candidates []candidate
    for _,bid:=range m.blocks{
        if bid==0||int(bid)>=len(f.Blocks){return}
        for _,op:=range f.Blocks[bid].Instrs{
            if op.Op!=IRLoad||len(op.Places)!=1||len(op.Results)!=1{continue}
            id:=op.Results[0]
            if !m.defs[id]||m.lastLoad[id]!=0{continue}
            slot,ok:=directFamilySlot(p,f,op.Places[0])
            if !ok||!m.locals[slot]||m.escaped[slot]{continue}
            if _,formal:=m.formal[slot];formal{continue}
            obj,ok:=p.Symbols[slot].Object.(*types.Var)
            if !ok||obj==nil||!types.Identical(obj.Type(),types.Universe.Lookup("error").Type()){continue}
            if len(candidates)==32{return} // bounded complete candidate roster or old conservative fallback
            candidates=append(candidates,candidate{id,slot,obj})
        }
    }
    for _,c:=range candidates{
        if m.lastLoad[c.load]!=0||m.escaped[c.slot]{continue}
        write,ok:=typedIRObserveLocalErrorWrite(p,b,f,c.obj,c.load)
        if !ok||write.Value==0||!m.defs[write.Value]||!directFamilyValueInterface(p,f,write.Value)||
            b.locals[f.Instance][c.obj]!=c.slot{continue}
        m.lastLoad[c.load]=write.Value
    }
}
