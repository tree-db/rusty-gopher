package compiler

// Join the actual source readonly consumer used by the selected byte
// result to its actual disposable lowered entry CFG frame. This is the
// ordinary proved byte observer only; no dynamic iterator dispatch or
// hand implementation/terminal/output is inferred.
import(
 "fmt"
 "go/types"
 "reflect"
)

type typedIROwnedV11ReadonlyConsumerIRObservation struct{
 Declaration string `json:"declaration"`
 Instance IRInstanceID `json:"instance"`
 Status string `json:"status"`
 Detail string `json:"detail,omitempty"`
}

func typedIROwnedV11ObserveReadonlyConsumerIR(entry *typedIROwnedV11EntryIRReport,sources []*typedIROwnedObservedByteSource)([]typedIROwnedV11ReadonlyConsumerIRObservation,error){
 if entry==nil||entry.scratch==nil||entry.bindings==nil||
 entry.bindings.Program!=entry.scratch||entry.bindings.Graph==nil{return nil,fmt.Errorf("missing actual complete disposable entry CFG")}
 if len(sources)==0{return nil,fmt.Errorf("no actual checked source readonly consumer to validate")}
 p,b:=entry.scratch,entry.bindings
 q:=b.Graph
 combined:=typedIROwnedArchivedCombinedIRScope(p,b,q.selectedSourceProgram)
 if combined{if entry.Status!="complete_combined_cfg_observation_not_execution"{return nil,fmt.Errorf("missing actual complete disposable combined CFG")}}else if entry.Status!="complete_entry_cfg_observation_not_execution"{return nil,fmt.Errorf("missing actual complete disposable entry CFG")}
 seen:=map[*types.Func]*typedIROwnedReadonlyByteConsumerSource{}
 out:=[]typedIROwnedV11ReadonlyConsumerIRObservation{}
 for _,source:=range sources{
  if source==nil||source.program!=q.selectedSourceProgram||source.ReadonlyConsumer==nil||source.ReadonlyConsumer.origin==nil||
  source.ReadonlyConsumer.origin!=source.Consumer.origin{return nil,fmt.Errorf("different actual owned byte source consumer")}
  consumer:=source.ReadonlyConsumer
  if old:=seen[consumer.origin];old!=nil{
   if !reflect.DeepEqual(old,consumer){return nil,fmt.Errorf("different actual retained same consumer source proof")}
   continue
  }
  seen[consumer.origin]=consumer
  var f *IRFunction
  for _,candidate:=range p.Functions{
   if candidate==nil||candidate.Closure!=0{continue}
   if candidate.InitOwner{if e:=typedIROwnedArchivedCombinedSyntheticResourceIRFence(p,b,q.selectedSourceProgram,candidate);e!=nil{return nil,e};continue}
   inst:=q.Instance(candidate.Instance)
   if inst!=nil&&inst.Origin==consumer.origin&&candidate.Decl==consumer.Declaration.decl{
    if f!=nil{return nil,fmt.Errorf("duplicate actual readonly consumer generated instance")}
    f=candidate
   }
  }
  if f==nil{return nil,fmt.Errorf("actual readonly consumer generated IR frame missing")}
  row:=typedIROwnedV11ReadonlyConsumerIRObservation{Declaration:consumer.Declaration.ID,Instance:f.Instance,Status:"refused"}
  if err:=typedIROwnedReadonlyByteConsumerIRFor(p,b,f,consumer.origin,consumer.Parameter,consumer);err!=nil{row.Detail=err.Error()}else{row.Status="checked_entry_readonly_consumer_ir_only";if combined{row.Status="checked_combined_readonly_consumer_ir_only"}}
  out=append(out,row)
 }
 return out,nil
}
