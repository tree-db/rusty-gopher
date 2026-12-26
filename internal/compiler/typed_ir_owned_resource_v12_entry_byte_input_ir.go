package compiler

// Actual disposable entry CFG rejoin of the source-observed fresh
// byte inputs and the ordinary helper's two retained byte formals.
// This checks actual evaluation/result producers and forwarding storage,
// not an original hand body, runtime alias/effect, or terminal grant.
import(
 "fmt"
 "go/ast"
 "go/types"
)

type typedIROwnedV11ByteInputIRArg struct{
 Parameter int `json:"parameter"`
 Value IRValueID `json:"value"`
 Producer IROp `json:"producer"`
 ProducerBlock IRBlockID `json:"producer_block"`
 ProducerInstruction int `json:"producer_instruction"`
 Source IRSpan `json:"source"`
 Kind string `json:"kind"`
}
type typedIROwnedV11ByteInputIRSite struct{
 Caller string `json:"caller"`
 Target string `json:"target"`
 Instance IRInstanceID `json:"instance"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Source IRSpan `json:"source"`
 Arguments []typedIROwnedV11ByteInputIRArg `json:"arguments"`
 ProjectedGeneratedTarget bool `json:"actual_projected_generated_target,omitempty"`
}
type typedIROwnedV11ByteInputIRReport struct{
 Status string `json:"status"`
 Sites []typedIROwnedV11ByteInputIRSite `json:"sites"`
 ForwardedCallerSites []typedIROwnedV11ByteInputIRSite `json:"forwarded_caller_sites"`
 Unobserved []string `json:"unobserved_selected_input_operations"`
}

func typedIROwnedV11ByteInputIRFor(p *IRProgram,entry *typedIROwnedV11EntryIRReport,source *typedIROwnedV11ByteInputSourceReport)(*typedIROwnedV11ByteInputIRReport,error){
 fail:=func(reason string)(*typedIROwnedV11ByteInputIRReport,error){return nil,fmt.Errorf("unproved actual disposable entry byte input IR: %s",reason)}
 if p==nil||entry==nil||entry.scratch==nil||entry.bindings==nil||
 entry.bindings.Program!=entry.scratch||source==nil||len(source.Sites)==0{return fail("actual complete lowered entry graph and source input observation")}
 scratch,q:=entry.scratch,entry.bindings.Graph
 if q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.expanded!=len(q.instances){return fail("actual complete source graph")}
 combined:=typedIROwnedArchivedCombinedIRScope(scratch,entry.bindings,p)
 if combined{if entry.Status!="complete_combined_cfg_observation_not_execution"{return fail("actual complete combined CFG")}}else if !q.archiveCutObservation.entryOnly||entry.Status!="complete_entry_cfg_observation_not_execution"{return fail("actual complete entry-only CFG")}
 if combined{for _,f:=range scratch.Functions{if f!=nil&&f.InitOwner{if e:=typedIROwnedArchivedCombinedSyntheticResourceIRFence(scratch,entry.bindings,p,f);e!=nil{return nil,e}}}}
 byteType:=types.NewSlice(types.Typ[types.Uint8])
 out:=&typedIROwnedV11ByteInputIRReport{Status:"checked_entry_byte_input_ir_only",Sites:[]typedIROwnedV11ByteInputIRSite{},ForwardedCallerSites:[]typedIROwnedV11ByteInputIRSite{},Unobserved:append([]string{},source.Unobserved...)}
 if combined{out.Status="checked_combined_byte_input_ir_only"}
 type argSpec struct{parameter int;kind string;span IRSpan;formal int}
 type callSpec struct{caller,target,file,sha string;span IRSpan;args []argSpec;forwardCaller bool}
 rows:=[]callSpec{}
 for _,site:=range source.Sites{
  row:=callSpec{caller:site.Caller,target:site.Declaration,file:site.GoFile,sha:site.GoSHA256,span:site.Call,args:[]argSpec{}}
  for j,a:=range site.Arguments{
   formal:=-1
   if a.Kind=="forwarded_exact_helper_formal_candidate"{
    if source.ForwardedBounds==nil||source.ForwardedBounds.Helper.ID!=site.Caller||!source.ForwardedBounds.SourceFreshAndSoleForwardingOnly{return fail("actual checked retained source helper")}
    matched:=false
    for _,factory:=range source.ForwardedBounds.Factories{
     if factory.Call==site.Call&&factory.Target.ID==site.Declaration&&j<len(factory.Arguments){
      if factory.Arguments[j].Span!=a.Span||matched{return fail("different actual helper formal source span")}
      formal=factory.Arguments[j].Parameter;matched=true
     }
    }
    if !matched{return fail("missing exact forwarded factory formal")}
   }
   row.args=append(row.args,argSpec{a.Parameter,a.Kind,a.Span,formal})
  }
  rows=append(rows,row)
 }
 if source.ForwardedBounds!=nil{
  for _,site:=range source.ForwardedBounds.Callers{
   row:=callSpec{caller:site.Caller,target:source.ForwardedBounds.Helper.ID,file:site.File,sha:site.GoSHA256,span:site.Call,args:[]argSpec{},forwardCaller:true}
   for _,a:=range site.Arguments{row.args=append(row.args,argSpec{a.Parameter,a.Kind,a.Span,-1})}
   rows=append(rows,row)
  }
 }
 for _,row:=range rows{
  if len(row.args)==0{return fail("missing actual observed byte argument roster")}
  var f *IRFunction
  var sourceCall *ast.CallExpr
  matches:=0
  for _,candidate:=range scratch.Functions{
   if candidate==nil||candidate.InitOwner||candidate.Closure!=0||candidate.Decl==nil||q.archiveCutObservation.seen[candidate.Instance]!=""||candidate.File!=row.span.File{continue}
   decl,e:=typedIRDiagnosticDeclarationFor(p,candidate.File,candidate.Decl);if e!=nil{return nil,e}
   if decl.ID!=row.caller{continue}
   ast.Inspect(candidate.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.FuncLit);ok{return false};if c,ok:=n.(*ast.CallExpr);ok&&p.SpanNode(c)==row.span{matches++;f=candidate;sourceCall=c};return true})
  }
  if matches!=1||f==nil||sourceCall==nil||p.Files[f.File].Path!=row.file||typedIRManualDigest(p.Files[f.File].Source)!=row.sha{return fail("actual generated physical source argument call")}
  ref,ok:=q.Resolve(f.Instance,sourceCall.Fun)
  if !ok||ref.Origin==nil||ref.Instance==0||ref.DynamicInterface{return fail("actual direct selected source argument call")}
  projectedGenerated:=false
  if combined{c:=q.archiveCutObservation.combinedStartup;if c.projected!=nil&&!row.forwardCaller&&q.archiveCutObservation.seen[ref.Instance]==""{
   if row.target==c.projected.Promoted&&c.projectedGuardIR!=nil&&c.projectedGuardIR.frame!=nil&&ref.Origin==c.projected.promote.origin&&ref.Instance==c.projectedGuardIR.frame.Instance{projectedGenerated=true}
   if c.projected.Get!=nil&&row.target==c.projected.Get.Promoted&&c.getGuardIR!=nil&&c.getGuardIR.frame!=nil&&ref.Origin==c.projected.Get.promote.origin&&ref.Instance==c.getGuardIR.frame.Instance{projectedGenerated=true}
  }}
  if row.forwardCaller{
   if source.ForwardedBounds==nil||source.ForwardedBounds.Helper.origin==nil||ref.Origin!=source.ForwardedBounds.Helper.origin{return fail("actual ordinary forwarding helper target")}
  }else if !projectedGenerated&&q.archiveCutObservation.seen[ref.Instance]!=row.target{return fail("actual selected proposed hand cut or exact projected generated call target")}
  var call IRInstr;var blockID IRBlockID;index:=-1
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRCall&&i.Span==row.span{if index>=0{return fail("duplicate actual IR call at source argument site")};call,blockID,index=i,block.ID,j}}}
  if index<0{return fail("actual lowered source argument call")}
  if row.forwardCaller{if call.Callee!=0||call.Instance!=ref.Instance||call.Symbol==0||int(call.Symbol)>=len(scratch.Symbols)||scratch.Symbols[call.Symbol].Object!=ref.Origin{return fail("actual direct forwarded ordinary caller IR")}}else{
   producer,pb,pi,ok:=typedIRManualMethodValueProducer(f,call.Callee)
   if !ok||pb!=blockID||pi>=index||producer.Op!=IRMethodRef||producer.Instance!=ref.Instance||producer.Symbol==0||int(producer.Symbol)>=len(scratch.Symbols)||scratch.Symbols[producer.Symbol].Object!=ref.Origin{return fail("actual immediate selected method call IR")}
  }
  fact:=typedIROwnedV11ByteInputIRSite{Caller:row.caller,Target:row.target,Instance:f.Instance,Block:blockID,Instruction:index,Source:row.span,Arguments:[]typedIROwnedV11ByteInputIRArg{},ProjectedGeneratedTarget:projectedGenerated}
  for _,a:=range row.args{
   if a.parameter<0||a.parameter>=len(call.Inputs){return fail("actual byte formal input index")}
   v:=call.Inputs[a.parameter]
   if v==0||int(v)>=len(f.Values)||!types.Identical(typedIRMethodSiteValueType(scratch,f,v),byteType){return fail("actual checked byte slice value")}
   var producer IRInstr;var pb IRBlockID;pi:=-1;uses:=0
   for _,block:=range f.Blocks[1:]{
    for j,i:=range block.Instrs{
     if len(i.SelectCases)!=0{return fail("unsupported asynchronous select operand census")}
     for _,result:=range i.Results{if result==v{if pi>=0{return fail("duplicate actual byte argument producer")};producer,pb,pi=i,block.ID,j}}
     for _,in:=range i.Inputs{if in==v{uses++}}
     if i.Callee==v{return fail("actual byte argument used as callable")}
    }
    for _,in:=range block.Term.Inputs{if in==v{return fail("actual byte argument escapes return/branch")}
    }
   }
   for _,place:=range f.Places[1:]{if place.Base==v||place.Index==v{return fail("actual byte argument escapes through a place")}}
   if pi<0||uses!=1||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{pb,pi},typedIRStaticCallablePosition{blockID,index})||
    producer.Span!=a.span||f.Values[v].Span!=a.span{return fail("actual unique source-pinned byte argument evaluation")}
   switch a.kind{
   case "nil","nil_conversion":if producer.Op!=IRZero{return fail("actual checked nil byte descriptor")}
   case "fresh_literal":if producer.Op!=IRComposite{return fail("actual fresh byte literal backing")}
   case "fresh_string_conversion":
    if producer.Op!=IRConvert||len(producer.Inputs)!=1{return fail("actual fresh string-to-byte conversion")}
    t:=typedIRMethodSiteValueType(scratch,f,producer.Inputs[0]);if t==nil{return fail("actual source string value")}
    basic,ok:=t.Underlying().(*types.Basic);if !ok||basic.Info()&types.IsString==0{return fail("actual checked string source operand")}
   case "forwarded_exact_helper_formal_candidate":
    if producer.Op!=IRLoad||len(producer.Places)!=1||a.formal<0{return fail("actual exact helper byte formal load")}
    place:=producer.Places[0];if place==0||int(place)>=len(f.Places){return fail("actual helper formal place")}
    local:=f.Places[place];if local.Kind!=IRPlaceSymbol||local.Symbol==0||int(local.Symbol)>=len(scratch.Symbols){return fail("actual helper local formal symbol")}
    if source.ForwardedBounds==nil||source.ForwardedBounds.Helper.origin==nil{return fail("missing actual checked forwarded helper")}
    helper:=source.ForwardedBounds.Helper.origin
    sig,ok:=helper.Type().(*types.Signature)
    if !ok||sig==nil||a.formal>=sig.Params().Len()||scratch.Symbols[local.Symbol].Object!=sig.Params().At(a.formal){return fail("actual checked forwarded formal identity")}
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
     for _,slot:=range i.Places{if slot!=0&&int(slot)<len(f.Places){
      target:=f.Places[slot];if target.Kind==IRPlaceSymbol&&target.Symbol==local.Symbol&&i.Op!=IRLoad{return fail("actual forwarded formal storage mutation or escape")}
     }}
    }}
   default:return fail("unsupported explicit byte argument source kind")
   }
   fact.Arguments=append(fact.Arguments,typedIROwnedV11ByteInputIRArg{a.parameter,v,producer.Op,pb,pi,a.span,a.kind})
  }
  if row.forwardCaller{out.ForwardedCallerSites=append(out.ForwardedCallerSites,fact)}else{out.Sites=append(out.Sites,fact)}
 }
 return out,nil
}
