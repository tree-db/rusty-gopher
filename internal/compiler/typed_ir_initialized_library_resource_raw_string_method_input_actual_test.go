package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceRawStringMethodInputActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary raw Go string receiver input requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_raw_string_method_input")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","9fab3120d274eb21dc67dc64a239fec3c817b9ebaa26049836652e6020489214",58},
        {"lib/lib.go.txt","307cb21b0bb3f9069a28857caa329de44527ffcf32755cb06dcc34542453e372",991},
        {"cmd/consumer/main.go.txt","0861faf130a027e49bbf576563046a9a5120f3047643cf4fec8f1f3d126d82c0",1125},
        {"consumer.rs","2b1a3a06a4989276e51398af01a59d7286ba5d7de69d5696ac20c05969f76b12",1401},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different fresh raw Go string method input fixture",row.path,e)}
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
    for _,bad:=range []struct{name,detail string}{
        {"NamedInput","actual fixed scalar or explicitly copied raw Go string pointer receiver parameters"},
        {"Mixed","actual fixed scalar or explicitly copied raw Go string pointer receiver parameters"},
        {"ByteOutput","raw Go string input method requires fixed scalar or single raw Go string result"},
    }{
        p:=load()
        if _,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,"Open",true,false,true,[]string{bad.name});err==nil||
            !strings.Contains(err.Error(),bad.detail){t.Fatal("unproved raw string method input was admitted",bad.name,err)}
    }
    p:=load()
    if _,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,"ScalarOpen",true,false,false,[]string{"Put"});err==nil||
        !strings.Contains(err.Error(),"actual fixed scalar or explicitly copied-byte direct pointer receiver parameters"){
        t.Fatal("ordinary scalar factory must not implicitly admit raw string method parameters",err)
    }
    p=load()
    if _,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,"Open",true,false,true,[]string{"Key"},nil,[]string{"ErrorOutput"});err==nil||
        !strings.Contains(err.Error(),"actual fixed scalar or explicitly copied-byte direct pointer receiver parameters"){
        t.Fatal("byte/error method must not implicitly admit raw string parameters",err)
    }
    p=load()
    plan,e:=prepareTypedIRInitializedLibraryResourceForInputMode(p,"Open",true,false,true,[]string{"Put","Match","Key","Tag","Revision"})
    if e!=nil||plan==nil||plan.resource==nil||!plan.resource.factoryString||len(plan.resource.methods)!=5{
        t.Fatal("actual checked raw Go string method input scope",e)
    }
    positions:=[][]int{{0,2},{0,1},nil,nil,nil}
    returns:=[]bool{true,false,true,true,false}
    for j,row:=range plan.resource.methods{
        if row.RawStringResult!=returns[j]||row.ByteSnapshot||row.ByteErrorTuple||len(row.ByteInputParameters)!=0||
            !slices.Equal(row.StringInputParameters,positions[j]){
            t.Fatal("different actual checked raw string input/result kind",row.Name)
        }
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common raw Go string receiver input emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,row:=range []struct{method,signature,second string}{
        {"Put","pub fn raw_string_in_Put(&mut self, arg_0: &[u8], arg_1: i64, arg_2: &[u8]) -> Vec<u8> {","arg_2"},
        {"Match","pub fn raw_string_in_Match(&mut self, arg_0: &[u8], arg_1: &[u8]) -> bool {","arg_1"},
    }{
        start:=strings.Index(library,row.signature)
        if start<0{t.Fatal("missing actual raw string method input API",row.method)}
        end:=strings.Index(library[start:],"\n    }")
        if end<0{t.Fatal("missing actual raw string method end",row.method)}
        body:=library[start:start+end]
        poison,first,second,call,ready:=strings.Index(body,"self.session.ready = false;"),strings.Index(body,"let arg_0 = arg_0.to_vec();"),
            strings.Index(body,"let "+row.second+" = "+row.second+".to_vec();"),strings.Index(body,"let result = "),strings.Index(body,"self.session.ready = true;")
        if !(poison>=0&&poison<first&&first<second&&second<call&&call<ready)||!strings.Contains(body,"self.receiver.clone()")||
            strings.Contains(body,"from_utf8")||strings.Contains(body,"result.is_nil()"){
            t.Fatal("actual ordered independent raw Go string input copies and original call under poison",row.method,body)
        }
    }
    var receipt struct{
        Schema string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        IndependentMethodRawStringInputCopies,OwnedRawStringResults,FactoryRawStringBytes,PrivateGoPointerCarrier,BorrowsInitializedSession bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-resource.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-ordinary-initialized-library-resource/v7"||!receipt.IndependentMethodRawStringInputCopies||
        !receipt.OwnedRawStringResults||!receipt.FactoryRawStringBytes||!receipt.PrivateGoPointerCarrier||!receipt.BorrowsInitializedSession||
        !slices.Equal(receipt.Factory.StringInputParameters,[]int{0})||len(receipt.Methods)!=5{
        t.Fatal("actual raw Go string receiver input ownership receipt",e)
    }
    for j,row:=range receipt.Methods{
        if row.RawStringResult!=returns[j]||!slices.Equal(row.StringInputParameters,positions[j]){t.Fatal("different actual raw string method receipt",row.Name)}
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    p=load()
    old,e:=prepareTypedIRInitializedLibraryResourceForInputMode(p,"Open",true,false,true,[]string{"Key"})
    if e!=nil||old==nil||old.resource==nil{t.Fatal("existing raw string result without method input",e)}
    if e=emitTypedIRInitializedLibrary(p,old.planner,old);e!=nil{t.Fatal(e)}
    previous:=string(p.Compiler.files["go2rust-initialized-library-resource.json"])
    if !strings.Contains(previous,`"Schema": "go2rust-ordinary-initialized-library-resource/v6"`)||strings.Contains(previous,"IndependentMethodRawStringInputCopies"){
        t.Fatal("unselected raw string method input changed old receipt")
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
