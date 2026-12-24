package compiler

// Dynamic receiver families are actual finite concrete boxed TypeIDs,
// not a union of all method-capable types in the program. During the
// existing monotone fixed point an empty dependency is Bottom. In the
// final pass every unresolved receiver/target/result dependency
// contributes Unknown, including a single missing branch of a
// nonempty result family.
func(s *typedIRDirectFamilies) dynamicInterfaceResult(m *typedIRDirectFunctionFamily,i IRInstr,ordinal int,final bool)typedIRDirectFamily{
    unknown:=directFamilyAtom(directFamilyUnknown)
    if s==nil||s.q==nil||m==nil||m.f==nil||ordinal<0||ordinal>=len(i.Results){return unknown}
    call,err:=typedIRCheckedDynamicFamilyCall(s.q,m.f,i)
    if err!=nil||call==nil{return unknown}
    receiver:=s.value(m,call.receiver)
    if len(receiver)==0{
        if final{return unknown}
        return nil
    }
    var out typedIRDirectFamily
    for atom:=range receiver{
        // True nil interfaces, other native identities, unresolved
        // formals and arbitrary dynamic receivers are not given a
        // successful method return. A concrete pointer atom denotes
        // its boxed type only, not nonnil payload or fault authority.
        if atom.kind!=directFamilyConcrete||atom.typ==0{
            out,_=directFamilyJoin(out,unknown);continue
        }
        f:=call.target(atom.typ)
        callee:=s.functions[f]
        if callee==nil||callee.f!=f||ordinal>=len(callee.returns){
            out,_=directFamilyJoin(out,unknown);continue
        }
        result:=callee.returns[ordinal]
        if len(result)==0{
            if final{out,_=directFamilyJoin(out,unknown)}
            continue
        }
        // Keep each actual dependency separate in the final pass.
        // If an ordinary formal is as yet unresolved, another seeded
        // result atom must not hide it. The hidden receiver is never
        // supplied as a caller parameter to this substitution.
        for a:=range result{
            fact:=s.substituteValues(m,call.args,typedIRDirectFamily{a:true})
            if len(fact)==0&&final{fact=unknown}
            out,_=directFamilyJoin(out,fact)
        }
    }
    return out
}

func(s *typedIRDirectFamilies) finishDynamicInterfaceResults()bool{
    if s==nil||s.q==nil{return false}
    changed:=false
    for _,m:=range s.order{
        if m==nil||m.f==nil{continue}
        for _,bid:=range m.blocks{
            if bid==0||int(bid)>=len(m.f.Blocks){continue}
            for _,i:=range m.f.Blocks[bid].Instrs{
                if i.Op!=IRCallInterface{continue}
                for ordinal,id:=range i.Results{
                    if !directFamilyValueInterface(s.q.program,m.f,id){continue}
                    fact:=s.dynamicInterfaceResult(m,i,ordinal,true)
                    next,c:=directFamilyJoin(m.values[id],fact)
                    m.values[id]=next;changed=changed||c
                }
            }
        }
    }
    return changed
}
