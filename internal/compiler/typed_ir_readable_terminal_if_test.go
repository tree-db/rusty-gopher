package compiler

import (
 "bytes"
 "fmt"
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

const readableTerminalIfSource=`package main
func early(n int64)int64{if n>0{return n};return -n}
func alternate(a,b int64)int64{if a>b{a-=b}else{return b+a};return a*b}
func typed(flag bool,n int64)int64{if flag{return n};return -n}
func join(n int64)int64{value:=n;if n>0{value+=2};return value}
func both(a,b int64)int64{if a>b{return a}else{return b}}
func nested(n int64)int64{if n>0{if n>2{return n};return 2};return -n}
func divideArm(a,b int64)int64{if a>0{return a/b};return b}
func callArm(a,b int64)int64{if a>0{return early(b)};return b}
func main(){println(early(3),alternate(4,1),typed(true,5),join(2),both(3,2),nested(4),divideArm(4,2),callArm(2,3))}
`

// Compatibility view for the historical terminal-shape byte oracle.
// Product admission is solely the generalized checked region proof.
type typedIRReadableTerminalIfPlan struct{
 condition IRValueID
 yes,no []IRBlockID
 jump IRBlockID
}
func typedIRReadableTerminalIf(p *IRProgram,fn *IRFunction,ownership *typedIRReadableModulePlan)*typedIRReadableTerminalIfPlan{
 if fn==nil||len(fn.Blocks)!=5||typedIRReadableRegions(p,fn,ownership)==nil{return nil}
 t:=fn.Blocks[fn.Entry].Term
 if t.Kind!=IRBranch{return nil}
 yes,no:=t.Targets[0],t.Targets[1]
 q:=&typedIRReadableTerminalIfPlan{condition:t.Inputs[0],yes:[]IRBlockID{yes},no:[]IRBlockID{no}}
 switch{
 case fn.Blocks[yes].Term.Kind==IRReturn&&fn.Blocks[no].Term.Kind==IRJump:
  q.jump=no;q.no=append(q.no,fn.Blocks[no].Term.Targets[0])
 case fn.Blocks[no].Term.Kind==IRReturn&&fn.Blocks[yes].Term.Kind==IRJump:
  q.jump=yes;q.yes=append(q.yes,fn.Blocks[yes].Term.Targets[0])
 default:return nil
 }
 return q
}

// Test oracle only: retrieve the exact existing dispatcher body for each
// actual physical block. Recompose it in the admitted edge order without
// its two proven branch/jump terminals; no product source rewriting.
func readableTerminalIfExpected(t *testing.T,local string,fn *IRFunction,p *typedIRReadableTerminalIfPlan)string{
 t.Helper()
 const header="let mut pc: u32 = 1;\nloop {\nmatch pc {\n"
 const footer="_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n"
 prefix,rest,ok:=strings.Cut(local,header)
 if !ok{t.Fatal("missing actual baseline dispatch header")}
 middle,suffix,ok:=strings.Cut(rest,footer)
 if !ok{t.Fatal("missing actual baseline dispatch footer")}
 body:=make(map[IRBlockID]string)
 for index:=1;index<len(fn.Blocks);index++{
  id:=IRBlockID(index)
  marker:=fmt.Sprintf("%d => {\n",id)
  if !strings.HasPrefix(middle,marker){t.Fatal("different actual baseline physical block",id)}
  middle=strings.TrimPrefix(middle,marker)
  segment:=middle
  if index+1<len(fn.Blocks){
   next:=fmt.Sprintf("%d => {\n",id+1)
   var found bool
   segment,middle,found=strings.Cut(middle,next)
   if !found{t.Fatal("missing actual next block",id+1)}
   middle=next+middle
  }else{middle=""}
  if !strings.HasSuffix(segment,"}\n"){t.Fatal("missing actual dispatch arm close",id)}
  body[id]=strings.TrimSuffix(segment,"}\n")
 }
 if middle!=""{t.Fatal("unconsumed dispatcher arm")}
 cond:=fmt.Sprintf("t_%d",p.condition)
 branch:=fmt.Sprintf("pc = if %s { %d } else { %d };\n",cond,p.yes[0],p.no[0])
 jump:=fmt.Sprintf("pc = %d;\n",fn.Blocks[p.jump].Term.Targets[0])
 if !strings.HasSuffix(body[fn.Entry],branch)||!strings.HasSuffix(body[p.jump],jump){
  t.Fatal("different actual checked branch/jump terminator")
 }
 body[fn.Entry]=strings.TrimSuffix(body[fn.Entry],branch)
 body[p.jump]=strings.TrimSuffix(body[p.jump],jump)
 var out strings.Builder
 out.WriteString(prefix)
 out.WriteString(body[fn.Entry])
 fmt.Fprintf(&out,"if %s {\n",cond)
 for _,id:=range p.yes{out.WriteString(body[id])}
 out.WriteString("} else {\n")
 for _,id:=range p.no{out.WriteString(body[id])}
 out.WriteString("}\n")
 out.WriteString(suffix)
 return out.String()
}

func TestTypedIRReadableTerminalIfActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var plans []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,plan:=readableStraightActualOutput(t,readableTerminalIfSource,profile.locals,profile.modules)
  programs=append(programs,p);plans=append(plans,plan)
 }
 for _,p:=range programs[1:]{
  if !bytes.Equal(programs[0].Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){
   t.Fatal("terminal conditional changed checked source manifest")
  }
 }
 p:=programs[3]
 for _,name:=range []string{"early","alternate","typed"}{
  fn:=readableStraightActualFunction(t,p,name)
  q:=typedIRReadableTerminalIf(p,fn,plans[3])
  if q==nil||typedIRReadableStraightBlock(p,fn,plans[3]){t.Fatalf("actual terminal conditional not admitted: %s blocks=%+v",name,fn.Blocks)}
  if ((name=="early"||name=="typed")&&(len(q.yes)!=1||len(q.no)!=2))||(name=="alternate"&&(len(q.yes)!=2||len(q.no)!=1)){
   t.Fatal("different actual checked terminal arm order",name)
  }
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||strings.Contains(combined,"invalid Go IR program counter")||
   !strings.Contains(combined,"if t_")||!strings.Contains(combined,"} else {")||readableLocalRawControl(combined){
   t.Fatalf("eligible combined conditional retained dispatcher: %s",combined)
  }
  for _,ordinary:=range programs[:3]{
   if body:=readableStraightFunctionText(t,ordinary,readableStraightActualFunction(t,ordinary,name));!strings.Contains(body,"match pc {"){
    t.Fatal("default or separate layout unexpectedly changed conditional",name)
   }
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],name))
  want:=readableTerminalIfExpected(t,local,fn,q)
  want=readableSSAExpected(t,p,fn,typedIRReadableRegions(p,fn,plans[3]),want,combined)
  if combined!=want{t.Fatalf("actual structured body differs beyond branch/jump dispatcher: %s\nwant: %s",combined,want)}
 }
 // These shared/nested forms are deliberately handled by the generic
 // region proof rather than by the historical terminal-only view.
 for _,name:=range []string{"join","nested"}{
  fn:=readableStraightActualFunction(t,p,name)
  if typedIRReadableRegions(p,fn,plans[3])==nil||typedIRReadableTerminalIf(p,fn,plans[3])!=nil{
   t.Fatal("general structured conditional did not extend past terminal-only shape",name)
  }
  if body:=readableStraightFunctionText(t,p,fn);strings.Contains(body,"match pc {"){
   t.Fatal("general structured conditional retained dispatch",name)
  }
 }
 for _,name:=range []string{"callArm","main"}{assertReadableDirectStructured(t,p,plans[3],name)}
 for _,name:=range []string{"both","divideArm"}{
  fn:=readableStraightActualFunction(t,p,name)
  if typedIRReadableRegions(p,fn,plans[3])!=nil{t.Fatal("unsupported conditional admitted",name)}
  if body:=readableStraightFunctionText(t,p,fn);!strings.Contains(body,"match pc {"){t.Fatal("unsupported conditional lost ordinary dispatch",name)}
 }
 // Use actual checked IR, with one isolated adversarial mutation at a
 // time. A sibling path's value is not a definition on this return path.
 fn:=readableStraightActualFunction(t,p,"early")
 q:=typedIRReadableTerminalIf(p,fn,plans[3])
 if q==nil{t.Fatal("missing actual source conditional")}
 branchType:=fn.Values[q.condition].Type
 sourceIf,ok:=fn.Body.List[0].(*ast.IfStmt)
 if !ok||!typedIRReadableUntypedBool(p,branchType)||
  !types.Identical(p.SourcePackage(fn.Package).Info.TypeOf(sourceIf.Cond),types.Typ[types.UntypedBool]){
  t.Fatalf("different actual checked branch-only Go comparison type %v",p.Types[branchType].Go)
 }
 typedFn:=readableStraightActualFunction(t,p,"typed")
 typedPlan:=typedIRReadableTerminalIf(p,typedFn,plans[3])
 if typedPlan==nil||typedIRReadableUntypedBool(p,typedFn.Values[typedPlan.condition].Type){
  t.Fatal("typed boolean control did not keep its ordinary scalar type")
 }
 if typedIRReadableTerminalIf(p,fn,nil)!=nil||typedIRReadableTerminalIf(p,fn,plans[0])!=nil{
  t.Fatal("missing or foreign actual source ownership admitted")
 }
 terminal:=q.yes[0]
 done:=q.no[len(q.no)-1]
 before:=fn.Blocks[terminal].Term.Inputs
 sibling:=fn.Blocks[done].Term.Inputs[0]
 fn.Blocks[terminal].Term.Inputs=[]IRValueID{sibling}
 if typedIRReadableTerminalIf(p,fn,plans[3])!=nil{t.Fatal("sibling-only value admitted in terminal return")}
 fn.Blocks[terminal].Term.Inputs=[]IRValueID{q.condition}
 if typedIRReadableTerminalIf(p,fn,plans[3])!=nil{t.Fatal("branch-only untyped result admitted at return")}
 fn.Blocks[terminal].Term.Inputs=before
 siblingType:=fn.Values[sibling].Type
 fn.Values[sibling].Type=branchType
 if typedIRReadableTerminalIf(p,fn,plans[3])!=nil{t.Fatal("unrelated untyped bool result admitted")}
 fn.Values[sibling].Type=siblingType
 span:=fn.Values[q.condition].Span
 fn.Values[q.condition].Span.Start++
 if typedIRReadableTerminalIf(p,fn,plans[3])!=nil{t.Fatal("different branch-only actual source span admitted")}
 fn.Values[q.condition].Span=span
 original:=fn.Blocks[q.jump].Term.Targets
 fn.Blocks[q.jump].Term.Targets=[]IRBlockID{terminal}
 if typedIRReadableTerminalIf(p,fn,plans[3])!=nil{t.Fatal("shared reachable terminal admitted")}
 fn.Blocks[q.jump].Term.Targets=original
 blocks:=fn.Blocks
 fn.Blocks=append(append([]IRBlock(nil),blocks...),IRBlock{ID:5,Term:IRTerminator{Kind:IRUnreachable}})
 if typedIRReadableTerminalIf(p,fn,plans[3])!=nil{t.Fatal("unreachable physical tail admitted")}
 fn.Blocks=blocks
 if typedIRReadableTerminalIf(p,fn,plans[3])==nil{t.Fatal("restored actual conditional refused")}
}
