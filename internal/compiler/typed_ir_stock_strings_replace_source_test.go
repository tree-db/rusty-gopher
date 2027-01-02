package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const ordinaryStringReplaceProductionSource = `package main

import "strings"

func limited(s, old, replacement string, n int) string {
	return strings.Replace(s, old, replacement, n)
}

func all(s, old, replacement string) string {
	return strings.ReplaceAll(s, old, replacement)
}

func main() {
	println(limited("banana", "an", "X", 1))
	println(limited("banana", "an", "X", -1))
	println(limited("banana", "an", "X", 0))
	println(limited("banana", "an", "X", 7))
	println(all("ababa", "aba", "x"))
	println(all("é猫", "", "|"))
	println(limited("é猫", "", "|", 2))
	println(all("pear", "z", "!"))
}
`
const ordinaryStringReplaceProductionModule = `module example.test/ordinary-string-replace

go 1.26.0
`

// Source-only, ordinary checked APIs and raw byte result carrier.
// No native program, Rust compilation or linked execution occurs here.
func TestTypedIRStockStringReplaceActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,true)
    cases:=[]struct{name,source string; replace,all int}{
        {"both",ordinaryStringReplaceProductionSource,1,1},
        {"replace-only",`package main
import "strings"
func main(){println(strings.Replace("papaya","a","AA",1));println(strings.Replace("same","a","a",0))}
`,2,0},
        {"all-only",`package main
import "strings"
func main(){println(strings.ReplaceAll("猫é","",":"));println(strings.ReplaceAll("","",":"))}
`,0,2},
    }
    for _,fixture:=range cases{
        for _,layout:=range []struct{name string; readable bool}{{"default",false},{"readable",true}}{
            t.Run(fixture.name+"/"+layout.name,func(t *testing.T){
                dir:=t.TempDir()
                for name,source:=range map[string]string{"go.mod":ordinaryStringReplaceProductionModule,"replaceprobe.go":fixture.source}{
                    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(source),0600);err!=nil{t.Fatal(err)}
                }
                p,err:=loadTypedIR(dir,".","omit")
                if err!=nil||p==nil{t.Fatal("actual ordinary checked source",err)}
                p.Compiler.typedIRReadableLocals=layout.readable
                p.Compiler.typedIRReadableModules=layout.readable
                q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
                if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary selected strings replacement",err)}
                s:=stock.stringIndex
                if s.source==nil||s.source.program!=p||s.source.profile!=p.StockProfile||s.source.stock!=s.origin.Pkg()||
                    s.source.replace!=(fixture.replace>0)||s.source.replaceAll!=(fixture.all>0)||
                    (s.replace!=nil)!=(fixture.replace>0)||(s.replaceAll!=nil)!=(fixture.all>0)||
                    s.indexActive||len(s.sites)!=fixture.replace+fixture.all||len(s.references)!=0||len(s.unrooted)!=0||len(s.owners)!=1{
                    t.Fatal("different exact selected strings replacement source receipt")
                }
                observed:=map[string]int{}
                for _,site:=range s.sites{
                    if !s.replaceOrigin(site.origin)||site.origin.Pkg()!=s.source.stock||
                        !q.ownsStandardImport(site.source.Type,s.source.stock)||!s.owns(site.source.Type,s.source.stock)||
                        !typedIRStringReplaceSignature(site.origin,site.origin.Name())||
                        !types.Identical(site.signature.Results().At(0).Type(),types.Typ[types.String]){
                        t.Fatal("different exact ordinary physical source ownership")
                    }
                    observed[site.origin.Name()]++
                }
                if observed["Replace"]!=fixture.replace||observed["ReplaceAll"]!=fixture.all{t.Fatal("different actual operation roster",observed)}
                if err:=s.revalidate();err!=nil{t.Fatal("actual checked source revalidation",err)}
                if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary typed source emission",err)}
                rust:=string(p.Compiler.files["src/go/replaceprobe.rs"])
                if len(rust)==0||strings.Count(rust,"let mut __rg_remaining =")!=fixture.replace+fixture.all||
                    strings.Count(rust,"raw_rune_width(__rg_tail)")!=fixture.replace+fixture.all||
                    strings.Contains(rust,"RAW_SCAN")||!strings.Contains(rust,"__rg_tail = &__rg_tail[__rg_match + __rg_old.len()..]")||
                    len(p.Compiler.files["go2rust-manifest.json"])==0{
                    t.Fatal("missing actual direct checked byte/rune replacement counterpart")
                }
                t.Logf("ACTUAL_ORDINARY_STRING_REPLACE_SOURCE=%s/%s Replace=%d ReplaceAll=%d; no native or linked Rust",fixture.name,layout.name,observed["Replace"],observed["ReplaceAll"])
            })
        }
    }
}

// Mixed provider lanes remain outside the ordinary replacement ownership.
// These are valid checked Go programs examined only through source preparation.
func TestTypedIRStockStringReplaceMixedRefusals(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,true)
    cases:=[]struct{name,source string}{
        {"trim-space",`package main
import "strings"
func mixed(s string){ replaced:=strings.ReplaceAll(s,"a","b"); cleaned:=strings.TrimSpace(s);println(replaced,cleaned) }
func main(){mixed(" aa ")}
`},
        {"trim-affix",`package main
import "strings"
func mixed(s,prefix,suffix string){ replaced:=strings.Replace(s,"a","b",1); first:=strings.TrimPrefix(s,prefix); last:=strings.TrimSuffix(s,suffix);println(replaced,first,last) }
func main(){mixed("abc","a","c")}
`},
        {"fields-func",`package main
import "strings"
func split(r rune)bool{return r==' '}
func mixed(s string){ replaced:=strings.ReplaceAll(s,"a","b"); fields:=strings.FieldsFunc(s,split);println(replaced,len(fields)) }
func main(){mixed("a b")}
`},
        {"join",`package main
import "strings"
func mixed(s string,pieces []string,sep string){ replaced:=strings.Replace(s,"a","b",1); joined:=strings.Join(pieces,sep);println(replaced,joined) }
func main(){mixed("aa",[]string{"a","b"},"-")}
`},
    }
    for _,fixture:=range cases{
        for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
            t.Run(fixture.name+"/"+layout.name,func(t *testing.T){
                dir:=t.TempDir()
                for name,source:=range map[string]string{"go.mod":ordinaryStringReplaceProductionModule,"replaceprobe.go":fixture.source}{
                    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(source),0600);err!=nil{t.Fatal(err)}
                }
                p,err:=loadTypedIR(dir,".","omit")
                if err!=nil||p==nil{t.Fatal("actual ordinary checked mixed source",err)}
                p.Compiler.typedIRReadableLocals=layout.readable
                p.Compiler.typedIRReadableModules=layout.readable
                _,_,err=typedIRErrorsJoinPrepareOrdinary(p)
                if err==nil||!strings.Contains(err.Error(),"unproved mixed selected strings replacement profile")||len(p.Compiler.files)!=0{t.Fatal("different ordinary replacement mixed boundary",err)}
                t.Logf("ACTUAL_ORDINARY_STRING_REPLACE_MIXED_REFUSAL=%s/%s",fixture.name,layout.name)
            })
        }
    }
}
