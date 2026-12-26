package compiler

// Actual physical global slots and original initializer stores from the
// same complete combined graph and lowered IR. No zero/default value
// fabrication, no omitted-root grant, no runtime state is installed.
import (
 "fmt"
 "go/types"
 "sort"
)

type typedIROwnedArchivedCombinedGlobalObservation struct{
 Status string `json:"status"`
 Slots *typedIROwnedArchiveLibraryGlobalPlan `json:"actual_combined_slots"`
 Stores []typedIROwnedArchivedRetainedStartupStore `json:"actual_original_initializer_stores"`
 MissingRootSlots []string `json:"global_slots_missing_selected_original_initializer"`
 Failure string `json:"failure,omitempty"`
}

func typedIROwnedArchivedCombinedGlobals(p *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport)(*typedIROwnedArchivedCombinedGlobalObservation,error){
 fail:=func(reason string)(*typedIROwnedArchivedCombinedGlobalObservation,error){return nil,fmt.Errorf("unproved actual combined original global/initializer IR: %s",reason)}
 if p==nil||dynamic==nil||dynamic.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||dynamic.IR==nil||
 dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||
 typedIROwnedArchivedCombinedIRPlanner(dynamic.IR.scratch,dynamic.IR.bindings,p)!=dynamic.planner||dynamic.planner==nil{
  return fail("actual complete combined dynamic/IR source binding")
 }
 scratch,b:=dynamic.IR.scratch,dynamic.IR.bindings;q:=b.Graph;cut:=q.archiveCutObservation;selected:=cut.retainedStartup
 slots,e:=typedIROwnedArchivedEntryGlobalSlots(p,scratch,b,nil);if e!=nil{return nil,e}
 out:=&typedIROwnedArchivedCombinedGlobalObservation{Status:"refused",Slots:slots,Stores:[]typedIROwnedArchivedRetainedStartupStore{},MissingRootSlots:[]string{}}
 refuse:=func(reason string)(*typedIROwnedArchivedCombinedGlobalObservation,error){out.Failure=reason;return out,nil}
 stores:=map[string]typedIROwnedArchivedRetainedStartupStore{}
 for _,row:=range selected.Rows{
  if row.initializer==nil{continue}
  init,pkg:=row.initializer,row.pkg
  if pkg==nil||pkg.Type==nil||pkg.Info==nil{return refuse("actual selected original initializer source package")}
  keep,e:=cut.checkedProjectedInitializer(pkg,row.Request.Ordinal,init);if e!=nil{return nil,e};if !keep{return refuse("exact retained root pointer selection")}
  id:=q.Initializer(pkg.Type);sym:=b.functions[id];f:=scratch.Function(sym)
  if id==0||sym==0||f==nil||!f.InitOwner||f.Instance!=id{return refuse("actual selected synthetic initializer owner")}
  span:=p.SpanNode(init.Rhs)
  expected:=map[*types.Var]bool{}
  for _,v:=range init.Lhs{if v==nil{return refuse("actual original initializer lhs")};if v.Name()!="_"{if expected[v]{return refuse("duplicate checked initializer LHS")};expected[v]=true}}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRStore||i.Span!=span{continue}
   if len(i.Places)!=len(i.Inputs){return refuse("actual initializer assignment operand roster")}
   for _,id:=range i.Places{
    if id==0||int(id)>=len(f.Places){return refuse("actual initializer store place")}
    place:=f.Places[id];if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(scratch.Symbols){continue}
    sym:=scratch.Symbols[place.Symbol];if !sym.Global{continue}
    v,_:=sym.Object.(*types.Var)
    if v==nil||!expected[v]||sym.External||sym.Package!=p.packageIDs[pkg.Type]||sym.Type!=place.Type{return refuse("different actual initializer destination global")}
    global:=typedIRArchiveDiagnosticGlobalID(v);if global==""||stores[global].Symbol!=0{return refuse("unique actual source global initializer store")}
    receipt:=typedIROwnedArchivedRetainedStartupStore{row.Request.Owner,row.Request.Ordinal,global,span,f.Instance,block.ID,j,place.Symbol}
    stores[global]=receipt;out.Stores=append(out.Stores,receipt)
    delete(expected,v)
   }
  }}
  if len(expected)!=0{return refuse("actual selected original initializer stores incomplete")}
 }
 // Rejoin actual used global slots to selected original initializer
 // stores. A missing initializer cannot be replaced by default zero.
 // A source-declared zero global without InitOrder is a distinct row;
 // any later writes/effects must still be considered by the final proof.
 slotIDs:=map[string]bool{}
 for _,row:=range slots.Rows{
  if slotIDs[row.Source.ID]{return refuse("duplicate actual combined source global slot")};slotIDs[row.Source.ID]=true
  if row.Startup==nil{continue}
  matched,ok:=stores[row.Source.ID]
  if !ok||matched.Symbol!=row.Symbol||matched.Owner!=row.Startup.Owner||matched.Ordinal!=row.Startup.Index{
   out.MissingRootSlots=append(out.MissingRootSlots,row.Source.ID)
  }
 }
 for id:=range stores{if !slotIDs[id]{return refuse("actual original initializer store is absent from combined global slot census")}}
 sort.Strings(out.MissingRootSlots)
 sort.SliceStable(out.Stores,func(i,j int)bool{a,b:=out.Stores[i],out.Stores[j];if a.Instance!=b.Instance{return a.Instance<b.Instance};if a.Block!=b.Block{return a.Block<b.Block};return a.Instruction<b.Instruction})
 if len(out.MissingRootSlots)!=0{return refuse("actual combined global slots still require original retained initializer roots")}
 if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 out.Status="checked_actual_combined_global_and_original_initializer_store_ir_no_execution_authority"
 return out,nil
}
