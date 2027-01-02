package compiler

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)
const ordinaryUnicodeClassificationSource = `package main

import "unicode"

func classify(r rune) {
    println(r, unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsSpace(r))
}

func main() {
    for _, r := range "Aβ猫９3 \t\u00a0\u2003🙂é" {
        classify(r)
    }
}
`
const ordinaryUnicodeClassificationModule = `module example.test/ordinary-unicode-classification

go 1.26.0
`
func TestTypedIRStockUnicodeActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 cases:=[]struct{name,source string;count int;admitted bool}{
  {"combined",ordinaryUnicodeClassificationSource,3,true},
  {"one-classifier",`package main
import "unicode"
func letter(v rune) bool { return unicode.IsLetter(v) }
func main(){for _,v:=range "Ж8𐐀!"{println(letter(v))}}
`,1,true},
  {"ordinary-table-contact",`package main
import "unicode"
func classify(v rune) bool { return unicode.IsLetter(v) }
func main(){println(classify('A'),unicode.Version)}
`,1,false},
 }
 for _,fixture:=range cases{for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(fixture.name+"/"+layout.name,func(t *testing.T){
   dir:=t.TempDir()
   for name,raw:=range map[string]string{"go.mod":ordinaryUnicodeClassificationModule,"unicodeprobe.go":fixture.source}{
    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
   }
   p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual ordinary Unicode source",err)}
   p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if !fixture.admitted{
    if err==nil||!strings.Contains(err.Error(),"Unicode table, retained function or unsupported contact"){t.Fatal("different conservative Unicode package contact",err)}
    return
   }
   if err!=nil||q==nil||s==nil||s.unicodePure==nil{t.Fatal("actual direct Unicode scalar preparation",err)}
   u:=s.unicodePure;count:=0
   for _,sites:=range u.sites{for _,site:=range sites{
    count++
    if !u.owns(site.source.Type,u.stock)||!q.ownsStandardImport(site.source.Type,u.stock){t.Fatal("missing checked Unicode source receipt")}
   }}
   if count!=fixture.count||len(u.owners)!=1||len(u.receipt.tables[0])!=623||len(u.receipt.tables[1])!=64||len(u.receipt.tables[2])!=7{t.Fatal("different selected classifier receipt",count)}
   if err:=u.revalidate(s);err!=nil{t.Fatal(err)}
   if err:=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary selected Unicode source emission",err)}
   rust:=string(p.Compiler.files["src/go/unicodeprobe.rs"])
   asset:=string(p.Compiler.files["src/go_unicode_classify.rs"])
   if strings.Count(rust,"crate::go_unicode_classify::is_")!=count||!strings.Contains(asset,"fn member(r:i32")||len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing exact direct classifier counterpart")}
   t.Logf("ACTUAL_ORDINARY_UNICODE_CLASSIFIER_SOURCE=%s/%s sites=%d; no native or linked Rust",fixture.name,layout.name,count)
  })
 }}
}
