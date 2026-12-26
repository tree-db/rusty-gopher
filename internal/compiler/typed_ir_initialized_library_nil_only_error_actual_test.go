package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryNilOnlyErrorActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library nil-only error result requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_nil_only_error")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","d1cbccf6ae80300e1930fbfa47be7a77aca83b5cad7f4cec827af4a69537f7e2",45},
        {"lib/lib.go.txt","7b864736b2c1f4941e95268a31ccdd548dbe64c5691fa8d3cae7a98a6ad26817",558},
        {"cmd/consumer/main.go.txt","30f614a14d674b188f208b849d29520ecf304a5405f81131e9e7e2044f4c6905",883},
        {"consumer.rs","757ca7a43c56e2e7027781865afd094b3c55c94cc13859d6e68837e873211bee",1035},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent nil-only byte/error fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
    }
    for _,bad:=range []string{"BadUnknown","BadTypedNil"}{
        p,err:=loadTypedIR(root,"./lib","omit")
        if err!=nil||p==nil{t.Fatal("actual checked adverse source loading",bad,err)}
        _,err=prepareTypedIRInitializedLibrary(p,nil,nil,nil,[]string{bad})
        if err==nil{t.Fatal("unproved noncanonical error result admitted",bad)}
        if bad=="BadUnknown"&&!strings.Contains(err.Error(),"unknown error return provenance"){
            t.Fatal("different actual unproved error-global refusal",err)
        }
        if bad=="BadTypedNil"&&!strings.Contains(err.Error(),"unknown error return provenance")&&
            !strings.Contains(err.Error(),"direct-only actual local call graph")&&!strings.Contains(err.Error(),"no additional dynamic method roots"){
            t.Fatal("different actual unproved typed nil refusal",err)
        }
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked initialized nil-only library",e)}
    plan,e:=prepareTypedIRInitializedLibrary(p,[]string{"Mutate"},nil,nil,[]string{"Read"})
    if e!=nil||plan==nil||plan.initializedErrors!=nil||plan.errorTupleScope==nil||
        plan.errorTupleScope.flow!=nil||len(plan.errorTupleScope.roots)!=0||len(plan.roots)!=2{
        t.Fatal("actual nil-only direct byte/error result without stock error authority",e)
    }
    returns:=plan.errorTupleScope.returns[plan.roots[1].Symbol]
    if len(returns)!=3{t.Fatal("actual canonical nil direct return census",returns)}
    for _,ret:=range returns{if ret.Root!=0{t.Fatal("unexpected direct singleton result",ret)}}
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common nil-only direct byte/error emission",e)}
    var receipt struct{
        Schema string
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        Exports []struct{Name string;Returns []typedIRInitializedLibraryErrorReturn}
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-error-results.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-initialized-library-byte-error-results/v1"||receipt.SingletonRoots==nil||len(receipt.SingletonRoots)!=0||
        len(receipt.Exports)!=1||receipt.Exports[0].Name!="Read"||len(receipt.Exports[0].Returns)!=3{
        t.Fatal("actual explicit empty singleton receipt",e)
    }
    if _,ok:=p.Compiler.files["go2rust-initialized-library-errors.json"];ok{t.Fatal("unexpected stock error constructor authority")}
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}

    // Separately check actual compositional zero-local receipt emission;
    // the distinct fresh native/external consumer qualifies Read only.
    other,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||other==nil{t.Fatal("actual independent nil-only local source",e)}
    flow,e:=prepareTypedIRInitializedLibrary(other,nil,nil,nil,[]string{"ViaLocal"})
    if e!=nil||flow==nil||flow.initializedErrors!=nil||flow.errorTupleScope==nil||
        flow.errorTupleScope.flow==nil||len(flow.errorTupleScope.roots)!=0||len(flow.roots)!=1{
        t.Fatal("actual compositional canonical zero local error result",e)
    }
    alternatives:=flow.errorTupleScope.flow.selected[flow.roots[0].Symbol]
    if len(alternatives)!=1||len(alternatives[0].PossibleRoots)!=1||alternatives[0].PossibleRoots[0]!=0{
        t.Fatal("actual canonical nil compositional error result",alternatives)
    }
    if e=emitTypedIRInitializedLibrary(other,flow.planner,flow);e!=nil{t.Fatal("actual common nil-only flow emission",e)}
    var flowReceipt struct{Schema string;SingletonRoots []typedIRInitializedLibraryErrorRoot}
    if e=json.Unmarshal(other.Compiler.files["go2rust-initialized-library-byte-error-results.json"],&flowReceipt);e!=nil||
        flowReceipt.Schema!="go2rust-initialized-library-byte-error-results/v2"||flowReceipt.SingletonRoots==nil||len(flowReceipt.SingletonRoots)!=0{
        t.Fatal("actual explicit empty compositional singleton receipt",e)
    }
    if _,ok:=other.Compiler.files["go2rust-initialized-library-errors.json"];ok{t.Fatal("unexpected stock error constructor authority in flow")}
}
