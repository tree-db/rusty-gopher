package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// The distinct maintained command really uses the checked local must-
// nonnil rule at two physical interface calls. The loop-local declaration
// is reentered; neither the complete may tags nor worker custody vanish.
func TestTypedIRParentLocalDynamicReceiverParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-local-dynamic-receiver-parity","main.go"))
 if err!=nil||len(raw)!=810{t.Fatal("different fresh local receiver source fixture",err)}
 git:=fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))
 if git!="df013028cbf961ac4908d198128b56fd3c1538d4"{t.Fatal("different fresh checked local receiver source identity")}
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 o:=prepareTypedIRParentDynamicOrigins(p,q)
 methods,ok:=prepareTypedIRRegionDynamicEffects(b,q)
 if o==nil||!ok||methods==nil||len(methods.targets)!=2||len(methods.edges)!=6{t.Fatal("actual two targets/four boxes/two local calls missing")}
 local:=newTypedIRRegionLocalNonnil(b,o)
 if local==nil{t.Fatal("missing actual local receiver proof")}
 keys:=map[typedIRMethodID]typedIRMethodIdentity{}
 for _,k:=range q.methods{keys[k.ID]=k}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual local dynamic/shared worker plan missing",err)}
 r:=plan.region;entry:=p.Function(p.Entry)
 names:=map[string]bool{}
 for target:=range methods.targets{
  if target==nil||target.Decl==nil||target.Decl.Name==nil||target.Decl.Name.Name!="Apply"||target.Receiver==0||!r.owns(target){
   t.Fatal("actual independent ordinary concrete method missing")
  }
  gt:=typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)
  if gt==nil{t.Fatal("actual checked receiver missing")}
  named,ok:=types.Unalias(gt).(*types.Named);if !ok||names[named.Obj().Name()]{t.Fatal("different actual nominal receiver")}
  names[named.Obj().Name()]=true
 }
 if !names["Table"]||!names["Buffer"]{t.Fatal("actual two distinct strategy types differ")}
 boxes,calls:=0,0
 seen:=map[string]IRSymbolID{}
 for site,targets:=range methods.edges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  if site.f!=entry||!r.at(entry,site.b,site.j,i){t.Fatal("actual local dynamic effect site not ordinary")}
  switch i.Op{
  case IRBox:
   boxes++
   if len(targets)!=1||!methods.targets[targets[0]]{t.Fatal("actual ordinary concrete box target differs")}
  case IRCallInterface:
   calls++
   if len(targets)!=2||targets[0]==targets[1]||!methods.targets[targets[0]]||!methods.targets[targets[1]]||
      !r.dynamicCall(entry,site.b,site.j,i)||!r.value(entry,i.Inputs[0]){
    t.Fatal("actual finite local receiver/targets not independently ordinary")
   }
   node:=o.node(entry,i.Inputs[0]);row:=o.rows[node];prod:=o.producer[node]
   if row==nil||row.top||!row.tags[0]||len(row.tags)!=3||prod.Op!=IRLoad||len(prod.Places)!=1{
    t.Fatal("actual original local receiver may-tag domain differs")
   }
   place:=entry.Places[prod.Places[0]]
   if place.Kind!=IRPlaceSymbol||place.Symbol==0||!r.slot(entry,place.Symbol)||!r.place(entry,prod.Places[0]){
    t.Fatal("actual whole local receiver not ordinary")
   }
   name:=p.Symbols[place.Symbol].Object
   if name==nil||seen[name.Name()]!=0{t.Fatal("duplicate or missing actual local receiver slot")}
   seen[name.Name()]=place.Symbol
   expr,src,_,ok:=typedIRWorkerLocalSource(b,entry,i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||src==nil{t.Fatal("actual checked local selector source missing")}
   sel,ok:=ast.Unparen(expr.(*ast.CallExpr).Fun).(*ast.SelectorExpr)
   if !ok||!local.receiver(entry,src,sel.X,i.Inputs[0],prod){t.Fatal("actual local CFG must-nonnil proof missing")}
   key,tags,ok:=typedIRRegionDynamicCall(b,q,o,local,entry,i,keys)
   if !ok||key==0||keys[key].IDName!="Apply"||tags[0]||len(tags)!=2||!row.tags[0]{t.Fatal("actual receiver must proof did not preserve may tags")}
   for tag:=range row.tags{if tag!=0&&!tags[tag]{t.Fatal("actual possible concrete tag lost")}}
  default:t.Fatal("unrelated actual dynamic effect")
  }
 }
 if boxes!=4||calls!=2||seen["strategy"]==0||seen["next"]==0{t.Fatal("actual branch/loop receiver roster differs")}
 var loopDecl IRBlockID
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op==IRDeclare&&i.Symbol==seen["next"]{if loopDecl!=0{t.Fatal("duplicate loop declaration")};loopDecl=block.ID}
 }}
 if loopDecl==0{t.Fatal("actual loop-local declaration missing")}
 todo:=append([]IRBlockID(nil),entry.Blocks[loopDecl].Term.Targets...)
 visited:=map[IRBlockID]bool{};reentry:=false
 for len(todo)>0{
  id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if id==loopDecl{reentry=true;break}
  if visited[id]{continue};visited[id]=true
  if id==0||int(id)>=len(entry.Blocks){t.Fatal("invalid actual CFG target")}
  todo=append(todo,entry.Blocks[id].Term.Targets...)
 }
 if !reentry{t.Fatal("actual loop declaration reentry not exercised")}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&(r.owns(f)||r.at(f,block.ID,j,i)){t.Fatal("ordinary local receiver captured shared worker")}
 }}}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 if strings.Count(rs,".method::<")<4||strings.Count(rs,".bind_method::<")!=2{t.Fatal("actual four ordinary adapters and two local method calls missing")}
 for _,marker:=range []string{"crate::go_interface::BoxBuilder","crate::go_map::Map<i64, i64>","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual local dynamic/shared worker emission missing "+marker)}
 }
}
