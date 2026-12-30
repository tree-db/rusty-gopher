package compiler

import (
    "strings"
    "testing"
)

// Source-only actual owner/site/copy controls. No native or Rust
// application execution in this root.
func TestTypedIRStockStringsSplitAffixActualSource(t *testing.T){
    for _,row:=range []struct{name,source string;split,prefix,suffix bool}{
        {"split-only",`package main
import "strings"
func split(a,b string)[]string{return strings.Split(a,b)}
func main(){println(len(split("a:b",":")))}
`,true,false,false},
        {"prefix-only",`package main
import s "strings"
func prefix(a,b string)bool{return s.HasPrefix(a,b)}
func main(){println(prefix("x",""))}
`,false,true,false},
        {"suffix-only",`package main
import "strings"
func suffix(a,b string)bool{return strings.HasSuffix(a,b)}
func main(){println(suffix("x","x"))}
`,false,false,true},
        {"all-direct",`package main
import "strings"
func split(a,b string)[]string{return strings.Split(a,b)}
func prefix(a,b string)bool{return strings.HasPrefix(a,b)}
func suffix(a,b string)bool{return strings.HasSuffix(a,b)}
func main(){
 println(len(split("a:b",":")),prefix("abc","a"),suffix("abc","c"))
 println(strings.Index("abc","b"),len(strings.SplitN("a:b",":",-1)))
}
`,true,true,true},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,row.source)
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary strings Split/affix source",err)}
            s:=stock.stringIndex
            if s.source==nil||!s.sealed||s.source.split!=row.split||s.source.hasPrefix!=row.prefix||s.source.hasSuffix!=row.suffix||
                (s.split!=nil)!=row.split||(s.hasPrefix!=nil)!=row.prefix||(s.hasSuffix!=nil)!=row.suffix||
                len(s.references)!=0||len(s.unrooted)!=0||s.revalidate()!=nil{t.Fatal("different selected direct Split/affix roster")}
            sites,copies:=0,0
            for _,site:=range s.sites{
                if !s.splitAffixOrigin(site.origin){continue}
                sites++
                f:=site.caller
                i:=f.Blocks[site.block].Instrs[site.index]
                if !s.owns(site.source.Type,s.origin.Pkg())||!q.ownsStandardImport(site.source.Type,s.origin.Pkg()){t.Fatal("missing actual existing strings owner")}
                code,handled,err:=s.instruction(irRustEmitter{p:p,fn:f,interfaces:q},i)
                if err!=nil||!handled{t.Fatal("actual direct Split/affix source",err)}
                switch site.origin.Name(){
                case "Split":
                    if !strings.Contains(code,"let __rg_n = -1i64;")||!strings.Contains(code,"crate::go_string_range::raw_rune_width")||
                        !strings.Contains(code,"crate::go_memory::Slice::<Vec<u8>>::make"){t.Fatal("different actual shared SplitN kernel")}
                case "HasPrefix":if !strings.Contains(code,".starts_with("){t.Fatal("different raw prefix operation")}
                case "HasSuffix":if !strings.Contains(code,".ends_with("){t.Fatal("different raw suffix operation")}
                }
                if len(i.Inputs)!=2||i.Inputs[0]==i.Inputs[1]{t.Fatal("different actual distinct physical sampled operands")}
                altered:=i
                altered.Inputs=append([]IRValueID(nil),i.Inputs...)
                altered.Inputs[0],altered.Inputs[1]=altered.Inputs[1],altered.Inputs[0]
                f.Blocks[site.block].Instrs[site.index]=altered
                ordinary:=verifyTypedIR(p)
                _,err=s.checkedSite(f,site.block,site.index)
                f.Blocks[site.block].Instrs[site.index]=i
                if ordinary!=nil||err==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different same-type ordered operand source",ordinary,err)}
                copies++
            }
            want:=0
            for _,used:=range []bool{row.split,row.prefix,row.suffix}{if used{want++}}
            if sites!=want||copies!=want{t.Fatal("different actual direct/copy owner site roster",sites,copies)}
            if row.split{
                inv:=s.source.splitUTF8Inventory
                s.source.splitUTF8Inventory.profile=nil
                if s.owns(s.sites[0].source.Type,s.origin.Pkg()){t.Fatal("Split owner omitted actual UTF8 source")}
                s.source.splitUTF8Inventory=inv
            }
            if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary Split/affix source emission",err)}
        })
    }
}

func TestTypedIRStockStringsSplitAffixAdjacentSource(t *testing.T){
    for _,row:=range []string{
        `package main
import "strings"
func main(){f:=strings.Split;println(len(f("a",":")))}
`,
        `package main
import "strings"
func main(){f:=strings.HasPrefix;println(f("abc","a"))}
`,
        `package main
import "strings"
func main(){f:=strings.HasSuffix;println(f("abc","c"))}
`,
        `package main
import "strings"
func dormant(a,b string)bool{return strings.HasPrefix(a,b)}
func main(){println(strings.HasPrefix("abc","a"))}
`,
        `package main
import "strings"
func main(){println(strings.HasSuffix("abc","c"),strings.ToLower("AB"))}
`,
        `package main
import "strings"
func main(){println(strings.HasPrefix("abc","a"),strings.Contains("abc","b"))}
`,
    }{
        p:=typedIRStringIndexTestProgram(t,row)
        _,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil||s!=nil{t.Fatal("unproved broader Split/affix source accepted")}
    }
}

// Actual Go native and Go-free Rust D/R parity is a separate gate.
// Includes raw malformed bytes, empty separators and output, matching
// byte fragments of a Unicode rune, fresh backing/alias, call order,
// and previously supported SplitN/Index using the same existing owner.
func TestTypedIRStockStringsSplitAffixProductionParity(t *testing.T){
 const source=`package main
import "strings"
func split(s,sep string)[]string{return strings.Split(s,sep)}
func row(label,s,sep string,want []string){
 got:=split(s,sep)
 same:=len(got)==len(want)
 if same{for i:=0;i<len(got);i++{if got[i]!=want[i]{same=false}}}
 println(label,got==nil,len(got),cap(got),same)
}
var sampled int
func value(n int,s string)string{sampled=sampled*10+n;return s}
func main(){
 row("both-empty","","",[]string{})
 row("empty-input","",":",[]string{""})
 row("non-overlap","aaaa","aa",[]string{"","",""})
 row("inside-rune","界\xff","\x95",[]string{"\xe7","\x8c\xff"})
 row("malformed","\xe2\x82x","",[]string{"\xe2","\x82","x"})
 row("unicode-nul","雪\xff\x00","",[]string{"雪","\xff","\x00"})
 row("boundary",":x:",":",[]string{"","x",""})
 a:=split("a:b",":")
 alias:=a
 fresh:=split("a:b",":")
 a[0]="changed"
 growth:=append(a,"extra")
 growth[0]="new"
 println("fresh",alias[0],fresh[0],growth[0],len(growth),cap(a))
 got:=strings.Split(value(1,"a|b"),value(2,"|"))
 println("sampled",got[0],got[1],sampled)
 strings.Split(value(3,"discard"),value(4,""))
 println("discarded",sampled)
 println("mixed-old",strings.Index("a:b",":"),len(strings.SplitN("a:b",":",-1)))
}
`
 const expected=`both-empty false 0 0 true
empty-input false 1 1 true
non-overlap false 3 3 true
inside-rune false 2 2 true
malformed false 3 3 true
unicode-nul false 3 3 true
boundary false 3 3 true
fresh changed a new 3 2
sampled a b 12
discarded 1234
mixed-old 1 2
`
 typedIRNumericProductionParityExactHeapSourceFirst(t,"example.invalid/ordinary-stock-strings-split-parity",func(*testing.T)string{return source},"",expected)
}

func TestTypedIRStockStringsAffixProductionParity(t *testing.T){
 const source=`package main
import s "strings"
func affix(label,text,part string){
 println(label,s.HasPrefix(text,part),s.HasSuffix(text,part))
}
var sampled int
func value(n int,s string)string{sampled=sampled*10+n;return s}
func main(){
 affix("both-empty","","")
 affix("empty-affix","abc","")
 affix("empty-text","","x")
 affix("exact","a\xff\x00","a\xff\x00")
 affix("overlong","ab","abc")
 affix("unicode-prefix","雪\xff\x00","\xe9")
 affix("unicode-suffix","雪","\xaa")
 affix("raw-prefix","\xff\x00a","\xff\x00")
 affix("raw-suffix","a\xff\x00","\xff\x00")
 affix("middle","abc","b")
 println("sampled",s.HasPrefix(value(1,"abc"),value(2,"a")),s.HasSuffix(value(3,"abc"),value(4,"c")),sampled)
 s.HasSuffix(value(5,"unused"),value(6,"x"))
 println("discarded",sampled)
}
`
 const expected=`both-empty true true
empty-affix true true
empty-text false false
exact true true
overlong false false
unicode-prefix true false
unicode-suffix false true
raw-prefix true false
raw-suffix false true
middle false false
sampled true true 1234
discarded 123456
`
 typedIRNumericProductionParityExactHeapSourceFirst(t,"example.invalid/ordinary-stock-strings-affix-parity",func(*testing.T)string{return source},"",expected)
}

// This copied route marker is only an adjacent discovery refusal. It is
// not a capsule manifest, selected stock owner, or a capsule grant. The
// actual ordinary checked graph and its three physical direct calls are
// unchanged, then restored. Explicit capsule operations are independently
// prepared by the existing byte lexical transaction, not this discovery.
func TestTypedIRStockStringsSplitAffixDiscoveryScope(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,`package main
import "strings"
func main(){println(len(strings.Split("a:b",":")),strings.HasPrefix("abc","a"),strings.HasSuffix("abc","c"))}
`)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||q.familyBindings==nil||stock==nil||stock.stringIndex==nil||
        p.dependencyCapsuleInput!=nil||!typedIRMathPureOrdinaryCommand(p,p.StockProfile){t.Fatal("missing actual ordinary Split/affix graph",err)}
    original:=stock.stringIndex
    sites:=map[string]int{}
    for _,site:=range original.sites{
        if !original.splitAffixOrigin(site.origin){t.Fatal("not actual direct Split/affix call")}
        sites[site.origin.Name()]++
    }
    if len(sites)!=3||sites["Split"]!=1||sites["HasPrefix"]!=1||sites["HasSuffix"]!=1||original.revalidate()!=nil{
        t.Fatal("different original ordinary physical operation scope",sites)
    }
    // A copied excluded route is not enough to authorize any capsule.
    // It must leave these operations unclaimed by the ordinary owner,
    // in both discovery and final preparation, just as before the new
    // cases were introduced.
    prior:=p.dependencyCapsuleInput
    p.dependencyCapsuleInput=&typedIRDependencyCapsuleInput{}
    if typedIRMathPureOrdinaryCommand(p,p.StockProfile)||typedIRMathPureOrdinaryUnit(p,p.StockProfile){t.Fatal("copied excluded route accepted as ordinary")}
    for _,discovery:=range []bool{true,false}{
        found,e:=prepareTypedIRStringIndexProvider(q,q.familyBindings,discovery)
        if e!=nil||found!=nil{t.Fatal("ordinary discovery stole excluded direct Split/affix operations",discovery,e)}
    }
    p.dependencyCapsuleInput=prior
    if !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||original.revalidate()!=nil||verifyTypedIR(p)!=nil{
        t.Fatal("different restored actual ordinary Split/affix graph")
    }
}
