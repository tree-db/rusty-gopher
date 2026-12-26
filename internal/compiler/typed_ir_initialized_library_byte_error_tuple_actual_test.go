package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryByteErrorTupleActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library byte/error result requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_byte_error_tuple")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","616fdfd1ef45fdb587e76e617907296fb100661c5a84361d71ceda30f9e444aa",46},
        {"dep/errors.go.txt","84061bd35246217650b014a3ebf21d4791f2664ac41262863fac3e119868e0f3",143},
        {"lib/lib.go.txt","a83098fc121825bba791ec6590b653e7740140ef1d884fa3939d803a6f8828ea",926},
        {"cmd/consumer/main.go.txt","df6b328277fcbd13b124ddf30f2eb5fac19ae51e9b10eb53ac779b493d05c71c",1314},
        {"consumer.rs","68a58f619d84eaed665dd2a53f0ccd9bb3ae761a546e45928af13e427c9015fa",1436},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent byte/error result fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked initialized library source",e)}
    for _,bad:=range []string{"BadNamed","BadShape"}{
        if _,_,e=typedIRInitializedLibraryNames(p,nil,nil,nil,[]string{bad});e==nil{t.Fatal("unsupported selected byte/error result accepted",bad)}
    }
    for _,bad:=range []struct{name,detail string}{
        {"BadWrite","immutable returned singleton"},
        {"BadAddress","immutable returned singleton"},
        {"BadNew","only exact initialized text-error roots and actual canonical errors.Is"},
    }{
        selected,err:=loadTypedIR(root,"./lib","omit")
        if err!=nil||selected==nil{t.Fatal("actual independent adverse source loading",bad.name,err)}
        if _,err=prepareTypedIRInitializedLibrary(selected,nil,nil,nil,[]string{"Get",bad.name});err==nil||!strings.Contains(err.Error(),bad.detail){
            t.Fatal("missing exact result proof refusal",bad.name,err)
        }
    }
    compositional,err:=loadTypedIR(root,"./lib","omit")
    if err!=nil||compositional==nil{t.Fatal("actual now-proved local error source",err)}
    local,err:=prepareTypedIRInitializedLibrary(compositional,nil,nil,nil,[]string{"Get","BadLocal"})
    if err!=nil||local==nil||local.errorTupleScope==nil||local.errorTupleScope.flow==nil{
        t.Fatal("actual composed direct singleton local error result",err)
    }
    plan,e:=prepareTypedIRInitializedLibrary(p,nil,nil,nil,[]string{"Get","Status"})
    if e!=nil||plan==nil||len(plan.roots)!=2||plan.errorTupleScope==nil||len(plan.errorTupleScope.roots)!=2||
        !plan.roots[0].ByteErrorTuple||!plan.roots[0].ByteInputCopy||len(plan.roots[0].byteInputParameters)!=1||
        plan.roots[0].byteInputParameters[0]!=0||!plan.roots[1].ByteErrorTuple||plan.roots[1].ByteInputCopy||
        len(plan.errorTupleScope.returns[plan.roots[0].Symbol])!=6||len(plan.errorTupleScope.returns[plan.roots[1].Symbol])!=2{
        t.Fatal("actual checked byte/error root and return scope",e)
    }
    if plan.errorTupleScope.roots[0].Variable!="Missing"||plan.errorTupleScope.roots[1].Variable!="Other"||
        plan.errorTupleScope.roots[0].Symbol==plan.errorTupleScope.roots[1].Symbol{
        t.Fatal("distinct actual source initialized same-text singleton identities")
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common library byte/error result emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,want:=range []string{"pub struct GoLibraryErrorClass","pub fn copy_in_byte_error_Get(","pub fn byte_error_Status(",
        "-> (Option<Vec<u8>>, Option<GoLibraryErrorClass>)","error.go_equal(","unclassified Go library error result",
        "if value.is_nil() { None } else { Some(value.to_vec()) }"}{
        if !strings.Contains(library,want){t.Fatal("missing actual public owned byte/error result contract",want)}
    }
    if strings.Contains(library,"pub mod ")||strings.Contains(library,"pub fn call_Get("){t.Fatal("exposed raw generated module or result")}
    var receipt struct{
        Schema string
        Exports []struct{Name string;InputParameters []int;Returns []typedIRInitializedLibraryErrorReturn}
        SingletonRoots []struct{Package,Variable string;Symbol IRSymbolID}
        PreservesSimultaneousValueAndError,RustOwnedByteCopy,PreservesNilEmpty,ActualErrorIdentity,PublicRawGoErrors bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-error-results.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-initialized-library-byte-error-results/v1"||len(receipt.Exports)!=2||len(receipt.SingletonRoots)!=2||
        receipt.Exports[0].Name!="Get"||len(receipt.Exports[0].InputParameters)!=1||receipt.Exports[0].InputParameters[0]!=0||
        len(receipt.Exports[0].Returns)!=6||receipt.Exports[1].Name!="Status"||len(receipt.Exports[1].InputParameters)!=0||
        len(receipt.Exports[1].Returns)!=2||!receipt.PreservesSimultaneousValueAndError||!receipt.RustOwnedByteCopy||
        !receipt.PreservesNilEmpty||!receipt.ActualErrorIdentity||receipt.PublicRawGoErrors{
        t.Fatal("actual owned byte/error result scope receipt",e)
    }
    if _,ok:=p.Compiler.files["go2rust-initialized-library-byte-input-copies.json"];ok{t.Fatal("unexpected ordinary standalone input receipt for byte/error result scope")}
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
