package compiler

import (
 "bytes"
 "encoding/json"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

// Independent stock-free source variations use a dormant aliased fmt
// declaration with an unrelated signature and another dormant body.
// The entry uses the actual existing returned numeric/error format
// owner, and retains the existing literal Println and writable flag
// runtime. No original application name or output is used.
const typedIRDormantFmtProductMain = `package main
import ("flag";"fmt";"os";"example.invalid/typed-flag-command/value")
var caption = "ready"
func main(){
    mode:=flag.Bool("mode",false,"mode")
    flag.Parse()
    if *mode { fmt.Printf("caption:%s\n",caption);os.Exit(0) }
    if len(os.Args)!=2 { fmt.Println("need input");os.Exit(1) }
    raw:=os.Args[1]
    n,e:=value.Read(raw)
    if e!=nil { fmt.Printf("bad:%v\n",e);os.Exit(1) }
    fmt.Printf("n:%d\n",n);os.Exit(0)
}
`

func TestTypedIRFlagDormantFmtActualSourceAndCopiedProof(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 root:=filepath.Join(t.TempDir(),"source")
 typedIRFlagOrdinaryFixture(t,root,typedIRDormantFmtProductMain)
 if err:=os.WriteFile(filepath.Join(root,"value","value.go"),[]byte(typedIRDormantFmtValueB),0600);err!=nil{t.Fatal(err)}
 before:=typedIRFlagOrdinaryTree(t,root)
 p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatal(err)}
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||s.flagBool==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary retained fmt source",err)}
 flag:=s.flagBool;r:=flag.boundary;d:=r.dormantFmt
 if d==nil||d.source==nil||d.effects==nil||r.redundant!=nil||len(d.source.dormant)!=2||len(d.source.calls)!=2||
  d.source.edge!=d.effects.edge||len(d.effects.earlierClosure)!=61||d.effects.iter!=s.iterStartup||
  !reflect.DeepEqual(d.effects.due,r.order)||!reflect.DeepEqual(d.effects.due,r.priorIterDue)||
  q.standardUses[d.source.edge.source][d.source.edge.dep]||!q.ownsStandardImport(d.source.edge.source,d.source.edge.dep)||
  !q.standardUses[d.source.edge.source][d.source.number]||!q.ownsStandardImport(d.source.edge.source,d.source.number)||
  !q.standardUses[d.source.entry.Type][d.source.edge.dep]||!q.ownsStandardImport(d.source.entry.Type,d.source.edge.dep)||
  flag.revalidate()!=nil{t.Fatal("different final independently owned nonredundant source startup receipt")}
 actions:=s.initializationActions()
 if len(actions)!=2||actions[0]!=s.iterStartup||actions[1]!=flag||!s.iterStartup.dueFor(d.source.edge.id)||
  flag.dueFor(d.source.edge.id)||!flag.dueFor(r.owner){t.Fatal("different original real iter then flag due order")}
 check:=func(label string,mutate,restore func()){
  t.Helper();mutate()
  ordinary:=verifyTypedIR(p);owned:=q.ownsStandardImport(d.source.edge.source,d.source.edge.dep);stale:=flag.revalidate()
  restore()
  if ordinary!=nil||owned||stale==nil||flag.revalidate()!=nil||!q.ownsStandardImport(d.source.edge.source,d.source.edge.dep){
   t.Fatal("copied independent dormant source/effect receipt accepted",label,ordinary,owned,stale)
  }
 }
 g:=s.bindings.Graph;fn:=d.source.dormant[0]
 check("dormant source demand",func(){g.byOrigin[fn]=[]IRInstanceID{r.nomination.entry.Instance}},func(){delete(g.byOrigin,fn)})
 check("missing independent actual earlier number operation",func(){delete(q.standardUses[d.source.edge.source],d.source.number)},func(){q.standardUses[d.source.edge.source][d.source.number]=true})
 check("missing independent actual entry formatter",func(){delete(q.standardUses[d.source.entry.Type],d.source.stock)},func(){q.standardUses[d.source.entry.Type][d.source.stock]=true})
 if len(d.effects.printf)==0{t.Fatal("missing prior checked actual formatted operations")}
 fmtSite:=d.effects.printf[0];key:=typedIRFmtSite{fn:fmtSite.f,format:fmtSite.call.op.Inputs[0],pack:fmtSite.call.op.Inputs[1],symbol:fmtSite.call.op.Symbol}
 pieces,ok:=q.fmtPieces[key]
 if !ok{t.Fatal("missing actual prepared formatter site")}
 check("missing independent prepared formatter pieces",func(){delete(q.fmtPieces,key)},func(){q.fmtPieces[key]=pieces})
 oldDue:=s.iterStartup.due
 check("wrong original earlier due",func(){s.iterStartup.due=[]IRPackageID{r.owner}},func(){s.iterStartup.due=oldDue})
 stock:=p.StockProfile.packages["fmt"]
 check("changed actual fmt predecessor",func(){
  changed:=stock;changed.Imports=nil
  for _,name:=range stock.Imports{if name!="slices"{changed.Imports=append(changed.Imports,name)}}
  p.StockProfile.packages["fmt"]=changed
 },func(){p.StockProfile.packages["fmt"]=stock})
 flag.ready=false;owned:=q.ownsStandardImport(d.source.edge.source,d.source.edge.dep);flag.ready=true
 if owned||flag.revalidate()!=nil{t.Fatal("dormant import obtained independent startup authority without ready flag")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("restored ordinary emission",err)}
 var receipt struct{
  Existing any `json:"redundant_source_startup_edge"`
  Dormant *struct{Source,Stock,Active string;Closure int `json:"original_stock_closure_count"`;Retained bool `json:"source_import_retained"`;Action bool `json:"stock_action_added"`;Emitted bool `json:"dormant_source_call_emitted"`} `json:"dormant_source_startup_edge"`
  Order []string `json:"startup_action_order"`
 }
 if err=json.Unmarshal(p.Compiler.files["go2rust-stock-flag-bool.json"],&receipt);err!=nil||receipt.Existing!=nil||
  receipt.Dormant==nil||receipt.Dormant.Source!=d.source.edge.source.Path()||receipt.Dormant.Stock!="fmt"||
  receipt.Dormant.Active!=d.source.entry.Type.Path()||receipt.Dormant.Closure!=len(d.effects.earlierClosure)||!receipt.Dormant.Retained||
  receipt.Dormant.Action||receipt.Dormant.Emitted||!reflect.DeepEqual(receipt.Order,[]string{"iter","flag"})||
  !reflect.DeepEqual(typedIRFlagOrdinaryTree(t,root),before){t.Fatal("wrong emitted actual dormant startup receipt",err)}
 body:=p.Compiler.files["src/main.rs"]
 iterAt,flagAt:=bytes.Index(body,[]byte("crate::go_iter_startup::initialize();")),bytes.Index(body,[]byte("crate::go_typed_flag_bool::initialize_flag_command("))
 if iterAt<0||flagAt<=iterAt||bytes.Count(body,[]byte("crate::go_typed_flag_bool::initialize_flag_command("))!=1{t.Fatal("missing exact original emitted action chronology")}
}

func TestTypedIRFlagDormantFmtInlineIndexRefused(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 const sampled="    raw:=os.Args[1]\n    n,e:=value.Read(raw)"
 const inline="    n,e:=value.Read(os.Args[1])"
 if strings.Count(typedIRDormantFmtProductMain,sampled)!=1{t.Fatal("different sampled ordinary positive fixture")}
 main:=strings.Replace(typedIRDormantFmtProductMain,sampled,inline,1)
 root:=filepath.Join(t.TempDir(),"source")
 typedIRFlagOrdinaryFixture(t,root,main)
 if err:=os.WriteFile(filepath.Join(root,"value","value.go"),[]byte(typedIRDormantFmtValueB),0600);err!=nil{t.Fatal(err)}
 before:=typedIRFlagOrdinaryTree(t,root)
 p,err:=loadTypedIR(root,".","omit");if err!=nil||p==nil{t.Fatal("actual Go-valid adjacent inline-index source",err)}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual adjacent graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil||inventory==nil{t.Fatal("actual adjacent inventory",err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0||inventory.validate()!=nil{t.Fatal("different actual adjacent ordinary inventory",err)}
 q:=inventory.q
 sites:=rgPrivatePrintfSites(t,q)
 if len(sites)!=3{t.Fatal("different actual adjacent formatted source census",len(sites))}
 scalar:=map[byte]bool{};refused:=0
 for _,site:=range sites{
  receipt,e:=typedIRNumErrorPrintfSource(q,site.f,site.op)
  if e==nil{
   if receipt==nil||receipt.tuple!=nil||(receipt.verb!='s'&&receipt.verb!='d')||scalar[receipt.verb]{t.Fatal("different actual adjacent scalar format receipt")}
   scalar[receipt.verb]=true;continue
  }
  if receipt!=nil||e.Error()!="NumError Printf source exact returned local NumError tuple source"{t.Fatal("different actual adjacent error format source refusal",e)}
  if len(site.op.Inputs)!=2{t.Fatal("different actual adjacent format inputs")}
  pack,ok:=typedIRNumErrorTupleResult(site.f,site.op.Inputs[1])
  if !ok||pack.op.Op!=IRComposite||len(pack.op.Inputs)!=1{t.Fatal("different actual adjacent error pack")}
  box,ok:=typedIRNumErrorTupleResult(site.f,pack.op.Inputs[0])
  if !ok||box.op.Op!=IRBox||len(box.op.Inputs)!=1{t.Fatal("different actual adjacent error box")}
  load,ok:=typedIRNumErrorTupleResult(site.f,box.op.Inputs[0])
  if !ok||load.op.Op!=IRLoad||len(load.op.Results)!=1{t.Fatal("different actual adjacent error load")}
  tuple,e:=typedIRDirectNumErrorTupleSource(q,site.f,load.op,load.op.Results[0])
  if tuple!=nil||e==nil||e.Error()!="returned NumError tuple actual sampled caller string source"{t.Fatal("different actual exact inline-index source veto",e)}
  refused++
 }
 if refused!=1||!scalar['s']||!scalar['d']{t.Fatal("different adjacent actual source role census",refused,scalar)}
 rgPrivatePrintfUntouched(t,p,inventory)
 generated:=filepath.Join(filepath.Dir(root),"refused")
 var rejection *Reject
 func(){
  defer func(){if recovered:=recover();recovered!=nil{
   actual,ok:=recovered.(Reject);if !ok{panic(recovered)}
   rejection=&actual
  }}()
  rc:=runTypedIRWithOrdinaryResourcesLayout(root,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",false,false)
  t.Fatalf("unsupported inline-index source returned without structured Reject (status %d)",rc)
 }()
 if rejection==nil||rejection.Code!="typed-ir-unsupported"||rejection.Detail==""{t.Fatal("different actual ordinary inline-index refusal",rejection)}
 t.Logf("actual adjacent ordinary inline-index source refusal: %s",rejection.Detail)
 if _,e:=os.Lstat(generated);!os.IsNotExist(e)||!reflect.DeepEqual(typedIRFlagOrdinaryTree(t,root),before){t.Fatal("atomic unproved inline-index source changed source or emitted crate",e)}
}
