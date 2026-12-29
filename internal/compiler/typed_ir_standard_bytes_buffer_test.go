package compiler

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRBytesBufferOwnedNative = `package main
import("bytes";"io")
func main(){
 var b bytes.Buffer
 p:=&b; alias:=p
 println(1,p.Len(),alias.String()=="")
 src:=[]byte{97,0,255}
 n,e:=alias.Write(src); snapshot:=p.String()
 src[0]=122
 println(2,n,e==nil,p.Len(),p.String()==snapshot,len(snapshot),snapshot[0],snapshot[1],snapshot[2])
 dst:=[]byte{9,8,7,6}
 n,e=p.Read(dst[:2])
 println(3,n,e==nil,dst[0],dst[1],dst[2],dst[3],alias.Len())
 dst[0]=42
 println(4,alias.String()=="\xff",snapshot=="a\x00\xff")
 n,e=alias.Read(nil)
 println(5,n,e==nil,p.Len())
 c,e:=p.ReadByte()
 println(6,c,e==nil,alias.Len())
 n,e=p.Read(dst)
 println(7,n,e==io.EOF,dst[0],dst[1],dst[2],dst[3])
 n,e=p.Read(nil)
 println(8,n,e==nil)
 c,e=p.ReadByte()
 println(9,c,e==io.EOF)
 n,e=alias.Write([]byte("reuse"))
 println(10,n,e==nil,p.String())
 alias.Reset()
 println(11,p.Len(),p.String()=="",snapshot=="a\x00\xff")
 q:=bytes.NewBuffer([]byte("xy")); other:=q
 n,e=q.Read(dst[:1])
 println(12,n,e==nil,dst[0],other.String())
 n,e=other.Write([]byte("z"))
 println(13,n,e==nil,q.String(),q.Len())
 p=q
 n,e=alias.Write([]byte("old"))
 println(14,n,e==nil,alias.String(),p.String())
 n,e=p.Read(dst)
 println(15,n,e==nil,dst[0],dst[1],dst[2],dst[3],other.Len(),bytes.Equal(dst,[]byte{121,122,7,6}))
 n,e=other.Read(dst)
 println(16,n,e==io.EOF)
 empty:=bytes.NewBuffer(nil)
 println(17,empty.Len(),empty.String()=="")
 fresh:=bytes.NewBuffer(make([]byte,0,5))
 n,e=fresh.Write([]byte{0,128,255})
 held:=fresh.String()
 println(18,n,e==nil,len(held),held[0],held[1],held[2],empty.Len())
 fresh.Reset()
 println(19,fresh.Len(),held=="\x00\x80\xff")
 var separate bytes.Buffer
 n,e=separate.Write([]byte("separate"))
 println(20,n,e==nil,separate.String(),alias.String(),empty.Len())
 allocated:=new(bytes.Buffer)
 n,e=allocated.Write([]byte("new"))
 println(21,n,e==nil,allocated.String(),separate.String())
}
`
const typedIRBytesBufferOwnedExpected = `1 0 true
2 3 true 3 true 3 97 0 255
3 2 true 97 0 7 6 1
4 true true
5 0 true 1
6 255 true 0
7 0 true 42 0 7 6
8 0 true
9 0 true
10 5 true reuse
11 0 true true
12 1 true 120 y
13 1 true yz 2
14 3 true old yz
15 2 true 121 122 7 6 0 true
16 0 true
17 0 true
18 3 true 3 0 128 255 0
19 0 true
20 8 true separate old 0
21 3 true new separate
`

func TestTypedIRBytesBufferOwnedNativeParity(t *testing.T){
    typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-owned-bytes-buffer",typedIRBytesBufferOwnedNative,"",typedIRBytesBufferOwnedExpected)
}
func TestTypedIRBytesBufferBytesOnlyEOFNativeParity(t *testing.T){
    const source=`package main
import "bytes"
func main(){
 var b bytes.Buffer
 dst:=make([]byte,1)
 n,a:=b.Read(dst)
 c,z:=b.ReadByte()
 println(1,n,c,a!=nil,z!=nil,a==z)
 n,a=b.Read(nil)
 println(2,n,a==nil)
 n,a=b.Write([]byte{201})
 println(3,n,a==nil,b.Len())
 c,a=b.ReadByte()
 println(4,c,a==nil)
 c,a=b.ReadByte()
 println(5,c,a==z)
}
`
    const expected=`1 0 0 true true true
2 0 true
3 1 true 1
4 201 true
5 0 true
`
    typedIRNumericProductionParityExactStreams(t,"example.invalid/ordinary-bytes-only-eof",source,"",expected)
}
func typedIRBytesBufferTestProgram(t *testing.T,source string)*IRProgram{
    t.Helper()
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,data:=range map[string]string{
        "go.mod":"module example.invalid/ordinary-owned-buffer-checked\n\ngo 1.23\n",
        "main.go":source,
    }{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual checked bytes.Buffer source",err)}
    return p
}
func TestTypedIRBytesBufferOwnedSourceRefusals(t *testing.T){
    cases:=[]struct{name,body,reason string}{
        {"copy",`var b bytes.Buffer; b.Write([]byte("x")); c:=b;println(c.Len())`,"typed bytes.Buffer owned state"},
        {"retained-seed",`seed:=[]byte("abc"); alias:=seed; b:=bytes.NewBuffer(seed);println(b.Len(),alias[0])`,"NewBuffer seed"},
        {"borrowed-view",`var b bytes.Buffer; b.Write([]byte("x")); v:=b.Bytes();println(v[0])`,"unadmitted canonical Buffer method"},
        {"retained-method",`var b bytes.Buffer; read:=b.Read;dst:=make([]byte,1);n,e:=read(dst);println(n,e==nil)`,"retained or non-direct Buffer method value"},
        {"pointer-escape",`var b bytes.Buffer;var x any=&b;println(x==nil)`,"typed bytes.Buffer owned state"},
        {"other-stock-record",`r:=bytes.NewReader([]byte("x"));println(r.Len())`,"native bytes comparison does not own stock named storage type"},
        {"nil-pointer",`var p *bytes.Buffer;println(p.String())`,"typed bytes.Buffer owned state"},
    }
    for _,c:=range cases{t.Run(c.name,func(t *testing.T){
        p:=typedIRBytesBufferTestProgram(t,"package main\nimport \"bytes\"\nfunc main(){"+c.body+"}\n")
        _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil||!strings.Contains(err.Error(),c.reason){t.Fatal("different exact ordinary Buffer ownership refusal",err)}
    })}
}
func TestTypedIRBytesBufferCopiedPreparedSites(t *testing.T){
    p:=typedIRBytesBufferTestProgram(t,`package main
import "bytes"
func main(){
 var b bytes.Buffer
 source:=[]byte("ab")
 b.Write(source)
 dst:=make([]byte,1)
 b.Read(dst)
 q:=bytes.NewBuffer([]byte("xy"))
 println(q.Len(),dst[0])
}
`)
    _,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||stock==nil||stock.bytesBuffer==nil{t.Fatal("actual ordinary Buffer preparation",err)}
    q:=stock.bytesBuffer
    if err=q.revalidate();err!=nil{t.Fatal("actual prepared Buffer receipt",err)}
    var f *IRFunction;var read,write,ctor *IRInstr
    var source IRValueID
    for owner,rows:=range q.sites{for _,site:=range rows{
        if f!=nil&&f!=owner{t.Fatal("different expected single fixture frame")};f=owner
        op:=&owner.Blocks[site.block].Instrs[site.index]
        switch site.name{
        case "read":read=op
        case "write":write=op
        case "new_buffer":ctor=op
        }
    }}
    if f==nil||read==nil||write==nil||ctor==nil||read.Op!=IRMethodRef||write.Op!=IRMethodRef{t.Fatal("exact actual bound Buffer methods and constructor")}
    // The genuine ordinary no-value VarSpec allocated one exact unused
    // declaration-identifier place. A copied additional physical row
    // does not acquire that same source occurrence.
    usedPlaces:=map[IRPlaceID]bool{}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,pl:=range op.Places{usedPlaces[pl]=true}}}
    unused:=IRPlaceID(0)
    for _,pl:=range f.Places[1:]{if q.storage(q.typ(pl.Type))==1&&!usedPlaces[pl.ID]{if unused!=0{t.Fatal("ambiguous actual unused declaration place")};unused=pl.ID}}
    if unused==0{t.Fatal("missing actual no-value declaration identifier place")}
    oldPlaces:=f.Places;copied:=f.Places[unused];copied.ID=IRPlaceID(len(f.Places));f.Places=append(f.Places,copied)
    ordinaryPlace:=verifyTypedIRFunction(p,f);rejectedPlace:=q.revalidate();f.Places=oldPlaces
    if ordinaryPlace!=nil||rejectedPlace==nil||!strings.Contains(rejectedPlace.Error(),"unjoined Buffer storage place")||q.revalidate()!=nil||verifyTypedIRFunction(p,f)!=nil{
        t.Fatalf("ordinary-valid copied duplicate unused Buffer place: %v / %v",ordinaryPlace,rejectedPlace)
    }
    // Both methods have the same ordinary callable argument/result ABI.
    // Substitute the other actual canonical symbol/instance, not an
    // invented malformed method. The previously prepared site must fail.
    oldSymbol,oldInstance:=read.Symbol,read.Instance
    read.Symbol,read.Instance=write.Symbol,write.Instance
    ordinary:=verifyTypedIRFunction(p,f);rejected:=q.revalidate()
    read.Symbol,read.Instance=oldSymbol,oldInstance
    if ordinary!=nil||rejected==nil||q.revalidate()!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("ordinary-valid stale same-ABI Buffer site: %v / %v",ordinary,rejected)}
    var readCall *IRInstr
    for j:=range f.Blocks[1:]{block:=&f.Blocks[j+1];for k:=range block.Instrs{op:=&block.Instrs[k]
        if op.Op==IRCall&&op.Callee==write.Results[0]&&len(op.Inputs)==1{source=op.Inputs[0]}
        if op.Op==IRCall&&op.Callee==read.Results[0]&&len(op.Inputs)==1{readCall=op}
    }}
    if readCall==nil||source==0||!q.same(q.valueType(f,source),q.valueType(f,readCall.Inputs[0])){t.Fatal("exact copied caller argument fixture")}
    originalArg:=readCall.Inputs[0];readCall.Inputs[0]=source
    ordinary=verifyTypedIRFunction(p,f);rejected=q.revalidate();readCall.Inputs[0]=originalArg
    if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),"exact checked Buffer argument sample")||q.revalidate()!=nil||verifyTypedIRFunction(p,f)!=nil{
        t.Fatalf("ordinary-valid stale same-type Buffer argument: %v / %v",ordinary,rejected)
    }
    if source==0||len(ctor.Inputs)!=1||!q.same(q.valueType(f,source),q.valueType(f,ctor.Inputs[0])){t.Fatal("exact earlier same-type retained source sample")}
    old:=ctor.Inputs[0];ctor.Inputs[0]=source
    ordinary=verifyTypedIRFunction(p,f);rejected=q.revalidate();ctor.Inputs[0]=old
    if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),"NewBuffer seed")||q.revalidate()!=nil||verifyTypedIRFunction(p,f)!=nil{
        t.Fatalf("ordinary-valid retained constructor seed: %v / %v",ordinary,rejected)
    }
}

func TestTypedIRImportOnlyOwnedBytesBufferMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    stock:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=stock
    rows,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
        rows[1].role!="stock"||rows[1].owner!=stock{
        t.Fatalf("different fixed capsule inactive Buffer provider census: %v %v",rows,err)
    }
    stock.bytesBuffer=&typedIRBytesBufferProvider{}
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
        !strings.Contains(err.Error(),"owned bytes.Buffer provider is outside dependency capsule scope"){
        t.Fatalf("active ordinary Buffer provider was not refused: %v %v",rows,err)
    }
    stock.bytesBuffer=nil
    // An inconsistent copied nested descriptor is not an inert
    // registry, even when the top-level provider has been cleared.
    stock.bytesProvider=&typedIRBytesProvider{ownedBuffer:&typedIRBytesBufferProvider{}}
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
        !strings.Contains(err.Error(),"owned bytes.Buffer provider is outside dependency capsule scope"){
        t.Fatalf("stale nested ordinary Buffer provider was not refused: %v %v",rows,err)
    }
    stock.bytesProvider=nil
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err!=nil||len(rows)!=2{t.Fatalf("different restored inert capsule census: %v %v",rows,err)}
}
