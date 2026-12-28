package compiler

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// This is the exact untouched original SDK test already measured by
// the independent source/physical frontier. Do not reconstruct it or
// infer its behavior from the nearby authored neutral fixtures.
func typedIRRecover2PinnedOriginal(t *testing.T)[]byte{
 t.Helper()
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true")
 root,err:=filepath.EvalSymlinks(runtime.GOROOT())
 if err!=nil||!filepath.IsAbs(root){t.Fatal("actual physical SDK root",err)}
 path:=filepath.Join(root,"test","recover2.go")
 info,err:=os.Lstat(path)
 if os.IsNotExist(err)&&os.Getenv("CI")!="true"&&os.Getenv("GITHUB_ACTIONS")!="true"{t.Skip("optional pinned original SDK source absent")}
 physical,e:=filepath.EvalSymlinks(path)
 if err!=nil||e!=nil||!info.Mode().IsRegular()||physical!=path{t.Fatal("actual pinned regular original source",err,e)}
 source,err:=typedIRReadableOfficialSourceRead(path,"31c06ba2dc1449a0dd51bef2b446461fcba93d67")
 if err!=nil||len(source)!=1251||fmt.Sprintf("%x",sha256.Sum256(source))!="f4e5ab71292999d98e8dc807f525770d4b531888fff1b06fab85a795b08c9848"{t.Fatal("different exact original SDK recover2 source",err)}
 t.Cleanup(func(){actual,e:=os.ReadFile(path);if e!=nil||!bytes.Equal(actual,source){t.Error("actual pinned original source changed",e)}})
 return source
}

func typedIRRecover2CompositionProgram(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner){
 t.Helper()
 typedIRMathPureTestProfile(t)
 dir:=t.TempDir()
 mod:=[]byte("module example.test/official-recover2\n\ngo 1.23\n")
 copySource:=[]byte(source)
 for name,data:=range map[string][]byte{"go.mod":mod,"main.go":copySource}{if err:=os.WriteFile(filepath.Join(dir,name),data,0600);err!=nil{t.Fatal(err)}}
 t.Cleanup(func(){for name,want:=range map[string][]byte{"go.mod":mod,"main.go":copySource}{actual,err:=os.ReadFile(filepath.Join(dir,name));if err!=nil||!bytes.Equal(actual,want){t.Error("actual selected source copy changed",name,err)}}})
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil{t.Fatal("actual original source load",err)}
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||q.stock!=stock||!stock.matches(p,q)||verifyTypedIR(p)!=nil||
    p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("actual ordinary checked and independently verified source composition",err)}
 return p,q
}

// Source-only complete original command proof before the separate
// first actual execution of untouched recover2. Every trap class
// retains its checked original operation and direct named owner.
func TestTypedIRUntouchedOfficialRecover2MixedComposition(t *testing.T){
 source:=string(typedIRRecover2PinnedOriginal(t))
 p,q:=typedIRRecover2CompositionProgram(t,source)
 if len(p.Functions)!=10{t.Fatal("different complete original source frame census")}
 prepare:=func()*typedIRRecoverPlan{
  t.Helper();var stage string
  plan:=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s})
  if plan==nil{t.Fatalf("actual complete original mixed runtime-error plan refused: %s",stage)}
  return plan
 }
 plan:=prepare()
 if plan.combinedInit==nil||!plan.combinedInit.matches(p,q)||plan.sliceIndexes==nil||
    plan.sliceIndexes.combinedInit!=plan.combinedInit||len(plan.sliceIndexes.sites)!=1||
    len(plan.sliceIndexes.views)!=2||len(plan.sliceIndexes.trapPrints)!=2||len(plan.sliceIndexes.observations)!=0||
    len(plan.sliceIndexes.headerSites)!=3||len(plan.interfaceFrames)!=3||len(plan.interfaceTrapSites)!=3||
    len(plan.divisions)!=1||len(plan.shifts)+len(plan.nilCalls)+len(plan.literals)!=0||
    len(plan.namedRegistrations)!=7||len(plan.errorProjections)!=1||len(plan.errorProjectionSites)!=2{
  t.Fatal("different complete actual original mixed runtime-error roster")
 }
 dataMakes:=plan.sliceIndexes.interfaceMakes
 if dataMakes==nil||len(dataMakes.frames)!=1||len(dataMakes.sites)!=1{t.Fatal("different actual independently checked finite map make roster")}
 stockSites,ok:=typedIRRecoverIndexSitesWithInit(p,q,plan.combinedInit)
 if !ok||len(stockSites)!=1{t.Fatal("different exact original canonical strings.Index roster")}
 var mapSite,indexSite typedIRRecoverSite
 for k,i:=range dataMakes.sites{
  if k.owner==nil||k.owner.Decl==nil||k.owner.Decl.Name.Name!="test6"||!dataMakes.matchesSite(p,k,i)||
     dataMakes.frames[k.owner]!=plan.interfaceFrames[k.owner]||i.Op!=IRMake||i.Type==plan.sliceIndexes.typ{
   t.Fatal("unrelated actual finite map make did not independently rejoin")
  }
  mapSite=k
 }
 for k:=range plan.sliceIndexes.sites{
  if k.owner==nil||k.owner.Decl==nil||k.owner.Decl.Name.Name!="test1"{t.Fatal("different exact original slice-index owner")}
  indexSite=k
 }
 if mapSite.owner==nil||indexSite.owner==nil{t.Fatal("missing actual distinct map and descriptor sites")}
 printOwners:=map[string]bool{}
 for at,i:=range plan.sliceIndexes.trapPrints{
  if at.owner==nil||at.owner.Decl==nil||printOwners[at.owner.Decl.Name.Name]||
     !plan.sliceIndexes.matchesTrapPrint(p,at,i){t.Fatal("different actual definite slice output consumer")}
  printOwners[at.owner.Decl.Name.Name]=true
  e:=irRustEmitter{p:p,fn:at.owner,interfaces:q,recoverPlan:plan,block:at.block,instructionIndex:at.index}
  body,handled,err:=e.recoverInstruction(i)
  if err!=nil||!handled||!strings.Contains(body,"verified Go slice view did not trap"){t.Fatal("actual impossible source consumer was not exact private unreachable",err)}
 }
 if !printOwners["test2"]||!printOwners["test3"]||len(printOwners)!=2{t.Fatal("different actual distinct definite invalid view source owners")}
 // The exact global index receipt is unchanged under a verifier-valid
 // change to an unrelated map make's original source occurrence. It
 // must nevertheless refuse this stale finite-map/source roster both
 // during whole preparation and at use. Restore the actual original.
 physical:=&mapSite.owner.Blocks[mapSite.block].Instrs[mapSite.index]
 oldSpan:=physical.Span;physical.Span.Start++
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("different actual map construction span must remain physical verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("different unrelated map make borrowed composed descriptor admission")}
 selected:=indexSite.owner.Blocks[indexSite.block].Instrs[indexSite.index]
 e:=irRustEmitter{p:p,fn:indexSite.owner,interfaces:q,recoverPlan:plan,block:indexSite.block,instructionIndex:indexSite.index}
 if code,handled,err:=e.recoverInstruction(selected);err==nil||!handled||code!=""{t.Fatal("unchanged exact original index borrowed stale unrelated map receipt")}
 physical.Span=oldSpan
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored actual original verified graph",err)}
 if restored:=prepare();restored.sliceIndexes==nil||restored.sliceIndexes.interfaceMakes==nil||len(restored.sliceIndexes.interfaceMakes.sites)!=1{t.Fatal("restored exact original mixed data/descriptor roster differs")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual complete original Go recover2 Rust source emission refused",err)}
 code:=string(p.Compiler.files["src/go/main.rs"])
 for marker,want:=range map[string]int{"recover_slice_index_out_of_range(":1,"recover_slice_high_out_of_range(":2,
  "recover_slice_low_out_of_range(":2,"recover_interface_assertion(":1,"recover_uncomparable_equality(":1,
  "recover_unhashable_map_key(":1,"recover_integer_divide_by_zero(":1,
  "verified Go slice view did not trap":2,".assert_error()":1,".error_text()":1}{
  if strings.Count(code,marker)!=want{t.Fatal("actual complete original typed language marker differs",marker,strings.Count(code,marker),want)}
 }
 if string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime{t.Fatal("actual shared Go recovery runtime absent")}
 // Actual legal source beside the precise new boundary must not
 // gain a map exception by type alone, or a transitive mixed owner
 // merely because the previous single-class owner proof allowed it.
 rows:=[]struct{name,source,stage string}{
  {"unrelated-map",strings.Replace(source,"func main() {\n","func main() {\n\t_ = make(map[int]int)\n",1),"exact finite ordinary interface map make roster under composed descriptor"},
  {"transitive-mixed-trap",strings.Replace(source,"\tvar x, y int\n\tprintln(x / y)\n}","\tdivideChild()\n}\n\nfunc divideChild() {\n\tvar x, y int\n\tprintln(x / y)\n}",1),"bounded mixed direct named language trap owners"},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  if row.source==source{t.Fatal("different actual adjacent source missing")}
  p,q:=typedIRRecover2CompositionProgram(t,row.source)
  var stage string
  if plan:=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s});plan!=nil||!strings.HasPrefix(stage,row.stage+":"){
   t.Fatal("adjacent legal source did not refuse at exact new independent boundary",stage)
  }
 })}
}
