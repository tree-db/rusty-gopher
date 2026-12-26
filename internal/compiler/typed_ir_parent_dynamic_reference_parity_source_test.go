package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// A distinct whole-command witness checks the reference-bearing dynamic
// method boundary, not just references internal to the concrete receiver.
// The maintained parity helper builds/runs both generated profiles before
// consuming the one native observation for the fresh fixture.
func TestTypedIRParentDynamicReferenceParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-dynamic-reference-parity","main.go"))
 if err!=nil||len(raw)!=719{t.Fatal("different fresh dynamic reference source fixture",err)}
 git:=fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))
 if git!="0d8c1bcf1bea9d80e6694af60ba1bf5f729d3535"{t.Fatal("different checked dynamic reference source identity")}
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 methods,ok:=prepareTypedIRRegionDynamicEffects(b,q)
 if !ok||methods==nil||len(methods.targets)!=2{t.Fatal("actual two finite dynamic targets missing")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||plan.workerGlobals==nil{t.Fatal("actual dynamic reference/shared worker split missing",err)}
 r:=plan.region;entry:=p.Function(p.Entry)
 slice:=types.NewSlice(types.Typ[types.Int])
 sliceType:=func(id IRSymbolID)bool{return id!=0&&int(id)<len(p.Symbols)&&types.Identical(typedIRMethodSiteType(p,p.Symbols[id].Type),slice)}
 actualTargets:=map[string]bool{}
 for target:=range methods.targets{
  if !r.owns(target)||target.Receiver==0||target.Decl==nil||target.Decl.Name==nil||target.Decl.Name.Name!="Edit"||
     len(target.Params)!=2||len(target.Results)!=1||!sliceType(target.Params[0])||!sliceType(target.Results[0]){
   t.Fatal("actual independently ordinary reference method ABI differs")
  }
  recv:=typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)
  if recv==nil{t.Fatal("missing actual value receiver type")}
  named,ok:=types.Unalias(recv).(*types.Named)
  if !ok||named.Obj()==nil||actualTargets[named.Obj().Name()]{t.Fatal("actual distinct value receiver missing")}
  actualTargets[named.Obj().Name()]=true
  mutation:=false
  for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRStore{continue}
   for _,id:=range i.Places{if target.Places[id].Kind==IRPlaceIndex{mutation=true}}
  }}
  if !mutation{t.Fatal("actual slice element mutation missing")}
 }
 if !actualTargets["Step"]||!actualTargets["Mark"]{t.Fatal("different actual dynamic targets")}
 boxes,calls:=0,0
 for site,targets:=range methods.edges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  switch i.Op{
  case IRBox:
   boxes++
   if len(targets)!=1||!r.owns(site.f){t.Fatal("actual ordinary chooser box missing")}
  case IRCallInterface:
   calls++
   if site.f!=entry||len(targets)!=2||targets[0]==targets[1]||
      !methods.targets[targets[0]]||!methods.targets[targets[1]]||
      len(i.Inputs)!=3||len(i.Results)!=1||!r.dynamicCall(entry,site.b,site.j,i)||
      !r.value(entry,i.Inputs[0])||!r.value(entry,i.Inputs[1])||!r.value(entry,i.Results[0]){
    t.Fatal("actual dynamic call, two-target/ordinary reference component missing")
   }
   in,err:=irInterfaceValueType(p,entry,i.Inputs[1]);if err!=nil||!types.Identical(in,slice){t.Fatal("actual checked slice argument differs",err)}
   out,err:=irInterfaceValueType(p,entry,i.Results[0]);if err!=nil||!types.Identical(out,slice){t.Fatal("actual checked slice result differs",err)}
  default:t.Fatal("unrelated dynamic effect site")
  }
 }
 if boxes!=2||calls!=2{t.Fatal("actual two concrete boxes/two dynamic call sites",boxes,calls)}
 aliases:=map[string]bool{}
 for _,id:=range entry.Locals{sy:=p.Symbols[id];if sy.Object==nil{continue};switch sy.Object.Name(){case "data","alias","left","right":
  if !sliceType(id)||!r.slot(entry,id)||aliases[sy.Object.Name()]{t.Fatal("actual ordinary reference alias slot differs",sy.Object.Name())}
  aliases[sy.Object.Name()]=true
 }}
 if len(aliases)!=4{t.Fatal("actual four caller-held slice aliases missing")}
 var seed IRSymbolID
 for _,sy:=range p.Symbols[1:]{if sy.Global&&sy.Object!=nil&&sy.Object.Name()=="seed"{seed=sy.ID}}
 if seed==0||r.globalSlot(seed)||!plan.workerGlobals.allows(seed){t.Fatal("actual worker-visible frozen scalar not shared")}
 worker:=false
 for _,f:=range p.Functions{
  if f.Decl!=nil&&f.Decl.Name.Name=="worker"&&plan.workerGlobals.frozen.root(f,seed){if r.owns(f){t.Fatal("shared worker became ordinary")};worker=true}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if (i.Op==IRGo||i.Op==IRGoClosure||i.Op==IRChanSend||i.Op==IRChanRecv)&&(r.owns(f)||r.at(f,block.ID,j,i)){
    t.Fatal("ordinary dynamic proof captured actual worker or transport")
   }
  }}
 }
 if !worker{t.Fatal("actual independent frozen worker missing")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 if strings.Count(rs,".method::<")<2||strings.Count(rs,".bind_method::<")<2{t.Fatal("actual two boxed adapters/dynamic invocations missing")}
 for _,marker:=range []string{"crate::go_interface::BoxBuilder","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual dynamic reference/shared worker emission missing "+marker)}
 }
}
