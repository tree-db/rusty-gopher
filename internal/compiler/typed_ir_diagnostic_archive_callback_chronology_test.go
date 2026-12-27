package compiler

import(
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Independent copied ordinary IR chronology adverse and bounded checked
// cut extent. The broader root's first source/IR measurement is the
// actual pinned encoder, not a separate neutral loop variant.
func TestTypedIRArchiveCallbackAppendChronologyAndCutExtent(t *testing.T){
 const source=`package main
type Value struct{ID uint32;Other uint32}
type Walker struct{Values []Value}
func(w *Walker) Each(fn func(Value)error)error{
 for _,v:=range w.Values{if err:=fn(v);err!=nil{return err}}
 return nil
}
func Gather(backing []uint32,w Walker){
 a:=backing[:0]
 b:=backing[:0]
 _=w.Each(func(v Value)error{
  a=append(a,v.ID)
  b=append(b,v.Other)
  return nil
 })
}
func main(){Gather(make([]uint32,2),Walker{Values:[]Value{{1,2}}})}
`
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,source)
 if p==nil||b==nil||verifyTypedIR(p)!=nil{t.Fatal("missing actual verified ordinary aliased capture graph")}
 var root,child *IRFunction
 for _,f:=range p.Functions{
  if f.Decl!=nil&&f.Decl.Name.Name=="Gather"{root=f}
  if f.Closure!=0{if child!=nil{t.Fatal("duplicate actual lexical frame")};child=f}
 }
 if root==nil||child==nil||len(child.Captures)!=2{t.Fatal("different actual aliased capture frame")}
 owner:=p.SourcePackage(root.Package);info:=owner.Info
 var literal *ast.FuncLit
 ast.Inspect(root.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.FuncLit);ok{if literal!=nil{t.Fatal("duplicate actual source literal")};literal=x};return true})
 if literal==nil{t.Fatal("missing actual literal source")}
 var captures []*types.Var;var calls []*ast.CallExpr
 ast.Inspect(literal.Body,func(n ast.Node)bool{
  if x,ok:=n.(*ast.CallExpr);ok{
   id,ok:=ast.Unparen(x.Fun).(*ast.Ident);if ok&&info.Uses[id]==types.Universe.Lookup("append"){
    base:=ast.Unparen(x.Args[0]).(*ast.Ident);captures=append(captures,info.Uses[base].(*types.Var));calls=append(calls,x)
   }
  };return true
 })
 if len(captures)!=2||len(calls)!=2||captures[0]==captures[1]||!types.Identical(captures[0].Type(),captures[1].Type()){t.Fatal("different actual same-type aliased capture source")}
 slots:=map[*types.Var]IRSymbolID{}
 for _,id:=range child.Captures{v:=p.Symbols[id].Object.(*types.Var);slots[v]=id}
 plan:=&typedIRArchiveFocusRootCallbackPlan{root:&typedIRArchiveFocusDecl{owner:owner,decl:root.Decl},captures:captures,appends:calls}
 if _,_,e:=plan.verifiedAppendStores(p,child,slots);e!=nil{t.Fatal("different actual before-mutation capture chronology",e)}
 type point struct{block IRBlockID;index int;op IRInstr}
 producers:=map[IRValueID]point{};var appends []point
 for _,block:=range child.Blocks[1:]{for j,op:=range block.Instrs{
  for _,id:=range op.Results{producers[id]=point{block.ID,j,op}}
  if op.Op==IRAppend{appends=append(appends,point{block.ID,j,op})}
 }}
 if len(appends)!=2||appends[0].block!=appends[1].block{t.Fatal("different actual same-block append producers")}
 first,second:=appends[0],appends[1]
 firstBase,secondBase,secondElement:=producers[first.op.Inputs[0]],producers[second.op.Inputs[0]],producers[second.op.Inputs[1]]
 if firstBase.block!=first.block||secondBase.block!=first.block||secondElement.block!=first.block||
  secondBase.index+1!=secondElement.index||secondElement.index+1!=second.index||firstBase.index>=secondBase.index{
  t.Fatal("different actual sampled append operand sequence")}
 block:=&child.Blocks[first.block];old:=block.Instrs
 // Move the complete second append's actual typed operand samples and
 // append producer ahead of the first, leaving both stores in source
 // order. Same-type slices may alias the same backing; ordinary SSA
 // itself still verifies the reordered copy.
 moved:=append([]IRInstr{},old[:firstBase.index]...)
 moved=append(moved,old[secondBase.index:second.index+1]...)
 moved=append(moved,old[firstBase.index:secondBase.index]...)
 moved=append(moved,old[second.index+1:]...)
 block.Instrs=moved
 ordinaryErr:=verifyTypedIR(p)
 _,_,refused:=plan.verifiedAppendStores(p,child,slots)
 block.Instrs=old
 if ordinaryErr!=nil||refused==nil||refused.Error()!="different actual captured append operand/source order"{
  t.Fatalf("different verifier-valid copied append producer chronology adverse: ordinary=%v private=%v",ordinaryErr,refused)}
 if _,_,e:=plan.verifiedAppendStores(p,child,slots);e!=nil||verifyTypedIR(p)!=nil{t.Fatal("different restored exact ordinary callback frame",e)}
 // Bound the entire original checked cut before any parent-map build.
 large:="package bounded\ntype Value struct{ID uint32}\nfunc Cut(fn func(Value)error)error{var n int;"+strings.Repeat("n++;",2200)+"if err:=fn(Value{ID:uint32(n)});err!=nil{return err};return nil}"
 fs:=token.NewFileSet();file,e:=parser.ParseFile(fs,"bounded.go",large,0);if e!=nil{t.Fatal(e)}
 checkedInfo:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Types:map[ast.Expr]types.TypeAndValue{}}
 pkg,e:=(&types.Config{}).Check("bounded",fs,[]*ast.File{file},checkedInfo);if e!=nil{t.Fatal(e)}
 decl:=file.Decls[1].(*ast.FuncDecl);origin:=checkedInfo.Defs[decl.Name].(*types.Func);cs:=origin.Type().(*types.Signature);cb:=cs.Params().At(0).Type().(*types.Signature)
 d:=&typedIRArchiveFocusDecl{owner:&Package{Type:pkg,Info:checkedInfo},decl:decl,origin:origin}
 if count,e:=typedIRArchiveCallbackCutTerminals(d,cs,cb);count!=0||e==nil||e.Error()!="exact synchronous nonescaping guarded callback formal uses"{t.Fatal("different actual oversized checked cut refusal",count,e)}
}
