package compiler

import (
 "bytes"
 "go/types"
 "strings"
 "testing"
)

const readableOrdinaryIntPanicSource=`package main
func asserted(n int)int{
 if n<0{panic(n)}
 return n+1
}
func adjacent(n int64)int64{
 if n<0{panic(n)}
 return n+1
}
func main(){println(asserted(2),adjacent(3))}
`

// Only presentation of the already admitted ordinary Go int panic is
// enabled; the instruction emitter and panic behavior are untouched.
func TestTypedIRReadableOrdinaryIntPanicReceipt(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,readableOrdinaryIntPanicSource,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual panic profile manifest",profile)}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("panic presentation changed source manifest")}
 }
 fn:=readableStraightActualFunction(t,p,"asserted")
 sites,ok:=typedIRReadableCallSites(p,fn,owners[3])
 if !ok||len(sites)!=1{t.Fatal("different actual checked int panic source receipt")}
 var op *IRInstr
 for i:=range fn.Blocks[1:]{
  block:=&fn.Blocks[i+1]
  for j:=range block.Instrs{
   candidate:=&block.Instrs[j]
   if candidate.Op==IRCall{if op!=nil{t.Fatal("duplicate actual panic call")};op=candidate}
  }
 }
 if op==nil||op.Symbol==0||p.Symbols[op.Symbol].Object!=types.Universe.Lookup("panic")||
  !typedIRReadableCallInstruction(p,fn,owners[3],*op,sites[op.Span]){
  t.Fatal("actual checked ordinary int panic presentation receipt refused")
 }
 plan:=typedIRReadableRegions(p,fn,owners[3])
 if plan==nil{t.Fatal("actual scalar int panic branch did not structure")}
 combined:=readableStraightFunctionText(t,p,fn)
 if strings.Contains(combined,"match pc {")||readableLocalRawControl(combined){t.Fatal("different actual checked panic structured output",combined)}
 for _,ordinary:=range programs[:3]{
  if raw:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,"asserted"));!strings.Contains(raw,"match pc {"){t.Fatal("default/separate panic dispatcher changed")}
 }
 local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],"asserted"))
 want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
 if combined!=want{t.Fatalf("panic body changed beyond checked presentation: %s\nwant %s",combined,want)}
 adjacent:=readableStraightActualFunction(t,p,"adjacent")
 if typedIRReadableRegions(p,adjacent,owners[3])!=nil||!strings.Contains(readableStraightFunctionText(t,p,adjacent),"match pc {"){t.Fatal("other checked panic type gained presentation authority")}
 site:=sites[op.Span]
 if typedIRReadableCallInstruction(p,fn,owners[3],*op,typedIRReadableCallSite{call:site.call,discarded:false}){t.Fatal("forged nondiscarded panic admitted")}
 oldSymbol:=op.Symbol
 wrong:=IRSymbolID(0)
 for _,symbol:=range p.Symbols[1:]{
  if symbol.Object==types.Universe.Lookup("println"){wrong=symbol.ID;break}
 }
 if wrong==0{t.Fatal("missing actual unrelated builtin symbol")}
 op.Symbol=wrong
 if typedIRReadableCallInstruction(p,fn,owners[3],*op,site){t.Fatal("forged panic builtin identity admitted")}
 op.Symbol=oldSymbol
 original:=op.Inputs[0]
 replacement:=IRValueID(0)
 for _,value:=range fn.Values[1:]{
  if value.ID!=original&&value.Span!=fn.Values[original].Span&&types.Identical(typedIRReadableCallType(p,value.Type),types.Typ[types.Int]){replacement=value.ID;break}
 }
 if replacement==0{t.Fatal("missing actual unrelated scalar operand")}
 op.Inputs[0]=replacement
 if typedIRReadableCallInstruction(p,fn,owners[3],*op,site){t.Fatal("forged unrelated panic operand admitted")}
 op.Inputs[0]=original
 if !typedIRReadableCallInstruction(p,fn,owners[3],*op,site)||typedIRReadableRegions(p,fn,owners[3])==nil{t.Fatal("restored actual checked panic receipt rejected")}
}
