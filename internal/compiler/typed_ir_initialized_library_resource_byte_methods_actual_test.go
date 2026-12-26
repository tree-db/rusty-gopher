package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceByteMethodsActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized library resource byte methods require pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_byte_methods")
    for _,row:=range []struct{path,sha string;size int}{
        {"lib/lib.go.txt","dffb1f725191b30a922d3d6ed5144f5f855b8db0c6be1d960c57686993da944e",1290},
        {"cmd/consumer/main.go.txt","981188fb4228f21c2821a7a2cb3d3d4daa9e360010f7e4bd9429d2636899c054",1194},
        {"consumer.rs","9f3843437ae2da7d101b668790bfe84046988747dd49253faa66e2ba459959be",1435},
        {"go.mod.txt","a4b54ab5a1c0342665e4ee72d01eb0d6a7bbc8772d8a836708966f49ed9d9625",48},
        {"negative-borrow.rs","5f87e0feb19b9fc623710350ec90607252d2080b7a084656238a87d75896eefe",242},
    }{
        data,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(data)!=row.size||typedIRManualDigest(data)!=row.sha{t.Fatal("different actual independent resource source",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        dest:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(dest),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(dest,data,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked local factory/method source",e)}
    for _,bad:=range []struct{methods,copies,pairs []string;detail string}{
        {nil,[]string{"BadInput"},[]string{"Get"},"actual fixed scalar or explicitly copied-byte direct pointer receiver parameters"},
        {nil,nil,[]string{"BadPair"},"explicit receiver byte/error method requires unnamed actual []byte,error result"},
        {[]string{"Close","Close"},nil,[]string{"Get"},"distinct actual resource method names"},
        {[]string{"Get"},nil,[]string{"Get"},"distinct actual resource method names"},
        {nil,[]string{"BadInput"},nil,"no unproved stock or nonlocal resource dependency"},
    }{
        if _,_,err:=typedIRInitializedLibraryResourceNames(p,"Open",bad.methods,bad.copies,bad.pairs);err==nil||!strings.Contains(err.Error(),bad.detail){
            t.Fatal("missing exact adverse method selection",bad,err)
        }
    }
    plan,e:=prepareTypedIRInitializedLibraryResource(p,"Open",[]string{"Key","Close"},[]string{"Put"},[]string{"Get"})
    if e!=nil||plan==nil||plan.resource==nil||plan.resource.errorTupleScope==nil||len(plan.resource.methods)!=4{
        t.Fatal("actual checked resource byte/error scope",e)
    }
    for j,row:=range plan.resource.methods{
        expected:=[][]int{nil,nil,{0,2},{0}}[j]
        if row.Name!=[]string{"Key","Close","Put","Get"}[j]||row.frame.Receiver==0||
            !slices.Equal(row.ByteInputParameters,expected)||row.ByteSnapshot!=(j==0||j==2)||row.ByteErrorTuple!=(j==3){
            t.Fatal("different actual checked method/positions",row.Name)
        }
    }
    if len(plan.resource.errorTupleScope.roots)!=2||plan.resource.errorTupleScope.flow!=nil{
        t.Fatal("actual direct immutable method error roots")
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common initialized resource emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,want:=range []string{"pub fn copy_in_snapshot_Put(","pub fn copy_in_byte_error_Get(","arg_0: Option<&[u8]>","arg_2: Option<&[u8]>",
        "self.receiver.clone()","self.session.ready = false;","error.go_equal(","Some(GoLibraryErrorClass","session: &'session mut GoLibrarySession"}{
        if !strings.Contains(library,want){t.Fatal("missing actual checked receiver API",want)}
    }
    var receipt struct{
        Schema string
        Methods []typedIRInitializedLibraryResourceRoot
        IndependentByteInputCopies,PreservesInputNilEmpty,OwnedByteErrorPairs,PrivateGoPointerCarrier,BorrowsInitializedSession bool
        PublicRawGoPointer,PublicClone,ImplicitCloseOnDrop,UniqueGoAliasClaim,ConcurrentSession,RetryAfterFailure bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-ordinary-initialized-library-resource/v2"||len(receipt.Methods)!=4||
        !receipt.IndependentByteInputCopies||!receipt.PreservesInputNilEmpty||!receipt.OwnedByteErrorPairs||
        !receipt.PrivateGoPointerCarrier||!receipt.BorrowsInitializedSession||
        receipt.PublicRawGoPointer||receipt.PublicClone||receipt.ImplicitCloseOnDrop||receipt.UniqueGoAliasClaim||receipt.ConcurrentSession||receipt.RetryAfterFailure{
        t.Fatal("actual resource byte methods receipt",e)
    }
    for j,row:=range receipt.Methods{if row.Name!=plan.resource.methods[j].Name||row.Symbol!=plan.resource.methods[j].Symbol||
        !slices.Equal(row.ByteInputParameters,plan.resource.methods[j].ByteInputParameters)||row.ByteErrorTuple!=plan.resource.methods[j].ByteErrorTuple{
        t.Fatal("different actual method receipt identity",row.Name)}}
    var errors struct{
        Schema string
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        PreservesSimultaneousValueAndError,RustOwnedByteCopy,PreservesNilEmpty,ActualErrorIdentity,PublicRawGoErrors bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource-byte-error-results.json"],&errors);e!=nil||
        errors.Schema!="go2rust-initialized-library-resource-byte-error-results/v1"||len(errors.SingletonRoots)!=2||
        !errors.PreservesSimultaneousValueAndError||!errors.RustOwnedByteCopy||!errors.PreservesNilEmpty||!errors.ActualErrorIdentity||errors.PublicRawGoErrors{
        t.Fatal("actual resource checked pair receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
