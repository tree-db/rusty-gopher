package compiler

import "testing"

// Structural CFG controls for the final epoch theorem. These do not
// stand in for actual selected IR consumers or concrete interface dispatch.
func TestTypedIROwnedTransientIREpoch(t *testing.T){
 for _,name:=range []string{"direct","branch-transition","fresh-loop","stale-loop","bypass-seed","transition-after-last-use"}{
 t.Run(name,func(t *testing.T){
  f:=&IRFunction{Blocks:[]IRBlock{{}}}
  a:=f.NewBlock();f.Entry=a
  emit:=func(block IRBlockID,op IROp)int{j:=len(f.Blocks[block].Instrs);f.Emit(block,IRInstr{Op:op});return j}
  ret:=func(block IRBlockID){f.Terminate(block,IRTerminator{Kind:IRReturn})}
  jump:=func(block,target IRBlockID){f.Terminate(block,IRTerminator{Kind:IRJump,Targets:[]IRBlockID{target}})}
  branch:=func(block,left,right IRBlockID){f.Terminate(block,IRTerminator{Kind:IRBranch,Targets:[]IRBlockID{left,right}})}
  var seed,use typedIRManualResourceLocation
  wantFailure:=false
  switch name{
  case "direct":
   seed=typedIRManualResourceLocation{f,a,emit(a,IRCallInterface)}
   emit(a,IRLoad);use=typedIRManualResourceLocation{f,a,emit(a,IRLen)};ret(a)
  case "branch-transition":
   seed=typedIRManualResourceLocation{f,a,emit(a,IRCallInterface)}
   left,right,end:=f.NewBlock(),f.NewBlock(),f.NewBlock();branch(a,left,right)
   emit(left,IRCallInterface);jump(left,end);emit(right,IRLoad);jump(right,end)
   use=typedIRManualResourceLocation{f,end,emit(end,IRLen)};ret(end);wantFailure=true
  case "fresh-loop":
   seed=typedIRManualResourceLocation{f,a,emit(a,IRCallInterface)}
   use=typedIRManualResourceLocation{f,a,emit(a,IRLen)};emit(a,IRCallInterface);jump(a,a)
  case "stale-loop":
   seed=typedIRManualResourceLocation{f,a,emit(a,IRCallInterface)}
   loop,end:=f.NewBlock(),f.NewBlock();jump(a,loop)
   use=typedIRManualResourceLocation{f,loop,emit(loop,IRLen)};emit(loop,IRCallInterface);branch(loop,loop,end);ret(end);wantFailure=true
  case "bypass-seed":
   left,end:=f.NewBlock(),f.NewBlock();branch(a,left,end)
   seed=typedIRManualResourceLocation{f,left,emit(left,IRCallInterface)};jump(left,end)
   use=typedIRManualResourceLocation{f,end,emit(end,IRLen)};ret(end);wantFailure=true
  case "transition-after-last-use":
   seed=typedIRManualResourceLocation{f,a,emit(a,IRCallInterface)}
   use=typedIRManualResourceLocation{f,a,emit(a,IRLen)};emit(a,IRCallInterface);ret(a)
  }
  err:=typedIROwnedTransientIREpoch(f,seed,use,func(_ IRBlockID,_ int,i IRInstr)bool{return i.Op==IRCallInterface})
  if (err!=nil)!=wantFailure{t.Fatalf("different actual CFG epoch classification: %v",err)}
 })
 }
}

func TestTypedIROwnedTransientIRPassiveClosedCensus(t *testing.T){
 for _,op:=range []IROp{IRCall,IRCallInterface,IRManualInvoke,IRManualLocalResourceInvoke,IRGo,IRGoMethod,IRGoClosure,IRSelectCommit,IRInvalid,IROp(255)}{
  if typedIROwnedTransientIRPassive(op){t.Fatalf("effect or unknown op %d treated as passive",op)}
 }
 for _,op:=range []IROp{IRLoad,IRConst,IRIsNil,IRLen,IRSliceView}{
  if !typedIROwnedTransientIRPassive(op){t.Fatalf("proved sampled operation %d refused",op)}
 }
}

func TestTypedIROwnedTransientViewCheckedOperandForms(t *testing.T){
 direct:=IRInstr{Op:IRCall,Callee:1}
 dynamic:=IRInstr{Op:IRCallInterface,Inputs:[]IRValueID{1},Symbol:2,Receiver:IRReceiverInterface}
 if !typedIROwnedTransientViewOperands(direct)||!typedIROwnedTransientViewOperands(dynamic){t.Fatal("missing exact direct bound or dynamic interface operand form")}
 for _,bad:=range []IRInstr{
  {Op:IRCall,Callee:1,Inputs:[]IRValueID{2}},
  {Op:IRCall,Callee:1,Symbol:2},
  {Op:IRCall,Inputs:[]IRValueID{1}},
  {Op:IRCallInterface,Inputs:[]IRValueID{1},Symbol:2,Callee:3,Receiver:IRReceiverInterface},
  {Op:IRCallInterface,Inputs:[]IRValueID{1,2},Symbol:2,Receiver:IRReceiverInterface},
  {Op:IRCallInterface,Inputs:[]IRValueID{0},Symbol:2,Receiver:IRReceiverInterface},
  {Op:IRCallInterface,Inputs:[]IRValueID{1},Symbol:2},
 }{if typedIROwnedTransientViewOperands(bad){t.Fatal("accepted contradictory direct or dynamic call operand form")}}
}
