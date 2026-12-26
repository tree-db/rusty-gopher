package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceFactoryRawStringActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized library raw Go string factory requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_factory_raw_string")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","ae8b6a19c4feb22b87d285fdb12facc85553a1196850c073328677a12bec76ca",53},
        {"lib/lib.go.txt","e5c0f2ef87d9f463749d68ee58088dc140c96d1a8ed8bf816af6a3ab338a51ff",1299},
        {"cmd/consumer/main.go.txt","9d76dc112bb880f831364ed8880ba2059120b10d74db142039552987e24e8a8d",1407},
        {"consumer.rs","4100bd0fc91c2a96f4a702da0021a661f63950b8b79d7cc01544e027e9b1c008",1683},
        {"poison.rs","604dd1b157b47fc27b5f3264497af33cb34249f752399c99c19756f3dc5384f9",952},
        {"negative-borrow.rs","1b666f1d031dee54e514b9b4d08388f5e09b1c6be0801e01d7f84133418e725a",300},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual fresh raw Go string factory fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        path:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked local raw Go string factory source",e)}
    for _,bad:=range []struct{name,detail string}{
        {"NamedKey","actual fixed scalar or explicitly copied raw Go string resource factory parameters"},
        {"ByteKey","actual fixed scalar or explicitly copied raw Go string resource factory parameters"},
        {"NoStrings","explicit resource raw-string factory requires at least one actual string parameter"},
        {"BadResult","actual fixed scalar factory with one unnamed local pointer and canonical error result"},
    }{
        if _,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,bad.name,true,false,true,[]string{"RawKey"});err==nil||!strings.Contains(err.Error(),bad.detail){
            t.Fatal("different actual raw Go string factory source refusal",bad.name,err)
        }
    }
    if _,_,err:=typedIRInitializedLibraryResourceNamesFor(p,"Open",true,[]string{"RawKey"});err==nil||!strings.Contains(err.Error(),"actual fixed scalar factory"){
        t.Fatal("implicit scalar factory selection must not admit raw string parameters",err)
    }
    if _,_,err:=typedIRInitializedLibraryResourceNamesMode(p,"Open",true,true,[]string{"RawKey"});err==nil||!strings.Contains(err.Error(),"actual fixed scalar or explicitly copied-byte resource factory parameters"){
        t.Fatal("byte-slice factory selection must not admit raw Go string parameters",err)
    }
    plan,e:=prepareTypedIRInitializedLibraryResourceForInputMode(p,"Open",true,false,true,
        []string{"RawKey","RawTag","KeyLength","TagLength","First","Close"})
    if e!=nil||plan==nil||plan.resource==nil||!plan.resource.factoryString||plan.resource.factoryCopy||!plan.resource.factoryError||
        !plan.resource.factory.PointerErrorPair||!slices.Equal(plan.resource.factory.StringInputParameters,[]int{0,2})||
        len(plan.resource.factory.ByteInputParameters)!=0||plan.resource.factoryErrorScope==nil||
        plan.resource.errorTupleScope!=nil||len(plan.resource.methods)!=6{
        t.Fatal("actual checked raw Go string input pointer/error factory scope",e)
    }
    scope:=plan.resource.factoryErrorScope
    if scope.flow!=nil||len(scope.roots)!=2||len(scope.returns[plan.resource.factory.Symbol])!=3{
        t.Fatal("actual direct pointer and immutable error factory result proof")
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common raw Go string resource emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,want:=range []string{"pub fn open_raw_string_error_Open(","arg_0: &[u8]","arg_2: &[u8]",
        "let arg_0 = arg_0.to_vec();","let arg_2 = arg_2.to_vec();","let (receiver, error) = ","error.go_equal(",
        "-> (Option<GoLibraryHandle<'_>>, Option<GoLibraryErrorClass>)","pub fn snapshot_RawKey(","pub fn snapshot_RawTag("}{
        if !strings.Contains(library,want){t.Fatal("missing actual checked raw Go string factory API",want)}
    }
    start:=strings.Index(library,"pub fn open_raw_string_error_Open(")
    if start<0{t.Fatal("actual raw Go string factory method source")}
    end:=strings.Index(library[start:],"\n    }")
    if end<0{t.Fatal("actual raw Go string factory method source")}
    body:=library[start:start+end]
    poison,copyKey,copyTag,call,ready:=strings.Index(body,"self.ready = false;"),strings.Index(body,"let arg_0 = arg_0.to_vec();"),
        strings.Index(body,"let arg_2 = arg_2.to_vec();"),strings.Index(body,"let (receiver, error) = "),strings.Index(body,"self.ready = true;")
    if !(poison>=0&&poison<copyKey&&copyKey<copyTag&&copyTag<call&&call<ready){
        t.Fatal("actual ordered raw Go string copies and original call under poison")
    }
    if strings.Contains(body,"Option<&[u8]>")||strings.Contains(body,"from_utf8")||strings.Contains(body,"Slice::<u8>"){
        t.Fatal("raw Go string factory must not claim UTF8 or nil byte-slice inputs")
    }
    var receipt struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        PreservesPointerAndError,PrivateGoPointerCarrier,BorrowsInitializedSession,PreservesNilPointer,
            IndependentFactoryRawStringInputCopies,FactoryRawStringBytes,IndependentFactoryByteInputCopies,PreservesFactoryInputNilEmpty bool
        PublicRawGoPointer,PublicClone,ImplicitCloseOnDrop,UniqueGoAliasClaim,ConcurrentSession,RetryAfterFailure bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-ordinary-initialized-library-resource/v5"||!receipt.Factory.PointerErrorPair||
        !slices.Equal(receipt.Factory.StringInputParameters,[]int{0,2})||len(receipt.Factory.ByteInputParameters)!=0||len(receipt.Methods)!=6||
        !receipt.IndependentFactoryRawStringInputCopies||!receipt.FactoryRawStringBytes||receipt.IndependentFactoryByteInputCopies||
        receipt.PreservesFactoryInputNilEmpty||!receipt.PreservesPointerAndError||!receipt.PrivateGoPointerCarrier||
        !receipt.BorrowsInitializedSession||!receipt.PreservesNilPointer||
        receipt.PublicRawGoPointer||receipt.PublicClone||receipt.ImplicitCloseOnDrop||receipt.UniqueGoAliasClaim||receipt.ConcurrentSession||receipt.RetryAfterFailure{
        t.Fatal("actual checked raw Go string copy factory resource receipt",e)
    }
    var actual struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Returns []typedIRInitializedLibraryErrorReturn
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        PreservesSimultaneousPointerAndError,PreservesNilPointer,ActualErrorIdentity,PrivateGoPointerCarrier,BorrowsInitializedSession,
            PublicRawGoErrors,PublicRawGoPointer,IndependentFactoryRawStringInputCopies,FactoryRawStringBytes,
            IndependentFactoryByteInputCopies,PreservesFactoryInputNilEmpty bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource-factory-error-result.json"],&actual);e!=nil||
        actual.Schema!="go2rust-initialized-library-resource-factory-error-result/v3"||actual.Factory.Symbol!=plan.resource.factory.Symbol||
        !slices.Equal(actual.Factory.StringInputParameters,[]int{0,2})||len(actual.Factory.ByteInputParameters)!=0||
        len(actual.Returns)!=3||len(actual.SingletonRoots)!=2||!actual.PreservesSimultaneousPointerAndError||!actual.PreservesNilPointer||
        !actual.ActualErrorIdentity||!actual.PrivateGoPointerCarrier||!actual.BorrowsInitializedSession||
        !actual.IndependentFactoryRawStringInputCopies||!actual.FactoryRawStringBytes||actual.IndependentFactoryByteInputCopies||
        actual.PreservesFactoryInputNilEmpty||actual.PublicRawGoErrors||actual.PublicRawGoPointer{
        t.Fatal("actual original raw Go string copied pointer/error factory result receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
