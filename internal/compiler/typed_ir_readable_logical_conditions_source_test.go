package compiler

import(
 "bytes"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

// Direct checked logical condition comparisons use the original
// physical split/skip/RHS/join and existing region renderer. No
// general untyped scalar or arbitrary logical expression is granted.
func TestTypedIRReadableDirectLogicalConditionsActualSource(t *testing.T){
 const source=`package main
func Or(a,b int)int{if a<0||b>1{return 1};return 2}
func And(a,b int)int{if a<0&&b>1{return 3};return 4}
func Quotient(n int)int{var d int=3;if n/d<2||n%d!=0{return 5};return 6}
func ForCond(n int)int{var d int=3;sum:=0;for i:=0;i<n&&i/d<2;i++{sum+=i};return sum}
func Folded()int{if false||false{return 7};return 8}
func Nested(a,b,c int)int{if a<0||(b>1&&c<2){return 9};return 10}
func Mark(n int)int{print(n);return n}
func Effectful(a,b int)int{if Mark(a)<0||Mark(b)>1{return 11};return 12}
func main(){println(Or(1,2),And(-1,2),Quotient(8),ForCond(7),Folded(),Nested(0,3,1),Effectful(0,2))}
`
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,source,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual source manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different actual source ownership")}
 }
 for _,row:=range []struct{name string;structured,logical bool}{
  {"Or",true,true},{"And",true,true},{"Quotient",true,true},{"ForCond",true,true},{"Folded",true,false},
  {"Nested",false,false},{"Effectful",false,false},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  graph:=typedIRReadablePhysicalGraph(p,fn)
  extra,ok:=typedIRReadableExtras(p,fn,owner)
  if !ok||graph==nil{t.Fatal("different actual ordinary source/physical graph",row.name)}
  receipt,allowed:=typedIRReadableLogicalConditions(p,fn,owner,graph,extra)
  body:=readableStraightFunctionText(t,p,fn)
  if (allowed&&receipt!=nil)!=row.logical||(typedIRReadableRegions(p,fn,owner)!=nil)!=row.structured||
   strings.Contains(body,"match pc {")==row.structured||readableLocalRawControl(body){
   t.Fatal("different actual direct logical source presentation",row.name,body)
  }
  if row.logical&&(!receipt.valid(p,fn,owner,graph,extra)||len(receipt.slots)!=1||len(receipt.places)!=2||
   len(receipt.values)!=4||len(receipt.ops)!=8||len(receipt.uses)!=5||len(receipt.branches)!=2){
   t.Fatal("different exact original condition receipt",row.name)
  }
  if row.name=="ForCond"&&!strings.Contains(body,"loop {"){t.Fatal("missing actual original logical loop")}
  if row.name=="Quotient"&&(extra==nil||extra.localDivisors==nil||!strings.Contains(body,"wrapping_div(")||!strings.Contains(body,"wrapping_rem(")){
   t.Fatal("different existing local divisor in logical condition")
  }
  for _,prior:=range programs[:3]{
   old:=readableStraightFunctionText(t,prior,readableStraightActualFunction(t,prior,row.name))
   if !strings.Contains(old,"match pc {")||readableLocalRawControl(old){t.Fatal("different original dispatcher profile",row.name)}
  }
 }
 logicalSource:=func(fn *IRFunction)*ast.BinaryExpr{
  var logic *ast.BinaryExpr
  ast.Inspect(fn.Body,func(node ast.Node)bool{
   if stmt,ok:=node.(*ast.IfStmt);ok{
    if b,ok:=ast.Unparen(stmt.Cond).(*ast.BinaryExpr);ok&&(b.Op==token.LOR||b.Op==token.LAND){
     if logic!=nil{t.Fatal("multiple actual logical source conditions")};logic=b
    }
   }
   return true
  })
  if logic==nil{t.Fatal("missing actual logical source")}
  return logic
 }
 splitFor:=func(fn *IRFunction,span IRSpan)*IRBlock{
  var split *IRBlock
  for i:=range fn.Blocks{
   if fn.Blocks[i].Term.Kind==IRBranch&&fn.Blocks[i].Term.Span==span{
    if split!=nil{t.Fatal("multiple actual logical splits")};split=&fn.Blocks[i]
   }
  }
  if split==nil||len(split.Term.Targets)!=2{t.Fatal("missing actual logical split")}
  return split
 }
 fn:=readableStraightActualFunction(t,p,"Or")
 graph:=typedIRReadablePhysicalGraph(p,fn)
 extra,ok:=typedIRReadableExtras(p,fn,owner)
 receipt,allowed:=typedIRReadableLogicalConditions(p,fn,owner,graph,extra)
 if !ok||!allowed||receipt==nil{t.Fatal("missing actual original OR receipt")}
 logic:=logicalSource(fn)
 if logic.Op!=token.LOR{t.Fatal("different actual OR source token")}
 split:=splitFor(fn,p.Span(fn.File,logic))
 // Source-only change of orientation, actual physical split unchanged.
 logic.Op=token.LAND
 verification:=verifyTypedIR(p)
 fresh,ok:=typedIRReadableLogicalConditions(p,fn,owner,graph,extra)
 refused:=!ok&&fresh==nil&&!receipt.valid(p,fn,owner,graph,extra)&&typedIRReadableRegions(p,fn,owner)==nil
 logic.Op=token.LOR
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,graph,extra){t.Fatal("different source logical orientation retained authority",verification)}
 // Same-type actual false-edge store consumes left instead of checked
 // right; the left SSA definition dominates the RHS, so IR is valid.
 rhs:=&fn.Blocks[split.Term.Targets[1]]
 if len(rhs.Instrs)<2||rhs.Instrs[len(rhs.Instrs)-1].Op!=IRStore{t.Fatal("missing exact actual RHS store")}
 store:=&rhs.Instrs[len(rhs.Instrs)-1]
 oldInput:=store.Inputs[0]
 store.Inputs[0]=split.Term.Inputs[0]
 verification=verifyTypedIR(p)
 fresh,ok=typedIRReadableLogicalConditions(p,fn,owner,graph,extra)
 refused=!ok&&fresh==nil&&!receipt.valid(p,fn,owner,graph,extra)&&typedIRReadableRegions(p,fn,owner)==nil
 store.Inputs[0]=oldInput
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,graph,extra){t.Fatal("different actual RHS store retained authority",verification)}
 // Hoist the original RHS scalar dependency corridor before the
 // logical split while keeping its comparison and store on the
 // original RHS. Move only after the original d initializer, so the
 // separately checked nonzero-local dominance remains valid.
 divided:=readableStraightActualFunction(t,p,"Quotient")
 divGraph:=typedIRReadablePhysicalGraph(p,divided)
 divExtra,ok:=typedIRReadableExtras(p,divided,owner)
 divReceipt,allowed:=typedIRReadableLogicalConditions(p,divided,owner,divGraph,divExtra)
 if !ok||!allowed||divReceipt==nil||divExtra==nil||divExtra.localDivisors==nil||!typedIRReadableTopological(divGraph,divided.Entry){
  t.Fatal("missing actual logical divisor source receipts")
 }
 divDom:=typedIRReadableAncestorTree(divGraph,false)
 divLogic:=logicalSource(divided)
 divSplit:=splitFor(divided,p.Span(divided.File,divLogic))
 divRHS:=&divided.Blocks[divSplit.Term.Targets[1]]
 if len(divRHS.Instrs)<3||divRHS.Instrs[len(divRHS.Instrs)-2].Op!=IRBinary||divRHS.Instrs[len(divRHS.Instrs)-1].Op!=IRStore{
  t.Fatal("different actual original RHS dependency corridor")
 }
 insert:=-1
 for _,init:=range divExtra.localDivisors.inits{
  if insert>=0||init.storeBlock!=divSplit.ID{t.Fatal("different actual source d store")}
  insert=init.storeIndex+1
 }
 if insert<=0||insert>=len(divSplit.Instrs)-4{t.Fatal("different actual after-initializer insertion")}
 originalSplit,originalRHS:=divSplit.Instrs,divRHS.Instrs
 hoisted:=append([]IRInstr(nil),originalRHS[:len(originalRHS)-2]...)
 divSplit.Instrs=append(append(append([]IRInstr(nil),originalSplit[:insert]...),hoisted...),originalSplit[insert:]...)
 divRHS.Instrs=append([]IRInstr(nil),originalRHS[len(originalRHS)-2:]...)
 verification=verifyTypedIR(p)
 freshExtra,otherOK:=typedIRReadableExtras(p,divided,owner)
 fresh,ok=typedIRReadableLogicalConditions(p,divided,owner,divGraph,freshExtra)
 refused=otherOK&&freshExtra!=nil&&freshExtra.localDivisors!=nil&&freshExtra.localDivisors.valid(p,divided,owner,divDom)&&
  !ok&&fresh==nil&&!divReceipt.valid(p,divided,owner,divGraph,freshExtra)&&typedIRReadableRegions(p,divided,owner)==nil
 divSplit.Instrs,divRHS.Instrs=originalSplit,originalRHS
 if verification!=nil||!refused||!divReceipt.valid(p,divided,owner,divGraph,divExtra)||typedIRReadableRegions(p,divided,owner)==nil{
  t.Fatal("hoisted actual RHS retained logical authority",verification)
 }
}
