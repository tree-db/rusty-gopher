package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// The actual source loader invokes a separate Go executable. Bind it
// and its effective settings to the same pinned SDK as the test binary.
func typedIRMathPureTestProfile(t *testing.T){
    t.Helper()
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("selected evidence is pinned to Go1.26.3 linux/amd64")}
    t.Setenv("PATH",filepath.Join(runtime.GOROOT(),"bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
    for key,value:=range map[string]string{
        "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
        "GOFLAGS":"","GOEXPERIMENT":"","GOCOMPILEDEBUG":"",
    }{t.Setenv(key,value)}
}
func typedIRMathPureTestProgram(t *testing.T,source string)(*IRProgram,string,*types.Package){
    t.Helper()
    dir:=t.TempDir()
    if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.invalid/math-source-evidence\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||os.Getenv("GOCOMPILEDEBUG")!=""||p.GoSizes==nil||p.IntBits!=64{
        t.Fatal("different actual stock profile")
    }
    if p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Uint])!=8{t.Fatal("different actual checked int/uint width")}
    var actual *types.Package
    for _,dep:=range p.SourcePackage(1).Type.Imports(){if dep.Path()=="math"{actual=dep}}
    if actual==nil||!p.StockPaths["math"]{t.Fatal("missing actual source import")}
    return p,dir,actual
}

func TestTypedIRMathPureSelectedSourceEvidence(t *testing.T){
    typedIRMathPureTestProfile(t)
    const source=`package main
import "math"
func observe(v float64,w float32,k int){
    println(math.Float64bits(v),math.Float32bits(w),math.Float64frombits(0xfff0000000000011),math.Float32frombits(0x80000000))
    println(math.IsNaN(v),math.IsInf(v,k),math.Inf(k),math.NaN(),math.Abs(v),math.Copysign(v,-1.0),math.Signbit(v))
}
func main(){observe(0.25,-0.5,-1)}
`
    p,_,actual:=typedIRMathPureTestProgram(t,source)
    receipt,err:=authenticateTypedIRMathPureSource(p,actual)
    if err!=nil||receipt==nil||receipt.program!=p||receipt.profile!=p.StockProfile||receipt.stock!=actual{t.Fatal("different selected source/effect proof",err)}
    // Retain the independent selected Go/compiled/asm census as a
    // direct test assertion, while using the production verifier for
    // the exact SHA, source-check, init-effect and pure-root closure.
    counts:=map[string][2]int{"math":{53,5},"internal/cpu":{4,2},"math/bits":{3,0}}
    for _,r:=range receipt.selections{
        want,ok:=counts[r.path]
        count:=func(s string)int{if s==""{return 0};return len(strings.Split(s,"\x00"))}
        if !ok||count(r.goOrder)!=want[0]||count(r.compiledOrder)!=want[0]||count(r.asmOrder)!=want[1]{t.Fatal("different actual selected source census",r.path,want)}
        delete(counts,r.path)
    }
    if len(counts)!=0{t.Fatal("missing exact selected dependency census",counts)}
    _,err=authenticateTypedIRMathPureSource(p,types.NewPackage("math","math"))
    if err==nil{t.Fatal("different fabricated package identity admitted")}
}
func typedIRMathPureTestLower(t *testing.T,p *IRProgram){
    t.Helper()
    roots:=[]typedIRRoot{}
    for _,test:=range p.TestRoots{roots=append(roots,typedIRRoot{Func:test.Object})}
    binding,err:=prepareTypedIRReachableFunctions(p,roots...)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,binding);err!=nil{t.Fatal(err)}
    if len(p.TestRoots)!=0{if err=bindTypedIRTestRoots(p,binding);err!=nil{t.Fatal(err)}}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
}

func TestTypedIRMathPureActualDirectCallsAndSourceEmission(t *testing.T){
    typedIRMathPureTestProfile(t)
    const source=`package main
import "math"
type Measurement float64
func valueBits[T ~float64](value T) uint64 { return math.Float64bits(float64(value)) }
func row(bits uint64,narrow uint32,k int){
    x:=math.Float64frombits(bits)
    y:=math.Float32frombits(narrow)
    println(math.Float64bits(x),math.Float32bits(y),math.IsNaN(x),math.IsInf(x,k),math.Signbit(x))
    println(math.Float64bits(math.Abs(x)),math.Float64bits(math.Copysign(x,math.Inf(k))),math.Float64bits(math.NaN()))
    println(valueBits(Measurement(x)))
    println(math.Float64bits(math.Sqrt(x)),math.Float64bits(math.Round(x)))
    println(math.Float64bits(math.Nextafter(x, -1)),math.Float32bits(math.Nextafter32(y, -1)))
    println(math.Float64bits(math.Min(x, 1.25)),math.Float64bits(math.Max(x, -1.25)))
    println(math.Float64bits(math.Logb(x)),math.Ilogb(x))
    println(math.Float64bits(math.Ldexp(x,k)),math.Float64bits(math.Mod(x,-1.25)))
    math.Abs(x)
}
func main(){row(0xfff8000000000042,0x80000000,-3); println(math.Float64bits(math.RoundToEven(2.5))); println(math.Float64bits(math.Log2(3.0)))}
`
    p,dir,actual:=typedIRMathPureTestProgram(t,source)
    typedIRMathPureTestLower(t,p)
    if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){t.Fatal("actual bound ordinary command lost") }
    q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
    if err!=nil||q.stock!=actual||!q.ownsStandardImport(p.SourcePackage(1).Type,actual){t.Fatal("different actual direct stock owner",err)}
    seen:=map[string]int{}
    discarded:=0
    for _,f:=range p.Functions{
        e:=irRustEmitter{p:p,fn:f}
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                obj:=q.symbol(i.Symbol)
                if obj==nil||obj.Pkg()!=actual{continue}
                op,err:=q.checkCall(f,i)
                if err!=nil||obj.Name()!=op.name{t.Fatal("different checked pure call",obj,err)}
                got,handled,err:=q.instruction(e,i)
                if !handled||err!=nil||got==""{t.Fatal("missing canonical pure call emission",obj,err)}
                if strings.Contains(got,"unsafe"){t.Fatal("unexpected unsafe Rust mapping",obj,got)}
                seen[obj.Name()]++
                if len(i.Results)==0{discarded++}
                wrong:=i
                wrong.Op=IRFuncRef
                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("retained pure math callable admitted")}
                wrong=i
                wrong.Inputs=append(append([]IRValueID(nil),i.Inputs...),IRValueID(0))
                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("wrong pure math argument arity admitted")}
                wrong=i;wrong.Results=append(append([]IRValueID(nil),i.Results...),IRValueID(0),IRValueID(0))
                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("wrong pure math result arity admitted")}
            }
        }
    }
    for name:=range typedIRMathPureRootNames(){if seen[name]==0{t.Fatal("missing actual checked API use",name)}}
    if len(seen)!=23||discarded!=1{t.Fatal("different checked direct-call census",seen,discarded)}
    if err=q.revalidate();err!=nil{t.Fatal("final exact source receipt",err)}
    // Actual full production CLI/registry emission (not a runtime run).
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatalf("actual pure Math production source emission: %d",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    emitted:=string(raw)
    for _,want:=range []string{".to_bits()","f32::from_bits(","f64::from_bits(","0x7ff8000000000001u64","0x7fffffffffffffffu64","0x8000000000000000u64",".sqrt()",".round()",".round_ties_even()","0x0008000000000000u64","0xfff8000000000000u64","0x4330000000000000u64","0x3fe0000000000000u64",".next_up()",".next_down()","0x7fc00000u32",".min(",".max(","__rg_xbits & __rg_ybits","__rg_xbits | __rg_ybits",".leading_zeros()","-1011i64","-2147483648i64","2147483647i64",".wrapping_add(-52i64)",".wrapping_add(53i64)","-1075i64","-1022i64","9007199254740992.0f64","% f64::from_bits(__rg_yabs)","__rg_yabs == 0","__rg_yabs > 0x7ff0000000000000u64","__rg_frac <= f64::from_bits(0x3fe6a09e667f3bcdu64)","__rg_log * f64::from_bits(0x3ff71547652b82feu64)","__rg_s4 * f64::from_bits(0x3fc2f112df3e5244u64)"}{
        if !strings.Contains(emitted,want){t.Fatalf("actual pure math Rust lacks %q",want)}
    }
    if strings.Contains(emitted,"unsafe"){t.Fatal("actual mapped Go counterpart contains unexpected unsafe")}
}

func TestTypedIRMathPureRejectsUnknownAndImportOnlyOwnership(t *testing.T){
    typedIRMathPureTestProfile(t)
    p,_,_:=typedIRMathPureTestProgram(t,`package main
import "math"
func main(){println(math.Floor(4.25))}
`)
    typedIRMathPureTestLower(t,p)
    if _,err:=prepareTypedIRMathPureProvider(p,p.StockProfile);err==nil{t.Fatal("unknown Math API admitted")}
    p,_,_=typedIRMathPureTestProgram(t,`package main
import "math"
func main(){f,e:=math.Frexp(1.25);println(f,e)}
`)
    typedIRMathPureTestLower(t,p)
    if _,err:=prepareTypedIRMathPureProvider(p,p.StockProfile);err==nil{t.Fatal("transitive-only Frexp source acquired external operation authority")}
    p,_,actual:=typedIRMathPureTestProgram(t,`package main
import "math"
func main(){println(math.Pi)}
`)
    typedIRMathPureTestLower(t,p)
    q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
    if err!=nil||q.stock!=actual||q.receipt!=nil||q.ownsStandardImport(p.SourcePackage(1).Type,actual){t.Fatal("import-only Math startup ownership admitted",err)}
}

func TestTypedIRMathPureNoSelectedStockIsInert(t *testing.T){
    // The real registry may prepare a provider during unrelated source
    // diagnostics. No selected Math import means no additional owner or
    // package-row requirement, even for this neutral diagnostic shape.
    p:=&IRProgram{Packages:make([]IRPackage,2)}
    q,err:=prepareTypedIRMathPureProvider(p,nil)
    if err!=nil||q==nil||q.program!=p||q.stock!=nil||q.receipt!=nil||len(q.owners)!=0{t.Fatal("no-Math source path was affected",err)}
}

func TestTypedIRMathPureRequiresOrdinaryCommandOrCheckedUnit(t *testing.T){
    typedIRMathPureTestProfile(t)
    library,_,_:=typedIRMathPureTestProgram(t,`package library
import "math"
func Bits(value float64)uint64{return math.Float64bits(value)}
`)
    if library.Entry!=0{t.Fatal("actual non-command library acquired an entry")}
    typedIRMathPureTestLower(t,library)
    checkRefusal:=func(program *IRProgram){
        t.Helper()
        // Verify a real selected direct Math call is present, rather
        // than passing because the adjacent body was never reached.
        count:=0
        for _,f:=range program.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
            if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(program.Symbols){
                obj:=program.Symbols[i.Symbol].Object
                if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="math"&&obj.Name()=="Float64bits"{count++}
            }
        }}}
        if count!=1||typedIRMathPureOrdinaryCommand(program,program.StockProfile){t.Fatal("different actual adjacent source/body profile",count)}
        if _,err:=prepareTypedIRMathPureProvider(program,program.StockProfile);err==nil||!strings.Contains(err.Error(),"ordinary checked stock command profile"){
            t.Fatal("non-command or loaded testing profile acquired pure Math startup ownership",err)
        }
    }
    checkRefusal(library)
    dir:=t.TempDir()
    for name,text:=range map[string]string{
        "go.mod":"module example.invalid/math-tests-only\n\ngo 1.23\n",
        "main.go":"package main\nfunc main(){}\n",
        "main_test.go":"package main\nimport (\"testing\"; \"math\")\nfunc TestBits(t *testing.T){println(math.Float64bits(1.25))}\n",
    }{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(text),0600);err!=nil{t.Fatal(err)}
    }
    unit,err:=loadTypedIR(dir,".","unit")
    if err!=nil{t.Fatal(err)}
    if unit.Entry!=0||len(unit.TestRoots)!=1||unit.TestingGoVersion==""||len(unit.TestingProfile)==0{t.Fatalf("different actual loaded testing profile: entry %d, roots %d, version %q, receipt bytes %d",unit.Entry,len(unit.TestRoots),unit.TestingGoVersion,len(unit.TestingProfile))}
    // The source registry initially interns main as well as the
    // original Test; the reachable physical graph only selects the
    // Test. The actual ordinal must be rejoined after that rebuild and
    // before any stock provider observes the Test root.
    stale:=unit.TestRoots[0].Symbol
    bindings,err:=prepareTypedIRReachableFunctions(unit,typedIRRoot{Func:unit.TestRoots[0].Object})
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(unit,bindings);err!=nil{t.Fatal(err)}
    id,ok:=bindings.Graph.concreteOrigin(unit.TestRoots[0].Object,nil)
    if !ok{t.Fatal("missing actual reachable original unit instance")}
    bound,err:=bindings.FunctionSymbol(id)
    if err!=nil||bound==0||bound==stale||unit.TestRoots[0].Symbol!=stale{t.Fatal("different actual pre-reconstruction and concrete Test root ordinals",stale,bound,err)}
    if _,err=prepareTypedIRMathPureProvider(unit,unit.StockProfile);err==nil||!strings.Contains(err.Error(),"testing.Short lacks an actual bound Test root"){
        t.Fatal("unbound original unit source ordinal acquired math startup ownership",err)
    }
    if err=bindTypedIRTestRoots(unit,bindings);err!=nil{t.Fatal(err)}
    if unit.TestRoots[0].Symbol!=bound{t.Fatal("different actual current concrete Test root")}
    if err=verifyTypedIR(unit);err!=nil{t.Fatal(err)}
    if typedIRMathPureOrdinaryCommand(unit,unit.StockProfile){t.Fatal("actual unit acquired shared command authority")}
    q,err:=prepareTypedIRMathPureProvider(unit,unit.StockProfile)
    if err!=nil||q==nil||q.unitReach==nil||!q.unitReach[unit.TestRoots[0].Symbol]||
        !q.ownsStandardImport(unit.SourcePackage(unit.TestRoots[0].Package).Type,q.stock){
        t.Fatal("actual original Test did not acquire the new math-only unit receipt",err)
    }
    if err=q.revalidate();err!=nil{t.Fatal("actual checked final math unit receipt",err)}
    original:=unit.TestingProfile
    unit.TestingProfile=append([]byte(nil),original...)
    unit.TestingProfile[0]^=1
    if _,err=prepareTypedIRMathPureProvider(unit,unit.StockProfile);err==nil||!strings.Contains(err.Error(),"different actual pure math testing source receipt"){
        t.Fatal("copied damaged actual testing profile admitted",err)
    }
    if err=q.revalidate();err==nil{t.Fatal("stale prepared unit receipt survived changed testing profile")}
    unit.TestingProfile=original
    tests:=unit.TestRoots
    unit.TestRoots=nil
    checkRefusal(unit)
    if err=q.revalidate();err==nil{t.Fatal("stale prepared unit receipt survived lost roots")}
    unit.TestRoots=tests
    originalName:=unit.TestRoots[0].Name
    unit.TestRoots[0].Name="TestUnbound"
    if _,err=prepareTypedIRMathPureProvider(unit,unit.StockProfile);err==nil||!strings.Contains(err.Error(),"different actual pure math original Test root"){
        t.Fatal("copied unbound Test root identity admitted",err)
    }
    unit.TestRoots[0].Name=originalName
    if err=q.revalidate();err!=nil{t.Fatal("restored exact unit receipt",err)}

    // Actual original unit package with a math call during initializer
    // execution. Its mere valid Test root cannot lend post-init authority.
    startupDir:=t.TempDir()
    for name,text:=range map[string]string{
        "go.mod":"module example.invalid/math-startup-unit\n\ngo 1.23\n",
        "main.go":"package checked\nimport \"math\"\nvar value=math.Abs(-1.25)\n",
        "main_test.go":"package checked\nimport \"testing\"\nfunc TestValue(t *testing.T){if value!=1.25{t.Error(\"value\")}}\n",
    }{
        if err=os.WriteFile(filepath.Join(startupDir,name),[]byte(text),0600);err!=nil{t.Fatal(err)}
    }
    startup,err:=loadTypedIR(startupDir,".","unit")
    if err!=nil{t.Fatal(err)}
    typedIRMathPureTestLower(t,startup)
    if _,err=prepareTypedIRMathPureProvider(startup,startup.StockProfile);err==nil||!(strings.Contains(err.Error(),"pure math unit startup graph")||strings.Contains(err.Error(),"post-initialization Test reachability")){
        t.Fatal("actual initializer math call acquired unit-only post-init ownership",err)
    }
}

func TestTypedIRMathPureLdexpFalseWrapperRejectsOtherBranches(t *testing.T){
    const source=`package neutral
const haveArchLdexp = false
func archLdexp(x float64,e int)float64{return x}
func ldexp(x float64,e int)float64{return x}
func alternate(x float64,e int)float64{return x}
func Ldexp(x float64,e int)float64{
    if haveArchLdexp {return archLdexp(x,e)}
    return ldexp(x,e)
}
`
    for _,tc:=range []struct{name,from,to string;want bool}{
        {"actual_false","","",true},
        {"true_arch","haveArchLdexp = false","haveArchLdexp = true",false},
        {"other_entered","return ldexp(x,e)","return alternate(x,e)",false},
        {"other_unentered","return archLdexp(x,e)","return alternate(x,e)",false},
        {"altered_exponent","return ldexp(x,e)","return ldexp(x,e+1)",false},
        {"earlier_effect","if haveArchLdexp","e = e + 1\n    if haveArchLdexp",false},
    }{
        t.Run(tc.name,func(t *testing.T){
            code:=source
            if tc.from!=""{
                if strings.Count(code,tc.from)!=1{t.Fatal("different synthetic source mutation site")}
                code=strings.Replace(code,tc.from,tc.to,1)
            }
            fs:=token.NewFileSet()
            file,err:=parser.ParseFile(fs,"source.go",code,parser.SkipObjectResolution)
            if err!=nil{t.Fatal(err)}
            info:=typedIRMathPureInfo()
            cfg:=types.Config{}
            pkg,err:=cfg.Check("example.invalid/ldexp-source",fs,[]*ast.File{file},info)
            if err!=nil{t.Fatal(err)}
            var wrapper *ast.FuncDecl
            for _,d:=range file.Decls{
                if f,ok:=d.(*ast.FuncDecl);ok&&f.Name.Name=="Ldexp"{wrapper=f}
            }
            if got:=typedIRMathPureLdexpFalseWrapper(pkg,info,wrapper);got!=tc.want{t.Fatal("different checked selected false wrapper proof",got,tc.want)}
        })
    }
}

func TestTypedIRMathPureModFrexpFalseWrapperSourceBoundaries(t *testing.T){
    const source=`package neutral
const haveArchMod=false
const haveArchFrexp=false
func archMod(x,y float64)float64{return x}
func mod(x,y float64)float64{return x}
func archFrexp(x float64)(float64,int){return x,0}
func frexp(x float64)(float64,int){return x,0}
func Mod(x,y float64)float64{
    if haveArchMod {return archMod(x,y)}
    return mod(x,y)
}
func Frexp(x float64)(float64,int){
    if haveArchFrexp {return archFrexp(x)}
    return frexp(x)
}
`
    for _,tc:=range []struct{name,from,to string;mod,frexp bool}{
        {"both_false","","",true,true},
        {"mod_true","haveArchMod=false","haveArchMod=true",false,true},
        {"frexp_true","haveArchFrexp=false","haveArchFrexp=true",true,false},
        {"mod_wrong_entered","return mod(x,y)","return archMod(x,y)",false,true},
        {"frexp_wrong_arg","return frexp(x)","return frexp(x+1)",true,false},
    }{
        t.Run(tc.name,func(t *testing.T){
            code:=source
            if tc.from!=""{
                if strings.Count(code,tc.from)!=1{t.Fatal("different checked wrapper mutation site")}
                code=strings.Replace(code,tc.from,tc.to,1)
            }
            fs:=token.NewFileSet()
            file,err:=parser.ParseFile(fs,"source.go",code,parser.SkipObjectResolution)
            if err!=nil{t.Fatal(err)}
            info:=typedIRMathPureInfo()
            cfg:=types.Config{}
            pkg,err:=cfg.Check("example.invalid/mod-source-wrapper",fs,[]*ast.File{file},info)
            if err!=nil{t.Fatal(err)}
            wrappers:=map[string]*ast.FuncDecl{}
            for _,d:=range file.Decls{if f,ok:=d.(*ast.FuncDecl);ok{wrappers[f.Name.Name]=f}}
            if got:=typedIRMathPureCheckedFalseWrapper(pkg,info,wrappers["Mod"],"Mod");got!=tc.mod{t.Fatal("different selected Mod source wrapper",got,tc.mod)}
            if got:=typedIRMathPureCheckedFalseWrapper(pkg,info,wrappers["Frexp"],"Frexp");got!=tc.frexp{t.Fatal("different selected Frexp source wrapper",got,tc.frexp)}
        })
    }
}

func TestTypedIRMathPureOriginalUnitStartupSpawnsRefused(t *testing.T){
    typedIRMathPureTestProfile(t)
    // The same math helper is directly Test-reachable. A startup helper
    // launches that actual helper asynchronously, so synchronous reach
    // alone must not establish post-initialization math ownership.
    const fixture=`package checked
import ("math"; "testing")
func shared(){println(math.Abs(-1.25))}
func idle(){}
func stage(){idle()}
func init(){stage()}
func TestValue(t *testing.T){go idle();shared()}
`
    load:=func(source string)*IRProgram{
        t.Helper()
        dir:=t.TempDir()
        for name,text:=range map[string]string{
            "go.mod":"module example.invalid/math-startup-spawn-unit\n\ngo 1.23\n",
            "unit.go":"package checked\n",
            "unit_test.go":source,
        }{
            if err:=os.WriteFile(filepath.Join(dir,name),[]byte(text),0600);err!=nil{t.Fatal(err)}
        }
        p,err:=loadTypedIR(dir,".","unit")
        if err!=nil{t.Fatal(err)}
        typedIRMathPureTestLower(t,p)
        return p
    }
    // The actual source control differs only in one ordinary startup
    // helper body. Its physical IRGo launches shared, not the unrelated
    // ordinary Test-only spawn.
    denied:=load(strings.Replace(fixture,"func stage(){idle()}","func stage(){go shared()}",1))
    deniedTests,deniedStartup,err:=typedIRTestingShortRoots(denied)
    if err!=nil{t.Fatal(err)}
    fromTests,_,err:=typedIRTestingShortReach(denied,deniedTests,false);if err!=nil{t.Fatal(err)}
    fromStartup,unknown,err:=typedIRTestingShortReach(denied,deniedStartup,true);if err!=nil||unknown{t.Fatal("different actual synchronous startup reach",err,unknown)}
    var shared,stage *IRFunction
    for _,f:=range denied.Functions{
        if f.Decl==nil{continue}
        switch f.Decl.Name.Name{case "shared":shared=f;case "stage":stage=f}
    }
    if shared==nil||stage==nil||!fromTests[shared.Symbol]||!fromStartup[stage.Symbol]||fromStartup[shared.Symbol]{t.Fatal("actual asynchronous source is not the independent startup-reach boundary")}
    actualSpawns:=0
    for _,block:=range stage.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op==IRGo&&i.Symbol==shared.Symbol&&i.Instance==shared.Instance{actualSpawns++}
    }}
    if actualSpawns!=1{t.Fatal("different actual startup spawn count",actualSpawns)}
    const refusal="unproved asynchronous invocation in pure math unit startup graph"
    if _,err=prepareTypedIRMathPureProvider(denied,denied.StockProfile);err==nil||!strings.Contains(err.Error(),refusal){t.Fatal("actual startup spawn acquired unit math source ownership",err)}

    // Separate ordinary positive source remains admitted: the same
    // startup helper calls idle synchronously; only the actual Test
    // root has an unrelated spawn. Copy that real checked IRGo shape
    // into the actual startup call coordinate, then restore it.
    p:=load(fixture)
    q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
    if err!=nil||q==nil||q.unitReach==nil{t.Fatal("actual synchronous startup + Test-only spawn did not preserve math scope",err)}
    if err=q.revalidate();err!=nil{t.Fatal("actual baseline unit provider",err)}
    var idle *IRFunction
    stage=nil
    for _,f:=range p.Functions{
        if f.Decl==nil{continue}
        switch f.Decl.Name.Name{case "idle":idle=f;case "stage":stage=f}
    }
    if idle==nil||stage==nil{t.Fatal("missing canonical actual startup helper and target")}
    var call *IRInstr
    var spawn *IRInstr
    for _,f:=range p.Functions{for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
        i:=&f.Blocks[j].Instrs[k]
        if i.Symbol!=idle.Symbol||i.Instance!=idle.Instance{continue}
        if f==stage&&i.Op==IRCall{if call!=nil{t.Fatal("duplicate actual startup call")};call=i}
        if f.Symbol==p.TestRoots[0].Symbol&&i.Op==IRGo{if spawn!=nil{t.Fatal("duplicate actual Test spawn")};spawn=i}
    }}}
    if call==nil||spawn==nil||len(call.Inputs)+len(call.Results)+len(spawn.Inputs)+len(spawn.Results)!=0{t.Fatal("different actual zero-argument call/spawn geometry")}
    old:=*call
    copied:=*spawn
    copied.Span=old.Span
    *call=copied
    defer func(){*call=old}()
    if err=verifyTypedIR(p);err!=nil{t.Fatal("copied actual async IR must retain ordinary typing",err)}
    if _,err=prepareTypedIRMathPureProvider(p,p.StockProfile);err==nil||!strings.Contains(err.Error(),refusal){t.Fatal("copied actual startup spawn admitted",err)}
    if err=q.revalidate();err==nil||!strings.Contains(err.Error(),refusal){t.Fatal("stale prepared math receipt survived copied actual startup spawn",err)}
    *call=old
    if err=verifyTypedIR(p);err!=nil{t.Fatal("restored actual ordinary IR",err)}
    if err=q.revalidate();err!=nil{t.Fatal("restored exact original math unit proof",err)}
}
