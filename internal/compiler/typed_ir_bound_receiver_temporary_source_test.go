package compiler

import (
 "go/ast"
 "go/types"
 "testing"
)

// Preserve actual prior bound-method source shapes with a canonical
// allocation or a directly sampled temporary aggregate receiver.
// Both immediate and retained paths share the complete new source
// value/Place and independent evaluation window, not opcode grants.
func TestTypedIRBoundReceiverTemporaryAndNewSourceStorage(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Word int
func(w *Word) Add(n int)int{*w+=Word(n);return int(*w)}
func(w Word) Scale(n int)int{return int(w)*n}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 a:=new(Word).Add(3)
 b:=new(Word(7)).Add(5)
 z:=new(Word).Add
 initValue:=new(Word(11)).Add
 c,d:=z(4),initValue(2)
 e:=([1]Word{2})[0].Scale(3)
 f:=(struct{V Word}{4}).V.Scale(2)
 g:=([1]Word{5})[0].Scale
 h:=(struct{V Word}{6}).V.Scale
 println(a,b,c,d,e,f,g(2),h(2),(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files)
 if entry==nil||ix==nil||ix.base.source==nil{t.Fatal("actual receiver sampler source frame missing")}
 type selected struct{
  form,sample IRInstr
  formation,sampleAt typedIRStaticCallablePosition
  ref typedIRCallableRef
  base IRValueID
 }
 var newType,newValue,array,record []selected
 immediate,retained:=0,0
 for _,block:=range entry.Blocks[1:]{for j,form:=range block.Instrs{
  if form.Op!=IRMethodRef{continue}
  at:=typedIRStaticCallablePosition{block.ID,j}
  if len(form.Inputs)!=1||len(form.Results)!=1{t.Fatal("actual bound method formation ABI differs")}
  expr,source,_,ok:=ix.base.sourceLookup(form.Span,func(e ast.Expr)bool{
   s,ok:=ast.Unparen(e).(*ast.SelectorExpr);if !ok{return false}
   ref,found:=b.Graph.Resolve(entry.Instance,s);return found&&ref.Kind==typedIRBoundMethod&&ref.Instance==form.Instance
  })
  if !ok||source!=ix.base.source{t.Fatal("actual checked bound receiver source selector missing")}
  sel,ok:=ast.Unparen(expr).(*ast.SelectorExpr);if !ok{t.Fatal("actual method selector type differs")}
  ref,ok:=b.Graph.Resolve(entry.Instance,sel)
  if !ok||ref.ReceiverBase!=sel.X||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
     !typedIRBoundSampledReceiverSourceStorage(ix,ref,form,at){t.Fatal("actual common temporary/allocation receiver source window missing")}
  sample,ok:=ix.producer(form.Inputs[0]);sampleAt:=ix.positions[form.Inputs[0]]
  if !ok||sampleAt.block!=at.block||sampleAt.index+1!=at.index{t.Fatal("actual common receiver sample tail differs")}
  if ix.base.uses[form.Results[0]].forbidden{retained++}else{immediate++}
  row:=selected{form:form,sample:sample,formation:at,sampleAt:sampleAt,ref:ref}
  switch arg:=ast.Unparen(sel.X).(type){
  case *ast.CallExpr:
   fun,ok:=ast.Unparen(arg.Fun).(*ast.Ident)
   ptr,pok:=types.Unalias(ref.DeclaredReceiver).Underlying().(*types.Pointer)
   if !ok||!pok||source.Info.Uses[fun]!=types.Universe.Lookup("new")||sample.Op!=IRNew||sample.Symbol==0||
      p.Symbols[sample.Symbol].Object!=types.Universe.Lookup("new")||
      len(sample.Places)!=0||len(arg.Args)!=1{t.Fatal("actual canonical allocation receiver producer differs")}
   tv:=source.Info.Types[ast.Unparen(arg.Args[0])]
   actual,err:=b.Graph.ActualType(entry.Instance,tv.Type)
   if err!=nil||actual==nil||!types.Identical(actual,ptr.Elem()){t.Fatal("actual canonical allocation target type differs",err)}
   if tv.IsType(){
    if len(sample.Inputs)!=0{t.Fatal("actual new(T) acquired runtime input")};newType=append(newType,row)
   }else{
    if !tv.IsValue()||len(sample.Inputs)!=1{t.Fatal("actual new(expr) initializer missing")}
    row.base=sample.Inputs[0];newValue=append(newValue,row)
   }
  case *ast.IndexExpr,*ast.SelectorExpr:
   if sample.Op!=IRLoad||len(sample.Places)!=1{t.Fatal("actual temporary aggregate receiver sample differs")}
   pl:=entry.Places[sample.Places[0]]
   if pl.Parent!=0||pl.Base==0{t.Fatal("actual temporary aggregate was not sampled as a Base value")}
   base,ok:=ix.producer(pl.Base);if !ok||base.Op!=IRComposite||!ix.dominates(ix.positions[pl.Base],sampleAt){
    t.Fatal("actual independent temporary aggregate producer differs")
   }
   row.base=pl.Base
   switch a:=arg.(type){
   case *ast.IndexExpr:
    if source.Info.Types[ast.Unparen(a.X)].Addressable()||pl.Kind!=IRPlaceIndex||pl.Index==0||
       !ix.dominates(ix.positions[pl.Base],ix.positions[pl.Index]){t.Fatal("actual temporary array/index evaluation order differs")}
    array=append(array,row)
   case *ast.SelectorExpr:
    selection:=source.Info.Selections[a]
    if source.Info.Types[ast.Unparen(a.X)].Addressable()||pl.Kind!=IRPlaceField||selection==nil||
       selection.Kind()!=types.FieldVal||len(selection.Index())!=1||len(pl.Field)!=1||pl.Field[0]!=selection.Index()[0]{
     t.Fatal("actual temporary struct field ordinal/source differs")
    }
    record=append(record,row)
   }
  default:t.Fatal("unexpected actual checked temporary receiver source")
  }
 }}
 if len(newType)!=2||len(newValue)!=2||len(array)!=2||len(record)!=2||immediate!=4||retained!=4{
  t.Fatal("actual independent allocation/temporary aggregate immediate+retained rosters differ")
 }
 inspect:=func(){
  t.Helper()
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if !ok||len(edges)!=16||len(targets)!=2||prepareTypedIRParentRegion(p,q,true)==nil{
   t.Fatal("actual ordinary allocation/temporary immediate and retained method receipts missing")
  }
  for _,rows:=range [][]selected{newType,newValue,array,record}{for _,row:=range rows{
   if target:=edges[typedIRParentRegionSite{entry,row.formation.block,row.formation.index}];target==nil||target.Symbol!=row.form.Symbol{
    t.Fatal("actual retained/init method formation lost its exact target")
   }
  }}
  if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 }
 inspect()
 refuse:=func(row selected){
  t.Helper()
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual substituted independently typed temporary source must remain verifier-valid",e)}
  fresh:=newTypedIRStaticCallableIndex(b,entry,files)
  if fresh==nil||typedIRBoundSampledReceiverSourceStorage(fresh,row.ref,row.form,row.formation){
   t.Fatal("common exact receiver proof accepted another same-type source initializer/base")
  }
  if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{
   t.Fatal("wrong temporary source producer acquired original whole method receipt")
  }
 }
 // Actual earlier same-type initializer is physically valid for a
 // different new(expr), but not the original checked source value.
 old,newer:=newValue[0],newValue[1]
 if old.base==newer.base||entry.Values[old.base].Type!=entry.Values[newer.base].Type||
    !ix.dominates(ix.positions[old.base],newer.sampleAt){t.Fatal("actual alternate initializer producer controls differ")}
 block:=&entry.Blocks[newer.sampleAt.block];saved:=block.Instrs[newer.sampleAt.index]
 wrong:=saved;wrong.Inputs=[]IRValueID{old.base};block.Instrs[newer.sampleAt.index]=wrong
 restoreNew:=func(){block.Instrs[newer.sampleAt.index]=saved};defer restoreNew()
 refuse(newer);restoreNew();if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual canonical allocation initializer restore failed",e)}
 inspect()
 // Both temporary aggregate kinds also independently reject a
 // same-type earlier actual Base value substituted at the original
 // physical field/index Place, leaving the checked sample unchanged.
 for _,rows:=range [][]selected{array,record}{
  old,newer:=rows[0],rows[1]
  if old.base==newer.base||entry.Values[old.base].Type!=entry.Values[newer.base].Type||
     !ix.dominates(ix.positions[old.base],newer.sampleAt){t.Fatal("actual alternate temporary aggregate producer controls differ")}
  place:=newer.sample.Places[0];saved:=entry.Places[place];wrong:=saved;wrong.Base=old.base
  entry.Places[place]=wrong
  restore:=func(){entry.Places[place]=saved};defer restore()
  refuse(newer);restore();if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual temporary source Place restore failed",e)}
  inspect()
 }
}
