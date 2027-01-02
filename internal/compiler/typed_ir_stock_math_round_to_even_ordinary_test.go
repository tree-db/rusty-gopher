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

// Separate actual host111 Go1.26.3 default native IEEE observation.
// No trap/override or stress test. The quiet bit depends on the selected
// AMD64 runtime feature; the software body retains raw NaN bits.
const typedIRMathRoundToEvenIEEEProgram = `package main

import "math"

func main() {
 values:=[]uint64{0x7ff0000000000001,0x7ff0123456789abc,0xfff0000000000001,0xfff0123456789abc,0x7ff7ffffffffffff,0xfff7ffffffffffff,0x7ff8000000000001,0xfff8000000000001,0x7ff8123456789abc,0xfff8123456789abc,0x7ff0000000000000,0xfff0000000000000,0x0000000000000000,0x8000000000000000,0x3fe0000000000000,0xbfe0000000000000,0x3ff8000000000000,0xbff8000000000000,0x4004000000000000,0xc004000000000000,0x3fdfffffffffffff,0xbfdfffffffffffff,0x4330000000000000,0xc330000000000000}
 for i,b:=range values {
  v:=math.Float64frombits(b)
  out:=math.RoundToEven(v)
  println(i,b,math.Float64bits(out))
 }
}
`

const typedIRMathRoundToEvenIEEEActualSSE41 = `0 9218868437227405313 9221120237041090561
1 9218888453225749180 9221140253039434428
2 18442240474082181121 18444492273895866369
3 18442260490080524988 18444512289894210236
4 9221120237041090559 9223372036854775807
5 18444492273895866367 18446744073709551615
6 9221120237041090561 9221120237041090561
7 18444492273895866369 18444492273895866369
8 9221140253039434428 9221140253039434428
9 18444512289894210236 18444512289894210236
10 9218868437227405312 9218868437227405312
11 18442240474082181120 18442240474082181120
12 0 0
13 9223372036854775808 9223372036854775808
14 4602678819172646912 0
15 13826050856027422720 9223372036854775808
16 4609434218613702656 4611686018427387904
17 13832806255468478464 13835058055282163712
18 4612811918334230528 4611686018427387904
19 13836183955189006336 13835058055282163712
20 4602678819172646911 0
21 13826050856027422719 9223372036854775808
22 4841369599423283200 4841369599423283200
23 14064741636278059008 14064741636278059008
`
const typedIRMathRoundToEvenIEEESoftwareFallback = `0 9218868437227405313 9218868437227405313
1 9218888453225749180 9218888453225749180
2 18442240474082181121 18442240474082181121
3 18442260490080524988 18442260490080524988
4 9221120237041090559 9221120237041090559
5 18444492273895866367 18444492273895866367
6 9221120237041090561 9221120237041090561
7 18444492273895866369 18444492273895866369
8 9221140253039434428 9221140253039434428
9 18444512289894210236 18444512289894210236
10 9218868437227405312 9218868437227405312
11 18442240474082181120 18442240474082181120
12 0 0
13 9223372036854775808 9223372036854775808
14 4602678819172646912 0
15 13826050856027422720 9223372036854775808
16 4609434218613702656 4611686018427387904
17 13832806255468478464 13835058055282163712
18 4612811918334230528 4611686018427387904
19 13836183955189006336 13835058055282163712
20 4602678819172646911 0
21 13826050856027422719 9223372036854775808
22 4841369599423283200 4841369599423283200
23 14064741636278059008 14064741636278059008
`

func typedIRMathRoundToEvenIEEEAssertSource(t *testing.T, raw []byte) {
    t.Helper()
    for _,marker:=range []string{
        `__rg_abs > 0x7ff0000000000000u64`,
        `#[cfg(all(target_arch = "x86_64", target_os = "linux"))]`,
        `std::is_x86_feature_detected!("sse4.1")`,
        `#[cfg(not(all(target_arch = "x86_64", target_os = "linux")))] let __rg_sse41 = false`,
        `f64::from_bits(if __rg_sse41 { __rg_bits | 0x0008000000000000u64 } else { __rg_bits })`,
        `else if __rg_abs >= 0x4330000000000000u64 { f64::from_bits(__rg_bits) }`,
        `<= 0x3fe0000000000000u64`,
        `.round_ties_even()`,
    } {
        if bytes.Count(raw,[]byte(marker))!=1 { t.Fatalf("different exact ordinary IEEE RoundToEven source marker %q",marker) }
    }
}

func TestTypedIRMathRoundToEvenIEEEOrdinarySource(t *testing.T) {
    typedIRMathPureTestProfile(t)
    p,dir,actual:=typedIRMathPureTestProgram(t,typedIRMathRoundToEvenIEEEProgram)
    typedIRMathPureTestLower(t,p)
    q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
    if err!=nil||q.stock!=actual||!q.ownsStandardImport(p.SourcePackage(1).Type,actual){t.Fatal("different canonical IEEE RoundToEven owner",err)}
    count:=0
    for _,f:=range p.Functions{
        e:=irRustEmitter{p:p,fn:f}
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                obj:=q.symbol(i.Symbol)
                if obj==nil||obj.Pkg()!=actual||obj.Name()!="RoundToEven"{continue}
                op,err:=q.checkCall(f,i)
                if err!=nil||op.name!="RoundToEven"{t.Fatal("different actual canonical IEEE RoundToEven call",err)}
                got,handled,err:=q.instruction(e,i)
                if err!=nil||!handled{t.Fatal("different actual IEEE RoundToEven mapping",err)}
                typedIRMathRoundToEvenIEEEAssertSource(t,[]byte(got))
                count++
            }
        }
    }
    if count!=1||q.revalidate()!=nil{t.Fatal("different exact actual IEEE owner census",count)}
    for _,layout:=range []string{"default","readable"}{
        t.Run(layout,func(t *testing.T){
            out:=filepath.Join(t.TempDir(),"generated")
            readable:=layout=="readable"
            if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("ordinary IEEE RoundToEven source emission",status)}
            raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
            if err!=nil{t.Fatal(err)}
            typedIRMathRoundToEvenIEEEAssertSource(t,raw)
        })
    }
}

// Native and Rust run with an explicit environment, no GODEBUG
// feature override. Match the default selected CPU feature state;
// fallback expectations derive from the pinned Go software body.
func TestTypedIRMathRoundToEvenIEEEOrdinaryProductionParity(t *testing.T) {
    const module="example.invalid/round-even-ieee"
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",
        source:map[string]string{"go.mod":`module example.invalid/round-even-ieee

go 1.26.3
`,"main.go":typedIRMathRoundToEvenIEEEProgram},
        packages:map[string]string{"main.go":module},
        aliases:map[string]string{module:"round_even_ieee"},
        expectedStderrAlternatives:[2]string{typedIRMathRoundToEvenIEEESoftwareFallback,typedIRMathRoundToEvenIEEEActualSSE41},
        verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
            t.Helper()
            for _,layout:=range []string{plain,readable}{
                typedIRMathRoundToEvenIEEEAssertSource(t,readFile(layout,"src/go/main.rs"))
            }
        },
    })
}


// Pure test-only contract checks: no native or generated target invocation.
func TestTypedIRMathRoundToEvenIEEEExactNativeGoldenSelection(t *testing.T) {
    alternatives:=[2]string{typedIRMathRoundToEvenIEEESoftwareFallback,typedIRMathRoundToEvenIEEEActualSSE41}
    fixture:=typedIRReadableNamingParityFixture{expectedStderrAlternatives:alternatives}
    if !fixture.nativeStderrContractValid()||!fixture.matchesNativeStderr(alternatives[0])||!fixture.matchesNativeStderr(alternatives[1])||fixture.matchesNativeStderr(alternatives[0]+"\n")||fixture.matchesNativeStderr(""){t.Fatal("different complete two-golden contract")}
    single:=typedIRReadableNamingParityFixture{expectedStderr:alternatives[0]}
    if !single.nativeStderrContractValid()||!single.matchesNativeStderr(alternatives[0])||single.matchesNativeStderr(alternatives[1]){t.Fatal("different unchanged single golden contract")}
    empty:=typedIRReadableNamingParityFixture{}
    if !empty.nativeStderrContractValid()||!empty.matchesNativeStderr("")||empty.matchesNativeStderr(alternatives[0]){t.Fatal("different unchanged empty golden contract")}
    invalid:=[]typedIRReadableNamingParityFixture{
        {expectedStderr:alternatives[0],expectedStderrAlternatives:alternatives},
        {expectedStderrAlternatives:[2]string{alternatives[0],alternatives[0]}},
        {expectedStderrAlternatives:[2]string{alternatives[0],""}},
        {expectedStderrAlternatives:alternatives,expectedExit:2},
        {expectedStderrAlternatives:alternatives,retainedNative:&typedIRReadableRetainedNativeObservation{}},
        {expectedStderrAlternatives:alternatives,expectedSourceRefusal:&typedIRReadableNamingSourceRefusal{}},
        {expectedStderrAlternatives:alternatives,canonicalRecover:true},
        {expectedStderrAlternatives:alternatives,canonicalStockFmt:true},
        {expectedStderrAlternatives:alternatives,canonicalStockIterStartup:true},
        {expectedStderrAlternatives:alternatives,canonicalNativeNoInline:true},
    }
    for i,fixture:=range invalid{if fixture.nativeStderrContractValid()||fixture.matchesNativeStderr(alternatives[0]){t.Fatal("invalid exact native golden contract admitted",i)}}
}
