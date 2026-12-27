package compiler

import (
 "bytes"
 "go/constant"
 "strings"
 "testing"
)

const readableConstantBranchSource=`package main
func choose(n int)int{
 const enabled=true
 if enabled{n+=1}else{n-=1}
 if (false){n+=100}
 if 2<3{n+=2}
 if n>0{n++}
 return n
}
func main(){println(choose(3))}
`

func TestTypedIRReadableCheckedConstantBranches(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableConstantBranchSource,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual constant branch profile manifest",profile)}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("constant branch presentation changed source manifest")}
 }
 fn:=readableStraightActualFunction(t,p,"choose")
 q:=typedIRReadableGraph(p,fn)
 if q==nil||!typedIRReadableBranchSources(p,fn,q.branchOnly){t.Fatal("actual checked constant/comparison branches refused")}
 constants,comparisons:=0,0
 var chosen IRValueID
 var producer *IRInstr
 for id,block:=range q.branchOnly{
  for i:=range fn.Blocks[block].Instrs{
   op:=&fn.Blocks[block].Instrs[i]
   if len(op.Results)!=1||op.Results[0]!=id{continue}
   if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.Bool{
    constants++
    if chosen==0{chosen,producer=id,op}
   }else if op.Op==IRBinary&&typedIRReadableComparison(op.Token){comparisons++}
  }
 }
 if constants!=3||comparisons!=1||producer==nil{t.Fatal("different actual constant/comparison branch producer census",constants,comparisons)}
 plan:=typedIRReadableRegions(p,fn,owners[3])
 if plan==nil{t.Fatal("actual constant branches did not structure")}
 combined:=readableStraightFunctionText(t,p,fn)
 if strings.Contains(combined,"match pc {")||strings.Count(combined,"if t_")!=4||readableLocalRawControl(combined){t.Fatal("different actual constant structured output",combined)}
 for _,ordinary:=range programs[:3]{
  if raw:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,"choose"));!strings.Contains(raw,"match pc {"){t.Fatal("default/separate constant dispatcher changed")}
 }
 local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],"choose"))
 want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
 if combined!=want{t.Fatalf("constant branch differs outside checked body/region/declaration presentation: %s\nwant %s",combined,want)}
 original:=producer.Constant
 producer.Constant=constant.MakeBool(!constant.BoolVal(original))
 if typedIRReadableBranchSources(p,fn,q.branchOnly){t.Fatal("wrong physical boolean constant admitted")}
 producer.Constant=original
 span:=producer.Span
 producer.Span=fn.Blocks[q.branchOnly[chosen]].Term.Span
 if typedIRReadableBranchSources(p,fn,q.branchOnly){t.Fatal("wrong actual constant source span admitted")}
 producer.Span=span
 if !typedIRReadableBranchSources(p,fn,q.branchOnly){t.Fatal("restored actual constant proof rejected")}
 slots,ok:=typedIRReadableScalarBody(p,fn,owners[3],q.branchOnly)
 dom:=typedIRReadableAncestorTree(q,false)
 if !ok||dom==nil||!typedIRReadableRegionValues(p,fn,q,dom,slots,owners[3]){t.Fatal("missing actual baseline value proof")}
 defBlock:=q.branchOnly[chosen]
 for i:=range fn.Blocks[1:]{
  block:=&fn.Blocks[i+1]
  // Select an actual strictly dominated use site, so rejection is not
  // merely an unrelated non-dominating value or definition order.
  if block.ID==defBlock||dom.lca(defBlock,block.ID)!=defBlock{continue}
  for j:=range block.Instrs{
   op:=&block.Instrs[j]
   if op.Op!=IRStore||len(op.Inputs)==0{continue}
   old:=op.Inputs[0]
   op.Inputs[0]=chosen
   if typedIRReadableRegionValues(p,fn,q,dom,slots,owners[3])||typedIRReadableRegions(p,fn,owners[3])!=nil{t.Fatal("branch-only untyped constant gained a nonbranch consumer")}
   op.Inputs[0]=old
   if !typedIRReadableRegionValues(p,fn,q,dom,slots,owners[3]){t.Fatal("restored actual value proof rejected")}
   return
  }
 }
 t.Fatal("missing ordinary store mutation control")
}
