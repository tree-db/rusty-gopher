package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryResourceFactoryErrorPreparationActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary resource factory error preparation requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_factory_error_adverse")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","bf7e01a20164103a83e73450489a4367eb1aadf41838bcc6348f538676fb4e11",51},
        {"lib/lib.go.txt","97ac99cb3bd9e7e73d21e3e7a2cfb3a6b71d382b0f8e98c3b0935888dbc51779",549},
    }{
        data,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(data)!=row.size||typedIRManualDigest(data)!=row.sha{t.Fatal("different actual independent factory identity source",row.path,e)}
        dest:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(dest),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(dest,data,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil{t.Fatal("actual checked resource factory source",e)}
    plan,e:=prepareTypedIRInitializedLibraryResourceForFactory(p,"Good",true,[]string{"Read"})
    if e!=nil||plan==nil||plan.resource==nil||!plan.resource.factory.PointerErrorPair||
        plan.resource.factoryErrorScope==nil||len(plan.resource.factoryErrorScope.roots)!=2||
        len(plan.resource.factoryErrorScope.returns[plan.resource.factory.Symbol])!=2{
        t.Fatal("actual checked direct immutable factory pair positive control",e)
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual resource factory error source emission",e)}
    if !strings.Contains(string(p.Compiler.files["src/lib.rs"]),"pub fn open_error_Good("){
        t.Fatal("missing actual positive resource factory pointer/error API")
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    for _,tc:=range []struct{name,detail string}{
        {"Dynamic","only exact initialized text-error roots"},
        {"UnknownFactory","only actual direct initialized text-error singleton or nil return"},
        {"Mutated","immutable returned singleton: unexpected write or address/escape"},
    }{t.Run(tc.name,func(t *testing.T){
        actual,e:=loadTypedIR(root,"./lib","omit")
        if e!=nil||actual==nil{t.Fatal("actual unchanged adverse factory source",e)}
        methods:=[]string{"Read"}
        if _,_,err:=typedIRInitializedLibraryResourceNamesFor(actual,tc.name,true,methods);err!=nil{
            t.Fatal("adverse factory must have valid actual checked signature and selector",err)
        }
        if _,err:=prepareTypedIRInitializedLibraryResourceForFactory(actual,tc.name,true,methods);err==nil||
            !strings.Contains(err.Error(),tc.detail){
            t.Fatal("actual full factory identity preparation must refuse",tc.name,err)
        }
        if len(actual.Compiler.files)!=0{t.Fatal("refused actual factory must not emit output")}
        if e=actual.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    })}
}
