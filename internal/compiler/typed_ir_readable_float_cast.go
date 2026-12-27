package compiler

import(
 "go/ast"
 "go/types"
 "reflect"
)

// Float admission is not the scalar relocation/storage class. Only
// exact original float64 formals sampled by checked int conversion.
type typedIRReadableFloatCastReceipt struct{
 program *IRProgram
 function *IRFunction
 owner *typedIRReadableModulePlan
 params map[IRSymbolID]types.Object
 values map[IRValueID]bool
 loads map[IRValueID]typedIRReadableFloatLoadProof
 casts map[IRValueID]typedIRReadableFloatConversionProof
}
type typedIRReadableFloatLoadProof struct{
 place IRPlaceID
 symbol IRSymbolID
 span IRSpan
 typ IRTypeID
 block IRBlockID
 index int
}
type typedIRReadableFloatConversionProof struct{
 input,result IRValueID
 span IRSpan
 typ IRTypeID
 block IRBlockID
 index int
}

func typedIRReadableExactFloat64(p *IRProgram,id IRTypeID)bool{
 return p!=nil&&id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,types.Typ[types.Float64])
}
func typedIRReadableFloatOperation(p *IRProgram,fn *IRFunction,op IRInstr)bool{
 if typedIRReadableExactFloat64(p,op.Type){return true}
 if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&typedIRReadableExactFloat64(p,p.Symbols[op.Symbol].Type){return true}
 for _,ids:=range [][]IRValueID{op.Inputs,op.Results}{
  for _,id:=range ids{if id!=0&&int(id)<len(fn.Values)&&typedIRReadableExactFloat64(p,fn.Values[id].Type){return true}}
 }
 for _,id:=range op.Places{if id!=0&&int(id)<len(fn.Places)&&typedIRReadableExactFloat64(p,fn.Places[id].Type){return true}}
 return false
}
func(r *typedIRReadableFloatCastReceipt) param(p *IRProgram,fn *IRFunction,id IRSymbolID)bool{
 return r!=nil&&r.program==p&&r.function==fn&&id!=0&&int(id)<len(p.Symbols)&&
  r.params[id]!=nil&&p.Symbols[id].ID==id&&p.Symbols[id].Object==r.params[id]&&typedIRReadableExactFloat64(p,p.Symbols[id].Type)
}
func(r *typedIRReadableFloatCastReceipt) value(p *IRProgram,fn *IRFunction,id IRValueID)bool{
 return r!=nil&&r.program==p&&r.function==fn&&id!=0&&int(id)<len(fn.Values)&&fn.Values[id].ID==id&&
  r.values[id]&&typedIRReadableExactFloat64(p,fn.Values[id].Type)
}

func typedIRReadableFloatCasts(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)(*typedIRReadableFloatCastReceipt,bool){
 if p==nil||fn==nil||owner==nil||owner.program!=p||fn.Decl==nil||fn.Body==nil||fn.Decl.Body!=fn.Body||
  owner.declarations[fn.Decl]!=fn.File||fn.Decl.Type==nil||fn.Symbol==0||int(fn.Symbol)>=len(p.Symbols){return nil,false}
 need:=false
 for _,id:=range fn.Params{if id!=0&&int(id)<len(p.Symbols)&&typedIRReadableExactFloat64(p,p.Symbols[id].Type){need=true}}
 for _,group:=range [][]IRSymbolID{fn.Results,fn.Locals}{
  for _,id:=range group{if id==0||int(id)>=len(p.Symbols)||typedIRReadableExactFloat64(p,p.Symbols[id].Type){return nil,false}}
 }
 for _,v:=range fn.Values{if typedIRReadableExactFloat64(p,v.Type){need=true}}
 if !need{return nil,true}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||fn.Decl.Name==nil{return nil,false}
 object,ok:=p.Symbols[fn.Symbol].Object.(*types.Func)
 if !ok||object==nil||pkg.Info.Defs[fn.Decl.Name]!=object{return nil,false}
 sig,ok:=object.Type().(*types.Signature)
 if !ok||sig.Params().Len()!=len(fn.Params){return nil,false}
 r:=&typedIRReadableFloatCastReceipt{program:p,function:fn,owner:owner,params:make(map[IRSymbolID]types.Object),
  values:make(map[IRValueID]bool),loads:make(map[IRValueID]typedIRReadableFloatLoadProof),casts:make(map[IRValueID]typedIRReadableFloatConversionProof)}
 named:=map[types.Object]bool{}
 if fn.Decl.Type.Params!=nil{
  for _,field:=range fn.Decl.Type.Params.List{for _,name:=range field.Names{if obj:=pkg.Info.Defs[name];obj!=nil{named[obj]=true}}}
 }
 objects:=map[types.Object]IRSymbolID{}
 for i,id:=range fn.Params{
  if id==0||int(id)>=len(p.Symbols){return nil,false}
  sym:=p.Symbols[id]
  if !typedIRReadableExactFloat64(p,sym.Type){continue}
  actual:=sig.Params().At(i)
  if !named[actual]||sym.Object!=actual||sym.ID!=id||sym.Global||sym.External||sym.Kind!=IRSymbolVar||
   !types.Identical(actual.Type(),types.Typ[types.Float64])||objects[actual]!=0{return nil,false}
  r.params[id]=actual;objects[actual]=id
 }
 if len(r.params)==0{return nil,false}
 for i,v:=range fn.Values{
  if !typedIRReadableExactFloat64(p,v.Type){continue}
  if i==0||v.ID!=IRValueID(i)||v.Span.File!=fn.File||v.Span.Start>=v.Span.End{return nil,false}
  r.values[v.ID]=true
 }
 sourceUses:=map[IRSpan]IRSymbolID{}
 calls:=map[IRSpan]*ast.CallExpr{}
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  if _,lit:=n.(*ast.FuncLit);lit{return false}
  switch src:=n.(type){
  case *ast.Ident:
   if id:=objects[pkg.Info.Uses[src]];id!=0{
    span:=p.Span(fn.File,src)
    if sourceUses[span]!=0{valid=false;return false}
    sourceUses[span]=id
   }
  case *ast.CallExpr:
   if len(src.Args)==1&&!src.Ellipsis.IsValid(){
    ident,ok:=ast.Unparen(src.Fun).(*ast.Ident)
    arg,sourceOK:=ast.Unparen(src.Args[0]).(*ast.Ident)
    if ok&&sourceOK&&pkg.Info.Uses[ident]==types.Universe.Lookup("int")&&objects[pkg.Info.Uses[arg]]!=0&&pkg.Info.Types[src.Fun].IsType(){
     span:=p.Span(fn.File,src)
     if calls[span]!=nil{valid=false;return false}
     calls[span]=src
    }
   }
  }
  return true
 })
 if !valid{return nil,false}
 uses:=map[IRValueID]int{}
 paramsUsed:=map[IRSymbolID]bool{}
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   for _,id:=range op.Inputs{if r.values[id]{uses[id]++}}
   if !typedIRReadableFloatOperation(p,fn,op){continue}
   if !typedIRReadableInstructionMetadata(op)||op.Symbol!=0||len(op.Results)!=1{return nil,false}
   result:=op.Results[0]
   if result==0||int(result)>=len(fn.Values)||fn.Values[result].ID!=result||fn.Values[result].Type!=op.Type||fn.Values[result].Span!=op.Span{return nil,false}
   switch op.Op{
   case IRLoad:
    if !r.value(p,fn,result)||len(op.Inputs)!=0||len(op.Places)!=1{return nil,false}
    id:=op.Places[0]
    if id==0||int(id)>=len(fn.Places){return nil,false}
    place:=fn.Places[id]
    if place.ID!=id||place.Kind!=IRPlaceSymbol||place.Type!=op.Type||place.Span!=op.Span||
     place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
     !r.param(p,fn,place.Symbol)||sourceUses[op.Span]!=place.Symbol{return nil,false}
    if _,known:=r.loads[result];known{return nil,false}
    r.loads[result]=typedIRReadableFloatLoadProof{id,place.Symbol,op.Span,op.Type,block.ID,index}
    paramsUsed[place.Symbol]=true;delete(sourceUses,op.Span)
   case IRConvert:
    if len(op.Inputs)!=1||len(op.Places)!=0||op.Type==0||int(op.Type)>=len(p.Types)||
     !types.Identical(p.Types[op.Type].Go,types.Typ[types.Int])||!r.value(p,fn,op.Inputs[0]){return nil,false}
    src:=calls[op.Span]
    if src==nil||!types.Identical(pkg.Info.TypeOf(src),types.Typ[types.Int])||
     !types.Identical(pkg.Info.TypeOf(ast.Unparen(src.Args[0])),types.Typ[types.Float64])||
     fn.Values[op.Inputs[0]].Span!=p.Span(fn.File,ast.Unparen(src.Args[0])){return nil,false}
    if _,known:=r.casts[result];known{return nil,false}
    r.casts[result]=typedIRReadableFloatConversionProof{op.Inputs[0],result,op.Span,op.Type,block.ID,index}
    delete(calls,op.Span)
   default:return nil,false
   }
  }
  for _,id:=range block.Term.Inputs{if r.values[id]{return nil,false}}
 }
 if len(sourceUses)!=0||len(calls)!=0||len(paramsUsed)!=len(r.params)||len(r.values)!=len(r.loads)||len(r.loads)!=len(r.casts){return nil,false}
 for id:=range r.values{
  if _,ok:=r.loads[id];!ok||uses[id]!=1{return nil,false}
 }
 return r,true
}

// Rebuild the exact checked source/physical use census before existing
// region validation, without adding this class to scalar relocation.
func(r *typedIRReadableFloatCastReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 if r==nil||r.program!=p||r.function!=fn||r.owner!=owner{return false}
 actual,ok:=typedIRReadableFloatCasts(p,fn,owner)
 return ok&&actual!=nil&&reflect.DeepEqual(r,actual)
}
func(r *typedIRReadableFloatCastReceipt) instruction(p *IRProgram,fn *IRFunction,block IRBlockID,index int,op IRInstr)bool{
 if r==nil||r.program!=p||r.function!=fn||!typedIRReadableInstructionMetadata(op)||len(op.Results)!=1||op.Symbol!=0{return false}
 id:=op.Results[0]
 switch op.Op{
 case IRLoad:
  q,ok:=r.loads[id]
  return ok&&q.block==block&&q.index==index&&q.span==op.Span&&q.typ==op.Type&&len(op.Inputs)==0&&len(op.Places)==1&&op.Places[0]==q.place
 case IRConvert:
  q,ok:=r.casts[id]
  return ok&&q.block==block&&q.index==index&&q.span==op.Span&&q.typ==op.Type&&len(op.Inputs)==1&&op.Inputs[0]==q.input&&len(op.Places)==0
 }
 return false
}
