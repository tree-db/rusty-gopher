package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "slices"
)

// The dynamic profile is deliberately separate from the one-shot
// constant-index handoff. It authenticates a unique producer's bounded
// index tokens and the actual receiving frame's identity before granting
// any mutable global storage authority.
type typedIRSharedDynamicPoint struct{ block IRBlockID; at int; op IRInstr }
type typedIRSharedDynamicFrame struct {
 fn *IRFunction
 defs map[IRValueID]typedIRSharedDynamicPoint
 uses map[IRValueID]int
 predecessors map[IRBlockID][]IRBlockID
 reachable map[IRBlockID]bool
 bypass map[IRBlockID]map[IRBlockID]bool
}
type typedIRSharedDynamicChannel struct {
 root,origin IRSymbolID
 object *types.Var
 frame *typedIRSharedDynamicFrame
 formed ast.Expr
 declaration *ast.AssignStmt
 init typedIRSharedDynamicPoint
 loads map[IRValueID]IRSpan
 sourceUses map[IRSpan]bool
}
type typedIRSharedDynamicTransfer struct {
 frame *typedIRSharedDynamicFrame
 point typedIRSharedDynamicPoint
 channel *typedIRSharedDynamicChannel
 source ast.Node
 payload ast.Expr
 payloadValue IRValueID
 receive bool
}
type typedIRSharedDynamicLoop struct {
 frame *typedIRSharedDynamicFrame
 source *ast.ForStmt
 counter *types.Var
 slot IRSymbolID
 limit int64
 initial,header,body,post,done IRBlockID
 bodyRegion map[IRBlockID]bool
}
type typedIRSharedDynamicToken struct {
 frame *typedIRSharedDynamicFrame
 object *types.Var
 slot IRSymbolID
 source *ast.AssignStmt
 store typedIRSharedDynamicPoint
}
type typedIRSharedDynamicAccess struct {
 root IRSymbolID
 rootPlace,projection IRPlace
 point,indexProducer typedIRSharedDynamicPoint
 slot IRSymbolID
 write bool
}
type typedIRSharedScalarArrayDynamicReceipt struct{
 program *IRProgram
 entry,producer,worker *IRFunction
 spawns map[typedIRFrozenArraySpawnKey]IRInstr
 scheduler *typedIRRuntimeTargetProvider
 accesses map[*IRFunction]map[IRPlaceID]typedIRSharedDynamicAccess
}

func typedIRSharedDynamicReach(f *IRFunction,start,cut IRBlockID)map[IRBlockID]bool{
 return typedIRSharedScalarArrayReach(f,start,cut)
}
func typedIRSharedDynamicFrameFor(f *IRFunction)*typedIRSharedDynamicFrame{
 if f==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Places)==0||len(f.Values)==0{return nil}
 x:=&typedIRSharedDynamicFrame{fn:f,defs:map[IRValueID]typedIRSharedDynamicPoint{},uses:map[IRValueID]int{},predecessors:map[IRBlockID][]IRBlockID{},bypass:map[IRBlockID]map[IRBlockID]bool{}}
 x.reachable=typedIRSharedDynamicReach(f,f.Entry,0);if x.reachable==nil{return nil}
 for j,b:=range f.Blocks[1:]{
  if b.ID!=IRBlockID(j+1){return nil}
  switch b.Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:return nil}
  for _,v:=range b.Term.Inputs{x.uses[v]++}
  if x.reachable[b.ID]{for _,to:=range b.Term.Targets{x.predecessors[to]=append(x.predecessors[to],b.ID)}}
  for at,i:=range b.Instrs{
   for _,v:=range i.Results{if v==0||int(v)>=len(f.Values){return nil};if _,ok:=x.defs[v];ok{return nil};x.defs[v]=typedIRSharedDynamicPoint{b.ID,at,i}}
   for _,v:=range i.Inputs{x.uses[v]++}
   if i.Callee!=0{x.uses[i.Callee]++}
   // The checked SelectCases channel/send values duplicate the flat
   // operand list; verifyTypedIRSelectCommit checks this exact roster.
  }
 }
 for j,pl:=range f.Places[1:]{if pl.ID!=IRPlaceID(j+1){return nil};if pl.Base!=0{x.uses[pl.Base]++};if pl.Index!=0{x.uses[pl.Index]++}}
 return x
}
func (x *typedIRSharedDynamicFrame) pointBefore(a,b typedIRSharedDynamicPoint)bool{
 if a.block==0||b.block==0||!x.reachable[a.block]||!x.reachable[b.block]{return false}
 if a.block==b.block{return a.at<b.at}
 bypass,known:=x.bypass[a.block];if !known{bypass=typedIRSharedDynamicReach(x.fn,x.fn.Entry,a.block);x.bypass[a.block]=bypass}
 return bypass!=nil&&!bypass[b.block]
}
func (x *typedIRSharedDynamicFrame) load(p *IRProgram,id IRValueID,slot IRSymbolID,opSpan,placeSpan IRSpan)(typedIRSharedDynamicPoint,bool){
 zero:=typedIRSharedDynamicPoint{}
 if id==0||int(id)>=len(x.fn.Values)||slot==0||int(slot)>=len(p.Symbols){return zero,false}
 pt,ok:=x.defs[id];if !ok||pt.op.Op!=IRLoad||pt.op.Span!=opSpan||len(pt.op.Inputs)!=0||len(pt.op.Results)!=1||pt.op.Results[0]!=id||len(pt.op.Places)!=1{return zero,false}
 pid:=pt.op.Places[0];if pid==0||int(pid)>=len(x.fn.Places){return zero,false}
 pl:=x.fn.Places[pid]
 if pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Type!=p.Symbols[slot].Type||pl.Span!=placeSpan||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
  pt.op.Type!=pl.Type||x.fn.Values[id].Type!=pl.Type||x.fn.Values[id].Span!=opSpan{return zero,false}
 return pt,true
}
func (x *typedIRSharedDynamicFrame) exactConst(p *IRProgram,id IRValueID,span IRSpan,want int64)(typedIRSharedDynamicPoint,bool){
 zero:=typedIRSharedDynamicPoint{}
 pt,ok:=x.defs[id];if !ok||id==0||int(id)>=len(x.fn.Values)||pt.op.Op!=IRConst||pt.op.Span!=span||len(pt.op.Inputs)!=0||len(pt.op.Results)!=1||pt.op.Results[0]!=id||len(pt.op.Places)!=0||pt.op.Constant==nil||pt.op.Constant.Kind()!=constant.Int||
  pt.op.Type==0||int(pt.op.Type)>=len(p.Types)||pt.op.Type!=x.fn.Values[id].Type||x.fn.Values[id].Span!=span{return zero,false}
 gt:=p.Types[pt.op.Type].Go
 if !types.Identical(gt,types.Typ[types.Int])&&!types.Identical(gt,types.Typ[types.UntypedInt]){return zero,false}
 n,exact:=constant.Int64Val(pt.op.Constant);if !exact||n!=want{return zero,false}
 return pt,true
}
func typedIRSharedDynamicWhole(p *IRProgram,f *IRFunction,pid IRPlaceID,slot IRSymbolID)bool{
 if pid==0||int(pid)>=len(f.Places)||slot==0||int(slot)>=len(p.Symbols){return false}
 pl:=f.Places[pid];return pl.ID==pid&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Type==p.Symbols[slot].Type&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
}
func typedIRSharedDynamicLocal(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,obj *types.Var)(IRSymbolID,bool){
 if obj==nil||b==nil||b.Program!=p||f==nil{return 0,false}
 slot:=b.locals[f.Instance][obj];if slot==0||int(slot)>=len(p.Symbols){return 0,false}
 sy:=p.Symbols[slot]
 return slot,sy.ID==slot&&sy.Kind==IRSymbolVar&&!sy.Global&&!sy.External&&sy.Package==f.Package&&sy.Object==obj&&sy.Type!=0&&int(sy.Type)<len(p.Types)&&types.Identical(p.Types[sy.Type].Go,obj.Type())
}
func typedIRSharedDynamicChannelType(t types.Type)bool{
 if t==nil{return false}
 ch,ok:=types.Unalias(t).(*types.Chan)
 return ok&&ch.Dir()==types.SendRecv&&types.Identical(ch.Elem(),types.Typ[types.Int])
}
func typedIRSharedDynamicUseChannel(p *IRProgram,c *typedIRSharedDynamicChannel,expr ast.Expr,id IRValueID,at typedIRSharedDynamicPoint,info *types.Info)bool{
 ident,ok:=ast.Unparen(expr).(*ast.Ident);if !ok||info.Uses[ident]!=c.object{return false}
 span:=p.SpanNode(ident)
 pt,ok:=c.frame.load(p,id,c.root,span,span)
 if !ok||!c.frame.pointBefore(pt,at)||c.declaration!=nil&&!c.frame.pointBefore(c.init,pt)||c.frame.uses[id]!=1||c.sourceUses[span]{return false}
 if _,dup:=c.loads[id];dup{return false}
 c.loads[id]=span;c.sourceUses[span]=true
 return true
}
func typedIRSharedDynamicChannelForExpr(info *types.Info,bindings map[types.Object]*typedIRSharedDynamicChannel,expr ast.Expr)*typedIRSharedDynamicChannel{
 ident,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return nil}
 return bindings[info.Uses[ident]]
}
func typedIRSharedDynamicChannelFormation(p *IRProgram,b *typedIRInstanceBindings,entry *typedIRSharedDynamicFrame,info *types.Info)(map[types.Object]*typedIRSharedDynamicChannel,error){
 out:=map[types.Object]*typedIRSharedDynamicChannel{}
 bad:=func()(map[types.Object]*typedIRSharedDynamicChannel,error){return nil,fmt.Errorf("dynamic shared array: unproved canonical local channel formation")}
 // Every relevant channel begins as an actual checked, independently
 // made local header. A later source/physical census prohibits aliases.
 for _,stmt:=range entry.fn.Body.List{
  a,ok:=stmt.(*ast.AssignStmt);if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{continue}
  id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);if !ok{continue}
  obj,ok:=info.Defs[id].(*types.Var);if !ok||!typedIRSharedDynamicChannelType(obj.Type()){continue}
  call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)<1||len(call.Args)>2{return bad()}
  fun,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||info.Uses[fun]!=types.Universe.Lookup("make")||!types.Identical(info.TypeOf(call),obj.Type()){return bad()}
  if len(call.Args)==2{
   tv:=info.Types[ast.Unparen(call.Args[1])]
   if tv.Value==nil||tv.Value.Kind()!=constant.Int||constant.Sign(tv.Value)<0{return bad()}
   n,exact:=constant.Int64Val(tv.Value);if !exact||n>4096{return bad()}
  }
  root,ok:=typedIRSharedDynamicLocal(p,b,entry.fn,obj);if !ok||out[obj]!=nil||len(out)>=4{return bad()}
  var makeRow,store,declare typedIRSharedDynamicPoint
  for _,block:=range entry.fn.Blocks[1:]{for at,i:=range block.Instrs{
   pt:=typedIRSharedDynamicPoint{block.ID,at,i}
   if i.Op==IRMake&&i.Span==p.SpanNode(call){
    if makeRow.block!=0||i.Type!=p.Symbols[root].Type||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("make")||
      len(i.Results)!=1||len(i.Inputs)!=len(call.Args)-1{return bad()}
    makeRow=pt
   }
   if i.Symbol==root{
    if i.Op!=IRDeclare||i.Span!=p.SpanNode(a)||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0||declare.block!=0{return bad()};declare=pt
   }
   for _,place:=range i.Places{
    if !typedIRSharedDynamicWhole(p,entry.fn,place,root)||i.Op!=IRStore{continue}
    if store.block!=0||i.Span!=p.SpanNode(a)||len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0||entry.fn.Places[place].Span!=p.SpanNode(id){return bad()}
    store=pt
   }
  }}
  if makeRow.block==0||declare.block==0||store.block==0||makeRow.block!=declare.block||declare.block!=store.block||!typedIRSharedDynamicNoRevisit(entry.fn,store.block)||
   makeRow.at>=declare.at||declare.at>=store.at||store.op.Inputs[0]!=makeRow.op.Results[0]||entry.uses[makeRow.op.Results[0]]!=1{return bad()}
  if len(call.Args)==2{
   n,_:=constant.Int64Val(info.Types[ast.Unparen(call.Args[1])].Value)
   cap,ok:=entry.exactConst(p,makeRow.op.Inputs[0],p.SpanNode(ast.Unparen(call.Args[1])),n)
   if !ok||!entry.pointBefore(cap,makeRow){return bad()}
  }
  out[obj]=&typedIRSharedDynamicChannel{root:root,origin:root,object:obj,frame:entry,formed:call,declaration:a,init:store,loads:map[IRValueID]IRSpan{},sourceUses:map[IRSpan]bool{}}
 }
 if len(out)==0||len(out)>4{return bad()}
 return out,nil
}

func typedIRSharedDynamicChannelCensus(p *IRProgram,c *typedIRSharedDynamicChannel,info *types.Info)bool{
 f:=c.frame.fn
 roots:=map[IRPlaceID]int{}
 for _,pl:=range f.Places[1:]{
  if pl.Symbol==c.root{
   if !typedIRSharedDynamicWhole(p,f,pl.ID,c.root){return false};roots[pl.ID]=0
  }
  if _,exists:=roots[pl.Parent];exists{return false}
 }
 declarations,stores,loads:=0,0,0
 for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
  if i.Symbol==c.root{
   if c.declaration==nil||i.Op!=IRDeclare||i.Span!=p.SpanNode(c.declaration){return false};declarations++
  }
  for _,pid:=range i.Places{
   n,ok:=roots[pid];if !ok{continue};roots[pid]=n+1
   if len(i.Places)!=1{return false}
   switch i.Op{
   case IRLoad:
    if len(i.Results)!=1{return false};span,known:=c.loads[i.Results[0]];if !known||span!=i.Span{return false};loads++
   case IRStore:
    if c.declaration==nil||block.ID!=c.init.block||at!=c.init.at{return false};stores++
   default:return false
   }
  }
 }}
 for _,n:=range roots{if n!=1{return false}}
 if loads!=len(c.loads){return false}
 if c.declaration!=nil{if stores!=1||declarations!=1{return false}}else if stores!=0||declarations!=0{return false}
 uses:=0
 for ident,obj:=range info.Uses{if obj==c.object{uses++;if !c.sourceUses[p.SpanNode(ident)]{return false}}}
 return uses==len(c.sourceUses)
}

func typedIRSharedDynamicCallChannels(p *IRProgram,b *typedIRInstanceBindings,entry,target *typedIRSharedDynamicFrame,call *ast.CallExpr,point typedIRSharedDynamicPoint,
 origins map[types.Object]*typedIRSharedDynamicChannel,formals map[types.Object]*typedIRSharedDynamicChannel,info *types.Info)bool{
 i:=point.op
 obj,ok:=p.Symbols[target.fn.Symbol].Object.(*types.Func)
 if !ok||obj==nil||info.Defs[target.fn.Decl.Name]!=obj||call==nil||call.Ellipsis.IsValid()||p.SpanNode(call)!=i.Span{return false}
 fun,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||info.Uses[fun]!=obj{return false}
 sig,ok:=obj.Type().(*types.Signature);if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Results().Len()!=0||len(i.Inputs)!=len(call.Args)||len(i.Inputs)!=len(target.fn.Params)||len(i.Inputs)!=sig.Params().Len(){return false}
 inst:=b.Graph.Instance(i.Instance)
 if inst==nil||inst.External||inst.Origin!=obj||inst.Decl!=target.fn.Decl||inst.Package!=p.SourcePackage(target.fn.Package)||b.functions[i.Instance]!=target.fn.Symbol{return false}
 channels:=0
 for at,arg:=range call.Args{
  t:=sig.Params().At(at)
  if !typedIRSharedDynamicChannelType(t.Type()){
   // Other argument identities cannot carry a token or channel alias.
   // Their ordinary checked scalar sampling is owned by the common
   // direct call / Go invocation verifier, not this receipt.
   bt,ok:=t.Type().Underlying().(*types.Basic)
   if !ok||bt.Info()&(types.IsInteger|types.IsBoolean|types.IsString|types.IsFloat)==0{return false}
   continue
  }
  channels++
  c:=typedIRSharedDynamicChannelForExpr(info,origins,arg);if c==nil||!types.Identical(c.object.Type(),t.Type())||!typedIRSharedDynamicUseChannel(p,c,arg,i.Inputs[at],point,info){return false}
  slot,ok:=typedIRSharedDynamicLocal(p,b,target.fn,t);if !ok||slot!=target.fn.Params[at]{return false}
  if old,known:=formals[t];known{
   if old.root!=slot||old.origin!=c.origin{return false}
  }else{
   for _,other:=range formals{if other.origin==c.origin{return false}}
   formals[t]=&typedIRSharedDynamicChannel{root:slot,origin:c.origin,object:t,frame:target,loads:map[IRValueID]IRSpan{},sourceUses:map[IRSpan]bool{}}
  }
 }
 return channels!=0
}

func typedIRSharedDynamicTransfers(p *IRProgram,x *typedIRSharedDynamicFrame,bindings map[types.Object]*typedIRSharedDynamicChannel,info *types.Info)([]typedIRSharedDynamicTransfer,error){
 bad:=func()([]typedIRSharedDynamicTransfer,error){return nil,fmt.Errorf("dynamic shared array: unproved direct checked channel transfer")}
 // Source-only channel transfers and their actual occurrence are
 // independently joined, including the single selected receive case.
 nodes:=map[IRSpan]ast.Node{}
 duplicate:=false
 ast.Inspect(x.fn.Body,func(n ast.Node)bool{
  switch v:=n.(type){
  case *ast.FuncLit:duplicate=true;return false
  case *ast.SendStmt,*ast.SelectStmt:
   span:=p.SpanNode(v);if nodes[span]!=nil{duplicate=true};nodes[span]=v
  case *ast.UnaryExpr:
   if v.Op==token.ARROW{span:=p.SpanNode(v);if nodes[span]!=nil{duplicate=true};nodes[span]=v}
  }
  return !duplicate
 })
 if duplicate{return bad()}
 var out []typedIRSharedDynamicTransfer
 seen:=map[IRSpan]bool{}
 for _,block:=range x.fn.Blocks[1:]{for at,i:=range block.Instrs{
  if i.Op!=IRChanSend&&i.Op!=IRChanRecv&&i.Op!=IRSelectCommit{continue}
  pt:=typedIRSharedDynamicPoint{block.ID,at,i}
  if !x.reachable[block.ID]||seen[i.Span]{return bad()}
  n:=nodes[i.Span];var channel,payload ast.Expr;var channelValue,payloadValue IRValueID;recv:=false
  switch i.Op{
  case IRChanSend:
   send,ok:=n.(*ast.SendStmt);if !ok||len(i.Inputs)!=2||len(i.Results)!=0||len(i.Places)!=0{return bad()}
   channel,payload=send.Chan,send.Value;channelValue,payloadValue=i.Inputs[0],i.Inputs[1]
  case IRChanRecv:
   receive,ok:=n.(*ast.UnaryExpr);if !ok||receive.Op!=token.ARROW||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0{return bad()}
   recv=true;channel=receive.X;payload=receive;channelValue,payloadValue=i.Inputs[0],i.Results[0]
  case IRSelectCommit:
   selected,ok:=n.(*ast.SelectStmt);if !ok||selected.Body==nil||len(selected.Body.List)!=1||len(i.SelectCases)!=1||i.SelectDefault||
    len(i.Inputs)!=1||len(i.Results)!=3||verifyTypedIRSelectCommit(p,x.fn,i)!=nil{return bad()}
   clause,ok:=selected.Body.List[0].(*ast.CommClause);if !ok{return bad()}
   assign,ok:=clause.Comm.(*ast.AssignStmt);if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return bad()}
   receive,ok:=ast.Unparen(assign.Rhs[0]).(*ast.UnaryExpr);if !ok||receive.Op!=token.ARROW||i.SelectCases[0].Send!=0||i.SelectCases[0].Channel!=i.Inputs[0]{return bad()}
   recv=true;channel=receive.X;payload=receive;channelValue,payloadValue=i.Inputs[0],i.Results[1]
   // Rejoin actual selected true ordinal before the original payload
   // binding can introduce a worker's per-iteration token.
   if block.Term.Kind!=IRBranch||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2||block.Term.Span!=p.SpanNode(clause){return bad()}
   pred,ok:=x.defs[block.Term.Inputs[0]]
   if !ok||pred.block!=block.ID||pred.at<=at||pred.op.Op!=IRBinary||pred.op.Token!=token.EQL||pred.op.Span!=p.SpanNode(clause)||len(pred.op.Inputs)!=2||pred.op.Inputs[0]!=i.Results[0]||len(pred.op.Results)!=1||pred.op.Results[0]!=block.Term.Inputs[0]{return bad()}
   ord,ok:=x.exactConst(p,pred.op.Inputs[1],p.SpanNode(clause),0);if !ok||ord.block!=block.ID||ord.at<=at||ord.at>=pred.at{return bad()}
   if x.uses[i.Results[0]]!=1||x.uses[i.Results[2]]!=0{return nil,fmt.Errorf("dynamic shared array: copied receive ordinal or status use")}
   seen[p.SpanNode(receive)]=true
  }
  c:=typedIRSharedDynamicChannelForExpr(info,bindings,channel)
  if c==nil||!typedIRSharedDynamicUseChannel(p,c,channel,channelValue,pt,info){return bad()}
  if i.Op!=IRSelectCommit&&i.Type!=p.Symbols[c.root].Type||i.Op==IRSelectCommit&&i.SelectCases[0].ChannelType!=p.Symbols[c.root].Type{return bad()}
  if payloadValue==0||int(payloadValue)>=len(x.fn.Values){return bad()}
  ty:=x.fn.Values[payloadValue].Type;if ty==0||int(ty)>=len(p.Types)||!types.Identical(p.Types[ty].Go,types.Typ[types.Int]){return bad()}
  seen[i.Span]=true
  out=append(out,typedIRSharedDynamicTransfer{x,pt,c,n,payload,payloadValue,recv})
 }}
 for span:=range nodes{if !seen[span]{return bad()}}
 return out,nil
}

func typedIRSharedDynamicNoRevisit(f *IRFunction,block IRBlockID)bool{
 if block==0||int(block)>=len(f.Blocks){return false}
 for _,next:=range f.Blocks[block].Term.Targets{
  seen:=typedIRSharedDynamicReach(f,next,0)
  if seen==nil||seen[block]{return false}
 }
 return true
}
func typedIRSharedDynamicLoopOwner(parents map[ast.Node]ast.Node,n ast.Node)*ast.ForStmt{
 for n!=nil{switch x:=n.(type){case *ast.ForStmt:return x;case *ast.FuncDecl,*ast.FuncLit:return nil};n=parents[n]}
 return nil
}

func typedIRSharedDynamicCountedLoop(p *IRProgram,b *typedIRInstanceBindings,x *typedIRSharedDynamicFrame,loop *ast.ForStmt,info *types.Info,parents map[ast.Node]ast.Node)(*typedIRSharedDynamicLoop,error){
 bad:=func()(*typedIRSharedDynamicLoop,error){return nil,fmt.Errorf("dynamic shared array: unproved unique counted token induction")}
 if loop==nil||loop.Body==nil{return bad()}
 initial,ok:=loop.Init.(*ast.AssignStmt);if !ok||initial.Tok!=token.DEFINE||len(initial.Lhs)!=1||len(initial.Rhs)!=1{return bad()}
 id,ok:=ast.Unparen(initial.Lhs[0]).(*ast.Ident);if !ok{return bad()}
 counter,ok:=info.Defs[id].(*types.Var);if !ok||!types.Identical(counter.Type(),types.Typ[types.Int]){return bad()}
 slot,ok:=typedIRSharedDynamicLocal(p,b,x.fn,counter);if !ok{return bad()}
 initialTV:=info.Types[ast.Unparen(initial.Rhs[0])]
 if initialTV.Value==nil||initialTV.Value.Kind()!=constant.Int||constant.Sign(initialTV.Value)!=0{return bad()}
 cond,ok:=ast.Unparen(loop.Cond).(*ast.BinaryExpr);if !ok||cond.Op!=token.LSS{return bad()}
 condID,ok:=ast.Unparen(cond.X).(*ast.Ident);if !ok||info.Uses[condID]!=counter{return bad()}
 bound:=info.Types[ast.Unparen(cond.Y)]
 if bound.Value==nil||bound.Value.Kind()!=constant.Int{return bad()}
 limit,exact:=constant.Int64Val(bound.Value);if !exact||limit<=0||limit>4096{return bad()}
 post,ok:=loop.Post.(*ast.IncDecStmt);if !ok||post.Tok!=token.INC{return bad()}
 postID,ok:=ast.Unparen(post.X).(*ast.Ident);if !ok||info.Uses[postID]!=counter{return bad()}
 // A counted token may be sampled through scalar source expressions,
 // but its binding itself has only the one checked increment writer.
 sourceReads:=map[IRSpan]bool{}
 for ident,obj:=range info.Uses{
  if obj!=counter||ident==condID||ident==postID{continue}
  if typedIRSharedDynamicLoopOwner(parents,ident)!=loop{return bad()}
  // Escaping or assigning the counter would invalidate injectivity.
  if !typedIRGoCaptureRead(p.SourcePackage(x.fn.Package),parents,ident){return bad()}
  sourceReads[p.SpanNode(ident)]=true
 }
 var header,body,done,postBlock,initialBlock IRBlockID
 loopSpan:=p.SpanNode(loop)
 var initStore,postStore,initDecl,copyLoad,copyDecl,copyStore typedIRSharedDynamicPoint
 var counterLoads []typedIRSharedDynamicPoint
 f:=x.fn
 fresh,err:=typedIRLoopFresh(p.SourcePackage(f.Package),loop);if err!=nil{return bad()}
 for _,block:=range f.Blocks[1:]{
  if block.Term.Kind==IRBranch&&block.Term.Span==loopSpan{
   if header!=0||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2{return bad()}
   header,body,done=block.ID,block.Term.Targets[0],block.Term.Targets[1]
  }
  for at,i:=range block.Instrs{
   pt:=typedIRSharedDynamicPoint{block.ID,at,i}
   if i.Symbol==slot{
    if i.Op!=IRDeclare||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0||i.Type!=p.Symbols[slot].Type{return bad()}
    if i.Span==p.SpanNode(initial)&&initDecl.block==0{initDecl=pt
    }else if fresh&&i.Span==loopSpan&&copyDecl.block==0{copyDecl=pt
    }else{return bad()}
   }
   for _,pid:=range i.Places{
    if pid==0||int(pid)>=len(f.Places){continue}
    pl:=f.Places[pid];if pl.Symbol!=slot{continue}
    if !typedIRSharedDynamicWhole(p,f,pid,slot)||len(i.Places)!=1{return bad()}
    switch i.Op{
    case IRLoad:
     if len(i.Inputs)!=0||len(i.Results)!=1{return bad()}
     if fresh&&i.Span==loopSpan&&pl.Span==loopSpan&&copyLoad.block==0{copyLoad=pt}else{counterLoads=append(counterLoads,pt)}
    case IRStore:
     if len(i.Inputs)!=1||len(i.Results)!=0{return bad()}
     if i.Span==p.SpanNode(initial)&&initStore.block==0&&pl.Span==p.SpanNode(id){initStore=pt;initialBlock=block.ID
     }else if i.Span==p.SpanNode(post)&&postStore.block==0&&pl.Span==p.SpanNode(postID){postStore=pt;postBlock=block.ID
     }else if fresh&&i.Span==loopSpan&&copyStore.block==0&&pl.Span==loopSpan{copyStore=pt
     }else{return bad()}
    default:return bad()
    }
   }
  }
 }
 valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id&&x.reachable[id]}
 roles:=map[IRBlockID]bool{}
 for _,id:=range []IRBlockID{initialBlock,header,body,postBlock,done}{if !valid(id)||roles[id]{return bad()};roles[id]=true}
 jump:=func(from,to IRBlockID)bool{t:=f.Blocks[from].Term;return t.Kind==IRJump&&t.Span==loopSpan&&len(t.Inputs)==0&&len(t.Targets)==1&&t.Targets[0]==to&&!t.UseResultSlots}
 if !jump(initialBlock,header)||!jump(postBlock,header)||initDecl.block!=initialBlock||initDecl.at>=initStore.at{return bad()}
 zero,ok:=x.exactConst(p,initStore.op.Inputs[0],p.SpanNode(ast.Unparen(initial.Rhs[0])),0)
 if !ok||zero.block!=initialBlock||zero.at>=initStore.at{return bad()}
 term:=f.Blocks[header].Term;cv:=term.Inputs[0]
 compare,ok:=x.defs[cv];if !ok||compare.block!=header||compare.op.Op!=IRBinary||compare.op.Token!=token.LSS||compare.op.Span!=p.SpanNode(cond)||len(compare.op.Inputs)!=2||len(compare.op.Results)!=1||compare.op.Results[0]!=cv{return bad()}
 cmpType:=info.TypeOf(cond)
 if cmpType==nil||!types.Identical(cmpType,types.Typ[types.Bool])&&!types.Identical(cmpType,types.Typ[types.UntypedBool])||
  f.Values[cv].Type==0||int(f.Values[cv].Type)>=len(p.Types)||!types.Identical(p.Types[f.Values[cv].Type].Go,cmpType)||f.Values[cv].Span!=compare.op.Span{return bad()}
 left,ok:=x.load(p,compare.op.Inputs[0],slot,p.SpanNode(condID),p.SpanNode(condID))
 if !ok||left.block!=header||left.at>=compare.at{return bad()}
 right,ok:=x.exactConst(p,compare.op.Inputs[1],p.SpanNode(ast.Unparen(cond.Y)),limit)
 if !ok||right.block!=header||right.at<=left.at||right.at>=compare.at{return bad()}
 inc,ok:=x.defs[postStore.op.Inputs[0]]
 if !ok||inc.block!=postBlock||inc.at>=postStore.at||inc.op.Op!=IRBinary||inc.op.Token!=token.ADD||inc.op.Span!=p.SpanNode(post)||len(inc.op.Inputs)!=2||len(inc.op.Results)!=1||inc.op.Results[0]!=postStore.op.Inputs[0]{return bad()}
 old,ok:=x.load(p,inc.op.Inputs[0],slot,p.SpanNode(post),p.SpanNode(postID))
 if !ok||old.block!=postBlock||old.at>=inc.at{return bad()}
 one,ok:=x.exactConst(p,inc.op.Inputs[1],p.SpanNode(post),1)
 if !ok||one.block!=postBlock||one.at<=old.at||one.at>=inc.at{return bad()}
 if fresh{
  if copyLoad.block!=postBlock||copyDecl.block!=postBlock||copyStore.block!=postBlock||
    copyLoad.at>=copyDecl.at||copyDecl.at>=copyStore.at||copyStore.at>=old.at||
    copyStore.op.Inputs[0]!=copyLoad.op.Results[0]{return bad()}
  if _,ok:=x.load(p,copyLoad.op.Results[0],slot,loopSpan,loopSpan);!ok{return bad()}
 }else if copyLoad.block!=0||copyDecl.block!=0||copyStore.block!=0{return bad()}
 // The body is an actual reachable acyclic iteration between the
 // header true edge and the independently authenticated increment.
 // No reachable edge can reset or bypass that increment to resend an
 // old token. Conditional scalar checks within a body remain ordinary.
 region:=map[IRBlockID]bool{};active:=map[IRBlockID]bool{}
 var walk func(IRBlockID)bool
 walk=func(id IRBlockID)bool{
  if id==postBlock{return true}
  if !valid(id)||id==header||id==initialBlock||id==done||active[id]{return false}
  if region[id]{return true}
  active[id]=true
  for _,to:=range f.Blocks[id].Term.Targets{if !walk(to){return false}}
  delete(active,id);region[id]=true;return true
 }
 if !walk(body){return bad()}
 countHeader,countBody,countDone:=0,0,0
 for _,block:=range f.Blocks[1:]{if x.reachable[block.ID]{for j,to:=range block.Term.Targets{
  if to==header{if block.ID!=initialBlock&&block.ID!=postBlock||j!=0{return bad()};countHeader++}
  if to==body{if block.ID!=header||j!=0{return bad()};countBody++}
  if to==done{if block.ID!=header||j!=1{return bad()};countDone++}
  if to==postBlock&&!region[block.ID]{return bad()}
  if region[to]&&to!=body&&!region[block.ID]{return bad()}
 }}}
 if countHeader!=2||countBody!=1||countDone!=1{return bad()}
 after:=typedIRSharedDynamicReach(f,done,0);if after==nil||after[initialBlock]||after[header]||after[postBlock]{return bad()}
 found:=map[IRSpan]int{};condLoads,postLoads:=0,0
 for _,pt:=range counterLoads{
  if pt.block==left.block&&pt.at==left.at{condLoads++;continue}
  if pt.block==old.block&&pt.at==old.at{postLoads++;continue}
  span:=pt.op.Span
  if !region[pt.block]||!sourceReads[span]{return bad()}
  if _,ok:=x.load(p,pt.op.Results[0],slot,span,span);!ok{return bad()}
  found[span]++
 }
 if condLoads!=1||postLoads!=1{return bad()}
 for span:=range sourceReads{if found[span]!=1{return bad()}}
 return &typedIRSharedDynamicLoop{x,loop,counter,slot,limit,initialBlock,header,body,postBlock,done,region},nil
}

func typedIRSharedDynamicTokenAssignment(p *IRProgram,b *typedIRInstanceBindings,x *typedIRSharedDynamicFrame,a *ast.AssignStmt,
 value IRValueID,producer typedIRSharedDynamicPoint,info *types.Info,parents map[ast.Node]ast.Node)(*typedIRSharedDynamicToken,error){
 bad:=func()(*typedIRSharedDynamicToken,error){return nil,fmt.Errorf("dynamic shared array: unproved immutable received/sampled token binding")}
 if a==nil||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||value==0||int(value)>=len(x.fn.Values){return bad()}
 id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);if !ok{return bad()}
 obj,ok:=info.Defs[id].(*types.Var);if !ok||!types.Identical(obj.Type(),types.Typ[types.Int]){return bad()}
 slot,ok:=typedIRSharedDynamicLocal(p,b,x.fn,obj);if !ok{return bad()}
 sourceReads:=map[IRSpan]bool{}
 for use,actual:=range info.Uses{
  if actual!=obj{continue}
  if typedIRFrozenArraySourceOwner(parents,use)!=x.fn.Decl||!typedIRGoCaptureRead(p.SourcePackage(x.fn.Package),parents,use){return bad()}
  // A direct raw token copy, return or transfer to an unrelated owner
  // isn't part of this receipt. The separately proved producer-token
  // send is joined below; scalar expressions remain ordinary.
  var node ast.Node=use
  for {par,ok:=parents[node].(*ast.ParenExpr);if !ok{break};node=par}
  switch parent:=parents[node].(type){
  case *ast.AssignStmt:for _,rhs:=range parent.Rhs{if rhs==node{return bad()}}
  case *ast.ReturnStmt:return bad()
  }
  sourceReads[p.SpanNode(use)]=true
 }
 var store,declare typedIRSharedDynamicPoint
 var loads []typedIRSharedDynamicPoint
 for _,block:=range x.fn.Blocks[1:]{for at,i:=range block.Instrs{
  pt:=typedIRSharedDynamicPoint{block.ID,at,i}
  if i.Symbol==slot{
   if i.Op!=IRDeclare||i.Span!=p.SpanNode(a)||declare.block!=0||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return bad()}
   declare=pt
  }
  for _,pid:=range i.Places{
   if pid==0||int(pid)>=len(x.fn.Places){continue}
   pl:=x.fn.Places[pid];if pl.Symbol!=slot{continue}
   if len(i.Places)!=1||!typedIRSharedDynamicWhole(p,x.fn,pid,slot){return bad()}
   switch i.Op{
   case IRLoad:
    if len(i.Results)!=1||!sourceReads[i.Span]{return bad()}
    if _,ok:=x.load(p,i.Results[0],slot,i.Span,i.Span);!ok{return bad()};loads=append(loads,pt)
   case IRStore:
    if store.block!=0||i.Span!=p.SpanNode(a)||pl.Span!=p.SpanNode(id)||len(i.Inputs)!=1||i.Inputs[0]!=value||len(i.Results)!=0{return bad()};store=pt
   default:return bad()
   }
  }
 }}
 if declare.block==0||declare.block!=store.block||declare.at>=store.at||!x.pointBefore(producer,store)||x.uses[value]!=1{return bad()}
 found:=map[IRSpan]int{}
 for _,load:=range loads{
  if !x.pointBefore(store,load){return bad()};found[load.op.Span]++
 }
 for span:=range sourceReads{if found[span]!=1{return bad()}}
 return &typedIRSharedDynamicToken{x,obj,slot,a,store},nil
}

func typedIRSharedDynamicProducerToken(p *IRProgram,b *typedIRInstanceBindings,loop *typedIRSharedDynamicLoop,send typedIRSharedDynamicTransfer,info *types.Info,
 parents map[ast.Node]ast.Node)(*typedIRSharedDynamicToken,error){
 bad:=func()(*typedIRSharedDynamicToken,error){return nil,fmt.Errorf("dynamic shared array: send does not transfer that iteration's unique token")}
 ident,ok:=ast.Unparen(send.payload).(*ast.Ident);if !ok{return bad()}
 obj,ok:=info.Uses[ident].(*types.Var);if !ok{return bad()}
 x:=loop.frame
 if !loop.bodyRegion[send.point.block]||typedIRSharedDynamicLoopOwner(parents,send.source)!=loop.source{return bad()}
 slot,ok:=typedIRSharedDynamicLocal(p,b,x.fn,obj);if !ok{return bad()}
 tokenLoad,ok:=x.load(p,send.payloadValue,slot,p.SpanNode(ident),p.SpanNode(ident))
 if !ok||!loop.bodyRegion[tokenLoad.block]||!x.pointBefore(tokenLoad,send.point)||x.uses[send.payloadValue]!=1{return bad()}
 if obj==loop.counter{
  return &typedIRSharedDynamicToken{frame:x,object:obj,slot:slot},nil
 }
 // A checked immutable same-iteration alias, not an arbitrary drift
 // from the induction slot or a signature-derived token identity.
 var definition *ast.AssignStmt
 var rhs *ast.Ident
 for id,actual:=range info.Defs{
  if actual!=obj{continue}
  a,ok:=parents[id].(*ast.AssignStmt);if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||a.Lhs[0]!=id||len(a.Rhs)!=1||definition!=nil{return bad()}
  rhs,ok=ast.Unparen(a.Rhs[0]).(*ast.Ident);if !ok||info.Uses[rhs]!=loop.counter||typedIRSharedDynamicLoopOwner(parents,a)!=loop.source{return bad()}
  definition=a
 }
 if definition==nil||rhs==nil{return bad()}
 var sample typedIRSharedDynamicPoint
 for _,pt:=range x.defs{
  if pt.op.Op!=IRLoad||pt.op.Span!=p.SpanNode(rhs)||len(pt.op.Results)!=1{continue}
  if _,ok:=x.load(p,pt.op.Results[0],loop.slot,pt.op.Span,pt.op.Span);ok{
   if sample.block!=0{return bad()};sample=pt
  }
 }
 if sample.block==0||!loop.bodyRegion[sample.block]{return bad()}
 tok,err:=typedIRSharedDynamicTokenAssignment(p,b,x,definition,sample.op.Results[0],sample,info,parents)
 if err!=nil||!loop.bodyRegion[tok.store.block]||!x.pointBefore(tok.store,tokenLoad){return bad()}
 return tok,nil
}

func typedIRSharedDynamicConsumerToken(p *IRProgram,b *typedIRInstanceBindings,recv typedIRSharedDynamicTransfer,info *types.Info,
 parents map[ast.Node]ast.Node)(*typedIRSharedDynamicToken,error){
 bad:=func()(*typedIRSharedDynamicToken,error){return nil,fmt.Errorf("dynamic shared array: receive payload does not own the checked token")}
 arrow,ok:=ast.Unparen(recv.payload).(*ast.UnaryExpr);if !ok||arrow.Op!=token.ARROW||!recv.receive{return bad()}
 n:=ast.Node(arrow)
 for {par,ok:=parents[n].(*ast.ParenExpr);if !ok{break};n=par}
 a,ok:=parents[n].(*ast.AssignStmt);if !ok||len(a.Rhs)!=1||a.Rhs[0]!=n{return bad()}
 x:=recv.frame
 tok,err:=typedIRSharedDynamicTokenAssignment(p,b,x,a,recv.payloadValue,recv.point,info,parents)
 if err!=nil{return bad()}
 if recv.point.op.Op==IRSelectCommit{
  term:=x.fn.Blocks[recv.point.block].Term
  if len(term.Targets)!=2||tok.store.block!=term.Targets[0]||len(x.predecessors[tok.store.block])!=1||
    x.predecessors[tok.store.block][0]!=recv.point.block{return bad()}
 }else if recv.point.op.Op!=IRChanRecv||tok.store.block!=recv.point.block{return bad()}
 return tok,nil
}

type typedIRSharedDynamicArraySource struct{
 root IRSymbolID
 index,operand,op IRSpan
 token *typedIRSharedDynamicToken
 write bool
}

func typedIRSharedDynamicArrayAccesses(p *IRProgram,source *Package,parents map[ast.Node]ast.Node,plan *typedIRSharedScalarArrayPlan,
 producerLoop *typedIRSharedDynamicLoop,producerToken,consumerToken *typedIRSharedDynamicToken,
 send,recv typedIRSharedDynamicTransfer,frames map[*IRFunction]*typedIRSharedDynamicFrame)(map[*IRFunction]map[IRPlaceID]typedIRSharedDynamicAccess,error){
 bad:=func(s string)(map[*IRFunction]map[IRPlaceID]typedIRSharedDynamicAccess,error){return nil,fmt.Errorf("dynamic shared array: %s",s)}
 out:=map[*IRFunction]map[IRPlaceID]typedIRSharedDynamicAccess{}
 rootsByObj:=map[types.Object]IRSymbolID{}
 for id:=range plan.globals{rootsByObj[p.Symbols[id].Object]=id}
 info:=source.Info
 sourceRows:=map[*IRFunction]map[IRSpan]typedIRSharedDynamicArraySource{}
 afterSend:=map[IRBlockID]bool{}
 for _,to:=range send.frame.fn.Blocks[send.point.block].Term.Targets{
  reached:=typedIRSharedDynamicReach(send.frame.fn,to,producerLoop.post);if reached==nil{return bad("physical sender continuation")}
  for id:=range reached{afterSend[id]=true}
 }
 workerCycle:=map[IRBlockID]bool{}
 for use,obj:=range info.Uses{
  root:=rootsByObj[obj];if root==0{continue}
  parent:=parents[use]
  if call,ok:=parent.(*ast.CallExpr);ok&&len(call.Args)==1&&call.Args[0]==use{
   fun,ok:=ast.Unparen(call.Fun).(*ast.Ident);tv:=info.Types[call]
   if ok&&(info.Uses[fun]==types.Universe.Lookup("len")||info.Uses[fun]==types.Universe.Lookup("cap"))&&tv.Value!=nil&&tv.Value.Kind()==constant.Int{
    n,exact:=constant.Int64Val(tv.Value);if exact&&n==plan.globals[root]{continue}
   }
  }
  owner:=typedIRFrozenArraySourceOwner(parents,use)
  tok:=producerToken
  if owner==consumerToken.frame.fn.Decl{tok=consumerToken}else if owner!=producerToken.frame.fn.Decl{return bad("array use outside producer/consumer")}
  f:=tok.frame.fn
  idx,ok:=parent.(*ast.IndexExpr);if !ok||idx.X!=use{return bad("whole or escaped source array")}
  id,ok:=ast.Unparen(idx.Index).(*ast.Ident);if !ok{return bad("array index is not the checked token")}
  obj,ok=info.Uses[id].(*types.Var);if !ok||obj!=tok.object{return bad("array index is a different source token")}
  if tok==producerToken&&typedIRSharedDynamicLoopOwner(parents,idx)!=producerLoop.source{return bad("producer index outside the counted iteration")}
  var node ast.Node=idx
  for {par,ok:=parents[node].(*ast.ParenExpr);if !ok||par.X!=node{break};node=par}
  write:=false;span:=p.SpanNode(idx)
  switch parent:=parents[node].(type){
  case *ast.UnaryExpr:if parent.Op==token.AND{return bad("array element address escapes")}
  case *ast.AssignStmt:
   for _,lhs:=range parent.Lhs{if lhs==node{
    if parent.Tok!=token.ASSIGN||len(parent.Lhs)!=1||len(parent.Rhs)!=1{return bad("unproved compound token element store")}
    write=true;span=p.SpanNode(parent)
   }}
  case *ast.IncDecStmt:if parent.X==node{return bad("unproved increment token store")}
  case *ast.RangeStmt:return bad("array token range assignment")
  }
  if sourceRows[f]==nil{sourceRows[f]=map[IRSpan]typedIRSharedDynamicArraySource{}}
  rootSpan:=p.SpanNode(use)
  if rootSpan.File==0||sourceRows[f][rootSpan].root!=0{return bad("duplicate source array occurrence")}
  sourceRows[f][rootSpan]=typedIRSharedDynamicArraySource{root,p.SpanNode(idx),p.SpanNode(id),span,tok,write}
 }
 for _,f:=range p.Functions{
  if f==nil||len(f.Places)==0{return bad("missing actual array frame")}
  x:=frames[f]
  roots,projections:=map[IRPlaceID]typedIRSharedDynamicArraySource{},map[IRPlaceID]typedIRSharedDynamicArraySource{}
  children,uses,found:=map[IRPlaceID]int{},map[IRPlaceID]int{},map[IRSpan]int{}
  for _,pl:=range f.Places[1:]{
   if plan.root(pl.Symbol){
    row,ok:=sourceRows[f][pl.Span]
    if !ok||row.root!=pl.Symbol||!typedIRSharedDynamicWhole(p,f,pl.ID,pl.Symbol){return bad("physical array root source identity")}
    roots[pl.ID]=row;found[pl.Span]++
   }
   if row,ok:=roots[pl.Parent];ok{
    if pl.Kind!=IRPlaceIndex||pl.Symbol!=0||pl.Base!=0||pl.Index==0||int(pl.Index)>=len(f.Values)||pl.Span!=row.index||pl.Type==0||int(pl.Type)>=len(p.Types)||
     !types.Identical(p.Types[pl.Type].Go,types.Typ[types.Int])||len(pl.Field)!=0{return bad("physical array projection")}
    projections[pl.ID]=row;children[pl.Parent]++
   }else if _,ok:=projections[pl.Parent];ok{return bad("nested or escaped array projection")}
  }
  for span:=range sourceRows[f]{if found[span]!=1{return bad("source array occurrence not one actual root")}}
  for id:=range roots{if children[id]!=1{return bad("array root projection multiplicity")}}
  for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
   if plan.root(i.Symbol){return bad("direct array symbol operation")}
   pt:=typedIRSharedDynamicPoint{block.ID,at,i}
   for _,pid:=range i.Places{
    if _,ok:=roots[pid];ok{return bad("whole array operation")}
    r,ok:=projections[pid];if !ok{continue}
    if x==nil||r.token.frame!=x||!x.reachable[block.ID]||i.Span!=r.op||len(i.Places)!=1{return bad("physical source token array operation")}
    uses[pid]++;pl:=f.Places[pid]
    if r.write{
     if i.Op!=IRStore||len(i.Inputs)!=1||len(i.Results)!=0||i.Inputs[0]==0||int(i.Inputs[0])>=len(f.Values)||f.Values[i.Inputs[0]].Type!=pl.Type{return bad("physical token element store")}
    }else if i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||f.Values[i.Results[0]].Type!=pl.Type{return bad("physical token element load")}
    sampled,ok:=x.load(p,pl.Index,r.token.slot,r.operand,r.operand)
    if !ok||!x.pointBefore(sampled,pt)||x.uses[pl.Index]!=1{return bad("actual sampled token index identity or order")}
    if r.token.store.block!=0&&!x.pointBefore(r.token.store,sampled){return bad("token binding does not dominate its index")}
    if r.token==producerToken{
     if !producerLoop.bodyRegion[pt.block]||!producerLoop.bodyRegion[sampled.block]{return bad("producer array access outside counted body")}
     if pt.block==send.point.block{
      if pt.at>=send.point.at{return bad("producer element access after token send")}
     }else if afterSend[pt.block]{return bad("producer element access reachable after token send")}
    }else{
     // No path after a receive can use an old token on another
     // iteration. A cycle containing an access must cross the actual
     // receive block again before a new successful token assignment.
     if !workerCycle[pt.block]{
      for _,to:=range f.Blocks[pt.block].Term.Targets{
       reached:=typedIRSharedDynamicReach(f,to,recv.point.block)
       if reached==nil||reached[pt.block]{return bad("worker token access can repeat without next receive")}
      }
      workerCycle[pt.block]=true
     }
     if !x.pointBefore(consumerToken.store,pt){return bad("worker access before selected token binding")}
    }
    if out[f]==nil{out[f]=map[IRPlaceID]typedIRSharedDynamicAccess{}}
    out[f][pid]=typedIRSharedDynamicAccess{r.root,f.Places[pl.Parent],pl,typedIRSharedDynamicSnapshot(pt),typedIRSharedDynamicSnapshot(sampled),r.token.slot,r.write}
   }
  }}
  for pid:=range projections{if uses[pid]!=1{return bad("projected token element use multiplicity")}
  }
 }
 if len(out[producerToken.frame.fn])==0||len(out[consumerToken.frame.fn])==0{return bad("missing actual producer or consumer element access")}
 return out,nil
}

func typedIRSharedDynamicSnapshot(p typedIRSharedDynamicPoint)typedIRSharedDynamicPoint{
 p.op.Inputs=slices.Clone(p.op.Inputs);p.op.Results=slices.Clone(p.op.Results);p.op.Places=slices.Clone(p.op.Places);return p
}

func prepareTypedIRSharedDynamicScalarArrays(p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan,frozen *typedIRFrozenArrayPlan)*typedIRSharedScalarArrayPlan{
 plan,_:=prepareTypedIRSharedDynamicScalarArraysChecked(p,q,shared,frozen)
 return plan
}
func prepareTypedIRSharedDynamicScalarArraysChecked(p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan,frozen *typedIRFrozenArrayPlan)(*typedIRSharedScalarArrayPlan,error){
 bad:=func(s string)(*typedIRSharedScalarArrayPlan,error){return nil,fmt.Errorf("dynamic shared array: %s",s)}
 if p==nil||q==nil||q.program!=p||shared!=nil||frozen!=nil||p.Entry==0{return bad("ordinary ownership")}
 entry:=p.Function(p.Entry);if entry==nil||entry.Package==0||int(entry.Package)>=len(p.Packages)||len(p.InitPackages)!=1||p.InitPackages[0]!=entry.Package{return bad("entry identity and startup package order")}
 // Cheap candidate discovery, once per actual direct worker target.
 trigger:=false;seenWorkers:=map[*IRFunction]bool{}
 candidate:
 for _,f:=range p.Functions{if f!=nil{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
  if i.Op!=IRGo{continue};w:=p.Function(i.Symbol);if w==nil||seenWorkers[w]{continue};seenWorkers[w]=true
  for _,pl:=range w.Places{if pl.Symbol!=0&&int(pl.Symbol)<len(p.Symbols){if _,ok:=typedIRSharedScalarArrayShape(p,p.Symbols[pl.Symbol]);ok{trigger=true;break candidate}}}
 }}}}
 if !trigger{return bad("no actual worker array candidate")}
 if q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
  q.familyBindings.Graph==nil||q.familyBindings.Graph.expanded!=len(q.familyBindings.Graph.instances)||
  !typedIRChannelOrdinaryOwnership(p)||!typedIRSharedChannelStartupNoWorkers(p)||len(p.Packages)!=2{return bad("complete checked ordinary command")}
 b:=q.familyBindings
 var scheduler *typedIRRuntimeTargetProvider
 if q.stock.runtimeTarget!=nil&&q.stock.runtimeTarget.scheduler!=nil{scheduler=q.stock.runtimeTarget}
 if !typedIRConcurrentSelectScopeWithRuntime(p,scheduler){return bad("ordinary concurrent channel ownership")}
 if err:=p.checkSourceSnapshot();err!=nil{return bad(err.Error())}
 source:=p.SourcePackage(entry.Package)
 if source==nil||source.Type==nil||source.Info==nil||!source.Type.Complete(){return bad("source package")}
 if len(source.Type.Imports())!=0{
  if scheduler==nil||len(source.Type.Imports())!=1||!scheduler.ownsConcurrencyLeaf(p,source.Type,source.Type.Imports()[0]){
   return bad("unproved imported dynamic worker context")
  }
 }
 parents,ok:=typedIRFrozenArraySourceParents(p,entry.Package,nil);if !ok{return bad("source parents")}
 info:=source.Info
 ordinary:=func(f *IRFunction)bool{
  return f!=nil&&f.Symbol!=0&&int(f.Symbol)<len(p.Symbols)&&p.Function(f.Symbol)==f&&f.Package==entry.Package&&f.Decl!=nil&&f.Body!=nil&&f.Decl.Body==f.Body&&
    f.Receiver==0&&f.Closure==0&&!f.InitOwner&&f.ManualAdapter==0&&f.localResource==nil&&f.RangeDeferOwner==0&&len(f.Captures)+len(f.CapturedCells)+len(f.Results)==0&&
    len(f.Blocks)>=2&&len(f.Blocks)<=512&&len(f.Places)>0&&len(f.Values)>0
 }
 if !ordinary(entry)||len(entry.Params)!=0{return bad("ordinary entry")}
 frames:=map[*IRFunction]*typedIRSharedDynamicFrame{}
 var worker,producer *IRFunction
 var spawns []typedIRSharedDynamicPoint
 var producerCall typedIRSharedDynamicPoint
 for _,f:=range p.Functions{
  if f==nil||len(f.Blocks)<2||len(f.Places)==0||len(f.Values)==0{return bad("missing actual frame")}
  if f.InitOwner{continue}
  if !ordinary(f){return bad("unsupported dynamic worker/call frame")}
  frame:=typedIRSharedDynamicFrameFor(f);if frame==nil{return bad("actual CFG frame")}
  frames[f]=frame
  for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
   pt:=typedIRSharedDynamicPoint{block.ID,at,i}
   switch i.Op{
   case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRMake,IRChanSend,IRChanRecv,IRSelectCommit:
   case IRGo:
    if f!=entry||!frame.reachable[block.ID]||verifyTypedIRGoInstruction(p,f,i)!=nil{return bad("noncanonical direct worker launch")}
    target:=p.Function(i.Symbol);if target==nil||worker!=nil&&worker!=target{return bad("different consumer target")}
    worker=target;spawns=append(spawns,pt)
   case IRCall:
    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0{return bad("unknown dynamic worker invocation")}
    sy:=p.Symbols[i.Symbol]
    if sy.Kind==IRSymbolBuiltin{
     if sy.Object!=types.Universe.Lookup(sy.Name){return bad("noncanonical builtin")}
     switch sy.Name{case "print","println","panic","min","max":default:return bad("unproved builtin in dynamic worker")}
     continue
    }
    if scheduler!=nil&&scheduler.schedulerSymbol(i.Symbol){
     if scheduler.checkSchedulerCall(f,i)!=nil{return bad("unproved checked scheduler call")};continue
    }
    target:=p.Function(i.Symbol)
    if f!=entry||sy.External||producer!=nil||target==nil||target==entry||!frame.reachable[block.ID]{
     return bad("alternate or opaque dynamic producer invocation")
    }
    inst:=b.Graph.Instance(i.Instance)
    if inst==nil||!typedIRDiagnosticDirectCallSource(b,f,i,inst){return bad("producer direct source call")}
    producer=target;producerCall=pt
   default:return bad("unproved operation in dynamic worker/token frame")
   }
  }}
 }
 if worker==nil||producer==nil||worker==producer||worker==entry||!ordinary(worker)||!ordinary(producer)||len(frames)!=3||len(spawns)==0{return bad("unique producer and common consumer frames")}
 ef,wf,pf:=frames[entry],frames[worker],frames[producer]
 if ef==nil||wf==nil||pf==nil||!typedIRSharedDynamicNoRevisit(entry,producerCall.block){return bad("producer call may be repeated")}
 // Checked direct source call identities and complete callable-use
 // census, never a function inferred by name/signature alone.
 objs:=map[types.Object]*IRFunction{}
 for _,f:=range []*IRFunction{entry,worker,producer}{
  obj,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
  if !ok||obj==nil||obj.Origin()!=obj||info.Defs[f.Decl.Name]!=obj{return bad("actual source callable identity")}
  objs[obj]=f
 }
 calls:=map[IRSpan]*ast.CallExpr{}
 callTargets:=map[IRSpan]*IRFunction{}
 for use,obj:=range info.Uses{
  target:=objs[obj];if target==nil{continue}
  if target==entry||typedIRFrozenArraySourceOwner(parents,use)!=entry.Decl{return bad("alternate entry/producer/worker source use")}
  call,ok:=parents[use].(*ast.CallExpr);if !ok||call.Fun!=use||call.Ellipsis.IsValid(){return bad("direct source invocation")}
  if target==worker{
   g,ok:=parents[call].(*ast.GoStmt);if !ok||g.Call!=call{return bad("worker source GoStmt")}
  }else{
   expr,ok:=parents[call].(*ast.ExprStmt);if !ok||expr.X!=call{return bad("producer source expression statement")}
  }
  span:=p.SpanNode(call);if calls[span]!=nil{return bad("duplicate source invocation")}
  calls[span]=call;callTargets[span]=target
 }
 if len(calls)!=len(spawns)+1||callTargets[producerCall.op.Span]!=producer{return bad("complete direct source invocation roster")}
 origins,err:=typedIRSharedDynamicChannelFormation(p,b,ef,info);if err!=nil{return nil,err}
 workerChannels,producerChannels:=map[types.Object]*typedIRSharedDynamicChannel{},map[types.Object]*typedIRSharedDynamicChannel{}
 if !typedIRSharedDynamicCallChannels(p,b,ef,pf,calls[producerCall.op.Span],producerCall,origins,producerChannels,info){return bad("actual producer channel argument identity")}
 receipt:=&typedIRSharedScalarArrayDynamicReceipt{program:p,entry:entry,producer:producer,worker:worker,spawns:map[typedIRFrozenArraySpawnKey]IRInstr{},scheduler:scheduler}
 launchLoops:=map[*ast.ForStmt]*typedIRSharedDynamicLoop{}
 launchCount:=int64(0)
 for _,pt:=range spawns{
  call:=calls[pt.op.Span]
  if call==nil||callTargets[pt.op.Span]!=worker||!typedIRSharedDynamicCallChannels(p,b,ef,wf,call,pt,origins,workerChannels,info){return bad("actual consumer channel argument identity")}
  loop:=typedIRSharedDynamicLoopOwner(parents,call)
  if loop==nil{
   if !typedIRSharedDynamicNoRevisit(entry,pt.block)||!ef.pointBefore(pt,producerCall){return bad("unproved one-shot worker launch before producer")}
   launchCount++
  }else{
   proof:=launchLoops[loop]
   if proof==nil{proof,err=typedIRSharedDynamicCountedLoop(p,b,ef,loop,info,parents);if err!=nil{return nil,err};launchLoops[loop]=proof}
   if !proof.bodyRegion[pt.block]||!ef.pointBefore(typedIRSharedDynamicPoint{block:proof.done,at:-1},producerCall){return bad("unproved counted worker launch phase")}
   // If the producer is reached, each proved launch-body iteration
   // crossed the actual spawn before its counted post.
   bypass:=typedIRSharedDynamicReach(entry,proof.body,pt.block)
   if bypass==nil||bypass[proof.post]{return bad("counted worker launch can be bypassed")}
   launchCount+=proof.limit
  }
  if launchCount>64{return bad("bounded consumer launch count")}
  key:=typedIRFrozenArraySpawnKey{entry,pt.block,pt.at};if _,dup:=receipt.spawns[key];dup{return bad("duplicate actual spawn site")}
  copied:=pt.op;copied.Inputs=slices.Clone(pt.op.Inputs);receipt.spawns[key]=copied
 }
 if launchCount<2{return bad("multiple actual consumers not established")}
 groups:=[]struct{x *typedIRSharedDynamicFrame;channels map[types.Object]*typedIRSharedDynamicChannel}{{ef,origins},{pf,producerChannels},{wf,workerChannels}}
 var transfers []typedIRSharedDynamicTransfer
 for _,g:=range groups{
  rows,err:=typedIRSharedDynamicTransfers(p,g.x,g.channels,info);if err!=nil{return nil,err}
  transfers=append(transfers,rows...)
  for _,c:=range g.channels{if !typedIRSharedDynamicChannelCensus(p,c,info){return bad("complete source/physical channel binding use census")}}
 }
 // The token channel has exactly one source producer operation and
 // one source consumer operation, repeated only by their proved loops.
 // Other independently formed channels may communicate scalar results
 // but cannot supply, duplicate, close or alias that token stream.
 var send,recv typedIRSharedDynamicTransfer
 for _,tr:=range transfers{
  if tr.frame==pf{
   if tr.receive||send.point.block!=0{return bad("unique direct token producer send")}
   send=tr
  }else if tr.frame==wf&&tr.receive{
   if recv.point.block!=0{return bad("unique worker token receive")}
   recv=tr
  }
 }
 if send.point.block==0||recv.point.block==0||send.channel.origin!=recv.channel.origin{return bad("producer/consumer are not the same canonical channel")}
 for _,tr:=range transfers{
  if tr.channel.origin!=send.channel.origin{continue}
  if tr.frame==pf&&tr.point.block==send.point.block&&tr.point.at==send.point.at||
    tr.frame==wf&&tr.point.block==recv.point.block&&tr.point.at==recv.point.at{continue}
  return bad("alternate token transfer or reuse")
 }
 loop,err:=typedIRSharedDynamicCountedLoop(p,b,pf,typedIRSharedDynamicLoopOwner(parents,send.source),info,parents)
 if err!=nil{return nil,err}
 ptoken,err:=typedIRSharedDynamicProducerToken(p,b,loop,send,info,parents)
 if err!=nil{return nil,err}
 ctoken,err:=typedIRSharedDynamicConsumerToken(p,b,recv,info,parents)
 if err!=nil{return nil,err}
 plan:=&typedIRSharedScalarArrayPlan{program:p,entry:entry,worker:worker,globals:map[IRSymbolID]int64{},dynamic:receipt}
 var cells int64
 for _,pl:=range worker.Places[1:]{
  if pl.Symbol==0{continue};if int(pl.Symbol)>=len(p.Symbols){return bad("worker symbol")}
  sy:=p.Symbols[pl.Symbol];if sy.Kind!=IRSymbolVar||!sy.Global&&!sy.External{continue}
  if sy.External||sy.Package!=entry.Package||sy.ID!=pl.Symbol{return bad("nonlocal worker global")}
  if plan.root(sy.ID){continue}
  a,ok:=typedIRSharedScalarArrayShape(p,sy)
  if !ok||a.Len()<loop.limit||len(plan.globals)>=16||a.Len()>4096-cells||
    !typedIRFrozenArrayZeroDeclaration(p,sy,sy.Object.(*types.Var),nil){return bad("bounded zero shared token array declaration")}
  plan.globals[sy.ID]=a.Len();cells+=a.Len()
 }
 if len(plan.globals)==0{return bad("no shared mutable token array")}
 receipt.accesses,err=typedIRSharedDynamicArrayAccesses(p,source,parents,plan,loop,ptoken,ctoken,send,recv,frames)
 if err!=nil{return nil,err}
 return plan,nil
}

func (d *typedIRSharedScalarArrayDynamicReceipt) matchesSpawn(e irRustEmitter,i IRInstr)bool{
 if d==nil||d.program!=e.p||d.entry!=e.fn{return false}
 actual,ok:=d.spawns[typedIRFrozenArraySpawnKey{e.fn,e.block,e.instructionIndex}]
 return ok&&reflect.DeepEqual(actual,i)
}
func(d *typedIRSharedScalarArrayDynamicReceipt) rustAccess(e irRustEmitter,id IRPlaceID,write bool,value string)(string,bool,error){
 if d==nil{return "",false,nil}
 a,ok:=d.accesses[e.fn][id];if !ok{return "",false,nil}
 bad:=func()(string,bool,error){return "",true,fmt.Errorf("different checked dynamic shared token element access")}
 if d.program!=e.p||a.write!=write||id==0||int(id)>=len(e.fn.Places)||!reflect.DeepEqual(a.projection,e.fn.Places[id])||
  a.projection.Parent==0||int(a.projection.Parent)>=len(e.fn.Places)||!reflect.DeepEqual(a.rootPlace,e.fn.Places[a.projection.Parent])||
  e.block!=a.point.block||e.instructionIndex!=a.point.at||a.point.block==0||int(a.point.block)>=len(e.fn.Blocks)||a.point.at<0||a.point.at>=len(e.fn.Blocks[a.point.block].Instrs){return bad()}
 actual:=e.fn.Blocks[a.point.block].Instrs[a.point.at]
 if !reflect.DeepEqual(actual,a.point.op){return bad()}
 if a.indexProducer.block==0||int(a.indexProducer.block)>=len(e.fn.Blocks)||a.indexProducer.at<0||a.indexProducer.at>=len(e.fn.Blocks[a.indexProducer.block].Instrs){return bad()}
 sampled:=e.fn.Blocks[a.indexProducer.block].Instrs[a.indexProducer.at]
 if !reflect.DeepEqual(sampled,a.indexProducer.op)||len(sampled.Results)!=1||sampled.Results[0]!=a.projection.Index||len(sampled.Places)!=1||
   !typedIRSharedDynamicWhole(e.p,e.fn,sampled.Places[0],a.slot){return bad()}
 index,err:=e.memoryIndex(a.projection.Index);if err!=nil{return "",true,err}
 elem:=e.symbol(a.root)+"[usize::try_from("+index+").expect(\"array index out of range\")]"
 if write{return elem+".store("+value+", std::sync::atomic::Ordering::SeqCst);\n",true,nil}
 return elem+".load(std::sync::atomic::Ordering::SeqCst)",true,nil
}
