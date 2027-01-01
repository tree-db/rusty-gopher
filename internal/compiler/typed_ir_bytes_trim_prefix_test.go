package compiler

import (
    "go/constant"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// The literal "% " is the actual titleBlock TrimPrefix operand. The
// neutral command separately exercises the generic two-local descriptor
// shape, not the Blackfriday parser, startup or full original test.
const typedIRBytesTrimPrefixProgram = `package main
import "bytes"
func trim(a,b []byte) []byte { return bytes.TrimPrefix(a,b) }
func title(a []byte) []byte { return bytes.TrimPrefix(a,[]byte("% ")) }
func row(n int,a,b []byte) {
    r:=trim(a,b)
    sum:=0
    for _,v:=range r { sum=sum*257+int(v) }
    println(n,bytes.HasPrefix(a,b),r==nil,len(r),cap(r),sum)
}
func main() {
    var absent []byte
    empty:=[]byte{}
    a:=[]byte{0,255,65}
    b:=[]byte{0,255}
    other:=[]byte{255}
    row(1,absent,absent)
    row(2,absent,empty)
    row(3,empty,absent)
    row(4,empty,b)
    row(5,a,empty)
    row(6,a,b)
    row(7,a[:2:3],b)
    row(8,a,other)
    back:=[]byte{9,7,8,0,255,6}
    r:=trim(back[1:5:6],back[1:3])
    r[0]=41
    back[4]=7
    println(9,len(r),cap(r),back[3],r[1])
    line:=[]byte{'%',' ','A',0,255}
    t:=title(line)
    t[1]=9
    println(10,len(t),cap(t),t[0],line[3],t[2])
}
`
const typedIRBytesTrimPrefixTape = `1 true true 0 0 0
2 true true 0 0 0
3 true false 0 0 0
4 false false 0 0 0
5 true false 3 3 65600
6 true false 1 1 65
7 true false 0 1 0
8 false false 3 3 65600
9 2 3 41 7
10 3 3 65 9 255
`

func typedIRBytesTrimPrefixPlan(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*typedIRBytesSourceProfile){
    t.Helper()
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,raw:=range map[string]string{
        "go.mod":"module example.invalid/byte-trim-prefix-source\n\ngo 1.26.0\n",
        "main.go":source,
    }{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal(err)}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    profile,err:=authenticateTypedIRBytesSource(p.StockProfile);if err!=nil{t.Fatal(err)}
    return p,b,profile
}

func TestTypedIRBytesTrimPrefixActualSource(t *testing.T){
    p,b,profile:=typedIRBytesTrimPrefixPlan(t,typedIRBytesTrimPrefixProgram)
    q,err:=prepareTypedIRBytesProvider(p,profile,b)
    if err!=nil{t.Fatal(err)}
    if len(q.trimPrefixSites)!=2||len(q.owners)!=1{t.Fatal("different independently checked TrimPrefix/caller roster")}
    locals,literals:=0,0
    for _,r:=range q.trimPrefixSites{
        f:=r.site.caller
        block,row:=r.site.block,r.site.index
        i:=f.Blocks[block].Instrs[row]
        if _,err:=q.checkCall(f,i);err!=nil{t.Fatal(err)}
        e:=irRustEmitter{p:p,fn:f}
        code,handled,err:=q.instruction(e,i)
        if err!=nil||!handled||!strings.Contains(code,"__rg_a.view(Some(__rg_n), None, None)")||
            strings.Contains(code,"append_slice")||strings.Contains(code,"to_vec()"){t.Fatal("different descriptor result",code,err)}
        if r.secondSlot!=0{
            locals++
            // Same-type, same-span consumer unchanged; copied physical
            // first sample points to the other live parameter place.
            first:=&f.Blocks[r.first.block].Instrs[r.first.row]
            second:=f.Blocks[r.second.block].Instrs[r.second.row]
            old:=first.Places
            first.Places=append([]IRPlaceID(nil),second.Places...)
            if err:=verifyTypedIR(p);err!=nil{t.Fatal("not an otherwise valid copied IR control",err)}
            if _,err:=q.checkCall(f,i);err==nil{t.Fatal("copied same-type sample obtained TrimPrefix authority")}
            first.Places=old
        }else{
            literals++
            if r.rawPrefix!="% "{t.Fatal("different actual title-block literal")}
            literal:=&f.Blocks[r.literal.block].Instrs[r.literal.row]
            old:=literal.Constant
            literal.Constant=constant.MakeString("x ")
            if err:=verifyTypedIR(p);err!=nil{t.Fatal("not an otherwise valid copied literal control",err)}
            if _,err:=q.checkCall(f,i);err==nil{t.Fatal("copied literal producer retained TrimPrefix authority")}
            literal.Constant=old
        }
        stable:=p.Entry;p.Entry=0
        _,scopeErr:=q.checkCall(f,i);p.Entry=stable
        if scopeErr==nil{t.Fatal("nonordinary TrimPrefix acquired authority")}
        fID:=i.Span.File
        oldBytes:=p.Files[fID].Source
        p.Files[fID].Source=append(append([]byte(nil),oldBytes...),'\n')
        _,staleErr:=q.checkCall(f,i);p.Files[fID].Source=oldBytes
        if staleErr==nil{t.Fatal("stale physical source retained TrimPrefix authority")}
        if _,err:=q.checkCall(f,i);err!=nil{t.Fatal("restored source/producers refused",err)}
    }
    if locals!=1||literals!=1{t.Fatal("missing both exact proof shapes")}
    if err:=q.revalidateTrimPrefix();err!=nil{t.Fatal(err)}
}

func TestTypedIRBytesTrimPrefixIndependentOwner(t *testing.T){
    p,b,profile:=typedIRBytesTrimPrefixPlan(t,`package main
import "bytes"
func main(){ a:=[]byte{'a'};b:=[]byte{'a'};r:=bytes.TrimPrefix(a,b);println(len(r)) }
`)
    if q,err:=prepareTypedIRBytesProvider(p,profile,b);err==nil||q!=nil||
        !strings.Contains(err.Error(),"existing ordinary HasPrefix owner"){t.Fatal("new TrimPrefix acquired its own import owner",err)}
}

func TestTypedIRBytesTrimPrefixProductionParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/byte-trim-prefix-native",
        func(*testing.T)string{return typedIRBytesTrimPrefixProgram},"",typedIRBytesTrimPrefixTape)
}
