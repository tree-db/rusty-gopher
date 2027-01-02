package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRStringsJoinOriginal = `package main

import "strings"

func joined(values []string, sep string) {
    result := strings.Join(values, sep)
    println(len(result), result)
}

func main() {
    joined(nil, "|")
    joined([]string{}, "|")
    joined([]string{"solo"}, "::")
    joined([]string{"one", "", "three"}, ":")
    joined([]string{"猫", "é", "🙂"}, "·")
    joined([]string{"ab", "cd", "ef"}, "")
}
`
const typedIRStringsJoinModule = `module example.test/ordinary-strings-join

go 1.26.3
`

// Ordinary source-only focus. Both positive checked direct sample
// witnesses must emit exact byte order and empty/singleton logic;
// no native application or Rust execution takes place here.
func TestTypedIRStockJoinActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,c:=range []struct{name,source,refusal string}{
  {"original",typedIRStringsJoinOriginal,""},
  {"renamed",`package main
import "strings"
func show(parts []string, delimiter string) {
 merged := strings.Join(parts, delimiter)
 println(merged, len(merged))
}
func main(){show([]string{"β", "", "山"}, " / ");show(nil, "x");show([]string{"one"}, "")}
`,""},
  {"computed-argument",`package main
import "strings"
func show(parts []string, delimiter string){ merged:=strings.Join(parts,delimiter+"x");println(merged) }
func main(){show([]string{"a","b"},"_")}
`,"unproved checked direct strings.Join sampled descriptor and result receipt"},
  {"retained-function",`package main
import "strings"
func show(parts []string, delimiter string){ fn:=strings.Join;merged:=fn(parts,delimiter);println(merged) }
func main(){show([]string{"a","b"},"_")}
`,"unproved actual selected strings function reference"},
  {"mixed",`package main
import "strings"
func show(parts []string, delimiter string){ merged:=strings.Join(parts,delimiter);println(merged,strings.Index(merged,"a")) }
func main(){show([]string{"a","b"},"_")}
`,"unproved mixed or different canonical direct stock Join"},
  {"mixed-fieldsfunc",`package main
import "strings"
func mark(r rune) bool { return r == ':' }
func pieces(v string) []string { return strings.FieldsFunc(v, mark) }
func show(parts []string, delimiter string){ merged:=strings.Join(parts,delimiter);println(merged) }
func main(){show(pieces("a:b"),"_")}
`,"unproved mixed or different canonical direct stock FieldsFunc"},
  {"dormant",`package main
import "strings"
func extra(parts []string,delimiter string){ merged:=strings.Join(parts,delimiter);println(merged) }
func show(parts []string,delimiter string){ merged:=strings.Join(parts,delimiter);println(merged) }
func main(){show([]string{"a","b"},"_")}
`,"unproved checked source strings use"},
 }{
  for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
   t.Run(c.name+"/"+layout.name,func(t *testing.T){
    dir:=t.TempDir()
    for name,raw:=range map[string]string{"go.mod":typedIRStringsJoinModule,"joinprobe.go":c.source}{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual ordinary checked source",err)}
    p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if c.refusal!=""{
     if err==nil||!strings.Contains(err.Error(),c.refusal)||len(p.Compiler.files)!=0{t.Fatal("different ordinary Join boundary",err)}
     t.Logf("ACTUAL_JOIN_SOURCE_REFUSAL=%s/%s",c.name,layout.name);return
    }
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary selected Join",err)}
    s:=stock.stringIndex
    if s.source==nil||s.source.program!=p||s.source.profile!=p.StockProfile||!s.source.joinStrings||s.joinStrings==nil||s.indexActive||len(s.sites)!=1||len(s.references)!=0||len(s.unrooted)!=0||len(s.owners)!=1{t.Fatal("different exact selected Join receipt")}
    site:=s.sites[0]
    if site.origin!=s.joinStrings||site.origin.Pkg()!=s.source.stock||!s.owns(site.source.Type,s.source.stock)||!q.ownsStandardImport(site.source.Type,s.source.stock)||
     !types.Identical(site.signature.Results().At(0).Type(),types.Typ[types.String])||s.checkedJoinArguments(site)!=nil{t.Fatal("different exact checked Join direct ownership")}
    if err:=s.revalidate();err!=nil{t.Fatal("actual selected Join revalidation",err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary typed source emission",err)}
    rust:=string(p.Compiler.files["src/go/joinprobe.rs"])
    for _,marker:=range []string{"let __rg_elems = &(","__rg_n == 0","__rg_n == 1","__rg_out.extend_from_slice(__rg_sep)","__rg_out.extend_from_slice(&__rg_part)"}{if strings.Count(rust,marker)!=1{t.Fatal("missing exact ordinary Join source marker",marker)}}
    if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing source manifest")}
    t.Logf("ACTUAL_JOIN_SOURCE=%s/%s; no native/linked Rust",c.name,layout.name)
   })
  }
 }
}
