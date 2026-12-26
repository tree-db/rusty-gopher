package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryByteSnapshotSelectionActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library byte snapshot requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_byte_snapshot")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","aa7e69e8ac7f13b897234510cfb328debbe690334031d0d8bb9df67662184519",49},
        {"lib/lib.go.txt","bb4f91dbedf1eac286f4431c2787de93b039847839b5d86635330d61b0d7bfe4",572},
        {"cmd/consumer/main.go.txt","002ea1320a3c5a60e0c79ae565088a25be86dbaf3ebd45f02b1739574fa4c5ad",987},
        {"consumer.rs","ca105a576119f6812fc8d7ef04e24a0b7020ce5112d03611cbc3d955416ddb11",908},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent byte snapshot fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0{t.Fatal("actual selected ordinary byte snapshot library",e)}
    for _,row:=range []struct{scalar,snapshot []string}{
        {[]string{"Bytes"},nil},
        {nil,[]string{"Wrong"}},
        {nil,[]string{"BytesWithInput"}},
        {[]string{"Mutate"},[]string{"Mutate"}},
        {nil,[]string{"Bytes","Bytes"}},
    }{
        if _,_,e=typedIRInitializedLibraryNames(p,row.scalar,row.snapshot);e==nil{t.Fatal("unsupported explicit snapshot selection accepted",row)}
    }
    plan,e:=prepareTypedIRInitializedLibrary(p,[]string{"Mutate"},[]string{"Bytes"})
    if e!=nil||plan==nil||len(plan.roots)!=2||plan.roots[0].ByteSnapshot||!plan.roots[1].ByteSnapshot{t.Fatal("actual scalar and byte snapshot checked root scopes",e)}
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common library byte snapshot emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    if !strings.Contains(library,"pub fn call_Mutate(")||!strings.Contains(library,"pub fn snapshot_Bytes(")||
        !strings.Contains(library,"-> Option<Vec<u8>>")||!strings.Contains(library,"if result.is_nil() { None } else { Some(result.to_vec()) }")||
        strings.Contains(library,"pub fn call_Bytes(")||strings.Contains(library,"pub mod "){
        t.Fatal("actual private explicit owned-copy API/source")
    }
    var receipt struct{
        Schema string
        Exports []string
        RustOwnedCopy,PreservesNilEmpty,GoSliceCapacityExposed,GoMutationAliasPreserved bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-snapshots.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-initialized-library-byte-snapshots/v1"||len(receipt.Exports)!=1||receipt.Exports[0]!="Bytes"||
        !receipt.RustOwnedCopy||!receipt.PreservesNilEmpty||receipt.GoSliceCapacityExposed||receipt.GoMutationAliasPreserved{
        t.Fatal("actual explicit snapshot receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
