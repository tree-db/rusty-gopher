package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryErrorFlowActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library compositional byte/error result requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_error_flow")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","10783b626a56353ca7f3cd87256e91a1a1eb240a15ddd35619b3f2a59de3b1e6",46},
        {"dep/errors.go.txt","e4be43ea895534ef0314310a008c7b2b5f26174a158c9c9c988436c7afa7e195",90},
        {"lib/lib.go.txt","d2127313595645c8ee4605ac03402358e9525d561481a7ace621a7aff96491f5",1223},
        {"cmd/consumer/main.go.txt","7486550975b6b6c4eb8060e96d043b37b7e6d73c0238a2861a0c7978e83fb837",1352},
        {"consumer.rs","a9e8428fb67c5b30a5fa9f2f18574fc24a5442a1ebc644f0ce6bb0c106050c39",1473},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent compositional error fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
    }
    for _,bad:=range []struct{name,detail string}{
        {"BadUnknown","unknown error return provenance"},
        {"BadMutation","immutable returned singleton"},
        {"BadAddress","no error local address or unsupported access"},
        {"BadLoop","acyclic reachable error-result CFG"},
        {"BadRecursion","acyclic direct local error-result call graph"},
    }{
        p,err:=loadTypedIR(root,"./lib","omit")
        if err!=nil||p==nil{t.Fatal("actual independent adverse source loading",bad.name,err)}
        if _,err=prepareTypedIRInitializedLibrary(p,nil,nil,nil,[]string{"Get",bad.name});err==nil||!strings.Contains(err.Error(),bad.detail){
            t.Fatal("missing exact compositional error refusal",bad.name,err)
        }
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual checked initialized library source",e)}
    plan,e:=prepareTypedIRInitializedLibrary(p,nil,nil,nil,[]string{"Get","Relay","Local"})
    if e!=nil||plan==nil||len(plan.roots)!=3||plan.errorTupleScope==nil||plan.errorTupleScope.flow==nil||
        len(plan.errorTupleScope.roots)!=2{t.Fatal("actual compositional error return proof",e)}
    flow:=plan.errorTupleScope.flow
    if len(flow.frames)!=4||len(flow.calls)!=2||len(flow.selected)!=3{t.Fatal("actual direct local error-result graph")}
    for j,want:=range []int{3,3,2}{
        row:=flow.selected[plan.roots[j].Symbol]
        if len(row)!=1||len(row[0].PossibleRoots)!=want||row[0].PossibleRoots[0]!=0{
            t.Fatal("actual union of incoming initialized error alternatives",plan.roots[j].Name,row)
        }
    }
    names:=map[IRSymbolID]string{}
    for _,frame:=range flow.frames{names[frame.Symbol]=frame.Name}
    seen:=map[string]bool{}
    for _,call:=range flow.calls{
        if call.Caller==0||call.Callee==0||call.Instance==0||call.ResultOrdinal!=1||len(call.PossibleRoots)!=3{
            t.Fatal("actual direct typed call result ordinal and provenance",call)
        }
        seen[names[call.Caller]+"->"+names[call.Callee]]=true
    }
    if !seen["example.test/libraryerrorflow/lib.Get->example.test/libraryerrorflow/lib.lookup"]||
        !seen["example.test/libraryerrorflow/lib.Relay->example.test/libraryerrorflow/lib.Get"]||len(seen)!=2{
        t.Fatal("actual direct checked lookup and relay call edges",seen)
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common initialized compositional byte/error emission",e)}
    var receipt struct{
        Schema string
        Exports []struct{Name string;InputParameters []int;Returns []typedIRInitializedLibraryErrorFlowReturn}
        Frames []typedIRInitializedLibraryErrorFlowFrame
        Calls []typedIRInitializedLibraryErrorFlowCall
        PostInitializationSessionOnly,PreservesSimultaneousValueAndError,ActualErrorIdentity,PublicRawGoErrors bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-error-results.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-initialized-library-byte-error-results/v2"||len(receipt.Exports)!=3||
        len(receipt.Frames)!=4||len(receipt.Calls)!=2||!receipt.PostInitializationSessionOnly||
        !receipt.PreservesSimultaneousValueAndError||!receipt.ActualErrorIdentity||receipt.PublicRawGoErrors{
        t.Fatal("actual bounded compositional error result receipt",e)
    }
    if receipt.Exports[0].Name!="Get"||receipt.Exports[1].Name!="Relay"||receipt.Exports[2].Name!="Local"||
        len(receipt.Exports[0].InputParameters)!=1||receipt.Exports[0].InputParameters[0]!=0||
        len(receipt.Exports[1].InputParameters)!=1||receipt.Exports[1].InputParameters[0]!=0||
        len(receipt.Exports[2].InputParameters)!=0{
        t.Fatal("actual typed ordered copied inputs and result flow scope")
    }
    library:=string(p.Compiler.files["src/lib.rs"])
    for _,want:=range []string{"pub fn copy_in_byte_error_Get(","pub fn copy_in_byte_error_Relay(",
        "pub fn byte_error_Local(","error.go_equal(","unclassified Go library error result"}{
        if !strings.Contains(library,want){t.Fatal("missing actual public compositional result contract",want)}
    }
    if strings.Contains(library,"pub mod ")||strings.Contains(library,"pub fn call_lookup("){t.Fatal("exposed raw module or helper")}
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
