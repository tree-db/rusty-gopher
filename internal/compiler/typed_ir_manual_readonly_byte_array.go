package compiler

// A narrow reusable manual-call ABI shape: sampled ordinary []byte
// in, independent owned [N]byte out. This is not a provider lookup,
// selected source/instance authority, call-site ownership, startup,
// or a grant to any source function with a matching signature. The
// selected dependency capsule and immutable actual direct-call site
// receipt must independently authenticate every use.
import (
    "fmt"
    "go/types"
)

type typedIRManualReadonlyByteArrayABI struct {
    program *IRProgram
    function *IRFunction
    declaration *types.Func
    instance IRInstanceID
    callable IRTypeID
    input, result IRValueID
    extent int64
}

func checkTypedIRManualReadonlyByteArrayABI(p *IRProgram,f *IRFunction,i IRInstr,decl *types.Func,n int64)(*typedIRManualReadonlyByteArrayABI,error){
    fail:=func()(*typedIRManualReadonlyByteArrayABI,error){
        return nil,irUnsupported(i.Span,"manual readonly byte input/owned byte array result ABI differs from actual checked declaration")
    }
    if p==nil||f==nil||decl==nil||decl.Pkg()==nil||decl.Origin()!=decl||
        decl.Pkg().Scope().Lookup(decl.Name())!=decl||n<=0||
        i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Instance==0||
        i.Closure!=0||i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||
        i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=decl||
        i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil||
        len(i.Inputs)!=1||(len(i.Results)!=0&&len(i.Results)!=1){
        return fail()
    }
    // These are the exact Go ordinary value types, not underlying
    // shape equality for unrelated named slice or array types.
    byts:=types.NewSlice(types.Typ[types.Uint8])
    arr:=types.NewArray(types.Typ[types.Uint8],n)
    sig,_:=decl.Type().(*types.Signature)
    if sig==nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        !irStdSignature(sig,false,[]types.Type{byts},[]types.Type{arr}){
        return fail()
    }
    canonical,callable:=typedIRStockFunctionSignatures(decl,p.Types[i.Type].Go)
    if canonical==nil||callable==nil||!types.Identical(canonical,callable){return fail()}
    actual,err:=irInterfaceValueType(p,f,i.Inputs[0])
    if err!=nil||!types.Identical(actual,byts){return fail()}
    a:=&typedIRManualReadonlyByteArrayABI{program:p,function:f,declaration:decl,instance:i.Instance,
        callable:i.Type,input:i.Inputs[0],extent:n}
    if len(i.Results)==1{
        v:=i.Results[0]
        actual,err=irInterfaceValueType(p,f,v)
        if err!=nil||v==a.input||!types.Identical(actual,arr){return fail()}
        a.result=v
    }
    // An actual discarded result remains an operation. This shape
    // permits no optimization that skips the call.
    return a,nil
}

func(a *typedIRManualReadonlyByteArrayABI) same(b *typedIRManualReadonlyByteArrayABI)bool{
    return a!=nil&&b!=nil&&*a==*b
}

// The future selected capsule emitter calls this only AFTER the
// distinct exact direct-call/source/owner receipt is reauthenticated.
// No Rust expression or library function selection follows from
// this shape check, even if an untrusted declaration matches it.
func(a *typedIRManualReadonlyByteArrayABI) checkRustCarriers(e irRustEmitter,i IRInstr)error{
    if a==nil||a.program!=e.p||a.function!=e.fn{return irUnsupported(i.Span,"different manual byte array ABI owner")}
    fresh,err:=checkTypedIRManualReadonlyByteArrayABI(e.p,e.fn,i,a.declaration,a.extent)
    if err!=nil{return err}
    if !a.same(fresh){return irUnsupported(i.Span,"different checked manual byte array ABI")}
    input,err:=e.valueType(a.input);if err!=nil{return err}
    rust,err:=e.rustType(input);if err!=nil{return err}
    if rust!="crate::go_memory::Slice<u8>"{return irUnsupported(i.Span,"different sampled readonly byte slice carrier")}
    if a.result!=0{
        result,err:=e.valueType(a.result);if err!=nil{return err}
        rust,err=e.rustType(result);if err!=nil{return err}
        if rust!=fmt.Sprintf("crate::go_memory::Array<u8, %d>",a.extent){
            return irUnsupported(i.Span,"different independent owned byte array carrier")
        }
    }
    return nil
}
