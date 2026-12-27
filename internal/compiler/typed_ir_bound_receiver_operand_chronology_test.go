package compiler

import (
 "go/ast"
 "go/token"
 "testing"
)

type typedIRBoundOperandSourceTestSite struct{
 ref typedIRCallableRef
 form,sample IRInstr
 at,sampled typedIRStaticCallablePosition
 binary *ast.BinaryExpr
 original IRValueID
}

func typedIRBoundOperandSourceTestSites(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,ix *typedIRStaticCallableIndex)[]typedIRBoundOperandSourceTestSite{
 t.Helper()
 var result []typedIRBoundOperandSourceTestSite
 for _,block:=range f.Blocks[1:]{for j,form:=range block.Instrs{
  if form.Op!=IRMethodRef{continue}
  at:=typedIRStaticCallablePosition{block.ID,j}
  if len(form.Inputs)!=1||len(form.Results)!=1{t.Fatal("actual bound receiver test ABI differs")}
  expr,owner,_,ok:=ix.base.sourceLookup(form.Span,func(e ast.Expr)bool{
   sel,ok:=ast.Unparen(e).(*ast.SelectorExpr);if !ok{return false}
   ref,yes:=b.Graph.Resolve(f.Instance,sel)
   return yes&&ref.Kind==typedIRBoundMethod&&ref.Instance==form.Instance
  })
  if !ok||owner!=ix.base.source{t.Fatal("actual checked receiver selector missing")}
  selector:=ast.Unparen(expr).(*ast.SelectorExpr)
  ref,ok:=b.Graph.Resolve(f.Instance,selector)
  sample,yes:=ix.producer(form.Inputs[0]);sampled:=ix.positions[form.Inputs[0]]
  if !ok||!yes||ref.ReceiverBase!=selector.X||sampled.block!=at.block||sampled.index+1!=at.index||
     !typedIRBoundSampledReceiverSourceStorage(ix,ref,form,at){t.Fatal("actual full original receiver operand receipt missing",p.SpanNode(selector))}
  row:=typedIRBoundOperandSourceTestSite{ref:ref,form:form,sample:sample,at:at,sampled:sampled,original:form.Inputs[0]}
  switch receiver:=ast.Unparen(selector.X).(type){
  case *ast.BinaryExpr:row.binary=receiver
  case *ast.IndexExpr:
   row.binary,_=ast.Unparen(receiver.Index).(*ast.BinaryExpr)
   if row.binary!=nil{
    if len(sample.Places)!=1{t.Fatal("actual sampled projection place missing")}
    place:=f.Places[sample.Places[0]]
    row.original=place.Index
    if place.Base==0||row.original==0||!ix.dominates(ix.positions[place.Base],ix.positions[row.original]){
     t.Fatal("actual sampled container/key chronology differs")
    }
   }
  }
  result=append(result,row)
 }}
 return result
}

func TestTypedIRBoundReceiverOriginalBinaryAndShortCircuitStorage(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Word int
func(w Word) Read(n int)int{return int(w)+n}
type Flag bool
func(f Flag) Read(n int)int{if f{return n+10};return n}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 a,b:=Word(7),Word(3)
 x:=(a-b).Read(2)
 f:=(a+b).Read
 y:=f(3)
 i:=1
 buckets:=[]Word{1,2,3}
 z:=buckets[i+1].Read(4)
 g:=buckets[i-1].Read
 w:=g(2)
 ready,enabled:=Flag(true),Flag(false)
 u:=(ready&&enabled).Read(1)
 h:=(ready||enabled).Read
 v:=h(2)
 values:=map[Flag]Word{true:8,false:9}
 c:=values[ready&&enabled].Read(3)
 k:=values[ready||enabled].Read
 d:=k(4)
 println(x,y,z,w,u,v,c,d,(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files)
 if entry==nil||ix==nil{t.Fatal("actual checked source frame missing")}
 rows:=typedIRBoundOperandSourceTestSites(t,p,b,entry,ix)
 var arithmetic,logical []typedIRBoundOperandSourceTestSite
 imm,ret:=0,0
 for _,row:=range rows{
  if row.binary==nil{t.Fatal("actual expected binary receiver operand missing")}
  if ix.base.uses[row.form.Results[0]].forbidden{ret++}else{imm++}
  original,ok:=ix.producer(row.original)
  if !ok{t.Fatal("actual binary source producer missing")}
  switch row.binary.Op{
  case token.ADD,token.SUB:
   if original.Op!=IRBinary||original.Token!=row.binary.Op||len(original.Inputs)!=2{
    t.Fatal("actual checked ordinary integer binary receipt differs")
   }
   arithmetic=append(arithmetic,row)
  case token.LAND,token.LOR:
   if original.Op!=IRLoad||len(original.Places)!=1||ix.positions[row.original].index!=0{
    t.Fatal("actual independently checked short circuit did not sample its join value")
   }
   flow:=ix.explicitOriginFlow(nil,nil)
   if flow==nil||!flow.frame.once(row.at.block){t.Fatal("actual checked short-circuit frame absent")}
   logical=append(logical,row)
  default:t.Fatal("unexpected receiver operand token")
  }
 }
 if len(arithmetic)!=4||len(logical)!=4||imm!=4||ret!=4{t.Fatal("actual binary/CFG immediate and retained rosters differ")}
 inspect:=func(){
  t.Helper()
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if !ok||len(edges)!=16||len(targets)!=2||prepareTypedIRParentRegion(p,q,true)==nil{
   t.Fatal("actual ordinary arithmetic/short circuit method receipts missing")
  }
  for _,row:=range rows{
   if target:=edges[typedIRParentRegionSite{entry,row.at.block,row.at.index}];target==nil||target.Symbol!=row.form.Symbol{
    t.Fatal("actual exact checked receiver method target missing")
   }
  }
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 }
 inspect()
 refuse:=func(row typedIRBoundOperandSourceTestSite){
  t.Helper()
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual source operand adversary must remain verifier-valid",err)}
  fresh:=newTypedIRStaticCallableIndex(b,entry,files)
  if fresh==nil||typedIRBoundSampledReceiverSourceStorage(fresh,row.ref,row.form,row.at){
   t.Fatal("actual common source receiver accepted wrong original operand chronology")
  }
  if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{
   t.Fatal("wrong original receiver operand acquired ordinary method authority")
  }
 }
 // Swap the actual noncommuting original same-typed subtraction
 // operands, keeping the full physical producer/window and result.
 row:=arithmetic[0]
 if row.binary.Op!=token.SUB{t.Fatal("actual noncommuting original control absent")}
 at:=ix.positions[row.original];block:=&entry.Blocks[at.block];saved:=block.Instrs[at.index]
 if saved.Inputs[0]==saved.Inputs[1]||entry.Values[saved.Inputs[0]].Type!=entry.Values[saved.Inputs[1]].Type{
  t.Fatal("actual swapped operand control differs")
 }
 wrong:=saved;wrong.Inputs=[]IRValueID{saved.Inputs[1],saved.Inputs[0]};block.Instrs[at.index]=wrong
 restore:=func(){block.Instrs[at.index]=saved};defer restore()
 refuse(row);restore();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
 // Independently reverse the checked boolean branch arms, retaining
 // the actual source spans, original temp stores and join/result.
 row=logical[0]
 var branch *IRBlock
 for j:=range entry.Blocks{
  block:=&entry.Blocks[j]
  if block.Term.Kind==IRBranch&&block.Term.Span==p.SpanNode(row.binary){
   if branch!=nil{t.Fatal("duplicate actual receiver source branch")};branch=block
  }
 }
 if branch==nil||len(branch.Term.Targets)!=2||branch.Term.Targets[0]==branch.Term.Targets[1]{t.Fatal("actual checked receiver source branch absent")}
 term:=branch.Term;badTerm:=term;badTerm.Targets=[]IRBlockID{term.Targets[1],term.Targets[0]};branch.Term=badTerm
 restoreTerm:=func(){branch.Term=term};defer restoreTerm()
 refuse(row);restoreTerm();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
}

// Moving the entire original receiver and MethodRef together, with
// all source/SSA identities and contiguous receiver-internal order
// preserved, must still decline if its independent enclosing source
// assignment has not yet executed.
func TestTypedIRBoundReceiverWholeWindowEnclosingSourceOrder(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Word int
func(w Word) Read(n int)int{return int(w)+n}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 first:=[]Word{5}
 second:=[]Word{30}
 rs:=first
 rs=second
 n:=rs[0].Read(3)
 println(n,(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files)
 if entry==nil||ix==nil{t.Fatal("actual checked receiver source frame missing")}
 rows:=typedIRBoundOperandSourceTestSites(t,p,b,entry,ix)
 if len(rows)!=1||ix.base.uses[rows[0].form.Results[0]].forbidden{t.Fatal("actual immediate bound receiver site differs")}
 row:=rows[0]
 source:=ix.base.source
 var assignment *ast.AssignStmt
 ast.Inspect(entry.Body,func(node ast.Node)bool{
  a,ok:=node.(*ast.AssignStmt)
  if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return true}
  lhs,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);rhs,yes:=ast.Unparen(a.Rhs[0]).(*ast.Ident)
  if ok&&yes&&lhs.Name=="rs"&&rhs.Name=="second"{
   if assignment!=nil{t.Fatal("duplicate source reassignment")};assignment=a
  }
  return true
 })
 if assignment==nil{t.Fatal("actual checked prior source assignment missing")}
 anchor:=typedIRStaticCallablePosition{}
 for _,at:=range ix.checkedSourceOccurrences(p.SpanNode(assignment)){
  if !at.term&&at.op==IRStore&&at.span==p.SpanNode(assignment){
   if anchor.block!=0{t.Fatal("duplicate original reassignment store")};anchor=at.pos
  }
 }
 first:=row.sampled
 for _,at:=range ix.checkedSourceOccurrences(row.form.Span){
  if !at.term&&at.pos.block==row.at.block&&at.pos.index<first.index{first=at.pos}
 }
 if anchor.block!=first.block||anchor.index>=first.index||first.index>=row.at.index{
  t.Fatal("actual independent assignment and receiver window order missing")
 }
 inspect:=func(){
  t.Helper()
  if _,_,ok:=typedIRRegionImmediateMethods(b);!ok||prepareTypedIRParentRegion(p,q,true)==nil{t.Fatal("ordinary original receiver whole region missing")}
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 }
 inspect()
 block:=&entry.Blocks[row.at.block];saved:=append([]IRInstr(nil),block.Instrs...)
 moved:=append([]IRInstr(nil),saved[first.index:row.at.index+1]...)
 reordered:=append([]IRInstr(nil),saved[:anchor.index]...)
 reordered=append(reordered,moved...);reordered=append(reordered,saved[anchor.index:first.index]...)
 reordered=append(reordered,saved[row.at.index+1:]...)
 block.Instrs=reordered;restore:=func(){block.Instrs=saved};defer restore()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("whole original receiver + formation hoist must remain verifier-valid",err)}
 fresh:=newTypedIRStaticCallableIndex(b,entry,files)
 if fresh==nil{t.Fatal("actual mutated source/physical index missing")}
 newFirst:=anchor
 newForm:=typedIRStaticCallablePosition{anchor.block,anchor.index+len(moved)-1}
 newSample:=fresh.positions[row.form.Inputs[0]]
 actual,ok:=fresh.producer(row.form.Inputs[0])
 if fresh==nil||!ok||newSample.index+1!=newForm.index||
    !fresh.instructionAt(newForm,row.form){t.Fatal("whole physical receiver/MethodRef window did not move intact")}
 // Independently authenticate the unchanged original receiver source
 // and exact contiguous producer window without the enclosing anchor.
 provedRows:=map[typedIRStaticCallablePosition]bool{}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:fresh,source:source,operandBlock:newSample.block,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:provedRows}
 if len(actual.Places)!=1||!proof.place(row.ref.ReceiverBase,actual.Places[0],row.ref.DeclaredReceiver,newSample,0){t.Fatal("original receiver Place no longer independently proved")}
 provedRows[newSample]=true
 if len(provedRows)!=newForm.index-newFirst.index||!typedIRBoundReceiverExactSourceRows(fresh,row.ref.ReceiverBase,newForm,provedRows){
  t.Fatal("whole original source producer roster changed during hoist")
 }
 for j:=newFirst.index;j<newForm.index;j++{if !provedRows[typedIRStaticCallablePosition{newFirst.block,j}]{t.Fatal("actual original receiver window no longer contiguous")}}
 if typedIRBoundSampledReceiverSourceStorage(fresh,row.ref,row.form,newForm){t.Fatal("whole original receiver window accepted before its prior source reassignment")}
 if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{t.Fatal("whole receiver hoist acquired ordinary method authority")}
 restore();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
}
