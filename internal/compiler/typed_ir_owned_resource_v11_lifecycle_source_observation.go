package compiler

// Source observation only for actual reached parent resource boundaries
// in a complete explicitly entry-only common graph. Resource mutex/atomic
// semantics, cleanup effects, alternate root selection and pooled identity
// remain explicit separate obligations; this installs no executable ABI.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedV11FactorySourceObservation struct{
 Operation string `json:"operation"`
 SelectedConcrete string `json:"selected_concrete"`
 Inventory *typedIROwnedFactoryInventory `json:"inventory"`
 RootGate *typedIROwnedFactoryRootGate `json:"alternate_root_gate"`
 ExcludedClassValue string `json:"excluded_root_class_value"`
 RequiresActualRuntimeRootClass bool `json:"requires_actual_runtime_root_class"`
 RequiresActualCursorLifetime bool `json:"requires_actual_cursor_lifetime"`
}
type typedIROwnedV11LifecycleSourceObservation struct{
 Operation string `json:"operation"`
 Status string `json:"status"`
 Detail string `json:"detail,omitempty"`
 Guard *typedIROwnedAtomicGuard `json:"atomic_guard,omitempty"`
 Retire *typedIROwnedAtomicRetirePrefix `json:"atomic_retire_prefix,omitempty"`
 Factory *typedIROwnedV11FactorySourceObservation `json:"factory,omitempty"`
}
type typedIROwnedV11LifecycleSourceReport struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 ExpandedFrames int `json:"expanded_entry_only_frames"`
 Operations []typedIROwnedV11LifecycleSourceObservation `json:"operations"`
}

func typedIROwnedV11AtomicFieldName(info *types.Info,e ast.Expr)(string,error){
 fail:=func()(string,error){return "",fmt.Errorf("unproved actual selected atomic/mutex receiver field source")}
 call,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok{return fail()}
 method,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail()}
 field,ok:=ast.Unparen(method.X).(*ast.SelectorExpr);if !ok{return fail()}
 selected:=info.Selections[field]
 if selected==nil||selected.Kind()!=types.FieldVal||len(selected.Index())!=1{return fail()}
 v,ok:=selected.Obj().(*types.Var);if !ok||v.Embedded()||v.Exported(){return fail()}
 return v.Name(),nil
}

func typedIROwnedV11ActualAtomicSourceFor(p *IRProgram,m typedIROwnedV11Manifest,owner,child *types.Named,spec typedIROwnedV11AdapterSpec,origin *types.Func)(*typedIROwnedAtomicGuard,*typedIROwnedAtomicRetirePrefix,error){
 fail:=func(reason string)(*typedIROwnedAtomicGuard,*typedIROwnedAtomicRetirePrefix,error){
  return nil,nil,fmt.Errorf("unproved actual archived parent lifecycle source: %s",reason)
 }
 mode:="";var derived *types.Named
 switch spec.Mode{
 case "read_owned_observed","read_scalar_error":mode="read_owned"
 case "derive_interface":mode="derive_owned_interface";derived=child
 case "retire_idempotent_checked":mode="retire_idempotent"
 default:return fail("unknown selected parent lifecycle source role")
 }
 c,e:=typedIROwnedLifecycleContractFor(p,owner,origin,mode,derived);if e!=nil{return nil,nil,e}
 pkg,_,decl,e:=typedIROwnedLifecycleSource(p,origin);if e!=nil{return nil,nil,e}
 if len(decl.Body.List)==0{return fail("missing actual original guard")}
 if mode=="retire_idempotent"{
  if len(decl.Body.List)<4{return fail("actual original retirement prefix")}
  lock,ok:=decl.Body.List[1].(*ast.ExprStmt);if !ok{return fail("actual mutex lock statement")}
  swap,ok:=decl.Body.List[3].(*ast.IfStmt);if !ok{return fail("actual atomic retirement condition")}
  mutex,e:=typedIROwnedV11AtomicFieldName(pkg.Info,lock.X);if e!=nil{return nil,nil,e}
  closed,e:=typedIROwnedV11AtomicFieldName(pkg.Info,swap.Cond);if e!=nil{return nil,nil,e}
  r,e:=typedIROwnedLifecycleAtomicRetirePrefixForArchiveSource(p,c,closed,mutex)
  return nil,r,e
 }
 first,ok:=decl.Body.List[0].(*ast.IfStmt)
 if !ok||first.Body==nil||len(first.Body.List)!=1{return fail("actual original nil/atomic guard")}
 cond,ok:=ast.Unparen(first.Cond).(*ast.BinaryExpr);if !ok||cond.Op!=token.LOR{return fail("actual original short-circuit guard")}
 closed,e:=typedIROwnedV11AtomicFieldName(pkg.Info,cond.Y);if e!=nil{return nil,nil,e}
 ret,ok:=first.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)==0{return fail("actual original guard return")}
 id,ok:=ast.Unparen(ret.Results[len(ret.Results)-1]).(*ast.Ident);if !ok{return fail("actual original error identity")}
 root,ok:=pkg.Info.Uses[id].(*types.Var)
 if !ok||root.Pkg()!=owner.Obj().Pkg(){return fail("actual original owner error source")}
 matches:=0
 for _,pin:=range m.ErrorRoots{if root.Name()==pin.Variable{matches++}}
 if matches!=1||owner.Obj().Pkg().Scope().Lookup(root.Name())!=root{return fail("different actual explicitly selected source error root")}
 g,e:=typedIROwnedLifecycleAtomicGuardForArchiveSource(p,c,closed,root)
 return g,nil,e
}

func typedIROwnedV11ObserveFactorySource(p *IRProgram,entry *types.Func,selected *types.Named)(*typedIROwnedV11FactorySourceObservation,error){
 fail:=func(reason string)(*typedIROwnedV11FactorySourceObservation,error){return nil,fmt.Errorf("unproved actual archived factory alternative source: %s",reason)}
 if p==nil||entry==nil||selected==nil{return fail("actual selected factory and concrete child")}
 sig,ok:=entry.Type().(*types.Signature)
 if !ok||sig.Results().Len()!=2{return fail("actual original factory signature")}
 ifaceType:=sig.Results().At(0).Type();iface,ok:=ifaceType.Underlying().(*types.Interface)
 if !ok||!types.Implements(types.NewPointer(selected),iface){return fail("actual original factory interface")}
 selectedID,ok:=typedIROwnedLifecycleNominal(selected);if !ok{return fail("actual selected concrete child identity")}
 seen:=map[*types.Func]bool{entry:true};queue:=[]*types.Func{entry};alternatives:=map[string]*types.Named{}
 nodes:=map[*types.Func]typedIROwnedFactoryNode{}
 addType:=func(t types.Type)error{
  if tuple,ok:=t.(*types.Tuple);ok&&tuple.Len()>0{t=tuple.At(0).Type()}
  if t==nil{return nil}
  n,id,ok:=typedIROwnedFactoryConcrete(t);if !ok{return nil}
  if !types.Implements(types.NewPointer(n),iface)||p.packageIDs[n.Obj().Pkg()]==0{return fmt.Errorf("actual concrete factory return not checked selected interface")}
  if prev:=alternatives[id];prev!=nil&&prev!=n{return fmt.Errorf("different same-spelled actual alternate nominal")}
  alternatives[id]=n;return nil
 }
 for index:=0;index<len(queue);index++{
  if len(queue)>64{return fail("bounded exact source factory chain")}
  f:=queue[index];n,e:=typedIROwnedFactoryNodeFor(p,f);if e!=nil{return nil,e};nodes[f]=n
  var problem error
  ast.Inspect(n.decl.Body,func(node ast.Node)bool{
   if problem!=nil{return false}
   if _,closure:=node.(*ast.FuncLit);closure{return false}
   switch x:=node.(type){
   case *ast.ReturnStmt:
    if len(x.Results)>0{problem=addType(n.pkg.Info.TypeOf(x.Results[0]));if problem!=nil{return false}}
   case *ast.CallExpr:
    target,_:=typedIROwnedFactoryTarget(n.pkg.Info,x)
    if target==nil{return true}
    s,ok:=target.Type().(*types.Signature)
    if !ok||s.Results().Len()==0||!types.AssignableTo(s.Results().At(0).Type(),ifaceType){return true}
    if target.Origin()!=target||target.Pkg()==nil||p.packageIDs[target.Pkg()]==0{
     problem=fmt.Errorf("unqualified actual factory-like direct source call");return false
    }
    if !seen[target]{seen[target]=true;queue=append(queue,target)}
   }
   return true
  })
  if problem!=nil{return nil,problem}
 }
 if alternatives[selectedID]!=selected||len(alternatives)<2{return fail("missing actual selected and alternate concrete source returns")}
 alternates:=[]*types.Named{};names:=[]string{};for id:=range alternatives{names=append(names,id)};sort.Strings(names)
 for _,id:=range names{alternates=append(alternates,alternatives[id])}
 inventory,e:=typedIROwnedFactoryInventoryFor(p,entry,queue,alternates);if e!=nil{return nil,e}
 var gate *typedIROwnedFactoryRootGate;excludedValue:=""
 for _,f:=range queue{
  n:=nodes[f];s:=f.Type().(*types.Signature)
  if len(n.decl.Body.List)==0||s.Results().Len()!=2{continue}
  concrete,_,ok:=typedIROwnedFactoryConcrete(s.Results().At(0).Type());if !ok||concrete==selected{continue}
  g,ok:=n.decl.Body.List[0].(*ast.IfStmt);if !ok{continue}
  cmp,ok:=ast.Unparen(g.Cond).(*ast.BinaryExpr);if !ok||cmp.Op!=token.NEQ{continue}
  call,ok:=ast.Unparen(cmp.X).(*ast.CallExpr);if !ok{continue}
  target,sel:=typedIROwnedFactoryTarget(n.pkg.Info,call);if target==nil||sel==nil{continue}
  parameter:=-1
  for j:=0;j<s.Params().Len();j++{if typedIROwnedLifecycleLocal(n.pkg.Info,sel.X,s.Params().At(j)){parameter=j}}
  if parameter<0{continue}
  var obj types.Object
  switch v:=ast.Unparen(cmp.Y).(type){
  case *ast.Ident:obj=n.pkg.Info.Uses[v]
  case *ast.SelectorExpr:
   id,ok:=ast.Unparen(v.X).(*ast.Ident);if !ok{continue}
   imp,_:=n.pkg.Info.Uses[id].(*types.PkgName);obj=n.pkg.Info.Uses[v.Sel]
   if obj==nil||imp==nil||imp.Imported()!=obj.Pkg(){continue}
  }
  excluded,ok:=obj.(*types.Const);if !ok||excluded.Val().Kind()!=constant.Int{continue}
  actual,e:=typedIROwnedFactoryRootGateFor(p,f,target,parameter,excluded);if e!=nil{return nil,e}
  if gate!=nil{return fail("multiple actual alternate root class gates")}
  gate=actual;excludedValue=excluded.Val().ExactString()
 }
 if gate==nil||excludedValue==""{return fail("missing actual alternate root-class source guard")}
 return &typedIROwnedV11FactorySourceObservation{Operation:nodes[entry].row.ID,SelectedConcrete:selectedID,Inventory:inventory,
  RootGate:gate,ExcludedClassValue:excludedValue,RequiresActualRuntimeRootClass:true,RequiresActualCursorLifetime:true},nil
}

func typedIROwnedV11ObserveLifecycleSources(p *IRProgram,m typedIROwnedV11Manifest,q *typedIRInstanceGraph)(*typedIROwnedV11LifecycleSourceReport,error){
 fail:=func(reason string)(*typedIROwnedV11LifecycleSourceReport,error){return nil,fmt.Errorf("unproved actual archived parent lifecycle source observation: %s",reason)}
 if p==nil||q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.archiveCutObservation.program!=p||
 (!q.archiveCutObservation.entryOnly&&!typedIROwnedArchivedCombinedSourceScope(p,q))||q.expanded!=len(q.instances)||q.manualPlan!=nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent(){return fail("complete actual entry-only graph source identity")}
 if e:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);e!=nil{return nil,e}
 owner,e:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if e!=nil{return nil,e}
 child,e:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if e!=nil{return nil,e}
 actual:=map[string]*types.Func{}
 for j,inst:=range q.Instances(){
  if inst==nil||inst.ID!=IRInstanceID(j+1){return fail("different actual ordered source frame")}
  if inst.InitOwner{if e:=typedIROwnedArchivedCombinedSyntheticResourceSourceFence(p,q,inst);e!=nil{return nil,e};continue}
  id:=q.archiveCutObservation.seen[inst.ID]
  if id!=""{if inst.Origin==nil||actual[id]!=nil{return fail("duplicate actual selected source cut frame")};actual[id]=inst.Origin}
 }
 out:=&typedIROwnedV11LifecycleSourceReport{Schema:"go2rust-owned-archive-parent-lifecycle-source-observation/v1",Status:"source_observations_only_no_execution_or_omission_authority",ExpandedFrames:q.expanded,Operations:[]typedIROwnedV11LifecycleSourceObservation{}}
 if typedIROwnedArchivedCombinedSourceScope(p,q){out.Status="combined_source_observations_only_no_execution_or_omission_authority"}
 for _,spec:=range m.Adapters{
  if spec.Owner!="parent"||spec.Mode=="construct_owned_projected"{continue}
  row:=typedIROwnedV11LifecycleSourceObservation{Operation:spec.ID,Status:"unprobed_no_expanded_operation"}
  origin:=actual[spec.ID]
  if origin==nil{row.Detail="no actual reached entry-only proposed source cut";out.Operations=append(out.Operations,row);continue}
  now,decl,e:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if e!=nil{return nil,e}
  if now.ID!=spec.ID||now.ABISHA256!=spec.ABISHA256||decl==nil||decl.origin!=origin{return fail("different actual selected original source/ABI identity")}
  g,r,e:=typedIROwnedV11ActualAtomicSourceFor(p,m,owner,child,spec,origin)
  if e!=nil{row.Status="refused";row.Detail=e.Error()}else{row.Status="checked_source_only";row.Guard=g;row.Retire=r}
  if spec.Mode=="derive_interface"{
   f,e:=typedIROwnedV11ObserveFactorySource(p,origin,child)
   if e!=nil{
    row.Status="refused";if row.Detail!=""{row.Detail+="; "};row.Detail+=e.Error()
   }else{row.Factory=f}
  }
  out.Operations=append(out.Operations,row)
 }
 if e:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);e!=nil{return nil,e}
 return out,nil
}
