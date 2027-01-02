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

const ordinaryStringFieldsFuncEmptyProductionSource = `package main
import "strings"
func blank(r rune) bool { return !(r != 'x' && r != 'β') }
func pieces(v string) []string { return strings.FieldsFunc(v, blank) }
func main() {
    a:=pieces("xβ")
    println(a==nil,len(a),cap(a))
    b:=pieces("catβdog")
    println(b==nil,len(b),cap(b))
    for _,part:=range b{println(part)}
}
`

// Use the ordinary linked command acceptance helper on the untouched authored
// source for each representative. No separate translated program.
func typedIRFieldsFuncOrdinaryParityFixture(sourceText,sourceHash string) func(*testing.T) typedIRNumericParityArchiveFixture {
    return func(t *testing.T) typedIRNumericParityLinkedFixture {
        t.Helper()
        root,err:=filepath.EvalSymlinks(t.TempDir())
        if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary FieldsFunc fixture",root,err)}
        source:=[]byte(sourceText)
        mod:=[]byte(ordinaryStringFieldsFuncProductionModule)
        if fmt.Sprintf("%x",sha256.Sum256(source))!=sourceHash||
            fmt.Sprintf("%x",sha256.Sum256(mod))!="035dfe2a997ac7b5f40debbee2b1c0bc9a89f09a58df0206f57b313b7218535f"{
            t.Fatal("different measured ordinary FieldsFunc inputs")
        }
        inputs:=map[string][]byte{filepath.Join(root,"go.mod"):mod,filepath.Join(root,"fieldsprobe.go"):source}
        for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
        counterpart:="src/go/fieldsprobe.rs"
        status:=0
        return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
            t.Helper()
            data,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
            var m struct{Schema,Backend string;Files []Entry;NotSelected []json.RawMessage `json:"not_selected"`}
            if err!=nil||json.Unmarshal(data,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.NotSelected)!=0||len(m.Files)!=1{
                t.Fatal("different actual ordinary FieldsFunc manifest",err)
            }
            row:=m.Files[0]
            if row.Go!="fieldsprobe.go"||row.Rust!=counterpart||row.Package!="example.test/ordinary-strings-fieldsfunc"||row.Role!="production"||row.SHA256!=sourceHash{
                t.Fatal("different actual ordinary FieldsFunc counterpart",row)
            }
            if info,err:=os.Lstat(filepath.Join(generated,counterpart));err!=nil||!info.Mode().IsRegular()||info.Size()==0{
                t.Fatal("missing exact regular FieldsFunc counterpart",counterpart,err)
            }
        }}
    }
}

func TestTypedIRFieldsFuncOrdinaryCurrentCLIParity(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    cases:=[]struct{name,source,sourceHash,stderr,stderrHash string}{
        {"named-rune-predicates",ordinaryStringFieldsFuncProductionSource,"84024eff433942dfc440bd0c35a9c2e35bb33b69bb8f756574f061f9ebf59cc8","3\nalpha\nβ\n猫\n1\nplain text\n0\n3\na\nβ\n猫\n","a0875c75fc6efa10fc17c225927364faf947f79de5c914dbce7d2ec551a44f40"},
        {"empty-nonnil",ordinaryStringFieldsFuncEmptyProductionSource,"4f278d65dda7f35004a99a063c9296387bca99ba298bc31144b0b8c19c9a6f7f","false 0 0\nfalse 2 2\ncat\ndog\n","7e9c8c094cce6a52fcc25b3f7b7eb43ea84ef18fcce687d50e1ccdbdae4236ce"},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            if fmt.Sprintf("%x",sha256.Sum256([]byte(c.stderr)))!=c.stderrHash{t.Fatal("different frozen native FieldsFunc oracle")}
            rows:=strings.Count(c.stderr,"\n")
            fixture:=typedIRFieldsFuncOrdinaryParityFixture(c.source,c.sourceHash)
            t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,rows,"",&c.stderr,true,fixture)})
            t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,rows,"",&c.stderr,fixture)})
        })
    }
}
