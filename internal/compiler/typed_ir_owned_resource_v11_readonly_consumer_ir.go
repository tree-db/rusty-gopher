package compiler

// Reached readonly byte-consumer theorem. This intentionally narrow first IR
// profile requires actual parameter len + scalar range observations and an
// independently allocated local byte output. No arbitrary borrowed byte input,
// mutation/escape, callable effect, pointer identity, cap or callback grant.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "reflect"
)

func typedIROwnedArchivedViewValueUses(f *IRFunction,v IRValueID) ([]typedIRManualResourceLocation,[]IRBlockID,error){
 if f==nil||v==0||int(v)>=len(f.Values){return nil,nil,fmt.Errorf("invalid checked view SSA value")}
 for _,pl:=range f.Places[1:]{if pl.Base==v||pl.Index==v{return nil,nil,fmt.Errorf("view escapes through a projected place")}}
 var instrs []typedIRManualResourceLocation
 var terms []IRBlockID
 for _,block:=range f.Blocks[1:]{
  for j,op:=range block.Instrs{
   if op.Callee==v{return nil,nil,fmt.Errorf("view escapes through callable")}
   for _,c:=range op.SelectCases{if c.Channel==v||c.Send==v{return nil,nil,fmt.Errorf("view escapes through select")}}
   for _,input:=range op.Inputs{if input==v{instrs=append(instrs,typedIRManualResourceLocation{f,block.ID,j})}}
  }
  for _,input:=range block.Term.Inputs{if input==v{terms=append(terms,block.ID)}}
 }
 return instrs,terms,nil
}
func typedIROwnedArchivedViewOneUse(f *IRFunction,v IRValueID,loc typedIRManualResourceLocation)bool{
 a,b,e:=typedIROwnedArchivedViewValueUses(f,v)
 return e==nil&&len(a)==1&&a[0]==loc&&len(b)==0
}

func typedIROwnedReadonlyByteConsumerIRFor(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,origin *types.Func,param *types.Var,source *typedIROwnedReadonlyByteConsumerSource)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved actual readonly byte consumer IR: %s",reason)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||origin==nil||param==nil||source==nil||source.origin!=origin||source.Parameter!=param||f.ManualAdapter!=0||f.InitOwner||f.Closure!=0||
 len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)!=1||len(f.Results)!=1{return fail("exact ordinary generated callable/parameter identity")}
 // The disposable entry CFG has fresh IR custody and intentionally no
 // archiveSource. Re-derive the source theorem on its actual original
 // checked graph program, not on scratch optional manual eligibility.
 sourceProgram:=p
 if q:=b.Graph;q.selectedSourceProgram!=nil&&q.selectedSourceProgram!=p{
  original:=q.selectedSourceProgram
  entryScope:=q.archiveCutObservation!=nil&&q.archiveCutObservation.program==original&&q.archiveCutObservation.entryOnly&&
   q.manualPlan==nil&&q.expanded==len(q.instances)&&p.archiveSource==nil&&p.Compiler==original.Compiler
  combinedScope:=!entryScope&&typedIROwnedArchivedCombinedIRScope(p,b,original)
  if (!entryScope&&!combinedScope)||p.Compiler!=original.Compiler||
   f.File==0||int(f.File)>=len(p.Files)||int(f.File)>=len(original.Files)||
   p.Files[f.File].AST!=original.Files[f.File].AST||p.Files[f.File].Path!=original.Files[f.File].Path||
   !reflect.DeepEqual(p.Files[f.File].Source,original.Files[f.File].Source)||
   p.SourcePackage(f.Package)!=original.SourcePackage(f.Package){
   return fail("different disposable consumer checked source custody")
  }
  sourceProgram=original
 }
 checked,e:=typedIROwnedReadonlyByteConsumerSourceFor(sourceProgram,origin);if e!=nil{return e}
 if !reflect.DeepEqual(source,checked){return fail("actual checked readonly source theorem rejoin")}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Origin!=origin||inst.Decl!=source.Declaration.decl||f.Decl!=source.Declaration.decl||
  f.Params[0]==0||int(f.Params[0])>=len(p.Symbols)||p.Symbols[f.Params[0]].Object!=param||
  !typedIROwnedTransientBytes(param.Type()){return fail("actual checked readonly parameter/instance rejoin")}
 expected:=map[IRSpan]string{}
 for _,use:=range source.Uses{
  if use.Kind!="length"&&use.Kind!="range_scalar_copy"{return fail("unsupported selected readonly consumer source operation")}
  if expected[use.Consumer]!=""{return fail("duplicate source observation")}
  expected[use.Consumer]=use.Kind
 }
 if len(expected)==0||len(source.freshOutput)==0{return fail("missing actual source observations and independent output")}
 actual:=map[IRSpan]bool{}
 inputLoads:=map[IRValueID]typedIRManualResourceLocation{}
 outputStores:=map[*types.Var]typedIRManualResourceLocation{}
 outputLoad:=map[IRValueID]*types.Var{}
 outputMake:=map[IRValueID]*types.Var{}
 // Ordinary checked Go permits indexing an immutable untyped string
 // constant directly (e.g. a local digit alphabet). The actual lowered
 // constant can retain the untyped carrier; do not infer a writable
 // string or arbitrary untyped projected value from this type alone.
 immutableStringBase:=func(f *IRFunction,pl IRPlace,load IRInstr,at typedIRManualResourceLocation)bool{
  baseType:=typedIRMethodSiteValueType(p,f,pl.Base)
  if types.Identical(baseType,types.Typ[types.String]){return true}
  if !types.Identical(baseType,types.Typ[types.UntypedString]){return false}
  var original *ast.IndexExpr
  count:=0
  ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
   x,ok:=n.(*ast.IndexExpr);if !ok{return true}
   if p.SpanNode(x)==load.Span&&p.SpanNode(x)==pl.Span{original=x;count++}
   return true
  })
  if count!=1||original==nil{return false}
  pkg:=sourceProgram.SourcePackage(f.Package)
  if pkg==nil||pkg.Info==nil{return false}
  tv,ok:=pkg.Info.Types[original.X]
  if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String||!types.Identical(tv.Type,baseType){return false}
  producer,op,ok:=typedIRManualResourceProducer(f,pl.Base)
  if !ok||op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=constant.String||
   len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=1||op.Results[0]!=pl.Base||
   op.Span!=p.SpanNode(original.X)||constant.StringVal(op.Constant)!=constant.StringVal(tv.Value)||
   producer.block!=at.block||producer.index>=at.index{return false}
  return true
 }
 scalar:=func(id IRValueID)bool{
  t:=typedIRMethodSiteValueType(p,f,id)
  if t==nil{return false}
  _,ok:=typedIROwnedLifecycleRustScalar(t);return ok||types.Identical(t,types.Typ[types.String])
 }
 dominates:=func(a,z typedIRManualResourceLocation)bool{return a.function==f&&z.function==f&&typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{a.block,a.index},typedIRStaticCallablePosition{z.block,z.index})}
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRManualResourceLocation{f,block.ID,j}
  switch i.Op{
  case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRLen,IRMake,IRRangeInit,IRRangeNext:
  default:return fail("unknown or effectful actual consumer instruction")
  }
  if i.Callee!=0||i.Instance!=0||i.Closure!=0||len(i.SelectCases)!=0{return fail("actual consumer callable or asynchronous effect")}
  if i.Symbol!=0{
   if int(i.Symbol)>=len(p.Symbols){return fail("invalid actual consumer symbol")}
   sym:=p.Symbols[i.Symbol]
   switch i.Op{
   case IRLen,IRMake:
    name:="len";if i.Op==IRMake{name="make"}
    if sym.Object!=types.Universe.Lookup(name){return fail("different actual selected builtin")}
   case IRDeclare:
    obj,ok:=sym.Object.(*types.Var);local:=false
    for _,id:=range f.Locals{if id==i.Symbol{local=true}}
    if !ok||sym.Global||sym.External||!local||obj.Pkg()!=origin.Pkg()||obj.Parent()==nil||obj.Parent()==origin.Pkg().Scope(){return fail("different actual checked local declaration")}
   default:return fail("unexpected actual consumer symbol effect")
   }
  }
  for _,pid:=range i.Places{
   obj,_,ok:=typedIROwnedTransientIRPlaceObject(p,f,pid)
   if !ok{continue}
   if obj.Pkg()!=origin.Pkg()||obj.Parent()==nil||obj.Parent()==origin.Pkg().Scope(){return fail("actual checked consumer local place identity")}
   if obj==param{
    if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Results[0])){return fail("readonly actual parameter rebind/address/escape")}
    inputLoads[i.Results[0]]=at
    continue
   }
   allocation,fresh:=source.freshOutput[obj]
   if fresh{
    switch i.Op{
    case IRStore:
     if _,duplicate:=outputStores[obj];duplicate||len(i.Places)!=1||len(i.Inputs)!=1{return fail("independent actual output rebind")}
     maker,makeOp,ok:=typedIRManualResourceProducer(f,i.Inputs[0])
     if !ok||makeOp.Op!=IRMake||makeOp.Span!=p.SpanNode(allocation)||!dominates(maker,at)||len(makeOp.Results)!=1||
      !typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Inputs[0])){return fail("actual checked independent output allocation")}
     outputStores[obj]=at;outputMake[i.Inputs[0]]=obj
    case IRLoad:
     if len(i.Places)!=1||len(i.Results)!=1||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Results[0])){return fail("actual independent output descriptor load")}
     outputLoad[i.Results[0]]=obj
    default:return fail("actual output address/escape")
    }
   }else if !scalar(func()IRValueID{if len(i.Inputs)==1{return i.Inputs[0]};if len(i.Results)==1{return i.Results[0]};return 0}())&&(i.Op==IRStore||i.Op==IRLoad){
    return fail("unsupported actual non-scalar consumer local")
   }
  }
 }}
 if len(outputStores)!=len(source.freshOutput)||len(inputLoads)!=len(expected){return fail("incomplete actual input/output slot census")}
 for v,at:=range inputLoads{
  uses,terms,e:=typedIROwnedArchivedViewValueUses(f,v);if e!=nil{return e}
  if len(uses)!=1||len(terms)!=0||!dominates(at,uses[0]){return fail("actual input used outside one readonly observation")}
  use:=uses[0];op:=f.Blocks[use.block].Instrs[use.index]
  kind:=expected[op.Span]
  if kind==""||actual[op.Span]||len(op.Inputs)!=1||op.Inputs[0]!=v{return fail("different actual source observation identity")}
  switch kind{
  case "length":
   if op.Op!=IRLen||len(op.Results)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,op.Results[0]),types.Typ[types.Int]){return fail("actual parameter length observation")}
  case "range_scalar_copy":
   if op.Op!=IRRangeInit||op.Index!=2||len(op.Results)!=1{return fail("actual parameter two-value byte range")}
   stateUses,stateTerms,e:=typedIROwnedArchivedViewValueUses(f,op.Results[0]);if e!=nil{return e}
   if len(stateUses)!=1||len(stateTerms)!=0||!dominates(use,stateUses[0]){return fail("actual range state escapes")}
   next:=f.Blocks[stateUses[0].block].Instrs[stateUses[0].index]
   if next.Op!=IRRangeNext||next.Index!=2||next.Span!=op.Span||len(next.Inputs)!=1||next.Inputs[0]!=op.Results[0]||len(next.Results)!=3||
    !types.Identical(typedIRMethodSiteValueType(p,f,next.Results[0]),types.Typ[types.Bool])||
    !types.Identical(typedIRMethodSiteValueType(p,f,next.Results[1]),types.Typ[types.Int])||
    !types.Identical(typedIRMethodSiteValueType(p,f,next.Results[2]),types.Typ[types.Uint8]){return fail("actual range copies scalar key/value only")}
  default:return fail("unknown actual consumer input observation")
  }
  actual[op.Span]=true
 }
 for v,obj:=range outputMake{if !typedIROwnedArchivedViewOneUse(f,v,outputStores[obj]){return fail("actual independent output allocation escapes")}}
 for v,obj:=range outputLoad{
  loc,op,ok:=typedIRManualResourceProducer(f,v);if !ok||op.Op!=IRLoad||!dominates(outputStores[obj],loc){return fail("actual output load before allocation")}
  for _,pl:=range f.Places[1:]{
   if pl.Index==v{return fail("actual output escapes as index")}
   if pl.Base==v{
    if pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Index==0||!types.Identical(typedIRMethodSiteType(p,pl.Type),types.Typ[types.Uint8]){return fail("actual unsupported output projection")}
    for _,nested:=range f.Places[1:]{if nested.Parent==pl.ID{return fail("actual output projection escapes")}}
   }
  }
 }
 returns:=0
 for _,block:=range f.Blocks[1:]{
  for j,i:=range block.Instrs{
   at:=typedIRManualResourceLocation{f,block.ID,j}
   for _,pid:=range i.Places{
    if _,_,ok:=typedIROwnedTransientIRPlaceObject(p,f,pid);ok{continue}
    if pid==0||int(pid)>=len(f.Places){return fail("actual unknown consumer place")}
    pl:=f.Places[pid]
    if pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Base==0||pl.Index==0{return fail("actual unsupported consumer projection")}
    obj,independent:=outputLoad[pl.Base]
    if i.Op==IRStore{
     if !independent||len(i.Inputs)!=1||len(i.Places)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,i.Inputs[0]),types.Typ[types.Uint8])||!dominates(outputStores[obj],at){return fail("actual consumer writes non-independent output")}
    }else if i.Op!=IRLoad||len(i.Results)!=1||len(i.Places)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.Typ[types.Uint8])||
     !independent&&!immutableStringBase(f,pl,i,at){
     return fail("actual unsupported consumer projected load")
    }
   }
   if i.Op==IRMake{
    if len(i.Results)!=1||outputMake[i.Results[0]]==nil{return fail("actual unproved independent allocation")}
   }
   if i.Op==IRRangeInit{
    if len(i.Inputs)!=1||inputLoads[i.Inputs[0]].function!=f{return fail("actual unsupported range source")}
   }
   for arg,v:=range i.Inputs{
    if obj:=outputLoad[v];obj!=nil{
     if i.Op!=IRConvert||arg!=0||len(i.Inputs)!=1||len(i.Results)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.Typ[types.String]){return fail("actual independent output aliases or escapes")}
    }
   }
  }
  if block.Term.Kind==IRReturn{
   if block.Term.UseResultSlots||len(block.Term.Inputs)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,block.Term.Inputs[0]),types.Typ[types.String]){
    return fail("actual consumer must return owned string")
   }
   for _,v:=range block.Term.Inputs{if outputLoad[v]!=nil||inputLoads[v].function!=nil{return fail("actual consumer returns borrowed byte carrier")}}
   returns++
  }
 }
 if returns==0||len(actual)!=len(expected){return fail("incomplete actual readonly consumer observations")}
 return nil
}

// Adapter to the final selected single-result derived observer proof.
// The independent owned Get-result proof may call the same core with its
// separately retained actual readonly consumer source proof.
func typedIROwnedArchivedReadonlyConsumerForSingleView(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,origin *types.Func,param *types.Var,source *typedIROwnedSingleViewSource)error{
 if source==nil||source.program==nil||source.consumer!=origin||source.consumerParameter!=param{return fmt.Errorf("different actual selected readonly consumer")}
 sourceProgram:=source.program
 if sourceProgram!=p{
  entryScope:=b!=nil&&b.Graph!=nil&&b.Graph.selectedSourceProgram==sourceProgram&&b.Graph.archiveCutObservation!=nil&&
   b.Graph.archiveCutObservation.program==sourceProgram&&b.Graph.archiveCutObservation.entryOnly
  if !entryScope&&!typedIROwnedArchivedCombinedIRScope(p,b,sourceProgram){
   return fmt.Errorf("different actual selected readonly consumer source program")
  }
 }
 current,e:=typedIROwnedReadonlyByteConsumerSourceFor(sourceProgram,origin);if e!=nil{return e}
 if !reflect.DeepEqual(current.Declaration,source.Consumer)||!reflect.DeepEqual(current.Uses,source.ConsumerUses){return fmt.Errorf("different current checked readonly consumer source observation")}
 return typedIROwnedReadonlyByteConsumerIRFor(p,b,f,origin,param,current)
}
