package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// One bounded ordinary command owns a set of zero-declared, finite,
// predeclared-int array slots. The first shared profile proves a single
// source-direct worker handoff and its reciprocal acknowledgment. All
// concurrent parent element accesses must be disjoint from worker accesses.
// It does not infer races from arbitrary Go schedules.
type typedIRSharedScalarArrayPlan struct {
 program *IRProgram
 entry, worker *IRFunction
 spawn IRInstr
 globals map[IRSymbolID]int64
 places map[*IRFunction]map[IRPlaceID]typedIRSharedScalarArrayAccess
 dynamic *typedIRSharedScalarArrayDynamicReceipt
}
type typedIRSharedScalarArrayAccess struct {
 root IRSymbolID
 projected, rootPlace IRPlace
 block IRBlockID
 at, indexAt int
 index int64
 write bool
}
type typedIRSharedScalarArraySource struct {
 root IRSymbolID
 index, operand, op IRSpan
 indexType types.Type
 n int64
 write bool
 phase int
}
type typedIRSharedScalarArrayTransfer struct {
 root IRSymbolID
 ident, span IRSpan
 op IROp
 stmt int
 row int
}

func (p *typedIRSharedScalarArrayPlan) root(id IRSymbolID) bool { return p!=nil && p.globals[id]>0 }
func (p *typedIRSharedScalarArrayPlan) workerRoot(f *IRFunction,id IRSymbolID) bool {
 return p!=nil && f==p.worker && p.root(id)
}
func (p *typedIRSharedScalarArrayPlan) access(f *IRFunction,id IRPlaceID,write bool)(typedIRSharedScalarArrayAccess,bool,error) {
 var zero typedIRSharedScalarArrayAccess
 if p==nil{return zero,false,nil}
 a,ok:=p.places[f][id]
 if !ok{return zero,false,nil}
 if id==0||int(id)>=len(f.Places)||!reflect.DeepEqual(a.projected,f.Places[id])||a.projected.Parent==0||int(a.projected.Parent)>=len(f.Places)||!reflect.DeepEqual(a.rootPlace,f.Places[a.projected.Parent])||a.write!=write{
  return zero,true,fmt.Errorf("different checked shared scalar array element access")
 }
 return a,true,nil
}

func typedIRSharedScalarArrayShape(p *IRProgram,s IRSymbol)(*types.Array,bool){
 if p.IntBits!=64||p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||s.Kind!=IRSymbolVar||!s.Global||s.External||s.Type==0||int(s.Type)>=len(p.Types)||p.Types[s.Type].Go==nil{return nil,false}
 a,ok:=types.Unalias(p.Types[s.Type].Go).(*types.Array)
 if !ok||a.Len()<=0||a.Len()>4096||!types.Identical(a.Elem(),types.Typ[types.Int]){return nil,false}
 obj,ok:=s.Object.(*types.Var)
 return a,ok&&types.Identical(obj.Type(),p.Types[s.Type].Go)
}

// The immutable checked source parent index is shared with the array
// census. Index each real top-level statement once, preserving the old
// first occurrence and -1 nonmember semantics without rescanning a
// straight-line body for every array access.
func typedIRSharedScalarArrayTopStatements(body *ast.BlockStmt)map[ast.Node]int{
 rows:=map[ast.Node]int{}
 if body==nil{return rows}
 for j,st:=range body.List{if _,exists:=rows[st];!exists{rows[st]=j}}
 return rows
}
func typedIRSharedScalarArrayStatementOrdinal(parents map[ast.Node]ast.Node,body *ast.BlockStmt,rows map[ast.Node]int,n ast.Node)int{
 for n!=nil&&parents[n]!=body{n=parents[n]}
 if j,ok:=rows[n];ok{return j}
 return -1
}

// Actual CFG reachability, optionally stopping before a particular
// block. A source declaration or static instruction count alone does
// not prove that a channel's OnceLock formation executes at startup.
func typedIRSharedScalarArrayReach(f *IRFunction,start,cut IRBlockID)map[IRBlockID]bool{
 if f==nil||start==0||int(start)>=len(f.Blocks){return nil}
 seen:=map[IRBlockID]bool{}
 todo:=[]IRBlockID{start}
 for len(todo)>0{
  id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if id==cut||seen[id]{continue}
  if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil}
  switch f.Blocks[id].Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:return nil}
  seen[id]=true;todo=append(todo,f.Blocks[id].Term.Targets...)
 }
 return seen
}
func typedIRSharedScalarArrayStartupOnce(p *IRProgram,entry *IRFunction,channels map[IRSymbolID]typedIRSharedChannelGlobal)bool{
 if p==nil||entry==nil||entry.Package==0||int(entry.Package)>=len(p.Packages)||len(channels)!=2||
  len(p.InitPackages)!=1||p.InitPackages[0]!=entry.Package{return false}
 pkg:=p.Packages[entry.Package]
 var startup *IRFunction
 selectedStores:=map[IRPlaceID]int{}
 for root,c:=range channels{
  if c.symbol!=root||c.initializer==nil||c.initializer==entry||!c.initializer.InitOwner||c.initializer.Package!=entry.Package||
     c.initializer.Symbol!=pkg.InitFunction||p.Function(c.initializer.Symbol)!=c.initializer||c.storePlace==0||
     startup!=nil&&startup!=c.initializer{return false}
  startup=c.initializer
  if _,duplicate:=selectedStores[c.storePlace];duplicate{return false};selectedStores[c.storePlace]=0
 }
 if startup==nil||startup.Decl!=nil||startup.Entry==0||int(startup.Entry)>=len(startup.Blocks){return false}
 // The synthetic package initialization is one root, not an ordinary
 // callable or a second explicit initializer. No alternate source/IR
 // invocation can repeat the otherwise unique physical store.
 for _,id:=range pkg.InitFuncs{if id==startup.Symbol{return false}}
 blocks:=map[IRBlockID]bool{}
 for _,f:=range p.Functions{
  if f==nil||len(f.Blocks)==0{return false}
  for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{
   if op.Symbol==startup.Symbol{return false}
   if f!=startup||op.Op!=IRStore{continue}
   for _,id:=range op.Places{
    if count,ok:=selectedStores[id];ok{
     if len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0{return false}
     selectedStores[id]=count+1;blocks[b.ID]=true
    }
   }
  }}
 }
 for _,count:=range selectedStores{if count!=1{return false}}
 all:=typedIRSharedScalarArrayReach(startup,startup.Entry,0)
 if all==nil{return false}
 normalReturn:=false
 for _,b:=range startup.Blocks[1:]{if all[b.ID]&&b.Term.Kind==IRReturn{normalReturn=true}}
 if !normalReturn{return false}
 // Every path that actually reaches main ends at a normal startup
 // return, and may not avoid either certified store block. No successor
 // of a store block may revisit it, including an otherwise valid
 // backedge. Deduplicate the common same-block two-channel formation.
 for id:=range blocks{
  if !all[id]{return false}
  bypass:=typedIRSharedScalarArrayReach(startup,startup.Entry,id)
  if bypass==nil{return false}
  for _,b:=range startup.Blocks[1:]{if bypass[b.ID]&&b.Term.Kind==IRReturn{return false}}
  for _,next:=range startup.Blocks[id].Term.Targets{
   reached:=typedIRSharedScalarArrayReach(startup,next,0)
   if reached==nil||reached[id]{return false}
  }
 }
 return true
}

func prepareTypedIRSharedScalarArrays(p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan,frozen *typedIRFrozenArrayPlan)*typedIRSharedScalarArrayPlan {
 plan,_:=prepareTypedIRSharedScalarArraysChecked(p,q,shared,frozen)
 if plan!=nil{return plan}
 return prepareTypedIRSharedDynamicScalarArrays(p,q,shared,frozen)
}
func prepareTypedIRSharedScalarArraysChecked(p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan,frozen *typedIRFrozenArrayPlan)(*typedIRSharedScalarArrayPlan,error){
 bad:=func(s string)(*typedIRSharedScalarArrayPlan,error){return nil,fmt.Errorf("shared scalar array: %s",s)}
 if p==nil||q==nil||q.program!=p||shared!=nil||frozen!=nil||p.Entry==0{return bad("ordinary ownership")}
 entry:=p.Function(p.Entry)
 if entry==nil||entry.Package==0||int(entry.Package)>=len(p.Packages){return bad("entry identity")}
 // Cheap trigger: no complete source scan for commands without a worker
 // whose actual place refers to a candidate mutable scalar array.
 trigger:=false
 seenWorkers:=map[*IRFunction]bool{}
 candidate:
 for _,f:=range p.Functions{if f!=nil{for _,b:=range f.Blocks{for _,i:=range b.Instrs{
  if i.Op!=IRGo{continue};w:=p.Function(i.Symbol);if w==nil||seenWorkers[w]{continue};seenWorkers[w]=true
  for _,pl:=range w.Places{if pl.Symbol!=0&&int(pl.Symbol)<len(p.Symbols){if _,ok:=typedIRSharedScalarArrayShape(p,p.Symbols[pl.Symbol]);ok{trigger=true;break candidate}}}
 }}}}
 if !trigger{return bad("no actual worker array candidate")}
 if q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||q.familyBindings==nil||
 q.familyBindings.Program!=p||q.familyBindings.Graph==nil||q.familyBindings.Graph.expanded!=len(q.familyBindings.Graph.instances)||
 !typedIRChannelOrdinaryOwnership(p)||!typedIRConcurrentSelectScope(p)||!typedIRSharedChannelStartupNoWorkers(p)||len(p.Packages)!=2{
  return bad("complete checked ordinary command")
 }
 if err:=p.checkSourceSnapshot();err!=nil{return bad(err.Error())}
 pkg:=p.Packages[entry.Package]
 source:=pkg.Source
 if source==nil||source.Info==nil||source.Type==nil||!source.Type.Complete()||len(source.Type.Imports())!=0{return bad("source package")}
 parents,ok:=typedIRFrozenArraySourceParents(p,entry.Package,nil);if !ok{return bad("source parents")}
 straight:=func(f *IRFunction)bool{
  return f!=nil&&f.Symbol!=0&&p.Function(f.Symbol)==f&&f.Decl!=nil&&f.Body!=nil&&f.Decl.Body==f.Body&&
   f.Package==entry.Package&&f.Receiver==0&&f.Closure==0&&!f.InitOwner&&f.ManualAdapter==0&&f.localResource==nil&&f.RangeDeferOwner==0&&
   len(f.Captures)+len(f.CapturedCells)+len(f.Results)+len(f.Params)==0&&len(f.Places)>0&&len(f.Values)>0&&len(f.Blocks)==2&&f.Entry==1&&f.Blocks[1].ID==1&&f.Blocks[1].Term.Kind==IRReturn
 }
 if !straight(entry){return bad("straight-line entry")}
 var worker *IRFunction
 spawnAt:=-1
 var spawn IRInstr
 for _,f:=range p.Functions{
  if f==nil{return bad("nil frame")}
  for _,b:=range f.Blocks[1:]{for at,i:=range b.Instrs{
   switch i.Op{
   case IRGo:
    if f!=entry||worker!=nil||verifyTypedIRGoInstruction(p,f,i)!=nil||len(i.Inputs)!=0{return bad("unique direct entry worker")}
    worker=p.Function(i.Symbol);spawnAt=at;spawn=i
   case IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer,IRMakeClosure,IRMethodRef,IRFuncRef:
    return bad("unproved alternate invocation or worker")
   }
  }}
 }
 if !straight(worker)||worker==entry||spawnAt<0{return bad("straight-line direct worker")}
 inst:=q.familyBindings.Graph.Instance(spawn.Instance)
 if inst==nil||inst.External||inst.Decl!=worker.Decl||inst.Origin!=p.Symbols[worker.Symbol].Object||len(inst.Args)!=0||inst.Package!=source{return bad("worker graph identity")}
 for _,f:=range p.Functions{if f!=entry&&f!=worker&&!f.InitOwner{return bad("alternate ordinary frame")}}
 entryObj,ok:=p.Symbols[entry.Symbol].Object.(*types.Func)
 if !ok||source.Info.Defs[entry.Decl.Name]!=entryObj{return bad("checked entry identity")}
 workerObj,ok:=p.Symbols[worker.Symbol].Object.(*types.Func)
 if !ok||source.Info.Defs[worker.Decl.Name]!=workerObj{return bad("checked worker identity")}
 spawnStmt:=-1
 statements:=map[*IRFunction]map[ast.Node]int{
  entry:typedIRSharedScalarArrayTopStatements(entry.Body),
  worker:typedIRSharedScalarArrayTopStatements(worker.Body),
 }
 statement:=func(f *IRFunction,n ast.Node)int{
  return typedIRSharedScalarArrayStatementOrdinal(parents,f.Body,statements[f],n)
 }
 for use,obj:=range source.Info.Uses{
  if obj==entryObj{return bad("alternate entry source reference")}
  if obj!=workerObj{continue}
  call,ok:=parents[use].(*ast.CallExpr);if !ok||call.Fun!=use||len(call.Args)!=0||call.Ellipsis.IsValid(){return bad("worker source call")}
  goStmt,ok:=parents[call].(*ast.GoStmt);if !ok||goStmt.Call!=call||p.SpanNode(call)!=spawn.Span||spawnStmt>=0{return bad("worker source GoStmt identity")}
  spawnStmt=statement(entry,goStmt);if spawnStmt<0{return bad("direct entry spawn statement")}
 }
 if spawnStmt<0{return bad("missing checked spawn")}
 // No callable route may re-enter either frame; only checked builtins
 // may occur in the two bodies that the handoff proof covers.
 for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
  if i.Symbol==entry.Symbol||i.Symbol==worker.Symbol&&i.Op!=IRGo{return bad("alternate actual entry/worker invocation")}
  if f!=entry&&f!=worker{continue}
  switch i.Op{case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRCall,IRGo,IRChanSend,IRChanRecv:default:return bad("unproved operation in shared array phase")}
  if len(i.SelectCases)!=0||i.SelectDefault{return bad("unproved select descriptor in shared array phase")}
  if i.Op!=IRCall{continue}
  if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0{return bad("unknown direct operation")}
  sym:=p.Symbols[i.Symbol]
  if sym.Kind!=IRSymbolBuiltin||sym.Object!=types.Universe.Lookup(sym.Name){return bad("nonbuiltin body call")}
  switch sym.Name{case "print","println","panic","min","max":default:return bad("unproved builtin body call")}
 }}}
 plan:=&typedIRSharedScalarArrayPlan{program:p,entry:entry,worker:worker,spawn:spawn,globals:map[IRSymbolID]int64{},places:map[*IRFunction]map[IRPlaceID]typedIRSharedScalarArrayAccess{}}
 channels:=map[IRSymbolID]typedIRSharedChannelGlobal{}
 var total int64
 for _,pl:=range worker.Places[1:]{
  if pl.Symbol==0{continue}
  if int(pl.Symbol)>=len(p.Symbols){return bad("actual worker symbol")}
  sy:=p.Symbols[pl.Symbol];if sy.Kind!=IRSymbolVar||!sy.Global&&!sy.External{continue}
  if sy.External||sy.Package!=entry.Package||sy.ID!=pl.Symbol{return bad("nonlocal worker global")}
  if plan.root(sy.ID){continue}
  if a,ok:=typedIRSharedScalarArrayShape(p,sy);ok{
   // A repeated physical place is not a new declaration proof. Check
   // the intended distinct-root and aggregate-cell limits before the
   // relatively expensive source declaration census of each new root.
   if len(plan.globals)>=16{return bad("bounded array roots and two handoff channels")}
   if a.Len()>4096-total{return bad("shared scalar array cell budget")}
   if !typedIRFrozenArrayZeroDeclaration(p,sy,sy.Object.(*types.Var),nil){return bad("array declaration")}
   plan.globals[sy.ID]=a.Len();total+=a.Len();continue
  }
  if _,known:=channels[sy.ID];known{continue}
  c,ok:=typedIRProveSharedChannelGlobal(p,sy.ID);if !ok{return bad("worker channel ownership")}
  ch,ok:=p.Types[sy.Type].Go.Underlying().(*types.Chan);if !ok||ch.Dir()!=types.SendRecv||!types.Identical(ch.Elem(),types.Typ[types.Int]){return bad("checked handoff channel type")}
  channels[sy.ID]=c
 }
 if len(plan.globals)==0||len(channels)!=2{return bad("bounded array roots and two handoff channels")}
 // Complete checked channel source roster and direct physical transfer
 // order. The two channel roots are independently authenticated by the
 // ordinary one-time channel formation proof, not guessed by name.
 transfers:=map[*IRFunction][]typedIRSharedScalarArrayTransfer{}
 channelUses:=map[*IRFunction]map[IRSpan]typedIRSharedScalarArrayTransfer{}
 for _,f:=range []*IRFunction{entry,worker}{
  channelUses[f]=map[IRSpan]typedIRSharedScalarArrayTransfer{}
  for j,st:=range f.Body.List{
   var ex ast.Expr;var op IROp;var span IRSpan
   switch x:=st.(type){
   case *ast.SendStmt:ex=x.Chan;op=IRChanSend;span=p.SpanNode(x)
   case *ast.ExprStmt:
    if recv,ok:=ast.Unparen(x.X).(*ast.UnaryExpr);ok&&recv.Op==token.ARROW{ex=recv.X;op=IRChanRecv;span=p.SpanNode(recv)}
   }
   if ex==nil{
    switch st.(type){case *ast.AssignStmt,*ast.DeclStmt,*ast.ExprStmt,*ast.GoStmt,*ast.ReturnStmt,*ast.EmptyStmt:default:return bad("nonstraight source statement")}
    continue
   }
   id,ok:=ast.Unparen(ex).(*ast.Ident);if !ok||ex!=id{return bad("direct handoff channel expression")}
   var root IRSymbolID
   for candidate:=range channels{if source.Info.Uses[id]==p.Symbols[candidate].Object{root=candidate}}
   if root==0||span.File==0{return bad("checked handoff source channel")}
   r:=typedIRSharedScalarArrayTransfer{root:root,ident:p.SpanNode(id),span:span,op:op,stmt:j,row:-1}
   transfers[f]=append(transfers[f],r);channelUses[f][r.ident]=r
  }
  if len(transfers[f])!=2{return bad("exact handoff/ack transfer roster")}
 }
 es,er:=transfers[entry][0],transfers[entry][1]
 wr,ws:=transfers[worker][0],transfers[worker][1]
 if es.op!=IRChanSend||er.op!=IRChanRecv||wr.op!=IRChanRecv||ws.op!=IRChanSend||es.root!=wr.root||er.root!=ws.root||es.root==er.root||spawnStmt>=es.stmt{
  return bad("source handoff and reciprocal acknowledgment order")
 }
 for use,obj:=range source.Info.Uses{
  for root:=range channels{
   if obj!=p.Symbols[root].Object{continue}
   f:=entry;if typedIRFrozenArraySourceOwner(parents,use)==worker.Decl{f=worker}
   if r,ok:=channelUses[f][p.SpanNode(use)];ok&&r.root==root{continue}
   // Existing channel ownership proof may admit unique entry formation;
   // this first scope only permits package-init formation instead.
   return bad("alternate checked channel reference")
  }
 }
 for _,c:=range channels{if c.initializer==nil||c.initializer==entry||c.initializer==worker||!c.initializer.InitOwner{return bad("package-startup channel formation")}}
 if !typedIRSharedScalarArrayStartupOnce(p,entry,channels){return bad("package-startup channel formation must execute exactly once on every normal path")}
 for _,f:=range []*IRFunction{entry,worker}{
  b:=f.Blocks[1]
  producers:=map[IRValueID]int{}
  uses:=map[IRValueID]int{}
  for at,i:=range b.Instrs{
   for _,v:=range i.Results{if _,dup:=producers[v];dup{return bad("duplicate physical SSA producer")};producers[v]=at}
   for _,v:=range i.Inputs{uses[v]++}
   if i.Callee!=0{uses[i.Callee]++}
  }
  for _,v:=range b.Term.Inputs{uses[v]++}
  for _,pl:=range f.Places[1:]{if pl.Base!=0{uses[pl.Base]++};if pl.Index!=0{uses[pl.Index]++}}
  rootsSeen:=map[IRPlaceID]int{}
  transferAt:=0
  for at,i:=range b.Instrs{
   if i.Op!=IRChanSend&&i.Op!=IRChanRecv{continue}
   if transferAt>=2{return bad("extra physical channel transfer")}
   r:=transfers[f][transferAt]
   if i.Op!=r.op||i.Span!=r.span||i.Type!=p.Symbols[r.root].Type||len(i.Results)!=0||len(i.Places)!=0{return bad("physical handoff source/operation")}
   if i.Op==IRChanSend&&len(i.Inputs)!=2||i.Op==IRChanRecv&&len(i.Inputs)!=1{return bad("physical handoff arity")}
   v:=i.Inputs[0];prior,ok:=producers[v]
   if !ok||prior>=at||uses[v]!=1{return bad("sampled channel producer order or use")}
   load:=b.Instrs[prior]
   if load.Op!=IRLoad||load.Span!=r.ident||len(load.Places)!=1||len(load.Inputs)!=0||len(load.Results)!=1||v==0||int(v)>=len(f.Values)||load.Results[0]!=v||load.Type!=p.Symbols[r.root].Type||f.Values[v].Type!=load.Type||f.Values[v].Span!=r.ident{return bad("physical handoff direct load")}
   pid:=load.Places[0];if pid==0||int(pid)>=len(f.Places){return bad("physical handoff place")}
   pl:=f.Places[pid]
   if pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Symbol!=r.root||pl.Type!=p.Symbols[r.root].Type||pl.Span!=r.ident||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return bad("physical handoff channel identity")}
   rootsSeen[pid]++
   r.row=at;transfers[f][transferAt]=r;transferAt++
  }
  if transferAt!=2{return bad("missing physical handoff transfer")}
  for _,pl:=range f.Places[1:]{
   if _,yes:=channels[pl.Symbol];yes&&rootsSeen[pl.ID]!=1{return bad("extra physical channel root")}
   if rootsSeen[pl.Parent]!=0{return bad("projected channel root")}
  }
  for _,i:=range b.Instrs{for _,pid:=range i.Places{if rootsSeen[pid]!=0{rootsSeen[pid]++}}}
  for _,n:=range rootsSeen{if n!=2{return bad("alternate physical channel use")}}
 }
 if spawnAt>=transfers[entry][0].row{return bad("physical spawn before send")}
 // Exact source array occurrence census. Both owners may use any
 // bounded constant index and any scalar expression in the admitted
 // phase; no source array identity may escape through a whole value.
 useRows:=map[*IRFunction]map[IRSpan]typedIRSharedScalarArraySource{entry:{},worker:{}}
 for use,obj:=range source.Info.Uses{
  var root IRSymbolID
  for candidate:=range plan.globals{if obj==p.Symbols[candidate].Object{root=candidate}}
  if root==0{continue}
  f:=entry;if typedIRFrozenArraySourceOwner(parents,use)==worker.Decl{f=worker}
  if typedIRFrozenArraySourceOwner(parents,use)!=f.Decl{return bad("source array use outside proved frame")}
  idx,ok:=parents[use].(*ast.IndexExpr);if !ok||idx.X!=use{return bad("whole or escaped source array use")}
  tv,ok:=source.Info.Types[ast.Unparen(idx.Index)];if !ok||tv.Type==nil||tv.Value==nil||tv.Value.Kind()!=constant.Int{return bad("nonconstant checked array index")}
  n,ok:=constant.Int64Val(tv.Value);if !ok||n<0||n>=plan.globals[root]{return bad("checked array index bounds")}
  j:=statement(f,idx);if j<0{return bad("array source statement owner")}
  phase:=0;if j>transfers[f][0].stmt{phase=1};if j>transfers[f][1].stmt{phase=2}
  if j==transfers[f][0].stmt||j==transfers[f][1].stmt||f==worker&&phase!=1{return bad("array access outside handoff phases")}
  var node ast.Node=idx
  for {par,ok:=parents[node].(*ast.ParenExpr);if !ok||par.X!=node{break};node=par}
  write:=false;opSpan:=p.SpanNode(idx)
  switch parent:=parents[node].(type){
  case *ast.UnaryExpr:if parent.Op==token.AND{return bad("array element address")}
  case *ast.AssignStmt:
   for _,lhs:=range parent.Lhs{if lhs==node{
    if parent.Tok!=token.ASSIGN||len(parent.Lhs)!=1||len(parent.Rhs)!=1{return bad("non-simple element store")}
    write=true;opSpan=p.SpanNode(parent)
   }}
  case *ast.IncDecStmt:if parent.X==node{return bad("compound element update")}
  case *ast.RangeStmt:return bad("range element assignment")
  }
  span:=p.SpanNode(use);if span.File==0||opSpan.File!=span.File{return bad("array occurrence extent")}
  if _,dup:=useRows[f][span];dup{return bad("duplicate source array occurrence")}
  useRows[f][span]=typedIRSharedScalarArraySource{root:root,index:p.SpanNode(idx),operand:p.SpanNode(ast.Unparen(idx.Index)),op:opSpan,indexType:tv.Type,n:n,write:write,phase:phase}
 }
 // Rejoin every actual root, projection and use with source occurrences,
 // including all non-owner frames. The indexed constant is compared to
 // the exact physical producer and checked source value.
 type word struct{root IRSymbolID;n int64}
 workerWords:=map[word]bool{};concurrentWords:=map[word]bool{}
 for _,f:=range p.Functions{
  roots:=map[IRPlaceID]typedIRSharedScalarArraySource{}
  projections:=map[IRPlaceID]typedIRSharedScalarArraySource{}
  children:=map[IRPlaceID]int{};uses:=map[IRPlaceID]int{};found:=map[IRSpan]int{}
  for j,pl:=range f.Places[1:]{
   if pl.ID!=IRPlaceID(j+1){return bad("physical place identity")}
   if plan.root(pl.Symbol){
    r,ok:=useRows[f][pl.Span]
    if !ok||r.root!=pl.Symbol||pl.Kind!=IRPlaceSymbol||pl.Type!=p.Symbols[pl.Symbol].Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return bad("physical array root identity")}
    roots[pl.ID]=r;found[pl.Span]++
   }
   if r,ok:=roots[pl.Parent];ok{
    if pl.Kind!=IRPlaceIndex||pl.Symbol!=0||pl.Base!=0||pl.Index==0||int(pl.Index)>=len(f.Values)||pl.Span!=r.index||pl.Type==0||int(pl.Type)>=len(p.Types)||
      !types.Identical(p.Types[pl.Type].Go,types.Typ[types.Int])||len(pl.Field)!=0{return bad("physical array projection identity")}
    projections[pl.ID]=r;children[pl.Parent]++
   }else if _,ok:=projections[pl.Parent];ok{return bad("nested projected array escape")}
  }
  for span:=range useRows[f]{if found[span]!=1{return bad("checked array occurrence not exactly one actual place")}}
  for id:=range roots{if children[id]!=1{return bad("root projection multiplicity")}}
  for _,b:=range f.Blocks[1:]{
   defs:=map[IRValueID]int{}
   for at,i:=range b.Instrs{for _,v:=range i.Results{if _,dup:=defs[v];dup{return bad("duplicate SSA producer")};defs[v]=at}}
   for at,i:=range b.Instrs{
    if plan.root(i.Symbol){return bad("direct array symbol operation")}
    for _,pid:=range i.Places{
     if _,ok:=roots[pid];ok{return bad("whole array operation")}
     r,ok:=projections[pid];if !ok{continue}
     uses[pid]++;if len(i.Places)!=1||i.Span!=r.op{return bad("physical element source operation")}
     pl:=f.Places[pid]
     if r.write{
      if i.Op!=IRStore||len(i.Inputs)!=1||len(i.Results)!=0||i.Inputs[0]==0||int(i.Inputs[0])>=len(f.Values)||f.Values[i.Inputs[0]].Type!=pl.Type{return bad("physical shared element store")}
     }else if i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||f.Values[i.Results[0]].Type!=pl.Type{return bad("physical shared element load")}
     prior,ok:=defs[pl.Index];if !ok||prior>=at{return bad("sampled index order")}
     producer:=b.Instrs[prior]
     if producer.Op!=IRConst||len(producer.Results)!=1||len(producer.Inputs)!=0||producer.Span!=r.operand||producer.Type==0||int(producer.Type)>=len(p.Types)||producer.Type!=f.Values[pl.Index].Type||f.Values[pl.Index].Span!=r.operand||!types.Identical(p.Types[producer.Type].Go,r.indexType)||producer.Constant==nil||producer.Constant.Kind()!=constant.Int{return bad("actual index producer/source extent")}
     n,exact:=constant.Int64Val(producer.Constant);if !exact||n!=r.n{return bad("actual checked index constant")}
     if len(transfers[f])!=2||b.ID!=1{return bad("physical access outside handoff frame")}
     phase:=0;if at>transfers[f][0].row{phase=1};if at>transfers[f][1].row{phase=2}
     if phase!=r.phase{return bad("source and physical handoff phase mismatch")}
     w:=word{r.root,r.n};if f==worker{workerWords[w]=true}else if phase==1{concurrentWords[w]=true}
     if plan.places[f]==nil{plan.places[f]=map[IRPlaceID]typedIRSharedScalarArrayAccess{}}
     plan.places[f][pid]=typedIRSharedScalarArrayAccess{root:r.root,projected:pl,rootPlace:f.Places[pl.Parent],block:b.ID,at:at,indexAt:prior,index:r.n,write:r.write}
    }
   }
  }
  for id:=range projections{if uses[id]!=1{return bad("projected element use multiplicity")}}
 }
 if len(workerWords)==0{return bad("missing actual worker array accesses")}
 for w:=range concurrentWords{if workerWords[w]{return bad("overlapping unsynchronized parent and worker array element")}}
 return plan,nil
}

func (p *typedIRSharedScalarArrayPlan) rustAccess(e irRustEmitter,id IRPlaceID,write bool,value string)(string,bool,error){
 if p!=nil&&p.dynamic!=nil{return p.dynamic.rustAccess(e,id,write,value)}
 a,handled,err:=p.access(e.fn,id,write)
 if err!=nil||!handled{return "",handled,err}
 if e.p!=p.program||e.block!=a.block||e.instructionIndex!=a.at||a.block==0||int(a.block)>=len(e.fn.Blocks){return "",true,fmt.Errorf("different shared scalar array access owner")}
 b:=e.fn.Blocks[a.block]
 if a.at<0||a.at>=len(b.Instrs)||a.indexAt<0||a.indexAt>=a.at{return "",true,fmt.Errorf("different shared scalar array access order")}
 row,indexRow:=b.Instrs[a.at],b.Instrs[a.indexAt]
 if len(row.Places)!=1||row.Places[0]!=id||write&&row.Op!=IRStore||!write&&row.Op!=IRLoad||indexRow.Op!=IRConst||len(indexRow.Results)!=1||indexRow.Results[0]!=a.projected.Index||indexRow.Type!=e.fn.Values[a.projected.Index].Type||indexRow.Span!=e.fn.Values[a.projected.Index].Span||indexRow.Constant==nil||indexRow.Constant.Kind()!=constant.Int{return "",true,fmt.Errorf("different shared scalar array sampled index row")}
 n,exact:=constant.Int64Val(indexRow.Constant);if !exact||n!=a.index{return "",true,fmt.Errorf("different shared scalar array sampled index value")}
 index,err:=e.memoryIndex(a.projected.Index)
 if err!=nil{return "",true,err}
 elem:=e.symbol(a.root)+"[usize::try_from("+index+").expect(\"array index out of range\")]"
 if write{return elem+".store("+value+", std::sync::atomic::Ordering::SeqCst);\n",true,nil}
 return elem+".load(std::sync::atomic::Ordering::SeqCst)",true,nil
}
