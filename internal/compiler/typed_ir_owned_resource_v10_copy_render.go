package compiler

import "fmt"

// Narrowly reuse ordinary slice append in the exact checked derived
// generated Copy operation. No package-specific name/recipe or new
// heap capacity grant follows from this source/IR-bound site.
func(e irRustEmitter) renderOwnedDerivedCopyAppend(i IRInstr,x IRType,base string)(string,bool,error){
 fail:=func(reason string)(string,bool,error){return "",true,fmt.Errorf("typed memory: different actual checked derived Copy append: %s",reason)}
 if e.p==nil||e.p.Compiler==nil||e.fn==nil||e.interfaces==nil||e.p.IntBits!=64||e.p.Compiler.heapClasses!=""||
 i.Op!=IRAppend||!i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||x.Kind!=IRTypeSlice||!e.memoryByteType(x.Elem){return fail("actual non-growing byte slice append")}
 in:=e.p.ownedV7
 if in==nil||in.program!=e.p||in.manifest.Schema!=typedIROwnedV10Schema||in.derived==nil||in.derived.generated==nil||in.derived.generated.contract==nil||
 in.derived.dynamic==nil||in.derived.dynamic.planner!=e.interfaces||e.fn.ManualAdapter!=0||e.fn.Decl!=in.derived.generated.contract.Declaration.decl{return fail("same actual generated Copy and final planner")}
 proof:=in.derived.irViews
 if proof==nil||!proof.matchesCopyAppend(e.fn,e.block,e.instructionIndex,i)||proof.CopyBound==nil||
 proof.CopyBound.MaxViewBytes<0||proof.CopyBound.MinDestinationCapacity<proof.CopyBound.MaxViewBytes{return fail("exact physical generated Copy append and source bound")}
 suffixID,ok:=e.memoryValueType(i.Inputs[1]);suffix,ok2:=e.memoryShape(suffixID)
 if !ok||!ok2||suffix.Kind!=IRTypeSlice||suffix.Elem!=x.Elem{return fail("actual copied byte suffix")}
 return fmt.Sprintf("crate::go_native_derived_copy::checked_copy(%s, &(%s), %di64, %di64)",base,e.value(i.Inputs[1]),
 proof.CopyBound.MaxViewBytes,proof.CopyBound.MinDestinationCapacity),true,nil
}
