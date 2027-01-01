package compiler

// Private source-only composition test for the exact closed Printf pack
// receipt and existing returned NumError source custody. This does not
// add a closed-effects hook, install a stock provider, emit or run Rust.
import (
 "go/types"
 "reflect"
 "strings"
 "testing"
)

const rgPrivatePrintfMain=`package main
import (
 "fmt"
 "example.invalid/native-tuple-source/radix"
)
var caption = "ready"
func main(){
 before := "other"
 _, spare := radix.Decode(before)
 _ = spare
 fmt.Printf("caption:%s\n", caption)
 input := "invalid"
 number, err := radix.Decode(input)
 if err != nil {
  fmt.Printf("failure:%v\n", err)
  return
 }
 fmt.Printf("number:%d\n", number)
}
`
type rgPrivatePrintfPhysical struct{
 f *IRFunction
 block IRBlockID
 row int
 op IRInstr
}
func rgPrivatePrintfSites(t *testing.T,q *typedIRInterfacePlanner)[]rgPrivatePrintfPhysical{
 t.Helper()
 actual,err:=q.actualStockPackage("fmt")
 if err!=nil||actual==nil||!actual.Complete(){t.Fatal("actual canonical fmt",err)}
 want:=actual.Scope().Lookup("Printf")
 var sites []rgPrivatePrintfPhysical
 for _,f:=range q.program.Functions{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Symbol!=0&&int(op.Symbol)<len(q.program.Symbols)&&q.program.Symbols[op.Symbol].Object==want&&op.Op==IRCall{
   sites=append(sites,rgPrivatePrintfPhysical{f,block.ID,j,typedIRInterfaceInventoryCloneInstruction(op)})
  }
 }}}
 return sites
}
func rgPrivatePrintfInventory(t *testing.T,main string)(*IRProgram,*typedIRInterfaceInventory){
 t.Helper();p:=rgPrivateTupleLoad(t,main,rgPrivateTupleLibrary)
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual closed-effect graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b)
 if err!=nil||inventory==nil{t.Fatal("actual complete inventory",err)}
 roots,err:=inventory.localRoots()
 if err!=nil||len(roots)!=0||inventory.validate()!=nil{t.Fatal("actual bounded ordinary inventory",err)}
 return p,inventory
}
func rgPrivatePrintfUntouched(t *testing.T,p *IRProgram,i *typedIRInterfaceInventory){
 t.Helper()
 q:=i.q
 if q.stock!=nil||q.nativeReturned!=nil||q.directFamilies!=nil||q.nativeReturnBuilding||
  len(q.standardUses)!=0||len(q.fmtPieces)!=0||len(p.Compiler.files)!=0||i.validate()!=nil{
  t.Fatal("source-only Printf probe gained producer/formatter/startup authority")
 }
}
func rgPrivatePrintfPiece(t *testing.T,format string,verb byte)[]typedIRFmtPiece{
 t.Helper();pieces,err:=parseTypedIRFmtMode(format,1,false)
 if err!=nil{t.Fatal(err)}
 count:=0
 for _,piece:=range pieces{if piece.index>=0{
  count++
  if piece.index!=0||piece.spec.verb!=verb||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{t.Fatal("different existing plain formatter directive",piece)}
 }}
 if count!=1{t.Fatal("different actual literal directive count")}
 return pieces
}

// Observe the strict source and immutable actual pack in a private
// validated inventory before any producer proof, then independently
// check that this old product still refuses the composed source. A
// detached receipt must not substitute for the final stock transaction.
func TestTypedIRPrivateNumErrorPrintfSourceComposition(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,i:=rgPrivatePrintfInventory(t,rgPrivatePrintfMain);q:=i.q
 sites:=rgPrivatePrintfSites(t,q)
 if len(sites)!=3{t.Fatal("actual three disjoint Printf source sites")}
 formats:=[]string{"caption:%s\n","failure:%v\n","number:%d\n"}
 verbs:=[]byte{'s','v','d'}
 receipts:=make([]*rgPrivateNumErrorPrintfReceipt,0,3)
 for j,at:=range sites{
  r,err:=rgPrivateNumErrorPrintfSource(q,at.f,at.op)
  if err!=nil||r==nil||r.verb!=verbs[j]||!reflect.DeepEqual(r.pieces,rgPrivatePrintfPiece(t,formats[j],verbs[j]))||
   (r.tuple!=nil)!=(verbs[j]=='v')||r.revalidateSource()!=nil{
   t.Fatal("actual private closed formatted source role",j,err)
  }
  if r.tuple!=nil{
   // Independently rejoin the actual one-value error pack and its
   // actual lexical source load to the generic returned tuple receipt.
   if len(at.op.Inputs)!=2{t.Fatal("actual formatted input role")}
   pack,ok:=rgPrivateTupleResult(at.f,at.op.Inputs[1])
   if !ok||pack.op.Op!=IRComposite||len(pack.op.Inputs)!=1{t.Fatal("actual one-value pack")}
   box,ok:=rgPrivateTupleResult(at.f,pack.op.Inputs[0])
   if !ok||box.op.Op!=IRBox||len(box.op.Inputs)!=1{t.Fatal("actual error box")}
   load,ok:=rgPrivateTupleResult(at.f,box.op.Inputs[0])
   if !ok||load.op.Op!=IRLoad{t.Fatal("actual error source load")}
   tuple,err:=rgPrivateDirectNumErrorTupleSource(q,at.f,load.op,load.op.Results[0])
   if err!=nil||tuple==nil||!reflect.DeepEqual(tuple,r.tuple)||tuple.base!=7||tuple.bitSize!=64||
    tuple.outer.op.Results[1]!=tuple.write.Value||!reflect.DeepEqual(tuple.inner.op.Results,tuple.returned.Inputs){
    t.Fatal("actual selected percent-v load/physical tuple identity",err)
   }
  }
  if r.revalidatePrepared(nil)==nil{t.Fatal("provisional source receipt claims an unprepared final stock owner")}
  receipts=append(receipts,r)
  rgPrivatePrintfUntouched(t,p,i)
 }
 // The private helper is not a closed-effects hook. The untouched
 // product must still reject the exact whole selected source.
 if e:=typedIRNativeReturnedClosedEffects(q);e==nil||!strings.Contains(e.Error(),"unproved opaque interface operation"){
  t.Fatal("private proof changed current closed effects",e)
 }
 rgPrivatePrintfUntouched(t,p,i)
 candidate:=rgPrivateTupleLoad(t,rgPrivatePrintfMain,rgPrivateTupleLibrary)
 _,_,e:=typedIRErrorsJoinPrepareOrdinary(candidate)
 if e==nil||!strings.Contains(e.Error(),"native fmt direct result 2 has an unresolved dynamic family")||len(candidate.Compiler.files)!=0{
  t.Fatal("different existing complete ordinary first refusal",e)
 }

 // Two separate authentic existing final transactions check the two
 // sides without pretending they were joined for the new candidate.
 // The default Println actual native NumError family prepares normally.
 old:=rgPrivateTupleLoad(t,rgPrivateTupleMain,rgPrivateTupleLibrary)
 nq,ns,e:=typedIRErrorsJoinPrepareOrdinary(old)
 if e!=nil||nq==nil||ns==nil||nq.stock!=ns||nq.nativeReturned==nil||nq.nativeNumError==nil||
  len(nq.nativeReturned.receipts)!=1||nq.nativeReturned.revalidate(ns)!=nil||verifyTypedIR(old)!=nil||len(old.Compiler.files)!=0{
  t.Fatal("existing actual final returned NumError default-format owner",e)
 }
 nr:=nq.nativeReturned.receipts[0]
 if nr.ordinal!=1||nr.contract==nil||nr.contract.provider==nil||nr.contract.provider.dynamicID()!=nq.nativeNumError.pointerID||
  !nq.demanded[nq.nativeNumError.errorKey]||nq.nativeNumError.box==nil||nq.nativeNumError.box.Dynamic==nil||
  nq.nativeNumError.box.Dynamic.ID!=nq.nativeNumError.pointerID{
  t.Fatal("different actual existing native returned Error method authority")
 }
 // Separately exercise the already owned existing actual literal %v
 // formatted domain using the unrelated canonical native errorString.
 // No NumError family or tuple permission is inferred from this.
 formatted:=rgPrivateTupleLoad(t,`package main
import ("fmt";"errors")
func main(){ err:=errors.New("plain");fmt.Printf("failure:%v\n",err) }
`,rgPrivateTupleLibrary)
 fq,fs,e:=typedIRErrorsJoinPrepareOrdinary(formatted)
 if e!=nil||fq==nil||fs==nil||fq.stock!=fs||fq.nativeReturned!=nil||verifyTypedIR(formatted)!=nil||len(formatted.Compiler.files)!=0{
  t.Fatal("existing actual final plain formatted error domain",e)
 }
 ss:=rgPrivatePrintfSites(t,fq)
 if len(ss)!=1||len(ss[0].op.Inputs)!=2{t.Fatal("actual existing direct formatted sink")}
 site:=ss[0]
 plan,e:=fq.standardInterfaceCall(site.op.Symbol)
 if e!=nil||plan==nil||plan.kind!=typedIRStdPrintf||!fq.ownsStandardImport(formatted.SourcePackage(site.f.Package).Type,formatted.Symbols[site.op.Symbol].Object.Pkg()){t.Fatal("existing actual final fmt owner",e)}
 key:=typedIRFmtSite{fn:site.f,format:site.op.Inputs[0],pack:site.op.Inputs[1],symbol:site.op.Symbol}
 pieces,yes:=fq.fmtPieces[key]
 if !yes||!reflect.DeepEqual(pieces,rgPrivatePrintfPiece(t,"failure:%v\n",'v')){t.Fatal("existing actual final percent-v domain row")}
 domain,e:=fq.nativeFmtDomainCensus(site.f)
 if e!=nil{t.Fatal(e)}
 domain.plan=plan
 args,e:=domain.packedValues(site.op.Inputs[1])
 if e!=nil||len(args)!=1{t.Fatal("existing actual final packed error operand",e)}
 for _,piece:=range pieces{if piece.index>=0{spec:=piece.spec;domain.spec=&spec
  if e:=domain.value(args[piece.index]);e!=nil{t.Fatal("existing actual final percent-v operand",e)}
 }}
 if fq.nativeReturned!=nil||len(formatted.Compiler.files)!=0{t.Fatal("existing final percent-v acquired unrelated returned family or emission")}
 for _,r:=range receipts{
  if r.revalidatePrepared(ns)==nil||r.revalidatePrepared(fs)==nil||r.revalidateSource()!=nil{
   t.Fatal("provisional receipt borrowed a different final transaction")
  }
 }
 rgPrivatePrintfUntouched(t,p,i)
}

func TestTypedIRPrivateNumErrorPrintfCopiedPackAndSource(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,i:=rgPrivatePrintfInventory(t,rgPrivatePrintfMain);q:=i.q
 sites:=rgPrivatePrintfSites(t,q)
 if len(sites)!=3{t.Fatal("actual source sites")}
 scalar,err:=rgPrivateNumErrorPrintfSource(q,sites[0].f,sites[0].op)
 if err!=nil||scalar==nil{t.Fatal("actual scalar receipt",err)}
 dyn,err:=rgPrivateNumErrorPrintfSource(q,sites[1].f,sites[1].op)
 if err!=nil||dyn==nil||dyn.tuple==nil{t.Fatal("actual tuple receipt",err)}
 f:=sites[1].f
 domain,err:=q.nativeFmtDomainCensus(f);if err!=nil{t.Fatal(err)}
 pck,ok:=rgPrivateTupleResult(f,sites[1].op.Inputs[1])
 if !ok||len(pck.op.Inputs)!=1{t.Fatal("actual exact pack")}
 boxed,ok:=rgPrivateTupleResult(f,pck.op.Inputs[0])
 if !ok||boxed.op.Op!=IRBox||len(boxed.op.Inputs)!=1{t.Fatal("actual exact error box")}
 originalValue:=boxed.op.Inputs[0]
 var alt IRValueID
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1||domain.uses[op.Results[0]]!=0||
   !rgPrivateTupleType(p,f,op.Results[0],types.Universe.Lookup("error").Type()){continue}
  place:=f.Places[op.Places[0]]
  if place.Kind==IRPlaceSymbol&&place.Symbol!=0&&p.Symbols[place.Symbol].Name=="spare"{
   if alt!=0{t.Fatal("multiple actual distinct discarded error loads")};alt=op.Results[0]
  }
 }}
 if alt==0||domain.uses[originalValue]!=1{t.Fatal("actual unused earlier same-type and sole original load")}
 box:=&f.Blocks[boxed.block].Instrs[boxed.row]
 old:=typedIRInterfaceInventoryCloneInstruction(*box)
 changed:=typedIRInterfaceInventoryCloneInstruction(old);changed.Inputs[0]=alt;*box=changed
 ordinary:=verifyTypedIR(p)
 copied,cErr:=rgPrivateNumErrorPrintfSource(q,f,sites[1].op)
 after,aErr:=q.nativeFmtDomainCensus(f)
 stale:=dyn.revalidateSource()
 *box=old
 if ordinary!=nil||copied!=nil||cErr==nil||stale==nil||aErr!=nil||after.uses[alt]!=1||after.uses[originalValue]!=0||
  dyn.revalidateSource()!=nil||i.validate()!=nil||verifyTypedIR(p)!=nil{
  t.Fatal("copied same-type solely used earlier error load not source-rejected/restored",ordinary,cErr,stale,aErr)
 }
 // Use the actual earlier private scalar pack a second time through
 // another real call while preserving the original source and call.
 // This control must not be masked by wrong format grammar or source.
 other:=&f.Blocks[sites[1].block].Instrs[sites[1].row]
 old=typedIRInterfaceInventoryCloneInstruction(*other)
 changed=typedIRInterfaceInventoryCloneInstruction(old);changed.Inputs[1]=sites[0].op.Inputs[1];*other=changed
 ordinary=verifyTypedIR(p);copied,cErr=rgPrivateNumErrorPrintfSource(q,sites[0].f,sites[0].op)
 after,aErr=q.nativeFmtDomainCensus(sites[0].f);stale=scalar.revalidateSource()
 *other=old
 if ordinary!=nil||copied!=nil||cErr==nil||stale==nil||aErr!=nil||after.uses[sites[0].op.Inputs[1]]!=2||
  scalar.revalidateSource()!=nil||dyn.revalidateSource()!=nil||i.validate()!=nil||verifyTypedIR(p)!=nil{
  t.Fatal("copied shared scalar pack not use-census-rejected/restored",ordinary,cErr,stale,aErr)
 }
 rgPrivatePrintfUntouched(t,p,i)
}
func TestTypedIRPrivateNumErrorPrintfAdjacentSourceRefusals(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 const sink=`fmt.Printf("failure:%v\n", err)`
 foreign:=strings.Replace(rgPrivatePrintfMain,`"fmt"`,`"fmt"
 "errors"`,1)
 foreign=strings.Replace(foreign,`number, err := radix.Decode(input)`,`number, prior := radix.Decode(input)
 _ = prior
 err := errors.New("foreign")`,1)
 for _,row:=range []struct{name,source string}{
  {"spread-local-pack",strings.Replace(rgPrivatePrintfMain,sink,`pack:=[]any{err}; fmt.Printf("failure:%v\n",pack...)`,1)},
  {"nonliteral-format",strings.Replace(rgPrivatePrintfMain,sink,`format:="failure:%v\n"; fmt.Printf(format,err)`,1)},
  {"explicit-index",strings.Replace(rgPrivatePrintfMain,sink,`fmt.Printf("failure:%[1]v\n",err)`,1)},
  {"width-format",strings.Replace(rgPrivatePrintfMain,sink,`fmt.Printf("failure:%8v\n",err)`,1)},
  {"different-error-origin",foreign},
 }{t.Run(row.name,func(t *testing.T){
  if row.source==rgPrivatePrintfMain{t.Fatal("missing actual valid-Go adjacent source mutation")}
  p,i:=rgPrivatePrintfInventory(t,row.source);q:=i.q
  sites:=rgPrivatePrintfSites(t,q)
  if len(sites)!=3{t.Fatal("actual same source direct Printf roster")}
  for _,j:=range []int{0,2}{
   if got,e:=rgPrivateNumErrorPrintfSource(q,sites[j].f,sites[j].op);e!=nil||got==nil{t.Fatal("independent scalar source role should remain observed",j,e)}
  }
  if got,e:=rgPrivateNumErrorPrintfSource(q,sites[1].f,sites[1].op);got!=nil||e==nil{
   t.Fatal("adjacent source incorrectly acquired private proof",row.name,e)
  }
  rgPrivatePrintfUntouched(t,p,i)
 })}
}

 // The scalar subset already has actual final canonical Printf owners
 // on protected ordinary source. Verify the same helper's positive
 // exact prepared transaction and copied final-piece and owner refusal.
 // This intentionally has no returned native error provider.
func TestTypedIRPrivateNumErrorPrintfExistingFinalScalarReceipt(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p:=rgPrivateTupleLoad(t,`package main
import "fmt"
var caption="ready"
func main(){
 number:=uint64(29)
 fmt.Printf("caption:%s\n",caption)
 fmt.Printf("number:%d\n",number)
}
`,rgPrivateTupleLibrary)
 q,s,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||s==nil||q.stock!=s||q.nativeReturned!=nil||verifyTypedIR(p)!=nil||len(p.Compiler.files)!=0{
  t.Fatal("actual existing scalar formatted stock transaction",e)
 }
 sites:=rgPrivatePrintfSites(t,q)
 if len(sites)!=2{t.Fatal("actual distinct scalar formatted sites")}
 for j,at:=range sites{
  r,e:=rgPrivateNumErrorPrintfSource(q,at.f,at.op)
  if e!=nil||r==nil||r.tuple!=nil||r.verb!=[]byte{'s','d'}[j]||r.revalidatePrepared(s)!=nil{
   t.Fatal("actual existing final scalar receipt",j,e)
  }
  site:=typedIRFmtSite{fn:at.f,format:at.op.Inputs[0],pack:at.op.Inputs[1],symbol:at.op.Symbol}
  original,ok:=q.fmtPieces[site]
  if !ok{t.Fatal("missing actual original final pieces")}
  delete(q.fmtPieces,site)
  stale:=r.revalidatePrepared(s)
  q.fmtPieces[site]=original
  if stale==nil||r.revalidatePrepared(s)!=nil{t.Fatal("copied missing final formatter piece not rejected/restored",stale)}
  altered:=append([]typedIRFmtPiece(nil),original...)
  for k:=range altered{if altered[k].index>=0{altered[k].spec.verb='v'}}
  q.fmtPieces[site]=altered
  stale=r.revalidatePrepared(s)
  q.fmtPieces[site]=original
  if stale==nil||r.revalidatePrepared(s)!=nil{t.Fatal("copied different final formatter piece not rejected/restored",stale)}
  source:=p.SourcePackage(at.f.Package).Type;dep:=p.Symbols[at.op.Symbol].Object.Pkg()
  if !q.standardUses[source][dep]{t.Fatal("missing actual final direct stock owner")}
  delete(q.standardUses[source],dep)
  stale=r.revalidatePrepared(s)
  q.standardUses[source][dep]=true
  if stale==nil||r.revalidatePrepared(s)!=nil{t.Fatal("copied missing final direct owner not rejected/restored",stale)}
 }
 if q.nativeReturned!=nil||len(p.Compiler.files)!=0||verifyTypedIR(p)!=nil{t.Fatal("scalar final check broadened returned authority")}
}
