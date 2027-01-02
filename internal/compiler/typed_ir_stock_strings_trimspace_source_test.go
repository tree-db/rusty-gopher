package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRTrimSpaceOriginalSelected = `package main

import "strings"

func unquoteSQLSettingValue(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && ((s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '"' && s[len(s)-1] == '"')) {
		return s[1 : len(s)-1]
	}
	return s
}
`
const typedIRTrimSpaceOriginalDriver = `package main

func main(){
    for _, raw := range []string{
        "auto", "  on  ", "'off'", "  \"default\"  ",
        "\u2003'β'\u00a0", "\t\"猫\"\n", " ' auto ' ",
    }{
        result:=unquoteSQLSettingValue(raw)
        println(len(result),result)
    }
}
`
const typedIRTrimSpaceOriginalModule = `module example.org/ordinary-sql-setting-selected

go 1.26.3
`

// Source-only ordinary actual selected application and independent renamed
// controls; no native app or Rust execution in this focus.
func TestTypedIRStockTrimSpaceActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,c:=range []struct{name,source,selected,refusal string;sites int}{
  {"original",typedIRTrimSpaceOriginalDriver,typedIRTrimSpaceOriginalSelected,"",1},
  {"renamed",`package main
import "strings"
func trim(value string){ clean:=strings.TrimSpace(value);println(len(clean),clean) }
func main(){trim("  alpha  ");trim("\u2003β 猫\u00a0");trim("");trim("\t\n");trim("  a b  ")}
`,"","",1},
  {"computed",`package main
import "strings"
func trim(value string){ clean:=strings.TrimSpace(value+" ");println(clean) }
func main(){trim("x")}
`,"","unproved checked direct strings.TrimSpace sampled scalar and result receipt",0},
  {"retained",`package main
import "strings"
func trim(value string){ f:=strings.TrimSpace; clean:=f(value);println(clean) }
func main(){trim(" x ")}
`,"","unproved actual selected strings function reference",0},
  {"mixed",`package main
import "strings"
func trim(value string){ clean:=strings.TrimSpace(value);println(clean,strings.Index(clean,"x")) }
func main(){trim(" x ")}
`,"","unproved mixed or different canonical direct stock TrimSpace",0},
  {"mixed-fieldsfunc",`package main
import "strings"
func split(r rune)bool{return r==' '}
func trim(value string){ clean:=strings.TrimSpace(value); fields:=strings.FieldsFunc(clean,split);println(clean,len(fields)) }
func main(){trim(" a b ")}
`,"","unproved mixed or different canonical direct stock TrimSpace",0},
  {"mixed-join",`package main
import "strings"
func trim(value string,pieces []string,sep string){ clean:=strings.TrimSpace(value); joined:=strings.Join(pieces,sep);println(clean,joined) }
func main(){trim(" x ",[]string{"a","b"},"-")}
`,"","unproved mixed or different canonical direct stock TrimSpace",0},
  {"mixed-trim-affix",`package main
import "strings"
func trim(value,first,last string){ clean:=strings.TrimSpace(value);prefix:=strings.TrimPrefix(clean,first);suffix:=strings.TrimSuffix(clean,last);println(clean,prefix,suffix) }
func main(){trim(" abc ","a","c")}
`,"","unproved mixed or different canonical direct stock TrimSpace",0},
  {"dormant",`package main
import "strings"
func extra(value string){clean:=strings.TrimSpace(value);println(clean)}
func trim(value string){clean:=strings.TrimSpace(value);println(clean)}
func main(){trim(" x ")}
`,"","unproved checked source strings use",0},
 }{
  for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
   t.Run(c.name+"/"+layout.name,func(t *testing.T){
    dir:=t.TempDir()
    files:=map[string]string{"go.mod":typedIRTrimSpaceOriginalModule,"main.go":c.source}
    if c.selected!=""{files["sql_setting_selected.go"]=c.selected}
    for name,raw:=range files{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual ordinary checked source",err)}
    p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if c.refusal!=""{
     if err==nil||!strings.Contains(err.Error(),c.refusal)||len(p.Compiler.files)!=0{t.Fatal("different ordinary TrimSpace boundary",err)}
     t.Logf("ACTUAL_TRIMSPACE_SOURCE_REFUSAL=%s/%s",c.name,layout.name);return
    }
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary selected TrimSpace",err)}
    provider:=stock.stringIndex
    if provider.source==nil||provider.source.program!=p||provider.source.profile!=p.StockProfile||!provider.source.trimSpace||provider.trimSpace==nil||provider.indexActive||len(provider.sites)!=c.sites||len(provider.references)!=0||len(provider.unrooted)!=0||len(provider.owners)!=1{t.Fatal("different exact selected TrimSpace receipt")}
    for _,site:=range provider.sites{
     if site.origin!=provider.trimSpace||site.origin.Pkg()!=provider.source.stock||!provider.owns(site.source.Type,provider.source.stock)||!q.ownsStandardImport(site.source.Type,provider.source.stock)||!types.Identical(site.signature.Results().At(0).Type(),types.Typ[types.String])||provider.checkedTrimSpaceArguments(site)!=nil{t.Fatal("different exact checked TrimSpace direct ownership")}
    }
    if err:=provider.revalidate();err!=nil{t.Fatal("actual selected TrimSpace revalidation",err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary typed source emission",err)}
    name:="src/go/main.rs";if c.selected!=""{name="src/go/sql_setting_selected.rs"}
    rust:=string(p.Compiler.files[name])
    for _,marker:=range []string{"crate::go_string_range::StringRange::new(__rg_input.to_vec())","let mut __rg_start: Option<usize>","matches!(__rg_rune, 9..=13","__rg_input[__rg_begin..__rg_end].to_vec()"}{if strings.Count(rust,marker)!=1{t.Fatal("missing exact ordinary TrimSpace source marker",marker)}}
    if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing exact source manifest")}
    t.Logf("ACTUAL_TRIMSPACE_SOURCE=%s/%s; no native/linked Rust",c.name,layout.name)
   })
  }
 }
}
