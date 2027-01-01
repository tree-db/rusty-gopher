package compiler

import (
 "encoding/json"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "strings"
 "testing"
)

func typedIRTestingFmtRelativeRequireProfile(t *testing.T){
 t.Helper()
 if os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1"&&
  (runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"){
  t.Fatal("mandatory original unit relative fmt proof requires exact Go1.26.3 linux/amd64")
 }
 typedIRExampleProofProfile(t)
}

func typedIRTestingFmtRelativeFixture(t *testing.T,original map[string][]byte)(string,string){
 t.Helper()
 work,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(work){t.Fatal("different actual private original unit work root",err)}
 source:=filepath.Join(work,"source")
 if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
 typedIRNeutralFragmentWrite(t,source,original)
 typedIRExampleCoreRequireTree(t,source,original)
 return source,filepath.Join(work,"generated")
}

// Authored independent ordinary same-source unit positive, not the
// upstream Queue suite. The existing actual native/Rust debug/release
// unit verifier exercises the selected Test (not the dormant Example),
// the real generic record/method and same existing testing/iter startup.
func TestTypedIRTestingFmtRelativeOrdinaryNeutralParity(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 typedIRMathPureOriginalUnitParity(t,func(t *testing.T)typedIRMathUnitFixture{
  const module="example.invalid/relative-unit-cell"
  return typedIRMathUnitFixture{
   source:map[string]string{
    "go.mod":"module "+module+"\n\ngo 1.23\n",
    "cell.go":"package cell\n\ntype Cell[T any] struct{ Value T }\nfunc New[T any](v T) *Cell[T] { return &Cell[T]{Value:v} }\nfunc (c *Cell[T]) Get() T { return c.Value }\n",
    "cell_test.go":"package cell\nimport (\"fmt\"; \"testing\")\nfunc TestActualCell(t *testing.T) { if got:=New(7).Get(); got!=7 { t.Errorf(\"got %d, want %d\",got,7) } }\nfunc Example() {\n fmt.Println(New(7).Get())\n // Output: 7\n}\n",
   },
   roots:map[string]typedIRMathUnitTestRoot{"TestActualCell":{Name:"TestActualCell",Package:module,Go:"cell_test.go"}},
   nativePackage:module,stockIter:true,
  }
 })
}

// Real complete original Queue source through the actual ordinary
// public translation entry. Observe the actual first remaining gate;
// do not predict a specific later recovery/representation diagnostic.
// A different atomic refusal is not original unit runtime parity.
func TestTypedIROriginalQueueRelativeFmtOrdinaryEmission(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 donor,original:=typedIRExampleCoreOriginal(t)
 source,generated:=typedIRTestingFmtRelativeFixture(t,original)
 var first *Reject
 func(){
  defer func(){if x:=recover();x!=nil{r,ok:=x.(Reject);if !ok{panic(x)};first=&r}}()
  if rc:=runTypedIRWithOrdinaryResourcesLayout(source,"./queue",generated,"none","","unit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",false,false);rc!=0{
   t.Fatal("actual source-only original Queue ordinary typed translation",rc)
  }
 }()
 if first!=nil{
  if first.Code!="typed-ir-unsupported"||strings.TrimSpace(first.Detail)==""||
   first.Detail=="typed-ir external package initialization not yet lowered: fmt"{
   t.Fatal("original direct fmt edge did not advance from the measured boundary",first)
  }
  if _,e:=os.Lstat(generated);!os.IsNotExist(e){t.Fatal("unproved original Queue emitted crate",e)}
  t.Logf("actual distinct first original Queue typed refusal (not unit parity): code=%q path=%q line=%d column=%d detail=%q",first.Code,first.Path,first.Line,first.Column,first.Detail)
 }else{
 body,err:=os.ReadFile(filepath.Join(generated,"src","go_test_main.rs"));if err!=nil{t.Fatal(err)}
 const code="    crate::go_iter_startup::initialize();\n"
 actual:=string(body)
 if strings.Count(actual,code)!=1||!strings.Contains(actual,"fn main() {\n"+code+"    let suite = crate::go_testing::Suite::default();\n"){
  t.Fatal("different actual original test-harness startup ordering")
 }
 raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-typed-ir.json"));if err!=nil{t.Fatal(err)}
 var ir struct{Backend string;Files int;Roots int `json:"original_test_roots"`;Legacy *bool `json:"legacy_fallback"`}
 if err=json.Unmarshal(raw,&ir);err!=nil||ir.Backend!="typed-ir"||ir.Files!=3||ir.Roots!=10||ir.Legacy==nil||*ir.Legacy{
  t.Fatal("different actual original typed source/roots",err,string(raw))
 }
 raw,err=os.ReadFile(filepath.Join(generated,"go2rust-original-test-roots.json"));if err!=nil{t.Fatal(err)}
 var rootReceipt struct{Schema string;Roots []struct{Name,Package,Go string;Symbol IRSymbolID}}
 if err=json.Unmarshal(raw,&rootReceipt);err!=nil||rootReceipt.Schema!="go2rust-original-test-roots/v1"{t.Fatal(err,string(raw))}
 want:=[]string{"TestQueueEmpty","TestQueuePeek","TestQueueTryPeek","TestQueueEnqueue","TestQueueDequeue","TestQueueTryDequeue","TestQueueEach","TestQueueClear","TestQueueDequeueAll","TestQueuePeekAll"}
 names:=[]string{};symbols:=map[IRSymbolID]bool{}
 for _,row:=range rootReceipt.Roots{
  if row.Package!="github.com/zyedidia/generic/queue"||row.Go!="queue/queue_test.go"||row.Symbol==0||symbols[row.Symbol]{
   t.Fatal("different actual selected original Test source identity",row)
  }
  names=append(names,row.Name);symbols[row.Symbol]=true
 }
 if !reflect.DeepEqual(names,want){t.Fatal("different exact original unit root order",names)}
 raw,err=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"));if err!=nil{t.Fatal(err)}
 var manifest struct{Schema,Backend string;Files []struct{Go,Rust,Package,Role,SHA256 string}}
 if err=json.Unmarshal(raw,&manifest);err!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=3{t.Fatal(err,string(raw))}
 expected:=map[string]string{"list/list.go":"production","queue/queue.go":"production","queue/queue_test.go":"test"}
 seen:=map[string]bool{}
 for _,row:=range manifest.Files{
  if seen[row.Go]||expected[row.Go]!=row.Role||original[row.Go]==nil||row.SHA256!=externalSHA(original[row.Go])||
   row.Package!="github.com/zyedidia/generic/"+strings.SplitN(row.Go,"/",2)[0]||
   row.Rust!="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"{
   t.Fatal("different actual original selected source counterpart",row)
  }
  seen[row.Go]=true
  if st,e:=os.Lstat(filepath.Join(generated,filepath.FromSlash(row.Rust)));e!=nil||!st.Mode().IsRegular(){t.Fatal("missing actual physical Rust counterpart",row,e)}
 }
 t.Log("actual unchanged original Queue source emission only; native/Rust original parity not qualified")
 }
 typedIRExampleCoreRequireTree(t,source,original);typedIRExampleCoreRequireTree(t,donor,original)
 // Same real original source in a new copy with one extra physical blank
 // import. Aggregate dependency closure may remain identical; the
 // actual ordinary final source-edge admission must still fail.
 t.Run("extra-blank-import-retains-ordinary-refusal",func(t *testing.T){
  copied:=map[string][]byte{}
  for k,v:=range original{copied[k]=v}
  copied["queue/zz_rg_private_blank_fmt_test.go"]=[]byte("package queue\nimport _ \"fmt\"\n")
  src,dst:=typedIRTestingFmtRelativeFixture(t,copied)
  if p,e:=loadTypedIR(src,"./queue","unit");e!=nil||p==nil{t.Fatal("actual independent Go-valid copied source",e)}
  var rejection *Reject
  func(){
   defer func(){if x:=recover();x!=nil{r,ok:=x.(Reject);if !ok{panic(x)};rejection=&r}}()
   rc:=runTypedIRWithOrdinaryResourcesLayout(src,"./queue",dst,"none","","unit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",false,false)
   t.Fatalf("unowned blank fmt edge returned without structured refusal (status %d)",rc)
  }()
  if rejection==nil||rejection.Code!="typed-ir-unsupported"||rejection.Detail!="typed-ir external package initialization not yet lowered: fmt"{
   t.Fatal("different actual unchanged ordinary fmt refusal",rejection)
  }
  if _,e:=os.Lstat(dst);!os.IsNotExist(e){t.Fatal("unproved copied original emitted crate",e)}
  typedIRExampleCoreRequireTree(t,src,copied);typedIRExampleCoreRequireTree(t,donor,original)
 })
}

func TestTypedIRTestingFmtRelativeReceiptRefusals(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 donor,original:=typedIRExampleCoreOriginal(t)
 source,_:=typedIRTestingFmtRelativeFixture(t,original)
 p,err:=loadTypedIR(source,"./queue","unit");if err!=nil{t.Fatal(err)}
 proof,q,err:=rgUnitDormantFmtPrepare(p);if err!=nil||proof==nil||q==nil{t.Fatal(err)}
 e:=irRustEmitter{p:p,interfaces:q}
 receipt,err:=prepareTypedIRTestingFmtRelativeStartup(e,proof.owner,proof.imported)
 if err!=nil||receipt==nil||q.ownsStandardImport(proof.owner.Type,proof.imported){t.Fatal("different actual local relative receipt",err)}
 if _,err=prepareTypedIRTestingFmtRelativeStartup(e,p.SourcePackage(p.InitPackages[0]),proof.imported);err==nil{
  t.Fatal("changed actual local importer acquired source receipt")
 }
 oldOrder:=p.InitPackages
 p.InitPackages=append([]IRPackageID(nil),oldOrder...)
 p.InitPackages[0],p.InitPackages[1]=p.InitPackages[1],p.InitPackages[0]
 stale:=receipt.revalidate(e);p.InitPackages=oldOrder
 if stale==nil||receipt.revalidate(e)!=nil{t.Fatal("copied local order did not refuse/restore",stale)}
 oldUses,hadUses:=q.standardUses[proof.owner.Type]
 changedUses:=map[*types.Package]bool{}
 for dep,used:=range oldUses{changedUses[dep]=used}
 changedUses[proof.imported]=true;q.standardUses[proof.owner.Type]=changedUses
 stale=receipt.revalidate(e)
 if hadUses{q.standardUses[proof.owner.Type]=oldUses}else{delete(q.standardUses,proof.owner.Type)}
 if stale==nil||receipt.revalidate(e)!=nil{t.Fatal("changed direct operation ledger did not refuse/restore",stale)}
 p.exampleSourceProofMode=true;stale=receipt.revalidate(e);p.exampleSourceProofMode=false
 if stale==nil||receipt.revalidate(e)!=nil{t.Fatal("mixed private Example scope did not refuse/restore",stale)}
 if err=receipt.consume(e,p.SourcePackage(p.InitPackages[0]),proof.imported);err==nil{t.Fatal("different actual importer consumed receipt")}
 if err=receipt.consume(e,proof.owner,proof.imported);err!=nil{t.Fatal(err)}
 if err=receipt.consume(e,proof.owner,proof.imported);err==nil{t.Fatal("duplicate actual relative consumption")}
 if err=receipt.observeMain(e,"fn main() {\n    let suite = crate::go_testing::Suite::default();\n");err==nil{
  t.Fatal("missing actual existing iter action accepted")
 }
 if err=receipt.finish(e,map[string][]byte{});err==nil{t.Fatal("missing actual emitted original harness accepted")}
 if q.standardUses[proof.owner.Type][proof.imported]||q.ownsStandardImport(proof.owner.Type,proof.imported){t.Fatal("relative receipt leaked into standard operation ownership")}
 typedIRExampleCoreRequireTree(t,source,original);typedIRExampleCoreRequireTree(t,donor,original)
}
