package compiler

import(
 "bytes"
 "go/constant"
 "go/types"
 "regexp"
 "strings"
 "testing"
)

// Three actual reachable terminal alternatives share the same complete
// source/physical fmt occurrence roster. In no alternative is a source
// diagnostic omitted because an original branch happened to pass.
const typedIRPlainPanicMixedTerminalNeutral=`package main
import "fmt"
type record struct{ N int }
func indexed(es []interface{}, i int){
 r:=record{7}
 panic(fmt.Sprintf("field=%d want=%v",r.N,es[i]))
}
func main(){
 mode:=MODE
 if mode==0{panic(fmt.Sprintf("empty"))}
 if mode==1{indexed([]interface{}{1,"word"},1)}
 a:=new(int)
 alias:=a
 other:=new(int)
 var z *int
 r:=record{7}
 panic(fmt.Sprintf("field=%d p=%p alias=%p other=%p nil=%p",r.N,a,alias,other,z))
}
`

func typedIRPlainPanicMixedTerminalSource(mode string)string{
 return strings.Replace(typedIRPlainPanicMixedTerminalNeutral,"MODE",mode,1)
}

// Process-local addresses are compared only within each raw native or
// Rust observation; all other bytes and exit status must match.
func typedIRPlainPanicMixedPointerOracle(raw []byte)bool{
 m:=regexp.MustCompile(`^panic: field=7 p=(0x[1-9a-f][0-9a-f]{0,15}) alias=(0x[1-9a-f][0-9a-f]{0,15}) other=(0x[1-9a-f][0-9a-f]{0,15}) nil=0x0\n$`).FindSubmatch(raw)
 return len(m)==4&&bytes.Equal(m[1],m[2])&&!bytes.Equal(m[1],m[3])
}
func TestTypedIRPlainPanicMixedTerminalPointerOracle(t *testing.T){
 for _,row:=range []struct{raw string;want bool}{
  {"panic: field=7 p=0x10 alias=0x10 other=0x20 nil=0x0\n",true},
  {"panic: field=7 p=0x10 alias=0x11 other=0x20 nil=0x0\n",false},
  {"panic: field=7 p=0x10 alias=0x10 other=0x10 nil=0x0\n",false},
  {"panic: field=7 p=0x0 alias=0x0 other=0x10 nil=0x0\n",false},
  {"panic: field=8 p=0x10 alias=0x10 other=0x20 nil=0x0\n",false},
 }{if typedIRPlainPanicMixedPointerOracle([]byte(row.raw))!=row.want{t.Fatal("different exact local diagnostic oracle",row)}}
}

func TestTypedIRPlainPanicMixedTerminalActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,mode:=range []string{"0","1","2"}{
  for _,layout:=range []string{"default","readable"}{
   t.Run(mode+"/"+layout,func(t *testing.T){
    source:=typedIRPlainPanicMixedTerminalSource(mode)
    p:=readableStraightActualSource(t,source)
    p.Compiler.typedIRReadableModules=layout=="readable"
    p.Compiler.typedIRReadableLocals=layout=="readable"
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual mixed terminal source",err)}
    f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package);imp,e:=q.actualStockPackage("fmt")
    if src==nil||imp==nil||e!=nil||typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,false)||
     !typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,true)||!typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imp){
     t.Fatal("missing complete distinct mixed terminal receipt",e)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual mixed terminal emission",err)}
    if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(source)){t.Fatal("changed original fixture")}
    raw:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
    if bytes.Count(raw,[]byte("crate::go_fmt_scalar::render("))!=3||
     bytes.Count(raw,[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=3||
     !bytes.Contains(raw,[]byte(".diagnostic_address_bytes()")){t.Fatal("different actual mixed terminal output roster")}
   })
  }
 }
}

func TestTypedIRPlainPanicMixedTerminalCopiedReceipt(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicMixedTerminalSource("2"))
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual mixed terminal source",err)}
 f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package);imp,e:=q.actualStockPackage("fmt")
 if src==nil||imp==nil||e!=nil||!typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,true){
  t.Fatal("actual mixed terminal copied receipt",e)
 }
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,true)
  scope:=typedIRPlainStringPanicScope(p,q,f)
  restore()
  if ordinary!=nil||fresh||scope==nil||verifyTypedIR(p)!=nil||
   !typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,true)||typedIRPlainStringPanicScope(p,q,f)!=nil{
   t.Fatal(label,ordinary,fresh,scope)
  }
 }
 origin:=imp.Scope().Lookup("Sprintf")
 defs:=map[IRValueID]*IRInstr{}
 var site *IRInstr;var block *IRBlock;var at int
 for j:=1;j<len(f.Blocks);j++{
  for k:=range f.Blocks[j].Instrs{
   op:=&f.Blocks[j].Instrs[k]
   for _,v:=range op.Results{defs[v]=op}
  }
 }
 for j:=1;j<len(f.Blocks);j++{
  for k:=range f.Blocks[j].Instrs{
   i:=&f.Blocks[j].Instrs[k]
   if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=origin||len(i.Inputs)!=2{continue}
   form:=defs[i.Inputs[0]]
   if form!=nil&&form.Constant!=nil&&constant.StringVal(form.Constant)=="field=%d p=%p alias=%p other=%p nil=%p"{
    if site!=nil{t.Fatal("duplicate exact terminal control")}
    site=i;block=&f.Blocks[j];at=k
   }
  }
 }
 if site==nil||block==nil||at+1>=len(block.Instrs){t.Fatal("missing exact physical terminal site")}
 format,pack:=defs[site.Inputs[0]],defs[site.Inputs[1]]
 if format==nil||pack==nil||len(pack.Inputs)!=5{t.Fatal("missing actual format/pack")}
 old:=format.Constant;format.Constant=constant.MakeString("copied=%d p=%p alias=%p other=%p nil=%p")
 check("copied literal",func(){format.Constant=old})
 // Same-type pointer pack permutation still type-checks, but it is not
 // the unique checked original argument order.
 originalPack:=*pack
 copiedPack:=typedIRRecoverCopiedInstruction(originalPack)
 copiedPack.Inputs[1],copiedPack.Inputs[3]=copiedPack.Inputs[3],copiedPack.Inputs[1]
 *pack=copiedPack
 check("copied pointer argument order",func(){*pack=originalPack})
 a,b:=defs[pack.Inputs[1]],defs[pack.Inputs[3]]
 if a==nil||b==nil||len(a.Inputs)!=1||len(b.Inputs)!=1{t.Fatal("missing actual pointer boxes")}
 u,v:=defs[a.Inputs[0]],defs[b.Inputs[0]]
 if u==nil||v==nil||len(u.Places)!=1||len(v.Places)!=1{t.Fatal("missing actual pointer source loads")}
 pu,pv:=u.Places[0],v.Places[0]
 if pu==0||pv==0||int(pu)>=len(f.Places)||int(pv)>=len(f.Places)||
  f.Places[pu].Type!=f.Places[pv].Type||f.Places[pu].Symbol==f.Places[pv].Symbol{
  t.Fatal("different actual pointer copied-slot control")
 }
 oldPlace:=f.Places[pu]
 f.Places[pu].Symbol=f.Places[pv].Symbol
 check("copied typed pointer slot",func(){f.Places[pu]=oldPlace})
 // The actual resultless panic occurrence is indispensable.
 original:=block.Instrs
 if at+1!=len(original)-1||original[at+1].Symbol==0||p.Symbols[original[at+1].Symbol].Object!=types.Universe.Lookup("panic"){t.Fatal("missing actual terminal sink")}
 block.Instrs=original[:at+1]
 check("copied omitted panic",func(){block.Instrs=original})
}

func TestTypedIRPlainPanicMixedTerminalAdjacent(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,body string}{
  {"nonterminal",`s:=fmt.Sprintf("x=%d",7);println(s);panic("stop")`},
  {"other-fmt",`fmt.Printf("x=%d",7);panic(fmt.Sprintf("done"))`},
  {"pointer-escape",`a:=new(int);v:=fmt.Sprintf("p=%p",a);println(v);panic("stop")`},
  {"bad-directive",`a:=new(int);panic(fmt.Sprintf("p=%#p",a))`},
  {"callback",`panic(fmt.Sprintf("%v",word(7)))`},
 }{
  t.Run(row.name,func(t *testing.T){
   source:="package main\nimport \"fmt\"\ntype word int\nfunc(w word)String()string{return \"word\"}\nfunc main(){"+row.body+"}"
   p:=readableStraightActualSource(t,source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil{
    if row.name=="nonterminal"||row.name=="other-fmt"{t.Fatal("ordinary formatter should already own restricted adjacent operations",err)}
    return // selected ordinary preparation may refuse first
   }
   if q==nil{t.Fatal("missing ordinary planner")}
   f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package);imp,e:=q.actualStockPackage("fmt")
   if src==nil||imp==nil||e!=nil{t.Fatal("missing actual canonical fmt owner",e)}
   if typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,true){t.Fatal("unproved terminal mode adjacent acquired authority")}
  })
 }
}

func TestTypedIRPlainPanicMixedTerminalScalarProductionParity(t *testing.T){
 for _,row:=range []struct{mode,stderr string}{
  {"0","panic: empty\n"},{"1","panic: field=7 want=word\n"},
 }{
  t.Run(row.mode,func(t *testing.T){
   const module="example.test/terminal-mixed"
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRPlainPanicMixedTerminalSource(row.mode)},
    aliases:map[string]string{module:"terminal_mixed"},packages:map[string]string{"main.go":module},
    expectedStderr:row.stderr,expectedExit:2,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{
      raw:=readFile(dir,"src/go/main.rs")
      if bytes.Count(raw,[]byte("crate::go_fmt_scalar::render("))!=3||
       bytes.Count(raw,[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=3||
       !bytes.Contains(raw,[]byte(".diagnostic_address_bytes()")){t.Fatal("different actual mixed terminal emitted roster")}
     }
    },
   })
  })
 }
}
// The mode2 fatal pointer oracle above deliberately does not reuse a
// fixed-byte stderr comparator. Its actual separate native/Go-free
// runner must compare raw within-process alias/nil relations and exact
// nonaddress bytes, without adding a shared harness normalization.

// The suffix proof has a separate discriminating whole-import test.
// Existing simple formatter owners may independently accept the same
// geometry, so emission alone cannot establish this new mixed receipt.
const typedIRPlainPanicTerminalReturnNeutral = `package main
import "fmt"
type record struct{ N int }
func indexed(es []interface{}, i int){
 r:=record{7}
 panic(fmt.Sprintf("field=%d want=%v",r.N,es[i]))
}
func check(x int) bool {
 if x==7 {
  panic(fmt.Sprintf("x=%d q=%q",x,"checked"))
  SUFFIX
 }
 return true
}
func main(){
 mode:=MODE
 if mode==0{
  if check(0){println("normal")}
  return
 }
 if mode==1{check(7);return}
 if mode==2{panic(fmt.Sprintf("empty"))}
 if mode==3{indexed([]interface{}{1,"word"},1)}
 r:=record{7}
 a:=new(int)
 alias:=a
 other:=new(int)
 var z *int
 panic(fmt.Sprintf("field=%d p=%p alias=%p other=%p nil=%p",r.N,a,alias,other,z))
}
`

func typedIRPlainPanicTerminalReturnNeutralSource(mode,suffix string)string{
 return strings.NewReplacer("MODE",mode,"SUFFIX",suffix).Replace(typedIRPlainPanicTerminalReturnNeutral)
}

// Fixture lookup only: the implementation must derive source and physical
// owner identities independently, never match any of these fixture names.
func typedIRPlainPanicTerminalReturnFixtureSite(t *testing.T,p *IRProgram,imp *types.Package)(*IRFunction,*IRBlock,int,*Package){
 t.Helper()
 var f *IRFunction;var block *IRBlock;at:=-1
 for _,fn:=range p.Functions{
  if fn.Decl==nil||fn.Decl.Name.Name!="check"{continue}
  if f!=nil{t.Fatal("duplicate actual fixture frame")}
  f=fn
  for j:=1;j<len(fn.Blocks);j++{
   for k,i:=range fn.Blocks[j].Instrs{
    if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=imp.Scope().Lookup("Sprintf"){continue}
    if block!=nil{t.Fatal("duplicate actual fixture formatter")}
    block=&fn.Blocks[j];at=k
   }
  }
 }
 if f==nil||block==nil||at<0||at+1>=len(block.Instrs){t.Fatal("missing actual fixture owner/sink")}
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Info==nil{t.Fatal("missing actual fixture source")}
 actual:=block.Instrs[at+1]
 if actual.Symbol==0||int(actual.Symbol)>=len(p.Symbols)||p.Symbols[actual.Symbol].Object!=types.Universe.Lookup("panic"){t.Fatal("missing actual immediate canonical panic")}
 return f,block,at,src
}

func TestTypedIRPlainPanicMixedTerminalReturnSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,mode,suffix string;wantSuffix,wantMixed bool}{
  {"ordinary","0","return false",true,true},
  {"fatal","1","return false",true,true},
  {"other-constant","1","return true",true,true},
  {"extra-effect","1",`println("post");return false`,false,false},
  {"reachable-alternative","0","",false,true},
 }{
  for _,layout:=range []string{"default","readable"}{
   t.Run(row.name+"/"+layout,func(t *testing.T){
    source:=typedIRPlainPanicTerminalReturnNeutralSource(row.mode,row.suffix)
    p:=readableStraightActualSource(t,source)
    p.Compiler.typedIRReadableModules=layout=="readable"
    p.Compiler.typedIRReadableLocals=layout=="readable"
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary mixed source",err)}
    imp,e:=q.actualStockPackage("fmt")
    if imp==nil||e!=nil{t.Fatal("missing canonical fmt",e)}
    f,b,at,src:=typedIRPlainPanicTerminalReturnFixtureSite(t,p,imp)
    panicSource:=typedIRRecoverSourceCall(p,f,b.Instrs[at+1],false)
    if panicSource==nil{t.Fatal("missing actual checked source panic")}
    if got:=typedIRPlainPanicTerminalBoolReturn(p,q,src,f,*b,at+1,panicSource);got!=row.wantSuffix{t.Fatal("different exact new suffix receipt",got,row.wantSuffix)}
    if typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,false){t.Fatal("legacy total leaf unexpectedly grants mixed fixture")}
    if got:=typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,true);got!=row.wantMixed{t.Fatal("different whole mixed import proof",got,row.wantMixed)}
    if !row.wantMixed{return} // independent old owners do not establish this receipt
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual mixed source emission",err)}
    if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(source)){t.Fatal("changed fixture source")}
    raw:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
    if bytes.Count(raw,[]byte("crate::go_fmt_scalar::render("))!=4||
       bytes.Count(raw,[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=4||
       !bytes.Contains(raw,[]byte(".diagnostic_address_bytes()")){t.Fatal("different actual emitted mixed panic roster")}
   })
  }
 }
}

func TestTypedIRPlainPanicMixedTerminalReturnCopies(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicTerminalReturnNeutralSource("1","return false"))
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary copied control source",err)}
 imp,e:=q.actualStockPackage("fmt");if imp==nil||e!=nil{t.Fatal(e)}
 f,b,at,src:=typedIRPlainPanicTerminalReturnFixtureSite(t,p,imp)
 panicSource:=typedIRRecoverSourceCall(p,f,b.Instrs[at+1],false)
 if panicSource==nil||at+2!=len(b.Instrs)-1||len(b.Term.Inputs)!=1{t.Fatal("different actual constant return geometry")}
 sample:=&b.Instrs[at+2]
 if sample.Op!=IRConst||sample.Constant==nil||sample.Constant.Kind()!=constant.Bool||
    constant.BoolVal(sample.Constant)||len(sample.Results)!=1||sample.Results[0]!=b.Term.Inputs[0]{t.Fatal("different actual checked constant return")}
 id:=sample.Results[0]
 if id==0||int(id)>=len(f.Values){t.Fatal("missing actual return value descriptor")}
 suffix:=func()bool{return typedIRPlainPanicTerminalBoolReturn(p,q,src,f,*b,at+1,panicSource)}
 mixed:=func()bool{return typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,imp,true)}
 if !suffix()||!mixed(){t.Fatal("missing actual initial complete receipt")}
 check:=func(label string,ordinaryValid bool,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p);s,m:=suffix(),mixed()
  restore()
  if ordinaryValid&&ordinary!=nil||s||m||verifyTypedIR(p)!=nil||!suffix()||!mixed(){
   t.Fatal(label,"ordinary",ordinary,"suffix",s,"mixed",m)
  }
 }
 old:=sample.Constant;sample.Constant=constant.MakeBool(true)
 check("same-type copied bool",true,func(){sample.Constant=old})
 oldSpan:=sample.Span;sample.Span=b.Term.Span
 check("copied producer source span",false,func(){sample.Span=oldSpan})
 oldValue:=f.Values[id];f.Values[id].Span=b.Term.Span
 check("copied typed value source span",false,func(){f.Values[id]=oldValue})
 oldTerm:=b.Term
 b.Term.Span=sample.Span
 check("copied return source span",false,func(){b.Term=oldTerm})
 // A source-rejoined extra effect is tested above. This copied terminator
 // is structurally invalid and separately recorded as such, not a claim
 // about ordinary verifier-valid alternate CFG.
 b.Term.Targets=[]IRBlockID{f.Entry}
 check("copied forbidden return target",false,func(){b.Term=oldTerm})
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored source emission",err)}
}

// Runtime qualification of the independently proved constant-return
// suffix in the mixed terminal owner: the normal path returns, and
// the selected failure path terminates before its unreachable return.
func TestTypedIRPlainPanicMixedTerminalReturnProductionParity(t *testing.T){
 for _,row:=range []struct{mode,stderr string;status int}{
  {"0","normal\n",0},
  {"1","panic: x=7 q=\"checked\"\n",2},
 }{
  t.Run(row.mode,func(t *testing.T){
   const module="example.test/terminal-return-mixed"
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRPlainPanicTerminalReturnNeutralSource(row.mode,"return false")},
    aliases:map[string]string{module:"terminal_return_mixed"},packages:map[string]string{"main.go":module},
    expectedExit:row.status,expectedStderr:row.stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     for _,dir:=range []string{plain,readable}{
      raw:=readFile(dir,"src/go/main.rs")
      if bytes.Count(raw,[]byte("crate::go_fmt_scalar::render("))!=4||
       bytes.Count(raw,[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=4||
       !bytes.Contains(raw,[]byte(".diagnostic_address_bytes()")){t.Fatal("different actual mixed terminal return source roster")}
     }
    },
   })
  })
 }
}
