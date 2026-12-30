package compiler

// Private candidate for the narrow, non-panicking ordinary unit
// Repeat profile. This is only a conservative source/length receipt,
// not a general Repeat implementation or any fatal/unit startup grant.
// The existing exact source, sampled physical operands and owner
// closure must separately be authenticated by the enclosing provider.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
)

const typedIRStringUnitRepeatMaximumOutput int64 = 16 << 20

type typedIRStringUnitRepeatNonpanicBound struct{
    count int64
    inputBytes int64
    knownInput bool
    outputBytes int64
    knownOutput bool
}

func typedIRStringUnitRepeatBound(count int64,knownInput bool,inputBytes int64)(typedIRStringUnitRepeatNonpanicBound,bool){
    var none typedIRStringUnitRepeatNonpanicBound
    if count<0||inputBytes<0||!knownInput&&inputBytes!=0{return none,false}
    out:=typedIRStringUnitRepeatNonpanicBound{count:count,inputBytes:inputBytes,knownInput:knownInput}
    // Actual Go checks negative count even for empty input. Zero
    // count returns "" and one returns the already sampled string.
    // The source operation has no size multiplication in these cases.
    if count==0{out.knownOutput=true;return out,true}
    if count==1{out.outputBytes=inputBytes;out.knownOutput=knownInput;return out,true}
    if !knownInput{return none,false}
    // The known empty source returns before any multiplication/allocation
    // even for the maximum signed count. Otherwise require a modest
    // explicit result bound, not a speculative allocator/OOM receipt.
    if inputBytes==0{out.knownOutput=true;return out,true}
    if inputBytes>typedIRStringUnitRepeatMaximumOutput/count{return none,false}
    out.outputBytes=inputBytes*count;out.knownOutput=true
    return out,true
}
func proveTypedIRStringUnitRepeatNonpanicSource(p *IRProgram,site *typedIRCheckedExternalFunctionSite)(typedIRStringUnitRepeatNonpanicBound,error){
    fail:=func(detail string)(typedIRStringUnitRepeatNonpanicBound,error){return typedIRStringUnitRepeatNonpanicBound{},fmt.Errorf("unproved checked strings unit Repeat nonpanic subset: %s",detail)}
    if p==nil||p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        site==nil||site.source==nil||site.source.Info==nil||site.expression==nil||
        !typedIRStringRepeatSignature(site.origin)||site.origin.Pkg().Path()!="strings"||
        len(site.expression.Args)!=2||len(site.instruction.Inputs)!=2||site.instruction.Op!=IRCall{
        return fail("actual canonical sampled source")
    }
    info:=site.source.Info
    // The full enclosing site proof must still rejoin the actual
    // source and physical ordered raw string/int samples. These facts
    // classify only the checked source argument values.
    n:=info.Types[ast.Unparen(site.expression.Args[1])].Value
    if n==nil||n.Kind()!=constant.Int{return fail("unproved dynamic count")}
    count,ok:=constant.Int64Val(n)
    if !ok{return fail("different checked signed target count")}
    text:=info.Types[ast.Unparen(site.expression.Args[0])].Value
    known:=text!=nil
    var input int64
    if known{
        if text.Kind()!=constant.String{return fail("different checked raw string constant")}
        input=int64(len(constant.StringVal(text)))
    }
    bound,ok:=typedIRStringUnitRepeatBound(count,known,input)
    if !ok{return fail("negative, overflow, unknown or outside finite checked result bound")}
    return bound,nil
}
