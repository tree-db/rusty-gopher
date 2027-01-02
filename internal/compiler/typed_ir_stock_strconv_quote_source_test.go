package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const ordinaryStrconvQuoteProductionSource = `package main

import "strconv"

func quote(s string) string {
    return strconv.Quote(s)
}

func ascii(s string) string {
    return strconv.QuoteToASCII(s)
}

func main() {
    println(quote("plain"))
    println(quote("word \"quote\" \\ tab\t newline\n"))
    println(quote("é猫🙂"))
    println(ascii("é猫🙂"))
    println(ascii("line\n\t\\"))
    println(quote(""))
}
`
const ordinaryStrconvQuoteProductionModule = `module example.test/ordinary-strconv-quote

go 1.26.0
`

// Source-only ordinary checked standard APIs. No native program,
// Rust compilation, linked execution, or diagnostic/error path is used.
func TestTypedIRStockStrconvQuoteActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,true)
    cases:=[]struct{name,source string; quote,ascii int}{
        {"both",ordinaryStrconvQuoteProductionSource,1,1},
        {"quote-only",`package main
import text "strconv"
func wrap(value string) string { return text.Quote(value) }
func main(){println(wrap("café"));println(text.Quote("ordinary\tline"))}
`,2,0},
        {"ascii-only",`package main
import "strconv"
func encode(value string) string { return strconv.QuoteToASCII(value) }
func main(){println(encode("猫🙂"));println(strconv.QuoteToASCII(""))}
`,0,2},
    }
    for _,fixture:=range cases{
        for _,layout:=range []struct{name string; readable bool}{{"default",false},{"readable",true}}{
            t.Run(fixture.name+"/"+layout.name,func(t *testing.T){
                dir:=t.TempDir()
                for name,source:=range map[string]string{"go.mod":ordinaryStrconvQuoteProductionModule,"quoteprobe.go":fixture.source}{
                    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(source),0600);err!=nil{t.Fatal(err)}
                }
                p,err:=loadTypedIR(dir,".","omit")
                if err!=nil||p==nil{t.Fatal("actual ordinary checked source",err)}
                p.Compiler.typedIRReadableLocals=layout.readable
                p.Compiler.typedIRReadableModules=layout.readable
                q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
                if err!=nil||q==nil||stock==nil||q.nativeNumError==nil{t.Fatal("actual ordinary selected strconv quote",err)}
                o:=q.nativeNumError
                if o.stockTxn!=stock||o.source==nil||len(o.owners)!=1||
                    o.box!=nil||len(o.factoryMethods)!=0||len(o.itoaReferences)!=0{
                    t.Fatal("different exact selected ordinary quote source receipt")
                }
                observed:=map[string]int{}
                for f,sites:=range o.quoteSites{
                    for at,site:=range sites{
                        if site==nil||site.caller!=f||site.block!=at.block||site.index!=at.row||
                            site.origin.Pkg()!=o.stock||o.quoteKind(site.origin)==""||
                            !q.ownsStandardImport(site.source.Type,o.stock)||!o.owns(p,site.source.Type,o.stock)||
                            !types.Identical(site.signature.Params().At(0).Type(),types.Typ[types.String])||
                            !types.Identical(site.signature.Results().At(0).Type(),types.Typ[types.String]){
                            t.Fatal("different exact ordinary quote source/physical ownership")
                        }
                        observed[site.origin.Name()]++
                    }
                }
                if observed["Quote"]!=fixture.quote||observed["QuoteToASCII"]!=fixture.ascii{
                    t.Fatal("different actual operation roster",observed)
                }
                if err:=o.revalidate();err!=nil{t.Fatal("actual checked quote source revalidation",err)}
                if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary quote source emission",err)}
                rust:=string(p.Compiler.files["src/go/quoteprobe.rs"])
                renderer:=p.Compiler.files["src/go_fmt_scalar.rs"]
                asciiAsset:=p.Compiler.files["src/go_strconv_quote_ascii.rs"]
                if len(rust)==0||strings.Count(rust,"crate::go_fmt_scalar::strconv_quote(")!=fixture.quote||
                    strings.Count(rust,"crate::go_strconv_quote_ascii::quote_to_ascii(")!=fixture.ascii||
                    len(renderer)!=83176||typedIRManualDigest(renderer)!=typedIRDirectUnsignedPrintfRuntimeBefore||
                    (len(asciiAsset)>0)!=(fixture.ascii>0)||
                    (fixture.ascii>0&&string(asciiAsset)!=string(typedIRQuoteASCIIRust))||
                    len(p.Compiler.files["go2rust-manifest.json"])==0{
                    t.Fatal("missing actual direct checked quote counterpart")
                }
                t.Logf("ACTUAL_ORDINARY_STRCONV_QUOTE_SOURCE=%s/%s Quote=%d QuoteToASCII=%d; no native or linked Rust",fixture.name,layout.name,observed["Quote"],observed["QuoteToASCII"])
            })
        }
    }
}
