package compiler

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

// Authored source controls, not upstream application source. The
// dormant base-7 wrapper and lower-case formatter deliberately differ
// from the observed original application.
const typedIRFlagRedundantValue = `package value

import "fmt"
import "strconv"

func Optional(s string) (uint64,error) { return strconv.ParseUint(s,7,32) }
func Render(n uint64) string { return fmt.Sprintf("number:%x",n) }
`
const typedIRFlagRedundantMain = `package main

import (
 "flag"
 "fmt"
 "os"
 "strconv"
 "example.invalid/typed-flag-command/value"
)
var marker = "ready"
func main() {
 show := flag.Bool("show",false,"show marker")
 flag.Parse()
 if *show { fmt.Println(marker); os.Exit(0) }
 if len(os.Args)!=2 { fmt.Println("need value"); os.Exit(1) }
 n,err := strconv.ParseUint(os.Args[1],10,64)
 if err!=nil { fmt.Println("invalid"); os.Exit(1) }
 fmt.Println(value.Render(n))
 os.Exit(0)
}
`

func TestTypedIRFlagRedundantStrconvActualSourceAndCopiedProof(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 root:=filepath.Join(t.TempDir(),"source")
 typedIRFlagOrdinaryFixture(t,root,typedIRFlagRedundantMain)
 if err:=os.WriteFile(filepath.Join(root,"value","value.go"),[]byte(typedIRFlagRedundantValue),0600);err!=nil{t.Fatal(err)}
 before:=typedIRFlagOrdinaryTree(t,root)
 p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatal(err)}
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||s.flagBool==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary redundant source",err)}
 flag:=s.flagBool;cut:=flag.boundary.redundant
 if cut==nil||cut.dormant.Name()!="Optional"||cut.closureCount==0||cut.edge.source.Path()!="example.invalid/typed-flag-command/value"||
  cut.active!=p.SourcePackage(flag.plan.entry.Package).Type||cut.number!=q.nativeNumError||!q.ownsStandardImport(cut.edge.source,cut.edge.dep)||
  q.standardUses[cut.edge.source][cut.edge.dep]||cut.number.owners[cut.edge.source]||!cut.number.owners[cut.active]||
  !q.standardUses[cut.active][cut.edge.dep]||!q.ownsStandardImport(cut.active,cut.edge.dep)||flag.revalidate()!=nil{
  t.Fatal("relative dormant edge was not separately sealed")
 }
 actions:=s.initializationActions()
 if len(actions)!=2||actions[0]!=s.iterStartup||actions[1]!=flag||len(flag.boundary.prior)!=1||flag.dueFor(cut.edge.id){
  t.Fatal("relative edge changed real startup action/init order")
 }
 check:=func(label string,mutate,restore func()){
  t.Helper();mutate()
  ordinary:=verifyTypedIR(p)
  owned:=q.ownsStandardImport(cut.edge.source,cut.edge.dep)
  stale:=flag.revalidate()
  restore()
  if ordinary!=nil||owned||stale==nil||flag.revalidate()!=nil||!q.ownsStandardImport(cut.edge.source,cut.edge.dep){
   t.Fatal("copied source/IR or owner mutation not rejected/restored",label,ordinary,owned,stale)
  }
 }
 g:=s.bindings.Graph
 check("dormant source acquired instance",func(){g.byOrigin[cut.dormant]=[]IRInstanceID{cut.entry.Instance}},func(){delete(g.byOrigin,cut.dormant)})
 check("same earlier fmt operation no longer owned",func(){delete(q.standardUses[cut.edge.source],cut.console)},func(){q.standardUses[cut.edge.source][cut.console]=true})
 check("active entry ParseUint no longer owned",func(){delete(q.standardUses[cut.active],cut.edge.dep)},func(){q.standardUses[cut.active][cut.edge.dep]=true})
 originalBox:=cut.number.box
 var otherDynamic *typedIRDynamicType
 for _,d:=range q.dynamic{if d!=nil&&d.ID!=originalBox.Dynamic.ID{otherDynamic=d;break}}
 if otherDynamic==nil{t.Fatal("missing independent existing alternate dynamic box holder")}
 swapped:=*originalBox;swapped.Dynamic=otherDynamic
 check("active NumError same planner different dynamic holder",func(){cut.number.box=&swapped},func(){cut.number.box=originalBox})
 row:=p.StockProfile.packages["fmt"]
 check("copied stock metadata loses alternate dependency",func(){
  changed:=row;changed.Imports=nil
  for _,path:=range row.Imports{if path!="strconv"{changed.Imports=append(changed.Imports,path)}}
  p.StockProfile.packages["fmt"]=changed
 },func(){p.StockProfile.packages["fmt"]=row})
 flag.ready=false
 owned:=q.ownsStandardImport(cut.edge.source,cut.edge.dep)
 flag.ready=true
 if owned||flag.revalidate()!=nil{t.Fatal("relative source grant acquired without actual ready flag action")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored complete ordinary emission",err)}
 var receipt struct{Relative struct{Source,Stock,Via,Active string;ClosureCount int `json:"relative_stock_closure_count"`;ActionAdded bool `json:"stock_action_added"`;CallEmitted bool `json:"dormant_source_call_emitted"`} `json:"redundant_source_startup_edge"`}
 if err=json.Unmarshal(p.Compiler.files["go2rust-stock-flag-bool.json"],&receipt);err!=nil||
  receipt.Relative.Source!=cut.edge.source.Path()||receipt.Relative.Stock!="strconv"||receipt.Relative.Via!="fmt"||
  receipt.Relative.Active!=cut.active.Path()||receipt.Relative.ClosureCount!=cut.closureCount||
  receipt.Relative.ActionAdded||receipt.Relative.CallEmitted||!reflect.DeepEqual(typedIRFlagOrdinaryTree(t,root),before){
  t.Fatal("actual emitted relative source receipt",err,receipt)
 }
}

func TestTypedIRFlagRedundantStrconvAdjacentRefusals(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 noActive:=strings.Replace(typedIRFlagRedundantMain," \"strconv\"\n","",1)
 noActive=strings.Replace(noActive," n,err := strconv.ParseUint(os.Args[1],10,64)\n if err!=nil { fmt.Println(\"invalid\"); os.Exit(1) }"," n := uint64(15)",1)
 blank:=strings.Replace(typedIRFlagRedundantValue,"import \"strconv\"","import _ \"strconv\"",1)
 blank=strings.Replace(blank,"func Optional(s string) (uint64,error) { return strconv.ParseUint(s,7,32) }\n","",1)
 for _,row:=range []struct{name,main,value,detail string}{
  {"another-lexical-member",typedIRFlagRedundantMain,typedIRFlagRedundantValue+"\nfunc Extra() error { return strconv.ErrSyntax }\n","missing independently admitted flag startup baseline edge"},
  {"another-local-reference",typedIRFlagRedundantMain,typedIRFlagRedundantValue+"\nfunc Extra(s string) (uint64,error) { return Optional(s) }\n","missing independently admitted flag startup baseline edge"},
  {"blank-import",typedIRFlagRedundantMain,blank,"missing independently admitted flag startup baseline edge"},
  {"earlier-live-initializer",typedIRFlagRedundantMain,typedIRFlagRedundantValue+"\nvar marker = \"earlier\"\n","earlier live local initializer"},
  {"no-active-entry-parse",noActive,typedIRFlagRedundantValue,"missing independently admitted flag startup baseline edge"},
 }{t.Run(row.name,func(t *testing.T){
  dir:=t.TempDir();root:=filepath.Join(dir,"source")
  typedIRFlagOrdinaryFixture(t,root,row.main)
  if err:=os.WriteFile(filepath.Join(root,"value","value.go"),[]byte(row.value),0600);err!=nil{t.Fatal(err)}
  before:=typedIRFlagOrdinaryTree(t,root)
  p,err:=loadTypedIR(root,".","omit");if err!=nil||p==nil{t.Fatal("genuine Go-valid adjacent control",err)}
  generated:=filepath.Join(dir,"refused")
  var rejection *Reject
  func(){
   defer func(){if x:=recover();x!=nil{r,ok:=x.(Reject);if !ok{panic(x)};rejection=&r}}()
   rc:=runTypedIRWithOrdinaryResourcesLayout(root,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",false,false)
   t.Fatalf("unexpected actual source result %d",rc)
  }()
  if rejection==nil||rejection.Code!="typed-ir-unsupported"||!strings.Contains(rejection.Detail,row.detail){t.Fatal("different actual atomic refusal",fmt.Sprint(rejection))}
  if _,err:=os.Lstat(generated);!os.IsNotExist(err)||!reflect.DeepEqual(typedIRFlagOrdinaryTree(t,root),before){t.Fatal("changed source or emitted partial crate",err)}
 })}
}
