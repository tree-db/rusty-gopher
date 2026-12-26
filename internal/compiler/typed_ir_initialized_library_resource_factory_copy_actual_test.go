package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceFactoryCopyActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized library resource copied factory requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_factory_copy")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","fc9fab236b555ef190e4ee659c121497731b51289c33503dc274ad3ffc33cef5",49},
        {"lib/lib.go.txt","18cbdc8296e1a1357a7116f29305e397d5ab6d684e10dd04d83e2a753db9e5d5",1079},
        {"cmd/consumer/main.go.txt","0c29e65010cf126e711c7b66f2e2e0abf13a9fc95728a424431a4ba2fe428f62",1327},
        {"consumer.rs","bc14ceb0539a8b259fff05326e6b86eab07c7732bcfc6dabf13e1d7eaf94f422",1791},
        {"negative-borrow.rs","e50824533cf3581d67411e6bf843b314968fc33a217b9f162bfb2d62bdc3e824",306},
        {"poison.rs","c9447b1cbfd4c133f8eb1b493e8c4cf259c7832c02f8044ff4a34ae257eb6308",732},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual fresh copied factory fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        path:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked local copied factory source",e)}
    for _,bad:=range []struct{name,detail string}{
        {"NamedKey","actual fixed scalar or explicitly copied-byte resource factory parameters"},
        {"OtherSlice","actual fixed scalar or explicitly copied-byte resource factory parameters"},
        {"NoCopies","explicit resource factory byte input copy requires at least one actual []byte parameter"},
        {"BadResult","actual fixed scalar factory with one unnamed local pointer and canonical error result"},
    }{
        if _,_,err:=typedIRInitializedLibraryResourceNamesMode(p,bad.name,true,true,[]string{"Key"});err==nil||!strings.Contains(err.Error(),bad.detail){
            t.Fatal("different actual copied factory source refusal",bad.name,err)
        }
    }
    if _,_,err:=typedIRInitializedLibraryResourceNamesFor(p,"Open",true,[]string{"Key"});err==nil||!strings.Contains(err.Error(),"actual fixed scalar factory"){
        t.Fatal("implicit copied factory selection must not admit byte inputs",err)
    }
    plan,e:=prepareTypedIRInitializedLibraryResourceForMode(p,"Open",true,true,[]string{"Key","Value","Close"})
    if e!=nil||plan==nil||plan.resource==nil||!plan.resource.factoryCopy||!plan.resource.factoryError||!plan.resource.factory.PointerErrorPair||
        !slices.Equal(plan.resource.factory.ByteInputParameters,[]int{0,2})||plan.resource.factoryErrorScope==nil||
        plan.resource.errorTupleScope!=nil||len(plan.resource.methods)!=3{
        t.Fatal("actual checked copied byte input pointer/error factory scope",e)
    }
    scope:=plan.resource.factoryErrorScope
    if scope.flow!=nil||len(scope.roots)!=2||len(scope.returns[plan.resource.factory.Symbol])!=3{
        t.Fatal("actual direct pointer and immutable error factory result proof")
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common copied input resource emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,want:=range []string{"pub fn open_copy_in_error_Open(","arg_0: Option<&[u8]>","arg_2: Option<&[u8]>",
        "let arg_0 = match arg_0","let arg_2 = match arg_2","let (receiver, error) = ","error.go_equal(",
        "-> (Option<GoLibraryHandle<'_>>, Option<GoLibraryErrorClass>)","pub fn snapshot_Key(","pub fn snapshot_Value("}{
        if !strings.Contains(library,want){t.Fatal("missing actual checked copied factory API",want)}
    }
    start:=strings.Index(library,"pub fn open_copy_in_error_Open(")
    if start<0{t.Fatal("actual copied factory method source")}
    end:=strings.Index(library[start:],"\n    }")
    if end<0{t.Fatal("actual copied factory method source")}
    body:=library[start:start+end]
    poison,copyKey,copyValue,call,ready:=strings.Index(body,"self.ready = false;"),strings.Index(body,"let arg_0 = match arg_0"),
        strings.Index(body,"let arg_2 = match arg_2"),strings.Index(body,"let (receiver, error) = "),strings.Index(body,"self.ready = true;")
    if !(poison>=0&&poison<copyKey&&copyKey<copyValue&&copyValue<call&&call<ready){t.Fatal("actual ordered byte copies and original call under poison")}
    var receipt struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        PreservesPointerAndError,PrivateGoPointerCarrier,BorrowsInitializedSession,PreservesNilPointer,
            IndependentFactoryByteInputCopies,PreservesFactoryInputNilEmpty bool
        PublicRawGoPointer,PublicClone,ImplicitCloseOnDrop,UniqueGoAliasClaim,ConcurrentSession,RetryAfterFailure bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-ordinary-initialized-library-resource/v4"||!receipt.Factory.PointerErrorPair||
        !slices.Equal(receipt.Factory.ByteInputParameters,[]int{0,2})||len(receipt.Methods)!=3||
        !receipt.IndependentFactoryByteInputCopies||!receipt.PreservesFactoryInputNilEmpty||
        !receipt.PreservesPointerAndError||!receipt.PrivateGoPointerCarrier||!receipt.BorrowsInitializedSession||!receipt.PreservesNilPointer||
        receipt.PublicRawGoPointer||receipt.PublicClone||receipt.ImplicitCloseOnDrop||receipt.UniqueGoAliasClaim||receipt.ConcurrentSession||receipt.RetryAfterFailure{
        t.Fatal("actual checked independent copied factory resource receipt",e)
    }
    var actual struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Returns []typedIRInitializedLibraryErrorReturn
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        PreservesSimultaneousPointerAndError,PreservesNilPointer,ActualErrorIdentity,PrivateGoPointerCarrier,BorrowsInitializedSession,
            PublicRawGoErrors,PublicRawGoPointer,IndependentFactoryByteInputCopies,PreservesFactoryInputNilEmpty bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource-factory-error-result.json"],&actual);e!=nil||
        actual.Schema!="go2rust-initialized-library-resource-factory-error-result/v2"||actual.Factory.Symbol!=plan.resource.factory.Symbol||
        !slices.Equal(actual.Factory.ByteInputParameters,[]int{0,2})||len(actual.Returns)!=3||len(actual.SingletonRoots)!=2||
        !actual.PreservesSimultaneousPointerAndError||!actual.PreservesNilPointer||!actual.ActualErrorIdentity||
        !actual.PrivateGoPointerCarrier||!actual.BorrowsInitializedSession||!actual.IndependentFactoryByteInputCopies||
        !actual.PreservesFactoryInputNilEmpty||actual.PublicRawGoErrors||actual.PublicRawGoPointer{
        t.Fatal("actual original copied pointer/error factory result receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
