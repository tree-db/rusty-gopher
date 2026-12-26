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
                    !strings.Contains(emitted,"if __rg_nb == 0 { __rg_na } else if __rg_na < __rg_nb { -1i64 }")||
                    !strings.Contains(emitted,"(0..=(__rg_na - __rg_nb)).rev()")||
                    !strings.Contains(emitted,"__rg_a.get(__rg_start + __rg_i)")||
                    !strings.Contains(emitted,"__rg_found = __rg_start as i64; break;"){
                    t.Fatal("different slice-relative reverse search expression",emitted)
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
            _,receiptErr:=q.checkCall(f,ins);q.reverseSource=receipt
            if receiptErr==nil{t.Fatal("reverse search without its own receipt admitted")}
        }}
    }
    if len(seen)!=2||seen["LastIndex"]!=2||seen["LastIndexByte"]!=2||discarded!=2{
        t.Fatal("different actual reverse search census",seen,discarded)
    }
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual reverse search production source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
    for _,want:=range []string{"__rg_nb == 0","(0..=(__rg_na - __rg_nb)).rev()","__rg_a.get(__rg_start + __rg_i)","(0..__rg_a.len()).rev()"}{
        if !strings.Contains(string(raw),want){t.Fatal("missing actual generated reverse search",want)}
    }
}

func TestTypedIRBytesReverseSearchIndependentSelection(t *testing.T){
    p,_:=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func main(){a:=[]byte{0xf0};println(bytes.Index(a,a))}
`)
    // Change only the copied inventory, never selected SDK source.
    // The two new search receipts must not borrow one another's pins.
    cloneProfile:=func()*typedIRStockProfile{
        altered:=*p.StockProfile
        altered.packages=make(map[string]GoPackage,len(p.StockProfile.packages))
        for name,meta:=range p.StockProfile.packages{altered.packages[name]=meta}
        altered.compiledGoFiles=make(map[string][]string,len(p.StockProfile.compiledGoFiles))
        for name,files:=range p.StockProfile.compiledGoFiles{altered.compiledGoFiles[name]=files}
        return &altered
    }
    without:=func(names []string,name string)[]string{
        out:=[]string{}
        for _,n:=range names{if filepath.Base(n)!=name{out=append(out,n)}}
        if len(out)+1!=len(names){t.Fatal("missing unique selected source control",name,names)}
        return out
    }
    altered:=cloneProfile()
    dep:=altered.packages["internal/bytealg"]
    dep.GoFiles=without(dep.GoFiles,"lastindexbyte_generic.go")
    altered.packages["internal/bytealg"]=dep
    altered.compiledGoFiles["internal/bytealg"]=without(altered.compiledGoFiles["internal/bytealg"],"lastindexbyte_generic.go")
    source,err:=authenticateTypedIRBytesSource(altered);if err!=nil{t.Fatal("existing comparison source gate changed",err)}
    if _,err:=authenticateTypedIRBytesReverseSearchSource(altered,source);err==nil||!strings.Contains(err.Error(),"missing selected reverse byte search dependency: lastindexbyte_generic.go"){
        t.Fatal("different reverse dependency accepted",err)
    }
    if _,err:=authenticateTypedIRBytesSearchSource(altered,source);err!=nil{t.Fatal("forward search unexpectedly depends on reverse source",err)}
    p.StockProfile=altered
    q,err:=prepareTypedIRBytesProvider(p,source)
    if err!=nil||q.searchSource==nil||q.reverseSource!=nil{t.Fatal("forward preparation unexpectedly needs reverse source",err)}

    // Recreate the original inventory with a separate ordinary fixture.
    p,_=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func main(){a:=[]byte{0x84};println(bytes.LastIndex(a,a))}
`)
    altered=cloneProfile()
    dep=altered.packages["internal/bytealg"]
    dep.SFiles=without(dep.SFiles,"index_amd64.s")
    altered.packages["internal/bytealg"]=dep
    source,err=authenticateTypedIRBytesSource(altered);if err!=nil{t.Fatal("existing comparison source gate changed",err)}
    if _,err:=authenticateTypedIRBytesSearchSource(altered,source);err==nil{t.Fatal("forward receipt accepted missing forward source")}
    if _,err:=authenticateTypedIRBytesReverseSearchSource(altered,source);err!=nil{t.Fatal("reverse search unexpectedly depends on forward source",err)}
    p.StockProfile=altered
    q,err=prepareTypedIRBytesProvider(p,source)
    if err!=nil||q.reverseSource==nil||q.searchSource!=nil{t.Fatal("reverse preparation unexpectedly needs forward source",err)}
}
