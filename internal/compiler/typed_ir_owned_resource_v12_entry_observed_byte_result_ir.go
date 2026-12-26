package compiler

// Actual disposable lowered entry CFG proof of the selected read's
// observed byte result. This joins the exact source tuple slots, direct
// method call references and readonly consumer/nil observations. It
// proves a bounded generated observer, not private source behavior,
// final hand terminal, startup effects or executable output.
import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)

type typedIROwnedV11ObservedByteIRSite struct{
 Caller string `json:"caller"`
 Instance IRInstanceID `json:"instance"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Source IRSpan `json:"source"`
 Discard bool `json:"discarded_result"`
 Loads int `json:"observed_local_loads"`
 NilTests int `json:"nil_tests"`
 ReadonlyCalls int `json:"readonly_consumer_calls"`
 ProjectedGeneratedTarget bool `json:"actual_projected_generated_bytes_target,omitempty"`
}
type typedIROwnedV11ObservedByteIRReport struct{
 Read string `json:"read"`
 Consumer string `json:"consumer"`
 Status string `json:"status"`
 Sites []typedIROwnedV11ObservedByteIRSite `json:"sites"`
}

func typedIROwnedV11ObservedByteResultIRFor(p *IRProgram,entry *typedIROwnedV11EntryIRReport,source *typedIROwnedObservedByteSource)(*typedIROwnedV11ObservedByteIRReport,error){
 fail:=func(reason string)(*typedIROwnedV11ObservedByteIRReport,error){return nil,fmt.Errorf("unproved actual entry-owned byte result IR: %s",reason)}
 if p==nil||entry==nil||entry.scratch==nil||entry.bindings==nil||
 entry.bindings.Program!=entry.scratch||source==nil||source.program!=p||len(source.Calls)==0||source.Read.origin==nil||source.Consumer.origin==nil{return fail("actual complete disposable entry CFG and source observer")}
 scratch,b:=entry.scratch,entry.bindings;q:=b.Graph
 if q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.expanded!=len(q.instances){return fail("actual complete source graph")}
 combined:=typedIROwnedArchivedCombinedIRScope(scratch,b,p)
 if combined{if entry.Status!="complete_combined_cfg_observation_not_execution"{return fail("actual complete combined CFG")}}else if !q.archiveCutObservation.entryOnly||entry.Status!="complete_entry_cfg_observation_not_execution"{return fail("actual complete entry-only CFG")}
 if combined{for _,f:=range scratch.Functions{if f!=nil&&f.InitOwner{if e:=typedIROwnedArchivedCombinedSyntheticResourceIRFence(scratch,b,p,f);e!=nil{return nil,e}}}}
 byteType:=types.NewSlice(types.Typ[types.Uint8])
 out:=&typedIROwnedV11ObservedByteIRReport{Read:source.Read.ID,Consumer:source.Consumer.ID,Status:"checked_entry_observed_owned_bytes_ir_only",Sites:[]typedIROwnedV11ObservedByteIRSite{}}
 if combined{out.Status="checked_combined_observed_owned_bytes_ir_only"}
 for _,site:=range source.Calls{
  if site.call==nil{return fail("actual physical source call")}
  var f *IRFunction
  for _,candidate:=range scratch.Functions{
   if candidate==nil||candidate.InitOwner||candidate.Closure!=0||candidate.Decl==nil||q.archiveCutObservation.seen[candidate.Instance]!=""{continue}
   if p.SpanNode(candidate.Decl).File==site.Call.Source.File&&candidate.Decl.Pos()<=site.call.Pos()&&site.call.End()<=candidate.Decl.End(){
    if f!=nil{return fail("unique actual caller instance")};f=candidate
   }
  }
  if f==nil{return fail("actual lowered generated caller")}
  decl,err:=typedIRDiagnosticDeclarationFor(p,f.File,f.Decl);if err!=nil{return nil,err}
  if decl.ID!=site.Owner{return fail("actual checked source caller identity")}
  ref,ok:=q.Resolve(f.Instance,site.call.Fun)
  if !ok||ref.Origin!=source.Read.origin||ref.DynamicInterface||ref.Instance==0{return fail("actual direct selected read source graph reference")}
  projectedGenerated:=false
  if combined{c:=q.archiveCutObservation.combinedStartup;if c.projected!=nil&&c.projected.Get!=nil&&source.Read.ID==c.projected.Get.Promoted&&c.getGuardIR!=nil&&c.getGuardIR.frame!=nil&&ref.Origin==c.projected.Get.promote.origin&&ref.Instance==c.getGuardIR.frame.Instance&&q.archiveCutObservation.seen[ref.Instance]==""{projectedGenerated=true}}
  if !projectedGenerated&&q.archiveCutObservation.seen[ref.Instance]!=source.Read.ID{return fail("actual direct original hand or exact projected generated read source graph reference")}
  if source.ProjectedReadGenerated!=projectedGenerated{return fail("same actual source observer projected-read credential at each generated caller")}
  var call IRInstr;var callBlock IRBlockID;callIndex:=-1
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRCall&&i.Span==site.Call.Source{if callIndex>=0{return fail("unique actual read call instruction")};call,callBlock,callIndex=i,block.ID,j}
  }}
  if callIndex<0||call.Callee==0||len(call.Results)!=2||!types.Identical(typedIRMethodSiteValueType(scratch,f,call.Results[0]),byteType)||
   !types.Identical(typedIRMethodSiteValueType(scratch,f,call.Results[1]),types.Universe.Lookup("error").Type()){return fail("actual original byte/error call result tuple")}
  producer,pb,pi,ok:=typedIRManualMethodValueProducer(f,call.Callee)
  if !ok||pb!=callBlock||pi>=callIndex||producer.Op!=IRMethodRef||producer.Instance!=ref.Instance||producer.Symbol==0||int(producer.Symbol)>=len(scratch.Symbols)||
   scratch.Symbols[producer.Symbol].Object!=source.Read.origin{return fail("actual immediate original method receiver producer")}
  fact:=typedIROwnedV11ObservedByteIRSite{Caller:site.Owner,Instance:f.Instance,Block:callBlock,Instruction:callIndex,Source:site.Call.Source,Discard:site.Discard,ProjectedGeneratedTarget:projectedGenerated}
  value:=call.Results[0]
  if value==0||int(value)>=len(f.Values){return fail("actual byte result value")}
  var slotSymbol IRSymbolID
  if !site.Discard{
   if site.slot==nil{return fail("actual source result slot")}
   for _,sym:=range f.Locals{if sym!=0&&int(sym)<len(scratch.Symbols)&&scratch.Symbols[sym].Object==site.slot{
    if slotSymbol!=0{return fail("duplicate actual local result slot")};slotSymbol=sym
   }}
   if slotSymbol==0||scratch.Symbols[slotSymbol].Global||scratch.Symbols[slotSymbol].External{return fail("actual fresh local byte slot")}
  }
  localPlace:=func(id IRPlaceID)bool{return id!=0&&int(id)<len(f.Places)&&f.Places[id].Kind==IRPlaceSymbol&&f.Places[id].Symbol==slotSymbol}
  useCount:=func(i IRInstr,v IRValueID)int{n:=0;for _,in:=range i.Inputs{if in==v{n++}};if i.Callee==v{n++};return n}
  forbiddenOther:=func(v IRValueID)bool{
   for _,place:=range f.Places[1:]{if place.Base==v||place.Index==v{return true}}
   for _,block:=range f.Blocks[1:]{for _,in:=range block.Term.Inputs{if in==v{return true}}}
   return false
  }
  if forbiddenOther(value){return fail("byte result used as place or terminator operand")}
  var store typedIRStaticCallablePosition;stored:=0
  loads:=map[IRValueID]typedIRStaticCallablePosition{}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if len(i.SelectCases)!=0{return fail("asynchronous select in actual observed byte frame")}
   n:=useCount(i,value)
   if n>0{
    if site.Discard||n!=1||i.Op!=IRStore||len(i.Places)!=1||!localPlace(i.Places[0])||len(i.Inputs)!=1{return fail("actual byte result alias/escape or discarded result use")}
    stored++;store=typedIRStaticCallablePosition{block.ID,j}
   }
   if site.Discard{continue}
   for _,place:=range i.Places{
    if !localPlace(place){continue}
    switch i.Op{
    case IRStore:if len(i.Inputs)!=1||i.Inputs[0]!=value{return fail("actual observed byte slot reassignment")}
    case IRLoad:
     if len(i.Results)!=1||!types.Identical(typedIRMethodSiteValueType(scratch,f,i.Results[0]),byteType){return fail("actual byte slot load")}
     if _,exists:=loads[i.Results[0]];exists{return fail("duplicate actual byte slot load")}
     loads[i.Results[0]]=typedIRStaticCallablePosition{block.ID,j}
    default:return fail("actual byte slot address or nonordinary observer")
    }
   }
  }}
  if site.Discard{
   if stored!=0||len(loads)!=0||len(site.Uses)!=0{return fail("discarded byte result must remain unobserved")}
   out.Sites=append(out.Sites,fact);continue
  }
  if stored!=1||len(loads)!=len(site.Uses)||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{callBlock,callIndex},store){return fail("actual single result store and source observer load census")}
  expected:=map[IRSpan]string{}
  for _,u:=range site.Uses{if expected[u.Region.Source]!=""{return fail("duplicate actual source observer region")};expected[u.Region.Source]=u.Kind}
  actual:=map[IRSpan]bool{}
  sourceCalls:=map[IRSpan]*ast.CallExpr{}
  ast.Inspect(f.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.FuncLit);ok{return false};if call,ok:=n.(*ast.CallExpr);ok{sourceCalls[p.SpanNode(call)]=call};return true})
  for loaded,load:=range loads{
   if forbiddenOther(loaded)||!typedIRStaticCallableDominates(f,store,load){return fail("actual byte load not dominated by selected result store or escapes place/return")}
   used:=0
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    n:=useCount(i,loaded);if n==0{continue};used+=n
    if n!=1||!typedIRStaticCallableDominates(f,load,typedIRStaticCallablePosition{block.ID,j})||actual[i.Span]{return fail("actual distinct dominated source observer consumption")}
    switch expected[i.Span]{
    case "nil_test":
     if i.Op!=IRIsNil||len(i.Inputs)!=1||i.Inputs[0]!=loaded||i.Token!=token.EQL&&i.Token!=token.NEQ{return fail("actual canonical nil observation")}
     fact.NilTests++
    case "direct_checked_readonly_consumer":
     call:=sourceCalls[i.Span];if call==nil||i.Op!=IRCall||i.Callee!=0||i.Instance==0||len(i.Inputs)!=1||i.Inputs[0]!=loaded{return fail("actual direct readonly consumer call")}
     target,ok:=q.Resolve(f.Instance,call.Fun);if !ok||target.Origin!=source.Consumer.origin||target.Instance!=i.Instance||target.DynamicInterface{return fail("actual selected readonly consumer identity")}
     fact.ReadonlyCalls++
    default:return fail("actual byte result has unsupported observer operation")
    }
    actual[i.Span]=true
   }}
   if used!=1{return fail("actual unique byte observation per load")}
   fact.Loads++
  }
  if len(actual)!=len(expected){return fail("missing actual checked source observer consumption")}
  out.Sites=append(out.Sites,fact)
 }
 return out,nil
}
