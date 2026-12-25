package compiler

// Render only the explicitly proved mediated result ABI. The generated
// wrapper consumes fresh backing and converts an error descriptor into
// the ordinary Go carriers. Exact existing native text-error authority
// comes from a separately checked actual q bridge, never a synthetic
// provider operation or an inferred handwritten Rust contract.
import (
    "fmt"
    "strings"
)

func renderTypedIRManualFreshResultBridge(e irRustEmitter,b *typedIRManualBinding,body *strings.Builder,
    formals,sourceFormals,args []string,readonly bool)(*typedIRManualFreshResultReceipt,*typedIRManualFreshResultErrorBridgeReceipt,error){
    fail:=func(reason string)(*typedIRManualFreshResultReceipt,*typedIRManualFreshResultErrorBridgeReceipt,error){
        return nil,nil,fmt.Errorf("different actual mediated result ABI: %s",reason)
    }
    if e.p==nil||e.fn==nil||e.interfaces==nil||e.interfaces.program!=e.p||b==nil||b.function!=e.fn||
        b.decl==nil||b.decl.program!=e.p||b.decl.receiver!=nil||b.receiver!=0||b.receiverValue!=0||
        b.decl.freshResult==nil||!typedIRManualFreshBytesErrorModes(b.decl.spec.Results)||
        len(b.results)!=2||len(formals)!=len(sourceFormals)||len(formals)!=len(args)||body==nil{
        return fail("missing checked receiverless source/binding")
    }
    bytesType,err:=e.rustType(b.results[0]);if err!=nil{return nil,nil,err}
    errorType,err:=e.rustType(b.results[1]);if err!=nil{return nil,nil,err}
    if bytesType!="crate::go_memory::Slice<u8>"||errorType!="crate::go_interface::InterfaceValue"{return fail("different actual Go result carriers")}
    source,err:=b.decl.freshResult.receipt();if err!=nil{return nil,nil,err}
    bridge,err:=prepareTypedIRManualFreshResultErrorBridge(e.interfaces,b.decl.freshResult);if err!=nil{return nil,nil,err}
    bridged,err:=bridge.receipt();if err!=nil{return nil,nil,err}
    if (bridge.errorMethod!=0)!=source.FreshTextError{return fail("different source error result authority")}
    body.WriteString("pub(crate) type Result0 = crate::go_manual_results::FreshBytes;\n"+
        "pub(crate) enum UninhabitedRoot {}\n"+
        "pub(crate) type Result1 = crate::go_manual_results::CheckedError<UninhabitedRoot>;\n"+
        "pub(crate) type ResultFault = crate::go_manual_results::ManualResultFault;\n")
    quantifier:="";if readonly{quantifier="for<'a> "}
    fmt.Fprintf(body,"const IMPLEMENTATION: %sfn(%s) -> Result<(Result0, Result1), ResultFault> = source::invoke;\n",
        quantifier,strings.Join(sourceFormals,", "))
    fmt.Fprintf(body,"pub(crate) fn call(%s) -> %s {\n",strings.Join(formals,", "),irResultType([]string{bytesType,errorType}))
    fmt.Fprintf(body,"    let (bytes, error) = IMPLEMENTATION(%s).unwrap_or_else(|fault| panic!(\"manual mediated result outside checked contract: {:?}\", fault));\n",strings.Join(args,", "))
    if bridge.errorMethod!=0{
        fmt.Fprintf(body,"    let error = error.into_interface(%s, |root| match root {}).unwrap_or_else(|fault| panic!(\"manual mediated result outside checked contract: {:?}\", fault));\n",irStdMethod(bridge.errorMethod))
    }else{
        body.WriteString("    let error = match error {\n"+
            "        crate::go_manual_results::CheckedError::Nil => crate::go_interface::InterfaceValue::nil(),\n"+
            "        crate::go_manual_results::CheckedError::FreshText(_) => panic!(\"manual mediated result outside checked nil-only error contract\"),\n"+
            "        crate::go_manual_results::CheckedError::SourceRoot(root) => match root {},\n"+
            "    };\n")
    }
    body.WriteString("    (bytes.into_slice(), error)\n}\n")
    return &source,&bridged,nil
}
