package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
 "testing"
)

func TestTypedIRPrivateBroadErrorGuardActualSuccessors(t *testing.T){
 const src=`package main
func direct(err error,dst []byte)([]byte,bool){
 if err!=nil{return dst,false}
 if len(dst)==0{return nil,true}
 return dst,true
}
func grouped(err error,decoded bool,view []byte)([]byte,bool){
 if err!=nil||!decoded||len(view)!=2{return nil,false}
 return view,true
}
func conjunct(err error,ok bool,view []byte)([]byte,bool){
 if err!=nil&&ok{return nil,false}
 return view,true
}
func main(){_,_=direct(nil,nil);_,_=grouped(nil,false,nil);_,_=conjunct(nil,true,nil)}
`
 p,_,_:=typedIRCheckedParentDynamicRegionCommand(t,src)
 if p==nil||verifyTypedIR(p)!=nil{t.Fatal("missing actual ordinary checked error guard frames")}
 for _,name:=range []string{"direct","grouped","conjunct"}{t.Run(name,func(t *testing.T){
  var f *IRFunction
  for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name==name{f=fn}}
  if f==nil{t.Fatal("missing actual checked source guard root")}
  info:=p.SourcePackage(f.Package).Info;parents:=parentNodes(f.Body)
  var guard *ast.BinaryExpr
  branches:=map[IRSpan]bool{}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   switch x:=n.(type){
   case *ast.BinaryExpr:
    if x.Op==token.NEQ{
     id,ok:=ast.Unparen(x.Y).(*ast.Ident)
     if ok&&info.Uses[id]==types.Universe.Lookup("nil")&&types.Identical(info.TypeOf(x.X),types.Universe.Lookup("error").Type()){
      if guard!=nil{t.Fatal("duplicate actual checked canonical error guard")};guard=x
     }
    }
   }
   return true
  })
  if guard==nil{t.Fatal("different actual checked source nil guard")}
  var actualIf *ast.IfStmt
  for n:=parents[guard];n!=nil;n=parents[n]{
   switch x:=n.(type){
   case *ast.BinaryExpr:if x.Op!=token.LOR&&x.Op!=token.LAND{t.Fatal("different actual short-circuit source spine")};branches[p.SpanNode(x)]=true
   case *ast.IfStmt:actualIf=x;branches[p.SpanNode(x)]=true
   }
   if actualIf!=nil{break}
  }
  if actualIf==nil{t.Fatal("missing actual checked if source")}
  var at typedIRArchiveRootCutProducer
  actualBranches:=[]IRBlockID{}
  for _,block:=range f.Blocks[1:]{
   if block.Term.Kind==IRBranch&&branches[block.Term.Span]{actualBranches=append(actualBranches,block.ID)}
   for j,op:=range block.Instrs{if op.Op==IRIsNil&&op.Span==p.SpanNode(guard){
    if at.block!=0{t.Fatal("duplicate actual checked nil predicate")};at=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
   }}
  }
  if at.block==0||len(actualBranches)!=len(branches)||name=="direct"&&len(actualBranches)!=1||
   name=="grouped"&&len(actualBranches)!=3||name=="conjunct"&&len(actualBranches)!=2{
   t.Fatal("different actual direct/short-circuit branch geometry",actualBranches)
  }
  prove:=func()bool{return typedIRPrivateBroadErrorGuardControl(p,f,info,parents,guard,at)}
  if !prove(){t.Fatal("actual checked source error successor proof refused",name)}
  for _,id:=range actualBranches{
   original:=f.Blocks[id].Term;changed:=original
   if len(original.Targets)!=2{t.Fatal("different actual branch arity")}
   changed.Targets=[]IRBlockID{original.Targets[1],original.Targets[0]}
   f.Blocks[id].Term=changed
   ordinary:=verifyTypedIR(p);accepted:=prove()
   f.Blocks[id].Term=original
   if ordinary!=nil||accepted{t.Fatalf("different ordinary-verifier-valid swapped branch successor control block=%d ordinary=%v private=%v",id,ordinary,accepted)}
   if verifyTypedIR(p)!=nil||!prove(){t.Fatal("restored actual checked source branch refused",id)}
  }
  if name=="direct"{
   // The copied false path skips the original next condition and
   // jumps directly into a later unrelated return arm. All SSA in
   // that target is still independently ordinary-verifier valid.
   var nextReturn *ast.ReturnStmt
   enclosing:=parents[actualIf].(*ast.BlockStmt)
   if len(enclosing.List)<2{t.Fatal("missing distinct lexical continuation")}
   nextIf,ok:=enclosing.List[1].(*ast.IfStmt)
   if !ok||len(nextIf.Body.List)!=1{t.Fatal("different actual next condition")}
   nextReturn,ok=nextIf.Body.List[0].(*ast.ReturnStmt);if !ok{t.Fatal("different unrelated return")}
   var other IRBlockID
   for _,block:=range f.Blocks[1:]{if block.Term.Kind==IRReturn&&block.Term.Span==p.SpanNode(nextReturn){other=block.ID}}
   if other==0{t.Fatal("missing actual later unrelated return arm")}
   branch:=f.Blocks[actualBranches[0]].Term;no:=branch.Targets[1]
   saved:=f.Blocks[no].Term;changed:=saved
   if saved.Kind!=IRJump||len(saved.Targets)!=1||saved.Targets[0]==other{t.Fatal("different actual original false continuation")}
   changed.Targets=[]IRBlockID{other};f.Blocks[no].Term=changed
   ordinary:=verifyTypedIR(p);accepted:=prove();f.Blocks[no].Term=saved
   if ordinary!=nil||accepted{t.Fatal("different ordinary-verifier-valid wrong false continuation",ordinary,accepted)}
   if verifyTypedIR(p)!=nil||!prove(){t.Fatal("restored original checked false continuation refused")}
  }
 })}
}
