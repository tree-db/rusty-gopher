package compiler

import(
 "bytes"
 "go/ast"
 "strings"
 "testing"
)

// Actual generic original Go assignment lowering. The tuple call is
// evaluated once, then its original results are written in source order.
func TestTypedIRReadableDirectScalarVectorAssignmentsActualSource(t *testing.T){
 const source=`package main
func Pair(n int)(a,b int){return n+1,n+2}
func Three(n int)(a,b,c int){return n,n+1,n+2}
func Use(n int)int{var a,b int;a,b=Pair(n);return a*10+b}
func Same(n int)int{var a int;a,a=Pair(n);return a}
func Use3(n int)int{var a,b,c int;a,b,c=Three(n);return a*100+b*10+c}
func Short(n int)int{a,b:=Pair(n);return a+b}
func Blank(n int)int{var a int;a,_=Pair(n);return a}
func Tuple(n int)(a,b int){return Pair(n)}
func Indirect(n int)int{f:=Pair;var a,b int;a,b=f(n);return a+b}
func main(){println(Use(3),Same(4),Use3(1),Short(3),Blank(5),Indirect(6));a,b:=Tuple(7);println(a,b)}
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
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different source manifest")}
 }
 for _,row:=range []struct{name string;count int}{{"Use",2},{"Same",2},{"Use3",3},{"Short",2},{"Blank",0},{"Tuple",0},{"Indirect",0}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  region:=typedIRReadableRegions(p,fn,owner)
  body:=readableStraightFunctionText(t,p,fn)
  if (region!=nil)!=(row.count!=0)||strings.Contains(body,"match pc {")==(row.count!=0)||readableLocalRawControl(body){
   t.Fatal("different actual vector assignment presentation",row.name,body)
  }
  if row.count!=0{
   uses:=typedIRReadableVectorCallUses(p,fn)
   if uses==nil{t.Fatal("missing original actual vector-call origin",row.name)}
   actual:=0
   for _,block:=range fn.Blocks{
    for i,op:=range block.Instrs{
     if op.Op==IRCall&&len(op.Results)>1{
      if len(op.Results)!=row.count||!typedIRReadableVectorCallShape(block,i){t.Fatal("different actual sampled vector call",row.name)}
      for _,id:=range op.Results{if uses[id]!=1{t.Fatal("different source result use census",row.name)}}
      actual++
     }
    }
   }
   if actual!=1{t.Fatal("different actual tuple-call census",row.name,actual)}
  }
  for _,prior:=range programs[:3]{
   oldFn:=readableStraightActualFunction(t,prior,row.name)
   if oldFn.readableGlobalOrigin!=nil{t.Fatal("default/separate captured optional vector origin",row.name)}
   old:=readableStraightFunctionText(t,prior,oldFn)
   if !strings.Contains(old,"match pc {")||readableLocalRawControl(old){t.Fatal("different default/separate presentation",row.name,old)}
  }
 }
 fn:=readableStraightActualFunction(t,p,"Use")
 var block *IRBlock
 index:=-1
 for i:=range fn.Blocks{
  for j,op:=range fn.Blocks[i].Instrs{
   if op.Op==IRCall&&len(op.Results)==2{
    if block!=nil{t.Fatal("duplicate vector call")};block=&fn.Blocks[i];index=j
   }
  }
 }
 if block==nil||!typedIRReadableVectorCallShape(*block,index){t.Fatal("missing actual sampled call stores")}
 // The actual same typed store swap is verifier-valid but has no
 // original source/store-order authority.
 block.Instrs[index+1],block.Instrs[index+2]=block.Instrs[index+2],block.Instrs[index+1]
 verification:=verifyTypedIR(p)
 refused:=!fn.readableGlobalOrigin.valid(p,fn)&&!typedIRReadableVectorCallShape(*block,index)&&typedIRReadableRegions(p,fn,owner)==nil
 block.Instrs[index+1],block.Instrs[index+2]=block.Instrs[index+2],block.Instrs[index+1]
 if verification!=nil||!refused||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("actual swapped assignment stores retained authority",verification)}
 // Leave physical origin unchanged, but change the checked source LHS
 // occurrence order. The independent exact source/place join must fail.
 var assignment *ast.AssignStmt
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if a,ok:=node.(*ast.AssignStmt);ok&&len(a.Lhs)==2&&len(a.Rhs)==1{if assignment!=nil{t.Fatal("multiple vector source assignments")};assignment=a}
  return true
 })
 if assignment==nil{t.Fatal("missing actual checked assignment")}
 assignment.Lhs[0],assignment.Lhs[1]=assignment.Lhs[1],assignment.Lhs[0]
 physicalUnchanged:=fn.readableGlobalOrigin.valid(p,fn)
 refused=typedIRReadableRegions(p,fn,owner)==nil
 assignment.Lhs[0],assignment.Lhs[1]=assignment.Lhs[1],assignment.Lhs[0]
 if !physicalUnchanged||!refused||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("different checked destination occurrence source retained authority")}
 same:=readableStraightActualFunction(t,p,"Same")
 found:=false
 for _,body:=range same.Blocks{
  for i,op:=range body.Instrs{
   if op.Op!=IRCall||len(op.Results)!=2{continue}
   if !typedIRReadableVectorCallShape(body,i)||found{t.Fatal("different repeated destination physical call")}
   first:=same.Places[body.Instrs[i+1].Places[0]]
   second:=same.Places[body.Instrs[i+2].Places[0]]
   if first.Symbol!=second.Symbol||first.Span==second.Span{t.Fatal("different repeated source destination identity")}
   found=true
  }
 }
 if !found{t.Fatal("missing actual repeated destination case")}
}
