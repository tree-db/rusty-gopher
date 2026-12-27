package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "maps"
 "testing"
)

// Every source form below already has a real common checked lowering.
// Authenticate its original Value/Place and physical expression
// closure generically, not a second per-operator AST lowering table.
func TestTypedIRBoundReceiverOriginalLoweredOperandCoverage(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Word int
func(w Word) Read(n int)int{return int(w)+n}
type Amount float64
func(a Amount) Read(n int)int{return int(a)+n}
type Bytes []byte
func(b Bytes) Size(n int)int{return len(b)+n}
type Inner struct{W,Other Word}
type Outer struct{Inner}
type PointerHolder struct{*Inner}
func next(trace []int,v Word)Word{trace[0]=trace[0]*10+int(v);return v}
func makeWord(trace []int,v Word)Word{trace[0]=trace[0]*10+9;return v+1}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 w:=Word(7)
 a:=(-w).Read(2);fa:=(-w).Read;b:=fa(3)
 u,v:=Amount(2.5),Amount(3.5)
 c:=(u+v).Read(1);fc:=(u-v).Read;d:=fc(2)
 n:=12
 e:=Word(n).Read(4);fe:=Word(n).Read;f:=fe(5)
 holder:=Outer{Inner:Inner{W:20,Other:90}}
 g:=holder.W.Read(6);fg:=holder.W.Read;h:=fg(7)
 pointer:=PointerHolder{Inner:&Inner{W:30,Other:99}}
 i:=pointer.W.Read(8);fi:=pointer.W.Read;j:=fi(9)
 data:=Bytes{1,2,3,4}
 k:=data[1:].Size(10);fk:=data[:2].Size;l:=fk(11)
 trace:=[]int{0}
 m:=makeWord(trace,next(trace,w)).Read(12)
 fm:=makeWord(trace,next(trace,w)).Read;o:=fm(13)
 println(a,b,c,d,e,f,g,h,i,j,k,l,m,o,trace[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files)
 if entry==nil||ix==nil{t.Fatal("actual original checked source frame missing")}
 sites:=typedIRBoundOperandSourceTestSites(t,p,b,entry,ix)
 if len(sites)!=14{t.Fatal("actual immediate/stored original receiver roster differs",len(sites))}
 counts:=map[string]int{};retained:=0
 var fieldSite typedIRBoundOperandSourceTestSite
 var fieldSelector ast.Expr
 var fieldPlace IRPlaceID
 var unarySite typedIRBoundOperandSourceTestSite
 var unarySelector ast.Expr
 var unarySource *ast.UnaryExpr
 for _,row:=range sites{
  selector,source,_,ok:=ix.base.sourceLookup(row.form.Span,func(e ast.Expr)bool{
   s,yes:=ast.Unparen(e).(*ast.SelectorExpr);return yes&&s.X==row.ref.ReceiverBase&&ix.base.source.Info.Selections[s]==row.ref.Selection
  })
  if !ok||source!=ix.base.source{t.Fatal("actual checked selected receiver source missing")}
  original,ok:=typedIRCheckedOriginalLoweredReceiverOperand(ix,selector,row.ref,row.form,row.at)
  if !ok||original.expression!=row.ref.ReceiverBase||original.sampled!=row.form.Inputs[0]||
     original.begin.block!=row.at.block||original.begin.index>row.sampled.index||
     !typedIRBoundReceiverOriginalSameBlock(ix,selector,row.ref,row.form,row.at){
   t.Fatal("actual independent original selected lowering Value/Place/event custody missing")
  }
  if ix.base.uses[row.form.Results[0]].forbidden{retained++}
  if len(original.objects)==0{t.Fatal("actual original source checker object roster missing")}
  receiver:=ast.Unparen(row.ref.ReceiverBase)
  switch x:=receiver.(type){
  case *ast.UnaryExpr:
   if original.addressable||row.sample.Op!=IRUnary||row.sample.Token!=x.Op||x.Op!=token.SUB||
      len(row.sample.Inputs)!=1{t.Fatal("actual original nonconstant unary receiver differs")}
   counts["unary"]++
   if unarySource==nil{unarySite=row;unarySelector=selector;unarySource=x}
  case *ast.BinaryExpr:
   basic,ok:=types.Unalias(row.ref.DeclaredReceiver).Underlying().(*types.Basic)
   if !ok||basic.Info()&types.IsFloat==0||original.addressable||row.sample.Op!=IRBinary||
      row.sample.Token!=x.Op||len(row.sample.Inputs)!=2{
    t.Fatal("actual original noninteger arithmetic receiver differs")
   }
   counts["float"]++
  case *ast.SelectorExpr:
   selection:=source.Info.Selections[x]
   if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=2||!original.addressable||
      row.sample.Op!=IRLoad||len(row.sample.Places)!=1||original.place!=row.sample.Places[0]||
      original.selections[x]!=selection||len(row.ref.ReceiverPath)!=0{
    t.Fatal("actual promoted FIELD rather than method target selection differs")
   }
   final:=entry.Places[original.place]
   if final.Kind!=IRPlaceField||len(final.Field)!=1||final.Field[0]!=selection.Index()[1]||final.Parent==0{
    t.Fatal("actual original nested field Place chain differs")
   }
   parent:=entry.Places[final.Parent]
   pointer:=parent.Kind==IRPlaceDeref
   if pointer{
    if parent.Base==0{t.Fatal("actual promoted embedded pointer sample missing")}
    sample,ok:=ix.producer(parent.Base)
    if !ok||sample.Op!=IRLoad||len(sample.Places)!=1{t.Fatal("actual embedded pointer load differs")}
    counts["pointer-field"]++
   }else{
    if parent.Kind!=IRPlaceField||len(parent.Field)!=1||parent.Field[0]!=selection.Index()[0]{
     t.Fatal("actual promoted embedded value field differs")
    }
    counts["value-field"]++
    if fieldPlace==0{fieldSite=row;fieldSelector=selector;fieldPlace=original.place}
   }
  case *ast.SliceExpr:
   var mask uint8;bounds:=0
   for k,bound:=range []ast.Expr{x.Low,x.High,x.Max}{if bound!=nil{mask|=1<<uint(k);bounds++}}
   if original.addressable||row.sample.Op!=IRSliceView||len(row.sample.Results)!=1||mask==0||
      row.sample.BoundMask!=mask||len(row.sample.Places)!=0||len(row.sample.Inputs)!=1+bounds{
    t.Fatal("actual original checked slice view receiver/bound roster differs")
   }
   base,ok:=ix.producer(row.sample.Inputs[0])
   if !ok||base.Op!=IRLoad||base.Span!=p.SpanNode(x.X){t.Fatal("actual original slice base sample differs")}
   previous:=ix.positions[row.sample.Inputs[0]];input:=1
   for _,bound:=range []ast.Expr{x.Low,x.High,x.Max}{if bound!=nil{
    value:=row.sample.Inputs[input];producer,ok:=ix.producer(value)
    if !ok||producer.Span!=p.SpanNode(bound)||!ix.dominates(previous,ix.positions[value]){
     t.Fatal("actual original evaluated slice-bound source order differs")
    }
    previous=ix.positions[value];input++
   }}
   counts["slice"]++
  case *ast.CallExpr:
   if source.Info.Types[ast.Unparen(x.Fun)].IsType(){
    if original.addressable||row.sample.Op!=IRConvert||len(row.sample.Inputs)!=1{
     t.Fatal("actual original nonconstant checked conversion receiver differs")
    }
    counts["conversion"]++
   }else{
    if original.addressable||row.sample.Op!=IRCall||row.sample.Callee!=0||len(x.Args)!=2||len(row.sample.Inputs)!=2{
     t.Fatal("actual original outer directly checked receiver call differs")
    }
    inner,ok:=ast.Unparen(x.Args[1]).(*ast.CallExpr)
    prod,yes:=ix.producer(row.sample.Inputs[1])
    if !ok||!yes||prod.Op!=IRCall||prod.Callee!=0||prod.Span!=p.SpanNode(inner)||
       !ix.dominates(ix.positions[row.sample.Inputs[1]],row.sampled){
     t.Fatal("actual independently checked nested direct receiver source call differs")
    }
    if target,ok:=typedIRRegionDirectTarget(b,entry,prod);!ok||target==nil{t.Fatal("actual nested direct source target missing")}
    if target,ok:=typedIRRegionDirectTarget(b,entry,row.sample);!ok||target==nil{t.Fatal("actual outer direct source target missing")}
    counts["nested"]++
   }
  default:t.Fatal("unexpected actual original source operand family")
  }
 }
 if retained!=7||len(counts)!=7{t.Fatal("actual generic original operand family and retained count differs",retained,counts)}
 for name,count:=range counts{if count!=2{t.Fatal("actual immediate/stored original operand pair missing",name,count)}}
 inspect:=func(){
  t.Helper()
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if !ok||len(edges)!=28||len(targets)!=3||prepareTypedIRParentRegion(p,q,true)==nil{
   t.Fatal("actual complete original generic receiver source/ordinary target roster missing")
  }
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 }
 inspect()
 // A different same-type field in the exact same embedded aggregate
 // is not the original checker-selected source field. The generic
 // receipt binds the real original source root and complete immutable
 // Place graph, not only the selector span or final receiver type.
 if fieldPlace==0||fieldSelector==nil{t.Fatal("actual promoted same-type field adversary source absent")}
 saved:=entry.Places[fieldPlace]
 if len(saved.Field)!=1||saved.Field[0]!=0{t.Fatal("actual original selected promoted field ordinal differs")}
 wrong:=saved;wrong.Field=[]int{1};entry.Places[fieldPlace]=wrong
 restore:=func(){entry.Places[fieldPlace]=saved};defer restore()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-type original promoted field substitution must remain verifier-valid",err)}
 fresh:=newTypedIRStaticCallableIndex(b,entry,files)
 if fresh==nil||typedIRBoundReceiverOriginalSameBlock(fresh,fieldSelector,fieldSite.ref,fieldSite.form,fieldSite.at)||
    typedIRBoundSampledReceiverSourceStorage(fresh,fieldSite.ref,fieldSite.form,fieldSite.at){
  t.Fatal("different same-type actual original lowered field acquired receiver authority")
 }
 restore();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()

 // A pure original AST token can change without moving any physical
 // row or changing the checked variables/selection identities or
 // source span. Independently require the original checked expression
 // syntax/metadata, not a bare original frame and current AST pointer.
 if unarySource==nil||unarySelector==nil||unarySource.Op!=token.SUB{
  t.Fatal("actual original unary source syntax control missing")
 }
 oldToken:=unarySource.Op
 unarySource.Op=token.ADD // same-width source token, physical IR untouched
 restoreSyntax:=func(){unarySource.Op=oldToken};defer restoreSyntax()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("unchanged physical body with source-only token adversary must remain verifier-valid",err)}
 changed:=newTypedIRStaticCallableIndex(b,entry,files)
 if changed==nil||!typedIRCheckedLoweredReceiverPhysicalChronology(changed,unarySelector,unarySite.ref,unarySite.form,unarySite.at){
  t.Fatal("actual syntax-only mutation unexpectedly changed immutable physical body/selected source identity")
 }
 original:=b.receiverChronology[entry].sites[unarySite.form.Results[0]].operand
 objects,selections:=typedIRLoweredReceiverSourceObjects(changed.base.source.Info,unarySite.ref.ReceiverBase)
 if !maps.Equal(objects,original.objects)||!maps.Equal(selections,original.selections){
  t.Fatal("actual syntax-only mutation changed checked source object/selection controls")
 }
 if _,ok:=typedIRCheckedOriginalLoweredReceiverOperand(changed,unarySelector,unarySite.ref,unarySite.form,unarySite.at);ok||
    typedIRCheckedLoweredReceiverChronology(changed,unarySelector,unarySite.ref,unarySite.form,unarySite.at)||
    typedIRBoundReceiverOriginalSameBlock(changed,unarySelector,unarySite.ref,unarySite.form,unarySite.at)||
    typedIRBoundSampledReceiverSourceStorage(changed,unarySite.ref,unarySite.form,unarySite.at){
  t.Fatal("changed source-only pure operator gained original checked receiver operand authority")
 }
 restoreSyntax();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
}

func TestTypedIRBoundReceiverOriginalLoweringDoesNotGrantIndirectReceiverInvocation(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Word int
func(w Word) Read()int{return int(w)}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 maker:=func()Word{return 7}
 n:=maker().Read()
 println(n,(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if entry==nil||ix==nil{t.Fatal("actual original indirect receiver source owner missing")}
 hits:=0
 for _,block:=range entry.Blocks[1:]{for j,form:=range block.Instrs{
  if form.Op!=IRMethodRef{continue};hits++
  pos:=typedIRStaticCallablePosition{block.ID,j}
  expr,owner,_,ok:=ix.base.sourceLookup(form.Span,func(e ast.Expr)bool{_,yes:=ast.Unparen(e).(*ast.SelectorExpr);return yes})
  if !ok||owner!=ix.base.source{t.Fatal("actual checked method selector missing")}
  selector:=ast.Unparen(expr).(*ast.SelectorExpr)
  ref,ok:=b.Graph.Resolve(entry.Instance,selector)
  if !ok||len(form.Inputs)!=1{t.Fatal("actual ordinary bound receiver source identity missing")}
  sample,ok:=ix.producer(form.Inputs[0])
  if !ok||sample.Op!=IRCall||sample.Callee==0{t.Fatal("actual indirect receiver invocation producer missing")}
  original,ok:=typedIRCheckedOriginalLoweredReceiverOperand(ix,expr,ref,form,pos)
  if !ok||original.addressable||original.value!=form.Inputs[0]{t.Fatal("actual original checked lowered receiver value receipt itself missing")}
  if typedIRBoundReceiverOriginalSameBlock(ix,expr,ref,form,pos)||
     typedIRBoundSampledReceiverSourceStorage(ix,ref,form,pos){
   t.Fatal("exact original source lowering is not independent arbitrary indirect receiver authority")
  }
 }}
 if hits!=1{t.Fatal("actual single indirect receiver source site missing")}
}
