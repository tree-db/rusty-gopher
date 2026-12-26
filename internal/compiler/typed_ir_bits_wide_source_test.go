package compiler

import (
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRBitsWideActualCheckedResults(t *testing.T){
    if runtime.Version()!="go1.26.3"{t.Skip("selected stock math/bits source is pinned to Go 1.26.3")}
    root:=runtime.GOROOT()
    files:=[]string{"bits.go","bits_tables.go","bits_errors.go"}
    profile,err:=authenticateTypedIRBitsSource(runtime.Version(),root,GoPackage{Standard:true,Goroot:true,ImportPath:"math/bits",Dir:filepath.Join(root,"src","math","bits"),GoFiles:files})
    if err!=nil{t.Fatal(err)}
    const source=`package main
import "math/bits"
type Number uint64
func generic[T ~uint64](x,y,c T)(T,T){
    first,second:=bits.Add64(uint64(x),uint64(y),uint64(c))
    return T(first),T(second)
}
func exercise(w,v,k uint,a,b,c uint32,x,y,z uint64){
    p,q:=bits.Add(w,v,k);println(p,q)
    p,q=bits.Sub(w,v,k);println(p,q)
    w,v=bits.Mul(w,v);println(w,v)
    first,second:=bits.Add32(a,b,c);println(first,second)
    first,second=bits.Sub32(a,b,c);println(first,second)
    a,b=bits.Mul32(a,b);println(a,b)
    high,low:=bits.Add64(x,y,z);println(high,low)
    high,low=bits.Sub64(x,y,z);println(high,low)
    x,y=bits.Mul64(x,y);println(x,y)
    bits.Sub64(x,y,z)
}
func main(){
    exercise(^uint(0),1,1,^uint32(0),2,0,^uint64(0),3,1)
    x,y:=generic(Number(0xffffffffffffffff),Number(1),Number(0));println(x,y)
}
`
    methods:=map[string]string{
        "Add":"overflowing_add","Add32":"overflowing_add","Add64":"overflowing_add",
        "Sub":"overflowing_sub","Sub32":"overflowing_sub","Sub64":"overflowing_sub",
        "Mul":"multiply","Mul32":"multiply","Mul64":"multiply",
    }
    for _,arch:=range []string{"386","amd64"}{
        t.Run(arch,func(t *testing.T){
            fs:=token.NewFileSet()
            sizes:=types.SizesFor("gc",arch)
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
            file,err:=parser.ParseFile(fs,filepath.Join(dir,"program.go"),source,parser.SkipObjectResolution)
            if err!=nil{t.Fatal(err)}
            info:=&types.Info{
                Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
                Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},
                Implicits:map[ast.Node]types.Object{},Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{},
            }
            pkg,err:=conf.Check("example.invalid/bits-wide",fs,[]*ast.File{file},info)
            if err!=nil{t.Fatal(err)}
            owner:=&Package{GoPackage:GoPackage{ImportPath:pkg.Path(),Name:pkg.Name(),Dir:dir},Type:pkg,Info:info,Files:[]*ast.File{file},State:2}
            compiler:=&Compiler{root:dir,fs:fs,pkgs:map[string]*Package{pkg.Path():owner}}
            p,err:=newTypedIRProgram(compiler,map[*ast.File][]byte{file:[]byte(source)})
            if err!=nil{t.Fatal(err)}
            p.GoSizes=sizes
            p.IntBits=int(sizes.Sizeof(types.Typ[types.Int])*8)
            p.StockPaths=map[string]bool{"math/bits":true}
            binding,err:=prepareTypedIRReachableFunctions(p)
            if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,binding);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            q,err:=prepareTypedIRBitsProvider(p,profile)
            if err!=nil{t.Fatal(err)}
            if q.stock!=stock||!q.ownsStandardImport(pkg,stock){t.Fatal("different actual stock owner")}
            seen:=map[string]int{}
            controlWrappers:=map[string]string{}
            discarded:=0
            otherKindRefusals:=0
            for _,f:=range p.Functions{
                e:=irRustEmitter{p:p,fn:f}
                for _,block:=range f.Blocks{
                    for _,ins:=range block.Instrs{
                        obj:=q.symbol(ins.Symbol)
                        if obj==nil||obj.Pkg()!=stock{continue}
                        name:=obj.Name()
                        method:=methods[name]
                        if method==""{t.Fatalf("unexpected canonical operation %s",name)}
                        seen[name]++
                        w:=p.IntBits
                        kind:=types.Uint
                        if strings.HasSuffix(name,"32"){w=32;kind=types.Uint32}
                        if strings.HasSuffix(name,"64"){w=64;kind=types.Uint64}
                        word:=fmt.Sprintf("u%d",w)
                        intr,err:=q.checkCall(f,ins)
                        if err!=nil||intr.kind!=kind||intr.resultCount()!=2||intr.resultKind()!=kind{t.Fatalf("different actual %s signature %v / %v",name,intr,err)}
                        x,y:=e.value(ins.Inputs[0]),e.value(ins.Inputs[1])
                        var expression string
                        if method=="multiply"{
                            if len(ins.Inputs)!=2{t.Fatal("different actual multiply arity")}
                            wide:=fmt.Sprintf("u%d",2*w)
                            expression=fmt.Sprintf("{ let __rg_product = (%s as %s) * (%s as %s); ((__rg_product >> %d) as %s, __rg_product as %s) }",x,wide,y,wide,w,word,word)
                        }else{
                            if len(ins.Inputs)!=3{t.Fatal("different actual add/sub arity")}
                            expression=fmt.Sprintf("{ let (__rg_partial, __rg_first) = %s.%s(%s); let (__rg_result, __rg_second) = __rg_partial.%s(%s); (__rg_result, ((__rg_first | __rg_second) as %s)) }",x,method,y,method,e.value(ins.Inputs[2]),word)
                        }
                        want:="let _ = "+expression+";\n"
                        if len(ins.Results)==2{
                            if ins.Results[0]==ins.Results[1]{t.Fatal("duplicate actual result")}
                            want=fmt.Sprintf("{ let (__rg_first_result, __rg_second_result) = %s; %s = __rg_first_result; %s = __rg_second_result; }\n",expression,e.value(ins.Results[0]),e.value(ins.Results[1]))
                            wrong:=ins;wrong.Results=[]IRValueID{ins.Results[0]}
                            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("partial wide result admitted")}
                            wrong.Results=[]IRValueID{ins.Results[0],ins.Results[0]}
                            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("duplicate wide result admitted")}
                        }else if len(ins.Results)==0{discarded++}else{t.Fatal("different actual tuple convention")}
                        got,handled,err:=q.instruction(e,ins)
                        if !handled||err!=nil||got!=want{t.Fatalf("actual %s: emitted %q, want %q: %v",name,got,want,err)}
                        if arch=="amd64"&&method!="multiply"&&len(ins.Results)==2{
                            wrapperName:="rg_bits_"+strings.ToLower(name)
                            if controlWrappers[wrapperName]==""{
                                args:=[]string{}
                                registers:=map[IRValueID]bool{}
                                for _,id:=range ins.Inputs{
                                    if registers[id]{t.Fatal("wide control wrapper needs independent checked operands")}
                                    registers[id]=true
                                    args=append(args,e.value(id)+": "+word)
                                }
                                for _,id:=range ins.Results{
                                    if registers[id]{t.Fatal("wide control wrapper needs separate actual result slots")}
                                    registers[id]=true
                                }
                                first,second:=e.value(ins.Results[0]),e.value(ins.Results[1])
                                controlWrappers[wrapperName]=fmt.Sprintf("#[no_mangle] pub fn %s(%s) -> (%s, %s) { let %s: %s; let %s: %s; %s (%s, %s) }\n",wrapperName,strings.Join(args,", "),word,word,first,word,second,word,got,first,second)
                            }
                        }
                        wrong:=ins;wrong.Inputs=ins.Inputs[:len(ins.Inputs)-1]
                        if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("missing wide operand admitted")}
                        wrong=ins;wrong.Op=IRFuncRef
                        if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("retained wide callable admitted")}
                        // Match on the exact Go type, even where uint and
                        // uint32/64 share the same Rust physical width.
                        for id:=1;id<len(f.Values);id++{
                            v:=IRValueID(id)
                            if q.matchesValue(f,v,types.Typ[kind]){continue}
                            wrong=ins;wrong.Inputs=append([]IRValueID(nil),ins.Inputs...);wrong.Inputs[1]=v
                            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("different wide input identity admitted")}
                            if len(ins.Results)==2{
                                wrong=ins;wrong.Results=append([]IRValueID(nil),ins.Results...);wrong.Results[1]=v
                                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("different wide result identity admitted")}
                            }
                            otherKindRefusals++
                            break
                        }
                    }
                }
            }
            for name:=range methods{
                want:=1;if name=="Add64"||name=="Sub64"{want=2}
                if seen[name]!=want{t.Fatalf("actual %s call census %d want %d",name,seen[name],want)}
            }
            if discarded!=1||otherKindRefusals<9{t.Fatal("missing actual discard or wrong-identity controls",discarded,otherKindRefusals)}
            if arch=="amd64"{
                t.Run("emitted_control",func(t *testing.T){typedIRBitsCheckWideControlAssembly(t,controlWrappers)})
            }
        })
    }
}
