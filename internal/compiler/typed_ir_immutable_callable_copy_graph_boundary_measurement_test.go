package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Isolated source measurement, not a protected expected-refusal test.
// The currently source-qualified constructor families have exact local
// immutable slot/call proof for single slots. Measure the actual whole
// local copy graph independently before proposing any new origin rule.
func TestTypedIRImmutableCallableCopyGraphBoundaryMeasurement(t *testing.T){
 rows:=[]struct{name,source string;method bool}{
  {"bound-method-value",`package main
type Counter struct{ Rows []int }
func(c Counter) Add(d int)[]int{c.Rows[0]+=d;return c.Rows}
func worker(out chan any){out<-uint16(6)}
func main(){
 rows:=[]int{2,4};counter:=Counter{Rows:rows}
 out:=make(chan any,1);go worker(out)
 root:=counter.Add;left:=root;right:=root;tail:=left
 counter.Rows=[]int{30,40}
 a:=root(1);b:=left(2);c:=right(3);d:=tail(4)
 println(a[0],b[0],c[0],d[0],rows[0],counter.Rows[0],(<-out).(uint16))
}
`,true},
  {"capture-free-literal",`package main
func worker(out chan any){out<-uint16(6)}
func main(){
 rows:=[]int{2,4};out:=make(chan any,1);go worker(out)
 root:=func(v []int,delta int)[]int{v[0]+=delta;return v}
 left:=root;right:=root;tail:=left
 a:=root(rows,1);b:=left(rows,2);c:=right(rows,3);d:=tail(rows,4)
 println(a[0],b[0],c[0],d[0],rows[0],(<-out).(uint16))
}
`,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  entry:=p.Function(p.Entry);if entry==nil||!typedIRWorkerLocalCells(b,entry)||len(entry.CapturedCells)!=0{
   t.Fatal("actual no-environment callable owner missing")
  }
  ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
  if ix==nil||frame==nil{t.Fatal("actual complete original private-slot source/physical census missing")}
  slots:=map[string]IRSymbolID{}
  for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{
   if slots[obj.Name()]!=0{t.Fatal("duplicate actual local")};slots[obj.Name()]=id
  }}
  for _,name:=range []string{"rows","out","root","left","right","tail","a","b","c","d"}{
   if slots[name]==0{t.Fatal("actual distinct local missing",name)}
  }
  var ctor IRInstr;var form,spawn typedIRStaticCallablePosition;ctors,workers:=0,0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if i.Op==IRMakeClosure||i.Op==IRMethodRef{ctors++;ctor=i;form=at}
   if i.Op==IRGo{workers++;spawn=at;target:=p.Function(i.Symbol)
    if target==nil||target.Decl==nil||target.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil||
       len(i.Inputs)!=1{t.Fatal("actual independent direct worker differs")}
    ch,ok:=ix.producer(i.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||entry.Places[ch.Places[0]].Symbol!=slots["out"]{
     t.Fatal("actual worker did not sample its separate channel")
    }
   }
  }}
  if ctors!=1||workers!=1||!ix.dominates(spawn,form)||len(ctor.Results)!=1||ix.definitions[ctor.Results[0]]!=1||
     ix.positions[ctor.Results[0]]!=form||!ix.instructionAt(form,ctor)||
     row.method&&ctor.Op!=IRMethodRef||!row.method&&ctor.Op!=IRMakeClosure{t.Fatal("actual one origin constructor and independent worker differ")}
  type slotRow struct{obj *types.Var;decl *ast.AssignStmt;store IRInstr;at typedIRStaticCallablePosition}
  slotFacts:=map[string]slotRow{}
  expectedParent:=map[string]string{"left":"root","right":"root","tail":"left"}
  names:=[]string{"root","left","right","tail"}
  rootType:=p.Symbols[slots["root"]].Type
  for _,name:=range names{
   id:=slots[name];sy:=p.Symbols[id];obj,ok:=sy.Object.(*types.Var)
   if !ok||obj==nil||sy.Type!=rootType||!frame.census.owns(entry,id)||b.locals[entry.Instance][obj]!=id{
    t.Fatal("actual copy slot is not an exact uniquely owned private callable",name)
   }
   ds:=frame.declarations[obj];if len(ds)!=1{t.Fatal("actual exactly one source short declaration missing",name)}
   d:=ds[0];def,ok:=d.Lhs[0].(*ast.Ident)
   if !ok||ix.base.source.Info.Defs[def]!=obj{t.Fatal("actual source slot declaration differs",name)}
   stores:=0;var store IRInstr;var at typedIRStaticCallablePosition
   for _,place:=range frame.roots[id]{
    pl:=entry.Places[place]
    if pl.ID!=place||pl.Kind!=IRPlaceSymbol||pl.Type!=sy.Type||pl.Symbol!=id||pl.Parent!=0||pl.Base!=0||
       pl.Index!=0||len(pl.Field)!=0||frame.projected[place]||len(frame.placeUses[place])!=1{t.Fatal("actual copy slot whole-place roster differs",name)}
    pos:=frame.placeUses[place][0];i,ok:=frame.instruction(pos)
    if !ok||len(i.Places)!=1||i.Places[0]!=place||!typedIRRetainedPlainLocalEffect(i)||i.Symbol!=0{t.Fatal("actual copy slot physical effect differs")}
    if i.Op==IRStore{
     stores++;store=i;at=pos
     if len(store.Inputs)!=1||len(store.Results)!=0||p.SpanNode(d)!=store.Span||pl.Span!=p.SpanNode(def){
      t.Fatal("actual initializing whole slot store differs",name)
     }
    }else if i.Op!=IRLoad||len(i.Results)!=1||len(i.Inputs)!=0{t.Fatal("actual non-load/store slot use",name)}
   }
   effects:=frame.symbolEffects[id]
   if stores!=1||len(effects)!=1||!frame.once(at.block){t.Fatal("actual copy slot must be initialized once",name)}
   declare,ok:=frame.instruction(effects[0])
   if !ok||declare.Op!=IRDeclare||declare.Symbol!=id||declare.Type!=sy.Type||declare.Span!=store.Span||
      !frame.dominates(effects[0],at){t.Fatal("actual exact slot declaration/store order differs",name)}
   slotFacts[name]=slotRow{obj,d,store,at}
  }
  root:=slotFacts["root"];actual,err:=b.Graph.ActualType(entry.Instance,root.obj.Type())
  if err!=nil||!typedIRMethodSiteIdentical(actual,typedIRMethodSiteType(p,rootType))||
     root.store.Inputs[0]!=ctor.Results[0]||!frame.dominates(form,root.at)||frame.nonInput[ctor.Results[0]]||len(frame.inputUses[ctor.Results[0]])!=1||
     frame.inputUses[ctor.Results[0]][0]!=root.at{t.Fatal("actual original constructor's sole exact initialization missing",err)}
  constructor:=typedIRRetainedCapturefreeLiteralConstructor
  invocationProof:=typedIRRetainedCapturefreeLiteralInvocation
  if row.method{constructor=typedIRRetainedBoundMethodConstructor;invocationProof=nil}
  target,sig,ok:=constructor(frame,ctor,form,ast.Unparen(root.decl.Rhs[0]),actual)
  if !ok||target==nil||sig==nil||sig.Results().Len()!=1||len(target.Results)!=1||len(target.Params)!=sig.Params().Len()||
     !types.Identical(sig.Results().At(0).Type(),types.NewSlice(types.Typ[types.Int]))||len(target.Captures)+len(target.CapturedCells)!=0{
   t.Fatal("actual original independently checked supported constructor target missing")
  }
  if row.method{
   if target.Decl==nil||target.Decl.Name.Name!="Add"||target.Receiver==0||len(ctor.Inputs)!=1||sig.Params().Len()!=1{
    t.Fatal("actual sampled bound receiver/target differs")
   }
   receiver,ok:=ix.producer(ctor.Inputs[0])
   if !ok||receiver.Op!=IRLoad||len(receiver.Places)!=1||entry.Places[receiver.Places[0]].Symbol!=slots["counter"]{
    t.Fatal("actual root bound method did not sample original counter")
   }
  }else{
   g:=b.Graph.Closure(ctor.Closure);lit,ok:=ast.Unparen(root.decl.Rhs[0]).(*ast.FuncLit)
   if !ok||g==nil||g.Literal!=lit||target.Body!=lit.Body||len(g.Captures)!=0||
      len(ctor.Inputs)+len(ctor.Places)!=0||target.Receiver!=0||sig.Params().Len()!=2{t.Fatal("actual original no-environment literal differs")}
  }
  for name,parent:=range expectedParent{
   rhs,ok:=ast.Unparen(slotFacts[name].decl.Rhs[0]).(*ast.Ident)
   if !ok||ix.base.source.Info.Uses[rhs]!=slotFacts[parent].obj{t.Fatal("actual exact checked copy source object differs",name,parent)}
  }
  copies:=map[string]string{};callAt:=map[string]typedIRStaticCallablePosition{};resultAt:=map[string]typedIRStaticCallablePosition{}
  sourceUses:=map[string]map[*ast.Ident]bool{}
  resultNames:=map[string]string{"root":"a","left":"b","right":"c","tail":"d"}
  deltas:=map[string]int64{"root":1,"left":2,"right":3,"tail":4}
  for _,name:=range names{
   fact:=slotFacts[name];sourceUses[name]=map[*ast.Ident]bool{}
   for _,place:=range frame.roots[slots[name]]{
    at:=frame.placeUses[place][0];load,ok:=frame.instruction(at)
    if !ok{t.Fatal("actual source slot instruction missing")}
    if load.Op==IRStore{if at!=fact.at{t.Fatal("unexpected actual rebind")};continue}
    if load.Op!=IRLoad||len(load.Results)!=1||!frame.dominates(fact.at,at){t.Fatal("actual source slot load differs")}
    value:=load.Results[0];if ix.definitions[value]!=1||ix.positions[value]!=at||
       !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,entry,value),sig){t.Fatal("actual distinct callable load producer differs")}
    u:=ix.base.uses[value]
    if u.forbidden{
     uses:=frame.inputUses[value]
     if u.calls!=0||frame.nonInput[value]||len(uses)!=1{t.Fatal("actual copy load not sole exact store operand")}
     pos:=uses[0];store,ok:=frame.instruction(pos)
     if !ok||store.Op!=IRStore||len(store.Inputs)!=1||store.Inputs[0]!=value||len(store.Places)!=1||
        !frame.dominates(at,pos){t.Fatal("actual distinct copy store effect missing")}
     dest:="";id:=entry.Places[store.Places[0]].Symbol
     for _,candidate:=range names{if slots[candidate]==id{dest=candidate}}
     if dest==""||expectedParent[dest]!=name||copies[dest]!=""||slotFacts[dest].at!=pos{
      t.Fatal("actual unexpected copy topology or initialization source",name,dest)
     }
     rhs:=ast.Unparen(slotFacts[dest].decl.Rhs[0]).(*ast.Ident)
     if sourceUses[name][rhs]||ix.base.source.Info.Uses[rhs]!=fact.obj||p.SpanNode(rhs)!=load.Span||
        entry.Places[place].Span!=load.Span{t.Fatal("actual copy load source identity differs")}
     sourceUses[name][rhs]=true;copies[dest]=name
     continue
    }
    invocation:=typedIRStaticCallablePosition{u.block,u.index};call:=u.consumer
    if u.calls!=1||!frame.nonInput[value]||len(frame.inputUses[value])!=0||call.Op!=IRCall||call.Callee!=value||
       len(call.Inputs)!=sig.Params().Len()||len(call.Results)!=1||callAt[name].block!=0||
       !frame.dominates(at,invocation)||!ix.instructionAt(invocation,call){t.Fatal("actual sole direct terminal call differs",name)}
    expr,src,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
    if !ok||src!=ix.base.source{t.Fatal("actual checked call source missing")}
    ce:=expr.(*ast.CallExpr);ident,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
    if !ok||sourceUses[name][ident]||src.Info.Uses[ident]!=fact.obj||p.SpanNode(ident)!=load.Span||entry.Places[place].Span!=load.Span{
     t.Fatal("actual direct call source local differs",name)
    }
    sourceUses[name][ident]=true
    actual,err:=typedIRWorkerLocalIndirectWithLookups(b,entry,call,ix.base.sourceLookup,ix.producer)
    if err!=nil||actual==nil||!types.Identical(actual,sig){t.Fatal("actual checked terminal indirect signature differs",err)}
    if invocationProof!=nil&&!invocationProof(frame,target,sig,ce,call,at,invocation){t.Fatal("actual terminal capture-free argument corridor differs")}
    if !row.method{
     data,ok:=ix.producer(call.Inputs[0]);if !ok||data.Op!=IRLoad||len(data.Places)!=1||entry.Places[data.Places[0]].Symbol!=slots["rows"]{
      t.Fatal("actual terminal call sampled different caller data")
     }
    }
    delta,ok:=ix.producer(call.Inputs[len(call.Inputs)-1]);if !ok||delta.Op!=IRConst||delta.Constant==nil{t.Fatal("actual terminal distinct scalar missing")}
    n,ok:=constant.Int64Val(delta.Constant);if !ok||n!=deltas[name]{t.Fatal("actual terminal distinct scalar differs",name)}
    uses:=frame.inputUses[call.Results[0]];if len(uses)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual materialized alias result missing")}
    save,ok:=frame.instruction(uses[0])
    if !ok||save.Op!=IRStore||len(save.Places)!=1||entry.Places[save.Places[0]].Symbol!=slots[resultNames[name]]||
       !ix.dominates(invocation,uses[0]){t.Fatal("actual materialized result stored to wrong alias")}
    resultAt[name]=uses[0];callAt[name]=invocation
   }
   checked:=frame.census.checkedUses(ix.base.source,fact.obj)
   if len(checked)!=len(sourceUses[name]){t.Fatal("actual complete callable lexical copy/call use count differs",name)}
   for _,id:=range checked{if !sourceUses[name][id]{t.Fatal("unaccounted actual source callable use",name)}}
  }
  if len(copies)!=3||len(callAt)!=4||len(resultAt)!=4{t.Fatal("actual branch/fanout/chain copy and direct calls roster differs")}
  for dest,parent:=range expectedParent{if copies[dest]!=parent{t.Fatal("actual copy edge missing",dest,parent)}}
  for j:=1;j<len(names);j++{if !ix.dominates(resultAt[names[j-1]],callAt[names[j]]){t.Fatal("actual ordered terminal invocation differs")}}
  var reboundAt typedIRStaticCallablePosition
  if row.method{
   rebound:=0
   for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
    if i.Op!=IRStore||len(i.Places)!=1{continue}
    pl:=entry.Places[i.Places[0]]
    if pl.Kind!=IRPlaceField||pl.Parent==0||entry.Places[pl.Parent].Symbol!=slots["counter"]{continue}
    at:=typedIRStaticCallablePosition{block.ID,j};v,ok:=ix.producer(i.Inputs[0])
    if !ok||v.Op!=IRComposite||(len(pl.Field)!=1||pl.Field[0]!=0)||
       !ix.dominates(form,at)||!ix.dominates(at,callAt["root"]){t.Fatal("actual receiver rebind not after original sampling")}
    rebound++;reboundAt=at
   }}
   if rebound!=1{t.Fatal("actual separately rebound original owner missing")}
  }
  // Both selected original callable bodies really mutate the same
  // old indexed element of their sampled ordinary slice and return
  // that exact header. These source checks do not execute either body.
  storage:=func(f *IRFunction,id IRPlaceID,expected IRSymbolID,field bool)bool{
   if id==0||int(id)>=len(f.Places){return false}
   pl:=f.Places[id]
   if !field{return pl.Kind==IRPlaceSymbol&&pl.Symbol==expected}
   if pl.Kind!=IRPlaceField||pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Base!=0||
      len(pl.Field)!=1||pl.Field[0]!=0{return false}
   parent:=f.Places[pl.Parent]
   return parent.Kind==IRPlaceSymbol&&parent.Symbol==expected
  }
  indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool),expected IRSymbolID,field bool)bool{
   if id==0||int(id)>=len(f.Places){return false}
   pl:=f.Places[id]
   if pl.Kind!=IRPlaceIndex||pl.Base==0{return false}
   base,ok:=produce(pl.Base);key,kok:=produce(pl.Index)
   if !ok||!kok||base.Op!=IRLoad||len(base.Places)!=1||!storage(f,base.Places[0],expected,field)||
      key.Op!=IRConst||key.Constant==nil{return false}
   n,ok:=constant.Int64Val(key.Constant);return ok&&n==0
  }
  actualStorage:=target.Receiver
  if !row.method{actualStorage=target.Params[0]}
  deltaFormal:=target.Params[len(target.Params)-1]
  defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
  for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
   if positions[v].block!=0{t.Fatal("duplicate actual target value producer")}
   defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
  }}}
  produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  writes,returns:=0,0
  for _,block:=range target.Blocks[1:]{
   for j,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
    at:=typedIRStaticCallablePosition{block.ID,j}
    if !indexed(target,i.Places[0],produce,actualStorage,row.method)||len(i.Inputs)!=1{t.Fatal("actual originally sampled slice mutation differs")}
    val,ok:=produce(i.Inputs[0]);if !ok||val.Op!=IRBinary||val.Token!=token.ADD||len(val.Inputs)!=2{t.Fatal("actual old-element ADD differs")}
    old,ok:=produce(val.Inputs[0]);delta,dok:=produce(val.Inputs[1])
    if !ok||!dok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||
       delta.Op!=IRLoad||len(delta.Places)!=1||!storage(target,delta.Places[0],deltaFormal,false)||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[0]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[1]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[i.Inputs[0]],at){
     t.Fatal("actual original callable did not use the prior same-place element and actual scalar formal")
    };writes++
   }}
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual materialized alias return differs")}
    old,ok:=produce(block.Term.Inputs[0]);if !ok||old.Op!=IRLoad||len(old.Places)!=1||
       !storage(target,old.Places[0],actualStorage,row.method){t.Fatal("actual return did not preserve original slice alias")}
   }
  }
  if writes!=1||returns!=1{t.Fatal("actual original data mutation and returned alias roster differs")}
  prints:=0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRCall||i.Symbol==0||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("println"){continue}
   prints++;at:=typedIRStaticCallablePosition{block.ID,j};want:=6;if row.method{want=7}
   if len(i.Inputs)!=want||!ix.dominates(resultAt["tail"],at){t.Fatal("actual caller complete alias observation missing")}
   for k,name:=range []string{"a","b","c","d","rows"}{
    v,ok:=ix.producer(i.Inputs[k])
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(entry,v.Places[0],ix.producer,slots[name],false)||
       !ix.dominates(resultAt["tail"],ix.positions[i.Inputs[k]]){t.Fatal("actual caller post-call alias root/index differs",name)}
   }
   if row.method{
    v,ok:=ix.producer(i.Inputs[5])
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(entry,v.Places[0],ix.producer,slots["counter"],true)||
       !ix.dominates(reboundAt,ix.positions[i.Inputs[5]]){t.Fatal("actual independently rebound owner observation missing")}
   }
   v,ok:=ix.producer(i.Inputs[want-1]);if !ok||v.Op!=IRTypeAssert||len(v.Inputs)!=1{t.Fatal("actual independent shared worker result missing")}
   recv,ok:=ix.producer(v.Inputs[0]);if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1{t.Fatal("actual worker receive missing")}
   ch,ok:=ix.producer(recv.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!storage(entry,ch.Places[0],slots["out"],false){
    t.Fatal("actual independent same worker channel observation missing")
   }
  }}
  if prints!=1{t.Fatal("actual caller alias observations missing")}
  // The actual supported original constructor and all individual direct
  // terminal call shapes have been authenticated. The old generic
  // one-slot proof deliberately cannot follow copy-only load operands.
  receipt,ok:=frame.proveLocalCallable(ctor,form,constructor,invocationProof)
  if ok||receipt!=nil{t.Fatal("current one-slot callable receipt unexpectedly certifies copy graph")}
  if row.method{
   got,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||got==nil||len(got.targets)!=0{t.Fatal("actual independent method-only source roster differs")}
   edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,got)
   if ok||edges!=nil||targets!=nil{t.Fatal("current method receipt unexpectedly certifies copied local")}
  }else if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{
   t.Fatal("current literal receipt unexpectedly certifies copied local")
  }
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("current copy graph unexpectedly obtains ordinary parent region")}
  if plan,e:=prepareTypedIRSharedPointers(p,q);plan!=nil||e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage"){
   t.Fatal("current downstream mixed ordinary carrier boundary differs",e)
  }
  if e:=emitTypedIR(p,q);e==nil{t.Fatal("current copied callable program unexpectedly emits")}
 })}
}
