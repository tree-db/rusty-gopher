package compiler

import "go/types"

// Only a separately authenticated typed synchronous range-result write
// receipt can supply this shared slot. Ordinary captured slots remain
// escaped in the existing local and storage analyses.
type typedIRDirectRangeResultWrite struct {
    frame *typedIRDirectFunctionFamily
    value IRValueID
}

type typedIRDirectRangeResultFamily struct {
    owner *typedIRDirectFunctionFamily
    writes []typedIRDirectRangeResultWrite
    family typedIRDirectFamily
}

func directRangeFamilyReachable(m *typedIRDirectFunctionFamily,block IRBlockID)bool{
    for _,id:=range m.blocks{if id==block{return true}}
    return false
}

// The actual E receipt owns lexical source, closure, capture, call and
// no-escape authority. Join only the actual typed store operands from
// those frames. Independently match the reachable store census to this
// solver's already-indexed exact direct slots, so a missing write can
// never be mistaken for an initial or last value.
func(s *typedIRDirectFamilies) rangeResultGroup(owner *typedIRDirectFunctionFamily,ordinal int,receipt *typedIRRangeResultWrites,cache map[*IRFunction]*typedIRDirectFunctionFamily)(*typedIRDirectRangeResultFamily,[]*typedIRDirectFunctionFamily){
    p:=s.q.program
    if receipt==nil||receipt.Owner!=owner.f||receipt.ResultOrdinal!=ordinal||
        ordinal<0||ordinal>=len(owner.f.Results)||receipt.Slot!=owner.f.Results[ordinal]||
        owner.deferSeen||owner.f.RangeDeferOwner!=0||len(receipt.Frames)==0{return nil,nil}
    slot:=receipt.Slot
    target:=owner.sig.Results().At(ordinal).Type()
    if _,ok:=typedIRRuntimeInterface(target);!ok{return nil,nil}
    frames:=map[*IRFunction]*typedIRDirectFunctionFamily{owner.f:owner}
    var added []*typedIRDirectFunctionFamily
    for _,f:=range receipt.Frames{
        if f==nil||frames[f]!=nil||f.RangeDeferOwner!=0{return nil,nil}
        m:=cache[f]
        if m==nil{
            m=directFamilyFrame(p,f,true)
            if m==nil{return nil,nil}
            // Do not install a synthetic frame as a translated direct
            // call target or grant it the private storage alias analysis.
            added=append(added,m)
        }
        if m.deferSeen{return nil,nil}
        frames[f]=m
    }
    want:=map[*typedIRDirectFunctionFamily]map[IRValueID]int{}
    for _,m:=range frames{
        counts:=map[IRValueID]int{}
        for _,v:=range m.writes[slot]{counts[v]++}
        want[m]=counts
    }
    out:=&typedIRDirectRangeResultFamily{owner:owner,family:directFamilyAtom(directFamilyNil)}
    type physicalStore struct{f *IRFunction; block IRBlockID; instruction,ordinal int}
    seen:=map[physicalStore]bool{}
    for _,w:=range receipt.Writes{
        m:=frames[w.Function]
        if m==nil||w.Block==0||int(w.Block)>=len(m.f.Blocks){return nil,nil}
        if !directRangeFamilyReachable(m,w.Block){continue}
        key:=physicalStore{w.Function,w.Block,w.InstructionIndex,w.InputOrdinal}
        if seen[key]{return nil,nil};seen[key]=true
        block:=m.f.Blocks[w.Block]
        if w.InstructionIndex<0||w.InstructionIndex>=len(block.Instrs){return nil,nil}
        op:=block.Instrs[w.InstructionIndex]
        if op.Op!=IRStore||w.InputOrdinal<0||w.InputOrdinal>=len(op.Inputs)||
            w.InputOrdinal>=len(op.Places)||op.Inputs[w.InputOrdinal]!=w.Value||
            op.Places[w.InputOrdinal]!=w.Place||!m.defs[w.Value]{return nil,nil}
        actual,ok:=directFamilySlot(p,m.f,w.Place)
        if !ok||actual!=slot{return nil,nil}
        t,err:=irInterfaceValueType(p,m.f,w.Value)
        if err!=nil||!types.Identical(t,target)||want[m][w.Value]<=0{return nil,nil}
        want[m][w.Value]--
        out.writes=append(out.writes,typedIRDirectRangeResultWrite{frame:m,value:w.Value})
    }
    for _,counts:=range want{for _,remaining:=range counts{if remaining!=0{return nil,nil}}}
    return out,added
}

func(s *typedIRDirectFamilies) prepareRangeResultFamilies(){
    b:=s.q.familyBindings
    if b==nil||b.Program!=s.q.program||b.Graph==nil{return}
    cache:=map[*IRFunction]*typedIRDirectFunctionFamily{}
    // Snapshot actual direct function order before adding auxiliary
    // callback frames. The latter are never entries in s.functions.
    owners:=append([]*typedIRDirectFunctionFamily(nil),s.order...)
    for _,m:=range owners{
        if m.deferSeen||m.f.RangeDeferOwner!=0||b.RangeReturnOwner(m.f)==nil{continue}
        for j,slot:=range m.f.Results{
            if !m.escaped[slot]{continue}
            if _,ok:=typedIRRuntimeInterface(m.sig.Results().At(j).Type());!ok{continue}
            receipt,err:=typedIRCheckedRangeResultWrites(b,m.f,slot)
            if err!=nil{continue} // conservative old escape behavior
            group,added:=s.rangeResultGroup(m,j,receipt,cache)
            if group==nil{continue}
            for _,frame:=range added{
                cache[frame.f]=frame
                s.order=append(s.order,frame)
            }
            if m.rangeResults==nil{m.rangeResults=map[IRSymbolID]*typedIRDirectRangeResultFamily{}}
            m.rangeResults[slot]=group
            s.rangeResults=append(s.rangeResults,group)
        }
    }
}

func(s *typedIRDirectFamilies) stepRangeResultFamilies()bool{
    changed:=false
    for _,group:=range s.rangeResults{
        for _,w:=range group.writes{
            f:=s.value(w.frame,w.value)
            // An interface-valued yield formal is not an outer
            // function formal. Only a source fact from the actual
            // direct owner invocation may survive its ordinal across
            // the caller's parametric substitution.
            if w.frame!=group.owner{
                var closed typedIRDirectFamily
                for atom:=range f{
                    if atom.kind==directFamilyFormal{atom=typedIRDirectAtom{kind:directFamilyUnknown}}
                    closed,_=directFamilyJoin(closed,typedIRDirectFamily{atom:true})
                }
                f=closed
            }
            next,c:=directFamilyJoin(group.family,f)
            group.family=next;changed=changed||c
        }
    }
    return changed
}

func(s *typedIRDirectFamilies) finishRangeResultFamilies()bool{
    changed:=false
    for _,group:=range s.rangeResults{
        for _,w:=range group.writes{
            if len(s.value(w.frame,w.value))!=0{continue}
            next,c:=directFamilyJoin(group.family,directFamilyAtom(directFamilyUnknown))
            group.family=next;changed=changed||c
        }
    }
    return changed
}
