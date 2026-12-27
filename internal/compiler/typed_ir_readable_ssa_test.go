package compiler

import (
 "bytes"
 "fmt"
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
