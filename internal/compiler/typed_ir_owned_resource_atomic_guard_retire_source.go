package compiler

// Source-only lifecycle proof of the exact atomic Bool guard and
// mutex-protected retirement prefix of an ordinary resource. It does
// not replace source atomic/mutex semantics, prove concurrency safety,
// admit host cleanup effects, or grant a manual ABI. A sequential
// caller/owner proof and an explicit trailing-effect disposition remain
// required before an opaque resource binder may use this evidence.
import (
 "encoding/json"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)

type typedIROwnedAtomicSourceField struct {
 Name string `json:"name"`
 Index int `json:"field_index"`
 Nominal string `json:"checked_stock_nominal"`
 variable *types.Var
 nominal *types.Named
}
type typedIROwnedAtomicSourceCall struct {
 Span IRSpan `json:"span"`
 SHA256 string `json:"sha256"`
 Method string `json:"checked_stock_method"`
 call *ast.CallExpr
 origin *types.Func
}
type typedIROwnedAtomicGuard struct {
 ContractID string `json:"declaration"`
 Closed typedIROwnedAtomicSourceField `json:"closed_field"`
 Load typedIROwnedAtomicSourceCall `json:"load"`
 SourceError string `json:"source_error_root"`
 Guard IRSpan `json:"guard"`
 GuardSHA256 string `json:"guard_sha256"`
 RequiresSequentialCaller bool `json:"requires_sequential_caller"`
 ABISHA256 string `json:"abi_sha256"`
 contract *typedIROwnedLifecycleContract
 receiver *types.Var
 errorRoot *types.Var
 guard *ast.IfStmt
}
type typedIROwnedRetireEffect struct {
 Span IRSpan `json:"span"`
 SHA256 string `json:"sha256"`
 Kind string `json:"kind"`
 Target string `json:"checked_target,omitempty"`
 Unresolved bool `json:"unresolved"`
}
type typedIROwnedAtomicRetirePrefix struct {
 ContractID string `json:"declaration"`
 Closed typedIROwnedAtomicSourceField `json:"closed_field"`
 Mutex typedIROwnedAtomicSourceField `json:"mutex_field"`
 Lock typedIROwnedAtomicSourceCall `json:"lock"`
 Unlock typedIROwnedAtomicSourceCall `json:"deferred_unlock"`
 Swap typedIROwnedAtomicSourceCall `json:"swap_true"`
 Prefix []typedIROwnedRetireEffect `json:"prefix_source"`
 Cleanup []typedIROwnedRetireEffect `json:"unqualified_cleanup_source"`
 RequiresSequentialCaller bool `json:"requires_sequential_caller"`
 CleanupAuthority bool `json:"cleanup_authority"`
 ABISHA256 string `json:"abi_sha256"`
 contract *typedIROwnedLifecycleContract
 receiver *types.Var
}

type typedIROwnedAtomicSourceContext struct{
 p *IRProgram
 c *typedIROwnedLifecycleContract
 pkg *Package
 file IRFileID
 decl *ast.FuncDecl
 receiver *types.Var
}
func typedIROwnedAtomicContext(p *IRProgram,c *typedIROwnedLifecycleContract)(typedIROwnedAtomicSourceContext,error){
 return typedIROwnedAtomicContextScope(p,c,false)
}
func typedIROwnedAtomicContextScope(p *IRProgram,c *typedIROwnedLifecycleContract,generatedProjected bool)(typedIROwnedAtomicSourceContext,error){
 fail:=func()(typedIROwnedAtomicSourceContext,error){return typedIROwnedAtomicSourceContext{},fmt.Errorf("unproved original atomic lifecycle checked receiver")}
 if p==nil||c==nil||c.Owner==nil||c.Origin==nil||c.Mode=="construct_owned"||(c.Mode=="generated_method")!=generatedProjected{return fail()}
 now,err:=typedIROwnedLifecycleContractFor(p,c.Owner,c.Origin,c.Mode,c.Derived)
 if err!=nil||now.ABI!=c.ABI||now.Declaration.decl!=c.Declaration.decl||now.Declaration.BodySHA256!=c.Declaration.BodySHA256{return fail()}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,c.Origin);if err!=nil{return typedIROwnedAtomicSourceContext{},err}
 sig:=c.Origin.Type().(*types.Signature);recv:=sig.Recv()
 if recv==nil||decl.Recv==nil||len(decl.Recv.List)!=1||len(decl.Recv.List[0].Names)!=1||
 pkg.Info==nil||pkg.Info.Defs[decl.Recv.List[0].Names[0]]!=recv{return fail()}
 return typedIROwnedAtomicSourceContext{p,c,pkg,file,decl,recv},nil
}
func (c typedIROwnedAtomicSourceContext) region(n ast.Node)(IRSpan,string,error){
 s:=c.p.Span(c.file,n);sha,err:=typedIRManualMaintenanceRegionSHA(c.p,c.file,n);return s,sha,err
}
func (c typedIROwnedAtomicSourceContext) field(e ast.Expr,path,name,expected string)(typedIROwnedAtomicSourceField,error){
 fail:=func()(typedIROwnedAtomicSourceField,error){return typedIROwnedAtomicSourceField{},fmt.Errorf("unproved actual canonical private atomic/mutex field")}
 sel,ok:=ast.Unparen(e).(*ast.SelectorExpr)
 if !ok||!typedIROwnedLifecycleLocal(c.pkg.Info,sel.X,c.receiver){return fail()}
 choice:=c.pkg.Info.Selections[sel]
 if choice==nil||choice.Kind()!=types.FieldVal||len(choice.Index())!=1||!types.Identical(choice.Recv(),types.NewPointer(c.c.Owner)){return fail()}
 field,ok:=choice.Obj().(*types.Var);if !ok||field.Exported()||field.Embedded()||field.Name()!=expected{return fail()}
 st,ok:=c.c.Owner.Underlying().(*types.Struct);index:=choice.Index()[0]
 if !ok||index<0||index>=st.NumFields()||st.Field(index)!=field{return fail()}
 nominal,ok:=types.Unalias(field.Type()).(*types.Named)
 if !ok||nominal.Obj()==nil||nominal.Obj().Name()!=name||nominal.Obj().Pkg()==nil||nominal.Obj().Pkg().Path()!=path||
 nominal.Obj().Pkg().Scope().Lookup(name)!=nominal.Obj()||!typedIROwnedProjectionStockPackage(c.p,nominal.Obj().Pkg()){
  return fail()
 }
 if !c.pkg.Info.Types[sel].Addressable(){return fail()}
 return typedIROwnedAtomicSourceField{field.Name(),index,path+"#"+name,field,nominal},nil
}
func (c typedIROwnedAtomicSourceContext) method(e ast.Expr,path,name,fieldName,method string,params []types.Type,results []types.Type)(typedIROwnedAtomicSourceField,typedIROwnedAtomicSourceCall,error){
 fail:=func()(typedIROwnedAtomicSourceField,typedIROwnedAtomicSourceCall,error){return typedIROwnedAtomicSourceField{},typedIROwnedAtomicSourceCall{},fmt.Errorf("unproved actual canonical stock lifecycle method call")}
 call,ok:=ast.Unparen(e).(*ast.CallExpr)
 if !ok||call.Ellipsis.IsValid()||len(call.Args)!=len(params){return fail()}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail()}
 field,err:=c.field(sel.X,path,name,fieldName);if err!=nil{return typedIROwnedAtomicSourceField{},typedIROwnedAtomicSourceCall{},err}
 choice:=c.pkg.Info.Selections[sel]
 exact:=types.NewMethodSet(types.NewPointer(field.nominal)).Lookup(field.nominal.Obj().Pkg(),method)
 if choice==nil||choice.Kind()!=types.MethodVal||len(choice.Index())!=1||exact==nil||len(exact.Index())!=1||choice.Obj()!=exact.Obj()||
 !types.Identical(choice.Recv(),field.nominal){return fail()}
 fn,ok:=choice.Obj().(*types.Func);if !ok||fn.Pkg()!=field.nominal.Obj().Pkg()||fn.Name()!=method{return fail()}
 sig,ok:=fn.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(field.nominal))||sig.Variadic()||
 typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
 sig.Params().Len()!=len(params)||sig.Results().Len()!=len(results){return fail()}
 for j,t:=range params{actual:=c.pkg.Info.TypeOf(call.Args[j]);if actual==nil||!types.Identical(sig.Params().At(j).Type(),t)||!types.AssignableTo(actual,t){return fail()}}
 for j,t:=range results{if !types.Identical(sig.Results().At(j).Type(),t){return fail()}}
 span,sha,err:=c.region(call);if err!=nil{return typedIROwnedAtomicSourceField{},typedIROwnedAtomicSourceCall{},err}
 return field,typedIROwnedAtomicSourceCall{span,sha,path+"#"+name+"."+method,call,fn},nil
}

func typedIROwnedAtomicNilReturn(info *types.Info,stmt *ast.IfStmt)bool{
 if stmt==nil||stmt.Init!=nil||stmt.Else!=nil||stmt.Body==nil||len(stmt.Body.List)!=1{return false}
 ret,ok:=stmt.Body.List[0].(*ast.ReturnStmt);return ok&&len(ret.Results)==1&&typedIROwnedLifecycleNil(info,ret.Results[0])
}

func typedIROwnedLifecycleAtomicGuardFor(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed string,expectedRoot *types.Var)(*typedIROwnedAtomicGuard,error){
 return typedIROwnedLifecycleAtomicGuardSource(p,contract,expectedClosed,expectedRoot,false)
}
func typedIROwnedLifecycleAtomicGuardForArchiveSource(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed string,expectedRoot *types.Var)(*typedIROwnedAtomicGuard,error){
 return typedIROwnedLifecycleAtomicGuardSource(p,contract,expectedClosed,expectedRoot,true)
}
func typedIROwnedLifecycleAtomicGuardSource(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed string,expectedRoot *types.Var,archiveObservation bool)(*typedIROwnedAtomicGuard,error){
 return typedIROwnedLifecycleAtomicGuardSourceScope(p,contract,expectedClosed,expectedRoot,archiveObservation,false)
}
// Distinct ordinary neutral source-only generated projected guard.
// A generated declaration is not relabelled as a handwritten owner
// operation. Existing lifecycle guard/retire APIs still reject it.
func typedIROwnedLifecycleAtomicNeutralProjectedGeneratedGuardFor(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed string,expectedRoot *types.Var)(*typedIROwnedAtomicGuard,error){
 if p==nil||p.ownedV7!=nil||p.archiveSource!=nil||p.manualPlan!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||contract==nil||contract.Mode!="generated_method"{
  return nil,fmt.Errorf("unproved ordinary neutral projected generated atomic guard")
 }
 return typedIROwnedLifecycleAtomicGuardSourceScope(p,contract,expectedClosed,expectedRoot,false,true)
}
// Distinct actual archived source-only projected generated guard.
// Ordinary neutral, old hand lifecycle and retire paths remain
// separately scoped; the final combined graph and owner projection are
// still mandatory before any runtime emission.
func typedIROwnedLifecycleAtomicArchivedProjectedGeneratedGuardFor(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed string,expectedRoot *types.Var)(*typedIROwnedAtomicGuard,error){
 if p==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.archiveSource==nil||
 p.manualPlan!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||contract==nil||contract.Mode!="generated_method"{
  return nil,fmt.Errorf("unproved actual archived projected generated atomic source guard")
 }
 return typedIROwnedLifecycleAtomicGuardSourceScope(p,contract,expectedClosed,expectedRoot,true,true)
}
// A separate generated bytes/error guard source profile. Only the
// actual first guard is proved here; its four-statement exact forwarding
// and missing normalization are checked independently by the bytes shape.
func typedIROwnedLifecycleAtomicProjectedGeneratedBytesGuardFor(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed string,expectedRoot *types.Var,archiveObservation bool)(*typedIROwnedAtomicGuard,error){
 if p==nil||p.manualPlan!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||contract==nil||contract.Mode!="generated_method"{return nil,fmt.Errorf("unproved actual projected generated bytes atomic source guard")}
 if archiveObservation{if p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.archiveSource==nil{return nil,fmt.Errorf("different actual archive bytes guard source scope")}}else if p.ownedV7!=nil||p.archiveSource!=nil{return nil,fmt.Errorf("different actual neutral bytes guard source scope")}
 return typedIROwnedLifecycleAtomicGuardSourceScope(p,contract,expectedClosed,expectedRoot,archiveObservation,true,true)
}
func typedIROwnedLifecycleAtomicGuardSourceScope(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed string,expectedRoot *types.Var,archiveObservation,generatedProjected bool,generatedBytes ...bool)(*typedIROwnedAtomicGuard,error){
 fail:=func(reason string)(*typedIROwnedAtomicGuard,error){return nil,fmt.Errorf("unproved original atomic nil/closed guard: %s",reason)}
 c,err:=typedIROwnedAtomicContextScope(p,contract,generatedProjected);if err!=nil{return nil,err}
 if len(generatedBytes)>1||len(generatedBytes)==1&&(!generatedBytes[0]||!generatedProjected){return fail("distinct explicit projected bytes guard scope")}
 bytesGuard:=len(generatedBytes)==1
 if generatedProjected{
  sig:=contract.Origin.Type().(*types.Signature)
  count:=2;var result types.Type=types.Typ[types.Bool]
  if bytesGuard{count=4;result=types.NewSlice(types.Typ[types.Uint8])}
  if len(c.decl.Body.List)!=count||sig.Results().Len()!=2||
   !types.Identical(sig.Results().At(0).Type(),result)||
   !types.Identical(sig.Results().At(1).Type(),types.Universe.Lookup("error").Type()){
    if bytesGuard{return fail("actual narrow projected generated bytes/error guard shape")}
    if archiveObservation{return fail("actual narrow archived projected generated bool/error guard shape")}
    return fail("actual narrow neutral generated bool/error guard shape")
  }
 }
 if contract.Mode=="retire_idempotent"||expectedClosed==""||expectedRoot==nil||len(c.decl.Body.List)==0{return fail("explicit checked closed field and source error root")}
 first,ok:=c.decl.Body.List[0].(*ast.IfStmt)
 if !ok||first.Init!=nil||first.Else!=nil||first.Body==nil||len(first.Body.List)!=1{return fail("actual first short-circuit guard")}
 cond,ok:=ast.Unparen(first.Cond).(*ast.BinaryExpr)
 if !ok||cond.Op!=token.LOR||!typedIROwnedLifecycleNilTest(c.pkg.Info,cond.X,func(e ast.Expr)bool{return typedIROwnedLifecycleLocal(c.pkg.Info,e,c.receiver)}){
  return fail("actual left nil check before right atomic Load")
 }
 field,load,err:=c.method(cond.Y,"sync/atomic","Bool",expectedClosed,"Load",nil,[]types.Type{types.Typ[types.Bool]})
 if err!=nil{return nil,err}
 sig:=contract.Origin.Type().(*types.Signature);ret,ok:=first.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=sig.Results().Len()||len(ret.Results)==0{return fail("exact source guard return tuple")}
 last:=len(ret.Results)-1
 if !types.Identical(sig.Results().At(last).Type(),types.Universe.Lookup("error").Type()){return fail("actual checked error result")}
 for j:=0;j<last;j++{if !typedIROwnedLifecycleZero(c.pkg.Info,ret.Results[j],sig.Results().At(j).Type()){return fail("exact source zero result")}}
 rid,ok:=ast.Unparen(ret.Results[last]).(*ast.Ident);if !ok{return fail("actual source error global")}
 root,ok:=c.pkg.Info.Uses[rid].(*types.Var)
 if !ok||root!=expectedRoot||root.Pkg()!=c.pkg.Type||root.Parent()!=c.pkg.Type.Scope()||
 c.pkg.Type.Scope().Lookup(root.Name())!=root||!types.Identical(root.Type(),types.Universe.Lookup("error").Type()){
  return fail("different actual source error identity")
 }
 span,sha,err:=c.region(first);if err!=nil{return nil,err}
 out:=&typedIROwnedAtomicGuard{ContractID:contract.Declaration.ID,Closed:field,Load:load,SourceError:root.Pkg().Path()+"#"+root.Name(),
 Guard:span,GuardSHA256:sha,RequiresSequentialCaller:true,contract:contract,receiver:c.receiver,errorRoot:root,guard:first}
 raw,err:=json.Marshal([]any{"go2rust-owned-atomic-source-guard/v1",contract.ABI,field.Name,field.Index,field.Nominal,load.Method,out.SourceError})
 if err!=nil{return nil,err};out.ABISHA256=typedIRManualDigest(raw)
 if archiveObservation{err=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p)}else{err=p.checkSourceSnapshot()}
 if err!=nil{return nil,err};return out,nil
}

// The retirement *prefix* is exact. The remaining original statements
// and nested effect-bearing source are inventoried, not discharged.
func typedIROwnedLifecycleAtomicRetirePrefixFor(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed,expectedMutex string)(*typedIROwnedAtomicRetirePrefix,error){
 return typedIROwnedLifecycleAtomicRetirePrefixSource(p,contract,expectedClosed,expectedMutex,false)
}
func typedIROwnedLifecycleAtomicRetirePrefixForArchiveSource(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed,expectedMutex string)(*typedIROwnedAtomicRetirePrefix,error){
 return typedIROwnedLifecycleAtomicRetirePrefixSource(p,contract,expectedClosed,expectedMutex,true)
}
func typedIROwnedLifecycleAtomicRetirePrefixSource(p *IRProgram,contract *typedIROwnedLifecycleContract,expectedClosed,expectedMutex string,archiveObservation bool)(*typedIROwnedAtomicRetirePrefix,error){
 fail:=func(reason string)(*typedIROwnedAtomicRetirePrefix,error){return nil,fmt.Errorf("unproved original atomic retirement prefix: %s",reason)}
 c,err:=typedIROwnedAtomicContext(p,contract);if err!=nil{return nil,err}
 sig:=contract.Origin.Type().(*types.Signature)
 if contract.Mode!="retire_idempotent"||expectedClosed==""||expectedMutex==""||expectedClosed==expectedMutex||
 sig.Params().Len()!=0||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Universe.Lookup("error").Type())||
 len(c.decl.Body.List)<5{return fail("actual nil/mutex/deferred unlock/swap prefix and trailing source")}
 stmts:=c.decl.Body.List
 first,ok:=stmts[0].(*ast.IfStmt)
 if !ok||!typedIROwnedAtomicNilReturn(c.pkg.Info,first)||
 !typedIROwnedLifecycleNilTest(c.pkg.Info,first.Cond,func(e ast.Expr)bool{return typedIROwnedLifecycleLocal(c.pkg.Info,e,c.receiver)}){
  return fail("actual initial nil receiver return")
 }
 lockStmt,ok:=stmts[1].(*ast.ExprStmt);if !ok{return fail("actual next direct mutex lock")}
 mutex,lock,err:=c.method(lockStmt.X,"sync","Mutex",expectedMutex,"Lock",nil,nil);if err!=nil{return nil,err}
 deferStmt,ok:=stmts[2].(*ast.DeferStmt);if !ok{return fail("actual deferred mutex Unlock")}
 unlockField,unlock,err:=c.method(deferStmt.Call,"sync","Mutex",expectedMutex,"Unlock",nil,nil);if err!=nil{return nil,err}
 if unlockField.variable!=mutex.variable{return fail("defer does not release exact locked private mutex")}
 swapStmt,ok:=stmts[3].(*ast.IfStmt)
 if !ok||!typedIROwnedAtomicNilReturn(c.pkg.Info,swapStmt){return fail("actual atomic idempotence nil guard")}
 closed,swap,err:=c.method(swapStmt.Cond,"sync/atomic","Bool",expectedClosed,"Swap",[]types.Type{types.Typ[types.Bool]},[]types.Type{types.Typ[types.Bool]})
 if err!=nil{return nil,err}
 id,ok:=ast.Unparen(swap.call.Args[0]).(*ast.Ident)
 if !ok||c.pkg.Info.Uses[id]!=types.Universe.Lookup("true"){return fail("actual exact Swap(true) argument")}
 out:=&typedIROwnedAtomicRetirePrefix{ContractID:contract.Declaration.ID,Closed:closed,Mutex:mutex,Lock:lock,Unlock:unlock,Swap:swap,
 Prefix:[]typedIROwnedRetireEffect{},Cleanup:[]typedIROwnedRetireEffect{},RequiresSequentialCaller:true,CleanupAuthority:false,contract:contract,receiver:c.receiver}
 for j,n:=range stmts[:4]{
  span,sha,err:=c.region(n);if err!=nil{return nil,err}
  out.Prefix=append(out.Prefix,typedIROwnedRetireEffect{Span:span,SHA256:sha,Kind:[]string{"nil_receiver","mutex_lock","deferred_unlock","atomic_swap_true"}[j]})
 }
 for _,n:=range stmts[4:]{
  span,sha,err:=c.region(n);if err!=nil{return nil,err}
  out.Cleanup=append(out.Cleanup,typedIROwnedRetireEffect{Span:span,SHA256:sha,Kind:"trailing_original_statement",Unresolved:true})
  var issue error
  ast.Inspect(n,func(node ast.Node)bool{
   if issue!=nil{return false}
   if s,ok:=node.(*ast.SelectorExpr);ok{
    if selection:=c.pkg.Info.Selections[s];selection!=nil&&(selection.Obj()==closed.variable||selection.Obj()==mutex.variable){
     issue=fmt.Errorf("unqualified cleanup touches selected atomic/mutex field");return false
    }
   }
   var writes []ast.Expr
   switch x:=node.(type){
   case *ast.AssignStmt:writes=x.Lhs
   case *ast.RangeStmt:
    if x.Tok==token.ASSIGN{writes=[]ast.Expr{x.Key,x.Value}}
   }
   for _,lhs:=range writes{
    if lhs==nil{continue}
    if typedIROwnedLifecycleLocal(c.pkg.Info,lhs,c.receiver){issue=fmt.Errorf("unqualified cleanup rebinds resource receiver");return false}
    if star,ok:=ast.Unparen(lhs).(*ast.StarExpr);ok&&typedIROwnedLifecycleLocal(c.pkg.Info,star.X,c.receiver){issue=fmt.Errorf("unqualified cleanup replaces entire resource receiver");return false}
   }
   kind,target:="",""
   switch x:=node.(type){
   case *ast.CallExpr:
    kind="opaque_callable"
    if tv,ok:=c.pkg.Info.Types[x.Fun];ok&&tv.IsType(){kind="go_conversion"
    }else{
     var obj types.Object
     switch fn:=ast.Unparen(x.Fun).(type){
     case *ast.Ident:obj=c.pkg.Info.Uses[fn]
     case *ast.SelectorExpr:
      if sel:=c.pkg.Info.Selections[fn];sel!=nil{obj=sel.Obj();kind="checked_method";if _,ok:=types.Unalias(sel.Recv()).Underlying().(*types.Interface);ok{kind="dynamic_interface_method"}
      }else{obj=c.pkg.Info.Uses[fn.Sel]}
     }
     switch fn:=obj.(type){
     case *types.Builtin:kind="checked_builtin";target=fn.Name()
     case *types.Func:
      if kind=="opaque_callable"{kind="checked_function"}
      if fn.Pkg()!=nil{target=fn.Pkg().Path()+"#"+fn.Name()}
      target+=":"+types.TypeString(fn.Type(),func(q *types.Package)string{if q==nil{return ""};return q.Path()})
     }
    }
   case *ast.GoStmt:kind="unqualified_go"
   case *ast.DeferStmt:kind="unqualified_defer"
   case *ast.FuncLit:kind="unqualified_closure"
   case *ast.SendStmt:kind="unqualified_channel_send"
   case *ast.UnaryExpr:if x.Op==token.ARROW{kind="unqualified_channel_receive"}
   case *ast.AssignStmt,*ast.IncDecStmt:kind="unqualified_source_assignment"
   case *ast.RangeStmt:if x.Tok==token.ASSIGN{kind="unqualified_range_assignment"}else{kind="unqualified_range_control"}
   }
   if kind!=""{
    span,sha,err:=c.region(node);if err!=nil{issue=err;return false}
    out.Cleanup=append(out.Cleanup,typedIROwnedRetireEffect{span,sha,kind,target,true})
   }
   return true
  })
  if issue!=nil{return nil,issue}
 }
 if len(out.Cleanup)==0{return fail("missing original trailing cleanup inventory")}
 raw,err:=json.Marshal([]any{"go2rust-owned-atomic-retirement-prefix/v1",contract.ABI,closed.Name,closed.Index,closed.Nominal,mutex.Name,mutex.Index,mutex.Nominal,
 lock.Method,unlock.Method,swap.Method});if err!=nil{return nil,err};out.ABISHA256=typedIRManualDigest(raw)
 if archiveObservation{err=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p)}else{err=p.checkSourceSnapshot()}
 if err!=nil{return nil,err};return out,nil
}
