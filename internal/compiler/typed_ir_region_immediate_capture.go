package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "maps"
 "slices"
)

// A private captured cell retains the actual ordinary lexical Place, not
// its sampled data value. This receipt is tied to a complete actual
// immediate literal roster; it is not shared/Send or escaping authority.
type typedIRRegionImmediateCaptureReceipt struct{
 owner *IRFunction
 slots []IRSymbolID
 set map[IRSymbolID]bool
}

func(c *typedIRRegionImmediateClosureEffects) capturesTarget(f *IRFunction)bool{
 if c==nil||f==nil||len(f.CapturedCells)!=0{return false}
 if len(f.Captures)==0{return c.captures[f].owner==nil}
 r:=c.captures[f]
 return r.owner!=nil&&len(r.set)==len(f.Captures)&&slices.Equal(r.slots,f.Captures)
}

func(c *typedIRRegionImmediateClosureEffects) capturedBy(target *IRFunction,id IRSymbolID)bool{
 if c==nil{return false}
 r:=c.captures[target]
 return r.owner!=nil&&c.captureOwners[id]==r.owner&&r.set[id]
}

// Initially admit only actual lexical locals of the declared mixed
// entry owner, not formal/result/nested/worker environments. All graph
// and physical users of those selected roots are checked together below.
func(c *typedIRRegionImmediateClosureEffects) addCaptureReceipt(f,target *IRFunction,g *typedIRClosure,ctor IRInstr)bool{
 if c==nil||c.bindings==nil||c.bindings.Program==nil||c.bindings.Graph==nil||f==nil||target==nil||g==nil{return false}
 b:=c.bindings;p:=b.Program
 if len(target.Captures)==0{return len(g.Captures)==0&&len(ctor.Places)==0}
 if p.Entry!=f.Symbol||p.Function(f.Symbol)!=f||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body!=f.Decl.Body||
    len(f.Captures)!=0||len(target.CapturedCells)!=0||c.captures[target].owner!=nil||
    g.Instance!=f.Instance||g.Parent!=0||g.Literal==nil||g.Range!=nil||target.Closure!=g.ID||
    len(ctor.Places)!=len(target.Captures)||len(g.Captures)!=len(target.Captures){return false}
 locals:=c.captureLocals[f]
 if locals==nil{
  if !typedIRWorkerLocalCells(b,f){return false}
  // The exact source owner census includes even unrelated old shared
  // worker cells. They keep their existing shared seed; only selected
  // local cells with a complete private roster can be demoted.
  declared:=map[IRSymbolID]bool{};cells:=map[IRSymbolID]bool{}
  for _,id:=range f.Locals{if id==0||declared[id]{return false};declared[id]=true}
  for _,id:=range f.CapturedCells{if id==0||cells[id]{return false};cells[id]=true}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures}{for _,id:=range ids{if declared[id]{return false}}}
  locals=map[IRSymbolID]bool{}
  for id:=range declared{if cells[id]{locals[id]=true}}
  c.captureLocals[f]=locals
 }
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Info==nil{return false}
 slots,ok:=typedIRWorkerLocalCaptureSlots(b,g)
 if !ok||!slices.Equal(slots,target.Captures){return false}
 row:=typedIRRegionImmediateCaptureReceipt{owner:f,slots:slices.Clone(slots),set:map[IRSymbolID]bool{}}
 for k,slot:=range slots{
  capture:=g.Captures[k];place:=ctor.Places[k]
  declaration,declOK:=capture.Declaration.(*ast.Ident)
  if slot==0||int(slot)>=len(p.Symbols)||!locals[slot]||row.set[slot]||
     capture.Var==nil||!declOK||declaration==nil||source.Info.Defs[declaration]!=capture.Var||
     capture.Iteration!=typedIRCaptureOrdinary||capture.Owner!=f.Decl||!capture.SharedCell||b.Graph.captureFrame(f.Instance,capture)!=f.Decl||
     place==0||int(place)>=len(f.Places){return false}
  sy:=p.Symbols[slot];pl:=f.Places[place]
  // Strict declared-local subset of the existing worker-local lexical
  // owner proof, with identity and exact ordinary data shape.
  if sy.ID!=slot||sy.Kind!=IRSymbolVar||sy.Global||sy.External||sy.Object!=capture.Var||
     b.locals[f.Instance][capture.Var]!=slot||
     !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,sy.Type),capture.Type)||!typedIRRegionImmediateMethodData(capture.Type)||
     pl.ID!=place||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Type!=sy.Type||
     pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false}
  if old:=c.captureOwners[slot];old!=nil&&old!=f{return false}
  c.captureOwners[slot]=f;row.set[slot]=true
 }
 c.captures[target]=row
 return true
}

// Exact checked declarations of the selected actual local cells. The
// ordinary renderer resets its Place at IRDeclare: each certified
// lexical closure must sample the cell from its real declaration, not
// an earlier default or a different re-declaration. One owner walk.
func(c *typedIRRegionImmediateClosureEffects) captureDeclarations()(map[IRSymbolID]IRSpan,bool){
 b:=c.bindings;p:=b.Program;found:=map[IRSymbolID]IRSpan{}
 for owner:=range c.captureLocals{
  ix:=c.indices[owner]
  if ix==nil||!ix.matches(b,owner)||ix.base.source==nil||ix.base.source.Info==nil{return nil,false}
  source:=ix.base.source;good:=true
  record:=func(expr ast.Expr,statement ast.Node){
   id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return}
   obj,ok:=source.Info.Defs[id].(*types.Var);if !ok{return}
   slot:=b.locals[owner.Instance][obj];if c.captureOwners[slot]!=owner{return}
   if p.Symbols[slot].Object!=obj||found[slot].File!=0{good=false;return}
   span:=p.SpanNode(statement);if span.File==0||span.File!=owner.File{good=false;return};found[slot]=span
  }
  var walk func(ast.Node)
  walk=func(root ast.Node){ast.Inspect(root,func(n ast.Node)bool{
   if !good||n==nil{return false}
   switch stmt:=n.(type){
   case *ast.AssignStmt:
    if stmt.Tok==token.DEFINE{for _,lhs:=range stmt.Lhs{record(lhs,stmt)}}
   case *ast.ValueSpec:
    for _,id:=range stmt.Names{record(id,stmt)}
   case *ast.FuncLit:return false
   case *ast.RangeStmt:
    if b.Graph.RangeClosure(owner.Instance,stmt)!=nil{walk(stmt.X);return false}
   }
   return true
  })}
  walk(owner.Body);if !good{return nil,false}
 }
 if len(found)!=len(c.captureOwners){return nil,false}
 return found,true
}

// One complete selected-cell physical census, independent of the source
// certificate. A selected cell may occur only in its actual owner or
// the separately proved literal targets; an unproved/spawned capture,
// explicit address of its lexical Place, or different frame refuses.
func(c *typedIRRegionImmediateClosureEffects) completeCaptureCensus()bool{
 if c==nil||c.bindings==nil||c.bindings.Program==nil||c.bindings.Graph==nil{return false}
 if len(c.captureOwners)==0{return len(c.captures)==0}
 b:=c.bindings;p:=b.Program
 literals:=map[*ast.FuncLit]*IRFunction{}
 expected:=0
 for target,row:=range c.captures{
  if target==nil||row.owner==nil||c.targets[target]!=true||!c.capturesTarget(target)||len(row.slots)==0||
     p.Function(target.Symbol)!=target||target.Closure==0{return false}
  g:=b.Graph.Closure(target.Closure)
  if g==nil||g.Literal==nil||literals[g.Literal]!=nil{return false}
  literals[g.Literal]=target;expected+=len(row.slots)
 }
 observed:=0;observedRows:=map[*IRFunction]map[IRSymbolID]bool{}
 for _,g:=range b.Graph.closures{
  if g==nil{return false}
  for _,capture:=range g.Captures{
   if capture.Var==nil{return false}
   frame:=b.Graph.captureFrame(g.Instance,capture)
   if lit,ok:=frame.(*ast.FuncLit);ok{
    if target:=literals[lit];target!=nil&&target.Instance==g.Instance{return false} // no nested owner cells
   }
   id:=b.locals[g.Instance][capture.Var];owner:=c.captureOwners[id]
   if owner==nil{continue}
   target:=p.Function(b.closures[g.ID])
   if target==nil||target.Closure!=g.ID||g.Instance!=owner.Instance||frame!=owner.Decl||
      capture.Owner!=owner.Decl||!capture.SharedCell||!c.capturedBy(target,id){return false}
   rows:=observedRows[target];if rows==nil{rows=map[IRSymbolID]bool{};observedRows[target]=rows}
   if rows[id]{return false};rows[id]=true;observed++
  }
 }
 if observed!=expected{return false}
 for target,row:=range c.captures{if len(observedRows[target])!=len(row.slots){return false}}
 sourceDecl,ok:=c.captureDeclarations();if !ok{return false}
 actualDecl:=map[IRSymbolID]typedIRStaticCallablePosition{}
 allowed:=func(f *IRFunction,id IRSymbolID)bool{return c.captureOwners[id]==f||c.capturedBy(f,id)}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return false}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results}{for _,id:=range ids{if c.captureOwners[id]!=nil{return false}}}
  for _,id:=range f.Locals{if owner:=c.captureOwners[id];owner!=nil&&owner!=f{return false}}
  for _,id:=range f.CapturedCells{if owner:=c.captureOwners[id];owner!=nil&&owner!=f{return false}}
  for _,id:=range f.Captures{if c.captureOwners[id]!=nil&&!c.capturedBy(f,id){return false}}
  // Resolve exact selected lexical roots through checked parent
  // projections once per frame, rather than walking per captured cell.
  roots:=make([]IRSymbolID,len(f.Places));state:=make([]uint8,len(f.Places))
  if len(state)==0{return false};state[0]=2
  for j,pl:=range f.Places[1:]{
   if pl.ID!=IRPlaceID(j+1){return false}
   if owner:=c.captureOwners[pl.Symbol];owner!=nil{
    if !allowed(f,pl.Symbol)||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
       pl.Type!=p.Symbols[pl.Symbol].Type{return false}
   }
  }
  path:=[]int{}
  for start:=1;start<len(f.Places);start++{
   if state[start]==2{continue}
   at:=start;path=path[:0]
   for state[at]!=2{
    if state[at]==1{return false}
    pl:=f.Places[at];state[at]=1;path=append(path,at)
    if pl.Kind==IRPlaceSymbol{
     if c.captureOwners[pl.Symbol]!=nil{roots[at]=pl.Symbol}
     state[at]=2;break
    }
    if pl.Parent==0{state[at]=2;break}
    if int(pl.Parent)>=len(f.Places){return false};at=int(pl.Parent)
   }
   root:=roots[at];for _,id:=range path{roots[id]=root;state[id]=2}
  }
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if owner:=c.captureOwners[i.Symbol];owner!=nil{
    if owner!=f||i.Op!=IRDeclare||!typedIRRetainedPlainLocalEffect(i)||i.Span!=sourceDecl[i.Symbol]||
       i.Type!=p.Symbols[i.Symbol].Type||len(i.Inputs)+len(i.Results)+len(i.Places)!=0||actualDecl[i.Symbol].block!=0{return false}
    actualDecl[i.Symbol]=typedIRStaticCallablePosition{block.ID,j}
   }
   for _,id:=range i.Places{
    if id==0||int(id)>=len(roots){return false}
    slot:=roots[id];if slot==0{continue}
    if !allowed(f,slot)||i.Op==IRAddress{return false}
    if i.Op==IRMakeClosure||i.Op==IRGoClosure{
     target:=c.edges[typedIRParentRegionSite{f,block.ID,j}]
     if i.Op!=IRMakeClosure||target==nil||c.captureOwners[slot]!=f||!c.capturedBy(target,slot){return false}
    }
   }
  }}
 }
 if len(actualDecl)!=len(c.captureOwners){return false}
 for site,target:=range c.edges{
  capture:=c.captures[target];if capture.owner==nil{continue}
  ix:=c.indices[site.f]
  if ix==nil||site.f==nil||!ix.matches(c.bindings,site.f)||site.b==0||int(site.b)>=len(site.f.Blocks)||site.j<0||site.j>=len(site.f.Blocks[site.b].Instrs){return false}
  if site.f!=capture.owner{
   // A foreign effect site is never a cell owner. The only new
   // permission is the independently authenticated actual terminal
   // invocation of this exact direct captured literal in its private
   // helper, with its real formal/copy load. The helper itself has no
   // cell storage or captured Place membership.
   if !c.exactCapturedFormalTerminal(site,target){return false}
   continue
  }
  if receipt:=c.directLiteralFormals[target];receipt!=nil{
   if !receipt.captured||receipt.owner!=capture.owner||receipt.target!=target||
      site!=(typedIRParentRegionSite{capture.owner,receipt.formation.block,receipt.formation.index})||
      site.f.Blocks[site.b].Instrs[site.j].Op!=IRMakeClosure{return false}
  }
  if site.f.Blocks[site.b].Instrs[site.j].Op!=IRMakeClosure{continue}
  for _,slot:=range capture.slots{if !ix.dominates(actualDecl[slot],typedIRStaticCallablePosition{site.b,site.j}){return false}}
 }
 for target,receipt:=range c.directLiteralFormals{
  if receipt==nil||receipt.transfer==nil{return false}
  if !receipt.captured{if receipt.transfer.capturedLiteral||len(receipt.transfer.repeatedCapturedTerminals)!=0{return false};continue}
  if target==nil||receipt.transfer.graph==nil||!c.capturesTarget(target)||len(target.Captures)==0||len(receipt.sites)!=1+len(receipt.transfer.graph.calls){return false}
  repeated,ok:=typedIRCapturedFormalTerminalReentry(receipt.transfer)
  if !ok||!maps.Equal(repeated,receipt.transfer.repeatedCapturedTerminals){return false}
  for k,site:=range receipt.sites{
   if c.edges[site]!=target||k!=0&&!c.exactCapturedFormalTerminal(site,target){return false}
  }
 }
 return true
}

func(c *typedIRRegionImmediateClosureEffects) exactCapturedFormalTerminal(site typedIRParentRegionSite,target *IRFunction)bool{
 if c==nil||target==nil||site.f==nil||len(target.Captures)==0||c.invocations[site]!=target||c.edges[site]!=target{return false}
 receipt:=c.directLiteralFormals[target]
 if receipt==nil||!receipt.captured||receipt.owner!=c.captures[target].owner||receipt.target!=target||receipt.transfer==nil{return false}
 edge:=receipt.transfer
 if !edge.capturedLiteral||!edge.directLiteral||!edge.helperMethod||edge.caller!=receipt.owner||edge.helper!=site.f||
    edge.helper==receipt.owner||edge.helper.Receiver==0||len(edge.helper.Captures)+len(edge.helper.CapturedCells)!=0||
    edge.group==nil||edge.group.frame==nil||edge.group.frame.index==nil||edge.group.frame.index!=c.indices[site.f]||
    edge.group.target!=target||edge.group.helper!=edge.helper||edge.group.graph!=edge.graph||
    len(edge.group.incoming)!=1||edge.graph==nil||len(edge.graph.calls)!=len(edge.graph.loads)||
    len(receipt.sites)!=1+len(edge.graph.calls){return false}
 at:=typedIRStaticCallablePosition{site.b,site.j}
 for k,pos:=range edge.graph.calls{if pos==at{
  frame:=edge.group.frame
  call,ok:=frame.instruction(at);load,yes:=frame.instruction(edge.graph.loads[k])
  once:=frame.once(at.block);repeated:=edge.repeatedCapturedTerminals[at]
  if once==repeated{return false}
  if repeated{g:=frame.graph();if g==nil||!g.reachable(at.block)||!g.cyclic[at.block]{return false}}
  return receipt.sites[k+1]==site&&ok&&yes&&call.Op==IRCall&&call.Callee!=0&&
   len(call.Results)!=0&&load.Op==IRLoad&&len(load.Results)==1&&call.Callee==load.Results[0]&&frame.dominates(edge.graph.loads[k],at)
 }}
 return false
}
