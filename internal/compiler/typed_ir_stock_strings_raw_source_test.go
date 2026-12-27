package compiler

import (
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func typedIRStringsRawSourceTestProgram(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*types.Package){
    t.Helper()
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,raw:=range map[string]string{"go.mod":"module example.invalid/raw-strings-proof\n\ngo 1.23\n","main.go":source}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    var actual *types.Package
    for _,dep:=range p.SourcePackage(1).Type.Imports(){if dep.Path()=="strings"{actual=dep}}
    if actual==nil{t.Fatal("missing actual selected strings import")}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    return p,b,actual
}

func TestTypedIRStringsRawProjectedSourceReceipt(t *testing.T){
    p,b,actual:=typedIRStringsRawSourceTestProgram(t,`package main
import "strings"
type label string
func last[T ~string](s T,c byte)int{return strings.LastIndexByte(string(s),c)}
func row(s,p string,c byte){
    println(strings.HasPrefix(s,p), strings.HasSuffix(s,p), strings.IndexByte(s,c), strings.LastIndexByte(s,c))
    strings.IndexByte(s,c)
    println(last(label(s),c))
}
func main(){row("a\\x00b\\xffa","b",0xff)}
`)
    receipt,err:=authenticateTypedIRStringsRawSource(p,b,actual)
    if err!=nil||receipt==nil||receipt.program!=p||receipt.profile!=p.StockProfile||receipt.bindings!=b||receipt.stock!=actual{
        t.Fatal("different actual source-only receipt",err)
    }
    if len(receipt.owners)!=1||receipt.owners[p.SourcePackage(1).Type]!=6||len(receipt.sites)!=6{
        t.Fatal("different actual direct source owner/site census",receipt.owners,len(receipt.sites))
    }
    expected:=map[string]int{"HasPrefix":1,"HasSuffix":1,"IndexByte":2,"LastIndexByte":2}
    discarded:=0
    for _,site:=range receipt.sites{
        i:=site.fn.Blocks[site.block].Instrs[site.instruction]
        if i.Symbol!=site.symbol{t.Fatal("different actual source site symbol")}
        op,err:=typedIRStringsRawSourceCall(p,b,actual,site.fn,i)
        if err!=nil||op.name!=site.name{t.Fatal("different actual checked direct call",err)}
        expected[op.name]--
        if len(i.Results)==0{discarded++}
        for name,mutate:=range map[string]func(*IRInstr){
            "retained":func(x *IRInstr){x.Op=IRFuncRef},
            "declaring receiver":func(x *IRInstr){x.DeclaringReceiver=x.Type},
            "operator":func(x *IRInstr){x.Token=token.ADD},
            "constant":func(x *IRInstr){x.Constant=constant.MakeInt64(1)},
            "bound mask":func(x *IRInstr){x.BoundMask=1},
            "composite keys":func(x *IRInstr){x.CompositeKeys=[][]int{{0}}},
            "select cases":func(x *IRInstr){x.SelectCases=[]IRSelectionCase{{}}},
            "select default":func(x *IRInstr){x.SelectDefault=true},
            "tuple index":func(x *IRInstr){x.Index=1},
            "missing instance":func(x *IRInstr){x.Instance=0},
            "local instance":func(x *IRInstr){x.Instance=site.fn.Instance},
        }{
            wrong:=i;mutate(&wrong)
            if _,err:=typedIRStringsRawSourceCall(p,b,actual,site.fn,wrong);err==nil{t.Fatal("malformed raw strings direct source site admitted",name)}
        }
        fabricatedFrame:=*site.fn
        if _,err:=typedIRStringsRawSourceCall(p,b,actual,&fabricatedFrame,i);err==nil{t.Fatal("fabricated frame admitted")}
        wrong:=i;wrong.Inputs=append(append([]IRValueID(nil),i.Inputs...),0)
        if _,err:=typedIRStringsRawSourceCall(p,b,actual,site.fn,wrong);err==nil{t.Fatal("wrong raw strings arity admitted")}
        wrong=i;wrong.Results=append(append([]IRValueID(nil),i.Results...),0,0)
        if _,err:=typedIRStringsRawSourceCall(p,b,actual,site.fn,wrong);err==nil{t.Fatal("wrong raw strings result arity admitted")}
        if op.second==types.Uint8{
            wrong=i;wrong.Inputs=append([]IRValueID(nil),i.Inputs...);wrong.Inputs[1]=wrong.Inputs[0]
            if _,err:=typedIRStringsRawSourceCall(p,b,actual,site.fn,wrong);err==nil{t.Fatal("wrong raw strings byte operand admitted")}
        }
    }
    for name,count:=range expected{if count!=0{t.Fatal("different actual direct root census",name,count)}}
    if discarded!=1{t.Fatal("different discarded direct root census",discarded)}
    want:=map[string][2]int{"strings":{8,0},"internal/stringslite":{1,0},"internal/bytealg":{9,5},"internal/cpu":{4,2}}
    count:=func(s string)int{if s==""{return 0};return len(strings.Split(s,"\x00"))}
    for _,row:=range receipt.selections{
        n,ok:=want[row.path]
        if !ok||count(row.goOrder)!=n[0]||count(row.compiledOrder)!=n[0]||count(row.asmOrder)!=n[1]{t.Fatal("different actual selected source inventory",row.path)}
        delete(want,row.path)
    }
    if len(want)!=0{t.Fatal("missing exact selected inventory",want)}
    if strings.Join(receipt.unprojected,",")!="errors,internal/abi,io,iter,math/bits,sync,unicode,unicode/utf8,unsafe"{
        t.Fatal("different unprojected dependency roster",receipt.unprojected)
    }
    seen:=map[string]bool{}
    for _,row:=range receipt.metadata{path,_,_:=strings.Cut(row,":");seen[path]=true}
    for _,path:=range []string{"strings","internal/stringslite","internal/bytealg","internal/cpu","io","iter","sync","unsafe"}{
        if !seen[path]{t.Fatal("missing actual selected dependency metadata census",path)}
    }
    if _,err:=authenticateTypedIRStringsRawSource(p,b,types.NewPackage("strings","strings"));err==nil{t.Fatal("fabricated stock package acquired source receipt")}
}

func TestTypedIRStringsRawProjectedSourceRejectsMixedAPIs(t *testing.T){
    p,b,actual:=typedIRStringsRawSourceTestProgram(t,`package main
import "strings"
func row(s,p string){println(strings.HasPrefix(s,p),strings.TrimSpace(s))}
func main(){row(" a "," ")}
`)
    if _,err:=authenticateTypedIRStringsRawSource(p,b,actual);err==nil||!strings.Contains(err.Error(),"different checked direct raw strings call"){
        t.Fatal("unprojected strings API acquired a source receipt",err)
    }
}

func TestTypedIRStringsRawProjectedLeafEffectBoundaries(t *testing.T){
    const source=`package evidence
var state string
func helper(s,p string)bool{return true}
func boundary(s,p string)bool{return len(s)>=len(p)&&s[:len(p)]==p}
func reverse(s string,c byte)int{for i:=len(s)-1;i>=0;i--{if s[i]==c{return i}};return -1}
func reads(s,p string)bool{return state==p}
func writes(s,p string)bool{state=s;return true}
func calls(s,p string)bool{return helper(s,p)}
func builtin(s,p string)bool{println(s);return true}
`
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"leaf.go",source,parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    info:=typedIRMathPureInfo()
    conf:=types.Config{}
    pkg,err:=conf.Check("example.invalid/raw-strings-effects",fs,[]*ast.File{file},info)
    if err!=nil{t.Fatal(err)}
    seen:=map[string]bool{}
    for _,d:=range file.Decls{
        f,ok:=d.(*ast.FuncDecl);if !ok||f.Name.Name=="helper"{continue}
        fn,ok:=info.Defs[f.Name].(*types.Func)
        if !ok{t.Fatal("missing actual checked synthetic leaf",f.Name.Name)}
        second,result:=types.String,types.Bool
        if f.Name.Name=="reverse"{second,result=types.Uint8,types.Int}
        expect:=f.Name.Name=="boundary"||f.Name.Name=="reverse"
        got:=typedIRStringsRawPureLeaf(pkg,info,fn,f,second,result)
        if got!=expect{t.Fatal("different leaf effect proof",f.Name.Name,got,expect)}
        seen[f.Name.Name]=true
    }
    if len(seen)!=6{t.Fatal("different leaf effect control census",seen)}
}

// Source-symbol census only: none of these strings are assembled.
func TestTypedIRStringsRawProjectedNativeSourceBoundary(t *testing.T){
    const selected=`TEXT ·IndexByte(SB), NOSPLIT, $0-40
JMP indexbytebody<>(SB)
TEXT ·IndexByteString(SB), NOSPLIT, $0-32
JMP indexbytebody<>(SB)
TEXT indexbytebody<>(SB), NOSPLIT, $0
CMPB internal∕cpu·X86+const_offsetX86HasAVX2(SB), $1
`
    if !typedIRStringsRawIndexByteAssembly([]byte(selected)){t.Fatal("different exact selected source symbol and CPU-read census")}
    compact:=strings.Replace(selected,"·IndexByteString(SB), NOSPLIT, $0-32","·IndexByteString(SB),NOSPLIT,$0-32",1)
    if !typedIRStringsRawIndexByteAssembly([]byte(compact)){t.Fatal("different compact source-symbol delimiter census")}
    for _,bad:=range []string{
        strings.Replace(selected,"const_offsetX86HasAVX2","otherCPUField",1),
        strings.Replace(selected,"·IndexByteString(SB)","·IndexByteString<ABIInternal>(SB)",1),
        selected+"\nMOVQ unrelated(SB), AX\n",
        selected+"\nTEXT ·Unrelated(SB), NOSPLIT, $0\n",
    }{
        if typedIRStringsRawIndexByteAssembly([]byte(bad)){t.Fatal("unprojected native source reference admitted")}
    }
}

func TestTypedIRStringsRawProjectedConcreteTypeArguments(t *testing.T){
    for _,tc:=range []struct{
        name,decl,arg string
        stock bool
    }{
        {"pointer","","*strings.Reader",true},
        {"alias","type Alias = *strings.Reader","Alias",true},
        {"phantom_nested","type Box[T any] struct{}; type Alias = *strings.Reader","Box[[]Alias]",true},
        {"unrelated_named","type Reader struct{}; type Box[T any] struct{}","Box[[]*Reader]",false},
    }{
        t.Run(tc.name,func(t *testing.T){
            source:="package main\nimport \"strings\"\nfunc marker[T any](){}\n"+tc.decl+
                "\nfunc main(){marker["+tc.arg+"]();println(strings.HasPrefix(\"yz\",\"y\"))}\n"
            p,b,actual:=typedIRStringsRawSourceTestProgram(t,source)
            markers:=0
            for _,instance:=range b.Graph.instances{
                if instance==nil||instance.Origin==nil||instance.Origin.Name()!="marker"{continue}
                markers++
                if len(instance.Args)!=1{t.Fatal("missing actual otherwise-unused concrete type argument",instance.Args)}
                if got:=typedIRStringsRawContainsStockType(instance.Args[0],actual,map[types.Type]bool{});got!=tc.stock{
                    t.Fatal("different actual graph type dependency",instance.Args[0],got,tc.stock)
                }
            }
            if markers!=1{t.Fatal("different actual phantom concrete instance census",markers)}
            receipt,err:=authenticateTypedIRStringsRawSource(p,b,actual)
            if tc.stock{
                if receipt!=nil||err==nil||!strings.Contains(err.Error(),"unprojected selected strings graph type argument"){
                    t.Fatal("hidden stock graph type argument acquired raw-only source receipt",err)
                }
            }else if err!=nil||receipt==nil||len(receipt.sites)!=1{
                t.Fatal("unrelated local type argument lost actual raw source receipt",err)
            }
        })
    }
}

func TestTypedIRStringsRawProjectedRecursiveTypeWalk(t *testing.T){
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"cycle.go","package cycle; type Loop struct{Next *Loop}",parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    conf:=types.Config{}
    pkg,err:=conf.Check("example.invalid/raw-strings-cycle",fs,[]*ast.File{file},nil)
    if err!=nil{t.Fatal(err)}
    loop:=pkg.Scope().Lookup("Loop").Type()
    if typedIRStringsRawContainsStockType(loop,types.NewPackage("strings","strings"),map[types.Type]bool{}){
        t.Fatal("unrelated recursive local type acquired a stock type dependency")
    }
}
