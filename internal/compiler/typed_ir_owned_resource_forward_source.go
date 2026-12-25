package compiler

// Ordinary owner forwarding keeps the original helper generated. A
// checked *Owner argument can cross another ordinary function only
// under the complete exact source use census; this is separate from
// hand-body selection, and no source-only row implies reached IR.
import (
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedForwarderSource struct{
 origin *types.Func
 pkg *Package
 decl *ast.FuncDecl
 file IRFileID
 id string
 params map[int]*types.Var
}
type typedIROwnedForwarderCallSource struct{
 target *typedIROwnedForwarderSource
 caller *types.Func
 pkg *Package
 call *ast.CallExpr
 span IRSpan
 file string
 fileSHA,callSHA string
 start,end int
}
type typedIROwnedForwarderSourcePlan struct{
 program *IRProgram
 owner *types.Named
 byOrigin map[*types.Func]*typedIROwnedForwarderSource
 calls []typedIROwnedForwarderCallSource
}

func(q *typedIROwnedForwarderSourcePlan) directTarget(info *types.Info,call *ast.CallExpr)*typedIROwnedForwarderSource{
 if q==nil||info==nil||call==nil||call.Ellipsis.IsValid(){return nil}
 var obj types.Object
 switch f:=ast.Unparen(call.Fun).(type){
 case *ast.Ident:obj=info.Uses[f]
 case *ast.SelectorExpr:
  if info.Selections[f]!=nil{return nil}
  qual,ok:=f.X.(*ast.Ident);if !ok{return nil}
  imp,ok:=info.Uses[qual].(*types.PkgName);if !ok{return nil}
  obj=info.Uses[f.Sel]
  if obj==nil||obj.Pkg()!=imp.Imported(){return nil}
 default:return nil
 }
 fn,ok:=obj.(*types.Func)
 if !ok||fn.Origin()!=fn{return nil}
 target:=q.byOrigin[fn]
 sig,ok:=fn.Type().(*types.Signature)
 if target==nil||target.origin!=fn||!ok||sig.Recv()!=nil||len(call.Args)!=sig.Params().Len(){return nil}
 return target
}

func prepareTypedIROwnedForwarderSourcePlan(p *IRProgram,owner *types.Named,
 contracts []*typedIROwnedLifecycleContract)(*typedIROwnedForwarderSourcePlan,error){
 fail:=func(reason string)(*typedIROwnedForwarderSourcePlan,error){return nil,fmt.Errorf("unproved ordinary checked owner forwarding: %s",reason)}
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||owner==nil{return fail("actual checked source/profile")}
 selected:=map[*ast.FuncDecl]bool{}
 for _,c:=range contracts{
  if c==nil||c.Owner!=owner||c.Origin==nil||c.Declaration.decl==nil||selected[c.Declaration.decl]{return fail("actual hand declaration roster")}
  selected[c.Declaration.decl]=true
 }
 out:=&typedIROwnedForwarderSourcePlan{program:p,owner:owner,byOrigin:map[*types.Func]*typedIROwnedForwarderSource{}}
 pointer:=types.NewPointer(owner)
 for _,file:=range p.Files[1:]{
  pkg:=p.SourcePackage(file.Package)
  if pkg==nil||pkg.Type==nil||pkg.Info==nil||file.AST==nil||p.fileIDs[file.AST]!=file.ID{return fail("actual selected source file")}
  for _,node:=range file.AST.Decls{
   d,ok:=node.(*ast.FuncDecl);if !ok||selected[d]{continue}
   fn,ok:=pkg.Info.Defs[d.Name].(*types.Func);if !ok{continue}
   if !typedIROwnedLifecycleMentions(owner,fn.Type()){continue}
   sig,ok:=fn.Type().(*types.Signature)
   if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
    d.Body==nil||d.Recv!=nil||fn.Origin()!=fn||fn.Pkg()!=pkg.Type||fn.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(fn.Name())!=fn||
    fn.Name()=="init"||fn.Name()=="main"||out.byOrigin[fn]!=nil{return fail("exact ordinary receiverless nongeneric helper")}
   params:=map[int]*types.Var{}
   for j:=0;j<sig.Params().Len();j++{
    v:=sig.Params().At(j)
    if types.Identical(v.Type(),pointer){
     if v.Name()==""||v.Name()=="_"||v.Pkg()!=pkg.Type||v.Parent()==nil||v.Parent()==pkg.Type.Scope(){return fail("actual named ordinary owner pointer formal")}
     found:=false
     if d.Type.Params!=nil{for _,field:=range d.Type.Params.List{for _,name:=range field.Names{if pkg.Info.Defs[name]==v{if found{return fail("duplicate original owner formal")};found=true}}}}
     if !found{return fail("actual original owner formal object")}
     params[j]=v
    }else if typedIROwnedLifecycleMentions(owner,v.Type()){return fail("no nested or alternate owner formal")}
   }
   if len(params)==0||typedIROwnedLifecycleMentions(owner,sig.Results()){return fail("owner forwarding cannot return or carry hidden owner")}
   actual,fid,decl,err:=typedIROwnedLifecycleSource(p,fn)
   if err!=nil{return nil,err}
   if actual!=pkg||fid!=file.ID||decl!=d{return fail("actual checked ordinary function declaration")}
   out.byOrigin[fn]=&typedIROwnedForwarderSource{fn,pkg,d,file.ID,"go.func/v1:"+pkg.Type.Path()+"#"+fn.Name(),params}
  }
 }
 if len(out.byOrigin)==0{return fail("actual ordinary owner forwarding declarations")}
 if err:=typedIROwnedLifecycleHandleFence(p,owner,contracts,out);err!=nil{return nil,err}
 for _,file:=range p.Files[1:]{
  pkg:=p.SourcePackage(file.Package);info:=pkg.Info;parents:=typedIRDiagnosticParents(file.AST)
  var problem error
  ast.Inspect(file.AST,func(node ast.Node)bool{
   if node==nil||problem!=nil{return false}
   if d,ok:=node.(*ast.FuncDecl);ok&&selected[d]{return false}
   call,ok:=node.(*ast.CallExpr);if !ok{return true}
   target:=out.directTarget(info,call);if target==nil{return true}
   var caller *types.Func
   var callerDecl *ast.FuncDecl
   for a:=parents.parent[call];a!=nil;a=parents.parent[a]{
    switch x:=a.(type){case *ast.FuncLit:problem=fmt.Errorf("ordinary owner forwarding cannot occur in a closure");return false
    case *ast.FuncDecl:
     caller,_=info.Defs[x.Name].(*types.Func);callerDecl=x;a=nil
    }
    if a==nil{break}
   }
   if caller==nil||callerDecl==nil||callerDecl.Recv!=nil||caller.Origin()!=caller||caller.Pkg()!=pkg.Type||caller.Name()=="init"{
    problem=fmt.Errorf("ordinary owner forwarding requires an actual generated receiverless function owner, not startup");return false
   }
   cs,ok:=caller.Type().(*types.Signature);if !ok||cs.Recv()!=nil{problem=fmt.Errorf("different actual ordinary receiverless caller");return false}
   for j:=range target.params{
    arg:=ast.Unparen(call.Args[j]);if typedIROwnedLifecycleNil(info,arg){continue}
    id,ok:=arg.(*ast.Ident);if !ok{problem=fmt.Errorf("ordinary owner forwarding argument is not a local pointer");return false}
    v,ok:=info.ObjectOf(id).(*types.Var)
    if !ok||!types.Identical(v.Type(),pointer)||v.Pkg()!=pkg.Type||v.Parent()==nil||v.Parent()==pkg.Type.Scope(){
     problem=fmt.Errorf("different actual local owner forwarding argument");return false
    }
   }
   sha,e:=typedIRManualMaintenanceRegionSHA(p,file.ID,call);if e!=nil{problem=e;return false}
   pos,end:=p.Compiler.fs.PositionFor(call.Pos(),false),p.Compiler.fs.PositionFor(call.End(),false)
   span:=p.SpanNode(call)
   if span.File!=file.ID||pos.Offset<0||end.Offset<=pos.Offset||end.Offset>len(file.Source){problem=fmt.Errorf("different original owner forwarding call extent");return false}
   out.calls=append(out.calls,typedIROwnedForwarderCallSource{target,caller,pkg,call,span,file.Path,typedIRManualDigest(file.Source),sha,pos.Offset,end.Offset})
   return true
  })
  if problem!=nil{return nil,problem}
 }
 if len(out.calls)==0{return fail("actual direct source forwarding calls")}
 sort.Slice(out.calls,func(i,j int)bool{a,b:=out.calls[i],out.calls[j];if a.file!=b.file{return a.file<b.file};return a.start<b.start})
 for j:=1;j<len(out.calls);j++{a,b:=out.calls[j-1],out.calls[j];if a.file==b.file&&a.start>=b.start{return fail("distinct actual source forwarding site roster")}}
 return out,nil
}
