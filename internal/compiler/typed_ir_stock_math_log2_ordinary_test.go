package compiler

import (
    "bytes"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// These two distinct ordinary Go source programs were measured on the
// pinned Go1.26.3 Linux/amd64 v1 profile. Source tests do not execute either.
const typedIRMathLog2FiniteSource = `package main

import "math"

func main() {
    inputs:=[]uint64{
        0x0000000000000001,0x0000000000000002,0x0000000000000003,
        0x000ffffffffffffe,0x000fffffffffffff,0x0010000000000000,0x0010000000000001,
        0x001fffffffffffff,0x0020000000000000,0x0020000000000001,
        0x3fdfffffffffffff,0x3fe0000000000000,0x3fe0000000000001,
        0x3fe6a09e667f3bcc,0x3fe6a09e667f3bcd,0x3fe6a09e667f3bce,
        0x3feffffffffffffe,0x3fefffffffffffff,0x3ff0000000000000,0x3ff0000000000001,
        0x3ff6a09e667f3bcc,0x3ff6a09e667f3bcd,0x3ff6a09e667f3bce,
        0x3fffffffffffffff,0x4000000000000000,0x4000000000000001,
        0x4008000000000000,0x4014000000000000,0x4024000000000000,
        0x7fdfffffffffffff,0x7fe0000000000000,0x7feffffffffffffe,0x7fefffffffffffff,
    }
    for _, bits:=range inputs {
        x:=math.Float64frombits(bits)
        y:=math.Log2(x)
        println(bits,math.Float64bits(y))
    }
}
`
const typedIRMathLog2IEEESource = `package main

import "math"

func main() {
    inputs := []uint64{
        0x0000000000000000,
        0x8000000000000000,
        0x8000000000000001,
        0x8010000000000000,
        0xbfe0000000000000,
        0xbff0000000000000,
        0xffefffffffffffff,
        0x7ff0000000000000,
        0xfff0000000000000,
        0x7ff8000000000042,
        0xfff8000000000042,
        0x7ff0000000000042,
        0xfff0000000000042,
        0x7fffffffffffffff,
        0xffffffffffffffff,
    }
    for _, bits := range inputs {
        println(bits, math.Float64bits(math.Log2(math.Float64frombits(bits))))
    }
}
`

func typedIRMathLog2AssertSelectedSource(t *testing.T, raw []byte){
    t.Helper()
    for _,marker:=range []string{
        `__rg_abs == 0 { f64::NEG_INFINITY }`,
        `else if (__rg_bits >> 63) != 0 { f64::from_bits(0x7ff8000000000001u64) }`,
        `__rg_bits | 0x0008000000000000u64`,
        `4503599627370496.0f64`, `__rg_adjust = -52i64`,
        `__rg_frac == 0.5f64`, `__rg_frac <= f64::from_bits(0x3fe6a09e667f3bcdu64)`,
        `__rg_s = __rg_f / (2.0f64 + __rg_f)`,
        `__rg_hfsq = (0.5f64 * __rg_f) * __rg_f`,
        `__rg_log = __rg_k * f64::from_bits(0x3fe62e42fee00000u64)`,
        `(__rg_log * f64::from_bits(0x3ff71547652b82feu64)) + (__rg_exp as f64)`,
    }{ if bytes.Count(raw,[]byte(marker))!=1 {t.Fatalf("different exact Log2 source marker: %s",marker)} }
    if bytes.Contains(raw,[]byte(".log2()"))||bytes.Contains(raw,[]byte(".mul_add(")){t.Fatal("unproved host Log2 or fused operation")}
}

func TestTypedIRMathLog2OrdinarySelectedSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    for _,row:=range []struct{name,source string}{{"finite",typedIRMathLog2FiniteSource},{"ieee",typedIRMathLog2IEEESource}}{
        for _,readable:=range []bool{false,true}{
            layout:="default";if readable{layout="readable"}
            t.Run(row.name+"_"+layout,func(t *testing.T){
                p,dir,actual:=typedIRMathPureTestProgram(t,row.source)
                typedIRMathPureTestLower(t,p)
                q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
                if err!=nil||q.stock!=actual||!q.ownsStandardImport(p.SourcePackage(1).Type,actual){t.Fatal("different canonical Log2 owner",err)}
                count:=0
                for _,f:=range p.Functions{
                    if f==nil{continue}
                    e:=irRustEmitter{p:p,fn:f}
                    for _,block:=range f.Blocks{for _,i:=range block.Instrs{
                        obj:=q.symbol(i.Symbol);if obj==nil||obj.Pkg()!=actual||obj.Name()!="Log2"{continue}
                        op,err:=q.checkCall(f,i);if err!=nil||op.name!="Log2"{t.Fatal("different checked canonical Log2 call",err)}
                        got,handled,err:=q.instruction(e,i);if err!=nil||!handled{t.Fatal("missing exact checked Log2 emission",err)}
                        typedIRMathLog2AssertSelectedSource(t,[]byte(got));count++
                    }}
                }
                if count!=1||q.revalidate()!=nil{t.Fatal("different Log2 source ownership census",count)}
                out:=filepath.Join(t.TempDir(),"generated")
                if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("ordinary Log2 source emission",status)}
                raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
                typedIRMathLog2AssertSelectedSource(t,raw)
                if strings.Contains(string(raw),"unsafe"){t.Fatal("unexpected unsafe ordinary Log2 mapping")}
                t.Logf("selected ordinary Log2 %s %s source=1 ordered-polynomial markers",row.name,layout)
            })
        }
    }
}

func TestTypedIRMathLog2TransitiveLogRefused(t *testing.T){
    typedIRMathPureTestProfile(t)
    for _,name:=range []string{"Log","Frexp"}{t.Run(name,func(t *testing.T){
        source:="package main\nimport \"math\"\nfunc main(){println(math.Log(3.0))}\n"
        if name=="Frexp"{source="package main\nimport \"math\"\nfunc main(){x,e:=math.Frexp(3.0);println(x,e)}\n"}
        p,_,_:=typedIRMathPureTestProgram(t,source);typedIRMathPureTestLower(t,p)
        if _,err:=prepareTypedIRMathPureProvider(p,p.StockProfile);err==nil{t.Fatal("transitive selected root acquired provider authority",name)}
        t.Logf("transitive-only %s refused",name)
    })}
}

func TestTypedIRMathLog2SelectedWrapperProof(t *testing.T){
    const source=`package math
const haveArchLog2=false
const haveArchLog=true
func archLog2(x float64)float64{return x}
func log2(x float64)float64{return x}
func archLog(x float64)float64{return x}
func log(x float64)float64{return x}
func Log2(x float64)float64{if haveArchLog2{return archLog2(x)};return log2(x)}
func Log(x float64)float64{if haveArchLog{return archLog(x)};return log(x)}
`
    for _,row:=range []struct{name,old,new string;log2,log bool}{
        {"selected","","",true,true},
        {"different_log2_flag","haveArchLog2=false","haveArchLog2=true",false,true},
        {"different_log_flag","haveArchLog=true","haveArchLog=false",true,false},
        {"different_log2_target","return log2(x)","return archLog2(x)",false,true},
        {"different_log_arg","return archLog(x)","return archLog(x+1)",true,false},
    }{t.Run(row.name,func(t *testing.T){
        code:=source;if row.old!=""{if strings.Count(code,row.old)!=1{t.Fatal("different exact wrapper source mutation")};code=strings.Replace(code,row.old,row.new,1)}
        fs:=token.NewFileSet();f,err:=parser.ParseFile(fs,"source.go",code,parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
        info:=typedIRMathPureInfo();cfg:=types.Config{};pkg,err:=cfg.Check("math",fs,[]*ast.File{f},info);if err!=nil{t.Fatal(err)}
        defs:=map[string]*ast.FuncDecl{};for _,d:=range f.Decls{if fn,ok:=d.(*ast.FuncDecl);ok{defs[fn.Name.Name]=fn}}
        if got:=typedIRMathPureCheckedFalseWrapper(pkg,info,defs["Log2"],"Log2");got!=row.log2{t.Fatal("different Log2 selected wrapper proof",got)}
        if got:=typedIRMathPureCheckedLogWrapper(pkg,info,defs["Log"]);got!=row.log{t.Fatal("different Log selected wrapper proof",got)}
    })}
}
