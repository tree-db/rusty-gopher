package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const ordinaryStringFieldsFuncProductionSource = `package main

import "strings"

func separators(r rune) bool {
    return r == ',' || r == ';' || r == '·'
}

func spaces(r rune) bool {
    return r == ' ' || r == '\t'
}

func fields(s string) []string {
    return strings.FieldsFunc(s, separators)
}

func words(s string) []string {
    return strings.FieldsFunc(s, spaces)
}

func show(parts []string) {
    println(len(parts))
    for _, part := range parts {
        println(part)
    }
}

func main() {
    show(fields("alpha,,β·猫;"))
    show(fields("plain text"))
    show(fields(""))
    show(words("  a\tβ  猫 "))
}
`
const ordinaryStringFieldsFuncProductionModule = `module example.test/ordinary-strings-fieldsfunc

go 1.26.0
`

// Source-first ordinary direct FieldsFunc and named deterministic callback.
// Both layouts must emit the actual callback and returned slice. No native
// execution, Rust compilation or linked application occurs here.
func TestTypedIRStockFieldsFuncActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,true)
    cases:=[]struct{name,source string; calls int; admitted bool}{
        {"both",ordinaryStringFieldsFuncProductionSource,2,true},
        {"empty-and-renamed",`package main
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
`,1,true},
        {"ordinary-stored-parameter",`package main
import "strings"
func mark(r rune) bool { return r == ':' }
func pieces(v string, pred func(rune) bool) []string { return strings.FieldsFunc(v, pred) }
func main(){println(len(pieces("a:b",mark)))}
`,1,false},
    }
    for _,fixture:=range cases{
        for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
            t.Run(fixture.name+"/"+layout.name,func(t *testing.T){
                dir:=t.TempDir()
                for name,source:=range map[string]string{"go.mod":ordinaryStringFieldsFuncProductionModule,"fieldsprobe.go":fixture.source}{
                    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(source),0600);err!=nil{t.Fatal(err)}
                }
                p,err:=loadTypedIR(dir,".","omit")
                if err!=nil||p==nil{t.Fatal("actual ordinary checked source",err)}
                p.Compiler.typedIRReadableLocals=layout.readable
                p.Compiler.typedIRReadableModules=layout.readable
                q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
                if !fixture.admitted{
                    if err==nil||!strings.Contains(err.Error(),"unproved checked direct strings.FieldsFunc callback or slice receipt"){
                        t.Fatal("different ordinary stored callback boundary",err)
                    }
                    t.Logf("ACTUAL_FIELDSFUNC_STORED_SOURCE_REFUSAL=%s/%s",fixture.name,layout.name)
                    return
                }
                if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary selected FieldsFunc",err)}
                s:=stock.stringIndex
                if s.source==nil||s.source.program!=p||s.source.profile!=p.StockProfile||s.source.stock!=s.origin.Pkg()||
                    !s.source.fieldsFunc||s.fieldsFunc==nil||s.indexActive||len(s.sites)!=fixture.calls||
                    len(s.references)!=0||len(s.unrooted)!=0||len(s.owners)!=1{t.Fatal("different exact selected FieldsFunc source receipt")}
                for _,site:=range s.sites{
                    if site.origin!=s.fieldsFunc||site.origin.Pkg()!=s.source.stock||!s.owns(site.source.Type,s.source.stock)||!q.ownsStandardImport(site.source.Type,s.source.stock)||
                        !types.Identical(site.signature.Results().At(0).Type(),types.NewSlice(types.Typ[types.String]))||
                        s.checkedFieldsFuncArguments(site)!=nil{t.Fatal("different exact ordinary callback/slice ownership")}
                }
                if err:=s.revalidate();err!=nil{t.Fatal("actual checked source revalidation",err)}
                if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary typed source emission",err)}
                rust:=string(p.Compiler.files["src/go/fieldsprobe.rs"])
                if len(rust)==0||strings.Count(rust,"let mut __rg_spans:")!=fixture.calls||
                    strings.Count(rust,"StringRange::new(__rg_input.to_vec())")!=fixture.calls||
                    strings.Count(rust,"__rg_pred.call_or((__rg_rune,)")!=fixture.calls||
                    strings.Count(rust,"Slice::<Vec<u8>>::make(__rg_len,__rg_len)")!=fixture.calls||
                    len(p.Compiler.files["go2rust-manifest.json"])==0{
                    t.Fatal("missing actual ordinary FieldsFunc callback/rune/slice counterpart")
                }
                t.Logf("ACTUAL_ORDINARY_FIELDSFUNC_SOURCE=%s/%s sites=%d; no native or linked Rust",fixture.name,layout.name,len(s.sites))
            })
        }
    }
}
