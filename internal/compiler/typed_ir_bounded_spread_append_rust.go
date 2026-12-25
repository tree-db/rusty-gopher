package compiler

// This selected append renderer is a narrow checked non-growth path,
// never an alternative Go heap growth model. The same actual source
// induction and SSA/CFG proof is revalidated before emission; only the
// exact physical original append instruction can use the existing
// slice-copy semantics with a fail-closed impossible-growth callback.
import (
    "fmt"
    "reflect"
)

func(e irRustEmitter) renderCheckedBoundedSpreadAppend(i IRInstr,x IRType,base string)(string,bool,error){
    fail:=func(reason string)(string,bool,error){return "",true,fmt.Errorf("typed memory: different actual bounded spread append proof: %s",reason)}
    if e.p==nil||e.p.Compiler==nil||e.fn==nil||e.interfaces==nil||
        e.p.Compiler.heapClasses!=""||e.p.IntBits!=64||!e.boundedAppendSite||
        i.Op!=IRAppend||!i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||
        x.Kind!=IRTypeSlice||!e.memoryByteType(x.Elem){
        return fail("invalid explicit non-growing byte-slice append")
    }
    proof:=e.p.boundedSpreadAppend
    if proof==nil||proof.program!=e.p||proof.planner!=e.interfaces{return fail("different actual same-program/planner source authority")}
    site,ok:=proof.site(e.fn,e.boundedAppendBlock,e.boundedAppendIndex)
    if !ok||site==nil||site.actual==nil||site.function!=e.fn||
        !reflect.DeepEqual(typedIRBoundedAppendCopyInstruction(i),site.instruction)||
        site.destination!=i.Inputs[0]||site.suffix!=i.Inputs[1]||site.result!=i.Results[0]{
        return fail("different bound actual physical append instruction")
    }
    suffixID,valid:=e.memoryValueType(site.suffix)
    suffix,valid2:=e.memoryShape(suffixID)
    if !valid||!valid2||suffix.Kind!=IRTypeSlice||suffix.Elem!=x.Elem{
        return fail("different original copied byte suffix")
    }
    // The source theorem proves the growth branch is never taken by
    // an accepted normal reaching execution. A violated theorem must
    // fail qualification, not guess a capacity or allocate silently.
    growth:="|_old, _new_len| panic!(\"checked bounded spread append violated no-growth proof\")"
    return base+".append_slice(&("+e.value(site.suffix)+"), "+growth+")",true,nil
}
