package compiler

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "testing"
)

// Source-first ordinary standard APIs; use the existing strict linked
// command parity helper, not a separate generated or hand-run program.
func typedIRStrconvQuoteOrdinaryParityFixture(t *testing.T) typedIRNumericParityArchiveFixture {
    t.Helper()
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary quote fixture",root,err)}
    source:=[]byte(ordinaryStrconvQuoteProductionSource)
    mod:=[]byte(ordinaryStrconvQuoteProductionModule)
    if fmt.Sprintf("%x",sha256.Sum256(source))!="101adf7ce64dc69060adb43f7ef5b1e3a03791ea173dd807c169df72950ee974"||
        fmt.Sprintf("%x",sha256.Sum256(mod))!="7fb52f313b33516952849bc8a803311fbf206877e6add75b4da0eaaf33ba7546"{
        t.Fatal("different measured ordinary quote inputs")
    }
    inputs:=map[string][]byte{filepath.Join(root,"go.mod"):mod,filepath.Join(root,"quoteprobe.go"):source}
    for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
    counterpart:="src/go/quoteprobe.rs"
    status:=0
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
        t.Helper()
        data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
        var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
        if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{
            t.Fatal("different actual ordinary quote manifest",err)
        }
        row:=m.Files[0]
        if row.Go!="quoteprobe.go"||row.Rust!=counterpart||row.Package!="example.test/ordinary-strconv-quote"||row.Role!="production"||
            row.SHA256!=fmt.Sprintf("%x",sha256.Sum256(source)){t.Fatal("different actual ordinary quote counterpart",row)}
        if info,err:=os.Lstat(filepath.Join(generated,counterpart));err!=nil||!info.Mode().IsRegular()||info.Size()==0{
            t.Fatal("missing exact regular quote counterpart",counterpart,err)
        }
    }}
}

func TestTypedIRStrconvQuoteOrdinaryCurrentCLIParity(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    stderr:="\"plain\"\n\"word \\\"quote\\\" \\\\ tab\\t newline\\n\"\n\"é猫🙂\"\n\"\\u00e9\\u732b\\U0001f642\"\n\"line\\n\\t\\\\\"\n\"\"\n"
    if fmt.Sprintf("%x",sha256.Sum256([]byte(stderr)))!="3329aff6ce947867d3c3074ded78d021a14dcef8105febe10c362edc360a82cb"{
        t.Fatal("different frozen native quote oracle")
    }
    t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,6,"",&stderr,true,typedIRStrconvQuoteOrdinaryParityFixture)})
    t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,6,"",&stderr,typedIRStrconvQuoteOrdinaryParityFixture)})
}
