package compiler

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "testing"
)

// Source-first ordinary standard API; use the existing strict linked
// command parity helper, not a separate generated or hand-run program.
func typedIRStringReplaceOrdinaryParityFixture(t *testing.T) typedIRNumericParityArchiveFixture {
    t.Helper()
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary replacement fixture",root,err)}
    source:=[]byte(ordinaryStringReplaceProductionSource)
    mod:=[]byte(ordinaryStringReplaceProductionModule)
    if fmt.Sprintf("%x",sha256.Sum256(source))!="d4b4dd9145670f9e2e69fa52228e0faad6096d8590f642c37b627690447ed28d"||
        fmt.Sprintf("%x",sha256.Sum256(mod))!="091dc2946aa444fdab8aa89c04e5dfab591de9460da578aec6c7340f29c432cb"{
        t.Fatal("different measured ordinary replacement inputs")
    }
    inputs:=map[string][]byte{filepath.Join(root,"go.mod"):mod,filepath.Join(root,"replaceprobe.go"):source}
    for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
    counterpart:="src/go/replaceprobe.rs"
    status:=0
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
        t.Helper()
        data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
        var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
        if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{
            t.Fatal("different actual ordinary replacement manifest",err)
        }
        row:=m.Files[0]
        if row.Go!="replaceprobe.go"||row.Rust!=counterpart||row.Package!="example.test/ordinary-string-replace"||row.Role!="production"||
            row.SHA256!=fmt.Sprintf("%x",sha256.Sum256(source)){t.Fatal("different actual ordinary replacement counterpart",row)}
        if info,err:=os.Lstat(filepath.Join(generated,counterpart));err!=nil||!info.Mode().IsRegular()||info.Size()==0{
            t.Fatal("missing exact regular replacement counterpart",counterpart,err)
        }
    }}
}

func TestTypedIRStringReplaceOrdinaryCurrentCLIParity(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    stderr:="bXana\nbXXa\nbanana\nbXXa\nxba\n|é|猫|\n|é|猫\npear\n"
    if fmt.Sprintf("%x",sha256.Sum256([]byte(stderr)))!="35179e5ca5c88841dfae19e55e564c4d135b34f0c9893e501fab061cfda07a7b"{
        t.Fatal("different frozen native replacement oracle")
    }
    t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,8,"",&stderr,true,typedIRStringReplaceOrdinaryParityFixture)})
    t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,8,"",&stderr,typedIRStringReplaceOrdinaryParityFixture)})
}
