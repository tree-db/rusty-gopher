package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceErrorIdentityPreparationActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary resource error identity preparation requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_error_identity_adverse")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","01b6d32db612eb56bbf9d40b2671a62dfef359f068fff76dd7f03832d067e46e",52},
        {"lib/lib.go.txt","43ef98f3a2a6262d6716e5a72d389556856f0296bdbfd460a6ea2ba7f08da378",577},
    }{
        data,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(data)!=row.size||typedIRManualDigest(data)!=row.sha{t.Fatal("different actual independent error identity source",row.path,e)}
        dest:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(dest),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(dest,data,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil{t.Fatal("actual checked resource identity source",e)}
    plan,e:=prepareTypedIRInitializedLibraryResource(p,"Open",nil,nil,[]string{"Good"})
    if e!=nil||plan==nil||plan.resource==nil||plan.resource.errorTupleScope==nil||
        len(plan.resource.errorTupleScope.roots)!=1||plan.resource.errorTupleScope.roots[0].Variable!="Missing"{
        t.Fatal("actual checked direct immutable descriptor positive control",e)
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual resource error identity source emission",e)}
    if !strings.Contains(string(p.Compiler.files["src/lib.rs"]),"pub fn copy_in_byte_error_Good("){
        t.Fatal("missing actual positive resource receiver copy/error API")
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    for _,tc:=range []struct{name,detail string}{
        {"Dynamic","only exact initialized text-error roots"},
        {"Local","only actual direct initialized text-error singleton or nil return"},
        {"Mutate","immutable returned singleton: unexpected write or address/escape"},
    }{t.Run(tc.name,func(t *testing.T){
        actual,e:=loadTypedIR(root,"./lib","omit")
        if e!=nil||actual==nil{t.Fatal("actual unchanged adverse resource source",e)}
        chosen:=[]string{"Good",tc.name}
        if _,_,err:=typedIRInitializedLibraryResourceNames(actual,"Open",nil,nil,chosen);err!=nil{
            t.Fatal("adverse method must have a valid actual checked signature and selector",err)
        }
        if _,err:=prepareTypedIRInitializedLibraryResource(actual,"Open",nil,nil,chosen);err==nil||
            !strings.Contains(err.Error(),tc.detail){
            t.Fatal("actual full resource identity preparation must refuse",tc.name,err)
        }
        if len(actual.Compiler.files)!=0{t.Fatal("refused actual resource method must not emit output")}
        if e=actual.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    })}
}
