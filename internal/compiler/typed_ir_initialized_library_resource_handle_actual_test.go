package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceHandleActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized library resource handle requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_handle")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","8023fd67981bad456a2b3c48cddcacf15ab131e135b3356c0965a3d9d0b680af",43},
        {"lib/lib.go.txt","9d29121b0cf8c30cd74210dea3692cb1163dbc2d05919bdd9ecbae3667123470",905},
        {"cmd/consumer/main.go.txt","292261b76a93998198a6ab5da9e6c349e1f69b2c80b80a46f0468aa0654e0076",1185},
        {"consumer.rs","62aa0a44d1c68553739327cfd6404e0dab05eae26087090ebdb0d2f9d7e723df",1333},
        {"negative-borrow.rs","06f4e1d06c4c148615c5195249124627fb0c31e7d2135629b30d08efbc214c3b",231},
        {"negative-send.rs","ec550a4aebaabbb9479f165eb97c7f3ece7671c8053c9e7d8ecfa66319219f5c",237},
        {"negative-raw.rs","9873a3af24caf78673ad0f8dab561c4273af12d4542f7f9124f205fedeb9b69a",172},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent resource fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked local factory/method source",e)}
    for _,bad:=range []struct{factory string;methods []string;detail string}{
        {"Missing",[]string{"Read"},"actual checked exported package factory"},
        {"NotPointer",[]string{"Read"},"actual local concrete pointer factory result"},
        {"BadPointer",[]string{"Read"},"actual exported local nongeneric nominal receiver"},
        {"Open",[]string{"ValueReceiver"},"actual fixed scalar direct pointer receiver method"},
        {"OpenPromoted",[]string{"Promoted"},"actual direct checked pointer receiver method"},
        {"Open",[]string{"Raw"},"actual scalar or single owned-byte method result"},
        {"Open",[]string{"Read","Read"},"distinct actual resource method names"},
    }{
        if _,_,err:=typedIRInitializedLibraryResourceNames(p,bad.factory,bad.methods);err==nil||!strings.Contains(err.Error(),bad.detail){
            t.Fatal("missing exact adverse factory/receiver proof refusal",bad.factory,bad.methods,err)
        }
    }
    plan,e:=prepareTypedIRInitializedLibraryResource(p,"Open",[]string{"Set","Read","Close","Epoch"})
    if e!=nil||plan==nil||plan.resource==nil||plan.resource.nominal.Obj().Name()!="Reader"||
        plan.resource.factory.Name!="Open"||plan.resource.factory.frame.Receiver!=0||len(plan.resource.methods)!=4{
        t.Fatal("actual checked local nominal factory/receiver scope",e)
    }
    for j,row:=range plan.resource.methods{
        if row.Name!=[]string{"Set","Read","Close","Epoch"}[j]||row.frame.Receiver==0||row.ByteSnapshot!=(j==1){
            t.Fatal("different actual selected pointer receiver frame",row.Name)
        }
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common initialized resource emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,want:=range []string{"pub struct GoLibraryHandle<'session>","session: &'session mut GoLibrarySession","receiver: crate::go_memory::Ptr<",
        "pub fn open_Open(","-> Option<GoLibraryHandle<'_>>","receiver.is_nil()","self.receiver.clone()","self.session.ready = false;",
        "pub fn call_Set(","pub fn snapshot_Read(","pub fn call_Close(","pub fn call_Epoch("}{
        if !strings.Contains(library,want){t.Fatal("missing actual private borrowed receiver API",want)}
    }
    for _,bad:=range []string{"pub mod ","pub receiver:","impl Drop for GoLibraryHandle","impl Clone for GoLibraryHandle","pub fn call_Raw("}{
        if strings.Contains(library,bad){t.Fatal("unexpected exposed raw resource or implicit lifecycle",bad)}
    }
    var receipt struct{
        Schema,Package,Nominal string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        PrivateGoPointerCarrier,BorrowsInitializedSession,PreservesNilPointer,ActualPointerReceiverCopies,
            PublicRawGoPointer,PublicClone,ImplicitCloseOnDrop,UniqueGoAliasClaim,ConcurrentSession,RetryAfterFailure bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-ordinary-initialized-library-resource/v1"||receipt.Package!="example.test/libraryhandle/lib"||
        receipt.Nominal!="Reader"||receipt.Factory.Name!="Open"||len(receipt.Methods)!=4||
        !receipt.PrivateGoPointerCarrier||!receipt.BorrowsInitializedSession||!receipt.PreservesNilPointer||!receipt.ActualPointerReceiverCopies||
        receipt.PublicRawGoPointer||receipt.PublicClone||receipt.ImplicitCloseOnDrop||receipt.UniqueGoAliasClaim||receipt.ConcurrentSession||receipt.RetryAfterFailure{
        t.Fatal("actual private resource lifecycle receipt",e)
    }
    for j,row:=range receipt.Methods{if row.Name!=plan.resource.methods[j].Name||row.Symbol!=plan.resource.methods[j].Symbol||
        row.ByteSnapshot!=plan.resource.methods[j].ByteSnapshot{t.Fatal("actual selected method receipt identity",row.Name)}}
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
