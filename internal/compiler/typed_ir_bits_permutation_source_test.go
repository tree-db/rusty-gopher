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

type typedIRBitsTestImport func(string) (*types.Package,error)
func (f typedIRBitsTestImport) Import(path string)(*types.Package,error){return f(path)}

func TestTypedIRBitsNativePermutationsAndRotations(t *testing.T) {
    root:=runtime.GOROOT()
    files:=[]string{"bits.go","bits_tables.go","bits_errors.go"}
    if runtime.Version()!="go1.26.3"{t.Skip("selected stock math/bits source is pinned to Go 1.26.3")}
    profile,err:=authenticateTypedIRBitsSource(runtime.Version(),root,GoPackage{Standard:true,Goroot:true,ImportPath:"math/bits",Dir:filepath.Join(root,"src","math","bits"),GoFiles:files})
    if err!=nil{t.Fatal(err)}
    const source=`package main
import "math/bits"
type Key uint64
func generic[T ~uint64](value T, shift int) T {
    return T(bits.RotateLeft64(uint64(value),shift))
}
func exercise(w uint,a uint8,b uint16,c uint32,d uint64,k int){
    println(bits.LeadingZeros(w),bits.LeadingZeros8(a),bits.LeadingZeros16(b),bits.LeadingZeros32(c),bits.LeadingZeros64(d))
    println(bits.Reverse(w),bits.Reverse8(a),bits.Reverse16(b),bits.Reverse32(c),bits.Reverse64(d))
    println(bits.ReverseBytes(w),bits.ReverseBytes16(b),bits.ReverseBytes32(c),bits.ReverseBytes64(d))
    println(bits.RotateLeft(w,k),bits.RotateLeft8(a,k),bits.RotateLeft16(b,k),bits.RotateLeft32(c,k),bits.RotateLeft64(d,k))
    println(bits.OnesCount(w),bits.Len64(d),bits.TrailingZeros8(a))
    bits.Reverse64(d)
}
func main(){
    exercise(0,0,0,0,0,-65)
    exercise(0x80000001,0x81,0x8001,0x80000001,0x8000000000000001,-1<<30)
    println(generic(Key(0x1122334455667788),-129))
}
`
    groups:=map[string]string{
        "LeadingZeros":"leading_zeros","LeadingZeros8":"leading_zeros","LeadingZeros16":"leading_zeros","LeadingZeros32":"leading_zeros","LeadingZeros64":"leading_zeros",
        "Reverse":"reverse_bits","Reverse8":"reverse_bits","Reverse16":"reverse_bits","Reverse32":"reverse_bits","Reverse64":"reverse_bits",
        "ReverseBytes":"swap_bytes","ReverseBytes16":"swap_bytes","ReverseBytes32":"swap_bytes","ReverseBytes64":"swap_bytes",
        "RotateLeft":"rotate_left","RotateLeft8":"rotate_left","RotateLeft16":"rotate_left","RotateLeft32":"rotate_left","RotateLeft64":"rotate_left",
        "OnesCount":"count_ones","Len64":"bit_length","TrailingZeros8":"trailing_zeros",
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
            pkg,err:=conf.Check("example.invalid/bits-primitives",fs,[]*ast.File{file},info)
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
            if q.stock!=stock||!q.ownsStandardImport(pkg,stock){t.Fatal("different checked stock owner")}
            if _,err:=prepareTypedIRBitsProvider(p,nil);err==nil{t.Fatal("unauthenticated stock provider admitted")}
            savedSizes:=p.GoSizes
            otherArch:="386";if arch=="386"{otherArch="amd64"}
            p.GoSizes=types.SizesFor("gc",otherArch)
            if _,err:=prepareTypedIRBitsProvider(p,profile);err==nil{t.Fatal("different actual Go word width admitted")}
            p.GoSizes=savedSizes
            seen:=map[string]int{}
            for _,f:=range p.Functions{
                e:=irRustEmitter{p:p,fn:f}
                var checkedInt IRValueID
                for _,block:=range f.Blocks{
                    for _,ins:=range block.Instrs{
                        obj:=q.symbol(ins.Symbol)
                        if obj==nil||obj.Pkg()!=stock{continue}
                        method:=groups[obj.Name()]
                        if method==""{t.Fatalf("unexpected stock call: %s",obj.Name())}
                        seen[obj.Name()]++
                        if method=="leading_zeros"&&len(ins.Results)==1 { checkedInt=ins.Results[0] }
                        intr,err:=q.checkCall(f,ins)
                        if err!=nil||intr.method!=method{t.Fatalf("different checked operation %s: %v",obj.Name(),err)}
                        input:=e.value(ins.Inputs[0])
                        var expression string
                        switch method{
                        case "rotate_left":
                            expression=input+".rotate_left("+e.value(ins.Inputs[1])+" as u32)"
                            wrong:=ins;wrong.Inputs=append([]IRValueID(nil),ins.Inputs...);wrong.Inputs[1]=ins.Inputs[0]
                            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("unsigned rotation count admitted")}
                        case "reverse_bits","swap_bytes":
                            expression=input+"."+method+"()"
                        case "bit_length":
                            expression=fmt.Sprintf("((64u32 - %s.leading_zeros()) as i%d)",input,p.IntBits)
                        default:
                            expression=fmt.Sprintf("(%s.%s() as i%d)",input,method,p.IntBits)
                        }
                        want:="let _ = "+expression+";\n"
                        if len(ins.Results)==1{want=e.value(ins.Results[0])+" = "+expression+";\n"}
                        got,handled,err:=q.instruction(e,ins)
                        if !handled||err!=nil||got!=want{t.Fatalf("%s emitted %q, want %q: %v",obj.Name(),got,want,err)}
                        wrong:=ins;wrong.Inputs=nil
                        if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("wrong operand count admitted")}
                        if len(ins.Results)==1 {
                            wrong=ins
                            wrong.Results=append([]IRValueID(nil),ins.Results...)
                            if intr.resultKind()==types.Int { wrong.Results[0]=ins.Inputs[0] } else { wrong.Results[0]=checkedInt }
                            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("different checked result kind admitted")}
                        }
                        wrong=ins;wrong.Op=IRFuncRef
                        if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("retained callable admitted")}
                        q.stock=types.NewPackage("math/bits","bits")
                        if _,err:=q.checkCall(f,ins);err==nil{t.Fatal("different package object admitted")}
                        q.stock=stock
                        if method=="rotate_left"&&!strings.Contains(got,"as u32"){t.Fatal("rotate count did not preserve residue")}
                    }
                }
            }
            for name:=range groups{
                want:=1
                if name=="RotateLeft64"||name=="Reverse64"{want=2}
                if seen[name]!=want{t.Fatalf("actual %s call census=%d want %d",name,seen[name],want)}
            }
            // Signature recognition does not grant call ownership; the checked
            // high-dividend proof remains mandatory for actual Div64 calls.
            if div,ok,err:=typedIRBitsSignature(stock.Scope().Lookup("Div64").(*types.Func));!ok||err!=nil||div.method!="wide_div"||div.kind!=types.Uint64||div.paramCount()!=3||div.resultCount()!=2{t.Fatal("different canonical Div64 signature",err)}
        })
    }
}
