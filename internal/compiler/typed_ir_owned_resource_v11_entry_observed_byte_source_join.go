package compiler

// Join the byte-result source observer to an actual complete entry-only
// common graph observation, never to arbitrary fixture names or a claimed
// final executable graph. The whole startup graph remains independent.
import(
 "fmt"
 "go/ast"
 "go/types"
)

func typedIROwnedV11ObserveOwnedByteSources(p *IRProgram,m typedIROwnedV11Manifest,q *typedIRInstanceGraph)([]*typedIROwnedObservedByteSource,error){
 if p==nil||q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.archiveCutObservation.program!=p||
 (!q.archiveCutObservation.entryOnly&&!typedIROwnedArchivedCombinedSourceScope(p,q))||q.manualPlan!=nil||q.expanded!=len(q.instances){
  return nil,fmt.Errorf("missing actual complete nonemitting entry-only graph for owned-byte source observation")
 }
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 byteType:=types.NewSlice(types.Typ[types.Uint8])
 seen:=map[*ast.FuncDecl]bool{}
 frames:=[]*ast.FuncDecl{}
 var consumer *types.Func
 for _,x:=range q.Instances(){
  if x==nil{return nil,fmt.Errorf("different actual source graph frame")}
  if x.InitOwner{if e:=typedIROwnedArchivedCombinedSyntheticResourceSourceFence(p,q,x);e!=nil{return nil,e};continue}
  if x.External||q.archiveCutObservation.seen[x.ID]!=""{continue}
  if x.Decl==nil||x.Origin==nil||x.Signature==nil||len(x.Args)!=0||x.Decl.Body==nil{
   return nil,fmt.Errorf("unsupported actual concrete/generic entry-only source observer frame")
  }
  if !seen[x.Decl]{seen[x.Decl]=true;frames=append(frames,x.Decl)}
  sig:=x.Signature
  if sig.Recv()==nil&&!sig.Variadic()&&sig.Params().Len()==1&&sig.Results().Len()==1&&
  types.Identical(sig.Params().At(0).Type(),byteType)&&types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){
   if consumer!=nil&&consumer!=x.Origin{return nil,fmt.Errorf("multiple actual reached same-shape readonly byte consumers")}
   consumer=x.Origin
  }
 }
 if consumer==nil||len(frames)==0{return nil,fmt.Errorf("missing actual reached readonly byte consumer/source frame roster")}
 out:=[]*typedIROwnedObservedByteSource{}
 var get *typedIRArchivedProjectedGetPlan
 if typedIROwnedArchivedCombinedSourceScope(p,q){c:=q.archiveCutObservation.combinedStartup;if c.projected!=nil{get=c.projected.Get}}
 projectedReadSeen:=false
 for _,row:=range m.Adapters{
  if row.Mode!="read_owned_observed"{continue}
  _,source,err:=typedIROwnedV11CheckedOperation(p,owner,child,row);if err!=nil{return nil,err}
  if source==nil||source.origin==nil{return nil,fmt.Errorf("missing actual selected byte source declaration")}
  var positive *typedIRArchivedProjectedGetPlan
  if get!=nil&&get.promote!=nil&&source.origin==get.promote.origin{
   ids:=q.byOrigin[source.origin];if projectedReadSeen||source.ID!=get.Promoted||len(ids)!=1||q.archiveCutObservation.seen[ids[0]]!=""{return nil,fmt.Errorf("different actual generated owned-byte read graph instance")}
   x:=q.Instance(ids[0]);if x==nil||x.External||x.Origin!=source.origin||x.Decl!=get.promote.decl||!seen[x.Decl]{return nil,fmt.Errorf("missing actual generated read in complete source frame roster")}
   positive=get;projectedReadSeen=true
  }
  proof,err:=typedIROwnedObservedByteResultSourceScoped(p,source.origin,consumer,frames,positive)
  if err!=nil{return nil,err}
  used:=false
  for _,call:=range proof.Calls{for _,use:=range call.Uses{if use.Kind=="direct_checked_readonly_consumer"{used=true}}}
  if !used{return nil,fmt.Errorf("selected readonly consumer has no actual source use of this owned byte result")}
  out=append(out,proof)
 }
 if get!=nil&&!projectedReadSeen{return nil,fmt.Errorf("missing exact original promoted owned-byte read observation")}
 if len(out)==0{return nil,fmt.Errorf("missing actual selected observer-owned byte result contract")}
 return out,nil
}
