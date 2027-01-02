package compiler

// Unsealed generic flag provider variant. This code depends on the exact
// common eager original call/InitOrder owner still predecessor-gated.
// It uses the same existing flag startup provider field, not a second
// scheduler or independent stock package admission.
import (
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "go/types"
 "reflect"
 "strings"
)

func prepareTypedIRGenericFlagProvider(s *preparedTypedIRStock,original *typedIRStockOriginalCalls,expected []typedIRStockOriginalSelector)(*typedIRFlagBoolProvider,error){
 if s==nil||s.program==nil||s.bindings==nil||s.owner==nil{return nil,fmt.Errorf("missing actual generic flag transaction")}
 g,err:=prepareFlagCommandSourcePlan(s.program,s.bindings,original,expected)
 if err!=nil{return nil,err}
 if g==nil||g.self!=g||g.source==nil{return nil,fmt.Errorf("missing actual generic flag source/physical nomination")}
 streams,err:=typedIRFlagGenericDirectStreamRole(s,g);if err!=nil{return nil,err}
 boundary,err:=prepareTypedIRFlagGenericStartupBoundary(g)
 if err!=nil{return nil,err}
 effects,err:=prepareTypedIRFlagGenericWritableEffects(g,streams)
 if err!=nil{return nil,err}
 if boundary==nil||effects==nil{return nil,fmt.Errorf("missing actual generic flag startup or writable effect receipt")}
 return &typedIRFlagBoolProvider{transaction:s,generic:g,boundary:boundary,effects:effects},nil
}

func(r *typedIRFlagBoolProvider) genericCandidate(s *preparedTypedIRStock)bool{
 return r!=nil&&s!=nil&&s.flagBool==r&&r.transaction==s&&r.plan==nil&&r.generic!=nil&&r.generic.self==r.generic&&
  r.generic.p==s.program&&r.generic.b==s.bindings&&s.profile==s.program.StockProfile&&r.generic.source!=nil&&
  r.boundary!=nil&&r.boundary.nomination==nil&&r.boundary.generic==r.generic&&r.effects!=nil&&r.effects.plan==nil&&r.effects.generic==r.generic
}
func(r *typedIRFlagBoolProvider) genericObserver(s *preparedTypedIRStock,path,name string,raw []byte)([4][2]int,bool,error){
 var none [4][2]int
 if r==nil||path!="flag"||name!="flag.go"{return none,false,nil}
 if !r.genericCandidate(s)||len(raw)!=40845||fmt.Sprintf("%x",sha256.Sum256(raw))!=typedIRFlagBoolStockDigest||
  r.generic.stock.osArgs!=typedIRProcessArgsVariable(r.generic.os){
  return none,false,fmt.Errorf("different actual generic flag.Args stock observer candidate")
 }
 if err:=r.generic.revalidate();err!=nil{return none,false,err}
 if err:=r.effects.revalidateGeneric(r.generic);err!=nil{return none,false,err}
 return r.generic.stock.observerOffsets,true,nil
}
func(g *flagCommandSourcePlan) sites()[]flagCommandSourceSite{
 var sites []flagCommandSourceSite
 for _,reg:=range g.registrations{sites=append(sites,reg.site)}
 sites=append(sites,g.parse)
 sites=append(sites,g.args...)
 if g.usage!=nil{sites=append(sites,g.usage.defaults...)}
 return sites
}
func(r *typedIRFlagBoolProvider) prepareFinalizeGeneric(s *preparedTypedIRStock)error{
 if !r.genericCandidate(s)||r.ready||!s.matches(s.program,s.owner)||s.processExit==nil||s.processExit.exit!=typedIRFlagLogPairedExit(s,r.generic)||
  s.processExit.internalFlag!=r.generic||s.processExit.args==nil||s.processExit.args.flagObserver!=r||
  s.processExit.args.internalFlag!=r.generic||s.processExit.args.variable!=r.generic.stock.osArgs{
  return fmt.Errorf("missing actual same private Args/generic flag transaction")
 }
 g:=r.generic
 if err:=r.boundary.rejoinGenericOwners(s,false);err!=nil{return err}
 if err:=r.effects.revalidateFinalGeneric(s,g);err!=nil{return err}
 source:=g.source.Type
 if s.owner.standardUses[source][g.canonical]{return fmt.Errorf("generic flag source acquired prior standard import ownership")}
 for _,site:=range g.sites(){
  if site.frame==nil||site.frame.Package!=g.entry.Package{delete(s.owner.standardUses[source],g.canonical);return fmt.Errorf("different actual generic flag operation source frame")}
  if err:=s.owner.recordStandardUse(site.frame.Package,site.instruction.Symbol);err!=nil{
   delete(s.owner.standardUses[source],g.canonical);return err
  }
 }
 if g.usage!=nil{
  places:=[]flagUsagePhysicalSite{g.usage.store}
  for _,call:=range g.usage.calls{places=append(places,call.load)}
  for _,site:=range places{
   if site.frame!=g.entry||site.place.Symbol==0{delete(s.owner.standardUses[source],g.canonical);return fmt.Errorf("different actual Usage variable storage owner")}
   if err:=s.owner.recordStandardUse(site.frame.Package,site.place.Symbol);err!=nil{delete(s.owner.standardUses[source],g.canonical);return err}
  }
 }
 return nil
}
func(r *typedIRFlagBoolProvider) finalizeGeneric(s *preparedTypedIRStock)error{
 if r==nil||r.generic==nil||typedIRFlagLogPairedExit(s,r.generic){return fmt.Errorf("paired flag requires joint finalization")}
 if err:=r.prepareFinalizeGeneric(s);err!=nil{return err}
 r.ready=true
 if err:=r.revalidateGeneric();err!=nil{r.ready=false;delete(s.owner.standardUses[r.generic.source.Type],r.generic.canonical);return err}
 return nil
}
func(r *typedIRFlagBoolProvider) genericFinalOwner(s *preparedTypedIRStock)bool{
 return r.genericCandidate(s)&&r.ready&&s.matches(s.program,s.owner)&&s.processExit!=nil&&
  s.processExit.exit==typedIRFlagLogPairedExit(s,r.generic)&&s.processExit.internalFlag==r.generic&&s.processExit.args!=nil&&s.processExit.args.transaction==s&&
  s.processExit.args.flagObserver==r&&s.processExit.args.internalFlag==r.generic&&
  s.processExit.args.variable==r.generic.stock.osArgs&&s.processExit.args.classes!=""&&
  s.owner.standardUses[r.generic.source.Type][r.generic.canonical]
}
func(r *typedIRFlagBoolProvider) revalidateGeneric()error{
 if r==nil||!r.genericFinalOwner(r.transaction){return fmt.Errorf("different exact final generic flag startup owner")}
 s:=r.transaction;g:=r.generic
 if err:=g.revalidate();err!=nil{return err}
 if err:=r.effects.revalidateFinalGeneric(s,g);err!=nil{return err}
 if err:=r.boundary.rejoinGenericOwners(s,true);err!=nil{return err}
 if err:=s.processExit.revalidate(s);err!=nil{return err}
 return nil
}

// Both legacy and generic source plans use the same exact selected
// internal Parse writable/error/ExitOnError effect. No user os.Exit
// operation is implied by this code. Flush before termination.
func typedIRFlagParseCode(classes string)string{
 return fmt.Sprintf("{ if let Some(__rg_flag_exit_status) = crate::go_typed_flag_bool::flag_parse(&crate::go_process_args::process_args(&[%s]), |row| { use ::std::io::Write as _; let mut actual = ::std::io::stderr().lock(); let _ = actual.write_all(row); let _ = actual.flush(); }) { let _ = ::std::io::Write::flush(&mut ::std::io::stdout()); let _ = ::std::io::Write::flush(&mut ::std::io::stderr()); ::std::process::exit(__rg_flag_exit_status); } }\n",classes)
}
func(r *typedIRFlagBoolProvider) genericUsageStorageInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if r==nil||r.generic==nil||r.generic.usage==nil||e.p==nil||e.fn==nil{return "",false,nil}
 g:=r.generic;u:=g.usage
 demanded:=false
 for _,id:=range i.Places{
  if id==0||int(id)>=len(e.fn.Places){continue}
  place:=e.fn.Places[id]
  if place.Symbol!=0&&int(place.Symbol)<len(e.p.Symbols)&&e.p.Symbols[place.Symbol].Object==u.original.variable{demanded=true}
 }
 if !demanded{return "",false,nil}
 bad:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"different actual prepared ordinary flag Usage storage")}
 if !r.genericFinalOwner(r.transaction)||e.p!=r.transaction.program||e.interfaces!=r.transaction.owner{return bad()}
 match:=func(site flagUsagePhysicalSite)bool{
  return site.frame==e.fn&&site.at.block==e.block&&site.at.index==e.instructionIndex&&
   len(i.Places)==1&&i.Places[0]==site.place.ID&&int(site.place.ID)<len(e.fn.Places)&&
   reflect.DeepEqual(e.fn.Places[site.place.ID],site.place)&&reflect.DeepEqual(site.instruction,i)
 }
 if match(u.store){
  if len(i.Inputs)!=1||i.Op!=IRStore{return bad()}
  return fmt.Sprintf("crate::go_typed_flag_bool::flag_usage_store(%s.clone());\n",e.value(i.Inputs[0])),true,nil
 }
 for _,call:=range u.calls{if match(call.load){
  if len(i.Results)!=1||i.Op!=IRLoad{return bad()}
  return fmt.Sprintf("%s = crate::go_typed_flag_bool::flag_usage_load();\n",e.value(i.Results[0])),true,nil
 }}
 return bad()
}
func(r *typedIRFlagBoolProvider) genericInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if r==nil||r.generic==nil||e.p==nil{return "",false,nil}
 if code,handled,err:=r.genericUsageStorageInstruction(e,i);handled||err!=nil{return code,handled,err}
 if i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return "",false,nil}
 g:=r.generic;obj:=e.p.Symbols[i.Symbol].Object
 if obj==nil||obj.Pkg()!=g.canonical{return "",false,nil}
 bad:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"different actual prepared generic flag operation")}
 if !r.genericFinalOwner(r.transaction)||e.p!=r.transaction.program||e.interfaces!=r.transaction.owner||e.fn==nil{return bad()}
 match:=func(site flagCommandSourceSite)bool{
  return site.original.call!=nil&&site.original.origin==obj&&site.frame==e.fn&&site.block==e.block&&
   site.index==e.instructionIndex&&reflect.DeepEqual(site.instruction,i)
 }
 for _,reg:=range g.registrations{
  if !match(reg.site){continue}
  if len(i.Inputs)!=3||len(i.Results)!=1{return bad()}
  switch reg.kind{
  case "Bool":return fmt.Sprintf("%s = crate::go_typed_flag_bool::flag_bool(%s.clone(), %s, %s.clone());\n",
   e.value(i.Results[0]),e.value(i.Inputs[0]),e.value(i.Inputs[1]),e.value(i.Inputs[2])),true,nil
  case "String":return fmt.Sprintf("%s = crate::go_typed_flag_bool::flag_string(%s.clone(), %s.clone(), %s.clone());\n",
   e.value(i.Results[0]),e.value(i.Inputs[0]),e.value(i.Inputs[1]),e.value(i.Inputs[2])),true,nil
  default:return bad()
  }
 }
 if match(g.parse){
  if len(i.Inputs)!=0||len(i.Results)!=0{return bad()}
  return typedIRFlagParseCode(r.transaction.processExit.args.classes),true,nil
 }
 for _,site:=range g.args{
  if match(site){
   if len(i.Inputs)!=0||len(i.Results)!=1{return bad()}
   return fmt.Sprintf("%s = crate::go_typed_flag_bool::flag_args();\n",e.value(i.Results[0])),true,nil
  }
 }
 if g.usage!=nil{for _,site:=range g.usage.defaults{if match(site){
  if len(i.Inputs)!=0||len(i.Results)!=0{return bad()}
  return "crate::go_typed_flag_bool::flag_print_defaults(|row| { use ::std::io::Write as _; let mut actual = ::std::io::stderr().lock(); let _ = actual.write_all(row); let _ = actual.flush(); });\n",true,nil
 }}}
 return bad()
}

func(r *typedIRFlagBoolProvider) appendGenericAssets(s *preparedTypedIRStock,root *strings.Builder,out map[string][]byte)error{
 if !r.genericFinalOwner(s)||root==nil||out==nil{return fmt.Errorf("different actual generic flag asset owner")}
 if err:=r.revalidateGeneric();err!=nil{return err}
 if fmt.Sprintf("%x",sha256.Sum256(typedIRFlagBoolRuntime))!=typedIRFlagBoolRuntimeSHA||
  len(out["src/go_process_args.rs"])==0||len(out["src/go_fmt_scalar.rs"])==0{return fmt.Errorf("missing exact shared generic flag process/formatter runtime assets")}
 const path="src/go_typed_flag_bool.rs"
 const receipt="go2rust-stock-flag-command.json"
 if _,ok:=out[path];ok{return fmt.Errorf("duplicate actual generic flag runtime module")}
 if _,ok:=out[receipt];ok{return fmt.Errorf("duplicate actual generic flag source receipt")}
 if _,ok:=out["go2rust-stock-flag-bool.json"];ok{return fmt.Errorf("generic and legacy flag owners cannot coexist")}
 g:=r.generic
 type operationRow struct{
  Operation string `json:"operation"`
  Frame IRSymbolID `json:"frame"`
  Block IRBlockID `json:"block"`
  Index int `json:"index"`
  Span IRSpan `json:"span"`
  Symbol IRSymbolID `json:"symbol"`
  Result IRValueID `json:"result,omitempty"`
  Slot IRSymbolID `json:"registration_slot,omitempty"`
  InitializerOrdinal *int `json:"initializer_ordinal,omitempty"`
 }
 operations:=[]operationRow{}
 row:=func(site flagCommandSourceSite,name string)operationRow{
  result:=IRValueID(0);if len(site.instruction.Results)==1{result=site.instruction.Results[0]}
  return operationRow{Operation:name,Frame:site.frame.Symbol,Block:site.block,Index:site.index,Span:site.instruction.Span,Symbol:site.instruction.Symbol,Result:result}
 }
 for _,reg:=range g.registrations{
  op:=row(reg.site,reg.kind);op.Slot=reg.slot
  if reg.initial!=nil{ordinal:=reg.ordinal;op.InitializerOrdinal=&ordinal}
  operations=append(operations,op)
 }
 operations=append(operations,row(g.parse,"Parse"))
 for _,site:=range g.args{operations=append(operations,row(site,"Args"))}
 if g.usage!=nil{for _,site:=range g.usage.defaults{operations=append(operations,row(site,"PrintDefaults"))}}
 data:=map[string]any{
  "schema":"go2rust-stock-flag-command/v1",
  "profile":"ordinary-linux-amd64-v1-go1.26.3-writable-process-streams",
  "source_sha256":typedIRFlagBoolStockDigest,"runtime_sha256":typedIRFlagBoolRuntimeSHA,
  "stock":"flag","startup":"actual_command_line_before_entry_source_init","due_source":g.source.Type.Path(),
  "source_observer_offsets":g.stock.observerOffsets,"source_initializer_names":g.stock.initNames,
  "shared_args_proof":s.processExit.args.proof,"stock_dependency_delta":r.boundary.delta,
  "writable_stream_source_census":r.effects.streamCensus,"process_exit_source_proof":s.processExit.sourceProof,
  "startup_action_order":[]string{"iter","flag"},"iter_due_source_ids":r.boundary.priorIterDue,
  "operations":operations,"private_process_backing_only":s.processExit.streams==nil,"direct_user_os_owner":s.processExit.streams!=nil,
  "writable_stdout_stderr_only":true,"closed_pipe_signal_parity":false,"go_error_allocation_parity":false,
 }
 if g.usage!=nil{
  physical:=func(site flagUsagePhysicalSite,name string)map[string]any{return map[string]any{
    "operation":name,"frame":site.frame.Symbol,"block":site.at.block,"index":site.at.index,
    "span":site.instruction.Span,"symbol":site.instruction.Symbol,"places":site.instruction.Places,
    "results":site.instruction.Results,"inputs":site.instruction.Inputs,"callee":site.instruction.Callee,
  }}
  rows:=[]map[string]any{physical(g.usage.ref,"Usage callback reference"),physical(g.usage.store,"Usage store")}
  for _,site:=range g.usage.calls{rows=append(rows,physical(site.load,"Usage load"),physical(site.invoke,"Usage indirect call"))}
  data["schema"]="go2rust-stock-flag-command/v2"
  data["usage_callback"]=map[string]any{"frame":g.usage.target.Symbol,"physical":rows,"defaults_calls":len(g.usage.defaults)}
 }
 if typedIRFlagLogPairedExit(s,g){order:=s.owner.ordinaryLog.actionOrder;data["startup_action_order"]=order.actions;data["paired_archive_order_sha256"]=fmt.Sprintf("%x",order.fingerprint);data["explicit_user_exit"]=true;data["private_process_backing_only"]=false;data["direct_user_os_owner"]=true}
 raw,err:=json.Marshal(data);if err!=nil{return err}
 out[receipt]=append(raw,'\n');out[path]=append([]byte(nil),typedIRFlagBoolRuntime...)
 root.WriteString("mod go_typed_flag_bool;\n")
 return nil
}

func(r *typedIRFlagBoolProvider) genericOwns(source,dep *types.Package)bool{
 return r!=nil&&r.genericFinalOwner(r.transaction)&&source==r.generic.source.Type&&dep==r.generic.canonical
}
