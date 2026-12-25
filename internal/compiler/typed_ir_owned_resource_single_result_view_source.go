package compiler

// Source theorem for a single-result borrowed byte view forwarded by an
// actual ordinary child method, consumed immediately by a separately
// checked receiverless local readonly byte consumer, or copied by the
// original ordinary Copy method with a checked nil destination.
// No generated interface/hand operation/epoch or append allocation
// authority: final actual IR and resource binder must prove those.
import (
 "encoding/json"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedSingleViewSourceCall struct {
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Method string `json:"method"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 Consume IRSpan `json:"consumer_call"`
 ConsumeSHA256 string `json:"consumer_call_sha256"`
 Destination string `json:"destination"`
 call *ast.CallExpr
 consumer *ast.CallExpr
}
type typedIROwnedSingleViewSource struct {
 DeriveID string `json:"derive_declaration"`
 View typedIRDiagnosticDeclaration `json:"view_declaration"`
 Forward typedIRDiagnosticDeclaration `json:"generated_forward_declaration"`
 Copy typedIRDiagnosticDeclaration `json:"generated_copy_declaration"`
 Consumer typedIRDiagnosticDeclaration `json:"readonly_local_consumer_declaration"`
 ForwardCall IRSpan `json:"forward_view_call"`
 ForwardCallSHA256 string `json:"forward_view_call_sha256"`
 CopyCall IRSpan `json:"copy_view_call"`
 CopyCallSHA256 string `json:"copy_view_call_sha256"`
 CopyAppend IRSpan `json:"copy_append"`
 CopyAppendSHA256 string `json:"copy_append_sha256"`
 ConsumerUses []typedIROwnedTransientViewUse `json:"readonly_consumer_parameter_uses"`
 Calls []typedIROwnedSingleViewSourceCall `json:"calls"`
 ABISHA256 string `json:"abi_sha256"`
 consumerParameter *types.Var
 view,forward,copyMethod,consumer *types.Func
}

func typedIROwnedSingleViewSourceFence(p *IRProgram,derive *typedIROwnedLifecycleContract,view,forward,copyMethod,consumer *types.Func)(*typedIROwnedSingleViewSource,error){
 fail:=func(reason string)(*typedIROwnedSingleViewSource,error){return nil,fmt.Errorf("unproved checked single-result derived view source: %s",reason)}
 if p==nil||derive==nil||derive.Mode!="derive_owned_interface"||derive.Derived==nil||derive.Interface==nil||
 view==nil||forward==nil||copyMethod==nil||consumer==nil||view==forward||view==copyMethod||forward==copyMethod{return fail("explicit checked derived method roster")}
 checked,err:=typedIROwnedLifecycleContractFor(p,derive.Owner,derive.Origin,derive.Mode,derive.Derived)
 if err!=nil||checked.ABI!=derive.ABI||checked.Declaration.decl!=derive.Declaration.decl{return fail("current exact derived contract")}
 child:=derive.Derived;ptr:=types.NewPointer(child);ifaceType:=derive.Origin.Type().(*types.Signature).Results().At(0).Type()
 methodSet:=types.NewMethodSet(ptr)
 var forwardInterface,copyInterface *types.Func
 for j:=0;j<derive.Interface.NumMethods();j++{
  im:=derive.Interface.Method(j);sel:=methodSet.Lookup(im.Pkg(),im.Name())
  if sel==nil||len(sel.Index())!=1{return fail("actual direct concrete method set")}
  if sel.Obj()==view{return fail("single-result internal view not an exposed dynamic method")}
  if sel.Obj()==forward{forwardInterface=im}
  if sel.Obj()==copyMethod{copyInterface=im}
 }
 if forwardInterface==nil||copyInterface==nil{return fail("exact forwarded view and copy interface members")}
 type actualSource struct{pkg *Package;file IRFileID;decl *ast.FuncDecl;row typedIRDiagnosticDeclaration;sig *types.Signature}
 source:=func(fn *types.Func,method bool,params int,resultsString bool)(actualSource,error){
  zero:=actualSource{}
  if fn==nil||fn.Origin()!=fn{return zero,fmt.Errorf("different checked view source function")}
  pkg,file,decl,err:=typedIROwnedLifecycleSource(p,fn);if err!=nil{return zero,err}
  row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return zero,err}
  sig,ok:=fn.Type().(*types.Signature)
  if !ok||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||row.origin!=fn||
   row.BodySHA256==""||row.Generic||sig.Params().Len()!=params||sig.Results().Len()!=1{return zero,fmt.Errorf("different actual checked single-result signature")}
  if method{
   exact:=methodSet.Lookup(fn.Pkg(),fn.Name())
   if sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr)||exact==nil||exact.Obj()!=fn||len(exact.Index())!=1{return zero,fmt.Errorf("different actual direct child receiver")}
  }else if sig.Recv()!=nil||fn.Pkg()==nil||fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return zero,fmt.Errorf("different actual direct local byte consumer")}
  for j:=0;j<params;j++{if !typedIROwnedTransientBytes(sig.Params().At(j).Type()){return zero,fmt.Errorf("different actual byte parameter")}}
  if resultsString{if !types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){return zero,fmt.Errorf("different actual independently returned string")}}else if !typedIROwnedTransientBytes(sig.Results().At(0).Type()){return zero,fmt.Errorf("different actual byte slice result")}
  return actualSource{pkg,file,decl,row,sig},nil
 }
 v,err:=source(view,true,0,false);if err!=nil{return nil,err}
 fw,err:=source(forward,true,0,false);if err!=nil{return nil,err}
 cp,err:=source(copyMethod,true,1,false);if err!=nil{return nil,err}
 consume,err:=source(consumer,false,1,true);if err!=nil{return nil,err}
 region:=func(file IRFileID,n ast.Node)(IRSpan,string,error){s:=p.Span(file,n);d,e:=typedIRManualMaintenanceRegionSHA(p,file,n);return s,d,e}
 directView:=func(s actualSource,e ast.Expr)(*ast.CallExpr,bool){
  call,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||len(call.Args)!=0||call.Ellipsis.IsValid(){return nil,false}
  sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
  if !ok||!typedIROwnedLifecycleLocal(s.pkg.Info,sel.X,s.sig.Recv()){return nil,false}
  m:=s.pkg.Info.Selections[sel]
  return call,m!=nil&&m.Kind()==types.MethodVal&&len(m.Index())==1&&m.Obj()==view&&types.Identical(m.Recv(),ptr)
 }
 if len(fw.decl.Body.List)!=1{return fail("forward method must retain exact ordinary direct return")}
 ret,ok:=fw.decl.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return fail("actual forward returned view")}
 fcall,ok:=directView(fw,ret.Results[0]);if !ok{return fail("forward not exact selected internal direct view")}
 if len(cp.decl.Body.List)!=3{return fail("exact generated copy source shape")}
 assign,ok:=cp.decl.Body.List[0].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail("copy fresh local view")}
 slotID,ok:=ast.Unparen(assign.Lhs[0]).(*ast.Ident);if !ok{return fail("copy actual local byte object")}
 slot,_:=cp.pkg.Info.Defs[slotID].(*types.Var)
 if slot==nil||slot.Name()=="_"||!typedIROwnedTransientBytes(slot.Type()){return fail("copy actual fresh byte slot")}
 ccall,ok:=directView(cp,assign.Rhs[0]);if !ok{return fail("copy not exact selected internal direct view")}
 test,ok:=cp.decl.Body.List[1].(*ast.IfStmt)
 if !ok||test.Init!=nil||test.Else!=nil||test.Body==nil||len(test.Body.List)!=1||
 !typedIROwnedLifecycleNilTest(cp.pkg.Info,test.Cond,func(e ast.Expr)bool{return typedIROwnedLifecycleLocal(cp.pkg.Info,e,slot)}){
  return fail("copy actual nil guard")
 }
 nilRet,ok:=test.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(nilRet.Results)!=1||!typedIROwnedLifecycleNil(cp.pkg.Info,nilRet.Results[0]){return fail("copy actual nil return")}
 copyRet,ok:=cp.decl.Body.List[2].(*ast.ReturnStmt)
 if !ok||len(copyRet.Results)!=1{return fail("copy actual independent return")}
 appendCall,ok:=ast.Unparen(copyRet.Results[0]).(*ast.CallExpr)
 if !ok||!typedIROwnedTransientBuiltin(cp.pkg.Info,appendCall,"append")||!appendCall.Ellipsis.IsValid()||len(appendCall.Args)!=2||
 !typedIROwnedLifecycleLocal(cp.pkg.Info,appendCall.Args[1],slot){return fail("copy exact ordinary spread append")}
 dst,ok:=ast.Unparen(appendCall.Args[0]).(*ast.SliceExpr)
 if !ok||dst.Slice3||dst.Low!=nil||dst.High==nil||dst.Max!=nil||!typedIROwnedLifecycleLocal(cp.pkg.Info,dst.X,cp.sig.Params().At(0)){
  return fail("copy exact destination parameter slice")
 }
 high,ok:=typedIROwnedTransientConstant(cp.pkg.Info,dst.High)
 if !ok||high!=0{return fail("copy destination must be dst[:0]")}
 slotUses,destinationUses:=0,0
 ast.Inspect(cp.decl.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok{
   if cp.pkg.Info.Uses[id]==slot{slotUses++}
   if cp.pkg.Info.Uses[id]==cp.sig.Params().At(0){destinationUses++}
  };return true
 })
 if slotUses!=2||destinationUses!=1{return fail("copy view or destination alias/escape")}
 out:=&typedIROwnedSingleViewSource{DeriveID:derive.Declaration.ID,View:v.row,Forward:fw.row,Copy:cp.row,Consumer:consume.row,
 ConsumerUses:[]typedIROwnedTransientViewUse{},Calls:[]typedIROwnedSingleViewSourceCall{},consumerParameter:consume.sig.Params().At(0),
 view:view,forward:forward,copyMethod:copyMethod,consumer:consumer}
 out.ForwardCall,out.ForwardCallSHA256,err=region(fw.file,fcall);if err!=nil{return nil,err}
 out.CopyCall,out.CopyCallSHA256,err=region(cp.file,ccall);if err!=nil{return nil,err}
 out.CopyAppend,out.CopyAppendSHA256,err=region(cp.file,appendCall);if err!=nil{return nil,err}

 // Readonly local consumer: input parameter identity and all actual
 // uses, no callable/dynamic effects or escaping address/alias. Its
 // ordinary scalar transformation and independently allocated output
 // remain generated rather than being recognized by a function name.
 info:=consume.pkg.Info;parents:=typedIRDiagnosticParents(p.Files[consume.file].AST);param:=consume.sig.Params().At(0)
 local:=func(e ast.Expr)*types.Var{
  v:=typedIROwnedTransientIdent(info,e)
  if v==nil||v.Pkg()!=consume.pkg.Type||v.Parent()==nil||v.Parent()==consume.pkg.Type.Scope(){return nil}
  return v
 }
 climb:=func(n ast.Node)ast.Node{for{q,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||q.X!=n{return n};n=q}}
 fresh:=map[*types.Var]bool{};var problem error
 reject:=func(reason string)bool{problem=fmt.Errorf("unproved checked single-result derived view source: %s",reason);return false}
 ast.Inspect(consume.decl.Body,func(n ast.Node)bool{
  if problem!=nil{return false}
  switch x:=n.(type){
  case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.BranchStmt,*ast.LabeledStmt,*ast.SelectStmt,*ast.StarExpr,*ast.CompositeLit:
   return reject("readonly consumer asynchronous, escaping or unsupported control")
  case *ast.UnaryExpr:
   if x.Op==token.ARROW||x.Op==token.AND{return reject("readonly consumer receive or address escape")}
  case *ast.SelectorExpr:
   if info.Selections[x]!=nil{return reject("readonly consumer field/method projection")}
  case *ast.CallExpr:
   tv,ok:=info.Types[x.Fun]
   if ok&&tv.IsType(){
    result:=info.TypeOf(x)
    if _,ok:=typedIROwnedLifecycleRustScalar(result);!ok&&!types.Identical(result,types.Typ[types.String]){return reject("readonly consumer unsupported conversion carrier")}
    return true
   }
   if !typedIROwnedTransientBuiltin(info,x,"make")&&!typedIROwnedTransientBuiltin(info,x,"len"){return reject("readonly consumer unknown external or dynamic call")}
  case *ast.Ident:
   if global,ok:=info.Uses[x].(*types.Var);ok&&global.Pkg()!=nil&&global.Parent()==global.Pkg().Scope(){return reject("readonly consumer observes external mutable state")}
   if v,ok:=info.Defs[x].(*types.Var);ok&&v.Name()!="_"&&v!=param&&!typedIROwnedTransientBytes(v.Type())&&!types.Identical(v.Type(),types.Typ[types.String]){
    if _,ok:=typedIROwnedLifecycleRustScalar(v.Type());!ok{return reject("unsupported readonly consumer local value")}
   }
   if info.Uses[x]!=param{return true}
   arg:=climb(x);consumerNode:=parents.parent[arg];kind:=""
   switch use:=consumerNode.(type){
   case *ast.BinaryExpr:
    if use.Op!=token.EQL&&use.Op!=token.NEQ{return reject("unsupported readonly view parameter comparison")}
    other:=use.X;if other==arg{other=use.Y}else if use.Y!=arg{return reject("different view comparison")}
    if !typedIROwnedLifecycleNil(info,other){return reject("readonly view identity comparison")};kind="nil_test"
   case *ast.CallExpr:
    if !typedIROwnedTransientBuiltin(info,use,"len")||len(use.Args)!=1||use.Args[0]!=arg||use.Ellipsis.IsValid(){return reject("readonly view passed to non-length callable")}
    kind="length"
   case *ast.RangeStmt:
    if use.X!=arg||use.Tok!=token.DEFINE||use.Key==nil||use.Value==nil{return reject("readonly view range must copy scalar iteration values")}
    for _,e:=range []ast.Expr{use.Key,use.Value}{
     id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return reject("actual range local scalar")}
     if id.Name()=="_"{continue}
     o,_:=info.Defs[id].(*types.Var);if o==nil{return reject("actual range local definition")}
     if _,ok:=typedIROwnedLifecycleRustScalar(o.Type());!ok{return reject("range exposes non-scalar data")}
    }
    kind="range_scalar_copy"
   case *ast.IndexExpr:
    if use.X!=arg||!types.Identical(info.TypeOf(use),types.Typ[types.Uint8]){return reject("unsupported readonly view index")};kind="byte_read"
   default:return reject("readonly view alias, address, escape or mutation")
   }
   span,sha,e:=region(consume.file,x);if e!=nil{problem=e;return false}
   cspan,csha,e:=region(consume.file,consumerNode);if e!=nil{problem=e;return false}
   out.ConsumerUses=append(out.ConsumerUses,typedIROwnedTransientViewUse{span,sha,cspan,csha,kind})
  case *ast.AssignStmt:
   for j,lhs:=range x.Lhs{
    switch target:=ast.Unparen(lhs).(type){
    case *ast.Ident:
     if target.Name=="_"{continue}
     obj:=local(target);if obj==nil||obj==param{return reject("readonly consumer parameter/global rebind")}
     if typedIROwnedTransientBytes(obj.Type()){
      if x.Tok!=token.DEFINE||len(x.Lhs)!=len(x.Rhs)||fresh[obj]{return reject("readonly consumer output slice rebind or alias")}
      id,ok:=info.Defs[target].(*types.Var);if !ok||id!=obj{return reject("readonly consumer output not fresh local")}
      makeCall,ok:=ast.Unparen(x.Rhs[j]).(*ast.CallExpr)
      if !ok||!typedIROwnedTransientBuiltin(info,makeCall,"make")||!typedIROwnedTransientBytes(info.TypeOf(makeCall)){return reject("readonly consumer output not independent make")}
      fresh[obj]=true
     }else if _,ok:=typedIROwnedLifecycleRustScalar(obj.Type());!ok&&!types.Identical(obj.Type(),types.Typ[types.String]){return reject("unsupported readonly consumer local store")}
    case *ast.IndexExpr:
     base:=local(target.X)
     if base==nil||!fresh[base]||base==param||!types.Identical(info.TypeOf(target),types.Typ[types.Uint8]){return reject("readonly consumer mutates non-independent output")}
    default:return reject("readonly consumer nonlocal or aggregate write")
    }
   }
  case *ast.IncDecStmt:
   obj:=local(x.X);if obj==nil||obj==param{return reject("readonly consumer nonlocal increment")}
   if _,ok:=typedIROwnedLifecycleRustScalar(obj.Type());!ok{return reject("readonly consumer nonscalar increment")}
  case *ast.ReturnStmt:
   if len(x.Results)!=1||!types.Identical(info.TypeOf(x.Results[0]),types.Typ[types.String]){return reject("readonly consumer not returned owned string")}
  }
  return true
 })
 if problem!=nil{return nil,problem}
 if len(out.ConsumerUses)==0||len(fresh)==0{return fail("missing actual readonly parameter use or independent output allocation")}
 sort.Slice(out.ConsumerUses,func(i,j int)bool{return out.ConsumerUses[i].Span.Start<out.ConsumerUses[j].Span.Start})

 // All selected borrowed/copy source occurrences outside their exact
 // original method bodies must be immediate arguments to the actual
 // checked consumer. The selected Copy destination is the original Go
 // nil; ordinary append allocation and nil/empty semantics remain IR
 // obligations, not a claim of no-growth capacity parity.
 for _,file:=range p.Files[1:]{
  pkg:=p.SourcePackage(file.Package)
  if pkg==nil||pkg.Info==nil||file.AST==nil{return fail("actual selected caller source")}
  info:=pkg.Info;parents:=typedIRDiagnosticParents(file.AST)
  climb:=func(n ast.Node)ast.Node{for{q,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||q.X!=n{return n};n=q}}
  ast.Inspect(file.AST,func(n ast.Node)bool{
   if problem!=nil{return false}
   if n==v.decl||n==fw.decl||n==cp.decl{return false}
   sel,ok:=n.(*ast.SelectorExpr);if !ok{return true}
   fn,_:=info.Uses[sel.Sel].(*types.Func)
   if fn==view{return reject("internal borrowed view exposed outside exact generated forwarding")}
   isForward:=fn==forward||fn==forwardInterface;isCopy:=fn==copyMethod||fn==copyInterface
   if !isForward&&!isCopy{return true}
   m:=info.Selections[sel]
   if m==nil||m.Kind()!=types.MethodVal||len(m.Index())!=1{return reject("borrowed/copy method not immediate selected method")}
   expected:=ptr;if fn==forwardInterface||fn==copyInterface{expected=nil}
   if expected==nil{if !types.Identical(m.Recv(),ifaceType){return reject("different actual selected interface receiver")}
   }else if !types.Identical(m.Recv(),expected){return reject("different concrete view receiver")}
   receiver:=typedIROwnedTransientIdent(info,sel.X)
   if receiver==nil||receiver.Pkg()!=pkg.Type||receiver.Parent()==nil||receiver.Parent()==pkg.Type.Scope()||!types.Identical(receiver.Type(),m.Recv()){
    return reject("unproved nonlocal or evaluated view receiver")
   }
   whole:=climb(sel);call,ok:=parents.parent[whole].(*ast.CallExpr)
   if !ok||call.Fun!=whole||call.Ellipsis.IsValid(){return reject("borrowed/copy method value or indirect call")}
   destination:="none";methodID:=fw.row.ID
   if isCopy{
    if len(call.Args)!=1||!typedIROwnedLifecycleNil(info,call.Args[0]){return reject("copy destination not exact predeclared nil")}
    destination="literal_nil";methodID=cp.row.ID
   }else if len(call.Args)!=0{return reject("unexpected forwarded view argument")}
   argument:=climb(call);read,ok:=parents.parent[argument].(*ast.CallExpr)
   if !ok||len(read.Args)!=1||read.Args[0]!=argument||read.Ellipsis.IsValid(){return reject("borrowed/copy result not consumed immediately")}
   var obj types.Object
   switch fn:=ast.Unparen(read.Fun).(type){
   case *ast.Ident:obj=info.Uses[fn]
   case *ast.SelectorExpr:
    if info.Selections[fn]!=nil{return reject("readonly consumer not direct package function")}
    q,ok:=ast.Unparen(fn.X).(*ast.Ident);if !ok{return reject("readonly consumer package qualifier")}
    imp,ok:=info.Uses[q].(*types.PkgName);if !ok||imp.Imported()!=consumer.Pkg(){return reject("different readonly consumer package identity")}
    obj=info.Uses[fn.Sel]
   }
   if obj!=consumer{return reject("different actual checked readonly local consumer")}
   for anc:=parents.parent[read];anc!=nil;anc=parents.parent[anc]{
    switch anc.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return reject("asynchronous borrowed/copy consumer")}
   }
   span,sha,e:=region(file.ID,call);if e!=nil{problem=e;return false}
   rs,rsha,e:=region(file.ID,read);if e!=nil{problem=e;return false}
   out.Calls=append(out.Calls,typedIROwnedSingleViewSourceCall{file.Path,typedIRManualDigest(file.Source),methodID,span,sha,rs,rsha,destination,call,read})
   return true
  })
  if problem!=nil{return nil,problem}
 }
 hasForward,hasCopy:=false,false
 for _,site:=range out.Calls{if site.Method==fw.row.ID{hasForward=true};if site.Method==cp.row.ID{hasCopy=true}}
 if !hasForward&&!hasCopy{return fail("missing actual selected immediate view/copy consumer")}
 sort.Slice(out.Calls,func(i,j int)bool{if out.Calls[i].GoFile!=out.Calls[j].GoFile{return out.Calls[i].GoFile<out.Calls[j].GoFile};return out.Calls[i].Call.Start<out.Calls[j].Call.Start})
 raw,err:=json.Marshal([]any{"go2rust-derived-single-byte-view-source/v1",derive.ABI,v.row.ID,fw.row.ID,cp.row.ID,consume.row.ID,
 "single_readonly_bytes","generated_direct_forward","generated_nil_guard_spread_copy","local_readonly_byte_string_consumer","literal_nil_destination"})
 if err!=nil{return nil,err};out.ABISHA256=typedIRManualDigest(raw)
 if err=p.checkSourceSnapshot();err!=nil{return nil,err}
 return out,nil
}
