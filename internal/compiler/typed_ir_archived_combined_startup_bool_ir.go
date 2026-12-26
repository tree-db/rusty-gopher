package compiler

// Held narrowly scoped candidate. Actual checked startup source/object/hand
// observation is not an executable provider. This helper only rejoins one
// supplied complete combined source/IR registry to the exact selected
// call and its original stores; it is not installed in an emitter.
import (
 "fmt"
 "go/types"
 "reflect"
 "sort"
)

type typedIROwnedStartupBoolIRReceipt struct {
 Source typedIRArchivedOwnedStartupAdapterReceipt `json:"source_object_hand"`
 Caller IRInstanceID `json:"actual_startup_owner_instance"`
 Block IRBlockID `json:"call_block"`
 Instruction int `json:"call_instruction"`
 Span IRSpan `json:"call_span"`
 Callee IRInstanceID `json:"external_bodyless_instance"`
 Results []IRValueID `json:"actual_bool_results"`
 Stores []typedIROwnedStartupBoolIRStore `json:"actual_original_result_stores"`
}
type typedIROwnedStartupBoolIRStore struct {
 Global string `json:"checked_source_global_id"`
 Symbol IRSymbolID `json:"actual_global_symbol"`
 Block IRBlockID `json:"store_block"`
 Instruction, Operand int
 Span IRSpan `json:"store_span"`
}
type typedIROwnedStartupBoolIRSite struct {
 source *typedIRArchivedOwnedStartupAdapterBinding
 frame *IRFunction
 call IRInstr
 receipt typedIROwnedStartupBoolIRReceipt
}
type typedIROwnedStartupBoolIRPlan struct {
 source *IRProgram
 program *IRProgram
 bindings *typedIRInstanceBindings
 sourcePlan *typedIRArchivedOwnedStartupAdapterPlan
 sites []*typedIROwnedStartupBoolIRSite
 Receipts []typedIROwnedStartupBoolIRReceipt
}

func typedIROwnedStartupBoolIRFor(source *IRProgram,b *typedIRInstanceBindings,plan *typedIRArchivedOwnedStartupAdapterPlan)(*typedIROwnedStartupBoolIRPlan,error){
 fail:=func(detail string)(*typedIROwnedStartupBoolIRPlan,error){return nil,fmt.Errorf("unproved actual combined startup bool call/IR: %s",detail)}
 if source==nil||source.Compiler==nil||plan==nil||plan.program!=source||b==nil||b.Program==nil||b.Graph==nil||
  b.Graph.selectedSourceProgram!=source||b.Program.Compiler!=source.Compiler||b.Graph.expanded!=len(b.Graph.instances)||
  b.Graph.archiveCutObservation==nil||b.Graph.archiveCutObservation.entryOnly||b.Graph.archiveCutObservation.startup!=plan||
  len(b.Graph.archiveCutObservation.startupPending)!=0||len(b.Graph.archiveCutObservation.startupUses)!=len(plan.byOrigin)||
  len(plan.byOrigin)==0||len(plan.Receipts)!=len(plan.byOrigin){return fail("exact checked source plan and complete all-root combined registry")}
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 p,q:=b.Program,b.Graph
 if len(q.archiveCutObservation.startupSeen)!=len(plan.byOrigin){return fail("every selected startup external shell expanded exactly once")}
 out:=&typedIROwnedStartupBoolIRPlan{source:source,program:p,bindings:b,sourcePlan:plan}
 for _,row:=range plan.Receipts{
  var selected *typedIRArchivedOwnedStartupAdapterBinding
  for fn,x:=range plan.byOrigin{
   if x!=nil&&x.receipt.Source.BodylessID==row.Source.BodylessID{
    if selected!=nil||x.origin!=fn||!reflect.DeepEqual(x.receipt,row){return fail("unique retained exact source adapter row")}
    selected=x
   }
  }
  if selected==nil||selected.source==nil||selected.use==nil||selected.call==nil||selected.origin==nil||selected.origin.Origin()!=selected.origin||
   len(selected.call.Args)!=0||selected.call.Ellipsis.IsValid(){return fail("actual receiverless zero-arg source call")}
  if id,ok:=plan.checkUse(selected.origin,selected.use);!ok||id!=row.Source.BodylessID||b.Graph.archiveCutObservation.startupUses[selected.origin]!=id{return fail("actual selected checker operand")}
  sig,ok:=selected.origin.Type().(*types.Signature)
  count:=row.Source.ResultCount
  if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=0||typedIRParamLen(sig.TypeParams())!=0||
   count<1||count>2||sig.Results().Len()!=count||len(row.Source.GlobalIDs)!=count{
   return fail("exact checked bool result ABI")
  }
  for j:=0;j<count;j++{if !types.Identical(sig.Results().At(j).Type(),types.Typ[types.Bool]){return fail("canonical bool result")}}
  sourceSpan:=source.SpanNode(selected.call)
  if sourceSpan.File==0||int(sourceSpan.File)>=len(source.Files)||sourceSpan.Start!=row.Source.CallStart||sourceSpan.End!=row.Source.CallEnd||
   source.Files[sourceSpan.File].Path!=row.Source.RootGoFile{return fail("actual physical source call span")}
  var site *typedIROwnedStartupBoolIRSite
  for _,f:=range p.Functions{
   if f==nil||f.Instance==0{continue}
   inst:=q.Instance(f.Instance)
   if inst==nil||inst.Package==nil||inst.Package.Type==nil{return fail("actual function instance source")}
   // A selected bodyless function cannot be reached by an unrelated source
   // operand or converted into a function value. Every symbol/instance
   // reference to it must be this exact direct call.
   for _,block:=range f.Blocks[1:]{
    for j,i:=range block.Instrs{
     callee:=q.Instance(i.Instance)
     target:=callee!=nil&&callee.Origin==selected.origin
     targetSymbol:=i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==selected.origin
     if !target&&!targetSymbol{continue}
     if site!=nil||!target||!targetSymbol||!callee.External||callee.Decl!=selected.source.decl||callee.Decl==nil||callee.Decl.Body!=nil||callee.Manual!=nil||callee.LocalResource!=nil||
      !types.Identical(callee.Signature,sig)||len(callee.Args)!=0||f.Closure!=0||inst.External||
      inst.Package.Type!=selected.origin.Pkg()||f.InitOwner!=inst.InitOwner||i.Op!=IRCall||i.Span!=sourceSpan||
      i.Callee!=0||i.Receiver!=0||i.Closure!=0||i.DeclaringReceiver!=0||len(i.Inputs)!=0||len(i.Places)!=0||
      i.Type==0||int(i.Type)>=len(p.Types)||!typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,sig)||
      len(i.SelectCases)!=0||len(i.FieldPath)!=0||len(i.CompositeKeys)!=0||i.Spread||i.Ellipsis||len(i.Results)!=count{
      return fail("exact unique direct source-bound bool IRCall")
     }
     // Current source supplements support only original package InitOrder
     // initializer or an actual declared explicit init body.
     if row.Source.RootKind=="variable_initializer"{
      if !inst.InitOwner||q.Initializer(inst.Package.Type)!=inst.ID{return fail("exact original synthetic initializer owner")}
     }else if row.Source.RootKind=="explicit_init_function"{
      if inst.InitOwner||inst.Origin==nil||inst.Decl==nil||inst.Decl.Body==nil||inst.Origin.Name()!="init"||
       !(inst.Decl.Body.Pos()<selected.call.Pos()&&selected.call.End()<=inst.Decl.Body.End()){
       return fail("exact explicit init source owner")
      }
     }else{return fail("unsupported original startup root kind")}
     ref,ok:=q.Resolve(inst.ID,selected.call.Fun)
     if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=i.Instance||ref.Origin!=selected.origin||
      ref.DynamicInterface||ref.ReceiverMode!=typedIRNoReceiver||!types.Identical(ref.Signature,sig){
      return fail("exact checked direct source/IR callable descriptor")
     }
     if b.functions[i.Instance]!=i.Symbol||q.archiveCutObservation.startupSeen[i.Instance]!=row.Source.BodylessID{return fail("exact concrete expanded startup instance symbol")}
     seen:=map[IRValueID]bool{}
     for _,id:=range i.Results{
      if id==0||int(id)>=len(f.Values)||seen[id]{return fail("distinct actual bool output values")}
      seen[id]=true;t:=f.Values[id].Type
      if t==0||int(t)>=len(p.Types)||p.Types[t].Kind!=IRTypeBasic||p.Types[t].Basic!=types.Bool||
       !types.Identical(p.Types[t].Go,types.Typ[types.Bool]){return fail("actual bool result value types")}
     }
     receipt:=typedIROwnedStartupBoolIRReceipt{Source:row,Caller:f.Instance,Block:block.ID,Instruction:j,Span:i.Span,Callee:i.Instance,
      Results:append([]IRValueID(nil),i.Results...)}
     snap:=i;snap.Results=append([]IRValueID(nil),i.Results...)
     site=&typedIROwnedStartupBoolIRSite{source:selected,frame:f,call:snap,receipt:receipt}
    }
   }
  }
  if site==nil{return fail("selected source startup call has not reached actual IR")}
  // Bind each direct call output to its single original actual global
  // store in the same block, preserving original result evaluation/
  // assignment order. No synthetic global store or startup reorder.
  f:=site.frame;receipt:=&site.receipt
  if receipt.Block==0||int(receipt.Block)>=len(f.Blocks)||f.Blocks[receipt.Block].ID!=receipt.Block{return fail("actual call block")}
  stores:=make([]typedIROwnedStartupBoolIRStore,count)
  occurrences:=make([]int,count)
  for _,place:=range f.Places[1:]{for _,id:=range receipt.Results{if place.Base==id||place.Index==id{return fail("bool result used by projected place")}}}
  for _,block:=range f.Blocks[1:]{
   for j,i:=range block.Instrs{
    if len(i.SelectCases)!=0{return fail("startup bool owner has unsupported select operands")}
    for k,id:=range receipt.Results{
     for n,input:=range i.Inputs{
      if input!=id{continue};occurrences[k]++
      if i.Op!=IRStore||block.ID!=receipt.Block||j<=receipt.Instruction||len(i.Places)!=len(i.Inputs)||
       i.Places[n]==0||int(i.Places[n])>=len(f.Places){return fail("bool outputs only feed original direct stores")}
      place:=f.Places[i.Places[n]]
      if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Parent!=0||place.Type!=f.Values[id].Type{return fail("exact original global place")}
      sym:=p.Symbols[place.Symbol];v,ok:=sym.Object.(*types.Var)
      if !ok||v.Pkg()!=selected.origin.Pkg()||v.Parent()!=v.Pkg().Scope()||!sym.Global||sym.External||
       row.Source.GlobalIDs[k]!=typedIRArchiveDiagnosticGlobalID(v){return fail("exact original result global identity")}
      stores[k]=typedIROwnedStartupBoolIRStore{Global:row.Source.GlobalIDs[k],Symbol:place.Symbol,Block:block.ID,Instruction:j,Operand:n,Span:i.Span}
     }
     if i.Callee==id{return fail("bool result used as callable")}
     for _,res:=range i.Results{if res==id&&(block.ID!=receipt.Block||j!=receipt.Instruction){return fail("redefined actual bool result")}}
    }
   }
   for _,input:=range block.Term.Inputs{for _,id:=range receipt.Results{if input==id{return fail("bool result escapes original stores")}}}
  }
  for k,x:=range stores{
   if occurrences[k]!=1||x.Symbol==0{return fail("single original global assignment per bool result")}
   if k>0&&(stores[k-1].Instruction>x.Instruction||stores[k-1].Instruction==x.Instruction&&stores[k-1].Operand>=x.Operand){return fail("original ordered bool result stores")}
  }
  receipt.Stores=stores
  out.sites=append(out.sites,site);out.Receipts=append(out.Receipts,*receipt)
 }
 sort.Slice(out.Receipts,func(i,j int)bool{a,c:=out.Receipts[i].Source.Source,out.Receipts[j].Source.Source;if a.NativePackageIndex!=c.NativePackageIndex{return a.NativePackageIndex<c.NativePackageIndex};return a.RootOrdinal<c.RootOrdinal})
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 return out,nil
}

// Fragment only; a future final runnable descriptor must independently
// prove complete all-root effects, exact module path/digest and source
// initialization execution order before invoking it. Not an emitter hook.
func typedIROwnedStartupBoolIRFragment(e irRustEmitter,plan *typedIROwnedStartupBoolIRPlan,block IRBlockID,index int,handModule,handFile string,handRaw []byte)(string,error){
 if plan==nil||plan.program!=e.p||e.fn==nil||!typedIROwnedLifecycleRustIdent(handModule){return "",fmt.Errorf("missing exact startup bool renderer binding")}
 for _,site:=range plan.sites{
  r:=site.receipt
  if site.frame!=e.fn||r.Block!=block||r.Instruction!=index{continue}
  if block==0||int(block)>=len(e.fn.Blocks)||index<0||index>=len(e.fn.Blocks[block].Instrs)||
   !reflect.DeepEqual(site.call,e.fn.Blocks[block].Instrs[index])||!typedIROwnedLifecycleRustIdent(r.Source.Hand.RustSymbol)||handFile!=r.Source.Hand.RustFile||
   typedIRManualDigest(handRaw)!=r.Source.Hand.RustSHA256{
   return "",fmt.Errorf("changed actual startup bool call instruction")
  }
  call:="crate::"+handModule+"::"+r.Source.Hand.RustSymbol+"()"
  if len(site.call.Results)==1{return e.value(site.call.Results[0])+" = "+call+";\n",nil}
  if len(site.call.Results)!=2{return "",fmt.Errorf("unsupported actual startup bool result arity")}
  names:=[]string{"startup_result_0","startup_result_1"}
  code:="{ let "+irTuple(names)+" = "+call+";\n"
  for i,id:=range site.call.Results{code+=e.value(id)+" = "+names[i]+";\n"}
  return code+"}\n",nil
 }
 return "",fmt.Errorf("actual startup bool call not selected by exact retained source/IR binding")
}
