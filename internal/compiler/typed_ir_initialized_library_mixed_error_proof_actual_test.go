package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryMixedErrorProofActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized library mixed selected error proof requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_mixed_error_proof")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","374b89f951cb69995e518ec52b55b25f68b4f51600e6b26ddb78504220e7f179",44},
        {"lib/lib.go.txt","eed214090b39919d6a0bb94cfc1ea29f24709e28351995f2bc1fa9673f0cc423",724},
        {"cmd/consumer/main.go.txt","04c469589c25bc7a06c8640ac7e6b607facdb3ed47fc6deebfc58dadc02560a2",854},
        {"consumer.rs","abc6e261272e2ed61b2c0fef14339403d104ec7aa12b8bf0f3930809bbf61eaa",1044},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent mixed proof fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        path:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil{t.Fatal("actual ordinary checked mixed proof source",e)}
    plan,e:=prepareTypedIRInitializedLibrary(p,nil,nil,nil,[]string{"Direct","Via"})
    if e!=nil||plan==nil||len(plan.roots)!=2||plan.errorTupleScope==nil||plan.errorTupleScope.flow==nil{
        t.Fatal("actual mixed selected error result scope",e)
    }
    direct,flow:=plan.roots[0],plan.roots[1]
    scope:=plan.errorTupleScope
    if direct.Name!="Direct"||flow.Name!="Via"||len(scope.returns)!=1||len(scope.returns[direct.Symbol])!=2||
        scope.returns[flow.Symbol]!=nil||len(scope.flow.selected)!=1||len(scope.flow.selected[flow.Symbol])!=2||
        scope.flow.selected[direct.Symbol]!=nil||len(scope.roots)!=2||len(scope.flow.frames)!=2||len(scope.flow.calls)!=1{
        t.Fatal("different actual per-export direct/flow proof")
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual mixed ordinary initialized library emission",e)}
    var receipt struct{
        Schema string
        Exports []struct{
            Name,Proof string
            DirectReturns []typedIRInitializedLibraryErrorReturn
            FlowReturns []typedIRInitializedLibraryErrorFlowReturn
        }
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        Frames []typedIRInitializedLibraryErrorFlowFrame
        Calls []typedIRInitializedLibraryErrorFlowCall
        PreservesSimultaneousValueAndError,RustOwnedByteCopy,PreservesNilEmpty,ActualErrorIdentity,PostInitializationSessionOnly,PublicRawGoErrors bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-error-results.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-initialized-library-byte-error-results/v3"||len(receipt.Exports)!=2||
        receipt.Exports[0].Name!="Direct"||receipt.Exports[0].Proof!="direct"||len(receipt.Exports[0].DirectReturns)!=2||len(receipt.Exports[0].FlowReturns)!=0||
        receipt.Exports[1].Name!="Via"||receipt.Exports[1].Proof!="compositional"||len(receipt.Exports[1].FlowReturns)!=2||len(receipt.Exports[1].DirectReturns)!=0||
        len(receipt.SingletonRoots)!=2||len(receipt.Frames)!=2||len(receipt.Calls)!=1||
        !receipt.PreservesSimultaneousValueAndError||!receipt.RustOwnedByteCopy||!receipt.PreservesNilEmpty||
        !receipt.ActualErrorIdentity||!receipt.PostInitializationSessionOnly||receipt.PublicRawGoErrors{
        t.Fatal("actual mixed checked error result receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
