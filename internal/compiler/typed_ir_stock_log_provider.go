package compiler

import (
 _ "embed"
 "encoding/json"
 "fmt"
 "go/types"
 "reflect"
 "sort"
 "strings"
)

//go:embed runtime/go_ordinary_log.rs
var typedIROrdinaryLogRuntime []byte

type typedIRLogStartupProof struct{
 stockPaths []string
 processProof string
 descriptorPins []string
 owner IRPackageID
}
type typedIRLogFormatReceipt struct{
 site typedIRLogSourceOperation
 format *typedIRStdCallPlan
 pieces []typedIRFmtPiece
}
type typedIROrdinaryLog struct{
 self *typedIROrdinaryLog
 q *typedIRInterfacePlanner
 plan *typedIRLogSourcePlan
 startup typedIRLogStartupProof
 formats []typedIRLogFormatReceipt
 stock *preparedTypedIRStock
 ready bool
 actionOrder typedIRMixedFlagLogActionOrder
}

func typedIRLogPrivateStartup(plan *typedIRLogSourcePlan)(typedIRLogStartupProof,error){
 bad:=func(s string)(typedIRLogStartupProof,error){return typedIRLogStartupProof{},fmt.Errorf("unproved ordinary selected log startup: %s",s)}
 if plan==nil||plan.p==nil||plan.entry==nil||plan.source==nil||plan.canonical==nil||plan.selected.geometry.write==nil{return bad("actual checked source nomination")}
 p:=plan.p
 if plan.mixed==nil{
  if len(p.Packages)!=2||len(p.InitPackages)!=1||p.InitPackages[0]!=plan.entry.Package||len(plan.source.Type.Imports())!=1||plan.source.Type.Imports()[0]!=plan.canonical||
   !typedIRStockInventorySameSet(plan.source.Imports,[]string{"log"})||len(plan.source.ImportMap)!=0{return bad("initial sole ordinary log source import and actual package order")}
 }else if !plan.mixed.matches(p,plan.b)||plan.mixed.source!=plan.source||plan.mixed.entry!=plan.entry||plan.mixed.log!=plan.canonical{return bad("actual same paired source order")}
 base,err:=typedIRFlagBoundaryStockClosure(p,[]string{"fmt"});if err!=nil{return bad(err.Error())}
 all,err:=typedIRFlagBoundaryStockClosure(p,[]string{"log"});if err!=nil{return bad(err.Error())}
 names:=func(m map[string]bool)[]string{a:=make([]string,0,len(m));for k:=range m{a=append(a,k)};sort.Strings(a);return a}
 if strings.Join(names(base)," ")!=typedIRRetainedFileFprintfFullClosure||len(all)!=len(base)+2||!all["log"]||!all["log/internal"]||base["log"]||base["log/internal"]{return bad("actual exact selected fmt baseline and log/internal delta")}
 for path:=range base{if !all[path]{return bad("missing actual selected baseline package")}}
 represented:=all
 if plan.mixed!=nil{represented=map[string]bool{};for _,path:=range plan.mixed.stock{represented[path]=true}}
 for path,selected:=range p.StockPaths{if selected&&!represented[path]{return bad("additional actual selected stock owner")}}
 if len(p.StockProfile.packages)!=len(represented){return bad("complete selected stock metadata roster")}
 for path:=range represented{m,ok:=p.StockProfile.packages[path];if !ok||!p.StockPaths[path]||!m.Standard||!m.Goroot||m.ImportPath!=path{return bad("different actual stock metadata owner")}}
 if err=authenticateTypedIRProcessStreamDescriptorBindings(p.StockProfile);err!=nil{return bad(err.Error())}
 proof,err:=authenticateTypedIRProcessExitSourceMode(p.StockProfile,true)
 if err!=nil||proof==""{return bad(fmt.Sprintf("actual selected process hook source proof: %v",err))}
 return typedIRLogStartupProof{stockPaths:names(represented),processProof:proof,descriptorPins:typedIRProcessStreamDescriptorReceiptPins(),owner:plan.entry.Package},nil
}

func prepareTypedIROrdinaryLog(q *typedIRInterfacePlanner)(*typedIROrdinaryLog,error){
 if q==nil||q.program==nil{return nil,fmt.Errorf("missing actual ordinary logger interface owner")}
 p:=q.program
 var source *Package
 for i:=1;i<len(p.Packages);i++{
  row:=p.Packages[i]
  if row.Source==nil||row.Source.Type==nil{continue}
  for _,dep:=range row.Source.Type.Imports(){if dep!=nil&&dep.Path()=="log"{
   if source!=nil{return nil,fmt.Errorf("different multiple ordinary canonical log source owners")};source=row.Source
  }}
 }
 if source==nil{return nil,nil}
 if !q.inventoryPending||q.stock!=nil||q.ordinaryLog!=nil||q.familyBindings==nil||q.inheritedFile!=nil{return nil,fmt.Errorf("different actual scoped ordinary logger discovery")}
 var mixed *typedIRMixedFlagLogNomination
 for _,dep:=range source.Type.Imports(){if dep!=nil&&dep.Path()=="flag"{
  var err error;mixed,err=prepareTypedIRMixedFlagLogNomination(p,q.familyBindings);if err!=nil{return nil,err}
 }}
 if mixed==nil&&q.processStreams!=nil||mixed!=nil&&(q.processStreams==nil||q.processStreams.revalidateGeometry()!=nil){return nil,fmt.Errorf("different actual scoped paired logger stream nomination")}
 plan,err:=prepareTypedIRLogSourcePlanWithMixed(p,q.familyBindings,source.typedIRStockOriginalCalls,typedIRStockOriginalSelectors(),mixed);if err!=nil{return nil,err}
 if plan==nil||plan.source!=source{return nil,fmt.Errorf("missing exact ordinary canonical logger source nomination")}
 startup,err:=typedIRLogPrivateStartup(plan);if err!=nil{return nil,err}
 r:=&typedIROrdinaryLog{q:q,plan:plan,startup:startup};r.self=r
 for _,site:=range plan.operations{
  if site.name!="Printf"&&site.name!="Fatalf"{continue}
  planFmt,e:=q.proveNativeFormatOperands(site.frame,site.instruction,true,site.instruction.Inputs)
  if e!=nil{return nil,e}
  key:=typedIRFmtSite{fn:site.frame,format:site.instruction.Inputs[0],pack:site.instruction.Inputs[1],symbol:site.instruction.Symbol}
  pieces,ok:=q.fmtPieces[key]
  if planFmt==nil||!ok{return nil,fmt.Errorf("missing actual checked scalar logger format receipt")}
  var copyPieces []typedIRFmtPiece
  if pieces!=nil{copyPieces=append(make([]typedIRFmtPiece,0,len(pieces)),pieces...)}
  r.formats=append(r.formats,typedIRLogFormatReceipt{site:site,format:planFmt,pieces:copyPieces})
 }
 if len(r.formats)==0{return nil,fmt.Errorf("missing actual selected logger output")}
 return r,nil
}
func(r *typedIROrdinaryLog) candidate(s *preparedTypedIRStock)bool{
 return r!=nil&&r.self==r&&r.q!=nil&&r.q.ordinaryLog==r&&r.plan!=nil&&r.plan.self==r.plan&&s!=nil&&s.program==r.plan.p&&s.owner==r.q&&s.bindings==r.plan.b&&s.profile==r.plan.p.StockProfile
}
func(r *typedIROrdinaryLog) prepareFinalize(s *preparedTypedIRStock)error{
 if !r.candidate(s)||r.ready||r.stock!=nil||!s.matches(s.program,s.owner)||s.syncStartup!=nil||r.q.inheritedFile!=nil{return fmt.Errorf("different actual ordinary log private effect transaction")}
 if r.plan.mixed==nil{
  if s.processExit!=nil||s.flagBool!=nil||r.q.processStreams!=nil{return fmt.Errorf("different actual ordinary log sole private effect transaction")}
 }else{
  if s.flagBool==nil||s.flagBool.ready||s.processExit==nil||!s.processExit.exit||!typedIRFlagLogPairedExit(s,s.flagBool.generic)||r.actionOrder.nomination!=r.plan.mixed{return fmt.Errorf("different actual paired log private effect transaction")}
 }
 actions:=s.initializationActions()
 if s.iterStartup==nil||len(actions)!=1||actions[0]!=s.iterStartup||!s.iterStartup.dueFor(r.startup.owner){return fmt.Errorf("missing actual ordinary log existing iter startup predecessor")}
 src:=r.plan.source.Type;dep:=r.plan.canonical
 if r.q.standardUses[src][dep]{return fmt.Errorf("ordinary log source acquired prior import ownership")}
 r.stock=s
 for _,site:=range r.plan.operations{
  if err:=r.q.recordStandardUse(site.frame.Package,site.instruction.Symbol);err!=nil{delete(r.q.standardUses[src],dep);r.stock=nil;return err}
 }
 return nil
}
func(r *typedIROrdinaryLog) finalize(s *preparedTypedIRStock)error{
 if r==nil||r.plan==nil||r.plan.mixed!=nil{return fmt.Errorf("paired log requires joint finalization")}
 if err:=r.prepareFinalize(s);err!=nil{return err}
 r.ready=true
 if err:=r.revalidate();err!=nil{r.ready=false;r.stock=nil;delete(r.q.standardUses[r.plan.source.Type],r.plan.canonical);return err}
 return nil
}
func(r *typedIROrdinaryLog) finalOwner()bool{
 return r!=nil&&r.candidate(r.stock)&&r.ready&&r.stock.matches(r.plan.p,r.q)&&r.q.standardUses[r.plan.source.Type][r.plan.canonical]&&(r.plan.mixed==nil||(r.stock.flagBool!=nil&&r.stock.flagBool.ready&&r.stock.processExit!=nil&&r.stock.processExit.exit&&r.actionOrder.nomination==r.plan.mixed))
}
func(r *typedIROrdinaryLog) owns(source,dep *types.Package)bool{
 return r!=nil&&r.finalOwner()&&source==r.plan.source.Type&&dep==r.plan.canonical
}
func(r *typedIROrdinaryLog) revalidate()error{
 if !r.finalOwner(){return fmt.Errorf("different final ordinary canonical logger owner")}
 if err:=r.plan.revalidateSource();err!=nil{return err}
 current,err:=typedIRLogPrivateStartup(r.plan);if err!=nil||!reflect.DeepEqual(current,r.startup){return fmt.Errorf("different final actual logger startup proof: %v",err)}
 s:=r.stock;actions:=s.initializationActions()
 if r.plan.mixed==nil{
  if s.iterStartup==nil||len(actions)!=2||actions[0]!=s.iterStartup||actions[1]!=r||!s.iterStartup.dueFor(r.startup.owner){return fmt.Errorf("different final actual logger startup action order")}
 }else if !typedIRFlagLogPairedActions(s)||!typedIRFlagLogPairedExit(s,s.flagBool.generic)||!s.iterStartup.dueFor(r.startup.owner){return fmt.Errorf("different actual final paired logger startup action order")}
 for _,f:=range r.formats{
  i:=f.site.instruction;key:=typedIRFmtSite{fn:f.site.frame,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
  pieces,ok:=r.q.fmtPieces[key];if f.format==nil||!ok||!reflect.DeepEqual(pieces,f.pieces){return fmt.Errorf("different final logger checked scalar format receipt")}
 }
 return nil
}
func(r *typedIROrdinaryLog) startupOwner(p *IRProgram,q *typedIRInterfacePlanner)(*types.Package,error){
 if !r.finalOwner()||p!=r.plan.p||q!=r.q{return nil,fmt.Errorf("different actual logger startup owner")}
 return r.plan.canonical,nil
}
func(r *typedIROrdinaryLog) dueFor(id IRPackageID)bool{return r!=nil&&r.ready&&id!=0&&id==r.startup.owner}
func(r *typedIROrdinaryLog) startupCode(e irRustEmitter)(string,error){
 if !r.finalOwner()||e.p!=r.plan.p||e.interfaces!=r.q{return "",fmt.Errorf("different actual logger startup emitter")}
 return "    crate::go_ordinary_log::initialize();\n",nil
}
func(r *typedIROrdinaryLog) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if r==nil||r.plan==nil||e.p==nil||i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return "",false,nil}
 obj:=e.p.Symbols[i.Symbol].Object
 if obj==nil||obj.Pkg()!=r.plan.canonical{return "",false,nil}
 bad:=func()(string,bool,error){return "",true,fmt.Errorf("different exact ordinary selected logger emitter operation")}
 if !r.finalOwner()||e.p!=r.plan.p||e.interfaces!=r.q{return bad()}
 for _,site:=range r.plan.operations{
  if site.frame!=e.fn||site.block!=e.block||site.index!=e.instructionIndex{continue}
  if !reflect.DeepEqual(site.instruction,i)||site.source.origin!=obj||len(i.Results)!=0{return bad()}
  switch site.name{
  case "SetFlags":
   if len(i.Inputs)!=1{return bad()};return fmt.Sprintf("crate::go_ordinary_log::set_flags(%s as i64);",e.value(i.Inputs[0])),true,nil
  case "SetPrefix":
   if len(i.Inputs)!=1{return bad()};return fmt.Sprintf("crate::go_ordinary_log::set_prefix(%s.clone());",e.value(i.Inputs[0])),true,nil
  case "Printf","Fatalf":
   if len(i.Inputs)!=2{return bad()}
   for _,f:=range r.formats{if f.site.frame!=site.frame||f.site.block!=site.block||f.site.index!=site.index{continue}
    key:=typedIRFmtSite{fn:e.fn,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
    pieces,ok:=r.q.fmtPieces[key];if !ok||f.format==nil||!reflect.DeepEqual(pieces,f.pieces){return bad()}
    keys:=fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }",irStdMethod(f.format.errorMethod),irStdMethod(f.format.stringer),irStdMethod(f.format.formatter))
    code:=fmt.Sprintf("crate::go_ordinary_log::write_discard(&(%s).to_vec(),%s,%s).expect(\"checked ordinary logger scalar fmt domain\");",e.value(i.Inputs[1]),typedIRFmtRustPieces(pieces),keys)
    if site.name=="Fatalf"{code+=" let _ = ::std::io::Write::flush(&mut ::std::io::stdout()); let _ = ::std::io::Write::flush(&mut ::std::io::stderr()); ::std::process::exit(1);"}
    return code,true,nil
   }
   return bad()
  default:return bad()
  }
 }
 return bad()
}
func(r *typedIROrdinaryLog) appendAssets(p *IRProgram,q *typedIRInterfacePlanner,root *strings.Builder,out map[string][]byte)error{
 if r==nil{return nil}
 if p!=r.plan.p||q!=r.q||root==nil{return fmt.Errorf("different ordinary selected logger assets owner")}
 if err:=r.revalidate();err!=nil{return err}
 const path="src/go_ordinary_log.rs";const receipt="go2rust-stock-ordinary-log.json"
 if _,ok:=out[path];ok{return fmt.Errorf("duplicate ordinary logger runtime asset")}
 if _,ok:=out[receipt];ok{return fmt.Errorf("duplicate ordinary logger receipt")}
 rows:=[]map[string]any{}
 for _,s:=range r.plan.operations{
  rows=append(rows,map[string]any{"operation":s.name,"frame":s.frame.Symbol,"block":s.block,"index":s.index,"source":s.instruction.Span,"symbol":s.instruction.Symbol})
 }
 data:=map[string]any{"schema":"go2rust-stock-ordinary-log/v1","owner":r.plan.source.Type.Path(),"stock":"log","selected_source_sha256":"57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0","selected_internal_sha256":"8b55b6f684fde5bec66a1717b2475de06a050dca76aa0bdaf914a781e526eea0","selected_process_source_sha256":r.startup.processProof,"descriptor_source_pins":r.startup.descriptorPins,"selected_stock_paths":r.startup.stockPaths,"startup_action_order":[]string{"iter","log"},"runtime_sha256":externalSHA(typedIROrdinaryLogRuntime),"operations":rows,"actual_inherited_stderr":true,"direct_user_os_owner":false,"supported_scope":"ordinary single entry source; pinned valid blocking inherited descriptors, deterministic zero header, no observed descriptor/resource/poller/clock or callback effects"}
 if r.plan.mixed!=nil{data["schema"]="go2rust-stock-ordinary-log/paired-v1";data["startup_action_order"]=r.actionOrder.actions;data["paired_archive_order_sha256"]=fmt.Sprintf("%x",r.actionOrder.fingerprint);data["direct_user_os_owner"]=true;data["supported_scope"]="ordinary paired flag/log entry; independent inherited stderr and explicit Exit; deterministic zero header; checked local lexical string format operands"}
 raw,err:=json.MarshalIndent(data,"","  ");if err!=nil{return err}
 root.WriteString("mod go_ordinary_log;\n");out[path]=typedIROrdinaryLogRuntime;out[receipt]=append(raw,'\n')
 return nil
}

