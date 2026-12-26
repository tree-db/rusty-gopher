package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// The fresh maintained whole-command witness observes both value and
// pointer receiver sampling after their original variables are changed.
// Bind the actual new fixture to the retained callable source/IR receipt,
// ordinary alias cut, and the independently shared worker before parity.
func TestTypedIRRetainedMethodSnapshotParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-retained-method-snapshot-parity","main.go"))
 if err!=nil||len(raw)!=884{t.Fatal("different fresh retained method fixture",err)}
 git:=fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))
 if git!="c6ea983dcc3ee477a2c679935ff694820f6831c4"{t.Fatal("different actual retained method fixture")}
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
 if entry==nil||index==nil||frame==nil{t.Fatal("actual retained method frame not established")}
 source:=index.base.source
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{slots[obj.Name()]=id}}
 needSlot:=func(name string)IRSymbolID{
  t.Helper();id:=slots[name];if id==0{t.Fatal("actual checked local missing",name)};return id
 }
 rootOf:=func(id IRPlaceID)IRSymbolID{
  seen:=map[IRPlaceID]bool{}
  for id!=0&&int(id)<len(entry.Places)&&!seen[id]{
   seen[id]=true;pl:=entry.Places[id]
   if pl.ID!=id{return 0}
   if pl.Kind==IRPlaceSymbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0{return pl.Symbol}
   id=pl.Parent
  }
  return 0
 }
 loadRoot:=func(op IRInstr)IRSymbolID{
  if op.Op!=IRLoad||len(op.Places)!=1{return 0}
  return rootOf(op.Places[0])
 }
 storeFor:=func(span IRSpan,slot IRSymbolID)(IRInstr,typedIRStaticCallablePosition){
  t.Helper()
  count:=0;var store IRInstr;var pos typedIRStaticCallablePosition
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRStore&&i.Span==span&&len(i.Places)==1&&len(i.Inputs)==1&&rootOf(i.Places[0])==slot{
    count++;store=i;pos=typedIRStaticCallablePosition{block.ID,j}
   }
  }}
  if count!=1{t.Fatal("exact physical store for checked source object/span missing",slot,count)}
  return store,pos
 }
 initOf:=func(name string)(*ast.AssignStmt,IRInstr,typedIRStaticCallablePosition){
  t.Helper();id:=needSlot(name)
  decls:=frame.declarations[p.Symbols[id].Object]
  if len(decls)!=1{t.Fatal("actual checked short declaration missing",name)}
  decl:=decls[0]
  st,pos:=storeFor(p.SpanNode(decl),id)
  op,ok:=index.producer(st.Inputs[0]);if !ok{t.Fatal("actual initializing value producer missing",name)}
  if op.Span!=p.SpanNode(decl.Rhs[0])||!index.dominates(index.positions[st.Inputs[0]],pos){t.Fatal("actual original init RHS/producer differs",name)}
  return decl,op,pos
 }
 // Show that the original value receiver contains the actual caller map
 // header and that the old pointer is a sampled alias of p, before the
 // later receiver variables are mutated/reassigned.
 _,ledgerInit,_:=initOf("ledger")
 oldMap:=0
 if ledgerInit.Op!=IRComposite{t.Fatal("actual initial value receiver not composite")}
 for _,v:=range ledgerInit.Inputs{if producer,ok:=index.producer(v);ok&&loadRoot(producer)==needSlot("rows"){oldMap++}}
 if oldMap!=1{t.Fatal("actual caller map header not sampled into value receiver")}
 _,oldPointer,oldPos:=initOf("old")
 if loadRoot(oldPointer)!=needSlot("p"){t.Fatal("actual caller old-pointer alias not sampled from p")}
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=6||len(targets)!=2{t.Fatal("exact two retained formations and four calls missing",len(edges),len(targets))}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary retained and independent shared worker missing",err)}
 r:=plan.region;spawnCount:=0;var spawn typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRGo{
   spawnCount++;spawn=typedIRStaticCallablePosition{block.ID,j}
   worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,i){t.Fatal("actual shared worker acquired ordinary region")}
  }
 }}
 if spawnCount!=1{t.Fatal("exact independent worker launch missing")}
 formations:=map[string]typedIRStaticCallablePosition{}
 calls:=map[string][]typedIRStaticCallablePosition{}
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRMethodRef{continue}
  pos:=typedIRStaticCallablePosition{block.ID,j}
  target,actual,pass:=frame.prove(i,pos)
  if !pass||target==nil||target.Decl==nil||target.Decl.Name==nil||len(actual)!=3||!targets[target]||!r.owns(target)||
     !r.at(entry,block.ID,j,i)||!r.value(entry,i.Results[0])||!index.dominates(pos,spawn){t.Fatal("actual retained receiver formation not independently ordinary before launch")}
  method:=target.Decl.Name.Name
  if _,found:=formations[method];found{t.Fatal("duplicate actual sampled receiver",method)}
  formations[method]=pos
  receiver:=typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)
  if receiver==nil{t.Fatal("missing actual receiver type")}
  _,pointer:=types.Unalias(receiver).Underlying().(*types.Pointer)
  wantRoot,wantLocal:="ledger","add"
  if method=="Step"{wantRoot,wantLocal="p","step"}
  if method!="Add"&&method!="Step"||pointer!=(method=="Step"){t.Fatal("actual concrete value/pointer target differs",method)}
  sample,ok:=index.producer(i.Inputs[0])
  if !ok||loadRoot(sample)!=needSlot(wantRoot)||!r.slot(entry,needSlot(wantLocal)){t.Fatal("actual source receiver sampled from wrong root/ordinary callable slot",method)}
  if method=="Step"&&!index.dominates(oldPos,pos){t.Fatal("old pointer alias must exist before sampling")}
  uses:=frame.inputUses[i.Results[0]]
  if len(uses)!=1{t.Fatal("actual sole method initialization store missing")}
  st,ok:=frame.instruction(uses[0])
  if !ok||st.Op!=IRStore||len(st.Places)!=1||rootOf(st.Places[0])!=needSlot(wantLocal){t.Fatal("actual method sample stored in wrong callable slot")}
  for _,site:=range actual[1:]{
   call:=entry.Blocks[site.b].Instrs[site.j];cp:=typedIRStaticCallablePosition{site.b,site.j}
   callee,ok:=index.producer(call.Callee)
   if site.f!=entry||edges[site]!=target||!r.at(entry,site.b,site.j,call)||r.immediateMethodTarget(entry,site.b,site.j,call)!=target||
      !ok||loadRoot(callee)!=needSlot(wantLocal)||!r.value(entry,call.Callee)||!index.dominates(spawn,cp){t.Fatal("actual retained callable invocation did not use the exact sampled origin after launch",method)}
   calls[method]=append(calls[method],cp)
  }
 }}
 if len(formations)!=2||len(calls["Add"])!=2||len(calls["Step"])!=2{t.Fatal("exact two local call sites per sampled receiver missing")}
 // Actual later assignments to the original receiver variables must
 // occur after formation and before both associated calls. Do not
 // confuse mutating the original header with mutating the sampled one.
 mutations:=map[string]typedIRStaticCallablePosition{}
 ast.Inspect(entry.Body,func(n ast.Node)bool{
  a,ok:=n.(*ast.AssignStmt);if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return true}
  lhs:=a.Lhs[0];slot:=IRSymbolID(0);key:="";field:=-1
  switch x:=lhs.(type){
  case *ast.Ident:
   if source.Info.Uses[x]==p.Symbols[needSlot("p")].Object{slot=needSlot("p");key="p"}
  case *ast.SelectorExpr:
   id,ok:=x.X.(*ast.Ident);if !ok||source.Info.Uses[id]!=p.Symbols[needSlot("ledger")].Object{return true}
   sel:=source.Info.Selections[x]
   if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1{t.Fatal("actual receiver field selection differs")}
   key=x.Sel.Name
   if key!="Offset"&&key!="Rows"{t.Fatal("different actual receiver mutation",key)}
   slot=needSlot("ledger");field=sel.Index()[0]
  }
  if key==""{return true}
  if _,dup:=mutations[key];dup{t.Fatal("duplicate checked receiver mutation",key)}
  st,pos:=storeFor(p.SpanNode(a),slot);pl:=entry.Places[st.Places[0]]
  if field>=0&&(pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=field){t.Fatal("actual mutated receiver field does not match checked selection",key)}
  if field<0&&pl.Kind!=IRPlaceSymbol{t.Fatal("actual pointer variable reassignment was not whole storage")}
  method:="Add";if key=="p"{method="Step"}
  if !index.dominates(formations[method],pos)||!index.dominates(spawn,pos){t.Fatal("receiver mutation not after sample and launch",key)}
  for _,call:=range calls[method]{if !index.dominates(pos,call){t.Fatal("actual later receiver mutation not before invocation",key)}}
  mutations[key]=pos
  return true
 })
 if len(mutations)!=3{t.Fatal("actual two value field mutations and pointer reassignment missing")}
 // The actual caller observations must be ordinary checked index loads
 // from the original and reassigned carriers, all after the invocations,
 // and must be the actual sampled println operands, not method results.
 observations:=[]struct{name,base,field string;kind IROp;index,printArg int}{
  {"seenRows","rows","",IRMapLookup,1,2},
  {"newRows","ledger","Rows",IRMapLookup,1,3},
  {"oldOne","old","Items",IRLoad,1,6},
  {"oldZero","old","Items",IRLoad,0,7},
  {"newOne","p","Items",IRLoad,1,8},
 }
 var print IRInstr;prints:=0
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){prints++;print=i}}}
 if prints!=1||len(print.Inputs)!=10{t.Fatal("actual ten-observation println missing")}
 for _,obs:=range observations{
  decl,producer,pos:=initOf(obs.name)
  expr,ok:=decl.Rhs[0].(*ast.IndexExpr);if !ok||producer.Op!=obs.kind||len(producer.Places)!=1{t.Fatal("actual caller observation is not the checked index load",obs.name)}
  base:=expr.X
  if obs.field!=""{
   selector,ok:=base.(*ast.SelectorExpr)
   if !ok||selector.Sel.Name!=obs.field||source.Info.Selections[selector]==nil{t.Fatal("actual caller observation field differs",obs.name)}
   base=selector.X
  }
  id,ok:=base.(*ast.Ident)
  if !ok||source.Info.Uses[id]!=p.Symbols[needSlot(obs.base)].Object{t.Fatal("actual caller observation base differs",obs.name)}
  literal,ok:=expr.Index.(*ast.BasicLit)
  if !ok||literal.Kind!=token.INT||literal.Value!=fmt.Sprint(obs.index){t.Fatal("actual caller observation index differs",obs.name)}
  for _,sites:=range calls{for _,call:=range sites{if !index.dominates(call,pos){t.Fatal("actual caller observation not after all retained calls",obs.name)}}}
  printed,ok:=index.producer(print.Inputs[obs.printArg])
  if !ok||loadRoot(printed)!=needSlot(obs.name){t.Fatal("actual println does not sample checked caller observation",obs.name)}
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","_g_receiver","crate::go_map::Map<i64, i64>","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary retained receiver/shared worker emission missing "+marker)}
 }
}
