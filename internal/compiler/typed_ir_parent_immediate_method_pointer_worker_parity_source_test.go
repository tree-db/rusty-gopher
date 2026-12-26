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

// A distinct maintained command covers an ordinary map receiver with
// the non-interface shared pointer worker carrier. It is not a replay
// of the earlier structural fixtures or the chan-any runtime witness.
func TestTypedIRParentImmediateMethodPointerWorkerParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-method-pointer-worker-parity","main.go"))
 if err!=nil||len(raw)!=413{t.Fatal("different fresh pointer-worker source fixture",err)}
 git:=fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))
 if git!="c1605d75caac98e1958fa0f89d44dfa877b92032"{t.Fatal("different fresh checked method source identity")}
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=2||len(targets)!=1{t.Fatal("actual one immediate method formation/call pair missing")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||plan.emptyInterface{t.Fatal("actual non-interface shared worker/local method plan missing",err)}
 r:=plan.region;entry:=p.Function(p.Entry)
 var target *IRFunction
 for f:=range targets{target=f}
 if target==nil||target.Decl==nil||target.Decl.Name==nil||target.Decl.Name.Name!="Add"||target.Receiver==0||!r.owns(target){
  t.Fatal("actual private value receiver not wholly ordinary")
 }
 recv:=typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)
 if recv==nil{t.Fatal("missing checked receiver")}
 nominal,ok:=types.Unalias(recv).(*types.Named);if !ok||nominal.Obj().Name()!="Basket"{t.Fatal("different actual value receiver")}
 rec,ok:=nominal.Underlying().(*types.Struct)
 if !ok||rec.NumFields()!=1{t.Fatal("different actual map receiver layout")}
 if mt,ok:=types.Unalias(rec.Field(0).Type()).Underlying().(*types.Map);!ok||!types.Identical(mt.Key(),types.Typ[types.Int])||!types.Identical(mt.Elem(),types.Typ[types.Int]){
  t.Fatal("actual ordinary numeric map receiver missing")
 }
 mapWrite:=false
 for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRStore{
  for _,id:=range i.Places{if target.Places[id].Kind==IRPlaceIndex{mapWrite=true}}
 }}}
 if !mapWrite{t.Fatal("actual map mutation missing")}
 pairs:=0
 for site,g:=range edges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  if site.f!=entry||g!=target||!r.at(entry,site.b,site.j,i)||r.immediateMethodTarget(entry,site.b,site.j,i)!=target{
   t.Fatal("actual method formation/call not independently ordinary")
  }
  if i.Op==IRMethodRef&&(!r.value(entry,i.Inputs[0])||!r.value(entry,i.Results[0])){t.Fatal("ordinary map receiver or callable left local component")}
  pairs++
 }
 if pairs!=2{t.Fatal("different actual method pair")}
 var basket,n IRSymbolID
 for _,id:=range entry.Locals{sy:=p.Symbols[id];if sy.Object==nil{continue};switch sy.Object.Name(){case "basket":basket=id;case "n":n=id}}
 if basket==0||n==0||!r.slot(entry,basket)||r.slot(entry,n){t.Fatal("actual ordinary map and shared integer storage not disjoint")}
 var worker *IRFunction;var pointer IRValueID
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRGo{continue}
  if worker!=nil||len(i.Inputs)!=2||verifyTypedIRGoInstruction(p,entry,i)!=nil||r.at(entry,block.ID,j,i){t.Fatal("actual independent shared spawn differs")}
  worker=p.Function(i.Symbol);pointer=i.Inputs[1]
  if worker==nil||worker.Decl==nil||worker.Decl.Name==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.value(entry,pointer){
   t.Fatal("actual pointer worker/argument not shared")
  }
  got,e:=irInterfaceValueType(p,entry,pointer);if e!=nil||!types.Identical(got,types.NewPointer(types.Typ[types.Int])){t.Fatal("actual shared *int worker argument differs",e)}
 }}
 if worker==nil||pointer==0||len(worker.Params)!=2{t.Fatal("actual independent pointer worker missing")}
 addressed:=false
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRAddress||len(i.Results)!=1||i.Results[0]!=pointer{continue}
  if addressed||len(i.Places)!=1||entry.Places[i.Places[0]].Kind!=IRPlaceSymbol||entry.Places[i.Places[0]].Symbol!=n||
     r.at(entry,block.ID,j,i)||r.place(entry,i.Places[0]){t.Fatal("actual shared integer address custody differs")}
  addressed=true
 }}
 if !addressed{t.Fatal("actual shared worker source address missing")}
 write,send:=false,false
 for _,block:=range worker.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRStore{for _,id:=range i.Places{if worker.Places[id].Kind==IRPlaceDeref{write=true}}}
  if i.Op==IRChanSend{if r.at(worker,block.ID,j,i){t.Fatal("ordinary region captured actual worker send")};send=true}
 }}
 if !write||!send{t.Fatal("actual shared worker pointee mutation/send missing")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","_g_receiver","crate::go_map::Map<i64, i64>","crate::go_shared_memory::SharedPtr<","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual non-interface mixed-carrier emission missing "+marker)}
 }
}
