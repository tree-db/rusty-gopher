package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRBytesReverseSearchActualSource(t *testing.T){
    p,dir:=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func observe(a,b []byte,c byte){
    println(bytes.LastIndex(a,b),bytes.LastIndexByte(a,c))
    bytes.LastIndex(a,b)
    bytes.LastIndexByte(a,c)
}
func main(){a:=[]byte{0x92,0x22,0x92,0x00};b:=[]byte{0x92};observe(a,b,0x92)}
`)
    source,err:=authenticateTypedIRBytesSource(p.StockProfile);if err!=nil{t.Fatal(err)}
    q,err:=prepareTypedIRBytesProvider(p,source);if err!=nil{t.Fatal(err)}
    if q.reverseSource==nil||q.reverseSource.stock!=p.StockProfile||q.reverseSource.bytes!=source||q.searchSource!=nil{
        t.Fatal("different isolated reverse source receipt")
    }
    seen:=map[string]int{};discarded:=0
    for _,f:=range p.Functions{
        emitter:=irRustEmitter{p:p,fn:f}
        for _,block:=range f.Blocks{for _,ins:=range block.Instrs{
            obj:=q.symbol(ins.Symbol);if obj==nil||obj.Pkg()!=q.stock{continue}
            op,err:=q.checkCall(f,ins)
            if err!=nil||op.name!=obj.Name()||!typedIRBytesReverseSearchName(op.name)||op.equal||!types.Identical(op.result,types.Typ[types.Int]){
                t.Fatal("different actual reverse byte search operation",obj,err)
            }
            emitted,handled,err:=q.instruction(emitter,ins)
            if err!=nil||!handled||emitted==""{t.Fatal("missing actual reverse search expression",op.name,err)}
            if op.name=="LastIndexByte"{
                if !types.Identical(op.second,types.Typ[types.Uint8])||!strings.Contains(emitted,"let __rg_c: u8")||
                    !strings.Contains(emitted,"(0..__rg_a.len()).rev()")||!strings.Contains(emitted,"__rg_found = __rg_i as i64; break;")||strings.Contains(emitted,"__rg_b"){
                    t.Fatal("different sampled reverse byte expression",emitted)
                }
                wrong:=ins;wrong.Inputs=[]IRValueID{ins.Inputs[0],ins.Inputs[0]}
                if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("slice substituted for reverse sampled byte")}
            }else{
                if !types.Identical(op.second,types.NewSlice(types.Typ[types.Uint8]))||
                    !strings.Contains(emitted,"crate::go_byte_search::byte_subslice_index(&__rg_a, &__rg_b, true)")||
                    strings.Contains(emitted,"__rg_start"){
                    t.Fatal("different shared rightmost search expression",emitted)
                }
            }
            if len(ins.Results)==0{discarded++}
            seen[op.name]++
            wrong:=ins;wrong.Op=IRFuncRef
            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("retained reverse search admitted")}
            wrong=ins;wrong.Inputs=ins.Inputs[:1]
            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("missing reverse search operand admitted")}
            wrong=ins;wrong.Results=[]IRValueID{0,0}
            if _,err:=q.checkCall(f,wrong);err==nil{t.Fatal("wrong reverse search result arity admitted")}
            entry:=p.Entry;p.Entry=0
            _,ordinaryErr:=q.checkCall(f,ins);p.Entry=entry
            if ordinaryErr==nil{t.Fatal("nonordinary reverse search admitted")}
            receipt:=q.reverseSource;q.reverseSource=nil
            forwardReceipt,err:=authenticateTypedIRBytesSearchSource(p.StockProfile,source);if err!=nil{t.Fatal(err)}
            q.searchSource=forwardReceipt
            _,receiptErr:=q.checkCall(f,ins);q.reverseSource=receipt;q.searchSource=nil
            if receiptErr==nil{t.Fatal("forward source receipt substituted for reverse operation receipt")}
        }}
    }
    if len(seen)!=2||seen["LastIndex"]!=2||seen["LastIndexByte"]!=2||discarded!=2{
        t.Fatal("different actual reverse search census",seen,discarded)
    }
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual reverse search production source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
    for _,want:=range []string{"crate::go_byte_search::byte_subslice_index(&__rg_a, &__rg_b, true)","(0..__rg_a.len()).rev()"}{
        if !strings.Contains(string(raw),want){t.Fatal("missing actual generated reverse search",want)}
    }
    module,err:=os.ReadFile(filepath.Join(out,"src","go_byte_search.rs"));if err!=nil||string(module)!=ordinaryByteSearchRuntime{t.Fatal("different actual emitted reverse KMP module",err)}
    root,err:=os.ReadFile(filepath.Join(out,"src","main.rs"));if err!=nil{t.Fatal(err)}
    if strings.Count(string(root),"mod go_byte_search;")!=1{t.Fatal("different actual reverse module declaration")}

}

func TestTypedIRBytesReverseSearchIndependentSelection(t *testing.T){
    // Both receipts now require the complete actual selected source
    // inventory; an operation receipt is nevertheless independent.
    for _,tc:=range []struct{name,program,missing string;asm,reverse bool}{
        {"forward","package main\nimport \"bytes\"\nfunc main(){a:=[]byte{0xf0};println(bytes.Index(a,a))}","lastindexbyte_generic.go",false,false},
        {"reverse","package main\nimport \"bytes\"\nfunc main(){a:=[]byte{0x84};println(bytes.LastIndex(a,a))}","index_amd64.s",true,true},
    }{
        t.Run(tc.name,func(t *testing.T){
            p,_:=typedIRBytesBoundarySourceProgram(t,tc.program)
            source,err:=authenticateTypedIRBytesSource(p.StockProfile);if err!=nil{t.Fatal(err)}
            q,err:=prepareTypedIRBytesProvider(p,source);if err!=nil{t.Fatal(err)}
            if (q.reverseSource!=nil)!=tc.reverse||(q.searchSource!=nil)==tc.reverse{
                t.Fatal("different distinct operation receipt",tc.name)
            }
            altered:=*p.StockProfile
            altered.packages=make(map[string]GoPackage,len(p.StockProfile.packages))
            for name,meta:=range p.StockProfile.packages{altered.packages[name]=meta}
            altered.compiledGoFiles=make(map[string][]string,len(p.StockProfile.compiledGoFiles))
            for name,files:=range p.StockProfile.compiledGoFiles{altered.compiledGoFiles[name]=files}
            without:=func(names []string)[]string{
                out:=[]string{}
                for _,n:=range names{if filepath.Base(n)!=tc.missing{out=append(out,n)}}
                if len(out)+1!=len(names){t.Fatal("missing unique selected source control",tc.missing,names)}
                return out
            }
            dep:=altered.packages["internal/bytealg"]
            if tc.asm{dep.SFiles=without(dep.SFiles)}else{
                dep.GoFiles=without(dep.GoFiles)
                altered.compiledGoFiles["internal/bytealg"]=without(altered.compiledGoFiles["internal/bytealg"])
            }
            altered.packages["internal/bytealg"]=dep
            prior,err:=authenticateTypedIRBytesSource(&altered);if err!=nil{t.Fatal("legacy comparison receipt changed",err)}
            if _,err:=authenticateTypedIRBytesSearchSource(&altered,prior);err==nil{t.Fatal("forward receipt accepted incomplete selected inventory")}
            if _,err:=authenticateTypedIRBytesReverseSearchSource(&altered,prior);err==nil{t.Fatal("reverse receipt accepted incomplete selected inventory")}
        })
    }
}

func TestTypedIRBytesReverseModuleOnlyForSubsliceCalls(t *testing.T){
    p,dir:=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func main(){a:=[]byte{0xd9,0x31};println(bytes.LastIndexByte(a,0x31),bytes.Equal(a,a))}
`)
    source,err:=authenticateTypedIRBytesSource(p.StockProfile);if err!=nil{t.Fatal(err)}
    q,err:=prepareTypedIRBytesProvider(p,source);if err!=nil{t.Fatal(err)}
    if q.reverseSource==nil||q.searchSource!=nil{t.Fatal("different reverse byte-only source receipt")}
    used,err:=q.subsliceSearchUsed();if err!=nil||used{t.Fatal("reverse byte-only command gained subslice module",err)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual reverse byte-only production source emission",status)}
    if _,err:=os.Stat(filepath.Join(out,"src","go_byte_search.rs"));!os.IsNotExist(err){t.Fatal("unowned KMP module emitted",err)}
    root,err:=os.ReadFile(filepath.Join(out,"src","main.rs"));if err!=nil{t.Fatal(err)}
    if strings.Contains(string(root),"mod go_byte_search;"){t.Fatal("unowned KMP module declared")}
}
