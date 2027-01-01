package compiler

import (
 "go/ast"
 "go/types"
 "go/constant"
 "go/token"
 "reflect"
)

// A separate finite nonnil callable-formal transfer receipt. It never
// grants a callable environment, nil signal, deferred callable, or a
// new panic kind. Ordinary Func ABI and the existing recover marker
// remain responsible for invocation and unwind.
type typedIRRecoverFormalOwner struct{
 slot IRSymbolID
 origin *types.Func
 variable *types.Var
 ordinal int
}
type typedIRRecoverFormalCFG struct{
 entry IRBlockID
 terms []IRTerminator
}
type typedIRRecoverFormalGuard struct{
 source *ast.IfStmt
 truth bool
}
type typedIRRecoverFormalPlan struct{
 program *IRProgram
 bindings *typedIRInstanceBindings
 owners map[*IRFunction]typedIRRecoverFormalOwner
 calls,formations,incoming,loads,samples map[typedIRRecoverSite]IRInstr
 targets map[*IRFunction][]*IRFunction
 places map[typedIRRecoverSite]IRPlace
 cfg map[*IRFunction]typedIRRecoverFormalCFG
 params map[*IRFunction][]IRSymbolID
 effects map[typedIRRecoverSite]IRInstr
 effectPlaces map[typedIRRecoverSite]IRPlace
 captured map[typedIRRecoverSite]*typedIRRecoverCapturedFormalReceipt
 capturedOwners map[*IRFunction]*typedIRRecoverCapturedFormalReceipt
 ordinaryLiterals map[typedIRRecoverSite]*typedIRRecoverOrdinaryLiteralReceipt
 mixedAssigned map[typedIRRecoverSite]*typedIRRecoverMixedAssignedReceipt
}

func typedIRRecoverFormalType(p *IRProgram,id IRTypeID)types.Type{
 if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
 return p.Types[id].Go
}
func typedIRRecoverFormalValue(p *IRProgram,f *IRFunction,id IRValueID)types.Type{
 if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
 return typedIRRecoverFormalType(p,f.Values[id].Type)
}
func (s *typedIRRecoverFormalPlan) owns(f *IRFunction,slot IRSymbolID)bool{
 if s==nil{return false};v,ok:=s.owners[f];return ok&&v.slot==slot
}
func typedIRRecoverFormalFrame(f *IRFunction)bool{
 return f!=nil&&!f.InitOwner&&f.Receiver==0&&f.Closure==0&&f.Decl!=nil&&f.Decl.Recv==nil&&
    f.Body!=nil&&f.Decl.Body==f.Body&&len(f.Captures)==0&&len(f.CapturedCells)==0&&
    f.RangeDeferOwner==0&&f.ManualAdapter==0&&f.localResource==nil
}
func(s *typedIRRecoverFormalPlan) site(k typedIRRecoverSite)bool{
 if s==nil{return false}
 _,a:=s.calls[k];_,b:=s.formations[k];_,c:=s.incoming[k];_,d:=s.loads[k];_,e:=s.samples[k]
 if a||b||c||d||e{return true}
 for _,proof:=range s.captured{
    if proof!=nil{if _,owned:=proof.effects[k];owned{return true}}
 }
 for _,proof:=range s.ordinaryLiterals{
    if proof!=nil{if _,owned:=proof.effects[k];owned{return true}}
 }
 for _,proof:=range s.mixedAssigned{if proof!=nil{if _,owned:=proof.operations[k];owned{return true}}}
 return false
}
func typedIRRecoverFormalStandalone(f *IRFunction,call *ast.CallExpr)bool{
 if f==nil||f.Body==nil||call==nil{return false}
 count:=0
 ast.Inspect(f.Body,func(node ast.Node)bool{
    if _,nested:=node.(*ast.FuncLit);nested{return false}
    if stmt,ok:=node.(*ast.ExprStmt);ok&&ast.Unparen(stmt.X)==call{count++}
    return true
 })
 return count==1
}
// Direct zero-result call source statements cannot be nested samples.
// Preserve actual ordering against other nonoverlapping call/defer
// statements in this physical block; overlapping operand spans retain
// the ordinary evaluation proof, not a lexical ordering assumption.
func typedIRRecoverFormalOrder(k typedIRRecoverSite,i IRInstr)bool{
 if i.Span.File==0||i.Span.End<=i.Span.Start{return false}
 for j,other:=range k.owner.Blocks[k.block].Instrs{
    if j==k.index||other.Op!=IRCall&&other.Op!=IRDefer||other.Span.File!=i.Span.File||
       other.Span.End<=other.Span.Start{continue}
    if other.Span.End<=i.Span.Start&&j>k.index||i.Span.End<=other.Span.Start&&j<k.index{return false}
 }
 return true
}
func typedIRRecoverFormalAt(f *IRFunction,k typedIRRecoverSite)IRInstr{
 return f.Blocks[k.block].Instrs[k.index]
}
func typedIRRecoverFormalUniqueDef(f *IRFunction,id IRValueID)(typedIRRecoverSite,bool){
 var found typedIRRecoverSite;count:=0
 for _,block:=range f.Blocks[1:]{for n,i:=range block.Instrs{for _,v:=range i.Results{if v==id{found=typedIRRecoverSite{f,block.ID,n};count++}}}}
 return found,count==1
}
func typedIRRecoverFormalSoleUse(f *IRFunction,id IRValueID,consumer typedIRRecoverSite)bool{
 count:=0
 for _,block:=range f.Blocks[1:]{
    for _,v:=range block.Term.Inputs{if v==id{return false}}
    for n,i:=range block.Instrs{
       at:=typedIRRecoverSite{f,block.ID,n}
       if i.Callee==id{if at!=consumer{return false};count++}
       for _,v:=range i.Inputs{if v==id{if at!=consumer{return false};count++}}
    }
 }
 for _,pl:=range f.Places[1:]{if pl.Base==id||pl.Index==id{return false}}
 return count==1
}

// The first conditional transfer profile admits a checked statement in
// an ordinary lexical block or If arm, not a loop, goto-dependent source,
// select, range or nested literal. It proves the actual controlling
// relation, rather than treating a copied terminator snapshot as source.
func typedIRRecoverFormalGuards(f *IRFunction,call *ast.CallExpr)([]typedIRRecoverFormalGuard,bool){
 var found []typedIRRecoverFormalGuard
 count:=0
 var visit func(ast.Stmt,[]typedIRRecoverFormalGuard)
 visit=func(stmt ast.Stmt,guards []typedIRRecoverFormalGuard){
  switch x:=stmt.(type){
  case *ast.BlockStmt:
   if x!=nil{for _,child:=range x.List{visit(child,guards)}}
  case *ast.IfStmt:
   if x==nil{return}
   visit(x.Body,append(append([]typedIRRecoverFormalGuard(nil),guards...),typedIRRecoverFormalGuard{x,true}))
   if x.Else!=nil{visit(x.Else,append(append([]typedIRRecoverFormalGuard(nil),guards...),typedIRRecoverFormalGuard{x,false}))}
  case *ast.ExprStmt:
   if ast.Unparen(x.X)==call{count++;found=append([]typedIRRecoverFormalGuard(nil),guards...)}
  }
 }
 if f==nil||f.Body==nil||call==nil{return nil,false}
 visit(f.Body,nil)
 return found,count==1
}
func typedIRRecoverFormalReach(f *IRFunction,start,cut,want IRBlockID)bool{
 if f==nil||start==0||want==0||int(start)>=len(f.Blocks)||int(want)>=len(f.Blocks){return false}
 seen:=map[IRBlockID]bool{}
 stack:=[]IRBlockID{start}
 for len(stack)>0{
  at:=stack[len(stack)-1];stack=stack[:len(stack)-1]
  if at==cut||at==0||int(at)>=len(f.Blocks)||seen[at]{continue}
  if at==want{return true};seen[at]=true
  stack=append(stack,f.Blocks[at].Term.Targets...)
 }
 return false
}
func typedIRRecoverFormalSnapshot(f *IRFunction)typedIRRecoverFormalCFG{
 out:=typedIRRecoverFormalCFG{entry:f.Entry,terms:make([]IRTerminator,len(f.Blocks))}
 for j,b:=range f.Blocks{
  row:=b.Term
  row.Inputs=append([]IRValueID(nil),row.Inputs...)
  row.Targets=append([]IRBlockID(nil),row.Targets...)
  out.terms[j]=row
 }
 return out
}
// A controlling boolean condition is an actual constant or an immutable
// checked ordinary bool formal. The latter has no storage write/address
// authority, and every checked source occurrence is its own actual Load.
func(s *typedIRRecoverFormalPlan) condition(p *IRProgram,pkg *Package,f *IRFunction,block IRBlockID,guard *ast.IfStmt)bool{
 term:=f.Blocks[block].Term
 if term.Kind!=IRBranch||len(term.Inputs)!=1||len(term.Targets)!=2||term.Span!=p.SpanNode(guard){return false}
 expr:=ast.Unparen(guard.Cond)
 tv,ok:=pkg.Info.Types[expr]
 id:=term.Inputs[0]
 actual:=typedIRRecoverFormalValue(p,f,id)
 if !ok||!typedIRRecoverTransparentSame(tv.Type,actual)||!types.AssignableTo(actual,types.Typ[types.Bool]){return false}
 def,ok:=typedIRRecoverFormalUniqueDef(f,id)
 if !ok||def.block!=block||def.index!=len(f.Blocks[block].Instrs)-1{return false}
 op:=typedIRRecoverFormalAt(f,def)
 if op.Span!=p.SpanNode(expr)||op.Type!=f.Values[id].Type||f.Values[id].Span!=op.Span||
    len(op.Results)!=1||op.Results[0]!=id||len(op.Inputs)!=0||op.Symbol!=0||op.Callee!=0{return false}
 termUses:=0
 for _,b:=range f.Blocks[1:]{
  for _,v:=range b.Term.Inputs{if v==id{if b.ID!=block{return false};termUses++}}
  for _,i:=range b.Instrs{
   if i.Callee==id{return false}
   for _,v:=range i.Inputs{if v==id{return false}}
  }
 }
 for _,pl:=range f.Places[1:]{if pl.Base==id||pl.Index==id{return false}}
 if termUses!=1{return false}
 if tv.Value!=nil{
  if tv.Value.Kind()!=constant.Bool||op.Op!=IRConst||len(op.Places)!=0||op.Constant==nil||
     op.Constant.Kind()!=constant.Bool||constant.BoolVal(op.Constant)!=constant.BoolVal(tv.Value){return false}
 }else{
  name,ok:=expr.(*ast.Ident)
  if !ok||op.Op!=IRLoad||len(op.Places)!=1{return false}
  obj,ok:=pkg.Info.Uses[name].(*types.Var)
  if !ok||obj==nil||obj.Pkg()!=pkg.Type||!types.Identical(obj.Type(),types.Typ[types.Bool]){return false}
  slot:=s.bindings.locals[f.Instance][obj]
  if slot==0||int(slot)>=len(p.Symbols){return false}
  found:=false
  for _,candidate:=range f.Params{if candidate==slot{found=true}}
  if !found{return false}
  symbol:=p.Symbols[slot]
  if symbol.ID!=slot||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||symbol.External||symbol.Global||symbol.Package!=f.Package||
     !types.Identical(typedIRRecoverFormalType(p,symbol.Type),obj.Type()){return false}
  immutable:=true
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if !immutable{return false}
   var destinations []ast.Expr
   switch x:=n.(type){
   case *ast.AssignStmt:destinations=x.Lhs
   case *ast.IncDecStmt:destinations=[]ast.Expr{x.X}
   case *ast.UnaryExpr:if x.Op==token.AND{destinations=[]ast.Expr{x.X}}
   }
   for _,dest:=range destinations{
    if ident,ok:=ast.Unparen(dest).(*ast.Ident);ok&&pkg.Info.Uses[ident]==obj{immutable=false;return false}
   }
   return true
  })
  if !immutable{return false}
  uses:=map[IRSpan]bool{}
  for ident,object:=range pkg.Info.Uses{if object==obj{
   span:=p.SpanNode(ident);if span.File==0||uses[span]{return false};uses[span]=true
  }}
  knownPlaces:=map[IRPlaceID]bool{}
  for _,b:=range f.Blocks[1:]{for j,other:=range b.Instrs{
   if other.Symbol==slot{return false}
   for _,place:=range other.Places{
    if place==0||int(place)>=len(f.Places){return false}
    pl:=f.Places[place]
    if pl.Symbol!=slot{continue}
    if knownPlaces[place]||other.Op!=IRLoad||len(other.Places)!=1||len(other.Inputs)!=0||len(other.Results)!=1||
       other.Symbol!=0||other.Type!=symbol.Type||pl.ID!=place||pl.Kind!=IRPlaceSymbol||
       pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Type!=symbol.Type||
       !uses[other.Span]||pl.Span!=other.Span{return false}
    knownPlaces[place]=true;delete(uses,other.Span)
    site:=typedIRRecoverSite{f,b.ID,j}
    s.samples[site]=typedIRRecoverCopiedInstruction(other);s.places[site]=pl
   }
  }}
  if len(uses)!=0||!knownPlaces[op.Places[0]]{return false}
  for _,pl:=range f.Places[1:]{if pl.Symbol==slot&&!knownPlaces[pl.ID]{return false}}
 }
 s.samples[def]=typedIRRecoverCopiedInstruction(op)
 return true
}
// Every ordinary formal is bound to its declared Go signature ordinal,
// not merely to some same-typed storage slot in the frame.
func(s *typedIRRecoverFormalPlan) parameters(p *IRProgram,pkg *Package,f *IRFunction)bool{
 if f==nil||(!typedIRRecoverFormalFrame(f)&&s.capturedOwners[f]==nil)||pkg==nil||pkg.Info==nil||pkg.Type==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols){return false}
 origin,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
 if !ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=pkg.Type||pkg.Info.Defs[f.Decl.Name]!=origin||s.bindings.functions[f.Instance]!=f.Symbol{return false}
 sig,ok:=origin.Type().(*types.Signature)
 if !ok||sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Params().Len()!=len(f.Params)||
    !typedIRRecoverCurrentSignatureSource(p,pkg,f.Decl,origin,sig)||!typedIRRecoverCurrentSourceRole(p,pkg,f.Decl.Type){return false}
 seen:=map[IRSymbolID]bool{}
 for j,slot:=range f.Params{
  obj:=sig.Params().At(j)
  if obj==nil||slot==0||int(slot)>=len(p.Symbols)||seen[slot]||s.bindings.locals[f.Instance][obj]!=slot{return false}
  row:=p.Symbols[slot]
  if row.ID!=slot||row.Object!=obj||row.Kind!=IRSymbolVar||row.Global||row.External||row.Package!=f.Package||
     !types.Identical(typedIRRecoverFormalType(p,row.Type),obj.Type()){return false}
  seen[slot]=true
 }
 snapshot:=append([]IRSymbolID(nil),f.Params...)
 if prior,ok:=s.params[f];ok&&!reflect.DeepEqual(prior,snapshot){return false}
 s.params[f]=snapshot
 return true
}
// The bounded formal path permits only top-level source defer registrations
// preceding the invocation. Match the actual registration and require it
// on every entry-to-transfer path, including same-block instruction order.
func(s *typedIRRecoverFormalPlan) deferOrder(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,site typedIRRecoverSite,call *ast.CallExpr)bool{
 wanted:=map[IRSpan]*ast.DeferStmt{}
 ordered:=[]IRSpan{}
 registrations:=map[IRSpan]typedIRRecoverSite{}
 all:=map[*ast.DeferStmt]bool{}
 for _,stmt:=range f.Body.List{if d,ok:=stmt.(*ast.DeferStmt);ok{all[d]=true}}
 valid:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  d,ok:=n.(*ast.DeferStmt);if !ok{return true}
  span:=p.SpanNode(d.Call)
  if !all[d]||d.End()>call.Pos()||span.File==0||wanted[span]!=nil{valid=false;return false}
  wanted[span]=d;ordered=append(ordered,span)
  return false
 })
 if !valid{return false}
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRDefer{continue}
  d:=wanted[op.Span]
  reg:=typedIRRecoverSite{f,block.ID,j}
  if d==nil||!typedIRRecoverFormalReach(f,f.Entry,0,block.ID)||typedIRRecoverBlockReentered(f,block.ID){return false}
  if block.ID==site.block{if j>=site.index{return false}}else{
   if !typedIRRecoverFormalReach(f,block.ID,0,site.block)||typedIRRecoverFormalReach(f,f.Entry,block.ID,site.block){return false}
  }
  if _,literal:=ast.Unparen(d.Call.Fun).(*ast.FuncLit);literal{
   form,ok:=typedIRRecoverFormalUniqueDef(f,op.Callee)
   if !ok{return false}
   actual:=typedIRRecoverFormalAt(f,form)
   if _,ok:=typedIRRecoverLiteralBinding(p,q,f,form,reg,actual,op);!ok{return false}
   s.effects[form]=typedIRRecoverCopiedInstruction(actual)
  }else{
   if typedIRRecoverSourceCall(p,f,op,true)!=d.Call{return false}
   target:=typedIRRecoverDirect(p,q,f,op)
   pkg:=p.SourcePackage(f.Package)
   if target==nil||!s.parameters(p,pkg,target)||!s.scalarArgs(p,f,target,reg,op,d.Call,typedIRRecoverFormalOwner{ordinal:-1},typedIRRecoverSite{}){return false}
  }
  registrations[op.Span]=reg
  s.effects[reg]=typedIRRecoverCopiedInstruction(op)
  delete(wanted,op.Span)
 }}
 if len(wanted)!=0||len(registrations)!=len(ordered){return false}
 // Exact previously authenticated registrations must occur in their
 // checked source order, not simply all before the final invocation.
 for j:=1;j<len(ordered);j++{
  prior,now:=registrations[ordered[j-1]],registrations[ordered[j]]
  if prior.owner!=f||now.owner!=f{return false}
  if prior.block==now.block{if prior.index>=now.index{return false}}else if
      !typedIRRecoverFormalReach(f,prior.block,0,now.block)||typedIRRecoverFormalReach(f,f.Entry,prior.block,now.block){return false}
 }
 return true
}
// Direct scalar argument locals can be initialized/reassigned only by
// an exact top-level, single-destination constant assignment in this
// first profile. Every physical write and declaration must join its
// source and occur on the same block in source order. Formal slots with
// no writes remain ordinary immutable entry values. No address/alias,
// call-valued RHS, nested write or general CFG authority is introduced.
func(s *typedIRRecoverFormalPlan) scalarChronology(p *IRProgram,pkg *Package,f *IRFunction,sample typedIRRecoverSite,obj *types.Var,slot IRSymbolID)bool{
 form:=false
 for _,id:=range f.Params{if id==slot{form=true}}
 type write struct{stmt *ast.AssignStmt;lhs *ast.Ident;rhs ast.Expr;decl bool}
 wanted:=map[IRSpan]write{}
 declared:=map[IRSpan]bool{}
 top:=map[*ast.AssignStmt]bool{}
 for _,stmt:=range f.Body.List{if a,ok:=stmt.(*ast.AssignStmt);ok{top[a]=true}}
 valid:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if !valid{return false}
  switch x:=n.(type){
  case *ast.ValueSpec:
   for _,id:=range x.Names{if pkg.Info.Defs[id]==obj{valid=false;return false}}
  case *ast.RangeStmt:
   for _,e:=range []ast.Expr{x.Key,x.Value}{if id,ok:=ast.Unparen(e).(*ast.Ident);ok&&(pkg.Info.Defs[id]==obj||pkg.Info.Uses[id]==obj){valid=false;return false}}
  case *ast.IncDecStmt:
   if id,ok:=ast.Unparen(x.X).(*ast.Ident);ok&&pkg.Info.Uses[id]==obj{valid=false;return false}
  case *ast.UnaryExpr:
   if x.Op==token.AND{if id,ok:=ast.Unparen(x.X).(*ast.Ident);ok&&pkg.Info.Uses[id]==obj{valid=false;return false}}
  case *ast.AssignStmt:
   for _,lhs:=range x.Lhs{
    id,ok:=ast.Unparen(lhs).(*ast.Ident)
    if !ok||pkg.Info.Uses[id]!=obj&&pkg.Info.Defs[id]!=obj{continue}
    if form||!top[x]||len(x.Lhs)!=1||len(x.Rhs)!=1||x.Tok!=token.DEFINE&&x.Tok!=token.ASSIGN{valid=false;return false}
    rhs:=ast.Unparen(x.Rhs[0]);tv,ok:=pkg.Info.Types[rhs]
    span:=p.SpanNode(x);isDecl:=pkg.Info.Defs[id]==obj
    if !ok||tv.Value==nil||!typedIRRecoverCapturedCurrentType(tv.Type)||!typedIRRecoverCapturedCurrentType(obj.Type())||!types.AssignableTo(tv.Type,obj.Type())||span.File==0||
       wanted[span].stmt!=nil||isDecl!=(x.Tok==token.DEFINE){valid=false;return false}
    wanted[span]=write{x,id,rhs,isDecl}
    if isDecl{declared[span]=true}
   }
  }
  return true
 })
 if !valid||!form&&len(declared)!=1{return false}
 sampleOp:=typedIRRecoverFormalAt(f,sample)
 if sampleOp.Span.File==0{return false}
 var stores []typedIRRecoverSite
 declarations:=map[IRSpan]typedIRRecoverSite{}
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRRecoverSite{f,block.ID,j}
  if op.Symbol==slot{
   if form||op.Op!=IRDeclare||!declared[op.Span]||block.ID!=sample.block||j>=sample.index||!typedIRRecoverSame(p,op.Type,p.Symbols[slot].Type){return false}
   delete(declared,op.Span);declarations[op.Span]=at;s.effects[at]=typedIRRecoverCopiedInstruction(op)
  }
  for _,id:=range op.Places{
   if id==0||int(id)>=len(f.Places){return false}
   pl:=f.Places[id];if pl.Symbol!=slot{continue}
   if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Type!=p.Symbols[slot].Type{return false}
   if op.Op==IRLoad{continue}
   w:=wanted[op.Span]
   if form||op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1||w.stmt==nil||pl.Span!=p.SpanNode(w.lhs)||
      block.ID!=sample.block||op.Span.File!=sampleOp.Span.File{return false}
   if op.Span.End<=sampleOp.Span.Start{if j>=sample.index{return false}}else if sampleOp.Span.End<=op.Span.Start{if j<=sample.index{return false}}else{return false}
   if w.decl{d,ok:=declarations[op.Span];if !ok||d.block!=block.ID||d.index>=j{return false}}
   v:=op.Inputs[0];def,ok:=typedIRRecoverFormalUniqueDef(f,v)
   if !ok||def.block!=block.ID||def.index>=j||!typedIRRecoverFormalSoleUse(f,v,at){return false}
   producer:=typedIRRecoverFormalAt(f,def);tv:=pkg.Info.Types[w.rhs]
   if producer.Op!=IRConst||producer.Span!=p.SpanNode(w.rhs)||producer.Constant==nil||
      producer.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(producer.Constant,token.EQL,tv.Value)||
      !types.Identical(typedIRRecoverFormalValue(p,f,v),obj.Type()){return false}
   for _,previous:=range stores{if f.Blocks[previous.block].Instrs[previous.index].Span.End>op.Span.Start{return false}}
   stores=append(stores,at);s.effects[def]=typedIRRecoverCopiedInstruction(producer)
   s.effects[at]=typedIRRecoverCopiedInstruction(op);s.effectPlaces[at]=pl
   delete(wanted,op.Span)
  }
 }}
 return len(wanted)==0&&len(declared)==0
}
func(s *typedIRRecoverFormalPlan) path(p *IRProgram,q *typedIRInterfacePlanner,pkg *Package,f *IRFunction,site typedIRRecoverSite,call *ast.CallExpr)bool{
 guards,ok:=typedIRRecoverFormalGuards(f,call)
 if !ok||site.owner!=f||!typedIRRecoverFormalReach(f,f.Entry,0,site.block)||typedIRRecoverBlockReentered(f,site.block){return false}
 expected:=map[IRSpan]typedIRRecoverFormalGuard{}
 // A completed, top-level source If preceding this transfer must
 // remain before it. Unrelated following branches may have neither
 // successor reach the transfer; a preceding branch may not.
 preceding:=map[IRSpan]bool{}
 for _,stmt:=range f.Body.List{
  branch,ok:=stmt.(*ast.IfStmt)
  if !ok||branch.End()>call.Pos(){continue}
  span:=p.SpanNode(branch)
  if span.File==0||preceding[span]{return false};preceding[span]=true
 }
 for _,g:=range guards{
  span:=p.SpanNode(g.source)
  if span.File==0||expected[span].source!=nil{return false};expected[span]=g
 }
 for _,block:=range f.Blocks[1:]{
  if block.Term.Kind!=IRBranch||!typedIRRecoverFormalReach(f,f.Entry,0,block.ID){continue}
  if len(block.Term.Targets)!=2||block.Term.Targets[0]==block.Term.Targets[1]{return false}
  a,b:=block.Term.Targets[0],block.Term.Targets[1]
  yes:=typedIRRecoverFormalReach(f,a,block.ID,site.block)
  no:=typedIRRecoverFormalReach(f,b,block.ID,site.block)
  g,wanted:=expected[block.Term.Span]
  if !wanted{
   // A branch that reconverges before the transfer is not a controlling
   // path. A checked top-level transfer cannot be moved into one arm.
   if yes!=no{return false}
   if preceding[block.Term.Span]{
    if block.ID==site.block||!yes||!no||typedIRRecoverFormalReach(f,f.Entry,block.ID,site.block){return false}
    delete(preceding,block.Term.Span)
   }
   continue
  }
  if yes==no||yes!=g.truth||typedIRRecoverFormalReach(f,f.Entry,block.ID,site.block)||
     !s.condition(p,pkg,f,block.ID,g.source){return false}
  delete(expected,block.Term.Span)
 }
 if len(expected)!=0||len(preceding)!=0||!s.parameters(p,pkg,f)||!s.deferOrder(p,q,f,site,call){return false}
 snapshot:=typedIRRecoverFormalSnapshot(f)
 if prior,ok:=s.cfg[f];ok&&!reflect.DeepEqual(prior,snapshot){return false}
 s.cfg[f]=snapshot
 return true
}
// Bind every evaluated argument in the original lexical order. The
// independently checked FuncRef occupies its own row between any
// ordinary scalar constant/identifier samples; no arbitrary computed
// argument authority is added to this finite recovery profile.
func(s *typedIRRecoverFormalPlan) scalarArgs(p *IRProgram,f,target *IRFunction,k typedIRRecoverSite,i IRInstr,call *ast.CallExpr,formal typedIRRecoverFormalOwner,formation typedIRRecoverSite)bool{
 if len(i.Inputs)!=len(call.Args)||len(i.Inputs)!=len(target.Params)||k.index<len(i.Inputs){return false}
 for j,v:=range i.Inputs{
  def,ok:=typedIRRecoverFormalUniqueDef(f,v)
  if !ok||def.block!=k.block||def.index!=k.index-len(i.Inputs)+j||!typedIRRecoverFormalSoleUse(f,v,k){return false}
  if j==formal.ordinal{if def!=formation{return false};continue}
  slot:=target.Params[j]
  if slot==0||int(slot)>=len(p.Symbols){return false}
  want:=typedIRRecoverFormalType(p,p.Symbols[slot].Type)
  after:=typedIRRecoverSite{f,k.block,def.index+1}
  if !typedIRRecoverSampledScalarValues(p,f,after,[]IRValueID{v},[]ast.Expr{call.Args[j]},[]types.Type{want}){return false}
  op:=typedIRRecoverFormalAt(f,def)
  s.samples[def]=typedIRRecoverCopiedInstruction(op)
  if op.Op==IRLoad{
   pkg:=p.SourcePackage(f.Package)
   ident,ok:=ast.Unparen(call.Args[j]).(*ast.Ident)
   if !ok||pkg==nil||pkg.Info==nil||pkg.Type==nil||len(op.Places)!=1{return false}
   obj,ok:=pkg.Info.Uses[ident].(*types.Var)
   if !ok||obj==nil||obj.Pkg()!=pkg.Type{return false}
   slot:=s.bindings.locals[f.Instance][obj]
   if slot==0||int(slot)>=len(p.Symbols)||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return false}
   row:=p.Symbols[slot];pl:=f.Places[op.Places[0]]
   if row.ID!=slot||row.Object!=obj||row.Kind!=IRSymbolVar||row.Global||row.External||row.Package!=f.Package||
      !types.Identical(typedIRRecoverFormalType(p,row.Type),obj.Type())||
      pl.Symbol!=slot||pl.ID!=op.Places[0]||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Type!=row.Type{return false}
   if !s.scalarChronology(p,pkg,f,def,obj,slot){return false}
   s.places[def]=pl
  }
 }
 return true
}

// Discover only actual selected ordinary source formals. If the caller
// has none, return inert without inspecting unrelated package domains.
// The opt-in profile is intentionally import-free and non-captured.
func prepareTypedIRRecoverFormal(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRRecoverFormalPlan,bool){
 return prepareTypedIRRecoverFormalWithCaptured(p,q,false)
}

// Deliberately unselected until the recovery frame/queue transaction
// independently owns the ordinary captured literal and its call edge.
func prepareTypedIRRecoverFormalWithCaptured(p *IRProgram,q *typedIRInterfacePlanner,allowCaptured bool)(*typedIRRecoverFormalPlan,bool){
 return prepareTypedIRRecoverFormalWithCapturedMode(p,q,allowCaptured,nil)
}
func prepareTypedIRRecoverFormalWithCapturedMode(p *IRProgram,q *typedIRInterfacePlanner,allowCaptured bool,ordinary map[typedIRRecoverSite]*typedIRRecoverMixedAssignedReceipt)(*typedIRRecoverFormalPlan,bool){
 if ordinary!=nil&&!allowCaptured{return nil,false}
 if p==nil||q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil{return nil,false}
 b:=q.familyBindings
 s:=&typedIRRecoverFormalPlan{program:p,bindings:b,owners:map[*IRFunction]typedIRRecoverFormalOwner{},
    calls:map[typedIRRecoverSite]IRInstr{},formations:map[typedIRRecoverSite]IRInstr{},incoming:map[typedIRRecoverSite]IRInstr{},
    loads:map[typedIRRecoverSite]IRInstr{},samples:map[typedIRRecoverSite]IRInstr{},targets:map[*IRFunction][]*IRFunction{},places:map[typedIRRecoverSite]IRPlace{},cfg:map[*IRFunction]typedIRRecoverFormalCFG{},params:map[*IRFunction][]IRSymbolID{},effects:map[typedIRRecoverSite]IRInstr{},effectPlaces:map[typedIRRecoverSite]IRPlace{}}
 s.mixedAssigned=ordinary
 if allowCaptured{
    s.captured=map[typedIRRecoverSite]*typedIRRecoverCapturedFormalReceipt{}
    s.capturedOwners=map[*IRFunction]*typedIRRecoverCapturedFormalReceipt{}
    s.ordinaryLiterals=map[typedIRRecoverSite]*typedIRRecoverOrdinaryLiteralReceipt{}
 }
 for _,f:=range p.Functions{
    if f==nil{continue}
    for n,id:=range f.Params{
       if id==0||int(id)>=len(p.Symbols)||!typedIRRecoverCallable(typedIRRecoverFormalType(p,p.Symbols[id].Type)){continue}
       if _,dup:=s.owners[f];dup||len(s.owners)>=16||!typedIRRecoverFormalFrame(f)||p.Function(f.Symbol)!=f||
          f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||len(f.Results)!=0||f.Instance==0{return nil,false}
       pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil||pkg.Type==nil{return nil,false}
       origin,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
       if !ok||origin==nil||origin.Origin()!=origin||pkg.Info.Defs[f.Decl.Name]!=origin||
          origin.Pkg()!=pkg.Type||b.functions[f.Instance]!=f.Symbol{return nil,false}
       sig,ok:=origin.Type().(*types.Signature)
       if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Params().Len()!=len(f.Params)||
          sig.Results().Len()!=0||n>=sig.Params().Len(){return nil,false}
       v:=sig.Params().At(n);row:=p.Symbols[id]
       if v==nil||!typedIRRecoverCallable(v.Type())||v.Name()==""||row.Name!=v.Name()||row.ID!=id||row.Object!=v||
          row.Kind!=IRSymbolVar||row.External||row.Global||row.Package!=f.Package||
          b.locals[f.Instance][v]!=id||!types.Identical(v.Type(),typedIRRecoverFormalType(p,row.Type)){return nil,false}
       if !s.parameters(p,pkg,f){return nil,false}
       s.owners[f]=typedIRRecoverFormalOwner{id,origin,v,n}
    }
 }
 if len(s.owners)==0{return nil,true}
 if len(p.Packages)!=2{return nil,false}
 pkg:=p.SourcePackage(1)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||!pkg.Type.Complete()||len(pkg.Type.Imports())!=0||
    len(pkg.Info.InitOrder)!=0||len(p.Packages[1].InitOrder)!=0||len(p.Packages[1].InitFuncs)!=0{return nil,false}
 // Checked function/formal references must be exhausted by authenticated
 // actual direct incoming source calls and direct formal invocations.
 wantOwners:=map[*types.Func]*IRFunction{}
 seenOwner:=map[*ast.Ident]bool{}
 seenFormal:=map[*ast.Ident]bool{}
 wantedFormal:=map[*types.Var]bool{}
 for f,o:=range s.owners{
    if f.Package!=1||wantOwners[o.origin]!=nil||wantedFormal[o.variable]{return nil,false}
    wantOwners[o.origin]=f;wantedFormal[o.variable]=true
 }
 for _,f:=range p.Functions{
    if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||len(f.Blocks)<2||f.Entry==0||int(f.Entry)>=len(f.Blocks){return nil,false}
    for n,block:=range f.Blocks[1:]{if block.ID!=IRBlockID(n+1){return nil,false}}
    formal,hasFormal:=s.owners[f]
    loadPlaces:=map[IRPlaceID]bool{}
    for _,block:=range f.Blocks[1:]{for n,i:=range block.Instrs{
       k:=typedIRRecoverSite{f,block.ID,n}
       // No callable formal slot is used as a declaration, store, alias,
       // or other operation. Its checked complete place census is below.
       if hasFormal&&i.Symbol==formal.slot{return nil,false}
       if i.Symbol!=0&&int(i.Symbol)>=len(p.Symbols){return nil,false}
       if target:=p.Function(i.Symbol);target!=nil{
          if targetFormal,selected:=s.owners[target];selected{
             if !typedIRRecoverFormalFrame(f)&&!allowCaptured||f.Package!=1||i.Op!=IRCall||typedIRRecoverDirect(p,q,f,i)!=target{return nil,false}
             call:=typedIRRecoverSourceCall(p,f,i,false)
             if call==nil||!typedIRRecoverFormalStandalone(f,call)||!typedIRRecoverFormalOrder(k,i)||call.Ellipsis.IsValid()||len(call.Args)!=len(target.Params)||len(i.Inputs)!=len(call.Args)||len(s.calls)+len(s.incoming)>=128{return nil,false}
             name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
             if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,name,targetFormal.origin)||seenOwner[name]{return nil,false}
             if lit,ok:=ast.Unparen(call.Args[targetFormal.ordinal]).(*ast.FuncLit);ok&&allowCaptured{
                multi:=f.Symbol==p.Entry&&len(f.CapturedCells)>1
                if targetFormal.ordinal!=0||len(call.Args)!=1||
                   (!multi&&(s.capturedOwners[f]!=nil||len(s.captured)+len(s.ordinaryLiterals)!=0))||
                   (multi&&(len(f.CapturedCells)>16||len(s.captured)>=16||len(s.ordinaryLiterals)!=0)){return nil,false}
                v:=i.Inputs[0]
                if !typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v)){return nil,false}
                def,ok:=typedIRRecoverFormalUniqueDef(f,v)
                if !ok||def.block!=k.block||def.index>=n||!typedIRRecoverFormalSoleUse(f,v,k){return nil,false}
                op:=typedIRRecoverFormalAt(f,def)
                if op.Op!=IRMakeClosure||len(op.Results)!=1||op.Results[0]!=v||f.Values[v].Span!=op.Span{return nil,false}
                var actualTarget *IRFunction
                if ordinary,yes:=typedIRRecoverOrdinaryLiteralProof(p,q,f,target,lit,def,k);!multi&&yes&&ordinary!=nil{
                   s.ordinaryLiterals[def]=ordinary;actualTarget=ordinary.target
                }else{
                   proof,ok:=typedIRRecoverCapturedFormalCellProof(p,q,f,target,lit,def,k,multi,s.mixedAssigned!=nil)
                   if !ok||proof==nil||proof.target==nil{return nil,false}
                   if multi{
                      for _,prior:=range s.captured{if prior==nil||prior.owner!=f||prior.helper!=target||prior.target==proof.target||prior.slot==proof.slot||prior.object==proof.object{return nil,false}}
                   }
                   s.captured[def]=proof
                   if s.capturedOwners[f]==nil{s.capturedOwners[f]=proof}
                   actualTarget=proof.target
                }
                if _,dup:=s.formations[def];dup||!s.scalarArgs(p,f,target,k,i,call,targetFormal,def)||!s.path(p,q,pkg,f,k,call){return nil,false}
                seenOwner[name]=true
                s.formations[def]=typedIRRecoverCopiedInstruction(op);s.incoming[k]=typedIRRecoverCopiedInstruction(i)
                s.targets[target]=append(s.targets[target],actualTarget)
                continue
             }
             if !typedIRRecoverFormalFrame(f){return nil,false}
             arg,ok:=ast.Unparen(call.Args[targetFormal.ordinal]).(*ast.Ident)
             if !ok{return nil,false}
             ref,ok:=b.Graph.Resolve(f.Instance,arg)
             if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin==nil||!typedIRRecoverCurrentLexicalObjectUse(pkg,arg,ref.Origin)||ref.Origin.Pkg()!=pkg.Type||
                ref.Signature==nil||!typedIRRecoverCallable(ref.Signature){return nil,false}
             v:=i.Inputs[targetFormal.ordinal]
             if !typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v)){return nil,false}
             def,ok:=typedIRRecoverFormalUniqueDef(f,v)
             if !ok||def.block!=k.block||def.index>=n||!typedIRRecoverFormalSoleUse(f,v,k){return nil,false}
             op:=typedIRRecoverFormalAt(f,def)
             actual,sig,err:=typedIRWorkerLocalFuncRef(b,f,op)
             if err!=nil||!typedIRRecoverFormalFrame(actual)||actual.Package!=1||actual.Instance!=ref.Instance||
                actual.Symbol!=b.functions[ref.Instance]||sig==nil||!types.Identical(sig,ref.Signature)||
                op.Span!=p.SpanNode(arg)||len(op.Results)!=1||op.Results[0]!=v||f.Values[v].Span!=op.Span||
                !typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v))||len(actual.Params)!=0||len(actual.Results)!=0{return nil,false}
             if _,dup:=s.formations[def];dup||!s.scalarArgs(p,f,target,k,i,call,targetFormal,def)||!s.path(p,q,pkg,f,k,call){return nil,false}
             seenOwner[name]=true
             s.formations[def]=typedIRRecoverCopiedInstruction(op);s.incoming[k]=typedIRRecoverCopiedInstruction(i)
             s.targets[target]=append(s.targets[target],actual)
          }
       }
       if !hasFormal||i.Op!=IRCall||i.Callee==0{continue}
       source:=typedIRRecoverSourceCall(p,f,i,false)
       if source==nil{continue}
       name,ok:=ast.Unparen(source.Fun).(*ast.Ident)
       if !ok||pkg.Info.Uses[name]!=formal.variable{continue}
       if !typedIRRecoverCurrentLexicalObjectUse(pkg,name,formal.variable)||seenFormal[name]||!typedIRRecoverOrdinaryIndirectSource(p,q,f,i)||!typedIRRecoverFormalOrder(k,i)||len(s.calls)+len(s.incoming)>=128||!s.path(p,q,pkg,f,k,source){return nil,false}
       v:=i.Callee;if !typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v)){return nil,false}
       def,ok:=typedIRRecoverFormalUniqueDef(f,v)
       if !ok||def.block!=k.block||def.index>=n||!typedIRRecoverFormalSoleUse(f,v,k){return nil,false}
       op:=typedIRRecoverFormalAt(f,def)
       if op.Op!=IRLoad||len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=v||len(op.Inputs)!=0||
          op.Callee!=0||op.Symbol!=0||op.Instance!=0||op.Closure!=0||op.Span!=p.SpanNode(name)||
          f.Values[v].Span!=op.Span||op.Type!=f.Values[v].Type||!typedIRRecoverCallable(typedIRRecoverFormalValue(p,f,v)){return nil,false}
       place:=op.Places[0];if place==0||int(place)>=len(f.Places)||loadPlaces[place]{return nil,false}
       pl:=f.Places[place]
       if pl.ID!=place||pl.Kind!=IRPlaceSymbol||pl.Symbol!=formal.slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
          len(pl.Field)!=0||pl.Span!=p.SpanNode(name)||!typedIRRecoverSame(p,pl.Type,op.Type){return nil,false}
       seenFormal[name]=true;loadPlaces[place]=true
       s.calls[k]=typedIRRecoverCopiedInstruction(i);s.loads[def]=typedIRRecoverCopiedInstruction(op);s.places[def]=pl
    }}
    if hasFormal{
       for _,pl:=range f.Places[1:]{if pl.Symbol==formal.slot&&!loadPlaces[pl.ID]{return nil,false}}
       for _,block:=range f.Blocks[1:]{for n,i:=range block.Instrs{for _,id:=range i.Places{
          if !loadPlaces[id]{continue}
          k:=typedIRRecoverSite{f,block.ID,n}
          if old,ok:=s.loads[k];!ok||len(old.Places)!=1||old.Places[0]!=id{return nil,false}
       }}}
    }
 }
 for id,obj:=range pkg.Info.Uses{
    switch x:=obj.(type){
    case *types.Func:if wantOwners[x]!=nil&&!seenOwner[id]{return nil,false}
    case *types.Var:if wantedFormal[x]&&!seenFormal[id]{return nil,false}
    }
 }
 for f:=range s.owners{
    if len(s.targets[f])==0{return nil,false}
    called:=false;for site:=range s.calls{if site.owner==f{called=true}}
    if !called{return nil,false}
 }
 if len(s.ordinaryLiterals)!=0{
    if len(s.ordinaryLiterals)!=1||len(s.captured)!=0||len(s.owners)!=1||len(s.calls)!=1||len(s.incoming)!=1||len(s.formations)!=1{return nil,false}
    for _,proof:=range s.ordinaryLiterals{
       if proof==nil||len(s.targets[proof.helper])!=1||s.targets[proof.helper][0]!=proof.target{return nil,false}
       for site:=range s.calls{if site.owner!=proof.helper{return nil,false}}
    }
 }
 if len(s.captured)>1||len(s.captured)==1&&p.Function(p.Entry)!=nil&&len(p.Function(p.Entry).CapturedCells)>1{
    if !s.completeMultiCapturedOwner(p,q){return nil,false}
 }else if len(s.captured)!=0{
    if len(s.captured)!=1||len(s.capturedOwners)!=1||len(s.owners)!=1||
       len(s.calls)!=1||len(s.incoming)!=1||len(s.formations)!=1{return nil,false}
    for _,proof:=range s.captured{
       if proof==nil||len(s.targets[proof.helper])!=1||s.targets[proof.helper][0]!=proof.target{return nil,false}
       for site:=range s.calls{if site.owner!=proof.helper{return nil,false}}
    }
 }
 return s,true
}

// Rejoin complete current source and physical transfer, not just the
// signature of the current call instruction.
func(s *typedIRRecoverFormalPlan) current(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if s==nil||s.program!=p||q==nil||s.bindings!=q.familyBindings{return false}
 var actual *typedIRRecoverFormalPlan;var ok bool
 if s.mixedAssigned!=nil{partition,yes:=typedIRRecoverMixedPartition(p,q,nil);if !yes||partition==nil{return false};actual,ok=partition.formal,true}else{actual,ok=prepareTypedIRRecoverFormalWithCaptured(p,q,s.captured!=nil)}
 return ok&&actual!=nil&&reflect.DeepEqual(s.mixedAssigned,actual.mixedAssigned)&&reflect.DeepEqual(s.ordinaryLiterals,actual.ordinaryLiterals)&&reflect.DeepEqual(s.captured,actual.captured)&&reflect.DeepEqual(s.capturedOwners,actual.capturedOwners)&&reflect.DeepEqual(s.owners,actual.owners)&&reflect.DeepEqual(s.calls,actual.calls)&&
    reflect.DeepEqual(s.formations,actual.formations)&&reflect.DeepEqual(s.incoming,actual.incoming)&&
    reflect.DeepEqual(s.loads,actual.loads)&&reflect.DeepEqual(s.samples,actual.samples)&&reflect.DeepEqual(s.targets,actual.targets)&&reflect.DeepEqual(s.places,actual.places)&&reflect.DeepEqual(s.cfg,actual.cfg)&&
    reflect.DeepEqual(s.params,actual.params)&&reflect.DeepEqual(s.effects,actual.effects)&&reflect.DeepEqual(s.effectPlaces,actual.effectPlaces)
}
