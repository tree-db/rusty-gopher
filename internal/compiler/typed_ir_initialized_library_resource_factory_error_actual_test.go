package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceFactoryErrorActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized library resource factory error requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_factory_error")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","2e4093d9784b1092f51be4d444c4b1a2954efae357f25568bccbd6eeb6a29c38",48},
        {"lib/lib.go.txt","19f0a17b2b1ad3cc917a5048606bc276ba0d9ff1ef277f6b117b6d0fd3480a14",1052},
        {"cmd/consumer/main.go.txt","1e646596af35bb97a5481b6a498570fc78f6d85d8901014b44f2b235525c2259",793},
        {"consumer.rs","40a0c91333b39d59dc9ebd8a53a34d413eea184499299578e450fc767e94ac2e",1014},
        {"poison.rs","09520a3d6c817d7684f833e6988ef044420f88e7e2ad579bffc51c142bdb9768",859},
        {"negative-borrow.rs","79eff30ff11a5e4fdb158d6992830429bdb2f4366a0f1548b4216d0f5df5de09",261},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual fresh resource factory fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        path:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked local factory source",e)}
    for _,bad:=range []struct{name,detail string}{
        {"Wrong","actual fixed scalar factory with one unnamed local pointer and canonical error result"},
        {"Named","actual fixed scalar factory with unnamed pointer,error result"},
        {"ByteFactory","actual fixed scalar factory with one unnamed pointer result"},
    }{
        if _,_,err:=typedIRInitializedLibraryResourceNamesFor(p,bad.name,true,[]string{"Read"});err==nil||!strings.Contains(err.Error(),bad.detail){
            t.Fatal("different actual source factory pair refusal",bad.name,err)
        }
    }
    plan,e:=prepareTypedIRInitializedLibraryResourceForFactory(p,"Open",true,[]string{"Read","Set","Divide","Close"})
    if e!=nil||plan==nil||plan.resource==nil||!plan.resource.factoryError||!plan.resource.factory.PointerErrorPair||
        plan.resource.factoryErrorScope==nil||plan.resource.errorTupleScope!=nil||len(plan.resource.methods)!=4{
        t.Fatal("actual checked local pointer/error factory scope",e)
    }
    scope:=plan.resource.factoryErrorScope
    if scope.flow!=nil||len(scope.roots)!=2||len(scope.returns[plan.resource.factory.Symbol])!=4{
        t.Fatal("actual direct pointer and immutable error pair proof")
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common resource factory pair emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,want:=range []string{"pub fn open_error_Open(","-> (Option<GoLibraryHandle<'_>>, Option<GoLibraryErrorClass>)",
        "let (receiver, error) = ","error.go_equal(","let nil = receiver.is_nil();","(handle, error)",
        "pub fn call_Divide(","self.session.ready = false;","session: &'session mut GoLibrarySession"}{
        if !strings.Contains(library,want){t.Fatal("missing actual checked pointer/error private API",want)}
    }
    var receipt struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        PreservesPointerAndError,PrivateGoPointerCarrier,BorrowsInitializedSession,PreservesNilPointer bool
        PublicRawGoPointer,PublicClone,ImplicitCloseOnDrop,UniqueGoAliasClaim,ConcurrentSession,RetryAfterFailure bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-ordinary-initialized-library-resource/v3"||receipt.Factory.Name!="Open"||
        !receipt.Factory.PointerErrorPair||len(receipt.Methods)!=4||!receipt.PreservesPointerAndError||
        !receipt.PrivateGoPointerCarrier||!receipt.BorrowsInitializedSession||!receipt.PreservesNilPointer||
        receipt.PublicRawGoPointer||receipt.PublicClone||receipt.ImplicitCloseOnDrop||receipt.UniqueGoAliasClaim||receipt.ConcurrentSession||receipt.RetryAfterFailure{
        t.Fatal("actual checked pointer/error resource receipt",e)
    }
    var actual struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Returns []typedIRInitializedLibraryErrorReturn
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        PreservesSimultaneousPointerAndError,PreservesNilPointer,ActualErrorIdentity,PrivateGoPointerCarrier,BorrowsInitializedSession,PublicRawGoErrors,PublicRawGoPointer bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource-factory-error-result.json"],&actual);e!=nil||
        actual.Schema!="go2rust-initialized-library-resource-factory-error-result/v1"||actual.Factory.Symbol!=plan.resource.factory.Symbol||
        len(actual.Returns)!=4||len(actual.SingletonRoots)!=2||!actual.PreservesSimultaneousPointerAndError||!actual.PreservesNilPointer||
        !actual.ActualErrorIdentity||!actual.PrivateGoPointerCarrier||!actual.BorrowsInitializedSession||actual.PublicRawGoErrors||actual.PublicRawGoPointer{
        t.Fatal("actual original pointer/error factory direct receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
