package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

// Fresh source-only origin composition. This exact planned new
// fixture is authenticated here before any separate first app run.
func TestTypedIRExplicitMethodCheckedOriginParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-direct-method-origin-parity","main.go"))
 if e!=nil||len(raw)!=1185||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="a5fbccf34d2cb2d63b10408b4e740502d3902684"{
  t.Fatal("different planned explicit-origin source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual entry missing")}
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual entry census missing")};return x
 }
 index:=newIndex();flow:=index.explicitOriginFlow(nil,nil)
 if flow==nil{t.Fatal("actual origin CFG/slot census missing")}
 frame:=flow.frame;source:=index.base.source
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if o,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[o.Name()]!=0{t.Fatal("duplicate checked slot")};slots[o.Name()]=id}}
 type actualOriginCall struct{
  op,receiver,arg IRInstr
  edge *typedIRRegionExplicitMethodEdge
  receiverAt,argAt typedIRStaticCallablePosition
  branch,skip,rhs IRBlockID
  rhsStore typedIRStaticCallablePosition
 }
 calls:=map[string]actualOriginCall{}
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=14||len(targets)!=1{t.Fatal("actual seven complete explicit origin edges missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary origin/shared worker partition missing",e)}
 region:=plan.region;spawns:=0
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op==IRGo{spawns++;if region.owns(p.Function(i.Symbol)){t.Fatal("actual shared worker not isolated")}}
  if i.Op!=IRCall||i.Callee==0{continue}
  receipt,ok:=typedIRRegionImmediateExplicitMethod(b,entry,i,index)
  if !ok||receipt==nil||receipt.target==nil||receipt.target.Decl==nil||receipt.target.Decl.Name.Name!="Eval"||
     !targets[receipt.target]||!region.owns(receipt.target)||len(i.Inputs)!=2||len(i.Results)!=1{
   t.Fatal("actual direct checked concrete method origin missing")
  }
  formation:=typedIRParentRegionSite{entry,receipt.constructor.block,receipt.constructor.index}
  invocation:=typedIRParentRegionSite{entry,receipt.invocation.block,receipt.invocation.index}
  constructor,ok:=frame.instruction(receipt.constructor)
  if !ok||constructor.Op!=IRMethodRef||constructor.Receiver!=IRReceiverExplicit||len(constructor.Inputs)!=0||
     edges[formation]!=receipt.target||edges[invocation]!=receipt.target||
     !region.at(entry,formation.b,formation.j,constructor)||!region.at(entry,invocation.b,invocation.j,i){
   t.Fatal("actual constructor/call not independently ordinary")
  }
  uses:=frame.inputUses[i.Results[0]]
  if len(uses)!=1||frame.nonInput[i.Results[0]]{t.Fatal("actual result observation slot missing")}
  store,ok:=frame.instruction(uses[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||len(store.Inputs)!=1||!frame.dominates(receipt.invocation,uses[0]){
   t.Fatal("actual original method result store missing")
  }
  slot:=entry.Places[store.Places[0]].Symbol
  if slot==0||int(slot)>=len(p.Symbols){t.Fatal("actual caller result slot missing")}
  object,ok:=p.Symbols[slot].Object.(*types.Var)
  if !ok{t.Fatal("actual caller result source object missing")}
  key:=object.Name()
  if slots[key]!=slot||calls[key].edge!=nil{t.Fatal("actual distinct caller source result missing",key)}
  receiver,ok:=index.producer(i.Inputs[0]);arg,argOK:=index.producer(i.Inputs[1])
  receiverAt,argAt:=index.positions[i.Inputs[0]],index.positions[i.Inputs[1]]
  if !ok||!argOK||!frame.dominates(receipt.constructor,receiverAt)||!frame.dominates(receiverAt,argAt)||!frame.dominates(argAt,receipt.invocation)||
     receiver.Span!=p.SpanNode(receipt.source.Args[0])||arg.Span!=p.SpanNode(receipt.source.Args[1]){
   t.Fatal("actual original ordered receiver/argument producer differs",key)
  }
  row:=actualOriginCall{op:i,receiver:receiver,arg:arg,edge:receipt,receiverAt:receiverAt,argAt:argAt}
  if key=="nilValue"{
   id,ok:=ast.Unparen(receipt.source.Args[0]).(*ast.Ident)
   if !ok||source.Info.Uses[id]!=types.Universe.Lookup("nil")||receiver.Op!=IRZero||len(receiver.Inputs)+len(receiver.Places)!=0{
    t.Fatal("actual contextual predeclared nil to exact pointer zero missing")
   }
  }else{
   address,ok:=ast.Unparen(receipt.source.Args[0]).(*ast.UnaryExpr)
   if !ok||address.Op!=token.AND||receiver.Op!=IRComposite||len(receiver.Places)!=0{t.Fatal("actual fresh composite address producer missing",key)}
   literal,ok:=ast.Unparen(address.X).(*ast.CompositeLit)
   if !ok||len(literal.Elts)!=len(receiver.Inputs)||len(literal.Elts)!=len(receiver.CompositeKeys){t.Fatal("actual checked literal operand roster differs",key)}
   if key=="empty"&&len(literal.Elts)!=0{t.Fatal("actual zero-field fresh composite missing")}
  }
  if binary,ok:=ast.Unparen(receipt.source.Args[1]).(*ast.BinaryExpr);ok{
   if binary.Op!=token.LAND&&binary.Op!=token.LOR||arg.Op!=IRLoad||len(arg.Places)!=1||
      receipt.constructor.block==receipt.invocation.block||!frame.once(argAt.block){
    t.Fatal("actual short-circuit cross-block call not proved",key)
   }
   temp:=entry.Places[arg.Places[0]].Symbol
   decls:=frame.symbolEffects[temp]
   if len(decls)!=1{t.Fatal("actual unique short-circuit temporary not found",key)}
   row.branch=decls[0].block
   term:=entry.Blocks[row.branch].Term
   if term.Kind!=IRBranch||len(term.Targets)!=2||len(term.Inputs)!=1||term.Span!=p.SpanNode(binary){t.Fatal("actual source branch missing",key)}
   row.rhs,row.skip=term.Targets[0],term.Targets[1]
   if binary.Op==token.LOR{row.rhs,row.skip=row.skip,row.rhs}
   left,ok:=index.producer(term.Inputs[0]);leftSource,yes:=ast.Unparen(binary.X).(*ast.Ident)
   if !ok||!yes||left.Op!=IRLoad||len(left.Places)!=1||entry.Places[left.Places[0]].Symbol!=slots[leftSource.Name]||
      source.Info.Uses[leftSource]!=p.Symbols[slots[leftSource.Name]].Object{t.Fatal("actual exact left boolean source differs",key)}
   for _,place:=range frame.roots[temp]{for _,pos:=range frame.placeUses[place]{
    op,ok:=frame.instruction(pos)
    if ok&&op.Op==IRStore&&pos.block==row.rhs{
     if row.rhsStore.block!=0||len(op.Inputs)!=1{t.Fatal("actual RHS store roster differs",key)}
     producer,ok:=index.producer(op.Inputs[0])
     rhs,yes:=ast.Unparen(binary.Y).(*ast.CallExpr)
     target,proved:=typedIRRegionDirectTarget(b,entry,producer)
     if !ok||!yes||!proved||target==nil||target.Decl==nil||target.Decl.Name.Name!="touched"||producer.Span!=p.SpanNode(rhs)||
        !frame.dominates(index.positions[op.Inputs[0]],pos){t.Fatal("actual RHS callback not selected on its checked arm",key)}
     row.rhsStore=pos
    }
   }}
   if row.rhsStore.block==0{t.Fatal("actual RHS source callback store missing",key)}
  }else if receipt.constructor.block!=receipt.invocation.block{t.Fatal("unexpected cross-block expression",key)}
  calls[key]=row
 }}
 if spawns!=1||len(calls)!=7{t.Fatal("actual complete fixture call roster differs")}
 for _,key:=range []string{"empty","nilValue","first","second","nested","orSkip","orRun"}{if calls[key].edge==nil{t.Fatal("actual checked caller observation missing",key)}}
 for _,key:=range []string{"first","second","orSkip","orRun"}{if calls[key].branch==0||calls[key].rhsStore.block==0{t.Fatal("actual short-circuit receipt missing",key)}}
 // The source test exercises genuine original operand identities. Each
 // same-typed/span mutant is restored before verifying/reproving source.
 rejected:=func(name,key string,mutate func()func()){
  t.Helper();restore:=mutate()
  badIndex:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  bad,admitted:=typedIRRegionImmediateExplicitMethod(b,entry,calls[key].op,badIndex)
  restore()
  if badIndex==nil{t.Fatal("mutant unexpectedly changed unrelated index",name)}
  if admitted||bad!=nil{t.Fatal("counterfeit checked origin admitted",name)}
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("original program not restored",name,e)}
  clean,ok:=typedIRRegionImmediateExplicitMethod(b,entry,calls[key].op,newIndex())
  if !ok||clean==nil{t.Fatal("authentic origin lost after restoration",name)}
 }
 replace:=func(pos typedIRStaticCallablePosition,bad IRInstr)func(){
  old:=entry.Blocks[pos.block].Instrs[pos.index]
  entry.Blocks[pos.block].Instrs[pos.index]=bad
  return func(){entry.Blocks[pos.block].Instrs[pos.index]=old}
 }
 compositeInput:=func(op IRInstr,field int)IRValueID{
  for j,key:=range op.CompositeKeys{if len(key)==1&&key[0]==field{return op.Inputs[j]}}
  t.Fatal("actual composite field input missing",field);return 0
 }
 rejected("same-typed-swapped-checked-struct-fields","nested",func()func(){
  row:=calls["nested"];op:=row.receiver
  keys:=append([][]int(nil),op.CompositeKeys...)
  changed:=0
  for j,key:=range keys{if len(key)==1&&(key[0]==2||key[0]==3){keys[j]=[]int{5-key[0]};changed++}}
  if changed!=2{t.Fatal("actual distinct same-typed checked fields missing")}
  bad:=op;bad.CompositeKeys=keys;return replace(row.receiverAt,bad)
 })
 rejected("same-type-and-span-wrong-checked-literal-value","nested",func()func(){
  value:=compositeInput(calls["nested"].receiver,2)
  op,ok:=index.producer(value)
  if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual checked literal scalar value missing")}
  n,ok:=constant.Int64Val(op.Constant);if !ok||n!=3{t.Fatal("actual checked bias literal differs")}
  bad:=op;bad.Constant=constant.MakeInt64(99);return replace(index.positions[value],bad)
 })
 rejected("same-length-sparse-sequence-swapped-keys","nested",func()func(){
  value:=compositeInput(calls["nested"].receiver,0)
  op,ok:=index.producer(value)
  if !ok||op.Op!=IRComposite||op.Index!=3||len(op.CompositeKeys)!=2||
     len(op.CompositeKeys[0])!=1||op.CompositeKeys[0][0]!=2||len(op.CompositeKeys[1])!=1||op.CompositeKeys[1][0]!=0{
   t.Fatal("actual sparse checked sequence metadata differs")
  }
  bad:=op;bad.CompositeKeys=[][]int{{0},{2}};return replace(index.positions[value],bad)
 })
 rejected("same-pointer-type-nonnil-fresh-origin-not-contextual-zero","nilValue",func()func(){
  row:=calls["nilValue"];bad:=row.receiver;bad.Op=IRComposite
  return replace(row.receiverAt,bad)
 })
 rejected("swapped-branch-direction-with-identical-dominance","first",func()func(){
  row:=calls["first"];old:=entry.Blocks[row.branch].Term
  bad:=old;bad.Targets=[]IRBlockID{old.Targets[1],old.Targets[0]};entry.Blocks[row.branch].Term=bad
  return func(){entry.Blocks[row.branch].Term=old}
 })
 rejected("wrong-same-typed-right-branch-result","second",func()func(){
  row:=calls["second"];op:=entry.Blocks[row.rhsStore.block].Instrs[row.rhsStore.index]
  left:=entry.Blocks[row.branch].Term.Inputs[0]
  if len(op.Inputs)!=1||op.Inputs[0]==left||!types.Identical(typedIRMethodSiteValueType(p,entry,left),typedIRMethodSiteValueType(p,entry,op.Inputs[0])){
   t.Fatal("actual same-typed distinct branch operands missing")
  }
  bad:=op;bad.Inputs=[]IRValueID{left};return replace(row.rhsStore,bad)
 })
 rejected("unaccounted-path-specific-rhs-store","second",func()func(){
  row:=calls["second"];pos:=row.rhsStore;old:=entry.Blocks[pos.block].Instrs
  store:=old[pos.index]
  if store.Op!=IRStore||pos.index!=len(old)-1||len(store.Inputs)!=1||len(store.Places)!=1{
   t.Fatal("actual final checked RHS store missing")
  }
  value:=store.Inputs[0];var unrelated IRPlaceID
  for _,place:=range entry.Places{
   if place.Kind==IRPlaceSymbol&&place.Symbol==slots["no"]&&
      types.Identical(typedIRMethodSiteType(p,place.Type),typedIRMethodSiteValueType(p,entry,value)){
    unrelated=place.ID;break
   }
  }
  if unrelated==0||entry.Places[unrelated].Symbol==entry.Places[store.Places[0]].Symbol{
   t.Fatal("actual unrelated same-typed checked bool storage missing")
  }
  inserted:=IRInstr{Op:IRStore,Inputs:[]IRValueID{value},Places:[]IRPlaceID{unrelated},Span:store.Span}
  patched:=append([]IRInstr(nil),old[:pos.index]...)
  patched=append(patched,inserted,store)
  entry.Blocks[pos.block].Instrs=patched
  restore:=func(){entry.Blocks[pos.block].Instrs=old}
  if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra unrelated RHS store must remain valid physical IR",e)}
  mutant:=newIndex()
  binary,ok:=ast.Unparen(row.edge.source.Args[1]).(*ast.BinaryExpr)
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:mutant,source:source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},
   after:mutant.positions[row.op.Inputs[0]],operandBlock:pos.block}
  final:=typedIRStaticCallablePosition{pos.block,pos.index+1}
  if !ok||!proof.value(binary.Y,value,typedIRMethodSiteValueType(p,entry,value),final,0,true){
   restore();t.Fatal("original RHS operand must remain independently authentic despite added unrelated effect")
  }
  return restore
 })
 rejected("invocation-block-reentry-without-constructor","second",func()func(){
  id:=calls["second"].edge.invocation.block;old:=entry.Blocks[id].Term
  if id==calls["second"].edge.constructor.block||old.Kind!=IRBranch||len(old.Targets)!=2{t.Fatal("actual distinct subsequent argument branch missing")}
  bad:=old;bad.Targets=[]IRBlockID{id,old.Targets[1]};entry.Blocks[id].Term=bad
  return func(){entry.Blocks[id].Term=old}
 })
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}

func TestTypedIRExplicitCrossBlockOriginBoundaries(t *testing.T){
 for _,row:=range []struct{name,source string;worker bool}{
  {"worker-target-remains-unowned",`package main
type Buffer struct{ Values []int }
func(b *Buffer) Eval(flag bool)int{if flag{return b.Values[0]};return 0}
func worker(out chan any){a,b:=true,false;out<-uint16((*Buffer).Eval(&Buffer{Values:[]int{7}},a&&b))}
func main(){a,b:=true,true;out:=make(chan any,1);go worker(out);println((*Buffer).Eval(&Buffer{Values:[]int{3}},a&&b),(<-out).(uint16))}
`,true},
  {"unproved-reentered-cross-block-held",`package main
type Buffer struct{ Values []int }
func(b *Buffer) Eval(flag bool)int{if flag{return b.Values[0]};return 0}
func worker(out chan any){out<-uint16(6)}
func main(){a,b:=true,false;out:=make(chan any,1);go worker(out);total:=0;for j:=0;j<2;j++{total+=(*Buffer).Eval(&Buffer{Values:[]int{3}},a&&b)};println(total,(<-out).(uint16))}
`,false},
 }{
  t.Run(row.name,func(t *testing.T){
   p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
   sites,proven:=0,0
   files:=newTypedIRRecursiveMethodFileIndex(p)
   for _,f:=range p.Functions{
    ix:=newTypedIRStaticCallableIndex(b,f,files)
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
     if op.Op!=IRCall||op.Callee==0{continue}
     sites++
     if edge,ok:=typedIRRegionImmediateExplicitMethod(b,f,op,ix);ok{
      if edge==nil||edge.constructor.block==edge.invocation.block||!row.worker{t.Fatal("unexpected cross-block ownership authority")}
      proven++
     }
    }}
   }
   if row.worker&&(sites!=2||proven!=2)||!row.worker&&(sites!=1||proven!=0){t.Fatal("actual adjacent physical direct call roster differs",sites,proven)}
   if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("actual worker/reentry boundary gained a partial ordinary region")}
   plan,_:=prepareTypedIRSharedPointers(p,q)
   if plan!=nil&&plan.region!=nil{t.Fatal("actual worker/reentry boundary gained mixed region authority")}
  })
 }
}
