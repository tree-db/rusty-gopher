package compiler

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// A source-first ordinary fixture with the measured filename and module,
// normal process status, exact source counterpart and the existing strict
// Cargo/dep-info/ELF checks. Readable uses the same independent fixture route.
func typedIRComplexDefaultGenericParityFixture(t *testing.T,module,name,source string) typedIRNumericParityArchiveFixture {
    t.Helper()
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical exact ordinary complex fixture",root,err)}
    inputs:=map[string][]byte{
        filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.23\n"),
        filepath.Join(root,name):[]byte(source),
    }
    for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
    counterpart:="src/go/"+strings.TrimSuffix(name,".go")+".rs"
    status:=0
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
        t.Helper()
        data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
        var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
        if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{t.Fatal("different actual ordinary complex source manifest",err)}
        row:=m.Files[0]
        if row.Go!=name||row.Rust!=counterpart||row.Package!=module||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source))){t.Fatal("different actual ordinary complex source counterpart",row)}
        if info,err:=os.Lstat(filepath.Join(generated,counterpart));err!=nil||!info.Mode().IsRegular()||info.Size()==0{t.Fatal("missing exact regular complex counterpart",counterpart,err)}
    }}
}

func TestTypedIRComplexDefaultAndGenericConstantCurrentCLIParity(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    original,err:=typedIRReadableOfficialSourceRead("testdata/official_issue50193.go.txt","8b4b84180f6e2f9dbe0210877a0648a463c149cc")
    if err!=nil||len(original)!=599||fmt.Sprintf("%x",sha256.Sum256(original))!="52a407367a966bc6ac14c4ea17ed124137b9413e50ef02bc9ae47471da891c3b"{t.Fatal("different exact unchanged Go1.26.3 issue50193 original",err)}
    cases:=[]struct{name,module,file,source,stdout string}{
        {"default-print","example.test/ordinary-complex-print","complexprint.go",typedIRComplexPlainPrintSource,"mix:(1.25e-07-2e+08i) (1.25-2.5i)\n(1.25e-07-2e+08i) (-0-0i)\n(1.25-2.5i) (-0+Infi)\n(-Inf+NaNi)\n(1.25-2.5i)\n"},
        {"generic-constant-source-rounding","example.test/generic-complex-constant","complexconst.go",typedIRGenericComplexConstantSource,"(1+0i) (1+0i)\n(1.0000000596046448+0i) (1.0000000596046448+0i)\n(1+1i) (1+1i)\n(1.0000000596046448+1.0000000596046448i) (1.0000000596046448+1.0000000596046448i)\n(0+0i) (0+0i)\n(1.25-2i) (1.25-2i)\n"},
        {"official-issue50193","example.test/official-issue50193-holdout","issue50193.go",string(original),"(0+0i)\n(3.14+0i)\n(0-1i)\n(0+0i)\n(3.14+0i)\n(0-1i)\n"},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{return typedIRComplexDefaultGenericParityFixture(t,c.module,c.file,c.source)}
            stderr:=""
            t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,0,c.stdout,&stderr,true,factory)})
            t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,0,c.stdout,&stderr,factory)})
        })
    }
}
