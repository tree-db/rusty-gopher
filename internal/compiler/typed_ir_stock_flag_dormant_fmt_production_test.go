package compiler

import (
 "bytes"
 "encoding/json"
 "os"
 "path/filepath"
 "reflect"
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
    n,e:=value.Read(os.Args[1])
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
