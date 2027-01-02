package compiler

// Unsealed source proof only. This is not a stock provider or emitter.
// Inputs must already have actual canonical checked source and physical
// log call identity; this function proves the deterministic header fact
// on the actual lowered entry CFG, rather than a fixed call sequence.

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

type typedIRLogSourceOperation struct{
 source typedIRStockOriginalCall
 frame *IRFunction
 block IRBlockID
 index int
 instruction IRInstr
 name string
}
type typedIRLogSourcePlan struct{
 self *typedIRLogSourcePlan
 p *IRProgram
 b *typedIRInstanceBindings
 source *Package
 canonical *types.Package
 original *typedIRStockOriginalCalls
 entry *IRFunction
 operations []typedIRLogSourceOperation
 selectors []typedIRStockOriginalSelector
 selected typedIRLogSelectedSource
 mixed *typedIRMixedFlagLogNomination
}
func typedIRLogOriginalSelectors()[]typedIRStockOriginalSelector{
 return []typedIRStockOriginalSelector{{"log","SetFlags"},{"log","SetPrefix"},{"log","Printf"},{"log","Fatalf"}}
}
func typedIRLogExactPhysical(p *IRProgram,b *typedIRInstanceBindings,entry *IRFunction,row typedIRStockOriginalCall,op IRInstr,block IRBlockID,index int)bool{
 if p==nil||b==nil||entry==nil||row.call==nil||row.origin==nil||op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=row.origin||
  op.Span!=p.SpanNode(row.call)||checkTypedIRStockExternalInstance(p,b,op)!=nil||len(op.Results)!=0||
  !reflect.DeepEqual(op,IRInstr{Op:IRCall,Type:op.Type,Span:op.Span,Symbol:op.Symbol,Instance:op.Instance,Inputs:op.Inputs}){return false}
 sig,ok:=row.origin.Type().(*types.Signature)
 if !ok||sig==nil||sig.Recv()!=nil||sig.Results().Len()!=0||len(op.Inputs)!=sig.Params().Len()||row.call.Ellipsis.IsValid()||
  op.Type==0||int(op.Type)>=len(p.Types)||!typedIRStockOriginalPresent(p.Types[op.Type].Go)||!types.Identical(p.Types[op.Type].Go,sig){return false}
 ref,ok:=b.Graph.Resolve(entry.Instance,row.call.Fun)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=row.origin||ref.Instance!=op.Instance{return false}
 if checked,parent:=typedIRMethodSiteSourceOwner(b,entry,row.call);checked==nil||parent==nil||checked!=p.SourcePackage(entry.Package){return false}
 for j,id:=range op.Inputs{
  if id==0||int(id)>=len(entry.Values)||entry.Values[id].ID!=id||entry.Values[id].Type==0||int(entry.Values[id].Type)>=len(p.Types)||
   !typedIRStockOriginalPresent(p.Types[entry.Values[id].Type].Go)||!types.Identical(p.Types[entry.Values[id].Type].Go,sig.Params().At(j).Type()){return false}
 }
 if block==0||int(block)>=len(entry.Blocks)||entry.Blocks[block].ID!=block||index<0||index>=len(entry.Blocks[block].Instrs)||!reflect.DeepEqual(entry.Blocks[block].Instrs[index],op){return false}
 return true
}

// The old constant proof is independent of flag operation semantics;
// it rejoins the actual original expression, contextual conversion,
// checked constant and unique sampled physical producer. Reuse that
// ordinary scalar proof for a deterministic header setter.
func typedIRLogSetterConstant(p *IRProgram,source *Package,site typedIRLogSourceOperation,want types.Type)(constant.Value,bool){
 call:=site.source.call;op:=site.instruction
 if p==nil||source==nil||source.Info==nil||call==nil||len(call.Args)!=1||len(op.Inputs)!=1{return nil,false}
 expr:=ast.Unparen(call.Args[0]);tv,ok:=source.Info.Types[expr]
 if !ok||tv.Value==nil||!typedIRStockOriginalPresent(tv.Type)||!typedIRFlagBoolConstant(p,site.frame,site.block,site.index,op.Inputs[0],expr,tv.Type,tv.Value,want,op.Span){return nil,false}
 return tv.Value,true
}

type typedIRLogHeaderState uint8
const (
 typedIRLogUnreachable typedIRLogHeaderState=iota
 typedIRLogDeterministic
 typedIRLogUnproved
)
func typedIRLogHeaderJoin(a,b typedIRLogHeaderState)typedIRLogHeaderState{
 if a==typedIRLogUnreachable{return b};if b==typedIRLogUnreachable{return a}
 if a==typedIRLogDeterministic&&b==typedIRLogDeterministic{return typedIRLogDeterministic}
 return typedIRLogUnproved
}
func typedIRLogDeterministicHeader(p *IRProgram,source *Package,frame *IRFunction,ops []typedIRLogSourceOperation)error{
 bad:=func(detail string)error{return fmt.Errorf("unproved deterministic ordinary logger header: %s",detail)}
 if p==nil||source==nil||frame==nil||frame.Entry==0||int(frame.Entry)>=len(frame.Blocks){return bad("actual frame")}
 at:=map[IRBlockID]map[int]typedIRLogSourceOperation{}
 // Keep the actual source and physical setter check separate from the
 // CFG analysis. All initially admitted flags settings are known zero;
 // other values may be a future broader deterministic family.
 for _,site:=range ops{
  if site.frame!=frame||site.block==0||int(site.block)>=len(frame.Blocks)||site.index<0||site.index>=len(frame.Blocks[site.block].Instrs)||
    !reflect.DeepEqual(frame.Blocks[site.block].Instrs[site.index],site.instruction){return bad("different actual operation site")}
  if at[site.block]==nil{at[site.block]=map[int]typedIRLogSourceOperation{}}
  if _,duplicate:=at[site.block][site.index];duplicate{return bad("duplicate actual operation site")}
  at[site.block][site.index]=site
  switch site.name{
  case "SetFlags":
   v,ok:=typedIRLogSetterConstant(p,source,site,types.Typ[types.Int])
   if !ok||v.Kind()!=constant.Int||!constant.Compare(v,token.EQL,constant.MakeInt64(0)){return bad("actual SetFlags is outside checked deterministic zero-header scope")}
  case "SetPrefix":
   v,ok:=typedIRLogSetterConstant(p,source,site,types.Typ[types.String]);if !ok||v.Kind()!=constant.String{return bad("actual sampled SetPrefix constant")}
  case "Printf","Fatalf":
   // The separately admitted formatter source/physical plan owns the
   // actual variadic operands, not this header-state analysis.
  default:return bad("unclassified actual log operation")
  }
 }
 for j,block:=range frame.Blocks[1:]{
  if block.ID!=IRBlockID(j+1){return bad("actual block identity")}
  for _,next:=range block.Term.Targets{if next==0||int(next)>=len(frame.Blocks)||frame.Blocks[next].ID!=next{return bad("actual control-flow target")}}
 }
 state:=make([]typedIRLogHeaderState,len(frame.Blocks));state[frame.Entry]=typedIRLogUnproved
 transfer:=func(block IRBlock,state typedIRLogHeaderState,check bool)(typedIRLogHeaderState,error){
  if state==typedIRLogUnreachable{return state,nil}
  for j:=range block.Instrs{
   site,ok:=at[block.ID][j];if !ok{continue}
   switch site.name{
   case "SetFlags":state=typedIRLogDeterministic
   case "Printf","Fatalf":if check&&state!=typedIRLogDeterministic{return state,bad("actual formatted log write before deterministic flag state")}
   }
  }
  return state,nil
 }
 // Monotone three-state finite lattice. A block can gain at most two
 // facts; no source-based branch feasibility or loop bound is assumed.
 for changed:=true;changed;{
  changed=false
  for _,block:=range frame.Blocks[1:]{
   out,e:=transfer(block,state[block.ID],false);if e!=nil{return e}
   for _,next:=range block.Term.Targets{
    joined:=typedIRLogHeaderJoin(state[next],out)
    if joined!=state[next]{state[next]=joined;changed=true}
   }
  }
 }
 for _,block:=range frame.Blocks[1:]{
  if _,e:=transfer(block,state[block.ID],true);e!=nil{return e}
  if state[block.ID]==typedIRLogUnreachable&&len(at[block.ID])!=0{return bad("actual logger operation in unproved unreachable frame geometry")}
 }
 return nil
}


// Private prospective source/physical nomination only. The common eager
// loader roster must already contain the four log selectors and return
// this exact receipt; this function cannot create any operation grant.

// Source-only reusable scalar format/pack receipt. This verifies original
// checked constant operands and their actual physical pack geometry; no
// formatter provider, callback rendering, or output authority is created.
func typedIRLogCheckedScalarFormatPack(p *IRProgram, source *Package, site typedIRLogSourceOperation) error {
 bad:=func(detail string)error{return fmt.Errorf("unproved ordinary selected logger scalar formatting source: %s",detail)}
 if p==nil||source==nil||source.Info==nil||site.frame==nil||site.source.call==nil||len(site.source.call.Args)<2||len(site.instruction.Inputs)!=2{return bad("actual original format and variadic arguments")}
 f:=site.frame;call:=site.source.call
 format:=ast.Unparen(call.Args[0]);tv,ok:=source.Info.Types[format]
 if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String||!typedIRStockOriginalPresent(tv.Type)||!typedIRFlagBoolConstant(p,f,site.block,site.index,site.instruction.Inputs[0],format,tv.Type,tv.Value,types.Typ[types.String],site.instruction.Span){return bad("actual sampled original constant format")}
 defs:=map[IRValueID]struct{op IRInstr; block IRBlockID; index int}{}
 uses:=map[IRValueID]int{}
 add:=func(v IRValueID){if v!=0{uses[v]++}}
 for _,block:=range f.Blocks[1:]{
  for j,i:=range block.Instrs{
   for _,res:=range i.Results{if res==0||defs[res].block!=0{return bad("actual unique physical operand producers")};defs[res]=struct{op IRInstr;block IRBlockID;index int}{i,block.ID,j}}
   for _,v:=range i.Inputs{add(v)};add(i.Callee)
   for _,s:=range i.SelectCases{add(s.Channel);add(s.Send)}
  }
  for _,v:=range block.Term.Inputs{add(v)}
 }
 for _,place:=range f.Places[1:]{add(place.Base);add(place.Index)}
 anyType:=types.Universe.Lookup("any").Type()
 packID:=site.instruction.Inputs[1];pack:=defs[packID]
 if pack.block!=site.block||pack.index>=site.index||uses[packID]!=1||pack.op.Op!=IRComposite||len(pack.op.Results)!=1||pack.op.Results[0]!=packID||
   !typedIRFlagBoolValueType(p,f,packID,types.NewSlice(anyType))||len(pack.op.Inputs)!=len(call.Args)-1||pack.op.Index!=len(pack.op.Inputs)||len(pack.op.CompositeKeys)!=len(pack.op.Inputs){return bad("actual single-consumer checked variadic composite")}
 for j,id:=range pack.op.Inputs{
  if len(pack.op.CompositeKeys[j])!=1||pack.op.CompositeKeys[j][0]!=j{return bad("actual original ordered argument pack")}
  box:=defs[id];expr:=ast.Unparen(call.Args[j+1]);v,present:=source.Info.Types[expr]
  if box.block!=site.block||box.index>=pack.index||uses[id]!=1||box.op.Op!=IRBox||len(box.op.Inputs)!=1||len(box.op.Results)!=1||box.op.Results[0]!=id||!typedIRFlagBoolValueType(p,f,id,anyType)||!present||v.Value==nil||!typedIRStockOriginalPresent(v.Type){return bad("actual checked single-consumer scalar box")}
  want:=types.Default(v.Type)
  basic,ok:=want.(*types.Basic)
  if !ok||basic.Info()&(types.IsInteger|types.IsFloat|types.IsBoolean|types.IsString)==0{return bad("actual constant scalar family only")}
  if !typedIRFlagBoolConstant(p,f,site.block,box.index,box.op.Inputs[0],expr,v.Type,v.Value,want,site.instruction.Span){return bad("actual source scalar and physical boxed operand")}
 }
 return nil
}

func prepareTypedIRLogSourcePlan(p *IRProgram,b *typedIRInstanceBindings,original *typedIRStockOriginalCalls,expected []typedIRStockOriginalSelector)(*typedIRLogSourcePlan,error){
 return prepareTypedIRLogSourcePlanWithMixed(p,b,original,expected,nil)
}
func prepareTypedIRLogSourcePlanWithMixed(p *IRProgram,b *typedIRInstanceBindings,original *typedIRStockOriginalCalls,expected []typedIRStockOriginalSelector,mixed *typedIRMixedFlagLogNomination)(result *typedIRLogSourcePlan,err error){
 bad:=func(detail string)(*typedIRLogSourcePlan,error){return nil,fmt.Errorf("unproved actual ordinary canonical log source/IR: %s",detail)}
 defer func(){if recover()!=nil{result,err=bad("invalid copied source/physical object")}}()
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||p.StockProfile==nil||!typedIRMathPureOrdinaryCommand(p,p.StockProfile)||!typedIRProcessExitOrdinary(p)||typedIRHasGoSource(p)||
  !reflect.DeepEqual(expected,typedIRStockOriginalSelectors()){return bad("actual ordinary source profile")}
 if p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||
  p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||!p.StockPaths["log"]||p.StockPaths["log/slog"]{return bad("actual ordinary deterministic logger profile")}
 for _,want:=range typedIRLogOriginalSelectors(){count:=0;for _,x:=range expected{if x==want{count++}};if count!=1{return bad("complete common logger original selector roster")}}
 entry:=p.Function(p.Entry);if entry==nil||entry.InitOwner||entry.Closure!=0||entry.Receiver!=0||entry.Decl==nil||entry.Body!=entry.Decl.Body||!flagCommandEntryOnce(entry){return bad("actual ordinary entry frame")}
 if e:=flagCommandRejectRepeatedEntry(p,b,entry);e!=nil{return bad("actual unique generated entry ownership: "+e.Error())}
 source:=p.SourcePackage(entry.Package)
 if source==nil||source.Type==nil||source.Info==nil||original==nil||original!=source.typedIRStockOriginalCalls||!original.matches(source,source.Type,expected){return bad("actual original checked source owner")}
 var canonical *types.Package
 for _,dep:=range source.Type.Imports(){if dep==nil{return bad("actual direct source dependency")};if dep.Path()=="log"{if canonical!=nil{return bad("duplicate canonical log source owner")};canonical=dep}}
 if canonical==nil||!canonical.Complete()||!p.StockPaths[canonical.Path()]||p.packageIDs[canonical]!=0{return bad("actual direct canonical log source owner")}
 if mixed!=nil&&(!mixed.matches(p,b)||mixed.source!=source||mixed.entry!=entry||mixed.log!=canonical){return bad("actual same mixed source nomination")}
 selected,e:=prepareTypedIRLogSelectedSource(p,canonical);if e!=nil{return nil,e}
 plan:=&typedIRLogSourcePlan{p:p,b:b,source:source,canonical:canonical,original:original,entry:entry,selected:selected,mixed:mixed,selectors:append([]typedIRStockOriginalSelector(nil),expected...)};plan.self=plan
 stringType:=types.Typ[types.String];intType:=types.Typ[types.Int];anySlice:=types.NewSlice(types.Universe.Lookup("any").Type())
 params:=map[string][]types.Type{"SetFlags":{intType},"SetPrefix":{stringType},"Printf":{stringType,anySlice},"Fatalf":{stringType,anySlice}}
 functions:=map[string]*types.Func{}
 for name,typesIn:=range params{
  fn,ok:=canonical.Scope().Lookup(name).(*types.Func)
  if !ok||fn==nil||fn.Pkg()!=canonical||fn.Origin()!=fn||!irStdSignature(typedIRStockCallableSignature(fn.Type()),name=="Printf"||name=="Fatalf",typesIn,nil){return bad("actual canonical log callable signature "+name)}
  functions[name]=fn
 }
 calls:=map[IRSpan]typedIRStockOriginalCall{};allowed:=map[*ast.Ident]bool{}
 for _,row:=range original.calls{
  if row.origin==nil||row.origin.Pkg()!=canonical{continue}
  if row.call==nil||row.file==nil||row.owner!=entry.Decl||functions[row.origin.Name()]!=row.origin||row.call.Ellipsis.IsValid(){return bad("actual checked entry logger call")}
  sel,ok:=ast.Unparen(row.call.Fun).(*ast.SelectorExpr)
  if !ok||sel==nil||source.Info.Uses[sel.Sel]!=row.origin||source.Info.Selections[sel]!=nil||row.qualifierObject==nil||row.qualifierObject.Imported()!=canonical{return bad("actual original direct log source qualifier")}
  parent:=flagCommandDirectParent(parentNodes(row.file),row.call);stmt,ok:=parent.(*ast.ExprStmt)
  if !ok||ast.Unparen(stmt.X)!=row.call{return bad("actual discarded logger call source statement")}
  span:=p.SpanNode(row.call)
  if calls[span].call!=nil||allowed[sel.Sel]{return bad("duplicate actual log source call")}
  calls[span]=row;allowed[sel.Sel]=true
 }
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||p.SourcePackage(pkg.ID)!=pkg.Source{return bad("complete actual checked source packages")}
  for _,dep:=range pkg.Source.Type.Imports(){if dep==nil||dep.Path()=="log"&&(pkg.Source!=source||dep!=canonical){return bad("different direct log source import owner")}}
  for id,obj:=range pkg.Source.Info.Uses{if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="log"&&(pkg.Source!=source||obj.Pkg()!=canonical||!allowed[id]){return bad("additional actual log source observation or escaped callable")}}
 }
 seen:=map[IRSpan]bool{};writers:=0
 for _,frame:=range p.Functions{
  if frame==nil{return bad("actual generated source frame")}
  for _,block:=range frame.Blocks[1:]{for index,op:=range block.Instrs{
   if op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
   obj:=p.Symbols[op.Symbol].Object
   if obj==nil||obj.Pkg()!=canonical{continue}
   row:=calls[op.Span]
   if frame!=entry||row.call==nil||row.origin!=obj||seen[op.Span]||!typedIRLogExactPhysical(p,b,entry,row,op,block.ID,index){return bad("actual direct checked log physical operation")}
   seen[op.Span]=true
   site:=typedIRLogSourceOperation{source:row,frame:frame,block:block.ID,index:index,instruction:typedIRRecoverCopiedInstruction(op),name:row.origin.Name()}
   if site.name=="Printf"||site.name=="Fatalf"{
    if mixed==nil{if e=typedIRLogCheckedScalarFormatPack(p,source,site);e!=nil{return nil,e}}else{
     count:=0
     for _,actual:=range mixed.logSites{if actual.frame==site.frame&&actual.block==site.block&&actual.index==site.index&&actual.source==row.call&&reflect.DeepEqual(actual.instruction,site.instruction){count++}}
     if count!=1{return bad("actual paired logger physical format receipt")}
    }
    writers++
   }
   plan.operations=append(plan.operations,site)
  }}
 }
 if len(seen)!=len(calls)||len(calls)==0||writers==0{return bad("complete actual logger source and physical operation roster")}
 if e=typedIRLogDeterministicHeader(p,source,entry,plan.operations);e!=nil{return nil,e}
 return plan,nil
}
func (p *typedIRLogSourcePlan) revalidateSource()error{
 if p==nil||p.self!=p{return fmt.Errorf("missing actual logger source nomination")}
 fresh,e:=prepareTypedIRLogSourcePlanWithMixed(p.p,p.b,p.original,p.selectors,p.mixed);if e!=nil{return e}
 if fresh==nil||fresh.p!=p.p||fresh.b!=p.b||fresh.source!=p.source||fresh.canonical!=p.canonical||fresh.original!=p.original||fresh.entry!=p.entry||fresh.mixed!=p.mixed||
  !reflect.DeepEqual(fresh.selectors,p.selectors)||!reflect.DeepEqual(fresh.operations,p.operations)||fresh.selected.log!=p.selected.log||fresh.selected.internal!=p.selected.internal||
  !reflect.DeepEqual(fresh.selected.imports,p.selected.imports)||!fresh.selected.inventory.same(p.selected.inventory)||!fresh.selected.internalInventory.same(p.selected.internalInventory){return fmt.Errorf("different rejoined actual ordinary log source nomination")}
 return nil
}
