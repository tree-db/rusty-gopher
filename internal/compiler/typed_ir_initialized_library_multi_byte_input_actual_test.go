package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryMultiByteInputSelectionActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library byte input copy requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_multi_byte_input")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","ef0e9cef38e2bb47b9cfeb4e191e4d800fe56b36efd3e961a0743293c0510bf6",46},
        {"lib/lib.go.txt","51e20ae1215efeb5cd00b8004ea0f294a03d8c1b01cd730ba698e294d82944a3",908},
        {"cmd/consumer/main.go.txt","dc6855d469fc5dc28df964cd4474c4acb234144e6b86bdde6dd4745bcbe8ec7c",1391},
        {"consumer.rs","005f182c44ed9ce96084886eca623091ab30d26931397b68ba5eb832fc56b2d0",1601},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent byte input copy fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual selected ordinary byte input copy library",e)}
    for _,row:=range []struct{scalar,snapshot,input []string}{
        {[]string{"Put"},nil,nil},
        {nil,nil,[]string{"NoBytes"}},
        {nil,nil,[]string{"BadNamed"}},
        {nil,nil,[]string{"BadString"}},
        {nil,nil,[]string{"BadMixed"}},
        {nil,nil,[]string{"Put","Put"}},
    }{
        if _,_,e=typedIRInitializedLibraryNames(p,row.scalar,row.snapshot,row.input);e==nil{t.Fatal("unsupported explicit byte input copy accepted",row)}
    }
    plan,e:=prepareTypedIRInitializedLibrary(p,nil,[]string{"Key","Value"},[]string{"Put","Match","Inspect"})
    if e!=nil||plan==nil||len(plan.roots)!=5||!plan.roots[0].ByteSnapshot||!plan.roots[1].ByteSnapshot{
        t.Fatal("actual checked multiple byte input and snapshot scopes",e)
    }
    for j,expected:=range [][]int{{0,2},{1,2},{0}}{
        row:=plan.roots[j+2]
        if !row.ByteInputCopy||row.ByteSnapshot||len(row.byteInputParameters)!=len(expected){t.Fatal("actual ordered input count",row.Name)}
        for k,position:=range expected{if row.byteInputParameters[k]!=position{t.Fatal("actual ordered byte input position",row.Name,k)}}
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common library byte input copy emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    if !strings.Contains(library,"pub fn snapshot_Key(")||!strings.Contains(library,"pub fn snapshot_Value(")||
        !strings.Contains(library,"pub fn copy_in_Put(&mut self, arg_0: Option<&[u8]>, arg_1: u8, arg_2: Option<&[u8]>)")||
        !strings.Contains(library,"pub fn copy_in_Match(&mut self, arg_0: i64, arg_1: Option<&[u8]>, arg_2: Option<&[u8]>)")||
        !strings.Contains(library,"pub fn copy_in_Inspect(")||strings.Contains(library,"pub mod "){
        t.Fatal("actual private explicit multiple byte input API")
    }
    var receipt struct{
        Schema string
        Exports []struct{Name string;Parameters []int;ByteSnapshotResult bool}
        RustInputCopied,PreservesNilEmpty,GoCallerMutationAliasPreserved,RustCapacityExposed,DistinctGoInputCopies bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-input-copies.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-initialized-library-byte-input-copies/v2"||len(receipt.Exports)!=3||
        !receipt.RustInputCopied||!receipt.PreservesNilEmpty||receipt.GoCallerMutationAliasPreserved||receipt.RustCapacityExposed||!receipt.DistinctGoInputCopies{
        t.Fatal("actual explicit multiple input copy receipt",e)
    }
    for j,expected:=range [][]int{{0,2},{1,2},{0}}{
        row:=receipt.Exports[j]
        if row.Name!=[]string{"Put","Match","Inspect"}[j]||row.ByteSnapshotResult||len(row.Parameters)!=len(expected){t.Fatal("different emitted input copy row",row.Name)}
        for k,position:=range expected{if row.Parameters[k]!=position{t.Fatal("different emitted ordered position",row.Name,k)}}
    }
    var snapshot struct{Exports []string}
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-snapshots.json"],&snapshot);e!=nil||
        len(snapshot.Exports)!=2||snapshot.Exports[0]!="Key"||snapshot.Exports[1]!="Value"{
        t.Fatal("actual explicit output snapshot receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
