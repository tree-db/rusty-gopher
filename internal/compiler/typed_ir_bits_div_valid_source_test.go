package compiler

import (
    "bytes"
    "fmt"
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

// Two actual ordinary valid calls: exact typed constants, and the direct
// true branch of an immutable checked formal comparison. The caller only
// supplies valid ordinary values; these tests never invoke the target.
const typedIRBitsDiv64ValidProgram = `package main
import "math/bits"
func wide(hi,lo,d uint64)(uint64,uint64,bool){
    if hi<d {
        q,r:=bits.Div64(hi,lo,d)
        return q,r,true
    }
    return 0,0,false
}
func main(){
    q,r,ok:=wide(2,9,3)
    a,b:=bits.Div64(1,7,4)
    println(q,r,ok,a,b)
}
`

func typedIRBitsDiv64CheckedProgram(t *testing.T,source string)(*IRProgram,*types.Package,*typedIRBitsSourceProfile,string){
    t.Helper()
    root:=runtime.GOROOT()
    files:=[]string{"bits.go","bits_tables.go","bits_errors.go"}
    profile,err:=authenticateTypedIRBitsSource(runtime.Version(),root,GoPackage{Standard:true,Goroot:true,ImportPath:"math/bits",Dir:filepath.Join(root,"src","math","bits"),GoFiles:files})
    if err!=nil{t.Fatal(err)}
    fs:=token.NewFileSet()
    sizes:=types.SizesFor("gc","amd64")
    var stockFiles []*ast.File
    for _,name:=range files{
        file,err:=parser.ParseFile(fs,filepath.Join(profile.dir,name),nil,parser.SkipObjectResolution)
        if err!=nil{t.Fatal(err)}
        stockFiles=append(stockFiles,file)
    }
    conf:=types.Config{GoVersion:"go1.26",Sizes:sizes,Importer:typedIRBitsTestImport(func(path string)(*types.Package,error){
        if path=="unsafe"{return types.Unsafe,nil}
        return nil,fmt.Errorf("unexpected stock dependency %q",path)
    })}
    stock,err:=conf.Check("math/bits",fs,stockFiles,nil)
    if err!=nil{t.Fatal(err)}
    conf.Importer=typedIRBitsTestImport(func(path string)(*types.Package,error){
        if path=="math/bits"{return stock,nil}
        return nil,fmt.Errorf("unexpected user dependency %q",path)
    })
    dir:=t.TempDir()
    name:=filepath.Join(dir,"main.go")
    if err:=os.WriteFile(name,[]byte(source),0600);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.invalid/div64-valid\n\ngo 1.26.3\n"),0600);err!=nil{t.Fatal(err)}
    file,err:=parser.ParseFile(fs,name,source,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    info:=&types.Info{
        Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
        Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},
        Implicits:map[ast.Node]types.Object{},Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{},
    }
    pkg,err:=conf.Check("example.invalid/div64-valid",fs,[]*ast.File{file},info)
    if err!=nil{t.Fatal(err)}
    owner:=&Package{GoPackage:GoPackage{ImportPath:pkg.Path(),Name:pkg.Name(),Dir:dir},Type:pkg,Info:info,Files:[]*ast.File{file},State:2}
    compiler:=&Compiler{root:dir,fs:fs,pkgs:map[string]*Package{pkg.Path():owner}}
    p,err:=newTypedIRProgram(compiler,map[*ast.File][]byte{file:[]byte(source)})
    if err!=nil{t.Fatal(err)}
    p.GoSizes=sizes;p.IntBits=64;p.StockPaths=map[string]bool{"math/bits":true}
    binding,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,binding);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    return p,stock,profile,dir
}

func TestTypedIRBitsDiv64CheckedValidSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("exact ordinary selected stock profile unavailable")}
    p,stock,profile,dir:=typedIRBitsDiv64CheckedProgram(t,typedIRBitsDiv64ValidProgram)
    q,err:=prepareTypedIRBitsProvider(p,profile)
    if err!=nil||q.stock!=stock||!q.ownsStandardImport(p.SourcePackage(1).Type,stock){t.Fatal("different actual canonical Div64 owner",err)}
    seen:=0
    for _,f:=range p.Functions{
        e:=irRustEmitter{p:p,fn:f}
        for _,block:=range f.Blocks{for _,i:=range block.Instrs{
            obj:=q.symbol(i.Symbol)
            if obj==nil||obj.Pkg()!=stock||obj.Name()!="Div64"{continue}
            intrinsic,err:=q.checkCall(f,i)
            if err!=nil||intrinsic.method!="wide_div"||intrinsic.kind!=types.Uint64||intrinsic.resultCount()!=2{t.Fatal("different actual checked valid Div64",err)}
            got,handled,err:=q.instruction(e,i)
            if err!=nil||!handled||!strings.Contains(got,"let __rg_dividend")||
                !strings.Contains(got,"((__rg_dividend / __rg_divisor) as u64, (__rg_dividend % __rg_divisor) as u64)")||
                !strings.Contains(got,"let (__rg_first_result, __rg_second_result)"){t.Fatal("different exact staged quotient/remainder source",got,err)}
            seen++
        }}
    }
    if seen!=2{t.Fatal("different exact direct/guarded Div64 call census",seen)}
    for _,layout:=range []string{"default","readable"}{
        t.Run(layout,func(t *testing.T){
            out:=filepath.Join(t.TempDir(),"generated")
            readable:=layout=="readable"
            if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("ordinary exact guarded Div64 source emission",status)}
            raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
            if err!=nil{t.Fatal(err)}
            for _,marker:=range []string{"let __rg_dividend =","let __rg_divisor =","((__rg_dividend / __rg_divisor) as u64, (__rg_dividend % __rg_divisor) as u64)"}{
                if bytes.Count(raw,[]byte(marker))!=2{t.Fatal("different physical emitted Div64 census",marker)}
            }
        })
    }
}

// This ordinary source also supplies only valid positive operands, but its
// unguarded callee does not itself carry the direct domain proof. No target
// execution or invalid divisor input is involved in this refusal check.
func TestTypedIRBitsDiv64UnprovedValidCallerSourceRefusal(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("exact ordinary selected stock profile unavailable")}
    const source=`package main
import "math/bits"
func wide(hi,lo,d uint64)(uint64,uint64){
    return bits.Div64(hi,lo,d)
}
func main(){
    q,r:=wide(1,7,4)
    println(q,r)
}
`
    p,_,profile,_:=typedIRBitsDiv64CheckedProgram(t,source)
    if _,err:=prepareTypedIRBitsProvider(p,profile);err==nil||!strings.Contains(err.Error(),"canonical math/bits Div64 requires a checked high dividend below its divisor"){
        t.Fatal("different exact unproved direct operand source disposition",err)
    }

    // Two ordinary valid-caller source witnesses distinguish the checked high
    // sample from a nearby low-limb comparison and from a later formal write.
    // Only source admission is observed; neither call executes.
    cases:=[]struct{name,source string}{
        {"wrong_low_limb",`package main
import "math/bits"
func wide(hi,lo,d uint64)(uint64,uint64){
    if lo<d{return bits.Div64(hi,lo,d)}
    return 0,0
}
func main(){q,r:=wide(1,2,4);println(q,r)}
`},
        {"overwritten_high_limb",`package main
import "math/bits"
func wide(hi,lo,d uint64)(uint64,uint64){
    if hi<d{
        hi=1
        return bits.Div64(hi,lo,d)
    }
    return 0,0
}
func main(){q,r:=wide(1,7,4);println(q,r)}
`},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            p,_,profile,_:=typedIRBitsDiv64CheckedProgram(t,c.source)
            if _,err:=prepareTypedIRBitsProvider(p,profile);err==nil||!strings.Contains(err.Error(),"canonical math/bits Div64 requires a checked high dividend below its divisor"){
                t.Fatal("different exact nonmatching guard source disposition",err)
            }
        })
    }
}
