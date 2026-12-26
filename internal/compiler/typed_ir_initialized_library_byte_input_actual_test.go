package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRInitializedLibraryByteInputSelectionActualSource(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library byte input copy requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_byte_input")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","5804d58bbe5835a7605e4e81473cb921b5cb0eafd139e5d20339e90aaa6e1c47",45},
        {"lib/lib.go.txt","1027ff8f4d0316081a4e239d34b24784cf32a1fb16abbaf8238d0d485ef7db6c",613},
        {"cmd/consumer/main.go.txt","66c9d6eea549534ca6727c7a534e73ac221c3e98a0b0cfb68e2c07f47324ad40",1190},
        {"consumer.rs","c93d426ab988ac9dfe033a06c744be89f551ea8b6bfa4139ac40bbaa636f8190",1404},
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
        {[]string{"Inspect"},nil,nil},
        {nil,nil,[]string{"NoBytes"}},
        {nil,nil,[]string{"BadOutput"}},
        {nil,nil,[]string{"Mixed"}},
        {nil,nil,[]string{"Keep","Keep"}},
    }{
        if _,_,e=typedIRInitializedLibraryNames(p,row.scalar,row.snapshot,row.input);e==nil{t.Fatal("unsupported explicit byte input copy accepted",row)}
    }
    if _,roots,err:=typedIRInitializedLibraryNames(p,nil,nil,[]string{"TwoBytes"});err!=nil||len(roots)!=1{t.Fatal("multiple checked byte input parameters",err)}
    plan,e:=prepareTypedIRInitializedLibrary(p,[]string{"MutateRetained"},[]string{"Current"},[]string{"Inspect","Keep"})
    if e!=nil||plan==nil||len(plan.roots)!=4||plan.roots[0].ByteInputCopy||!plan.roots[1].ByteSnapshot||
        !plan.roots[2].ByteInputCopy||plan.roots[2].ByteSnapshot||len(plan.roots[2].byteInputParameters)!=1||plan.roots[2].byteInputParameters[0]!=0||
        !plan.roots[3].ByteInputCopy||!plan.roots[3].ByteSnapshot||len(plan.roots[3].byteInputParameters)!=1||plan.roots[3].byteInputParameters[0]!=1{
        t.Fatal("actual scalar and byte input/output checked root scopes",e)
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual common library byte input copy emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    if !strings.Contains(library,"pub fn call_MutateRetained(")||!strings.Contains(library,"pub fn snapshot_Current(")||
        !strings.Contains(library,"pub fn copy_in_Inspect(")||!strings.Contains(library,"pub fn copy_in_snapshot_Keep(")||
        !strings.Contains(library,"Option<&[u8]>")||!strings.Contains(library,"-> Option<Vec<u8>>")||
        !strings.Contains(library,"None => crate::go_memory::Slice::<u8>::default(), Some(bytes) => crate::go_memory::Slice::<u8>::literal(bytes.to_vec())")||
        strings.Contains(library,"pub fn call_Keep(")||strings.Contains(library,"pub mod "){
        t.Fatal("actual private explicit input and output owned-copy API")
    }
    var receipt struct{
        Schema string
        Exports []struct{Name string;Parameter int;ByteSnapshotResult bool}
        RustInputCopied,PreservesNilEmpty,GoCallerMutationAliasPreserved,RustCapacityExposed bool
    }
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-input-copies.json"],&receipt);e!=nil||
        receipt.Schema!="go2rust-initialized-library-byte-input-copies/v1"||len(receipt.Exports)!=2||
        receipt.Exports[0].Name!="Inspect"||receipt.Exports[0].Parameter!=0||receipt.Exports[0].ByteSnapshotResult||
        receipt.Exports[1].Name!="Keep"||receipt.Exports[1].Parameter!=1||!receipt.Exports[1].ByteSnapshotResult||
        !receipt.RustInputCopied||!receipt.PreservesNilEmpty||receipt.GoCallerMutationAliasPreserved||receipt.RustCapacityExposed{
        t.Fatal("actual explicit input copy receipt",e)
    }
    var snapshot struct{Exports []string}
    if e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-snapshots.json"],&snapshot);e!=nil||
        len(snapshot.Exports)!=2||snapshot.Exports[0]!="Current"||snapshot.Exports[1]!="Keep"{
        t.Fatal("actual explicit output snapshot receipt",e)
    }
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}
