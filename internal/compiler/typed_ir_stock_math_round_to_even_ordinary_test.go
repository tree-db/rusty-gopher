package compiler

import (
    "bytes"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// The independent ordinary program exercises the finite half-even
// boundary, signed zero, ordinary positive and negative ties, and
// already-integral values. No nonfinite or error-path execution.
const typedIRMathRoundToEvenProductionProgram = `package main
import "math"
func observe(n uint64) {
    x := math.Float64frombits(n)
    println(n,math.Float64bits(math.RoundToEven(x)))
}
func main(){
    rows:=[...]uint64{
        0,0x8000000000000000,
        0x3fdfffffffffffff,0x3fe0000000000000,0x3fe0000000000001,
        0xbfdfffffffffffff,0xbfe0000000000000,0xbfe0000000000001,
        0x3ff8000000000000,0x4004000000000000,0x400c000000000000,
        0xbff8000000000000,0xc004000000000000,0xc00c000000000000,
        0x4330000000000001,0xc330000000000001,
    }
    for _,n:=range rows{observe(n)}
}
`

func TestTypedIRMathRoundToEvenOrdinarySource(t *testing.T) {
    typedIRMathPureTestProfile(t)
    p,dir,actual:=typedIRMathPureTestProgram(t,typedIRMathRoundToEvenProductionProgram)
    typedIRMathPureTestLower(t,p)
    q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
    if err!=nil||q.stock!=actual||!q.ownsStandardImport(p.SourcePackage(1).Type,actual){t.Fatal("different actual canonical RoundToEven owner",err)}
    count:=0
    for _,f:=range p.Functions{
        e:=irRustEmitter{p:p,fn:f}
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                obj:=q.symbol(i.Symbol)
                if obj==nil||obj.Pkg()!=actual||obj.Name()!="RoundToEven"{continue}
                op,err:=q.checkCall(f,i)
                if err!=nil||op.name!="RoundToEven"{t.Fatal("different actual checked RoundToEven call",err)}
                got,handled,err:=q.instruction(e,i)
                if err!=nil||!handled||!strings.Contains(got,".round_ties_even()")||!strings.Contains(got,"<= 0x3fe0000000000000u64"){t.Fatal("different actual half-even finite mapping",err,got)}
                count++
            }
        }
    }
    if count!=1||q.revalidate()!=nil{t.Fatal("different exact actual RoundToEven ownership census",count)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("ordinary RoundToEven source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil||!strings.Contains(string(raw),".round_ties_even()"){t.Fatal("ordinary generated RoundToEven counterpart",err)}
}

func TestTypedIRMathRoundToEvenOrdinaryProductionParity(t *testing.T){
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",
        source:map[string]string{"go.mod":`module example.invalid/ordinary-math-round-to-even

go 1.26.3
`,"main.go":typedIRMathRoundToEvenProductionProgram},
        packages:map[string]string{"main.go":"example.invalid/ordinary-math-round-to-even"},
        aliases:map[string]string{"example.invalid/ordinary-math-round-to-even":"ordinary_math_round_to_even"},
        expectedStderr:`0 0
9223372036854775808 9223372036854775808
4602678819172646911 0
4602678819172646912 0
4602678819172646913 4607182418800017408
13826050856027422719 9223372036854775808
13826050856027422720 9223372036854775808
13826050856027422721 13830554455654793216
4609434218613702656 4611686018427387904
4612811918334230528 4611686018427387904
4615063718147915776 4616189618054758400
13832806255468478464 13835058055282163712
13836183955189006336 13835058055282163712
13838435755002691584 13839561654909534208
4841369599423283201 4841369599423283201
14064741636278059009 14064741636278059009
`,
        verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
            t.Helper()
            for _,layout:=range []string{plain,readable}{
                raw:=readFile(layout,"src/go/main.rs")
                if bytes.Count(raw,[]byte(".round_ties_even()"))!=1||bytes.Count(raw,[]byte("<= 0x3fe0000000000000u64"))!=1 {t.Fatal("different exact selected ordinary counterpart",layout)}
            }
        },
    })
}
