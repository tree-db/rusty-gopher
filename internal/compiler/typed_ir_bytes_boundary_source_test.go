package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func typedIRBytesBoundarySourceProgram(t *testing.T,source string)(*IRProgram,string){
    t.Helper()
    // This shared helper pins the actual Go source-loader environment;
    // it does not confer any Math or bytes provider authority.
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,data:=range map[string]string{
        "go.mod":"module example.invalid/bytes-boundary-source\n\ngo 1.23\n",
        "main.go":source,
    }{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal(err)}
    bindings,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    return p,dir
}

func TestTypedIRBytesBoundaryActualSource(t *testing.T){
    p,dir:=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func observe(a,b []byte){
    println(bytes.Equal(a,b),bytes.Compare(a,b),bytes.HasPrefix(a,b),bytes.HasSuffix(a,b))
    bytes.HasPrefix(a,b)
    bytes.HasSuffix(a,b)
}
func main(){
    a:=[]byte{0x19,0xfe,0x42,0x19}
    b:=[]byte{0x19}
    observe(a,b)
    var empty []byte
    observe(empty,b)
}
`)
    profile,err:=authenticateTypedIRBytesSource(p.StockProfile);if err!=nil{t.Fatal(err)}
    q,err:=prepareTypedIRBytesProvider(p,profile);if err!=nil{t.Fatal(err)}
    if q.stock==nil||q.stock.Path()!="bytes"{t.Fatal("different actual stock byte owner")}
    seen:=map[string]int{}
    discarded:=0
    for _,f:=range p.Functions{
        emitter:=irRustEmitter{p:p,fn:f}
        for _,block:=range f.Blocks{
            for _,ins:=range block.Instrs{
                obj:=q.symbol(ins.Symbol)
                if obj==nil||obj.Pkg()!=q.stock{continue}
                op,err:=q.checkCall(f,ins)
                if err!=nil||op.name!=obj.Name(){t.Fatal("different actual checked byte operation",obj,err)}
                if op.equal!=(op.name=="Equal"){t.Fatal("different legacy equality discriminator",op.name)}
                entry:=p.Entry
                p.Entry=0
                _,nonordinaryErr:=q.checkCall(f,ins)
                p.Entry=entry
                if op.name=="HasPrefix"||op.name=="HasSuffix"{
                    if nonordinaryErr==nil||!strings.Contains(nonordinaryErr.Error(),"ordinary checked stock command profile"){t.Fatal("nonordinary boundary comparison admitted",op.name,nonordinaryErr)}
                }else if nonordinaryErr!=nil{t.Fatal("existing byte comparison scope changed",op.name,nonordinaryErr)}
                result:=types.Typ[types.Bool];if op.name=="Compare"{result=types.Typ[types.Int]}
                if !types.Identical(op.result,result){t.Fatal("different actual byte operation result",op.name)}
                emitted,handled,err:=q.instruction(emitter,ins)
                if !handled||err!=nil||emitted==""{t.Fatal("missing actual byte boundary emission",op.name,err)}
                switch op.name{
                case "Equal":
                    if !strings.Contains(emitted,"__rg_na != __rg_nb"){t.Fatal("different equality guard")}
                case "Compare":
                    if !strings.Contains(emitted,"__rg_ord"){t.Fatal("different comparison mapping")}
                case "HasPrefix":
                    if !strings.Contains(emitted,"if __rg_na < __rg_nb { false } else")||!strings.Contains(emitted,"0..__rg_nb")||strings.Contains(emitted,"__rg_offset"){
                        t.Fatal("different prefix range",emitted)
                    }
                case "HasSuffix":
                    if !strings.Contains(emitted,"if __rg_na < __rg_nb { false } else { let __rg_offset = __rg_na - __rg_nb;")||
                        !strings.Contains(emitted,"__rg_a.get(__rg_offset + __rg_i)"){
                        t.Fatal("different guarded suffix range",emitted)
                    }
                default:t.Fatal("unexpected actual byte operation",op.name)
                }
                seen[op.name]++
                if len(ins.Results)==0{discarded++}
                wrong:=ins;wrong.Op=IRFuncRef
                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("retained byte operation admitted")}
                wrong=ins;wrong.Inputs=ins.Inputs[:1]
                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("missing byte operand admitted")}
                wrong=ins;wrong.Results=[]IRValueID{0,0}
                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("different byte result arity admitted")}
            }
        }
    }
    if len(seen)!=4||seen["Equal"]!=1||seen["Compare"]!=1||seen["HasPrefix"]!=2||seen["HasSuffix"]!=2||discarded!=2{
        t.Fatal("different actual byte call census",seen,discarded)
    }
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual bytes production source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
    emitted:=string(raw)
    for _,want:=range []string{"__rg_na != __rg_nb","__rg_ord","__rg_na < __rg_nb","__rg_offset = __rg_na - __rg_nb"}{
        if !strings.Contains(emitted,want){t.Fatal("missing actual generated byte comparison",want)}
    }
}

func TestTypedIRBytesBoundaryRejectsUnknownActualSource(t *testing.T){
    p,_:=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func main(){a:=[]byte{0x17};println(bytes.LastIndex(a,a))}
`)
    profile,err:=authenticateTypedIRBytesSource(p.StockProfile);if err!=nil{t.Fatal(err)}
    actual:=0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,ins:=range block.Instrs{
        if ins.Op==IRCall&&ins.Symbol!=0&&int(ins.Symbol)<len(p.Symbols){
            obj:=p.Symbols[ins.Symbol].Object
            if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="bytes"&&obj.Name()=="LastIndex"{actual++}
        }
    }}}
    if actual!=1{t.Fatal("different actual adjacent LastIndex call",actual)}
    if _,err:=prepareTypedIRBytesProvider(p,profile);err==nil||!strings.Contains(err.Error(),"unsupported or mismatched canonical bytes comparison"){
        t.Fatal("unowned adjacent byte operation admitted",err)
    }
}
