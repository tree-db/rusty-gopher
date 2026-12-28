package compiler

import(
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Actual checked source and Go MethodSet controls, independent of
// any trap rendering. A unique absent method can coexist with other
// satisfied methods; a satisfied, wrong-signature or ambiguous target
// is not the selected impossible assertion.
func typedIRRecoverMissingMethodSourceControls(t *testing.T){
 p:=typedIRRuntimeErrorTypeFixture(t,`package main
type Sample int
func (Sample) Present(){}
type Need interface{ Present(); Missing() }
type WithArgument interface{ Present(); MissingArg(int) bool }
type Multiple interface{ Missing(); Other() }
type Wrong interface{ Present(int) }
type Satisfied interface{ Present() }
func main(){}
`)
 source:=p.SourcePackage(1)
 if source==nil||source.Type==nil||source.Info==nil{t.Fatal("actual checked method-set source")}
 named:=func(name string)*types.Named{
  obj:=source.Type.Scope().Lookup(name)
  if obj==nil{t.Fatal("missing actual named source type",name)}
  n,ok:=obj.Type().(*types.Named)
  if !ok||n.Obj()!=obj{t.Fatal("different actual nominal type",name)}
  return n
 }
 dynamic,target:=named("Sample"),named("Need")
 missing,ok:=typedIRRecoverUniqueMissingMethod(dynamic,target)
 iface,_:=typedIRRuntimeInterface(target)
 if !ok||missing==nil||missing.Name()!="Missing"||iface.NumMethods()!=2{
  t.Fatal("different actual checked unique absent method",missing)
 }
 // The actual pinned checker represents both zero-parameter and
 // zero-result signatures by nil *Tuple. This is checked source
 // metadata, not an invented empty tuple.
 for j:=0;j<iface.NumMethods();j++{
  sig,ok:=iface.Method(j).Type().(*types.Signature)
  if !ok||sig.Params()!=nil||sig.Results()!=nil||sig.Params().Len()!=0||sig.Results().Len()!=0{
   t.Fatal("different actual pinned empty checked method tuple",iface.Method(j))
  }
 }
 decl,roots,ok:=typedIRRecoverMissingMethodSource(p,source,target,missing)
 if !ok||decl==nil||decl.Name.Name!="Need"||len(roots)!=1||
    !typedIRLoweredReceiverRootSnapshotsMatch(p,[]ast.Node{decl},roots){t.Fatal("different actual named interface source declaration")}
 // A separate actual one-missing interface with nonempty checked
 // parameter/result tuples must still rejoin their exact source
 // types and arity, rather than inherit the empty tuple treatment.
 targetWithArg:=named("WithArgument")
 m,ok:=typedIRRecoverUniqueMissingMethod(dynamic,targetWithArg)
 if !ok||m==nil||m.Name()!="MissingArg"{t.Fatal("different actual unique absent method with signature",m)}
 sig,ok:=m.Type().(*types.Signature)
 if !ok||sig.Params()==nil||sig.Results()==nil||sig.Params().Len()!=1||sig.Results().Len()!=1||
    !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){
  t.Fatal("different actual checked nonempty method tuple")
 }
 decl,roots,ok=typedIRRecoverMissingMethodSource(p,source,targetWithArg,m)
 if !ok||decl==nil||decl.Name.Name!="WithArgument"||len(roots)!=1||
    !typedIRLoweredReceiverRootSnapshotsMatch(p,[]ast.Node{decl},roots){t.Fatal("different actual nonempty interface method source declaration")}
 for _,name:=range []string{"Multiple","Wrong","Satisfied"}{
  if m,ok:=typedIRRecoverUniqueMissingMethod(dynamic,named(name));ok||m!=nil{
   t.Fatal("non-unique/wrong/satisfied method assertion obtained trap authority",name,m)
  }
 }
}

func TestTypedIRFiniteMissingInterfaceMethodOrdinarySource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRRecoverMissingMethodSourceControls(t)
 fixture:=filepath.Join("..","..","tooling","ci","testdata","ordinary-missing-interface-method-recovery-parity")
 mod,err:=os.ReadFile(filepath.Join(fixture,"go.mod"))
 if err!=nil||len(mod)!=63||typedIRManualDigest(mod)!="653cc5e2a4f128712f1ba1cb4818c443419c1355dab561b1e7728797940361dc"{t.Fatal("actual exact neutral module",err)}
 main,err:=os.ReadFile(filepath.Join(fixture,"main.go"))
 if err!=nil||len(main)!=463||typedIRManualDigest(main)!="008b71e443aedcdc075461de47fea7d4a9cded5e2a185f005ee353bf7cd6d191"{t.Fatal("actual exact neutral source",err)}
 dir:=t.TempDir()
 for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{if err=os.WriteFile(filepath.Join(dir,name),raw,0600);err!=nil{t.Fatal(err)}}
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil||p.StockProfile==nil{t.Fatal("actual checked neutral source",err)}
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual verified ordinary graph",err)}
 var detail string
 plan:=prepareTypedIRRecoverObserved(p,q,func(x string){detail=x})
 if plan==nil{
  for _,f:=range p.Functions{
   if f.Decl==nil||(f.Decl.Name.Name!="exported"&&f.Decl.Name.Name!="private"){continue}
   t.Logf("MISSING_METHOD_FRAME symbol=%d locals=%v values=%v places=%v",f.Symbol,f.Locals,f.Values,f.Places)
   for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{t.Logf("MISSING_METHOD_ROW block=%d row=%d op=%+v",block.ID,j,op)}
    t.Logf("MISSING_METHOD_TERM block=%d term=%+v",block.ID,block.Term)}
  }
  t.Fatalf("actual scoped missing-method recovery plan refused: %s",detail)
 }
 if len(plan.interfaceFrames)!=2||len(plan.interfaceTrapSites)!=2||len(plan.errorProjections)!=1||
    len(plan.namedRegistrations)!=2||len(plan.literals)!=0{t.Fatal("different actual finite missing-method recovery scope")}
 seen:=map[string]bool{}
 for f,frame:=range plan.interfaceFrames{
  if f.Decl==nil||frame==nil||len(frame.traps)!=1||len(frame.unreachable)!=1{t.Fatal("missing actual frame proof",f.Symbol)}
  name:=f.Decl.Name.Name
  if seen[name]||name!="exported"&&name!="private"{t.Fatal("different actual neutral frame",name)}
  seen[name]=true
  var trap *typedIRRecoverInterfaceTrap
  for _,row:=range frame.traps{trap=row}
  var consumer *typedIRRecoverInterfaceUnreachable
  for _,row:=range frame.unreachable{consumer=row}
  if trap==nil||trap.kind!=typedIRRecoverInterfaceMissingMethod||trap.missingMethod==nil||trap.targetDecl==nil||len(trap.targetRoots)!=1||
     consumer==nil||consumer.assertion!=trap.site||consumer.site.index!=trap.site.index+1||consumer.result!=trap.instruction.Results[0]||
     !typedIRRecoverInterfaceTrapCurrent(p,q,plan,trap.site,trap.instruction)||
     !typedIRRecoverInterfaceUnreachableCurrentObserved(p,q,plan,consumer.site,consumer.instruction,nil){
   t.Fatal("different actual trap and exact immediate unreachable consumer",name)
  }
  dynamic,decl,method:="int","Need","Missing"
  if name=="private"{dynamic,decl,method="string","privateNeed","local"}
  if trap.dynamicName!=dynamic||trap.assertedName!="main."+decl||trap.missingMethod.Name()!=method||trap.targetDecl.Name.Name!=decl{
   t.Fatal("different checked nominal dynamic/asserted/missing identity",name,trap.dynamicName,trap.assertedName,trap.missingMethod)
  }
  begin:=func()*typedIRRecoverInterfaceEmission{
   t.Helper()
   joins:=0
   receipt,err:=beginTypedIRRecoverInterfaceEmission(p,q,plan,f,&joins)
   if err!=nil||receipt==nil||joins!=1{t.Fatal("actual private finite frame transaction",name,joins,err)}
   return receipt
  }
  // The ordinary private transaction requires marker-before-consumer,
  // and neither new marker causes another complete frame proof.
  premature:=begin()
  if premature.consumeUnreachable(p,q,plan,consumer.site,consumer.instruction)||!premature.closed{
   t.Fatal("unreachable consumer emitted before actual trap marker",name)
  }
  tx:=begin()
  if !tx.consume(p,q,plan,trap.site,trap.instruction){t.Fatal("actual missing-method marker consumption",name)}
  block:=&f.Blocks[consumer.site.block]
  old:=block.Instrs[consumer.site.index]
  changed:=old;changed.Span=trap.instruction.Span
  if changed.Span==old.Span{t.Fatal("different original assertion and print span required",name)}
  block.Instrs[consumer.site.index]=changed
  if err:=verifyTypedIR(p);err!=nil{block.Instrs[consumer.site.index]=old;t.Fatal("consumer span counterfactual must be ordinary verifier-valid",err)}
  if tx.consumeUnreachable(p,q,plan,consumer.site,changed)||!tx.closed||
     typedIRRecoverInterfaceUnreachableCurrentObserved(p,q,plan,consumer.site,changed,nil){
   block.Instrs[consumer.site.index]=old;t.Fatal("source-stale unreachable print accepted",name)
  }
  block.Instrs[consumer.site.index]=old
  // The original source target declaration is outside f.Decl.
  // Mutating its exact method spelling after both marker and
  // consumer still invalidates the private final source snapshot.
  tx=begin()
  if !tx.consume(p,q,plan,trap.site,trap.instruction)||!tx.consumeUnreachable(p,q,plan,consumer.site,consumer.instruction){
   t.Fatal("actual complete marker and consumer consumption",name)
  }
  target:=ast.Unparen(trap.targetDecl.Type).(*ast.InterfaceType)
  if len(target.Methods.List)!=1||len(target.Methods.List[0].Names)!=1{t.Fatal("different fixture target source method",name)}
  id:=target.Methods.List[0].Names[0];saved:=id.Name
  id.Name="X"+saved[1:]
  if id.Name==saved{t.Fatal("non-discriminating source mutation",name)}
  if typedIRRecoverInterfaceTrapCurrent(p,q,plan,trap.site,trap.instruction)||
     typedIRRecoverInterfaceUnreachableCurrentObserved(p,q,plan,consumer.site,consumer.instruction,nil)||
     tx.finish(p,q,plan,f){
   id.Name=saved;t.Fatal("stale checked target method source accepted",name)
  }
  id.Name=saved
  tx=begin()
  if !tx.consume(p,q,plan,trap.site,trap.instruction)||!tx.consumeUnreachable(p,q,plan,consumer.site,consumer.instruction)||!tx.finish(p,q,plan,f){
   t.Fatal("restored exact target/marker/consumer source transaction",name)
  }
 }
 if !seen["exported"]||!seen["private"]{t.Fatal("incomplete actual neutral missing-method frames")}
 // A separate legal original source with two absent methods must
 // not obtain a fabricated first-missing order or consumer marker.
 bad:=typedIRRuntimeErrorTypeFixture(t,`package main
type Need interface{ Missing(); Other() }
func observe(){v:=recover();if v==nil{panic("missing")};println(v.(error).Error())}
func owner(){defer observe();var v any=17;println(v.(Need))}
func main(){owner()}
`)
 badQ,badStock,err:=typedIRErrorsJoinPrepareOrdinary(bad)
 if err!=nil||badQ==nil||badStock==nil||verifyTypedIR(bad)!=nil{t.Fatal("adjacent legal ambiguous source must have actual ordinary graph",err)}
 detail=""
 if prepareTypedIRRecoverObserved(bad,badQ,func(x string){detail=x})!=nil||!strings.Contains(detail,"exact finite ordinary interface trap/data source receipt"){
  t.Fatal("ambiguous absent method source did not refuse exact finite proof",detail)
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual admitted neutral source emission before any native parity",err)}
 rust:=string(p.Compiler.files["src/go/main.rs"])
 if strings.Count(rust,"recover_interface_missing_method(")!=2||
    strings.Count(rust,`unreachable!("verified Go interface assertion did not trap");`)!=2||
    len(p.Compiler.files["src/go_recover.rs"])==0{
  t.Fatal("different actual generated typed missing-method markers/consumers")
 }
 t.Log("MISSING_INTERFACE_METHOD_SOURCE actual two finite boxed traps, complete checked named interfaces with one absent method, exact immediate consumer and immutable marker/target-source controls; neutral ordinary runtime follows maintained hook")
}
