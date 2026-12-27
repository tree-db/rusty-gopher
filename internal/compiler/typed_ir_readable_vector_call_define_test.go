package compiler

import(
 "bytes"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

// Checked short-declaration subset after the original sampled call,
// with exact local identity for all-new, mixed and shadowed names.
func TestTypedIRReadableDirectScalarVectorShortDeclarationsActualSource(t *testing.T){
 const source=`package main
func Pair(n int)(a,b int){return n+1,n+2}
func All(n int)int{a,b:=Pair(n);return a*10+b}
func Mixed(n int)int{var a int;a,b:=Pair(n);return a*10+b}
func Shadow(flag bool,n int)int{a:=99;if flag{a,b:=Pair(n);println(a,b)};return a}
func Blank(n int)int{_,b:=Pair(n);return b}
func main(){println(All(3),Mixed(4),Shadow(true,5),Shadow(false,6),Blank(7))}
`
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,source,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual original manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different source manifest")}
 }
 for _,row:=range []struct{name string;decls int}{{"All",2},{"Mixed",1},{"Shadow",2},{"Blank",0}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  body:=readableStraightFunctionText(t,p,fn)
  if (typedIRReadableRegions(p,fn,owner)!=nil)!=(row.decls!=0)||strings.Contains(body,"match pc {")==(row.decls!=0)||readableLocalRawControl(body){
   t.Fatal("different actual short declaration presentation",row.name,body)
  }
  if row.decls!=0{
   if typedIRReadableVectorCallUses(p,fn)==nil{t.Fatal("missing actual original physical receipt",row.name)}
   found:=false
   for _,block:=range fn.Blocks{
    for index,op:=range block.Instrs{
     if op.Op!=IRCall||len(op.Results)!=2{continue}
     start,ok:=typedIRReadableVectorCallLayout(block,index)
     if found||!ok||start-index-1!=row.decls{t.Fatal("different actual source declaration suffix",row.name)}
     found=true
    }
   }
   if !found{t.Fatal("missing actual short tuple call",row.name)}
  }
  for _,prior:=range programs[:3]{
   old:=readableStraightActualFunction(t,prior,row.name)
   if old.readableGlobalOrigin!=nil||!strings.Contains(readableStraightFunctionText(t,prior,old),"match pc {"){t.Fatal("default/separate short declaration changed",row.name)}
  }
 }
 fn:=readableStraightActualFunction(t,p,"All")
 var body *IRBlock
 at:=-1
 for b:=range fn.Blocks{
  for index,op:=range fn.Blocks[b].Instrs{
   if op.Op==IRCall&&len(op.Results)==2{
    if body!=nil{t.Fatal("multiple actual all-new calls")}
    body=&fn.Blocks[b];at=index
   }
  }
 }
 if body==nil{t.Fatal("missing actual all-new call")}
 start,ok:=typedIRReadableVectorCallLayout(*body,at)
 if !ok||start!=at+3{t.Fatal("missing two actual new declarations")}
 // Swap two same-typed new declarations after the actual call and
 // before both original stores. Their source order is no longer valid.
 body.Instrs[at+1],body.Instrs[at+2]=body.Instrs[at+2],body.Instrs[at+1]
 verification:=verifyTypedIR(p)
 refused:=!fn.readableGlobalOrigin.valid(p,fn)&&typedIRReadableRegions(p,fn,owner)==nil
 body.Instrs[at+1],body.Instrs[at+2]=body.Instrs[at+2],body.Instrs[at+1]
 if verification!=nil||!refused||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("swapped actual declarations retained authority",verification)}
 // Independent source-only wrong Defs identity with all physical
 // positions and source spans unchanged.
 var assignment *ast.AssignStmt
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if a,ok:=node.(*ast.AssignStmt);ok&&a.Tok==token.DEFINE&&len(a.Lhs)==2{
   if assignment!=nil{t.Fatal("multiple actual checked short assignments")};assignment=a
  }
  return true
 })
 if assignment==nil{t.Fatal("missing checked short assignment")}
 first,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.Ident)
 second,ok2:=ast.Unparen(assignment.Lhs[1]).(*ast.Ident)
 pkg:=p.SourcePackage(fn.Package)
 if !ok||!ok2||pkg==nil||pkg.Info==nil{t.Fatal("missing checked source definitions")}
 original:=pkg.Info.Defs[first]
 other:=pkg.Info.Defs[second]
 if original==nil||other==nil||original==other{t.Fatal("missing distinct checked local objects")}
 pkg.Info.Defs[first]=other
 physicalUnchanged:=fn.readableGlobalOrigin.valid(p,fn)
 refused=typedIRReadableRegions(p,fn,owner)==nil
 pkg.Info.Defs[first]=original
 if !physicalUnchanged||!refused||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("different checked source definition identity retained authority")}
}
