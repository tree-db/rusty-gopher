package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// The existing same-block formatter assignment census is still the
// first route. This fallback certifies one actual private interface
// local declared by an ordinary short declaration with a sampled
// direct-function result. It proves assignment, not nonnil dynamic
// identity: the existing all-store formatter family/verb proof still
// must accept the single stored value. No escapes or hidden aliases.
func(d *typedIRFmtDomain) checkedInterfaceLocalAssignment(value IRValueID,slot IRSymbolID)bool{
 if d==nil||d.q==nil||d.q.program==nil||d.fn==nil||d.q.familyBindings==nil{return false}
 p,f,b:=d.q.program,d.fn,d.q.familyBindings
 if b.Program!=p||b.Graph==nil||f.Instance==0||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||
  f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||f.InitOwner||f.ManualAdapter!=0||f.Closure!=0||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Blocks)<2||len(f.Blocks)>257||
  len(f.Places)<2||len(f.Places)>4097||len(f.Values)>4097||slot==0||int(slot)>=len(p.Symbols)||
  value==0||int(value)>=len(f.Values)||!d.locals[slot]||d.escaped[slot]{return false}
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Info==nil||src.Type==nil{return false}
 info:=src.Info
 sym:=p.Symbols[slot]
 obj,ok:=sym.Object.(*types.Var)
 if !ok||obj==nil||obj.Pkg()!=src.Type||obj.Parent()==src.Type.Scope()||sym.ID!=slot||
  sym.Package!=f.Package||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Type==0||
  int(sym.Type)>=len(p.Types)||b.locals[f.Instance][obj]!=slot||f.Receiver==slot{return false}
 actual,err:=b.Graph.ActualType(f.Instance,obj.Type())
 if err!=nil||actual==nil||!types.Identical(p.Types[sym.Type].Go,actual){return false}
 if _,ok:=typedIRRuntimeInterface(actual);!ok{return false}
 locals:=0
 for group,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results,f.Captures,f.CapturedCells}{
  for _,id:=range ids{
   if id==0||int(id)>=len(p.Symbols){return false}
   if p.Symbols[id].Object!=obj{continue}
   if group!=0||id!=slot{return false};locals++
  }
 }
 if locals!=1{return false}
 var assignment *ast.AssignStmt
 var definition *ast.Ident
 ordinal:=-1
 sourceIDs:=map[IRSpan]*ast.Ident{}
 bad:=false;nodes:=0
 selected:=func(e ast.Expr)*ast.Ident{
  if e==nil{return nil}
  id,ok:=ast.Unparen(e).(*ast.Ident)
  if ok&&info.ObjectOf(id)==obj{return id};return nil
 }
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if n==nil||bad{return false};nodes++
  if nodes>4096{bad=true;return false}
  if id,ok:=n.(*ast.Ident);ok&&info.ObjectOf(id)==obj{
   span:=p.SpanNode(id)
   if span.File!=f.File||span.End<=span.Start||sourceIDs[span]!=nil{bad=true;return false}
   sourceIDs[span]=id
  }
  switch x:=n.(type){
  case *ast.AssignStmt:
   for j,e:=range x.Lhs{
    id:=selected(e);if id==nil{continue}
    if assignment!=nil||x.Tok!=token.DEFINE||info.Defs[id]!=obj||x.Lhs[j]!=id||
     len(x.Lhs)!=len(x.Rhs)||len(x.Lhs)==0||len(x.Lhs)>16{bad=true;return false}
    assignment,definition,ordinal=x,id,j
   }
  case *ast.ValueSpec:
   for _,id:=range x.Names{if info.Defs[id]==obj{bad=true;return false}}
  case *ast.RangeStmt:
   if selected(x.Key)!=nil||selected(x.Value)!=nil{bad=true;return false}
  case *ast.IncDecStmt:
   if selected(x.X)!=nil{bad=true;return false}
  case *ast.UnaryExpr:
   if x.Op==token.AND&&selected(x.X)!=nil{bad=true;return false}
  }
  return true
 })
 if bad||assignment==nil||definition==nil||ordinal<0||len(sourceIDs)<2{return false}
 rhs,ok:=ast.Unparen(assignment.Rhs[ordinal]).(*ast.CallExpr)
 if !ok||rhs.Ellipsis.IsValid(){return false}
 sourceType,err:=b.Graph.ActualType(f.Instance,info.TypeOf(rhs))
 if err!=nil||sourceType==nil||!types.Identical(sourceType,actual){return false}
 stmtSpan,writeSpan:=p.SpanNode(assignment),p.SpanNode(definition)
 if stmtSpan.File!=f.File||stmtSpan.End<=stmtSpan.Start||sourceIDs[writeSpan]!=definition{return false}
 // Each actual place uses the same canonical source object at exactly
 // one checked identifier. A copied same-type symbol cannot substitute
 // a different local or another instance's storage.
 places:=map[IRPlaceID]IRSpan{}
 bySpan:=map[IRSpan]IRPlaceID{}
 for j,pl:=range f.Places[1:]{
  if pl.Symbol>0&&int(pl.Symbol)<len(p.Symbols)&&p.Symbols[pl.Symbol].Object==obj&&pl.Symbol!=slot{return false}
  if pl.Symbol!=slot{continue}
  if pl.ID!=IRPlaceID(j+1)||pl.Kind!=IRPlaceSymbol||pl.Type!=sym.Type||pl.Parent!=0||pl.Base!=0||
   pl.Index!=0||len(pl.Field)!=0||sourceIDs[pl.Span]==nil||bySpan[pl.Span]!=0{return false}
  places[pl.ID]=pl.Span;bySpan[pl.Span]=pl.ID
 }
 if len(places)==0||bySpan[writeSpan]==0{return false}
 for _,pl:=range f.Places[1:]{if _,ok:=places[pl.Parent];ok{return false}}
 type point struct{block IRBlockID;row int}
 valid:=func(id IRBlockID)bool{return id>0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
 if !valid(f.Entry){return false}
 producers:=map[IRValueID]point{}
 usedPlaces:=map[IRPlaceID]bool{}
 reads:=map[IRSpan]bool{}
 loadPoints:=map[point]bool{}
 var decl,store,target point
 var stored IRValueID
 total:=0
 for j:=1;j<len(f.Blocks);j++{
  block:=f.Blocks[j]
  if block.ID!=IRBlockID(j){return false}
  switch block.Term.Kind{
  case IRJump:if len(block.Term.Targets)!=1{return false}
  case IRBranch:if len(block.Term.Targets)!=2{return false}
  case IRReturn,IRUnreachable:if len(block.Term.Targets)!=0{return false}
  default:return false
  }
  for _,to:=range block.Term.Targets{if !valid(to){return false}}
  for k,op:=range block.Instrs{
   at:=point{block.ID,k}
   total++;if total>4096{return false}
   for _,v:=range op.Results{
    if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||producers[v].block!=0{return false}
    producers[v]=at
   }
   if op.Symbol>0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==obj{
    if op.Symbol!=slot||decl.block!=0||!reflect.DeepEqual(op,IRInstr{Op:IRDeclare,Symbol:slot,Type:sym.Type,Span:stmtSpan}){return false}
    decl=at
   }
   for _,pid:=range op.Places{
    span,owned:=places[pid];if !owned{continue}
    if usedPlaces[pid]||len(op.Places)!=1{return false}
    usedPlaces[pid]=true
    switch op.Op{
    case IRStore:
     if span!=writeSpan||store.block!=0||len(op.Inputs)!=1||op.Inputs[0]==0||
      int(op.Inputs[0])>=len(f.Values)||f.Values[op.Inputs[0]].Type!=sym.Type||
      !reflect.DeepEqual(op,IRInstr{Op:IRStore,Inputs:[]IRValueID{op.Inputs[0]},Places:[]IRPlaceID{pid},Span:stmtSpan}){return false}
     stored=op.Inputs[0];store=at
    case IRLoad:
     if span==writeSpan||reads[span]||info.Uses[sourceIDs[span]]!=obj||len(op.Results)!=1{return false}
     result:=op.Results[0]
     if result==0||int(result)>=len(f.Values)||f.Values[result].Type!=sym.Type||f.Values[result].Span!=span||
      d.uses[result]!=1||!reflect.DeepEqual(op,IRInstr{Op:IRLoad,Results:[]IRValueID{result},Places:[]IRPlaceID{pid},Type:sym.Type,Span:span}){return false}
     reads[span]=true;loadPoints[at]=true
     if result==value{if target.block!=0{return false};target=at}
    default:return false
    }
   }
  }
 }
 if decl.block==0||store.block!=decl.block||target.block==0||decl.row>=store.row||
  stored==0||len(d.writes[slot])!=1||d.writes[slot][0]!=stored||
  len(usedPlaces)!=len(places)||len(reads)+1!=len(sourceIDs){return false}
 // Preserve actual short-declaration tuple order, including sibling
 // samples. First profile is equal-count, all-new named local variables
 // with separately sampled RHS values (not tuple expansion). All real
 // RHS producers precede the declaration group in Go source order; the
 // physical Declare and Store groups retain each canonical ordinal.
 n:=len(assignment.Lhs)
 first:=store.row-n-ordinal
 rows:=f.Blocks[store.block].Instrs
 if first<0||first+2*n>len(rows)||decl.row!=first+ordinal{return false}
 previous:=-1
 slots:=map[IRSymbolID]bool{}
 for j,left:=range assignment.Lhs{
  id,ok:=left.(*ast.Ident)
  if !ok{return false}
  variable,ok:=info.Defs[id].(*types.Var)
  if !ok||variable==nil||variable.Pkg()!=src.Type||variable.Parent()==src.Type.Scope(){return false}
  local:=b.locals[f.Instance][variable]
  if local==0||int(local)>=len(p.Symbols)||slots[local]||!d.locals[local]{return false}
  slots[local]=true
  row:=p.Symbols[local]
  ty,e:=b.Graph.ActualType(f.Instance,variable.Type())
  if e!=nil||ty==nil||row.ID!=local||row.Object!=variable||row.Kind!=IRSymbolVar||row.Package!=f.Package||
   row.Global||row.External||row.Type==0||int(row.Type)>=len(p.Types)||!types.Identical(p.Types[row.Type].Go,ty){return false}
  if !reflect.DeepEqual(rows[first+j],IRInstr{Op:IRDeclare,Symbol:local,Type:row.Type,Span:stmtSpan}){return false}
  s:=rows[first+n+j]
  if len(s.Inputs)!=1||len(s.Places)!=1{return false}
  operand,pid:=s.Inputs[0],s.Places[0]
  if operand==0||int(operand)>=len(f.Values)||pid==0||int(pid)>=len(f.Places)||f.Values[operand].Type!=row.Type||
   !reflect.DeepEqual(s,IRInstr{Op:IRStore,Inputs:[]IRValueID{operand},Places:[]IRPlaceID{pid},Span:stmtSpan}){return false}
  pl:=f.Places[pid]
  if pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Symbol!=local||pl.Type!=row.Type||pl.Parent!=0||
   pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Span!=p.SpanNode(id){return false}
  at:=producers[operand]
  if at.block!=store.block||at.row<=previous||at.row>=first{return false}
  physical:=rows[at.row]
  expr:=ast.Unparen(assignment.Rhs[j])
  span:=p.SpanNode(expr)
  checked:=info.TypeOf(expr)
  if checked==nil{return false}
  if irIsUntyped(checked){checked=types.Default(checked)}
  sampled,e:=b.Graph.ActualType(f.Instance,checked)
  if e!=nil||sampled==nil||!types.Identical(sampled,ty)||physical.Span!=span||f.Values[operand].Span!=span{return false}
  previous=at.row
  if j!=ordinal{continue}
  if variable!=obj||operand!=stored||local!=slot||physical.Op!=IRCall||physical.Symbol==0||
   int(physical.Symbol)>=len(p.Symbols)||physical.Instance==0||physical.Type==0||
   int(physical.Type)>=len(p.Types)||len(physical.Results)!=1||
   !reflect.DeepEqual(physical,IRInstr{Op:IRCall,Symbol:physical.Symbol,Instance:physical.Instance,Type:physical.Type,
    Inputs:physical.Inputs,Results:[]IRValueID{stored},Span:span}){return false}
  ref,ok:=b.Graph.Resolve(f.Instance,rhs.Fun)
  inst:=b.Graph.Instance(physical.Instance)
  callee:=p.Function(physical.Symbol)
  if !ok||ref.Kind!=typedIRDirectFunction||ref.Indirect||ref.DynamicInterface||ref.Closure!=0||ref.Origin==nil||
   ref.Instance!=physical.Instance||ref.Signature==nil||inst==nil||inst.External||inst.InitOwner||
   inst.Origin!=ref.Origin||inst.Signature==nil||!types.Identical(inst.Signature,ref.Signature)||
   b.functions[inst.ID]!=physical.Symbol||p.Symbols[physical.Symbol].Object!=inst.Origin||
   callee==nil||callee.Instance!=inst.ID||callee.Closure!=0||callee.Receiver!=0||callee.ManualAdapter!=0||
   !typedIRDiagnosticDirectCallSource(b,f,physical,inst){return false}
  sig:=ref.Signature
  if sig.Recv()!=nil||sig.Variadic()||sig.Results().Len()!=1||
   !types.Identical(sig.Results().At(0).Type(),actual)||len(rhs.Args)!=sig.Params().Len()||
   len(physical.Inputs)!=len(rhs.Args){return false}
  abi,validABI:=typedIRExternalFunctionSignature(p,physical.Type,sig)
  if !validABI||len(abi.Results)!=1||abi.Results[0]!=sym.Type||p.Symbols[physical.Symbol].Type!=physical.Type{return false}
  if len(abi.Params)!=len(physical.Inputs){return false}
  expected:=make([]types.Type,len(rhs.Args))
  for k,arg:=range rhs.Args{
   expected[k]=sig.Params().At(k).Type()
   if physical.Inputs[k]==0||int(physical.Inputs[k])>=len(f.Values)||f.Values[physical.Inputs[k]].Type!=abi.Params[k]{return false}
   // The inherited scalar sampling proof checks exact source and
   // producer identity. Rejoin nonconstant samples to the canonical
   // checked caller-local slot as well, not merely a matching object.
   tv,ok:=info.Types[arg]
   if !ok||tv.Type==nil{return false}
   if tv.Value!=nil{continue}
   argID,ok:=ast.Unparen(arg).(*ast.Ident)
   if !ok{return false}
   v,ok:=info.Uses[argID].(*types.Var)
   if !ok||v==nil||v.Pkg()!=src.Type||v.Parent()==src.Type.Scope(){return false}
   canonical:=b.locals[f.Instance][v]
   pp:=producers[physical.Inputs[k]]
   if canonical==0||int(canonical)>=len(p.Symbols)||pp.block!=store.block{return false}
   load:=rows[pp.row]
   if load.Op!=IRLoad||len(load.Places)!=1||load.Places[0]==0||int(load.Places[0])>=len(f.Places){return false}
   place:=f.Places[load.Places[0]]
   sy:=p.Symbols[canonical]
   if place.Symbol!=canonical||sy.ID!=canonical||sy.Object!=v||sy.Kind!=IRSymbolVar||
    sy.Package!=f.Package||sy.Global||sy.External||sy.Type!=place.Type{return false}
  }
  if !typedIRRecoverSampledScalarValues(p,f,typedIRRecoverSite{owner:f,block:at.block,index:at.row},physical.Inputs,rhs.Args,expected){return false}
 }
 // Explore the real finite CFG with both possible assignment states,
 // resetting at the one authenticated declaration. Only the checked
 // store makes the slot assigned. Reject every reachable unassigned
 // sample, and require each physical checked load to be reachable.
 type state struct{block IRBlockID;assigned bool}
 visited:=map[state]bool{}
 seenLoads:=map[point]bool{}
 pending:=[]state{{f.Entry,false}}
 for len(pending)>0{
  x:=pending[len(pending)-1];pending=pending[:len(pending)-1]
  if !valid(x.block){return false};if visited[x]{continue};visited[x]=true
  assigned:=x.assigned
  block:=f.Blocks[x.block]
  for j:=range block.Instrs{
   at:=point{x.block,j}
   if at==decl{assigned=false}
   if at==store{assigned=true}
   if loadPoints[at]{
    if !assigned{return false};seenLoads[at]=true
   }
  }
  for _,to:=range block.Term.Targets{pending=append(pending,state{to,assigned})}
 }
 return seenLoads[target]&&len(seenLoads)==len(loadPoints)
}
