package compiler

import "go/types"

// A record family is an ordinary by-value structural leaf summary of
// an actual concrete parameter/result type. It is not a summary of
// an arbitrary referenced object, pointer receiver, captured cell or
// dynamic dispatcher. Each path is an existing checked interface
// leaf of that exact record (directStorageLeaves).
func(s *typedIRDirectFamilies) recordCallLeaf(m *typedIRDirectFunctionFamily,i IRInstr,id IRValueID,leaf typedIRStorageLeaf)typedIRDirectFamily{
    unknown:=func()typedIRDirectFamily{return directFamilyAtom(directFamilyUnknown)}
    if s==nil||s.q==nil||m==nil||m.f==nil||i.Op!=IRCall||leaf.key==""||
        leaf.key!=directStorageKey(leaf.fields)||!m.defs[id]{return unknown()}
    actual:=directStorageValueType(s.q.program,m.f,id)
    if !directStorageHasLeaf(actual,leaf.key){return unknown()}
    callee:=s.target(m.f,i)
    if callee==nil||callee.sig==nil{return unknown()}
    ordinal:=-1
    for j,result:=range i.Results{
        if result!=id{continue}
        if ordinal>=0{return unknown()}
        ordinal=j
    }
    if ordinal<0||ordinal>=callee.sig.Results().Len()||ordinal>=len(callee.recordReturns)||
        !types.Identical(actual,callee.sig.Results().At(ordinal).Type())||
        !directStorageHasLeaf(callee.sig.Results().At(ordinal).Type(),leaf.key){return unknown()}
    // The finite result ordinal and its exact checked field path
    // select the callee's structural equation. The existing actual
    // normalized call target supplies ordinary sampled argument IDs.
    return s.substitute(m,i,callee.recordReturns[ordinal][leaf.key])
}

func(s *typedIRDirectFamilies) stepRecordReturns(m *typedIRDirectFunctionFamily,term IRTerminator)bool{
    if s==nil||s.q==nil||m==nil||m.storage==nil||m.sig==nil||
        len(m.recordReturns)!=m.sig.Results().Len()||term.Kind!=IRReturn{return false}
    p:=s.q.program
    changed:=false
    for j:=range m.recordReturns{
        actual:=m.sig.Results().At(j).Type()
        if _,record:=actual.Underlying().(*types.Struct);!record{continue}
        for _,leaf:=range directStorageLeaves(actual){
            if leaf.key==""{continue}
            fact:=directFamilyAtom(directFamilyUnknown)
            if term.UseResultSlots{
                // Named ordinary result cells share the lexical
                // return protocol. No new defer/callback/escaped
                // result-storage authority is granted here.
                if !m.deferSeen&&m.f.RangeDeferOwner==0&&len(term.Inputs)==0&&j<len(m.f.Results){
                    slot:=m.f.Results[j]
                    t:=directStorageSymbolType(p,slot)
                    if t!=nil&&types.Identical(t,actual)&&m.locals[slot]&&!m.escaped[slot]{
                        fact=m.storage.cell(typedIRStorageLoc{root:slot,path:leaf.key})
                    }
                }
            }else if len(term.Inputs)==len(m.recordReturns){
                id:=term.Inputs[j]
                t:=directStorageValueType(p,m.f,id)
                if t!=nil&&types.Identical(t,actual){
                    fact=m.storage.value(s,id,leaf.key)
                }
            }
            if m.recordReturns[j]==nil{m.recordReturns[j]=map[string]typedIRDirectFamily{}}
            next,c:=directFamilyJoin(m.recordReturns[j][leaf.key],fact)
            m.recordReturns[j][leaf.key]=next;changed=changed||c
        }
    }
    return changed
}

// At a formatter/error-family sink, only a projected formal atom is
// closed through the actual caller's sampled aggregate family. An
// unresolved caller formal is NOT a callee formal with the same
// ordinal. Leave ordinary (nonprojected) callee formal atoms untouched
// for the existing caller-local d.value proof and pointer checks.
func(s *typedIRDirectFamilies) closeProjectedFormalsAtSink(caller *IRFunction,i IRInstr,family typedIRDirectFamily)typedIRDirectFamily{
    projected:=false
    for atom:=range family{if atom.fieldPath!=""{projected=true;break}}
    if !projected{return family}
    var out typedIRDirectFamily
    unknown:=directFamilyAtom(directFamilyUnknown)
    for atom:=range family{
        if atom.fieldPath==""{
            out,_=directFamilyJoin(out,typedIRDirectFamily{atom:true})
            continue
        }
        if atom.kind!=directFamilyFormal||atom.formal<0||atom.formal>=len(i.Inputs)||
            s==nil||s.q==nil{
            out,_=directFamilyJoin(out,unknown);continue
        }
        m:=s.functions[caller]
        if m==nil||m.f!=caller||m.storage==nil{
            out,_=directFamilyJoin(out,unknown);continue
        }
        facts:=m.storage.value(s,i.Inputs[atom.formal],atom.fieldPath)
        if len(facts)==0{out,_=directFamilyJoin(out,unknown);continue}
        for actual:=range facts{
            if actual.kind==directFamilyFormal||actual.fieldPath!=""{
                out,_=directFamilyJoin(out,unknown)
            }else{
                out,_=directFamilyJoin(out,typedIRDirectFamily{actual:true})
            }
        }
    }
    return out
}

// The monotone equation pass starts at Bottom. Before any ordinary
// formatter consumes it, make unresolved finite record leaves
// conservative Unknown. In particular, a local record's weak nil
// seed must not hide an unresolved store into one of its fields.
// This catches mutually recursive record-return/forwarding cycles
// without any depth/source-name policy or optimistic empty result.
func(s *typedIRDirectFamilies) finishRecordResultFamilies()bool{
    if s==nil||s.q==nil{return false}
    p:=s.q.program
    unknown:=directFamilyAtom(directFamilyUnknown)
    changed:=false
    for _,m:=range s.order{
        if m==nil||m.f==nil||m.sig==nil||m.storage==nil{continue}
        d:=m.storage
        for _,bid:=range m.blocks{
            if bid==0||int(bid)>=len(m.f.Blocks){continue}
            for _,i:=range m.f.Blocks[bid].Instrs{
                for _,id:=range i.Results{
                    t:=directStorageValueType(p,m.f,id)
                    if t==nil{continue}
                    if _,record:=t.Underlying().(*types.Struct);!record{continue}
                    for _,leaf:=range directStorageLeaves(t){
                        if leaf.key==""||len(d.records[id][leaf.key])!=0{continue}
                        if d.records[id]==nil{d.records[id]=map[string]typedIRDirectFamily{}}
                        next,c:=directFamilyJoin(d.records[id][leaf.key],unknown)
                        d.records[id][leaf.key]=next;changed=changed||c
                    }
                }
                if i.Op!=IRStore||len(i.Places)!=len(i.Inputs){continue}
                for j,place:=range i.Places{
                    t:=directStoragePlaceType(p,m.f,place)
                    src:=directStorageValueType(p,m.f,i.Inputs[j])
                    if t==nil||src==nil||!types.Identical(t,src){continue}
                    q:=d.project(place)
                    if q.base!=0||q.alias.unknown||len(q.alias.locations)==0{continue}
                    for _,leaf:=range directStorageLeaves(t){
                        if len(d.value(s,i.Inputs[j],leaf.key))!=0{continue}
                        for root:=range q.alias.locations{
                            loc:=typedIRStorageLoc{root:root.root,path:root.path+leaf.key}
                            // Only the newly modeled record field
                            // domain; the historic direct interface
                            // slot equations remain unchanged.
                            if loc.path==""{continue}
                            next,c:=directFamilyJoin(d.cells[loc],unknown)
                            d.cells[loc]=next;changed=changed||c
                        }
                    }
                }
            }
        }
        if len(m.recordReturns)!=m.sig.Results().Len(){continue}
        for j:=range m.recordReturns{
            t:=m.sig.Results().At(j).Type()
            for _,leaf:=range directStorageLeaves(t){
                if leaf.key==""||len(m.recordReturns[j][leaf.key])!=0{continue}
                if m.recordReturns[j]==nil{m.recordReturns[j]=map[string]typedIRDirectFamily{}}
                next,c:=directFamilyJoin(m.recordReturns[j][leaf.key],unknown)
                m.recordReturns[j][leaf.key]=next;changed=changed||c
            }
        }
    }
    return changed
}
