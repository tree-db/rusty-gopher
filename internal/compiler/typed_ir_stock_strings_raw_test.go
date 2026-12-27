package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func typedIRStringsRawRunSourceOnly(t *testing.T,source string)string{
    t.Helper()
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,raw:=range map[string]string{"go.mod":"module example.invalid/raw-strings-emit\n\ngo 1.23\n","main.go":source}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
    }
    out:=filepath.Join(t.TempDir(),"generated")
    // Source emission only: no postprocessor or application execution.
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{
        t.Fatalf("actual ordinary raw strings source emission: %d",status)
    }
    return out
}

func TestTypedIRStringsRawOrdinaryProviderSource(t *testing.T){
    const source=`package main
import "strings"
type label string
func seek[T ~string](s T,c byte)int{return strings.IndexByte(string(s),c)}
func row(raw,edge string,c byte){
    println(strings.HasPrefix(raw,edge),strings.HasSuffix(raw,edge),strings.IndexByte(raw,c),strings.LastIndexByte(raw,c))
    strings.LastIndexByte(raw,c)
    println(seek(label(raw),c))
}
func main(){row("\\xffx\\x00x","x",0)}
`
    p,b,actual:=typedIRStringsRawSourceTestProgram(t,source)
    q,err:=prepareTypedIRStringsRawProvider(p,b)
    if err!=nil||q==nil||q.receipt.stock!=actual||!q.ownsStandardImport(p.SourcePackage(1).Type,actual){
        t.Fatal("different actual prepared raw strings source projection",err)
    }
    if len(q.calls)!=6||len(q.callIndex)!=6{t.Fatal("different actual direct prepared call census",len(q.calls),len(q.callIndex))}
    if q.ownsStandardImport(p.SourcePackage(1).Type,types.NewPackage("strings","strings")){t.Fatal("fabricated package acquired raw source ownership")}
    seen:=map[string]int{}
    discarded:=0
    var prefix *typedIRStringsRawPreparedCall
    for n:=range q.calls{
        call:=&q.calls[n]
        i,ok:=call.site.instructionAt()
        if !ok{t.Fatal("missing actual raw strings instruction")}
        op,err:=q.checkCall(call.site.fn,i)
        if err!=nil||op.name!=call.site.name{t.Fatal("different prepared actual checked call",err)}
        emitted,handled,err:=q.instruction(irRustEmitter{p:p,fn:call.site.fn},i)
        if err!=nil||!handled||emitted==""||strings.Contains(emitted,"unsafe"){t.Fatal("different actual raw strings emission",emitted,err)}
        seen[op.name]++
        if len(i.Results)==0{
            discarded++
            if !strings.HasPrefix(emitted,"let _ = "){t.Fatal("different discarded source result",emitted)}
        }
        if op.name=="HasPrefix"{prefix=call}
        wrong:=i;wrong.Span.Start++
        if _,err:=q.checkCall(call.site.fn,wrong);err==nil{t.Fatal("different source site admitted")}
    }
    if len(seen)!=4||seen["HasPrefix"]!=1||seen["HasSuffix"]!=1||seen["IndexByte"]!=2||seen["LastIndexByte"]!=2||
        discarded!=1||prefix==nil{t.Fatal("different actual raw strings operation census",seen,discarded)}
    if err:=q.revalidate();err!=nil{t.Fatal("same actual selected source receipt no longer valid",err)}
    // Change only the order of two correctly typed input values in an
    // actual local test frame. Source reauthentication alone would
    // still find a representable call; the sealed site must reject it.
    original,_:=prefix.site.instructionAt()
    if original.Inputs[0]==original.Inputs[1]{t.Fatal("different actual asymmetric input site")}
    altered:=original
    altered.Inputs=append([]IRValueID(nil),original.Inputs...)
    altered.Inputs[0],altered.Inputs[1]=altered.Inputs[1],altered.Inputs[0]
    row:=&prefix.site.fn.Blocks[prefix.site.block].Instrs[prefix.site.instruction]
    *row=altered
    mutationErr:=q.revalidate()
    _,oldCallErr:=q.checkCall(prefix.site.fn,original)
    *row=original
    if mutationErr==nil||oldCallErr==nil{t.Fatal("mutated actual source frame acquired prepared operation authority")}
    if err:=q.revalidate();err!=nil{t.Fatal("restored exact source site no longer valid",err)}
    out:=typedIRStringsRawRunSourceOnly(t,source)
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    emitted:=string(raw)
    for _,want:=range []string{".as_slice().starts_with(",".as_slice().ends_with(",".iter().position(",".iter().rposition(",".map_or(-1i64,","Vec<u8>"}{
        if !strings.Contains(emitted,want){t.Fatal("actual production raw strings source lacks",want)}
    }
    if strings.Contains(emitted,"from_utf8")||strings.Contains(emitted,"unsafe"){t.Fatal("actual raw strings source changed the byte representation")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_strings_raw.rs"));!os.IsNotExist(err){t.Fatal("unexpected raw strings runtime module",err)}
}

func TestTypedIRStringsRawProviderLeavesReaderOnlyUnchanged(t *testing.T){
    const source=`package main
import "strings"
func main(){r:=strings.NewReader("r\\x00z");println(r.Len())}
`
    p,b,_:=typedIRStringsRawSourceTestProgram(t,source)
    q,err:=prepareTypedIRStringsRawProvider(p,b)
    if q!=nil||err!=nil{t.Fatal("Reader-only source acquired a raw strings owner",err)}
    out:=typedIRStringsRawRunSourceOnly(t,source)
    if info,err:=os.Stat(filepath.Join(out,"src","go_native_string_reader.rs"));err!=nil||!info.Mode().IsRegular(){
        t.Fatal("existing actual Reader-only source asset disappeared",err)
    }
    if _,err:=os.Stat(filepath.Join(out,"src","go_strings_raw.rs"));!os.IsNotExist(err){t.Fatal("Reader-only source acquired raw module",err)}
}

func TestTypedIRStringsRawProviderRejectsMixedReader(t *testing.T){
    p,b,_:=typedIRStringsRawSourceTestProgram(t,`package main
import "strings"
func main(){println(strings.HasPrefix("ac","a"));r:=strings.NewReader("x");println(r.Len())}
`)
    q,err:=prepareTypedIRStringsRawProvider(p,b)
    if q!=nil||err==nil{t.Fatal("mixed strings source acquired raw-only receipt",err)}
}
