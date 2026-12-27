package compiler

import (
 "go/ast"
 "go/token"
 "slices"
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

 // Independently exercise the structurally authenticated same-block
 // receiver path, not the generic original-root fallback. Changing
 // one same-width source literal leaves the cached checker constant,
 // exact Place/SSA and physical body intact. The common original
 // source syntax gate must nevertheless reject this source.
 selectorFor:=func(index *typedIRStaticCallableIndex,row typedIRBoundOperandSourceTestSite)ast.Expr{
  t.Helper();selected,owner,_,ok:=index.base.sourceLookup(row.form.Span,func(e ast.Expr)bool{
   s,ok:=ast.Unparen(e).(*ast.SelectorExpr)
   return ok&&s.X==row.ref.ReceiverBase&&index.base.source.Info.Selections[s]==row.ref.Selection
  })
  if !ok||owner!=index.base.source{t.Fatal("actual original selected receiver source missing")};return selected
 }
 var projected typedIRBoundOperandSourceTestSite
 for _,candidate:=range arithmetic{
  if _,ok:=ast.Unparen(candidate.ref.ReceiverBase).(*ast.IndexExpr);ok&&candidate.binary.Op==token.ADD{
   if projected.at.block!=0{t.Fatal("duplicate actual projected receiver literal source")};projected=candidate
  }
 }
 if projected.at.block==0||len(projected.sample.Places)!=1{t.Fatal("actual same-block structural projected receiver source missing")}
 key,ok:=ast.Unparen(projected.binary.Y).(*ast.BasicLit)
 if !ok||key.Kind!=token.INT||key.Value!="1"{t.Fatal("actual source index literal discriminator differs")}
 savedKey:=key.Value;originalKey:=ix.base.source.Info.Types[key]
 if originalKey.Value==nil||originalKey.Value.ExactString()!="1"{t.Fatal("actual checked original index literal missing")}
 key.Value="2"
 restoreKey:=func(){key.Value=savedKey};defer restoreKey()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-width literal-only source change must preserve physical verifier",err)}
 fresh:=newTypedIRStaticCallableIndex(b,entry,files)
 if fresh==nil{t.Fatal("actual source-only mutated checked index missing")}
 cached:=fresh.base.source.Info.Types[key]
 if cached.Value==nil||cached.Value.ExactString()!="1"{t.Fatal("actual cached checker constant unexpectedly changed")}
 provedRows:=map[typedIRStaticCallablePosition]bool{}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:fresh,source:fresh.base.source,operandBlock:projected.at.block,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:provedRows}
 if !proof.place(projected.ref.ReceiverBase,projected.sample.Places[0],projected.ref.DeclaredReceiver,projected.sampled,0){
  t.Fatal("actual old structural source value/Place proof did not retain cached physical index")
 }
 provedRows[projected.sampled]=true
 selected:=selectorFor(fresh,projected)
 if !typedIRBoundReceiverExactSourceRows(fresh,projected.ref.ReceiverBase,projected.at,provedRows)||
    !typedIRCheckedLoweredReceiverPhysicalChronology(fresh,selected,projected.ref,projected.form,projected.at)||
    typedIRCheckedLoweredReceiverChronology(fresh,selected,projected.ref,projected.form,projected.at){
  t.Fatal("actual common source syntax receipt failed to distinguish the unchanged structural/physical receiver")
 }
 refuse(projected);restoreKey();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()

 // The original genuine short-circuit CFG route must also rejoin
 // source syntax. The original checker object and physical condition
 // remain identical when an evaluated identifier spelling changes.
 row=logical[0]
 operand,ok:=ast.Unparen(row.binary.Y).(*ast.Ident)
 if !ok||operand.Name!="enabled"{t.Fatal("actual original short-circuit source identifier missing")}
 savedName:=operand.Name;object:=ix.base.source.Info.Uses[operand]
 if object==nil{t.Fatal("actual original short-circuit checker object missing")}
 operand.Name="changed" // same-width AST-only source token
 restoreName:=func(){operand.Name=savedName};defer restoreName()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("unchanged physical short-circuit source token adversary must verify",err)}
 fresh=newTypedIRStaticCallableIndex(b,entry,files)
 if fresh==nil||fresh.base.source.Info.Uses[operand]!=object{t.Fatal("actual short-circuit cached checker object changed")}
 discovery:=newTypedIRReceiverOriginCorridor()
 cross:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:fresh,source:fresh.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:discovery.rows,corridor:discovery}
 if !cross.value(row.ref.ReceiverBase,row.form.Inputs[0],row.ref.DeclaredReceiver,row.at,0,true)||len(discovery.edges)==0||!discovery.rows[row.sampled]{
  t.Fatal("actual old independent structural CFG receiver proof did not retain original checker object")
 }
 selected=selectorFor(fresh,row)
 if !typedIRCheckedLoweredReceiverPhysicalChronology(fresh,selected,row.ref,row.form,row.at)||
    typedIRCheckedLoweredReceiverChronology(fresh,selected,row.ref,row.form,row.at){
  t.Fatal("actual common source syntax receipt failed to distinguish unchanged structural CFG/physical source")
 }
 refuse(row);restoreName();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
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

 // Separately change only the existing original AST statement order
 // inside the same root BlockStmt, without moving any physical IR,
 // changing a receiver subtree, or inventing a new source node.
 statements:=slices.Clone(entry.Body.List)
 assignmentIndex,selectedIndex:=-1,-1
 var selected ast.Expr
 candidate,owner,_,ok:=ix.base.sourceLookup(row.form.Span,func(e ast.Expr)bool{
  s,ok:=ast.Unparen(e).(*ast.SelectorExpr)
  return ok&&s.X==row.ref.ReceiverBase&&source.Info.Selections[s]==row.ref.Selection
 })
 if !ok||owner!=source{t.Fatal("actual original selected receiver statement missing")};selected=candidate
 for j,stmt:=range statements{
  if stmt==assignment{assignmentIndex=j}
  inside:=false;ast.Inspect(stmt,func(n ast.Node)bool{if n==selected{inside=true};return true})
  if inside{if selectedIndex>=0{t.Fatal("duplicate original selected receiver statement")};selectedIndex=j}
 }
 if assignmentIndex<0||selectedIndex!=assignmentIndex+1{t.Fatal("actual original adjacent reassignment/receiver statement order missing")}
 changedStatements:=slices.Clone(statements)
 changedStatements[assignmentIndex],changedStatements[selectedIndex]=changedStatements[selectedIndex],changedStatements[assignmentIndex]
 entry.Body.List=changedStatements
 restoreStatements:=func(){entry.Body.List=statements};defer restoreStatements()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("AST-only original statement order adversary must preserve physical verifier",err)}
 fresh=newTypedIRStaticCallableIndex(b,entry,files)
 if fresh==nil||entry.Body.List[assignmentIndex]!=statements[selectedIndex]||entry.Body.List[selectedIndex]!=assignment||
    !typedIRCheckedLoweredReceiverPhysicalChronology(fresh,selected,row.ref,row.form,row.at){
  t.Fatal("actual source-only statement move changed original receiver subtree or physical chronology")
 }
 if typedIRCheckedLoweredReceiverChronology(fresh,selected,row.ref,row.form,row.at)||
    typedIRBoundSampledReceiverSourceStorage(fresh,row.ref,row.form,row.at){
  t.Fatal("actual changed original AST statement order acquired receiver authority")
 }
 if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{t.Fatal("changed original AST statement order acquired whole method authority")}
 restoreStatements();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
}

// Actual post-lowering source counterfactuals. The original selected
// receiver proof remains a real checked same-block source value/Place
// after each local move; the new immutable lowering chronology receipt
// independently recognizes that the original enclosing checked body
// was modified. No claim that structural IR verification by itself can
// classify source semantics or that every legal adjacent storage shape
// is newly admitted by the ordinary region.
func TestTypedIRBoundReceiverOriginalLoweringContextChronology(t *testing.T){
 const prefix=`package main
type Word int
func(w Word) Read()int{return int(w)}
func bump(w *Word)int{*w+=5;return int(*w)}
func worker(out chan any){out<-uint16(21)}
`
 sources:=[]struct{name,source string}{
  {"enclosing-multi-assignment",prefix+`func main(){
 out:=make(chan any,1);go worker(out)
 w:=Word(10);var f func()int
 w,f=Word(2),w.Read
 println(f(),w,(<-out).(uint16))
}
`},
  {"grouped-var-spec",prefix+`func main(){
 out:=make(chan any,1);go worker(out)
 w:=Word(10)
 var (
  _ = bump(&w)
  f = w.Read
 )
 println(f(),w,(<-out).(uint16))
}
`},
  {"earlier-source-stores-same-formation",prefix+`func main(){
 out:=make(chan any,1);go worker(out)
 w:=Word(10)
 w,w=Word(2),Word(3)
 f:=w.Read
 println(f(),w,(<-out).(uint16))
}
`},
  {"switch-no-match-probe",`package main
type Probe struct{trace []int}
func(p Probe) Read()int{p.trace[0]++;return p.trace[0]}
func gate()int{return 0}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 w:=Probe{trace:[]int{0}}
 switch 0{case gate(),w.Read():}
 println(w.trace[0],(<-out).(uint16))
}
`},
 }
 for _,tc:=range sources{t.Run(tc.name,func(t *testing.T){
  p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,tc.source)
  entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
  ix:=newTypedIRStaticCallableIndex(b,entry,files)
  if entry==nil||ix==nil{t.Fatal("actual original checked method source frame missing")}
  rows:=typedIRBoundOperandSourceTestSites(t,p,b,entry,ix)
  if len(rows)!=1{t.Fatal("actual one source method formation expected")}
  row:=rows[0]
  lookup:=func(index *typedIRStaticCallableIndex)(ast.Expr,bool){
   e,owner,_,ok:=index.base.sourceLookup(row.form.Span,func(expr ast.Expr)bool{
    sel,yes:=ast.Unparen(expr).(*ast.SelectorExpr)
    return yes&&sel.X==row.ref.ReceiverBase&&index.base.source.Info.Selections[sel]==row.ref.Selection
   });return e,ok&&owner==index.base.source
  }
  selected,ok:=lookup(ix)
  if !ok||!typedIRCheckedLoweredReceiverChronology(ix,selected,row.ref,row.form,row.at){
   t.Fatal("actual immutable original receiver body/source chronology absent")
  }
  // Snapshot the complete actual physical row slices separately for
  // exact restoration. Each mutant below moves real instructions and
  // retains their original SSA values, types and original source spans.
  original:=map[IRBlockID][]IRInstr{}
  save:=func(id IRBlockID){if original[id]==nil{original[id]=slices.Clone(entry.Blocks[id].Instrs)}}
  restore:=func(){for id,ins:=range original{entry.Blocks[id].Instrs=ins}}
  defer restore()
  switch tc.name{
  case "enclosing-multi-assignment","earlier-source-stores-same-formation":
   var assignment *ast.AssignStmt
   ast.Inspect(entry.Body,func(n ast.Node)bool{
    a,ok:=n.(*ast.AssignStmt)
    if ok&&a.Tok==token.ASSIGN&&len(a.Lhs)==2&&len(a.Rhs)==2{
     if assignment!=nil{t.Fatal("duplicate original multi-assignment")};assignment=a
    };return true
   })
   if assignment==nil{t.Fatal("actual original multi-assignment missing")}
   var stores []typedIRStaticCallablePosition
   for _,physical:=range ix.checkedSourceOccurrences(p.SpanNode(assignment)){
    if !physical.term&&physical.op==IRStore&&physical.span==p.SpanNode(assignment){stores=append(stores,physical.pos)}
   }
   if len(stores)!=2||stores[0].block!=row.at.block||stores[1].block!=row.at.block{
    t.Fatal("actual two original independent assignment store rows missing")
   }
   if stores[0].index>stores[1].index{stores[0],stores[1]=stores[1],stores[0]}
   block:=&entry.Blocks[row.at.block];save(block.ID);ins:=original[block.ID]
   first,last:=stores[0].index,stores[1].index
   lhs,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.Ident);if !ok{t.Fatal("actual original source assignment target missing")}
   object:=ix.base.source.Info.Uses[lhs]
   op:=ins[first]
   if len(op.Inputs)!=1||len(op.Places)!=1||p.Symbols[entry.Places[op.Places[0]].Symbol].Object!=object{
    t.Fatal("actual selected original assignment store root differs")
   }
   if tc.name=="enclosing-multi-assignment"{
    if first<=row.at.index||!ix.dominates(ix.positions[op.Inputs[0]],row.sampled){t.Fatal("actual original no-write-before-receiver staging missing")}
    moved:=append([]IRInstr(nil),ins[:row.sampled.index]...)
    moved=append(moved,op);moved=append(moved,ins[row.sampled.index:first]...);moved=append(moved,ins[first+1:]...)
    block.Instrs=moved
   }else{
    // Two original stores to the same checked source object execute
    // after both RHS operands. Reverse only these independent valid
    // writes, leaving receiver producer and formation at exactly the
    // original physical positions. This requires whole body custody,
    // not merely a snapshot of the MethodRef's own row number.
    second:=ins[last]
    if last>=row.sampled.index||len(second.Inputs)!=1||len(second.Places)!=1||
       entry.Places[second.Places[0]].Symbol!=entry.Places[op.Places[0]].Symbol||
       op.Inputs[0]==second.Inputs[0]||!ix.dominates(ix.positions[second.Inputs[0]],stores[0]){
     t.Fatal("actual same-symbol two original ordered writes differ")
    }
    changed:=slices.Clone(ins);changed[first],changed[last]=changed[last],changed[first];block.Instrs=changed
   }
  case "grouped-var-spec":
   var bump *ast.CallExpr
   ast.Inspect(entry.Body,func(n ast.Node)bool{
    ce,ok:=n.(*ast.CallExpr)
    if ok{if id,yes:=ast.Unparen(ce.Fun).(*ast.Ident);yes&&id.Name=="bump"{if bump!=nil{t.Fatal("duplicate bump")};bump=ce}}
    return true
   })
   if bump==nil{t.Fatal("actual original preceding var spec invocation missing")}
   var at typedIRStaticCallablePosition
   for _,physical:=range ix.checkedSourceOccurrences(p.SpanNode(bump)){
    if !physical.term&&physical.op==IRCall&&physical.span==p.SpanNode(bump){
     if at.block!=0{t.Fatal("duplicate original preceding spec actual call")};at=physical.pos
    }
   }
   if at.block!=row.at.block||at.index>=row.sampled.index{t.Fatal("actual preceding var spec and receiver order differs")}
   block:=&entry.Blocks[at.block];save(block.ID);ins:=original[block.ID]
   moved:=append([]IRInstr(nil),ins[row.sampled.index:row.at.index+1]...)
   changed:=append([]IRInstr(nil),ins[:at.index]...)
   changed=append(changed,moved...);changed=append(changed,ins[at.index:row.sampled.index]...);changed=append(changed,ins[row.at.index+1:]...)
   block.Instrs=changed
  case "switch-no-match-probe":
   use:=ix.base.uses[row.form.Results[0]]
   if use.forbidden||use.calls!=1||use.block!=row.at.block||use.index!=row.at.index+1||len(use.consumer.Inputs)!=0{
    t.Fatal("actual original second probe's no-argument MethodRef and invocation differ")
   }
   var preceding IRBlockID
   for _,block:=range entry.Blocks[1:]{
    term:=block.Term
    if term.Kind==IRBranch&&len(term.Targets)==2&&term.Targets[1]==row.at.block{
     if preceding!=0{t.Fatal("duplicate preceding switch no-match edge")};preceding=block.ID
    }
   }
   if preceding==0||preceding==row.at.block{t.Fatal("actual preceding no-match switch probe missing")}
   save(preceding);save(row.at.block)
   first,second:=original[preceding],original[row.at.block]
   moved:=slices.Clone(second[row.sampled.index:use.index+1])
   entry.Blocks[preceding].Instrs=append(slices.Clone(first),moved...)
   entry.Blocks[row.at.block].Instrs=append(slices.Clone(second[:row.sampled.index]),second[use.index+1:]...)
  default:t.Fatal("unexpected chronology test")
  }
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual source-context adversary must remain verifier-valid",err)}
  fresh:=newTypedIRStaticCallableIndex(b,entry,files)
  if fresh==nil{t.Fatal("actual displaced source frame missing")}
  form:=fresh.positions[row.form.Results[0]];at:=fresh.positions[row.form.Inputs[0]]
  sample,ok:=fresh.producer(row.form.Inputs[0]);expr,sourceOK:=lookup(fresh)
  if !ok||!sourceOK||expr!=selected||!fresh.instructionAt(form,row.form)||sample.Op!=IRLoad||len(sample.Places)!=1||
     at.block!=form.block||at.index+1!=form.index{
   t.Fatal("actual source receiver and MethodRef window did not remain intact")
  }
  proved:=map[typedIRStaticCallablePosition]bool{}
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:fresh,source:fresh.base.source,operandBlock:at.block,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:proved}
  if !proof.place(row.ref.ReceiverBase,sample.Places[0],row.ref.DeclaredReceiver,at,0){t.Fatal("actual original receiver source Place should independently remain valid")}
  proved[at]=true
  if len(proved)!=1||!typedIRBoundReceiverExactSourceRows(fresh,row.ref.ReceiverBase,form,proved){
   t.Fatal("actual unchanged direct receiver producer/source footprint differs")
  }
  if tc.name=="earlier-source-stores-same-formation"&&form!=row.at{t.Fatal("actual whole-body control unexpectedly moves the MethodRef formation")}
  if typedIRCheckedLoweredReceiverChronology(fresh,expr,row.ref,row.form,form)||
     typedIRBoundSampledReceiverSourceStorage(fresh,row.ref,row.form,form){
   t.Fatal("changed enclosing original source lowering chronology gained receiver authority")
  }
  restore();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  restored:=newTypedIRStaticCallableIndex(b,entry,files)
  if restored==nil{t.Fatal("restored actual checked source frame missing")}
  originalSource,ok:=lookup(restored)
  if !ok||!typedIRCheckedLoweredReceiverChronology(restored,originalSource,row.ref,row.form,row.at)||
     !typedIRBoundSampledReceiverSourceStorage(restored,row.ref,row.form,row.at){
   t.Fatal("actual original whole-body source chronology did not restore")
  }
 })}
}
