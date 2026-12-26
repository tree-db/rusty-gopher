package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceRawStringMethodResultActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary raw Go string receiver result requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_raw_string_method_result")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","e3a28f4e0ec86cdcb52835f331541736d0b3caf92eedef000277b90b93ba5a75",58},
        {"lib/lib.go.txt","d417a9514d479bfc7a208270397858ae66c91fab8cb0467aed0e7ddd04769b37",918},
        {"cmd/consumer/main.go.txt","6f155186a60e365f11db49cbd13d9351a5a8c010eaad6836b35014cc95c93d63",953},
        {"consumer.rs","3c808fc16e083978218c28d1319a7a9349f15c69cdd16a9a73492b01f4663222",1359},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual fresh raw Go string method result fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        path:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
    }
    load:=func()*IRProgram{
        p,e:=loadTypedIR(root,"./lib","omit")
        if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked local resource method source",e)}
        return p
    }
    for _,name:=range []string{"NamedValue","Pair","NamedResult"}{
        p:=load()
        if _,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,"Open",true,false,true,[]string{name});err==nil||
            !strings.Contains(err.Error(),"actual scalar, single owned-byte or single raw Go string method result"){
            t.Fatal("unproved raw string method result was admitted",name,err)
        }
    }
    p:=load()
    if _,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,"ScalarOpen",true,false,false,[]string{"Value"});err==nil||
        !strings.Contains(err.Error(),"actual scalar or single owned-byte method result"){
        t.Fatal("ordinary scalar factory must not implicitly expose a raw string result",err)
    }
    p=load()
    if _,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,"Open",true,false,true,[]string{"Length"},[]string{"BytesIn"});err==nil||
        !strings.Contains(err.Error(),"actual scalar or single owned-byte method result"){
        t.Fatal("copied-byte method must not implicitly expose a raw string result",err)
    }
    p=load()
    plan,e:=prepareTypedIRInitializedLibraryResourceForInputMode(p,"Open",true,false,true,[]string{"Value","AliasValue","Length","Close"})
    if e!=nil||plan==nil||plan.resource==nil||!plan.resource.factoryString||len(plan.resource.methods)!=4{
        t.Fatal("actual checked raw Go string result method scope",e)
    }
    for j,row:=range plan.resource.methods{
        want:=j<2
        if row.RawStringResult!=want||row.ByteSnapshot||row.ByteErrorTuple||len(row.ByteInputParameters)!=0||len(row.StringInputParameters)!=0{
            t.Fatal("different actual checked raw string result method kind",row.Name)
        }
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common raw Go string method result emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,method:=range []string{"Value","AliasValue"}{
        start:=strings.Index(library,"pub fn raw_string_"+method+"(&mut self) -> Vec<u8> {")
        if start<0{t.Fatal("missing actual raw string method API",method)}
        end:=strings.Index(library[start:],"\n    }")
        if end<0{t.Fatal("missing actual raw string method end",method)}
        body:=library[start:start+end]
        poison,call,ready:=strings.Index(body,"self.session.ready = false;"),strings.Index(body,"let result = "),strings.Index(body,"self.session.ready = true;")
        if !(poison>=0&&poison<call&&call<ready)||!strings.Contains(body,"self.receiver.clone()")||
            strings.Contains(body,"from_utf8")||strings.Contains(body,"result.is_nil()")||strings.Contains(body,"result.to_vec()"){
            t.Fatal("actual owned string result must transfer generated value under poison without slice/UTF8 conversion",method,body)
        }
    }
    var receipt struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        OwnedRawStringResults,FactoryRawStringBytes,PrivateGoPointerCarrier,BorrowsInitializedSession bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-ordinary-initialized-library-resource/v6"||!receipt.OwnedRawStringResults||
        !receipt.FactoryRawStringBytes||!receipt.PrivateGoPointerCarrier||!receipt.BorrowsInitializedSession||
        receipt.Factory.RawStringResult||len(receipt.Methods)!=4{
        t.Fatal("actual raw Go string method result receipt",e)
    }
    for j,row:=range receipt.Methods{if row.RawStringResult!=(j<2){t.Fatal("different actual raw string method receipt",row.Name)}}
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    p=load()
    old,e:=prepareTypedIRInitializedLibraryResourceForInputMode(p,"Open",true,false,true,[]string{"Length"})
    if e!=nil||old==nil||old.resource==nil{t.Fatal("existing raw string factory mode without string method result",e)}
    if e=emitTypedIRInitializedLibrary(p,old.planner,old);e!=nil{t.Fatal(e)}
    previous:=string(p.Compiler.files["go2rust-initialized-library-resource.json"])
    if !strings.Contains(previous,`"Schema": "go2rust-ordinary-initialized-library-resource/v5"`)||
        strings.Contains(previous,"OwnedRawStringResults")||strings.Contains(previous,"RawStringResult"){
        t.Fatal("unselected raw string method result changed old receipt")
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
