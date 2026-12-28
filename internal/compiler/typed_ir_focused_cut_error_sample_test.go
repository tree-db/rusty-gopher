package compiler

import(
 "go/ast"
 "go/types"
 "testing"
)

func TestTypedIRPrivateCheckedCutErrorDestinationChronology(t *testing.T){
 const src=`package main
func cut()error{return nil}
func gather(other error)error{
 saved:=other
 err:=cut()
 if err!=nil{return err}
 return saved
}
func main(){_ = gather(nil)}
`
 p,_,_:=typedIRCheckedParentDynamicRegionCommand(t,src)
 if p==nil||verifyTypedIR(p)!=nil{t.Fatal("missing actual ordinary checked error result graph")}
 var f *IRFunction
 for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="gather"{f=fn}}
 if f==nil{t.Fatal("missing actual checked source root")}
 owner:=p.SourcePackage(f.Package)
 if owner==nil||owner.Info==nil{t.Fatal("missing actual checked source owner")}
 var assign *ast.AssignStmt;var obj types.Object;var call *ast.CallExpr
 ast.Inspect(f.Body,func(n ast.Node)bool{
  s,ok:=n.(*ast.AssignStmt)
  if !ok||len(s.Lhs)!=1||len(s.Rhs)!=1{return true}
  id,ok:=s.Lhs[0].(*ast.Ident);if !ok||id.Name!="err"{return true}
  assign=s;obj=owner.Info.Defs[id];call,_=s.Rhs[0].(*ast.CallExpr)
  return true
 })
 if assign==nil||obj==nil||call==nil{t.Fatal("different source cut short declaration")}
 type point struct{block IRBlockID;index int;op IRInstr}
 defs:=map[IRValueID]point{};var invoke,check point
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  for _,id:=range op.Results{defs[id]=point{b.ID,j,op}}
  if op.Op==IRCall&&op.Span==p.SpanNode(call){invoke=point{b.ID,j,op}}
  if op.Op==IRIsNil{check=point{b.ID,j,op}}
 }}
 if invoke.block==0||check.block!=invoke.block||len(check.op.Inputs)!=1||len(invoke.op.Results)!=1{t.Fatal("different actual cut result and guard physical shape")}
 sampled:=defs[check.op.Inputs[0]]
 if sampled.block!=invoke.block||len(sampled.op.Places)!=1{t.Fatal("different actual guard sample")}
 slot:=f.Places[sampled.op.Places[0]].Symbol
 result:=invoke.op.Results[0]
 if !typedIRPrivateCheckedCutErrorSample(p,f,slot,obj,assign,invoke.block,invoke.index,result,sampled.index){t.Fatal("original checked cut error destination refused")}
 old:=f.Blocks[invoke.block].Instrs
 other:=IRValueID(0);store:=-1
 for j,op:=range old{
  if j<invoke.index&&op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1&&
   f.Places[op.Places[0]].Symbol==f.Params[0]&&f.Values[op.Results[0]].Type==f.Values[result].Type{other=op.Results[0]}
  if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&op.Inputs[0]==result&&f.Places[op.Places[0]].Symbol==slot{store=j}
 }
 if other==0||store<=invoke.index||store>=sampled.index{t.Fatal("missing actual earlier same-type alternate error value or checked store")}
 copied:=typedIRRecoverCopiedInstruction(old[store]);copied.Inputs[0]=other
 newer:=append([]IRInstr{},old[:store+1]...);newer=append(newer,copied);newer=append(newer,old[store+1:]...)
 f.Blocks[invoke.block].Instrs=newer
 ordinaryErr:=verifyTypedIR(p)
 accepted:=typedIRPrivateCheckedCutErrorSample(p,f,slot,obj,assign,invoke.block,invoke.index,result,sampled.index+1)
 f.Blocks[invoke.block].Instrs=old
 if ordinaryErr!=nil||accepted{t.Fatalf("different verifier-valid copied competing error destination: ordinary=%v private accepted=%v",ordinaryErr,accepted)}
 if verifyTypedIR(p)!=nil||!typedIRPrivateCheckedCutErrorSample(p,f,slot,obj,assign,invoke.block,invoke.index,result,sampled.index){
  t.Fatal("restored actual checked destination did not qualify")
 }
}

func TestTypedIRPrivateBroadCallbackOperandSourceChronology(t *testing.T){
 const src=`package main
func take(a,b []byte,x,y uint32)bool{return len(a)==len(b)&&x==y}
func gather(a,b []byte,off int,x,y uint32)bool{return take(a[off:off+2],b[off:off+2],x,y)}
func main(){_ = gather(make([]byte,4),make([]byte,4),1,3,4)}
`
 p,_,_:=typedIRCheckedParentDynamicRegionCommand(t,src)
 if p==nil||verifyTypedIR(p)!=nil{t.Fatal("missing actual ordinary checked argument graph")}
 var f *IRFunction
 for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="gather"{f=fn}}
 if f==nil{t.Fatal("missing actual ordinary checked source frame")}
 info:=p.SourcePackage(f.Package).Info
 var source *ast.CallExpr
 ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.CallExpr);ok{source=x};return true})
 if source==nil||len(source.Args)!=4{t.Fatal("different actual checked source argument list")}
 var block IRBlockID;at:=-1
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op==IRCall&&op.Span==p.SpanNode(source){if block!=0{t.Fatal("duplicate actual physical call")};block=b.ID;at=j}
 }}
 if block==0||at<0{t.Fatal("missing actual checked direct call")}
 proof:=func()*typedIRPrivateCallbackOperands{
  points:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}}}
  return &typedIRPrivateCallbackOperands{p:p,f:f,info:info,block:block,points:points}
 }
 old:=f.Blocks[block].Instrs;original:=old[at]
 q:=proof()
 if len(original.Inputs)!=4||!q.arguments(source,original,-1,at){t.Fatal("different actual original checked argument producer chronology")}
 for _,pair:=range [][2]int{{0,1},{2,3}}{
  if f.Values[original.Inputs[pair[0]]].Type!=f.Values[original.Inputs[pair[1]]].Type{t.Fatal("different actual same-type source arguments")}
  copied:=typedIRRecoverCopiedInstruction(original)
  copied.Inputs[pair[0]],copied.Inputs[pair[1]]=copied.Inputs[pair[1]],copied.Inputs[pair[0]]
  updated:=append([]IRInstr{},old...);updated[at]=copied
  f.Blocks[block].Instrs=updated
  ordinaryErr:=verifyTypedIR(p);accepted:=proof().arguments(source,copied,-1,at)
  f.Blocks[block].Instrs=old
  if ordinaryErr!=nil||accepted{t.Fatalf("different actual verifier-valid same-type source swap: ordinary=%v private=%v",ordinaryErr,accepted)}
 }
 first,second:=q.points[original.Inputs[0]],q.points[original.Inputs[1]]
 if first.op.Op!=IRSliceView||second.op.Op!=IRSliceView||len(second.op.Inputs)==0{t.Fatal("different actual checked slice operands")}
 later:=q.points[second.op.Inputs[0]]
 if later.op.Op!=IRLoad||later.block!=block||first.block!=block||later.index<=first.index||later.index>=second.index{
  t.Fatal("different original checked later source descriptor sample")
 }
 moved:=append([]IRInstr{},old[:first.index]...)
 moved=append(moved,old[later.index])
 moved=append(moved,old[first.index:later.index]...)
 moved=append(moved,old[later.index+1:]...)
 f.Blocks[block].Instrs=moved
 ordinaryErr:=verifyTypedIR(p);accepted:=proof().arguments(source,original,-1,at)
 f.Blocks[block].Instrs=old
 if ordinaryErr!=nil||accepted{t.Fatalf("different actual verifier-valid hoisted later argument subtree: ordinary=%v private=%v",ordinaryErr,accepted)}
 if verifyTypedIR(p)!=nil||!proof().arguments(source,original,-1,at){t.Fatal("restored actual checked operand source proof")}
}
