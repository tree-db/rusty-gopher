package compiler

// Private prospective physical plan for actual ordinary flag.Usage
// storage. The caller MUST first rejoin V's original checker-time Var
// receipt and direct PrintDefaults Func receipt. This file itself has
// no loader hook, ownership/admission or emitter integration.
import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

type flagUsageCheckedOriginal struct{
 source *Package
 canonical *types.Package
 variable *types.Var
 assignment *ast.AssignStmt
 lhs *ast.SelectorExpr
 rhs *ast.Ident
 target *types.Func
 allowed []*ast.Ident // exact canonical Var source occurrence roster; provenance only
 calls []*ast.CallExpr // complete original canonical Var invocation roster
 defaults []flagCommandSourceSite // exact separately checked direct canonical Func sites
}
type flagUsagePhysicalSite struct{
 frame *IRFunction
 at typedIRStaticCallablePosition
 instruction IRInstr
 place IRPlace
}
type flagUsagePhysicalCall struct{
 original *ast.CallExpr
 load,invoke flagUsagePhysicalSite
}
type flagUsagePhysicalPlan struct{
 original flagUsageCheckedOriginal
 entry,target *IRFunction
 ref,store flagUsagePhysicalSite
 calls []flagUsagePhysicalCall
 defaults []flagCommandSourceSite
}

func flagUsageExactSignature(t types.Type)bool{
 if !flagCommandTypePresent(t){return false}
 s:=typedIRStockCallableSignature(t)
 return irStdSignature(s,false,nil,nil)
}
func flagUsagePhysicalPlace(p *IRProgram,f *IRFunction,id IRPlaceID,v *types.Var)(IRPlace,bool){
 if p==nil||f==nil||v==nil||id==0||int(id)>=len(f.Places){return IRPlace{},false}
 q:=f.Places[id]
 if q.ID!=id||q.Kind!=IRPlaceSymbol||q.Symbol==0||int(q.Symbol)>=len(p.Symbols)||
  q.Parent!=0||q.Base!=0||q.Index!=0||len(q.Field)!=0{return IRPlace{},false}
 row:=p.Symbols[q.Symbol]
 if row.ID!=q.Symbol||row.Object!=v||!row.External||!row.Global||row.Kind!=IRSymbolVar||
  !flagUsageExactSignature(typedIRMethodSiteType(p,q.Type))||!flagUsageExactSignature(typedIRMethodSiteType(p,row.Type))||
  !types.Identical(typedIRMethodSiteType(p,q.Type),v.Type())||!types.Identical(typedIRMethodSiteType(p,row.Type),v.Type()){return IRPlace{},false}
 return q,true
}
func flagUsageValueType(p *IRProgram,f *IRFunction,id IRValueID,canonical types.Type)bool{
 if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return false}
 v:=typedIRMethodSiteType(p,f.Values[id].Type)
 return flagUsageExactSignature(v)&&flagCommandTypePresent(canonical)&&types.Identical(v,canonical)
}
func flagUsageSite(f *IRFunction,block IRBlockID,index int,i IRInstr,place IRPlace)flagUsagePhysicalSite{
 return flagUsagePhysicalSite{frame:f,at:typedIRStaticCallablePosition{block:block,index:index},instruction:typedIRRecoverCopiedInstruction(i),place:place}
}

// Count the actual physical uses and producers of a sampled callable,
// including terminator operands. A Usage callable may not escape.
func flagUsageValueCensus(f *IRFunction,id IRValueID)(producers,users int){
 if f==nil||id==0{return 0,0}
 for _,p:=range f.Places[1:]{if p.Base==id{users++};if p.Index==id{users++}}
 for _,block:=range f.Blocks[1:]{
  for _,v:=range block.Term.Inputs{if v==id{users++}}
  for _,i:=range block.Instrs{
   for _,v:=range i.Results{if v==id{producers++}}
   for _,v:=range i.Inputs{if v==id{users++}}
   if i.Callee==id{users++}
   for _,op:=range i.SelectCases{if op.Channel==id{users++};if op.Send==id{users++}}
  }
 }
 return
}

func prepareFlagUsagePhysicalPlan(p *IRProgram,b *typedIRInstanceBindings,entry *IRFunction,parse flagCommandSourceSite,o flagUsageCheckedOriginal)(result *flagUsagePhysicalPlan,err error){
 bad:=func(detail string)(*flagUsagePhysicalPlan,error){return nil,fmt.Errorf("unproved actual ordinary flag Usage callback physical owner: %s",detail)}
 defer func(){if recover()!=nil{result,err=bad("invalid copied graph/source object")}}()
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||entry==nil||entry.Symbol!=p.Entry||parse.frame!=entry||
  o.source==nil||o.source.Info==nil||o.source.Type==nil||p.SourcePackage(entry.Package)!=o.source||
  o.canonical==nil||o.variable==nil||o.variable!=o.canonical.Scope().Lookup("Usage")||o.variable.Pkg()!=o.canonical||
  !flagUsageExactSignature(o.variable.Type())||o.assignment==nil||o.lhs==nil||o.rhs==nil||o.target==nil||
  o.target.Pkg()!=o.source.Type||!flagUsageExactSignature(o.target.Type())||
  o.assignment.Tok!=token.ASSIGN||o.source.Info.Uses[o.lhs.Sel]!=o.variable||o.source.Info.Uses[o.rhs]!=o.target||
  len(o.assignment.Lhs)!=1||len(o.assignment.Rhs)!=1||ast.Unparen(o.assignment.Lhs[0])!=o.lhs||ast.Unparen(o.assignment.Rhs[0])!=o.rhs{return bad("actual checked Usage assignment owner")}
 q:=&flagUsagePhysicalPlan{original:o,entry:entry,defaults:append([]flagCommandSourceSite(nil),o.defaults...)}
 byLoad:=map[IRSpan]*ast.CallExpr{};byCall:=map[IRSpan]*ast.CallExpr{}
 for _,call:=range o.calls{
  if call==nil||len(call.Args)!=0||call.Ellipsis.IsValid(){return bad("actual original no-argument Usage invocation")}
  sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
  if !ok||o.source.Info.Uses[sel.Sel]!=o.variable{return bad("actual original Usage invocation variable")}
  l,c:=p.SpanNode(sel),p.SpanNode(call)
  if byLoad[l]!=nil||byCall[c]!=nil{return bad("duplicate original Usage occurrence")}
  byLoad[l]=call;byCall[c]=call
 }
 loads:=map[*ast.CallExpr]flagUsagePhysicalSite{};calls:=map[*ast.CallExpr]flagUsagePhysicalSite{}
 placeUses:=map[*IRFunction]map[IRPlaceID]int{}
 for _,f:=range p.Functions{
  if f==nil{return bad("actual generated frame")}
  for _,place:=range f.Places[1:]{
   if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=o.variable{continue}
   if _,ok:=flagUsagePhysicalPlace(p,f,place.ID,o.variable);!ok{return bad("different actual canonical Usage place")}
   if placeUses[f]==nil{placeUses[f]=map[IRPlaceID]int{}}
   placeUses[f][place.ID]=0
  }
  for _,place:=range f.Places[1:]{if _,ok:=placeUses[f][place.Parent];ok{return bad("projected Usage variable place")}}
  for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
   if i.Op==IRFuncRef&&i.Span==p.SpanNode(o.rhs)&&f==entry{
    if q.ref.frame!=nil{return bad("duplicate Usage RHS physical callable")}
    ref,ok:=b.Graph.Resolve(entry.Instance,o.rhs)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=o.target||ref.Instance!=i.Instance||!flagUsageExactSignature(ref.Signature){return bad("different actual generated Usage callback reference")}
    target,_,ok:=typedIRWorkerLocalGeneratedTarget(b,i,o.target)
    if !ok||target.Receiver!=0||target.Package!=entry.Package||!typedIRWorkerLocalResult(p,entry,i,ref.Signature)||
      !types.Identical(ref.Signature,o.variable.Type())||
      !reflect.DeepEqual(i,IRInstr{Op:IRFuncRef,Results:i.Results,Type:i.Type,Symbol:i.Symbol,Instance:i.Instance,Span:i.Span}){return bad("different exact physical Usage RHS")}
    q.target=target;q.ref=flagUsageSite(f,block.ID,index,i,IRPlace{})
   }
   for _,id:=range i.Places{
    if _,ok:=placeUses[f][id];!ok{continue}
    placeUses[f][id]++
    place,ok:=flagUsagePhysicalPlace(p,f,id,o.variable)
    if !ok||f!=entry||len(i.Places)!=1{return bad("Usage place escapes entry or has noncanonical physical operation")}
    at:=flagUsageSite(f,block.ID,index,i,place)
    switch i.Op{
    case IRStore:
     if q.store.frame!=nil||i.Span!=p.SpanNode(o.assignment)||block.ID!=entry.Entry||len(i.Inputs)!=1||!flagUsageValueType(p,f,i.Inputs[0],o.variable.Type())||
       !reflect.DeepEqual(i,IRInstr{Op:IRStore,Inputs:i.Inputs,Places:i.Places,Type:i.Type,Span:i.Span}){return bad("different actual single entry Usage store")}
     q.store=at
    case IRLoad:
     call:=byLoad[i.Span]
     if call==nil||loads[call].frame!=nil||len(i.Results)!=1||!flagUsageValueType(p,f,i.Results[0],o.variable.Type())||
       !reflect.DeepEqual(i,IRInstr{Op:IRLoad,Results:i.Results,Places:i.Places,Type:i.Type,Span:i.Span}){return bad("different actual Usage load or retained variable")}
     loads[call]=at
    default:return bad("additional actual Usage storage or place effect")
    }
   }
   if call:=byCall[i.Span];call!=nil&&f==entry&&i.Op==IRCall{
    if calls[call].frame!=nil||i.Symbol!=0||i.Callee==0||len(i.Inputs)!=0||len(i.Results)!=0||
     !reflect.DeepEqual(i,IRInstr{Op:IRCall,Callee:i.Callee,Type:i.Type,Span:i.Span}){return bad("different actual indirect Usage call")}
    calls[call]=flagUsageSite(f,block.ID,index,i,IRPlace{})
   }
  }}
 }
 if q.ref.frame==nil||q.store.frame==nil||q.target==nil||len(loads)!=len(o.calls)||len(calls)!=len(o.calls)||
  len(q.ref.instruction.Results)!=1||q.store.instruction.Inputs[0]!=q.ref.instruction.Results[0]||
  !typedIRStaticCallableDominates(entry,q.ref.at,q.store.at)||
  !typedIRStaticCallableDominates(entry,q.store.at,typedIRStaticCallablePosition{block:parse.block,index:parse.index}){return bad("missing actual Usage callback assignment before Parse")}
 if n,k:=flagUsageValueCensus(entry,q.ref.instruction.Results[0]);n!=1||k!=1{return bad("sampled Usage callable escapes sole store")}
 for f,places:=range placeUses{for _,count:=range places{if f!=entry||count!=1{return bad("different complete physical Usage place roster")}}}
 for _,call:=range o.calls{
  l,c:=loads[call],calls[call]
  if l.frame!=entry||c.frame!=entry||c.instruction.Callee!=l.instruction.Results[0]||
    !typedIRStaticCallableDominates(entry,q.store.at,l.at)||!typedIRStaticCallableDominates(entry,l.at,c.at){return bad("different dominating Usage load/indirect call")}
  if n,k:=flagUsageValueCensus(entry,l.instruction.Results[0]);n!=1||k!=1{return bad("sampled Usage loaded callable escapes sole call")}
  q.calls=append(q.calls,flagUsagePhysicalCall{original:call,load:l,invoke:c})
 }
 for _,site:=range q.defaults{if site.frame!=q.target||site.original.origin==nil||site.original.origin!=o.canonical.Scope().Lookup("PrintDefaults")||
  !flagCommandPhysicalCall(p,b,site.original,site.frame,site.block,site.index,site.instruction,nil,nil){return bad("different actual canonical PrintDefaults callback site")}}
 return q,nil
}
