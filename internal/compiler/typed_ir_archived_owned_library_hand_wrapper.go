package compiler

// Checked compile-only wrapper rendering fragments. Every original hand
// operation has a real source/ABI/formal shell and an explicit hand
// state descriptor. This function is intentionally not called by the
// ordinary emitter; no execution or startup grant follows from Rust
// compilation. Unknown original effects remain explicit failures.
import(
 "fmt"
 "go/types"
 "reflect"
 "strings"
)

func(e irRustEmitter) typedIROwnedArchiveLibraryHandWrapper(b *typedIROwnedArchiveLibraryBinding,own *typedIROwnedArchiveLibraryBoundHand)(string,error){
 fail:=func(reason string)(string,error){return "",fmt.Errorf("unproved actual compile-only hand wrapper: %s",reason)}
 if b==nil||b.scratch!=e.p||b.planner!=e.interfaces||
 b.inputs==nil||own==nil||own.function==nil||e.fn!=own.function||e.p.Function(own.Shell.Symbol)!=e.fn||
 own.Source.origin==nil||own.Source.decl!=e.fn.Decl||e.fn.Instance!=own.Shell.Instance{return fail("same actual checked compile-only operation shell")}
 if b.Status!="actual_compile_only_source_and_shell_binding_not_executable"{
  r:=e.archiveRunnable;if r==nil||r.carriers!=b||!typedIROwnedArchivedRunnableIRScope(r,e.p,b.bindings,b.source){return fail("same actual final bounded runnable source operation shell")}
 }else if e.archiveRunnable!=nil{return fail("compile-only hand wrapper credential cannot authorize runtime")}
 var exact *typedIROwnedArchiveLibraryBoundHand
 for j:=range b.Hand{if &b.Hand[j]==own{exact=own;break}}
 if exact==nil||b.inputs.byID[own.Source.ID]!=own.Descriptor{return fail("exact retained explicit hand operation descriptor")}
 owner,child:=e.p.archiveDisposableTerminal.selection.owner,e.p.archiveDisposableTerminal.selection.roster.child
 var spec *typedIROwnedV11AdapterSpec
 for j:=range b.inputs.source.Adapters{row:=&b.inputs.source.Adapters[j];if row.ID==own.Source.ID{if spec!=nil{return fail("duplicate original source operation")};spec=row}}
 if spec==nil||spec.ABISHA256!=own.Descriptor.ABISHA256||spec.Hand!=own.Descriptor.Hand||!typedIROwnedArchiveLibraryOperationMode(*spec,own.Descriptor.StateAccess){return fail("explicit actual source ABI and state access")}
 checked,source,err:=typedIROwnedV11CheckedOperation(b.source,owner,child,*spec)
 if err!=nil{return "",err}
 if source==nil||source.origin!=own.Source.origin||source.decl!=own.Source.decl||!reflect.DeepEqual(checked,*spec){return fail("same current actual source operation identity")}
 sig,_:=source.origin.Type().(*types.Signature)
 if sig==nil||sig.Variadic()||sig.Params().Len()!=len(own.Shell.Params)||sig.Results().Len()!=len(own.Shell.Results){return fail("actual source signature")}
 module,err:=typedIROwnedArchiveLibraryHandModule(b);if err!=nil{return "",err}
 hand:="crate::"+module+"::"+spec.Hand
 params,results:=[]string{},[]string{}
 if sig.Recv()!=nil{
  recv:=owner;if spec.Owner=="child"{recv=child}
  id:=own.Shell.Receiver
  if id==0||int(id)>=len(e.p.Types)||!types.Identical(sig.Recv().Type(),types.NewPointer(recv))||!types.Identical(e.p.Types[id].Go,sig.Recv().Type()){return fail("actual checked pointer receiver carrier")}
  rt,err:=e.rustType(id);if err!=nil{return "",err};params=append(params,"receiver: "+rt)
 }else if own.Shell.Receiver!=0{return fail("actual checked receiverless constructor")}
 for j,id:=range own.Shell.Params{
  if id==0||int(id)>=len(e.p.Types)||!types.Identical(e.p.Types[id].Go,sig.Params().At(j).Type()){return fail("actual ordered source parameter")}
  rt,err:=e.rustType(id);if err!=nil{return "",err};params=append(params,fmt.Sprintf("a%d: %s",j,rt))
 }
 for j,id:=range own.Shell.Results{
  if id==0||int(id)>=len(e.p.Types)||!types.Identical(e.p.Types[id].Go,sig.Results().At(j).Type()){return fail("actual ordered source result")}
  rt,err:=e.rustType(id);if err!=nil{return "",err};results=append(results,rt)
 }
 nilError:="crate::go_interface::InterfaceValue::nil()"
 invocation,success,sourceError:="","","panic!(\"unsupported handwritten source error role in private compile-only library\")"
 errorCarrier:=func()bool{return len(results)>0&&results[len(results)-1]=="crate::go_interface::InterfaceValue"&&types.Identical(sig.Results().At(len(results)-1).Type(),types.Universe.Lookup("error").Type())}
 if spec.Owner=="parent"{
  if !errorCarrier(){return fail("actual canonical parent trailing error result")}
  switch spec.Mode{
  case "construct_owned_projected":
   if own.Shell.Receiver!=0||len(own.Shell.Params)!=1||len(results)!=2||!types.Identical(sig.Results().At(0).Type(),types.NewPointer(owner))||
   b.Projection==nil||b.Projection.origin!=source.origin||b.Projection.Declaration.ID!=source.ID||b.Projection.Declaration.BodySHA256!=source.BodySHA256{return fail("actual projected constructor source/ABI")}
   args,err:=e.typedIROwnedArchiveLibraryProjectedArgs(b,b.Projection,own.Shell.Params[0]);if err!=nil{return "",err}
   invocation,err=args.invoke(hand);if err!=nil{return "",err}
   success="(crate::go_native_local_resource::new_local_resource(value), "+nilError+")"
  case "read_owned_observed","read_scalar_error","derive_interface":
   if own.Shell.Receiver==0||len(results)!=2||len(b.inputs.source.ErrorRoots)!=1||len(b.RequiredErrorRoots)!=1{return fail("actual parent read/derive and one exact selected source error root")}
   rootSpec:=b.inputs.source.ErrorRoots[0]
   rootNow,err:=typedIROwnedV11ErrorRoot(b.source,owner,rootSpec);if err!=nil{return "",err}
   rootVar,_:=owner.Obj().Pkg().Scope().Lookup(rootSpec.Variable).(*types.Var)
   if rootNow!=rootSpec||rootVar==nil||b.RequiredErrorRoots[0].GlobalID!=typedIRArchiveDiagnosticGlobalID(rootVar)||!typedIROwnedLifecycleRustIdent(rootSpec.Variable){return fail("actual uninitialized original source error identity")}
   role:="crate::generated_resource::RootRole::"+rootSpec.Variable
   policy:="crate::go_native_owned_resource_lifecycle::ReceiverErrorPolicy { nil: Some("+role+"), retired: Some("+role+") }"
   args,err:=e.typedIROwnedArchiveLibraryByteArgs(b,*spec,*source,own.Shell.Params);if err!=nil{return "",err}
   if len(args.windows)==0{return fail("exact explicit parent byte input profile")}
   if spec.Mode=="derive_interface"{
    beforeTypes,beforeMethods,beforeDynamic:=len(e.p.Types),len(e.interfaces.methods),len(e.interfaces.dynamic)
    box,err:=e.interfaces.Box(types.NewPointer(child),sig.Results().At(0).Type());if err!=nil{return "",err}
    if box==nil||box.Dynamic==nil||box.Nil||box.ReuseDynamic||len(e.p.Types)!=beforeTypes||len(e.interfaces.methods)!=beforeMethods||len(e.interfaces.dynamic)!=beforeDynamic||
    box.Dynamic.ID==0||!e.interfaces.boxed[box.Dynamic.ID]||!types.Identical(box.Source,types.NewPointer(child))||results[0]!="crate::go_interface::InterfaceValue"{return fail("same previously checked provisional child box")}
    for _,id:=range box.Required{found:=false;for _,m:=range box.Dynamic.Methods{if m.ID==id&&e.interfaces.methodSymbols[m.Selection]!=0{found=true;break}};if !found{return fail("actual complete bound child interface method")}}
    invocation="crate::go_native_owned_resource_lifecycle::construct_derived_resource(&receiver, "+policy+", |state| "+args.call(hand,"state")+")"
    boxed,err:=e.interfaceBoxExpression(box,"value");if err!=nil{return "",err};success="("+boxed+", "+nilError+")"
   }else{
    invocation="crate::go_native_owned_resource_lifecycle::checked_resource_read(&receiver, "+policy+", |state| "+args.call(hand,"state")+")"
    if spec.Mode=="read_owned_observed"{
     if results[0]!="crate::go_memory::Slice<u8>"||!types.Identical(sig.Results().At(0).Type(),types.NewSlice(types.Typ[types.Uint8])){return fail("actual observed owned byte result")}
     success="(crate::go_native_owned_resource_lifecycle::materialize_owned_bytes(value).unwrap_or_else(|fault| panic!(\"unsupported owned bytes: {:?}\", fault)), "+nilError+")"
    }else{
     if results[0]!="bool"||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return fail("actual scalar/Go error result")}
     success="(value, "+nilError+")"
    }
   }
   zero,err:=e.zero(own.Shell.Results[0]);if err!=nil{return "",err}
   // The accessor is intentionally an uninitialized original root slot
   // in this compile-only library, never a fabricated text sentinel.
   sourceError="("+zero+", crate::generated_resource::original_error_role(role))"
  case "retire_idempotent_checked":
   if own.Shell.Receiver==0||len(own.Shell.Params)!=0||len(results)!=1{return fail("actual idempotent parent retirement shape")}
   invocation="crate::go_native_owned_resource_lifecycle::checked_idempotent_retire(&receiver, crate::go_native_owned_resource_lifecycle::RetirePolicy { nil: crate::go_native_owned_resource_lifecycle::RetireAction::Success, retired: crate::go_native_owned_resource_lifecycle::RetireAction::Success }, |state| "+hand+"(state))"
   success=nilError
  default:return fail("explicit parent operation mode")
  }
 }else if spec.Owner=="child"{
  if own.Shell.Receiver==0{return fail("actual checked child receiver")}
  if spec.Mode=="retire_checked"{
   if len(own.Shell.Params)!=0||len(results)!=1||!errorCarrier(){return fail("actual child retirement ABI")}
   invocation="crate::go_native_owned_resource_lifecycle::checked_derived_retire(&receiver, crate::go_native_owned_resource_lifecycle::RetirePolicy { nil: crate::go_native_owned_resource_lifecycle::RetireAction::Unsupported, retired: crate::go_native_owned_resource_lifecycle::RetireAction::Unsupported }, |state| "+hand+"(state))"
   success=nilError
  }else{
   runtime:=""
   switch own.Descriptor.StateAccess{case "parent_read_child_read":runtime="checked_derived_read";case "parent_read_child_write":runtime="checked_derived_write";default:return fail("explicit bounded child access")}
   args,err:=e.typedIROwnedArchiveLibraryByteArgs(b,*spec,*source,own.Shell.Params);if err!=nil{return "",err}
   policy:="crate::go_native_owned_resource_lifecycle::ReceiverErrorPolicy { nil: None, retired: None }"
   invocation="crate::go_native_owned_resource_lifecycle::"+runtime+"(&receiver, "+policy+", "+policy+", |parent, child| "+args.call(hand,"parent","child")+")"
   switch spec.Mode{
   case "observe_scalar":
    if len(results)!=1||results[0]!="bool"||len(own.Shell.Params)!=0{return fail("actual child scalar ABI")};success="value"
   case "operate_void":
    if len(results)!=0{return fail("actual child void ABI")};success="()"
   case "observe_error":
    if len(results)!=1||!errorCarrier()||len(own.Shell.Params)!=0{return fail("actual child error ABI")};success=nilError
   case "read_view_single":
    if len(results)!=1||results[0]!="crate::go_memory::Slice<u8>"||len(own.Shell.Params)!=0{return fail("actual child single-result byte view")}
    success="match value { Some(view) => crate::go_native_readonly_snapshot::materialize_readonly_view(view), None => crate::go_memory::Slice::default() }"
   default:return fail("explicit selected child operation mode")
   }
  }
 }else{return fail("explicit original owner role")}
 if invocation==""||success==""{return fail("complete actual checked hand invocation")}
 var code strings.Builder
 fmt.Fprintf(&code,"// Compiler-owned private compile-only ABI wrapper for %s\n",source.ID)
 fmt.Fprintf(&code,"pub(crate) fn invoke(%s) -> %s {\n",strings.Join(params,", "),irResultType(results))
 fmt.Fprintf(&code,"    match %s {\n        crate::go_native_owned_resource_lifecycle::Outcome::Success(value) => %s,\n",invocation,success)
 fmt.Fprintf(&code,"        crate::go_native_owned_resource_lifecycle::Outcome::SourceError(role) => %s,\n",sourceError)
 fmt.Fprint(&code,"        crate::go_native_owned_resource_lifecycle::Outcome::Unsupported(fault) => panic!(\"unsupported explicit handwritten operation: {:?}\", fault),\n    }\n}\n")
 return code.String(),nil
}
