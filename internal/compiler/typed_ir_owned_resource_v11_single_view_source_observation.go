package compiler

// Diagnostic-only single-result resource-view source observation of actual
// expanded entry-only graph frames. Startup remains separately unresolved.
// Pair selected view operations and retained generated forward/copy methods
// by actual checked direct source calls, never package/function spellings.
import (
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedV11SingleViewObservation struct{
 View string `json:"view"`
 Forward string `json:"forward,omitempty"`
 Copy string `json:"copy,omitempty"`
 Status string `json:"status"`
 Detail string `json:"detail,omitempty"`
 Factories []string `json:"factories,omitempty"`
 Proof *typedIROwnedSingleViewSource `json:"source_proof,omitempty"`
}
type typedIROwnedV11SingleViewSourceReport struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 ExpandedFrames int `json:"expanded_entry_only_frames"`
 ExpandedCombinedFrames int `json:"expanded_combined_frames,omitempty"`
 Observations []typedIROwnedV11SingleViewObservation `json:"observations"`
}
func typedIROwnedV11ObserveSingleViewSources(p *IRProgram,m typedIROwnedV11Manifest,q *typedIRInstanceGraph)(*typedIROwnedV11SingleViewSourceReport,error){
 return typedIROwnedV11ObserveSingleViewSourcesScope(p,m,q,false)
}

// Actual combined diagnostic graph includes the complete selected startup/root
// roster and the same checked source/derived method selection. It is still not
// an executable disposition or runtime provider proof.
func typedIROwnedV11ObserveCombinedSingleViewSources(p *IRProgram,m typedIROwnedV11Manifest,q *typedIRInstanceGraph)(*typedIROwnedV11SingleViewSourceReport,error){
 return typedIROwnedV11ObserveSingleViewSourcesScope(p,m,q,true)
}
func typedIROwnedV11ObserveSingleViewSourcesScope(p *IRProgram,m typedIROwnedV11Manifest,q *typedIRInstanceGraph,combined bool)(*typedIROwnedV11SingleViewSourceReport,error){
 fail:=func(reason string)(*typedIROwnedV11SingleViewSourceReport,error){return nil,fmt.Errorf("unproved actual archived single-view source observation: %s",reason)}
 if combined{
  if !typedIROwnedArchivedCombinedSourceScope(p,q){return fail("exact actual combined startup/source graph required")}
 }else if p==nil||q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.archiveCutObservation.program!=p||!q.archiveCutObservation.entryOnly||q.expanded!=len(q.instances)||
 q.manualPlan!=nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent(){return fail("exact entry-only observation graph source authority")}
 if p==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent(){return fail("exact checked source archive intent")}
 if e:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);e!=nil{return nil,e}
 owner,e:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if e!=nil{return nil,e}
 child,e:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if e!=nil{return nil,e}
 type checked struct{spec typedIROwnedV11AdapterSpec;row *typedIRDiagnosticDeclaration}
 var factories,views,generated []checked
 for _,spec:=range m.Adapters{
  now,row,e:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if e!=nil{return nil,e}
  if row==nil||row.origin==nil||now.ID!=spec.ID||now.ABISHA256!=spec.ABISHA256{return fail("different actual selected operation source/ABI")}
  item:=checked{spec,row}
  switch spec.Mode{
  case "derive_interface":factories=append(factories,item)
  case "read_view_single":views=append(views,item)
  case "generated_method":generated=append(generated,item)
  }
 }
 if len(factories)==0||len(views)==0||len(generated)==0{return fail("actual selected factory/view/generated inventory")}
 sort.Slice(factories,func(i,j int)bool{return factories[i].row.ID<factories[j].row.ID})
 var ifaceType types.Type;var iface *types.Interface;factoryIDs:=[]string{}
 for _,item:=range factories{
  sig,ok:=item.row.origin.Type().(*types.Signature)
  if !ok||sig.Results().Len()!=2{return fail("actual selected factory interface")}
  t:=sig.Results().At(0).Type()
  if ifaceType==nil{ifaceType=t;iface,_=t.Underlying().(*types.Interface)}else if !types.Identical(t,ifaceType){return fail("different actual selected factory result interfaces")}
  factoryIDs=append(factoryIDs,item.row.ID)
 }
 if iface==nil||!types.Implements(types.NewPointer(child),iface){return fail("actual selected child method set")}
 methodSet:=types.NewMethodSet(types.NewPointer(child))
 dynamic:=map[*types.Func]*types.Func{}
 for j:=0;j<iface.NumMethods();j++{
  im:=iface.Method(j);s:=methodSet.Lookup(im.Pkg(),im.Name())
  if s==nil||len(s.Index())!=1{return fail("actual direct child interface method set")}
  f,ok:=s.Obj().(*types.Func);if !ok{return fail("actual checked child method")}
  dynamic[f]=im
 }
 instances:=q.Instances()
 if q.expanded<0||q.expanded>len(instances){return fail("different actual expanded entry-only frame count")}
 frames:=map[*types.Func]*typedIRInstance{};orderedFrames:=[]*typedIRInstance{}
 for j:=0;j<q.expanded;j++{
  x:=instances[j]
  if x==nil||x.ID!=IRInstanceID(j+1){return fail("different ordered entry-only frame roster")}
  if x.InitOwner{
   if !combined{return fail("actual startup leaked into entry-only source observation")}
   if e:=typedIROwnedArchivedCombinedSyntheticResourceSourceFence(p,q,x);e!=nil{return nil,e};continue
  }
  if x.External||x.Decl==nil||x.Origin==nil||q.archiveCutObservation.seen[x.ID]!=""{continue}
  if x.Package==nil||x.Package.Info==nil||x.Origin.Origin()!=x.Origin||frames[x.Origin]!=nil||len(x.Args)!=0{continue}
  frames[x.Origin]=x;orderedFrames=append(orderedFrames,x)
 }
 out:=&typedIROwnedV11SingleViewSourceReport{Schema:"go2rust-owned-archive-single-view-source-observation/v1",Status:"source_observations_only_no_execution_or_omission_authority",ExpandedFrames:q.expanded,Observations:[]typedIROwnedV11SingleViewObservation{}}
 if combined{out.Schema="go2rust-owned-archive-single-view-combined-source-observation/v1";out.Status="combined_source_observations_only_no_execution_or_omission_authority";out.ExpandedFrames=0;out.ExpandedCombinedFrames=q.expanded}
 sort.Slice(views,func(i,j int)bool{return views[i].row.ID<views[j].row.ID})
 for _,view:=range views{
  row:=typedIROwnedV11SingleViewObservation{View:view.row.ID,Factories:append([]string{},factoryIDs...),Status:"refused"}
  var forward,copy *typedIRDiagnosticDeclaration
  for _,candidate:=range generated{
   f:=candidate.row.origin
   if dynamic[f]==nil{continue}
   pkg,_,decl,e:=typedIROwnedLifecycleSource(p,f);if e!=nil{return nil,e}
   sig,ok:=f.Type().(*types.Signature);if !ok||sig.Recv()==nil||sig.Results().Len()!=1{continue}
   count:=0
   ast.Inspect(decl.Body,func(n ast.Node)bool{
    sel,ok:=n.(*ast.SelectorExpr);if !ok{return true}
    if s:=pkg.Info.Selections[sel];s!=nil&&s.Kind()==types.MethodVal&&s.Obj()==view.row.origin&&len(s.Index())==1{count++}
    return true
   })
   if count==0{continue}
   if count!=1{return fail("ambiguous actual generated internal view use")}
   switch sig.Params().Len(){
   case 0:if forward!=nil{return fail("ambiguous actual generated direct forward")};forward=candidate.row
   case 1:if copy!=nil{return fail("ambiguous actual generated copy")};copy=candidate.row
   default:return fail("unsupported actual generated view delegate signature")
   }
  }
  if forward==nil||copy==nil{row.Detail="missing actual generated forward/copy pair";out.Observations=append(out.Observations,row);continue}
  row.Forward=forward.ID;row.Copy=copy.ID
  targets:=map[*types.Func]bool{forward.origin:true,copy.origin:true,dynamic[forward.origin]:true,dynamic[copy.origin]:true}
  var consumer *types.Func;observerSet:=map[*types.Func]bool{};var problem string
  for _,x:=range orderedFrames{
   fn:=x.Origin
   if fn==forward.origin||fn==copy.origin||fn==view.row.origin{continue}
   info:=x.Package.Info;_,file,decl,e:=typedIROwnedLifecycleSource(p,fn)
   if e!=nil{
    if fn.Name()=="main"{_,file,decl,e=typedIROwnedLifecycleSourceForMainObservation(p,fn)}
    if e!=nil{continue}
   }
   if decl!=x.Decl{problem="different actual expanded observer declaration";break}
   parents:=typedIRDiagnosticParents(p.Files[file].AST)
   climb:=func(n ast.Node)ast.Node{for{q,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||q.X!=n{return n};n=q}}
   ast.Inspect(decl.Body,func(n ast.Node)bool{
    if problem!=""{return false}
    sel,ok:=n.(*ast.SelectorExpr);if !ok{return true}
    selInfo:=info.Selections[sel];if selInfo==nil{return true}
    target,ok:=selInfo.Obj().(*types.Func);if !ok||!targets[target]{return true}
    obs:=climb(sel);call,ok:=parents.parent[obs].(*ast.CallExpr)
    if !ok||call.Fun!=obs{problem="actual reached observer view method not immediately invoked";return false}
    arg:=climb(call);read,ok:=parents.parent[arg].(*ast.CallExpr)
    if !ok||len(read.Args)!=1||read.Args[0]!=arg{problem="actual reached observer view not immediate single readonly consumer";return false}
    var f *types.Func
    switch callee:=ast.Unparen(read.Fun).(type){
    case *ast.Ident:f,_=info.Uses[callee].(*types.Func)
    case *ast.SelectorExpr:
     if info.Selections[callee]!=nil{problem="actual readonly consumer not direct function";return false}
     id,ok:=ast.Unparen(callee.X).(*ast.Ident);if !ok{problem="actual readonly consumer package qualifier";return false}
     imp,_:=info.Uses[id].(*types.PkgName);f,_=info.Uses[callee.Sel].(*types.Func)
     if imp==nil||f==nil||imp.Imported()!=f.Pkg(){problem="different actual readonly consumer package";return false}
    }
    if f==nil||frames[f]==nil||consumer!=nil&&consumer!=f{problem="actual reached unique direct readonly consumer not expanded";return false}
    consumer=f;observerSet[fn]=true;return true
   })
   if problem!=""{break}
  }
  if problem!=""{row.Detail=problem;out.Observations=append(out.Observations,row);continue}
  if consumer==nil||len(observerSet)==0{
   row.Status="unprobed_no_expanded_observer";row.Detail="no actual expanded entry-only caller site for this source pair; no execution or omission grant";if combined{row.Detail="no actual expanded combined caller/startup source site for this pair; no execution or omission grant"};out.Observations=append(out.Observations,row);continue
  }
  // Preserve actual checked observers by exact origins. The core rechecks
  // every selected source occurrence outside these observers and retains it
  // unresolved. The first canonical factory is only an interface source
  // witness; all factory rows remain separately verified/ungranted.
  observers:=[]*types.Func{};for fn:=range observerSet{observers=append(observers,fn)}
  proof,e:=typedIROwnedArchivedSingleViewSourceFor(p,owner,child,factories[0].row.origin,view.row.origin,forward.origin,copy.origin,consumer,factories[0].spec.ABISHA256,observers)
  if e!=nil{row.Detail=e.Error()}else{row.Status="checked_source_only";row.Proof=proof}
  out.Observations=append(out.Observations,row)
 }
 if e:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);e!=nil{return nil,e}
 if combined&&!typedIROwnedArchivedCombinedSourceScope(p,q){return fail("different final combined source graph after proof")}
 return out,nil
}
