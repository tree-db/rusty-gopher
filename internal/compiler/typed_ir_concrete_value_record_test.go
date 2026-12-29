package compiler

import(
 "go/token"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRConcreteValueRecordOnlySource=`package main
type Cell[T ~complex64|~complex128] struct{ V T }
func main(){
 a:=Cell[complex64]{V:2-3i}
 b:=a
 b.V=3-1i
 println(a.V==2-3i,b.V==3-1i)
 c:=Cell[complex128]{V:5+2i}
 d:=c
 d.V=c.V+3-4i
 println(c.V==5+2i,d.V==8-2i)
}
`
const typedIRConcreteValueMethodSource=`package main
type Complex interface{ ~complex64 | ~complex128 }
type Cell[T Complex] struct{ V T }
type C64 complex64
type C128 complex128
func (x Cell[T]) Add(v T) Cell[T] { return Cell[T]{V:x.V+v} }
func pair[T Complex](a,b Cell[T]) (Cell[T],Cell[T]) { return a.Add(b.V),a }
func main(){
 a:=Cell[C64]{V:C64(2-3i)}
 b:=a
 b.V+=C64(1+2i)
 println(a.V==C64(2-3i),b.V==C64(3-1i))
 x,y:=pair(Cell[C128]{V:C128(5+2i)},Cell[C128]{V:C128(-2-4i)})
 println(x.V==C128(3-2i),y.V==C128(5+2i))
 z:=Cell[complex128]{V:1+2i}
 z=z.Add(2+4i)
 println(z.V==3+6i)
}
`
const typedIRConcreteValueArrayMethodSource=`package main
type Number interface{ ~complex64 | ~complex128 }
type Packet[T Number] struct{
 Coeff [2]T
 Code int
}
func(p Packet[T]) First() T { return p.Coeff[0] }
func(p Packet[T]) Change(v T) Packet[T] { p.Coeff[0]=v; p.Code++; return p }
type Readable[T Number] interface{ First() T }
func sum[T Number,U Readable[T]](a,b U) T { return a.First()+b.First() }
func main(){
 p:=Packet[complex64]{Coeff:[2]complex64{2+3i,-4+2i},Code:7}
 q:=p.Change(6-1i)
 println(p.Coeff[0]==2+3i,p.Coeff[1]==-4+2i,p.Code==7,q.Coeff[0]==6-1i,q.Coeff[1]==-4+2i,q.Code==8)
 a:=Packet[complex128]{Coeff:[2]complex128{1+2i,9-6i},Code:3}
 b:=Packet[complex128]{Coeff:[2]complex128{-3+5i,-8+4i},Code:11}
 println(sum[complex128](a,b)==-2+7i,a.Coeff[1]==9-6i,b.Coeff[1]==-8+4i)
}
`

// Distinct ordinary source roots: instantiated storage alone, concrete
// free/value methods across named scalar widths, and an independent
// fixed-array record with mutable value-copy receiver plus method-only
// constraint dispatch. No fixture name grants a representation.
func TestTypedIRConcreteValueRecordOrdinaryProductionParity(t *testing.T){
 for _,row:=range []struct{name,source,stderr string}{
  {"record",typedIRConcreteValueRecordOnlySource,"true true\ntrue true\n"},
  {"method",typedIRConcreteValueMethodSource,"true true\ntrue true\ntrue\n"},
  {"array-method",typedIRConcreteValueArrayMethodSource,"true true true true true true\ntrue true true\n"},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRNumericProductionParityExactSourceFirst(t,"example.test/concrete-value-"+row.name,func(*testing.T)string{return row.source},"",row.stderr)
  })
 }
}

func TestTypedIRConcreteValueRecordBoundMethodSourceAndCopiedReceipt(t *testing.T){
 p:=readableStraightActualSource(t,typedIRConcreteValueArrayMethodSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual ordinary concrete record",err)}
 b:=stock.bindings
 if b==nil||b.Graph==nil{t.Fatal("missing actual concrete instance graph")}
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
 if err!=nil||!selected{t.Fatal("actual concrete record finite storage profile",err)}
 var frame *IRFunction
 for _,f:=range p.Functions{
  if f.Decl!=nil&&f.Decl.Name.Name=="sum"{
   if frame!=nil{t.Fatal("different actual concrete constraint-call frame census")}
   frame=f
  }
 }
 if frame==nil||!typedIRProvedConcreteValueFrame(b,frame){t.Fatal("missing actual checked concrete generic frame")}
 type site struct{block IRBlockID;index int;ctor typedIRStaticCallablePosition}
 var calls []site
 ix:=newTypedIRStaticCallableIndex(b,frame,newTypedIRRecursiveMethodFileIndex(p))
 for _,block:=range frame.Blocks[1:]{
  for j,op:=range block.Instrs{
   if op.Op!=IRCall||op.Callee==0{continue}
   edge,ok:=typedIRProvedImmediateValueRecordMethod(b,frame,op,ix)
   if !ok{t.Fatal("different actual original immediate method-value/receiver proof")}
   calls=append(calls,site{block.ID,j,typedIRStaticCallablePosition{edge.constructorBlock,edge.constructorIndex}})
  }
 }
 if len(calls)!=2||calls[0].block!=calls[1].block{t.Fatal("different distinct bound receiver source calls")}
 first,second:=calls[0],calls[1]
 firstCall:=frame.Blocks[first.block].Instrs[first.index]
 secondRow:=&frame.Blocks[second.block].Instrs[second.index]
 firstCtor:=frame.Blocks[first.ctor.block].Instrs[first.ctor.index]
 secondCtor:=&frame.Blocks[second.ctor.block].Instrs[second.ctor.index]
 if len(firstCtor.Inputs)!=1||len(secondCtor.Inputs)!=1||firstCall.Callee==secondRow.Callee||
     firstCtor.Inputs[0]==secondCtor.Inputs[0]{t.Fatal("missing distinct actual by-value receiver samples")}
 // Same concrete callable type and earlier dominating SSA, but not the
 // original second call's constructor. The first source method now has
 // two consumers. The generic verifier still owns ordinary typed SSA.
 oldCall:=*secondRow
 copyCall:=typedIRMethodSiteCloneInstruction(oldCall);copyCall.Callee=firstCall.Callee
 *secondRow=copyCall
 ordinary:=verifyTypedIR(p)
 _,admitted:=typedIRProvedValueRecordMethodRows(b,frame)
 *secondRow=oldCall
 if ordinary!=nil||admitted{t.Fatal("copied prior same-signature method value was not an isolated refused control",ordinary,admitted)}
 // Retarget just the second original bound method's sampled receiver
 // to the earlier same-type receiver SSA. Receiver source/chronology
 // receipt, not the display type, must reject this copy.
 oldCtor:=*secondCtor
 copyCtor:=typedIRMethodSiteCloneInstruction(oldCtor);copyCtor.Inputs[0]=firstCtor.Inputs[0]
 *secondCtor=copyCtor
 ordinary=verifyTypedIR(p)
 _,admitted=typedIRProvedValueRecordMethodRows(b,frame)
 *secondCtor=oldCtor
 if ordinary!=nil||admitted{t.Fatal("copied earlier same-type receiver was not an isolated refused control",ordinary,admitted)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("restored actual concrete record",err)}
 selected,err=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
 if err!=nil||!selected{t.Fatal("restored original concrete value method profile",err)}
}


// Independent ordinary value-method argument and ignored-result source
// witnesses. Keep the two actual source shapes distinct so one failed
// predicate cannot masquerade as the other.
const typedIRConcreteValueMethodComputedComplexSource=`package main
type Carrier[T any] struct { Value T; Mark int }
func (c Carrier[T]) Change(next T) T { c.Value=next; println(c.Mark); return c.Value }
func main(){
 p:=Carrier[complex64]{Value:9+2i,Mark:17}
 z,w:=complex64(8+4i),complex64(2+1i)
 got:=p.Change(z-w)
 println(int(real(got)),int(imag(got)),int(real(p.Value)),int(imag(p.Value)))
}
`
const typedIRConcreteValueMethodDiscardedResultSource=`package main
type Parcel[T any] struct { Data T; Serial int }
func (p Parcel[T]) Replace(next T) T { println(p.Serial); p.Data=next; return p.Data }
func main(){
 p:=Parcel[complex128]{Data:9-3i,Serial:27}
 p.Replace(complex128(6-1i))
 println(int(real(p.Data)),int(imag(p.Data)))
 x:=p.Replace(complex128(5+2i))
 println(int(real(x)),int(imag(x)),int(real(p.Data)),int(imag(p.Data)))
}
`

func TestTypedIRConcreteValueRecordComputedAndDiscardedProductionParity(t *testing.T){
 for _,row:=range []struct{name,source,stderr string}{
  {"computed-complex",typedIRConcreteValueMethodComputedComplexSource,"17\n6 3 9 2\n"},
  {"discarded-result",typedIRConcreteValueMethodDiscardedResultSource,"27\n9 -3\n27\n5 2 9 -3\n"},
 }{t.Run(row.name,func(t *testing.T){
  typedIRNumericProductionParityExactSourceFirst(t,"example.test/concrete-value-"+row.name,func(*testing.T)string{return row.source},"",row.stderr)
 })}
}

func TestTypedIRConcreteValueRecordComputedAndDiscardedPhysicalControls(t *testing.T){
 for _,row:=range []struct{name,source string}{
  {"computed-complex",typedIRConcreteValueMethodComputedComplexSource},
  {"discarded-result",typedIRConcreteValueMethodDiscardedResultSource},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual ordinary concrete record method",err)}
  b:=stock.bindings
  if b==nil||b.Graph==nil{t.Fatal("missing actual concrete instance graph")}
  selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
  if err!=nil||!selected{t.Fatal("actual concrete record method profile",err)}
  f:=readableStraightActualFunction(t,p,"main")
  ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("missing checked method caller index")}
  var computed,discarded,materialized *IRInstr
  calls:=0
  for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
   i:=&block.Instrs[j]
   if i.Op!=IRCall||i.Callee==0{continue}
   edge,ok:=typedIRProvedImmediateValueRecordMethod(b,f,*i,ix)
   if !ok||edge==nil{t.Fatal("missing actual immediate value-record method")}
   calls++
   if row.name=="computed-complex"{
    if edge.discardedResults||len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("different computed method ABI")}
    if _,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,*i,ix);e!=nil{t.Fatal("existing materialized static callable edge changed",e)}
    producer,ok:=ix.producer(i.Inputs[0])
    at:=ix.positions[i.Inputs[0]]
    if !ok||producer.Op!=IRBinary||producer.Token!=token.SUB||len(producer.Inputs)!=2{t.Fatal("missing exact sampled noncommutative complex argument")}
    computed=&f.Blocks[at.block].Instrs[at.index]
   }else if len(i.Results)==0{
    if !edge.discardedResults||discarded!=nil{t.Fatal("different actual source statement discard")}
    if _,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,*i,ix);e==nil{t.Fatal("old ordinary static edge acquired discard permission")}
    discarded=i
   }else{
    if edge.discardedResults||materialized!=nil||len(i.Results)!=1{t.Fatal("different actual materialized method")}
    if _,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,*i,ix);e!=nil{t.Fatal("existing materialized static edge changed",e)}
    materialized=i
   }
  }}
  if row.name=="computed-complex"{
   if calls!=1||computed==nil{t.Fatal("different actual computed method census")}
   old:=*computed
   copied:=typedIRMethodSiteCloneInstruction(old)
   copied.Inputs[0],copied.Inputs[1]=copied.Inputs[1],copied.Inputs[0]
   *computed=copied
   ordinary:=verifyTypedIR(p)
   _,admitted:=typedIRProvedValueRecordMethodRows(b,f)
   *computed=old
   if ordinary!=nil||admitted{t.Fatal("same-type swapped complex source operands not isolated and refused",ordinary,admitted)}
  }else{
   if calls!=2||discarded==nil||materialized==nil{t.Fatal("different actual independent discard/materialized census")}
   oldValues,oldCall:=f.Values,*discarded
   fresh:=IRValueID(len(f.Values))
   typ:=f.Values[materialized.Results[0]].Type
   f.Values=append(append([]IRValue(nil),f.Values...),IRValue{ID:fresh,Type:typ,Span:oldCall.Span})
   copied:=typedIRMethodSiteCloneInstruction(oldCall)
   copied.Results=[]IRValueID{fresh}
   *discarded=copied
   ordinary:=verifyTypedIR(p)
   _,admitted:=typedIRProvedValueRecordMethodRows(b,f)
   *discarded=oldCall
   f.Values=oldValues
   if ordinary!=nil||admitted{t.Fatal("fabricated unused result for source-discard statement not isolated and refused",ordinary,admitted)}
  }
  if err=verifyTypedIR(p);err!=nil{t.Fatal("restored actual concrete value method",err)}
  selected,err=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
  if err!=nil||!selected{t.Fatal("restored actual computed/discarded method profile",err)}
 })}
}

func TestTypedIRConcreteValueRecordAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=[]struct{name,source string}{
  {"retained",`package main
type Box[T ~complex64] struct{ X T }
func(b Box[T]) Read() T{return b.X}
func main(){b:=Box[complex64]{3+2i}; f:=b.Read; println(f()==3+2i)}
`},
  {"pointer-method",`package main
type Box[T ~complex64] struct{ X T }
func(b *Box[T]) Write(v T){b.X=v}
func main(){b:=Box[complex64]{3+2i};b.Write(1+2i);println(b.X==1+2i)}
`},
  {"generic-slice",`package main
type Row[T ~complex64] []T
func main(){r:=Row[complex64]{1+2i}; println(r[0]==1+2i)}
`},
  {"generic-map",`package main
type Row[T ~complex64] map[int]T
func main(){r:=Row[complex64]{0:1+2i};println(r[0]==1+2i)}
`},
  {"generic-pointer-field",`package main
type Box[T ~complex64] struct{ X *T }
func main(){x:=complex64(1+2i);b:=Box[complex64]{&x};println(*b.X==x)}
`},
  {"worker",`package main
type Box[T ~complex64] struct{ X T }
func(b Box[T]) Read() T{return b.X}
func main(){b:=Box[complex64]{3+2i};go func(){println(b.Read()==3+2i)}()}
`},
 }
 for _,row:=range cases{t.Run(row.name,func(t *testing.T){
  dir:=typedIRScalarBinarySearchFixture(t,row.source)
  out:=filepath.Join(t.TempDir(),"generated")
  var got any
  func(){defer func(){got=recover()}();_ = runTypedIR(dir,".",out,"none","","omit")}()
  reject,ok:=got.(Reject)
  if !ok||reject.Code!="typed-ir-unsupported"||strings.TrimSpace(reject.Detail)==""{
   t.Fatalf("different adjacent source refusal: %#v",got)
  }
  if _,err:=os.Stat(out);!os.IsNotExist(err){t.Fatal("adjacent refused source emitted output",err)}
 })}
}

const typedIRConcreteValueMethodIncomingDynamicSource=`package main
type Cell[T any] struct { Value T; Mark int }
func (c Cell[T]) Read() T { println(c.Mark); return c.Value }
type Reader interface { Read() int }
func main(){
  z:=complex64(3+4i)
  c:=Cell[int]{Value:8,Mark:17}
  var r Reader=c
  println(r.Read(),int(real(z)),int(imag(z)))
}
`
const typedIRConcreteValueMethodIncomingDirectControlSource=`package main
type Cell[T any] struct { Value T; Mark int }
func (c Cell[T]) Read() T { println(c.Mark); return c.Value }
func main(){
  z:=complex64(3+4i)
  c:=Cell[int]{Value:8,Mark:17}
  println(c.Read(),int(real(z)),int(imag(z)))
}
`
const typedIRConcreteValueMethodIncomingNonComplexControlSource=`package main
type Cell[T any] struct { Value T; Mark int }
func (c Cell[T]) Read() T { println(c.Mark); return c.Value }
type Reader interface { Read() int }
func main(){
  c:=Cell[int]{Value:8,Mark:17}
  var r Reader=c
  println(r.Read())
}
`

func TestTypedIRConcreteValueMethodIncomingDynamicOwnership(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRConcreteValueMethodIncomingDynamicSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||stock.bindings==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual mixed dynamic value-method program",err)}
 if len(q.methodSymbols)!=1{t.Fatal("missing exact actual incoming dynamic method census")}
 for _,sym:=range q.methodSymbols{
  f:=p.Function(sym)
  if f==nil||f.Receiver==0||!typedIRProvedConcreteValueFrame(stock.bindings,f){t.Fatal("missing actually bound new concrete generic value-method frame")}
 }
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
 if selected||err==nil||err.Error()!="typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"{
  t.Fatal("unproved incoming dynamic value-method frame acquired ordinary complex ownership",selected,err)
 }
 // The actual profile is selected elsewhere in this source, not by a
 // complex interface operand. Preserve the public source refusal.
 dir:=typedIRScalarBinarySearchFixture(t,typedIRConcreteValueMethodIncomingDynamicSource)
 out:=filepath.Join(t.TempDir(),"generated")
 var got any
 func(){defer func(){got=recover()}();_ = runTypedIR(dir,".",out,"none","","omit")}()
 reject,ok:=got.(Reject)
 if !ok||reject.Code!="typed-ir-unsupported"||reject.Detail!="typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"{
  t.Fatalf("different incoming dynamic source refusal: %#v",got)
 }
 if _,err:=os.Stat(out);!os.IsNotExist(err){t.Fatal("refused incoming dynamic source emitted output",err)}
}

// Exact direct complex-profile contrast and independently admitted
// noncomplex dynamic-interface path remain ordinary native/Rust parity.
func TestTypedIRConcreteValueMethodIncomingDynamicControlsParity(t *testing.T){
 for _,row:=range []struct{name,source,stderr string}{
  {"direct-complex-control",typedIRConcreteValueMethodIncomingDirectControlSource,"17\n8 3 4\n"},
  {"noncomplex-dynamic-control",typedIRConcreteValueMethodIncomingNonComplexControlSource,"17\n8\n"},
 }{t.Run(row.name,func(t *testing.T){
  typedIRNumericProductionParityExactSourceFirst(t,"example.test/concrete-value-"+row.name,func(*testing.T)string{return row.source},"",row.stderr)
 })}
}

const typedIRConcreteValueMethodInitFileA=`package main
type Cell[T any] struct { Value T; Mark int }
func (c Cell[T]) Replace(next T) T { c.Value=next; println(c.Mark); return c.Value }
var seed=Cell[complex64]{Value:9+2i,Mark:17}
var first=seed.Replace(complex64(3-4i))
`
const typedIRConcreteValueMethodInitFileB=`package main
var second=seed.Replace(complex64(5+6i))
func main(){
 println(int(real(first)),int(imag(first)),int(real(second)),int(imag(second)))
 println(int(real(seed.Value)),int(imag(seed.Value)))
}
`
const typedIRConcreteValueMethodInitModule="example.test/ordinary-record-method-init-multifile"

func typedIRConcreteValueMethodInitSource()map[string]string{
 return map[string]string{"a.go":typedIRConcreteValueMethodInitFileA,"b.go":typedIRConcreteValueMethodInitFileB}
}

func TestTypedIRConcreteValueMethodMultiFileInitProductionParity(t *testing.T){
 typedIRNumericProductionParityExactMultiFileSourceFirst(t,typedIRConcreteValueMethodInitModule,typedIRConcreteValueMethodInitSource(),"b.go","","17\n17\n3 -4 5 6\n9 2\n")
}

func TestTypedIRConcreteValueMethodMultiFileInitPhysicalSourceOwner(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 dir:=t.TempDir()
 sources:=typedIRConcreteValueMethodInitSource()
 sources["go.mod"]="module "+typedIRConcreteValueMethodInitModule+"\n\ngo 1.26.0\n"
 for name,raw:=range sources{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil||p.Compiler==nil||p.archiveSource!=nil||p.Entry==0{t.Fatal("different actual ordinary multi-file initializer",err)}
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||stock.bindings==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual checked initializer graph",err)}
 b:=stock.bindings
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("missing actual source command entry")}
 var f *IRFunction
 for _,candidate:=range p.Functions{
  if candidate!=nil&&candidate.InitOwner&&candidate.Package==entry.Package{
   if f!=nil{t.Fatal("different actual package initializer owner census")}
   f=candidate
  }
 }
 if f==nil{t.Fatal("missing actual synthetic package initializer")}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 if newTypedIRStaticCallableIndex(b,f,files)!=nil{t.Fatal("ordinary declaration index acquired startup authority")}
 rows,ok:=typedIRProvedValueRecordMethodRows(b,f)
 if !ok||len(rows)!=4{t.Fatal("different physical two-method initializer census",ok,len(rows))}
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
 if err!=nil||!selected{t.Fatal("actual ordinary multi-file complex value initializer",err)}
 var calls []*IRInstr
 seenFiles:=map[IRFileID]bool{}
 for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
  i:=&block.Instrs[j]
  if i.Op!=IRCall||i.Callee==0{continue}
  index:=typedIRValueRecordInitStaticIndex(b,f,i.Span.File,files)
  if index==nil||index.base.sourceFile!=i.Span.File{t.Fatal("missing exact independent initializer file index")}
  edge,yes:=typedIRProvedImmediateValueRecordMethod(b,f,*i,index)
  if !yes||!typedIRValueRecordInitSourceOwnsCall(index,edge,*i)||seenFiles[i.Span.File]{t.Fatal("different source owner of independent initializer argument")}
  seenFiles[i.Span.File]=true
  calls=append(calls,i)
 }}
 if len(calls)!=2||len(seenFiles)!=2{t.Fatal("missing distinct actual checked initializer call files")}
 // The selected callee SSA, result and ordered arguments still match.
 // A copied second invocation claiming the first file's actual call
 // source must not join the checked initializer source/physical receipt.
 saved:=*calls[1]
 changed:=typedIRMethodSiteCloneInstruction(saved);changed.Span=calls[0].Span
 *calls[1]=changed
 ordinary:=verifyTypedIR(p)
 _,accepted:=typedIRProvedValueRecordMethodRows(b,f)
 *calls[1]=saved
 if ordinary!=nil||accepted{t.Fatal("copied initializer file/source not isolated and refused",ordinary,accepted)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("restored actual initializer",err)}
 rows,ok=typedIRProvedValueRecordMethodRows(b,f)
 if !ok||len(rows)!=4{t.Fatal("restored complete initializer ownership",ok,len(rows))}
}

const typedIRConcreteValueMethodTupleArgumentSource=`package main
type Packet[T any] struct { First, Second T; Mark int }
func (p Packet[T]) Replace(a,b T) Packet[T] { println(p.Mark);p.First=a;p.Second=b;return p }
func pair() (complex64,complex64) {println(19);return 3+4i,-5+6i}
func main(){
 p:=Packet[complex64]{First:9+2i,Second:7-3i,Mark:27}
 q:=p.Replace(pair())
 println(int(real(q.First)),int(imag(q.First)),int(real(q.Second)),int(imag(q.Second)))
 println(int(real(p.First)),int(imag(p.First)),int(real(p.Second)),int(imag(p.Second)))
}
`

func TestTypedIRConcreteValueMethodTupleArgumentProductionParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/concrete-value-tuple-argument",func(*testing.T)string{return typedIRConcreteValueMethodTupleArgumentSource},"","19\n27\n3 4 -5 6\n9 2 7 -3\n")
}
func TestTypedIRConcreteValueMethodTupleArgumentPhysicalReceipt(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRConcreteValueMethodTupleArgumentSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||stock.bindings==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual tuple argument graph",err)}
 b:=stock.bindings
 f:=readableStraightActualFunction(t,p,"main")
 files:=newTypedIRRecursiveMethodFileIndex(p)
 index:=newTypedIRStaticCallableIndex(b,f,files)
 if index==nil{t.Fatal("missing actual tuple argument source frame")}
 var invoke *IRInstr
 var edge *typedIRStaticCallableEdge
 for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
  i:=&block.Instrs[j]
  if i.Op!=IRCall||i.Callee==0{continue}
  if invoke!=nil{t.Fatal("different actual immediate tuple argument census")}
  var ok bool
  edge,ok=typedIRProvedImmediateValueRecordMethod(b,f,*i,index)
  if !ok||edge==nil||len(edge.sourceCall.Args)!=1||len(i.Inputs)!=2{t.Fatal("missing proved actual sole tuple argument")}
  invoke=i
 }}
 if invoke==nil||edge==nil{t.Fatal("missing actual tuple method call")}
 producer,ok:=index.producer(invoke.Inputs[0])
 if !ok||producer.Op!=IRCall||producer.Callee!=0||len(producer.Results)!=2||producer.Results[0]!=invoke.Inputs[0]||producer.Results[1]!=invoke.Inputs[1]{
  t.Fatal("missing exact physical ordered tuple result vector")
 }
 formation:=typedIRStaticCallablePosition{edge.constructorBlock,edge.constructorIndex}
 invocation:=typedIRStaticCallablePosition{edge.callBlock,edge.callIndex}
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
 if !selected||err!=nil{t.Fatal("actual checked tuple argument profile",err)}
 old:=*invoke
 copied:=typedIRMethodSiteCloneInstruction(old)
 copied.Inputs[0],copied.Inputs[1]=copied.Inputs[1],copied.Inputs[0]
 *invoke=copied
 ordinary:=verifyTypedIR(p)
 copiedIndex:=newTypedIRStaticCallableIndex(b,f,files)
 tupleAccepted:=typedIRProvedValueRecordTupleArgument(b,f,copied,copiedIndex,edge,formation,invocation)
 _,wholeAccepted:=typedIRProvedValueRecordMethodRows(b,f)
 *invoke=old
 if ordinary!=nil||tupleAccepted||wholeAccepted{t.Fatal("same-type reordered tuple components not isolated and refused",ordinary,tupleAccepted,wholeAccepted)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("restored actual tuple method source",err)}
 rows,ok:=typedIRProvedValueRecordMethodRows(b,f)
 if !ok||len(rows)!=2{t.Fatal("restored actual ordered tuple method ownership",ok,len(rows))}
}

func TestTypedIRConcreteValueMethodTupleArgumentAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=[]struct{name,source string}{
  {"producer-arguments",`package main
type Packet[T any] struct { First,Second T }
func(p Packet[T]) Replace(a,b T) Packet[T]{p.First=a;p.Second=b;return p}
func pair(x complex64)(complex64,complex64){return x,7-2i}
func main(){p:=Packet[complex64]{1+2i,3+4i};q:=p.Replace(pair(5+6i));println(q.First==5+6i,q.Second==7-2i)}
`},
  {"implicit-result-assignment",`package main
type Datum struct { Value complex64 }
type Packet[T any] struct { First,Second T }
func(p Packet[T]) Replace(a,b T) Packet[T]{p.First=a;p.Second=b;return p}
func pair()(struct{Value complex64},struct{Value complex64}){
 return struct{Value complex64}{3+4i},struct{Value complex64}{5-2i}
}
func main(){p:=Packet[Datum]{Datum{1+2i},Datum{7+8i}};q:=p.Replace(pair());println(q.First.Value==3+4i,q.Second.Value==5-2i)}
`},
  {"bound-producer",`package main
type Maker[T any] struct{ First,Second T }
func(m Maker[T]) Pair()(T,T){return m.First,m.Second}
type Packet[T any] struct{ First,Second T }
func(p Packet[T]) Replace(a,b T) Packet[T]{p.First=a;p.Second=b;return p}
func main(){m:=Maker[complex64]{3+4i,5-2i};p:=Packet[complex64]{1+2i,8-9i};q:=p.Replace(m.Pair());println(q.First==3+4i,q.Second==5-2i)}
`},
  {"asynchronous-method",`package main
type Packet[T comparable] struct{ First,Second T }
func(p Packet[T]) Replace(a,b T){println(a==p.First,b==p.Second)}
func pair()(complex64,complex64){return 3+4i,5-2i}
func main(){p:=Packet[complex64]{3+4i,5-2i};go p.Replace(pair())}
`},
 }
 for _,row:=range cases{t.Run(row.name,func(t *testing.T){
  dir:=typedIRScalarBinarySearchFixture(t,row.source)
  out:=filepath.Join(t.TempDir(),"generated")
  var got any
  func(){defer func(){got=recover()}();_ = runTypedIR(dir,".",out,"none","","omit")}()
  reject,ok:=got.(Reject)
  if !ok||reject.Code!="typed-ir-unsupported"||strings.TrimSpace(reject.Detail)==""{t.Fatalf("different adjacent unsupported tuple source boundary: %#v",got)}
  if _,err:=os.Stat(out);!os.IsNotExist(err){t.Fatal("adjacent tuple refusal emitted output",err)}
 })}
}
