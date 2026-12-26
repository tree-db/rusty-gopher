package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryMixedErrorMutationScopeActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized library mixed mutation proof requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_mixed_error_mutation_scope")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","320a0f4cc7e6f23f8d0ab76368d478ec4ae787221477dd991ccd5f33a4018191",47},
        {"lib/lib.go.txt","8f07e197431e98998bf9fdd60d350a2d5d40ec46cb7c3f70fdcfd84a38c5ccbf",781},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual mutation-scope source",row.path,e)}
        path:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
    }
    // The establishing single-route controls deliberately mutate only
    // the OTHER route's unreturned singleton. They prove that the
    // mutation really survives the complete checked source/IR graph
    // and that the owning proof is the one that must reject it.
    cases:=[]struct{name string;single,mixed []string;flow bool;root string}{
        {"flow_owns_other",[]string{"Direct","DirectWriter"},[]string{"Direct","DirectWriter","Via"},false,"Missing"},
        {"direct_owns_missing",[]string{"Via","FlowWriter"},[]string{"Direct","Via","FlowWriter"},true,"Other"},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        p,e:=loadTypedIR(root,"./lib","omit")
        if e!=nil||p==nil{t.Fatal("actual checked source",e)}
        plan,e:=prepareTypedIRInitializedLibrary(p,nil,nil,nil,tc.single)
        if e!=nil||plan==nil||plan.errorTupleScope==nil{t.Fatal("non-owning proof rejected other route mutation",e)}
        scope:=plan.errorTupleScope
        if (scope.flow!=nil)!=tc.flow||len(scope.roots)!=1||scope.roots[0].Variable!=tc.root{
            t.Fatal("different isolated actual immutable root proof")
        }
        if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual isolated proof source emission",e)}
        schema:="go2rust-initialized-library-byte-error-results/v1"
        if tc.flow{schema="go2rust-initialized-library-byte-error-results/v2"}
        var receipt struct{Schema string;SingletonRoots []typedIRInitializedLibraryErrorRoot}
        if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-error-results.json"],&receipt);e!=nil||
            receipt.Schema!=schema||len(receipt.SingletonRoots)!=1||receipt.SingletonRoots[0].Variable!=tc.root{
            t.Fatal("actual isolated non-owning proof receipt",e)
        }
        if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
        actual,e:=loadTypedIR(root,"./lib","omit")
        if e!=nil||actual==nil{t.Fatal("actual unchanged mixed source",e)}
        if _,err:=prepareTypedIRInitializedLibrary(actual,nil,nil,nil,tc.mixed);err==nil||
            !strings.Contains(err.Error(),"immutable returned singleton: unexpected write or address/escape"){
            t.Fatal("missing actual owning route mutation refusal",err)
        }
        if len(actual.Compiler.files)!=0{t.Fatal("refused mixed mutation must not emit output")}
        if e=actual.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    })}
}
