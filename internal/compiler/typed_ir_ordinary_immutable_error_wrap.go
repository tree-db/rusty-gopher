package compiler

import (
 "fmt"
 "go/types"
)

// A provisional ordinary direct %w argument may use an immutable local
// errors.New root only. The formatter's ordinary %v path can reuse that
// exact physical sample within the same proof, not another global read.
type typedIROrdinaryImmutableErrorWrap struct {
 root *typedIRImmutableTextErrorGlobalRoot
 argument, value IRValueID
 wrapped int
}

func typedIROrdinaryImmutableErrorWrapScope(q *typedIRInterfacePlanner,f *IRFunction)bool{
 if q==nil||!typedIRProcessExitOrdinary(q.program)||!typedIRNativeReturnedOrdinaryProfile(q.program)||q.familyBindings==nil||q.familyBindings.Program!=q.program||q.familyBindings.Graph==nil||q.familyBindings.Graph.expanded!=len(q.familyBindings.Graph.instances){return false}
 p,g:=q.program,q.familyBindings.Graph
 return f!=nil&&!f.InitOwner&&p.Function(f.Symbol)==f&&p.archiveSource==nil&&p.ownedV7==nil&&p.archiveDisposableTerminal==nil&&p.archiveStartupPreview==nil&&g.archiveCutObservation==nil&&g.selectedSourceProgram==nil&&g.manualPlan==nil
}

// Rejoin the same evaluated interface conversion chain and unique Load;
// local assignments or returned values must use their preexisting owners.
func(d *typedIRFmtDomain) ordinaryImmutableErrorWrapLoad(argument IRValueID)(IRValueID,IRInstr,bool){
 if d==nil||!typedIROrdinaryImmutableErrorWrapScope(d.q,d.fn){return 0,IRInstr{},false}
 p:=d.q.program
 v:=argument
 seen:=map[IRValueID]bool{}
 for v!=0&&!seen[v]{
  seen[v]=true
  t,err:=irInterfaceValueType(p,d.fn,v);if err!=nil{return 0,IRInstr{},false}
  if _,iface:=typedIRRuntimeInterface(t);!iface{return 0,IRInstr{},false}
  op,ok:=d.defs[v];if !ok||len(op.Results)!=1||op.Results[0]!=v{return 0,IRInstr{},false}
  switch op.Op{
  case IRBox,IRConvert:
   if len(op.Inputs)!=1{return 0,IRInstr{},false};v=op.Inputs[0]
  case IRLoad:
   if len(op.Places)!=1{return 0,IRInstr{},false};return v,op,true
  default:return 0,IRInstr{},false
  }
 }
 return 0,IRInstr{},false
}

// No stock call other than the exact canonical fresh text-error
// constructor is an acceptable local startup observer obligation.
func(r *typedIRImmutableTextErrorGlobalRoot) ordinaryConstructorStartup()error{
 if r==nil||len(r.manualStartup)!=0||len(r.externalStartup)==0{return fmt.Errorf("unproved ordinary immutable text-error startup") }
 count:=0
 for _,site:=range r.externalStartup{
  if site==nil||site.origin!=r.constructor{return fmt.Errorf("unproved ordinary immutable text-error external startup obligation")}
  init,err:=typedIRSelectedTextErrorInit(site);if err!=nil{return err}
  if init==nil{return fmt.Errorf("unproved ordinary immutable text-error constructor startup Store")}
  if site.same(r.site)&&*init==r.init{count++}
 }
 if count!=1{return fmt.Errorf("missing exact ordinary immutable text-error original startup Store")}
 return nil
}

func(d *typedIRFmtDomain) prepareOrdinaryImmutableErrorWrap(argument IRValueID,index int)error{
 if d==nil||d.plan==nil||d.plan.kind!=typedIRStdErrorf||!typedIROrdinaryImmutableErrorWrapScope(d.q,d.fn){return nil}
 value,op,ok:=d.ordinaryImmutableErrorWrapLoad(argument);if !ok{return nil}
 root,found,err:=prepareTypedIRImmutableTextErrorGlobalLoad(d.q,d.fn,op,value);if err!=nil{return err};if !found{return nil}
 if root==nil||d.ordinaryErrorWrap!=nil||!root.load(d.fn,op,value){return fmt.Errorf("different ordinary immutable text-error wrapped sample")}
 if err=root.ordinaryConstructorStartup();err!=nil{return err}
 d.ordinaryErrorWrap=&typedIROrdinaryImmutableErrorWrap{root:root,argument:argument,value:value,wrapped:index}
 return nil
}

func(r *typedIROrdinaryImmutableErrorWrap) rejoin(s *preparedTypedIRStock,site typedIRErrorWrappingSite,constructors *typedIRSelectedTextErrorCalls)error{
 if r==nil||r.root==nil||s==nil||constructors==nil||site.kind!=typedIRStdErrorf||site.wrapped<0||site.wrapped!=r.wrapped||len(site.original.Inputs)!=2||!typedIROrdinaryImmutableErrorWrapScope(s.owner,site.function){return fmt.Errorf("different actual ordinary immutable error wrap receipt")}
 q:=s.owner
 // Reconstruct the actual normalized pack and literal wrap directive on
 // the final frame, not just a prior boolean or copied format index.
 d,err:=q.nativeFmtDomainCensus(site.function);if err!=nil{return err}
 args,err:=d.packedValues(site.original.Inputs[1]);if err!=nil{return err}
 format,err:=d.formatLiteral(site.original.Inputs[0],map[IRValueID]bool{});if err!=nil{return err}
 pieces,err:=parseTypedIRFmtMode(format,len(args),true);if err!=nil{return err}
 n:=0
 for _,piece:=range pieces{if piece.index>=0&&piece.spec.verb=='w'{
  if piece.index!=r.wrapped||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return fmt.Errorf("different actual ordinary immutable error directive")}
  n++
 }}
 if n!=1||r.wrapped>=len(args)||args[r.wrapped]!=r.argument{return fmt.Errorf("different actual ordinary immutable error argument")}
 value,op,found:=d.ordinaryImmutableErrorWrapLoad(r.argument)
 if !found||value!=r.value||!r.root.load(site.function,op,value){return fmt.Errorf("different actual ordinary immutable error Load")}
 // The constructor receipt owns actual SDK source, dynamic Error
 // method, exact checked external instance, direct import, and Store.
 if err=r.root.revalidateSelected(s,constructors);err!=nil{return err}
 if err=r.root.ordinaryConstructorStartup();err!=nil{return err}
 for _,ext:=range r.root.externalStartup{
  hits:=0
  for _,ctor:=range constructors.sites{
   if ctor.site.same(ext)&&ctor.initializer!=nil{hits++}
  }
  if hits!=1{return fmt.Errorf("different final ordinary immutable error startup constructor receipt")}
 }
 return nil
}

func(p *preparedTypedIRErrorWrapping) sealOrdinaryImmutableErrorWraps(s *preparedTypedIRStock)error{
 if p==nil||s==nil||p.stock!=s||!s.matches(s.program,s.owner){return fmt.Errorf("different final ordinary immutable error wrap transaction")}
 if len(s.owner.ordinaryErrorWraps)==0{return nil}
 // This is a checked source constructor proof, never an independent
 // import startup grant. Ordinary existing startup owners still decide
 // every package and operation.
 graph,err:=prepareTypedIRStockDependencyGraph(s.owner,s.profile,typedIRStockErrorsSourceSpec());if err!=nil{return err}
 constructors,err:=prepareTypedIRSelectedTextErrorCalls(s,graph);if err!=nil{return err}
 if constructors.constructor==nil||constructors.constructor.Pkg()==nil||constructors.constructor.Pkg().Path()!="errors"||constructors.constructor.Name()!="New"{return fmt.Errorf("different actual ordinary text error constructor")}
 sig,ok:=constructors.constructor.Type().(*types.Signature)
 if !ok||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Universe.Lookup("error").Type()){return fmt.Errorf("different actual ordinary text error constructor signature")}
 count:=0
 for _,site:=range p.sites{
  if site.ordinaryWrap==nil{continue}
  if err=site.ordinaryWrap.rejoin(s,site,constructors);err!=nil{return err};count++
 }
 if count!=len(s.owner.ordinaryErrorWraps){return fmt.Errorf("different final ordinary immutable error wrap census")}
 p.ordinaryConstructors=constructors
 return nil
}
