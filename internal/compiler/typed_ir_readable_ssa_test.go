package compiler

import (
 "bytes"
 "fmt"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

// Test oracle: the old verified body oracle remains authoritative.
// Permit only the exact corresponding dummy row removal and typed
// declaration at the actual single assignment for an admitted value.
// No other byte change is hidden by this comparison.
func readableSSAExpected(t *testing.T,p *IRProgram,fn *IRFunction,region *typedIRReadableRegionPlan,old,actual string)string{
 t.Helper()
 plan:=planTypedIRReadableSSA(p,fn,region)
 want:=old
 for _,v:=range fn.Values[1:]{
  name:=fmt.Sprintf("t_%d",v.ID)
  marker:="\nlet mut "+name+": "
  start:=strings.Index(old,marker)
  if start<0||strings.Count(old,marker)!=1{t.Fatal("different actual old SSA prelude",name)}
  start++ // preserve the preceding newline when omitting the row
  end:=strings.IndexByte(old[start:],'\n')
  if end<0{t.Fatal("missing actual old SSA row end",name)}
  line:=old[start:start+end+1]
  split:=strings.Index(line," = ")
  if split<0{t.Fatal("different actual old typed SSA row",name)}
  typ:=line[len("let mut "+name+": "):split]
  declaration:="\nlet "+name+": "+typ+" = "
  count:=strings.Count(actual,declaration)
  if count==0{continue}
  if count!=1||plan==nil||!plan.bindings[v.ID].eligible{
   t.Fatal("unexpected actual immutable SSA declaration",name)
  }
  assignment:="\n"+name+" = "
  if strings.Count(want,line)!=1||strings.Count(want,assignment)!=1{
   t.Fatal("different actual one-definition SSA oracle",name)
  }
  want=strings.Replace(want,line,"",1)
  want=strings.Replace(want,assignment,declaration,1)
 }
 return want
}

const readableSSASource=`package main
func affine(a,b int64)int64{sum:=a+b;return sum*b}
func branch(a,b int64)int64{if a>b{a-=b};return a+b}
func loop(n int64)int64{sum:=n;for n>0{sum+=n;n--};return sum}
func call(n int64)int64{return affine(n,2)}
func main(){println(affine(3,4),branch(5,2),loop(3),call(2))}
`

func TestTypedIRReadableSSAActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableSSASource,profile.locals,profile.modules)
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){
   t.Fatal("SSA presentation changed checked source manifest")
  }
 }
 for _,name:=range []string{"affine","branch","loop"}{
  fn:=readableStraightActualFunction(t,p,name)
  region:=typedIRReadableRegions(p,fn,owners[3])
  plan:=planTypedIRReadableSSA(p,fn,region)
  if plan==nil{t.Fatal("missing actual lexical SSA plan",name)}
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||!strings.Contains(combined,"let t_")||readableLocalRawControl(combined){
   t.Fatal("actual structured SSA did not use immutable declaration",name,combined)
  }
  if name=="affine"&&(strings.Contains(combined,"let mut t_")||!strings.Contains(combined,"wrapping_add(")||!strings.Contains(combined,"wrapping_mul(")){
   t.Fatal("actual straight SSA retained dummy or changed arithmetic",combined)
  }
  for _,ordinary:=range programs[:3]{
   body:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,name))
   if !strings.Contains(body,"match pc {")||!strings.Contains(body,"let mut t_")||strings.Contains(body,"let t_"){
    t.Fatal("default/separate changed actual SSA presentation",name)
   }
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],name))
  want:=readableSSAExpected(t,p,fn,region,readableRegionsExpected(t,local,fn,region),combined)
  if combined!=want{t.Fatalf("actual SSA changed bytes beyond typed single declarations: %s\nwant: %s",combined,want)}
 }
 fallback:=readableStraightActualFunction(t,p,"call")
 if typedIRReadableRegions(p,fallback,owners[3])!=nil{t.Fatal("effectful fallback unexpectedly admitted")}
 if body:=readableStraightFunctionText(t,p,fallback);!strings.Contains(body,"match pc {")||!strings.Contains(body,"let mut t_")||strings.Contains(body,"let t_"){
  t.Fatal("effectful fallback changed SSA declaration presentation")
 }
}

func TestTypedIRReadableSSAActualSingleCapture(t *testing.T){
 p,owner:=readableStraightActualOutput(t,readableSSASource,true,true)
 fn:=readableStraightActualFunction(t,p,"affine")
 region:=typedIRReadableRegions(p,fn,owner)
 plan:=planTypedIRReadableSSA(p,fn,region)
 if plan==nil{t.Fatal("missing actual checked SSA plan")}
 var id IRValueID
 for i,row:=range plan.bindings{if row.eligible{id=IRValueID(i);break}}
 if id==0{t.Fatal("missing actual eligible result")}
 row:=plan.bindings[id]
 op:=fn.Blocks[row.block].Instrs[row.instruction]
 emitter:=irRustEmitter{p:p,fn:fn}
 typ,err:=emitter.rustType(row.typ)
 if err!=nil{t.Fatal(err)}
 plan.prepare(id,typ)
 name:=fmt.Sprintf("t_%d",id)
 expr:="actual_checked_expression"
 baseline:=name+" = "+expr+";\n"
 begin:=func(){plan.begin(fn,row.block,row.instruction,op)}
 finish:=func(code string)string{return plan.finish(fn,row.block,row.instruction,op,code)}
 observe:=func(){plan.observeSingle(fn,row.block,row.instruction,op,name,expr,baseline)}
 begin()
 if finish(baseline)!=baseline||plan.bindings[id].declared{t.Fatal("provider-handled or unobserved result lost predecl")}
 begin()
 plan.observeSingle(fn,row.block,row.instruction+1,op,name,expr,baseline)
 if finish(baseline)!=baseline||plan.bindings[id].declared{t.Fatal("wrong physical invocation marked declaration")}
 begin();observe();observe()
 if finish(baseline)!=baseline||plan.bindings[id].declared{t.Fatal("duplicate invocation marked declaration")}
 begin();observe()
 mismatch:=baseline+"different actual output"
 if finish(mismatch)!=mismatch||plan.bindings[id].declared{t.Fatal("different actual full instruction output marked declaration")}
 begin();observe()
 if got:=finish(baseline);got!="let "+name+": "+typ+" = "+expr+";\n"||!plan.bindings[id].declared{
  t.Fatal("exact one actual typed definition did not mark declaration",got)
 }
 prelude:=make([]string,len(fn.Values))
 var expected strings.Builder
 expected.WriteString("prefix\n")
 for i:=1;i<len(prelude);i++{
  prelude[i]=fmt.Sprintf("original typed row %d\n",i)
  if IRValueID(i)!=id{expected.WriteString(prelude[i])}
 }
 expected.WriteString("body\n")
 actual,err:=plan.assemble("prefix\nbody\n",len("prefix\n"),prelude)
 if err!=nil||actual!=expected.String(){t.Fatal("typed prefix/body assembly omitted wrong row",err)}
}

func TestTypedIRReadableSSALatchLexicalBoundary(t *testing.T){
 p:=readableStraightActualSource(t,readableLatchSource)
 bindings,interfaces:=typedIRLocalReusablePrepare(t,p)
 owner,err:=planTypedIRReadableModules(p,bindings,nil,nil)
 if err!=nil||owner==nil{t.Fatal("missing actual declaration owner",err)}
 p.Compiler.typedIRReadableLocals=true
 fn:=readableStraightActualFunction(t,p,"early")
 region:=typedIRReadableRegions(p,fn,owner)
 if region==nil{t.Fatal("missing actual unique-latch proof")}
 var header,latch IRBlockID
 for _,event:=range region.events{
  if event.kind==typedIRReadableRegionBody{header=event.block}
  if event.kind==typedIRReadableRegionContinue{latch=event.block}
 }
 if header==0||latch==0{t.Fatal("missing actual body/latch scope")}
 // The header dominates every path to the real latch. A use of an
 // already evaluated header value in the latch remains valid original
 // CFG SSA, but cannot be an immutable Rust let inside the body label.
 var value IRValueID
 var postIndex int
 found:=false
 for index,op:=range fn.Blocks[latch].Instrs{
  if op.Op!=IRBinary||len(op.Inputs)!=2{continue}
  typ:=fn.Values[op.Inputs[0]].Type
  for _,headerOp:=range fn.Blocks[header].Instrs{
   if len(headerOp.Results)==1&&fn.Values[headerOp.Results[0]].Type==typ{
    value=headerOp.Results[0];postIndex=index;found=true;break
   }
  }
  if found{break}
 }
 if !found{t.Fatal("missing actual scalar header and latch witness")}
 original:=planTypedIRReadableSSA(p,fn,region)
 if original==nil||!original.bindings[value].eligible{t.Fatal("original actual header definition should be lexical")}
 before:=fn.Blocks[latch].Instrs[postIndex].Inputs
 next:=append([]IRValueID(nil),before...)
 next[0]=value
 fn.Blocks[latch].Instrs[postIndex].Inputs=next
 modifiedRegion:=typedIRReadableRegions(p,fn,owner)
 if modifiedRegion==nil{t.Fatal("actual dominating CFG use unexpectedly refused")}
 modified:=planTypedIRReadableSSA(p,fn,modifiedRegion)
 if modified==nil||modified.bindings[value].eligible{t.Fatal("body-local definition incorrectly declared before out-of-scope latch use")}
 // Exercise the actual function renderer before restoring the changed
 // input. The only altered checked operand is the real latch use above.
 // The old local-readable dispatcher provides the independent byte
 // oracle for each original instruction, including that latch use.
 statics,err:=prepareTypedIRReadableStaticNames(p)
 if err!=nil{t.Fatal("actual readable static reservation",err)}
 emitter:=irRustEmitter{p:p,interfaces:interfaces,readableLocals:true,readableStatics:statics}
 baseline,err:=emitter.function(fn)
 if err!=nil{t.Fatal("actual mutated dispatcher emission",err)}
 p.Compiler.typedIRReadableModules=true
 p.readableModulePlan=owner
 actual,err:=emitter.function(fn)
 p.readableModulePlan=nil
 if err!=nil{t.Fatal("actual mutated structured emission",err)}
 name:=fmt.Sprintf("t_%d",value)
 if strings.Contains(actual,"match pc {")||
  strings.Count(actual,"\nlet mut "+name+": ")!=1||
  strings.Count(actual,"\n"+name+" = ")!=1||
  strings.Contains(actual,"\nlet "+name+": "){
  t.Fatal("actual cross-latch use lost its original mutable declaration/assignment",actual)
 }
 // The same emitted function must still promote another eligible
 // definition; blanket disabling of SSA is not an acceptable fallback.
 other:=false
 for id,row:=range modified.bindings{
  if IRValueID(id)!=value&&row.eligible&&strings.Count(actual,fmt.Sprintf("\nlet t_%d: ",id))==1{other=true;break}
 }
 if !other{t.Fatal("actual cross-latch fallback disabled unrelated immutable definitions",actual)}
 // The independent region reconstruction places the complete real
 // latch block immediately after closing the labeled body. Its actual
 // mutated operand appears in the unchanged expression from baseline.
 end,latchEvent:=-1,-1
 for index,event:=range modifiedRegion.events{
  if event.kind==typedIRReadableRegionBodyEnd{end=index}
  if event.kind==typedIRReadableRegionBlock&&event.block==latch{latchEvent=index}
 }
 if end<0||latchEvent!=end+1{t.Fatal("actual mutated latch lost its lexical body boundary")}
 want:=readableSSAExpected(t,p,fn,modifiedRegion,readableRegionsExpected(t,baseline,fn,modifiedRegion),actual)
 if actual!=want{t.Fatalf("actual cross-latch body/assignment order changed: %s\nwant: %s",actual,want)}
 fn.Blocks[latch].Instrs[postIndex].Inputs=before
 restoredRegion:=typedIRReadableRegions(p,fn,owner)
 restored:=planTypedIRReadableSSA(p,fn,restoredRegion)
 if restored==nil||!restored.bindings[value].eligible{t.Fatal("restored actual lexical definition refused")}
 foreign:=*restoredRegion
 foreign.owner=readableStraightActualFunction(t,p,"noPost")
 if planTypedIRReadableSSA(p,fn,&foreign)!=nil{t.Fatal("foreign actual region owner granted SSA declaration")}
}

const readableSSASameDestinationSource=`package main
func same(a,b int64)int64{a,a=b+1,a-1;return a}
func main(){println(same(5,9))}
`

func TestTypedIRReadableSSASameDestinationOrder(t *testing.T){
 local,_:=readableStraightActualOutput(t,readableSSASameDestinationSource,true,false)
 p,owner:=readableStraightActualOutput(t,readableSSASameDestinationSource,true,true)
 fn:=readableStraightActualFunction(t,p,"same")
 region:=typedIRReadableRegions(p,fn,owner)
 if region==nil||len(fn.Blocks)!=2||len(fn.Params)!=2{t.Fatal("missing actual straight same-destination function")}
 pkg:=p.SourcePackage(fn.Package)
 stmt,ok:=fn.Body.List[0].(*ast.AssignStmt)
 if !ok||stmt.Tok!=token.ASSIGN||len(stmt.Lhs)!=2||len(stmt.Rhs)!=2{t.Fatal("different actual same-destination source")}
 a,b:=fn.Params[0],fn.Params[1]
 for _,left:=range stmt.Lhs{
  id,ok:=left.(*ast.Ident)
  if !ok||pkg.Info.Uses[id]!=p.Symbols[a].Object{t.Fatal("actual destination is not the same checked parameter")}
 }
 block:=fn.Blocks[fn.Entry]
 var results [2]IRValueID
 rhsAt:=[2]int{-1,-1}
 operandAt:=[2]int{-1,-1}
 constantAt:=[2]int{-1,-1}
 var stores []int
 isSlot:=func(place IRPlaceID,symbol IRSymbolID)bool{
  return place!=0&&int(place)<len(fn.Places)&&fn.Places[place].Kind==IRPlaceSymbol&&fn.Places[place].Symbol==symbol
 }
 for index,op:=range block.Instrs{
  for i,raw:=range stmt.Rhs{
   expr,ok:=raw.(*ast.BinaryExpr)
   if !ok{t.Fatal("different actual assignment operand")}
   wantSlot,wantToken:=b,token.ADD
   if i==1{wantSlot,wantToken=a,token.SUB}
   ident,ok:=expr.X.(*ast.Ident)
   if !ok||pkg.Info.Uses[ident]!=p.Symbols[wantSlot].Object||expr.Op!=wantToken{t.Fatal("different checked sampled RHS")}
   if op.Op==IRBinary&&op.Span==p.Span(fn.File,expr){
    if rhsAt[i]>=0||op.Token!=wantToken||len(op.Inputs)!=2||len(op.Results)!=1{t.Fatal("different actual sampled arithmetic")}
    rhsAt[i],results[i]=index,op.Results[0]
    for sourceIndex,source:=range block.Instrs[:index]{
     if len(source.Results)!=1{continue}
     if source.Results[0]==op.Inputs[0]{
      if source.Op!=IRLoad||len(source.Places)!=1||!isSlot(source.Places[0],wantSlot){t.Fatal("different original slot load")}
      operandAt[i]=sourceIndex
     }
     if source.Results[0]==op.Inputs[1]{
      if source.Op!=IRConst||source.Constant==nil||source.Constant.ExactString()!="1"{t.Fatal("different original scalar RHS constant")}
      constantAt[i]=sourceIndex
     }
    }
   }
  }
  if op.Op==IRStore&&op.Span==p.Span(fn.File,stmt){
   if len(op.Places)!=1||len(op.Inputs)!=1||!isSlot(op.Places[0],a){t.Fatal("different actual repeated destination store")}
   stores=append(stores,index)
  }
 }
 if len(stores)!=2||operandAt[0]<0||operandAt[1]<0||constantAt[0]<0||constantAt[1]<0||
  rhsAt[0]<=operandAt[0]||rhsAt[1]<=operandAt[1]||rhsAt[0]<=constantAt[0]||rhsAt[1]<=constantAt[1]||
  rhsAt[0]>=operandAt[1]||rhsAt[1]>=stores[0]||block.Instrs[stores[0]].Inputs[0]!=results[0]||
  block.Instrs[stores[1]].Inputs[0]!=results[1]{t.Fatal("actual same-destination operands/stores lost Go order")}
 if block.Term.Kind!=IRReturn||len(block.Term.Inputs)!=1{t.Fatal("different actual return")}
 var resultLoad IRValueID
 for _,op:=range block.Instrs[stores[1]+1:]{
  if op.Op==IRLoad&&len(op.Places)==1&&isSlot(op.Places[0],a)&&len(op.Results)==1{resultLoad=op.Results[0]}
 }
 if resultLoad==0||resultLoad!=block.Term.Inputs[0]{t.Fatal("actual return did not read final repeated destination")}
 actual:=readableStraightFunctionText(t,p,fn)
 baseline:=readableStraightFunctionText(t,local,readableStraightActualFunction(t,local,"same"))
 want:=readableSSAExpected(t,p,fn,region,readableRegionsExpected(t,baseline,fn,region),actual)
 if actual!=want||strings.Contains(actual,"match pc {"){t.Fatal("actual same-destination body changed or retained dispatcher",actual)}
 first:=fmt.Sprintf("\na = t_%d.clone();\n",results[0])
 second:=fmt.Sprintf("\na = t_%d.clone();\n",results[1])
 final:=fmt.Sprintf("\nlet t_%d: i64 = a.clone();\n",resultLoad)
 if strings.Count(actual,first)!=1||strings.Count(actual,second)!=1||strings.Count(actual,final)!=1||
  strings.Index(actual,first)>=strings.Index(actual,second)||strings.Index(actual,second)>=strings.Index(actual,final){
  t.Fatal("actual repeated destination Rust store/return order changed",actual)
 }
 for _,id:=range results{
  marker:=fmt.Sprintf("\nlet t_%d: i64 = ",id)
  if strings.Count(actual,marker)!=1||strings.Index(actual,marker)>=strings.Index(actual,first){t.Fatal("actual RHS was not immutable and sampled before both stores",actual)}
 }
}
