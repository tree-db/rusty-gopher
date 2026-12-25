package compiler

// Source-only retained/frozen byte-bound lineage through one ordinary
// owner-pointer helper with two exclusive direct factory alternatives.
// Fresh caller arguments and absence of further formal uses do not
// themselves grant a Rust lifetime, effect, concrete child or ABI.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedForwardedBoundArgument struct{
 Parameter int `json:"helper_parameter"`
 Kind string `json:"kind"`
 Span IRSpan `json:"source"`
 SHA256 string `json:"source_sha256"`
}
type typedIROwnedForwardedBoundCaller struct{
 Caller string `json:"caller"`
 File string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 Arguments []typedIROwnedForwardedBoundArgument `json:"arguments"`
}
type typedIROwnedForwardedBoundFactory struct{
 Target typedIRDiagnosticDeclaration `json:"target"`
 File string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 Branch string `json:"branch"`
 Arguments []typedIROwnedForwardedBoundArgument `json:"arguments"`
}
type typedIROwnedForwardedBoundsSource struct{
 Helper typedIRDiagnosticDeclaration `json:"helper"`
 OwnerParameter int `json:"owner_parameter"`
 Parameters []int `json:"bound_parameters"`
 Conditional IRSpan `json:"exclusive_condition"`
 ConditionalSHA256 string `json:"exclusive_condition_sha256"`
 Factories []typedIROwnedForwardedBoundFactory `json:"factories"`
 Callers []typedIROwnedForwardedBoundCaller `json:"callers"`
 // This is byte lineage only, not a theorem about owner identity,
 // caller bool equivalence, other helper effects or runtime lifetime.
 SourceFreshAndSoleForwardingOnly bool `json:"source_fresh_and_sole_forwarding_only"`
}

func typedIROwnedForwardedBoundsSourceFor(p *IRProgram,owner *types.Named,helper *types.Func,ownerParameter int,
 parameters []int,factories []*types.Func)(*typedIROwnedForwardedBoundsSource,error){
 return typedIROwnedForwardedBoundsSourceWithArchiveObservation(p,owner,helper,ownerParameter,parameters,factories,false)
}
func typedIROwnedForwardedBoundsSourceWithArchiveObservation(p *IRProgram,owner *types.Named,helper *types.Func,ownerParameter int,
 parameters []int,factories []*types.Func,archiveObservation bool)(*typedIROwnedForwardedBoundsSource,error){
 fail:=func(reason string)(*typedIROwnedForwardedBoundsSource,error){return nil,fmt.Errorf("unproved original ordinary forwarded byte bounds: %s",reason)}
 if archiveObservation&&(p==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil){return fail("different explicit source-only archived proof")}
 if p==nil||owner==nil||helper==nil||len(parameters)!=2||len(factories)!=2||
 parameters[0]==parameters[1]||parameters[0]==ownerParameter||parameters[1]==ownerParameter{return fail("actual two selected bound formals and factory alternatives")}
 if _,ok:=typedIROwnedLifecycleNominal(owner);!ok{return fail("canonical parent owner")}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,helper);if err!=nil{return nil,err}
 row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err}
 sig,_:=helper.Type().(*types.Signature);ptr:=types.NewPointer(owner);bytes:=types.NewSlice(types.Typ[types.Uint8])
 if row.origin!=helper||row.Generic||row.Role!="function"||sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
 helper.Origin()!=helper||helper.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(helper.Name())!=helper{return fail("actual canonical generated receiverless helper")}
 actualParam:=func(index int,t types.Type)*types.Var{
  if index<0||index>=sig.Params().Len(){return nil}
  v:=sig.Params().At(index)
  if !types.Identical(v.Type(),t)||v.Name()==""||v.Name()=="_"||v.Pkg()!=pkg.Type||v.Parent()==nil||v.Parent()==pkg.Type.Scope(){return nil}
  found:=0
  if decl.Type.Params!=nil{for _,field:=range decl.Type.Params.List{for _,name:=range field.Names{if pkg.Info.Defs[name]==v{found++}}}}
  if found!=1{return nil};return v
 }
 ownerVar:=actualParam(ownerParameter,ptr)
 a,b:=actualParam(parameters[0],bytes),actualParam(parameters[1],bytes)
 if ownerVar==nil||a==nil||b==nil{return fail("actual original owner and byte bound parameter objects")}
 boundVars:=[]*types.Var{a,b}
 expected:=map[*types.Func]typedIRDiagnosticDeclaration{}
 var results *types.Tuple
 for _,f:=range factories{
  if f==nil||f.Origin()!=f||expected[f].ID!=""{return fail("distinct actual source factories")}
  fsig,_:=f.Type().(*types.Signature)
  if fsig==nil||fsig.Recv()==nil||!types.Identical(fsig.Recv().Type(),ptr)||fsig.Variadic()||fsig.Params().Len()!=2||
  !types.Identical(fsig.Params().At(0).Type(),bytes)||!types.Identical(fsig.Params().At(1).Type(),bytes)||fsig.Results().Len()!=2||
  !types.Identical(fsig.Results().At(1).Type(),types.Universe.Lookup("error").Type()){return fail("actual checked receiver and factory bound ABI")}
  if _,ok:=typedIRRuntimeInterface(fsig.Results().At(0).Type());!ok{return fail("actual original factory interface result")}
  if results!=nil&&!types.Identical(results,fsig.Results()){return fail("same exact factory result slots")}
  results=fsig.Results()
  _,fid,d,e:=typedIROwnedLifecycleSource(p,f);if e!=nil{return nil,e}
  source,e:=typedIRDiagnosticDeclarationFor(p,fid,d);if e!=nil{return nil,e}
  if source.origin!=f||source.Generic||!source.Pointer{return fail("actual original source method")}
  expected[f]=source
 }
 info:=pkg.Info;parents:=typedIRDiagnosticParents(p.Files[file].AST)
 var branch *ast.IfStmt
 var branchTargets [2]*ast.CallExpr
 var slots [2]*types.Var
 var conditionVar *types.Var
 allowed:=map[*ast.Ident]bool{}
 out:=&typedIROwnedForwardedBoundsSource{Helper:row,OwnerParameter:ownerParameter,Parameters:append([]int{},parameters...),
 Factories:[]typedIROwnedForwardedBoundFactory{},Callers:[]typedIROwnedForwardedBoundCaller{}}
 for _,stmt:=range decl.Body.List{
  iff,ok:=stmt.(*ast.IfStmt);if !ok||iff.Init!=nil{continue}
  otherwise,ok:=iff.Else.(*ast.BlockStmt);if !ok||len(iff.Body.List)!=1||len(otherwise.List)!=1{continue}
  cond,ok:=ast.Unparen(iff.Cond).(*ast.Ident);if !ok{continue}
  condition,_:=info.Uses[cond].(*types.Var)
  if condition==nil||!types.Identical(condition.Type(),types.Typ[types.Bool])||condition.Pkg()!=pkg.Type||condition.Parent()==nil||condition.Parent()==pkg.Type.Scope(){continue}
  // Condition is an actual ordinary helper boolean formal, not a
  // callable or mutable/global observation.
  formal:=false;for j:=0;j<sig.Params().Len();j++{if sig.Params().At(j)==condition{formal=true}}
  if !formal{continue}
  var seen map[*types.Func]bool=map[*types.Func]bool{}
  good:=true
  var calls [2]*ast.CallExpr
  var vars [2]*types.Var
  var uses []*ast.Ident
  for index,block:=range []*ast.BlockStmt{iff.Body,otherwise}{
   assign,ok:=block.List[0].(*ast.AssignStmt);if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=2||len(assign.Rhs)!=1{good=false;break}
   call,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2{good=false;break}
   selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||!typedIROwnedLifecycleLocal(info,selector.X,ownerVar){good=false;break}
   sel:=info.Selections[selector]
   if sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1||!types.Identical(sel.Recv(),ptr){good=false;break}
   fn,ok:=sel.Obj().(*types.Func);if !ok||expected[fn].ID==""||seen[fn]{good=false;break};seen[fn]=true
   for j,arg:=range call.Args{
    id,ok:=ast.Unparen(arg).(*ast.Ident)
    if !ok||info.Uses[id]!=boundVars[j]{good=false;break};uses=append(uses,id)
   }
   if !good{break}
   for j,lhs:=range assign.Lhs{
    id,ok:=ast.Unparen(lhs).(*ast.Ident);if !ok||id.Name=="_"{good=false;break}
    v,_:=info.ObjectOf(id).(*types.Var)
    if v==nil||v.Pkg()!=pkg.Type||v.Parent()==nil||v.Parent()==pkg.Type.Scope()||!types.Identical(v.Type(),results.At(j).Type())||
    index!=0&&vars[j]!=v{good=false;break}
    vars[j]=v
   }
   if !good{break};calls[index]=call
  }
  if !good||len(seen)!=2{continue}
  if branch!=nil{return fail("multiple alternate factory branch pairs")}
  branch,branchTargets,slots,conditionVar=iff,calls,vars,condition
  for _,id:=range uses{allowed[id]=true}
 }
 if branch==nil||slots[0]==nil||slots[1]==nil||len(allowed)!=4{return fail("two exact selected factory calls in mutually exclusive top-level branches")}
 out.Conditional=p.Span(file,branch.Cond)
 out.ConditionalSHA256,err=typedIRManualMaintenanceRegionSHA(p,file,branch.Cond);if err!=nil{return nil,err}
 // No additional formal use (write, alias, address, conversion,
 // closure, observation or forwarding), nor goto reentering branch.
 var bad ast.Node
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if n==nil||bad!=nil{return false}
  if branch,ok:=n.(*ast.BranchStmt);ok&&branch.Tok==token.GOTO{bad=n;return false}
  id,ok:=n.(*ast.Ident);if !ok{return true}
  obj:=info.Uses[id]
  if (obj==a||obj==b)&&!allowed[id]{bad=id;return false}
  if obj==ownerVar||obj==conditionVar{
   node:=ast.Node(id);for{par,ok:=parents.parent[node].(*ast.ParenExpr);if !ok||par.X!=node{break};node=par}
   switch x:=parents.parent[node].(type){
   case *ast.AssignStmt:for _,lhs:=range x.Lhs{if lhs==node{bad=id;return false}}
   case *ast.RangeStmt:if x.Tok==token.ASSIGN&&(x.Key==node||x.Value==node){bad=id;return false}
   case *ast.UnaryExpr:if x.Op==token.AND{bad=id;return false}
   case *ast.IncDecStmt:bad=id;return false
   }
  }
  if fn,ok:=obj.(*types.Func);ok&&expected[fn].ID!=""{
   selector,ok:=parents.parent[id].(*ast.SelectorExpr)
   if !ok||selector.Sel!=id{bad=id;return false}
   node:=ast.Node(selector);for {par,ok:=parents.parent[node].(*ast.ParenExpr);if !ok||par.X!=node{break};node=par}
   call,ok:=parents.parent[node].(*ast.CallExpr)
   if !ok||call.Fun!=node||(call!=branchTargets[0]&&call!=branchTargets[1]){bad=id;return false}
  }
  return true
 })
 if bad!=nil{return fail("additional byte bound formal use or branch reentry")}
 for index,call:=range branchTargets{
  sel:=info.Selections[ast.Unparen(call.Fun).(*ast.SelectorExpr)]
  fn,_:=sel.Obj().(*types.Func)
  sha,e:=typedIRManualMaintenanceRegionSHA(p,file,call);if e!=nil{return nil,e}
  side:="then";if index==1{side="else"}
  fact:=typedIROwnedForwardedBoundFactory{Target:expected[fn],File:p.Files[file].Path,GoSHA256:typedIRManualDigest(p.Files[file].Source),Call:p.Span(file,call),CallSHA256:sha,Branch:side,Arguments:[]typedIROwnedForwardedBoundArgument{}}
  for j,arg:=range call.Args{
   sha,e:=typedIRManualMaintenanceRegionSHA(p,file,arg);if e!=nil{return nil,e}
   fact.Arguments=append(fact.Arguments,typedIROwnedForwardedBoundArgument{parameters[j],"same_checked_formal",p.Span(file,arg),sha})
  }
  out.Factories=append(out.Factories,fact)
 }
 // Every checked original helper reference is a direct ordinary
 // source call and each retained byte operand is fresh or canonical
 // nil. No function values or borrowed caller slice aliases.
 for _,f:=range p.Files[1:]{
  source:=p.SourcePackage(f.Package);if source==nil||source.Info==nil||f.AST==nil{return fail("actual selected source roster")}
  info:=source.Info;pa:=typedIRDiagnosticParents(f.AST)
  climb:=func(n ast.Node)ast.Node{for{par,ok:=pa.parent[n].(*ast.ParenExpr);if !ok||par.X!=n{return n};n=par}}
  var issue error
  ast.Inspect(f.AST,func(n ast.Node)bool{
   if n==nil||issue!=nil{return false}
   id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=helper{return true}
   var callee ast.Node=id
   if selector,ok:=pa.parent[id].(*ast.SelectorExpr);ok&&selector.Sel==id{
    if info.Selections[selector]!=nil{issue=fmt.Errorf("unexpected helper method reference");return false}
    qual,ok:=ast.Unparen(selector.X).(*ast.Ident)
    if !ok{issue=fmt.Errorf("different helper package");return false}
    imp,ok:=info.Uses[qual].(*types.PkgName)
    if !ok||imp.Imported()!=helper.Pkg(){issue=fmt.Errorf("different helper package");return false}
    callee=selector
   }else if source.Type!=helper.Pkg(){issue=fmt.Errorf("different actual helper package");return false}
   node:=climb(callee)
   call,ok:=pa.parent[node].(*ast.CallExpr)
   if !ok||call.Fun!=node||call.Ellipsis.IsValid()||len(call.Args)!=sig.Params().Len(){issue=fmt.Errorf("retained helper function value or non-direct call");return false}
   var callerDecl *ast.FuncDecl
   for par:=pa.parent[call];par!=nil;par=pa.parent[par]{
    switch d:=par.(type){
    case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:issue=fmt.Errorf("retained bounds in closure/concurrent/deferred call");return false
    case *ast.FuncDecl:callerDecl=d
    }
    if callerDecl!=nil{break}
   }
   if callerDecl==nil||callerDecl.Recv!=nil||callerDecl.Name.Name=="init"{issue=fmt.Errorf("different actual ordinary caller");return false}
   caller,e:=typedIRDiagnosticDeclarationFor(p,f.ID,callerDecl)
   if e!=nil{issue=e;return false}
   if caller.origin==nil||caller.origin==helper||caller.origin.Pkg()!=source.Type||caller.Generic||caller.Role!="function"{issue=fmt.Errorf("different actual checked caller");return false}
   sha,e:=typedIRManualMaintenanceRegionSHA(p,f.ID,call);if e!=nil{issue=e;return false}
   fact:=typedIROwnedForwardedBoundCaller{Caller:caller.ID,File:f.Path,GoSHA256:typedIRManualDigest(f.Source),Call:p.Span(f.ID,call),CallSHA256:sha,Arguments:[]typedIROwnedForwardedBoundArgument{}}
   for _,index:=range parameters{
    arg:=call.Args[index];kind,ok:=typedIROwnedVisibleByteArgument(info,arg)
    if !ok{issue=fmt.Errorf("retained byte-bound argument is not fresh or canonical nil");return false}
    sha,e:=typedIRManualMaintenanceRegionSHA(p,f.ID,arg);if e!=nil{issue=e;return false}
    fact.Arguments=append(fact.Arguments,typedIROwnedForwardedBoundArgument{index,kind,p.Span(f.ID,arg),sha})
   }
   out.Callers=append(out.Callers,fact);return true
  })
  if issue!=nil{return fail(issue.Error())}
 }
 if len(out.Callers)==0{return fail("missing actual direct caller source sites")}
 sort.Slice(out.Callers,func(i,j int)bool{a,b:=out.Callers[i],out.Callers[j];if a.File!=b.File{return a.File<b.File};return a.Call.Start<b.Call.Start})
 out.SourceFreshAndSoleForwardingOnly=true
 if archiveObservation{
  if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 }else if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 return out,nil
}
