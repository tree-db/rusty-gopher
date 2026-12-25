package compiler

// Final transient derived view consumer proof over actual ordinary IR.
// A caller-provided binder callback is mandatory and must authenticate
// actual concrete dispatch, receiver owner and checked selected methods.
// This helper cannot create a resource ABI, admit a dynamic target or
// replace an original declaration, and has no default callback.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

type typedIROwnedTransientDispatchProof func(f *IRFunction,block IRBlockID,index int,call *ast.CallExpr,declaration string)error

type typedIROwnedTransientIRProof struct {
 Views, Copies, LocalViewSlots, ScalarObservations, IndependentCopies int
 ViewLoads int
 CopyGrowthPolicy string `json:"copy_growth_policy"`
 CopyBound *typedIROwnedTransientCopyBound `json:"copy_bound"`
 CopyAppend typedIROwnedTransientCopyAppendSite `json:"copy_append"`
 copyAppendFunction *IRFunction
 copyAppendInstruction IRInstr
}

type typedIROwnedTransientCopyAppendSite struct {
 Instance IRInstanceID `json:"instance"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Span IRSpan `json:"span"`
}

func typedIROwnedTransientCopyCloneInstruction(i IRInstr) IRInstr {
 i=typedIRBoundedAppendCopyInstruction(i)
 if i.SelectCases!=nil{i.SelectCases=append([]IRSelectionCase{},i.SelectCases...)}
 return i
}

func(r *typedIROwnedTransientIRProof) matchesCopyAppend(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
 return r!=nil&&r.CopyBound!=nil&&r.CopyBound.RequiresRuntimeNoGrowth&&r.CopyGrowthPolicy=="checked-source-no-growth-runtime-fenced"&&
  r.CopyBound.MaxViewBytes<=r.CopyBound.MinDestinationCapacity&&r.copyAppendFunction==f&&f!=nil&&
  r.CopyAppend.Instance==f.Instance&&r.CopyAppend.Block==block&&r.CopyAppend.Instruction==index&&r.CopyAppend.Span==i.Span&&
  i.Op==IRAppend&&i.Spread&&reflect.DeepEqual(r.copyAppendInstruction,typedIROwnedTransientCopyCloneInstruction(i))
}


func typedIROwnedTransientIRConstant(f *IRFunction,v IRValueID)(int64,bool){
 _,i,ok:=typedIRManualResourceProducer(f,v)
 if !ok||i.Op!=IRConst||i.Constant==nil||i.Constant.Kind()!=constant.Int{return 0,false}
 return constant.Int64Val(i.Constant)
}

func typedIROwnedTransientIRPlaceObject(p *IRProgram,f *IRFunction,id IRPlaceID)(*types.Var,IRSymbolID,bool){
 if id==0||int(id)>=len(f.Places){return nil,0,false}
 pl:=f.Places[id]
 if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
 pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){return nil,0,false}
 sym:=p.Symbols[pl.Symbol]
 if sym.ID!=pl.Symbol||sym.Global||sym.External||sym.Kind!=IRSymbolVar||sym.Type!=pl.Type{return nil,0,false}
 v,_:=sym.Object.(*types.Var);if v==nil{return nil,0,false}
 for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results,[]IRSymbolID{f.Receiver}}{
  for _,x:=range group{if x==pl.Symbol{return nil,0,false}}
 }
 count:=0;for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,x:=range group{if x==pl.Symbol{count++}}}
 return v,pl.Symbol,count==1
}
func typedIROwnedTransientIRLoadObject(p *IRProgram,f *IRFunction,v IRValueID)(*types.Var,typedIRManualResourceLocation,bool){
 loc,i,ok:=typedIRManualResourceProducer(f,v)
 if !ok||i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1{return nil,loc,false}
 obj,_,ok:=typedIROwnedTransientIRPlaceObject(p,f,i.Places[0]);return obj,loc,ok
}

// This intentionally closed first consumer profile names only passive
// sampled/value operations. Every other current or future IR opcode is
// a transition barrier until explicitly proved in a selected profile.
func typedIROwnedTransientIRPassive(op IROp)bool{
 switch op{
 case IRConst,IRDeclare,IRZero,IRLoad,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,IRSliceView,IRLen,IRCap,IRIsNil:return true
 default:return false
 }
}

// Every feasible CFG path from seed to observation must remain in the
// same resource epoch. This is conservative on branches, unlike lexical
// order or a single-path dominance check. Encountering the exact new
// seed again ends the old epoch, which permits a proved fresh loop view.
func typedIROwnedTransientIREpoch(f *IRFunction,seed,use typedIRManualResourceLocation,barrier func(IRBlockID,int,IRInstr)bool)error{
 if f==nil||seed.function!=f||use.function!=f||seed.block==0||use.block==0||
 int(seed.block)>=len(f.Blocks)||int(use.block)>=len(f.Blocks)||
 seed.index<0||seed.index>=len(f.Blocks[seed.block].Instrs)||use.index<0||use.index>=len(f.Blocks[use.block].Instrs)||
 seed==use||barrier==nil{return fmt.Errorf("different transient view IR epoch sites")}
 if !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{seed.block,seed.index},typedIRStaticCallablePosition{use.block,use.index}){
  return fmt.Errorf("transient resource view observation is not dominated by its actual seed")
 }
 type state struct{block IRBlockID;index int;tainted bool}
 todo:=[]state{{seed.block,seed.index+1,false}};seen:=map[state]bool{};reached:=false
 for len(todo)>0{
  s:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if seen[s]{continue};seen[s]=true
  if s.block==0||int(s.block)>=len(f.Blocks){return fmt.Errorf("different transient view CFG successor")}
  block:=f.Blocks[s.block]
  if s.index<0||s.index>len(block.Instrs){return fmt.Errorf("different transient view CFG position")}
  if s.block==seed.block&&s.index==seed.index{continue}
  if s.block==use.block&&s.index==use.index{
   if s.tainted{return fmt.Errorf("transient resource view crosses owner/cursor effect or unknown call before observation")}
   reached=true
   // Continue afterwards: another path can observe this same value
   // again after a loop or transition, with no intervening new seed.
  }
  if s.index<len(block.Instrs){
   s.tainted=s.tainted||barrier(s.block,s.index,block.Instrs[s.index]);s.index++;todo=append(todo,s);continue
  }
  for _,target:=range block.Term.Targets{todo=append(todo,state{target,0,s.tainted})}
 }
 if !reached{return fmt.Errorf("missing actual same-epoch resource view observation")}
 return nil
}

// A reached direct bound method samples its original receiver in a
// checked IRMethodRef. IRCall then consumes that callee with zero explicit
// arguments. The separately authenticated dynamic interface call instead
// carries one sampled receiver operand and no indirect callee.
func typedIROwnedTransientViewOperands(i IRInstr)bool{
 switch i.Op{
 case IRCallInterface:return len(i.Inputs)==1&&i.Inputs[0]!=0&&i.Callee==0&&i.Symbol!=0&&i.Instance==0&&i.Receiver==IRReceiverInterface
 case IRCall:return len(i.Inputs)==0&&i.Callee!=0&&i.Symbol==0&&i.Instance==0&&i.Receiver==0
 default:return false
 }
}

func typedIROwnedTransientViewIRFence(p *IRProgram,b *typedIRInstanceBindings,derive,view,copyMethod *typedIROwnedLifecycleContract,
 source *typedIROwnedTransientSourceViews,bound *typedIROwnedTransientCopyBound,dispatch typedIROwnedTransientDispatchProof)(*typedIROwnedTransientIRProof,error){
 fail:=func(reason string)(*typedIROwnedTransientIRProof,error){return nil,fmt.Errorf("unproved actual transient derived view IR: %s",reason)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||source==nil||bound==nil||!bound.RequiresRuntimeNoGrowth||bound.MaxViewBytes<0||bound.MaxViewBytes>bound.MinDestinationCapacity||dispatch==nil{return fail("exact source and dynamic dispatch proof required")}
 checked,err:=typedIROwnedTransientViewSourceFence(p,derive,view,copyMethod)
 if err!=nil||!reflect.DeepEqual(checked,source){return fail("current exact source consumer receipt rejoin")}
 find:=func(span IRSpan,call *ast.CallExpr,decl string)(typedIRManualResourceLocation,IRInstr,error){
  var loc typedIRManualResourceLocation;var instruction IRInstr;count:=0
  for _,f:=range p.Functions{
   if f==nil{continue}
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    if i.Span!=span||(i.Op!=IRCall&&i.Op!=IRCallInterface){continue}
    loc=typedIRManualResourceLocation{f,block.ID,j};instruction=i;count++
   }}
  }
  if count!=1||call==nil||p.SpanNode(call)!=span||loc.function.ManualAdapter!=0||loc.function.InitOwner||loc.function.Closure!=0{
   return loc,instruction,fmt.Errorf("different actual reached direct/dynamic method call")
  }
  if err:=dispatch(loc.function,loc.block,loc.index,call,decl);err!=nil{return loc,instruction,err}
  return loc,instruction,nil
 }
 dominates:=func(f *IRFunction,a,z typedIRManualResourceLocation)bool{
  return a.function==f&&z.function==f&&typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{a.block,a.index},typedIRStaticCallablePosition{z.block,z.index})
 }
 out:=&typedIROwnedTransientIRProof{CopyBound:bound,CopyGrowthPolicy:"checked-source-no-growth-runtime-fenced"}
 errorType:=types.Universe.Lookup("error").Type()
 // Actual Copy call-site destinations must still be independent
 // allocated ordinary Go slices after IR lowering, not reconstructed
 // from the selected source statement or represented as a hand body.
 for _,site:=range source.Copies{
  loc,i,err:=find(site.Call,site.call,source.CopyDeclaration);if err!=nil{return nil,err}
  f:=loc.function
  if len(i.Inputs)!=2||len(i.Results)!=2||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Inputs[1])){return fail("actual Copy operand/result arity")}
  obj,load,ok:=typedIROwnedTransientIRLoadObject(p,f,i.Inputs[1])
  if !ok||obj!=site.object||!dominates(f,load,loc){return fail("actual Copy destination direct local load")}
  var makeLoc typedIRManualResourceLocation;var makeValue IRValueID;makers,stores:=0,0
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==IRMake&&op.Span==site.Allocation{
    if len(op.Inputs)!=2||len(op.Results)!=1||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,op.Results[0])){return fail("actual independent byte allocation")}
    length,ok:=typedIROwnedTransientIRConstant(f,op.Inputs[0]);capacity,capOK:=typedIROwnedTransientIRConstant(f,op.Inputs[1])
    if !ok||!capOK||length!=0||capacity!=site.DestinationCapacity||capacity<bound.MinDestinationCapacity||capacity<bound.MaxViewBytes{return fail("actual independent allocation length/capacity")}
    makeLoc=typedIRManualResourceLocation{f,block.ID,j};makeValue=op.Results[0];makers++
   }
  }}
  if makers!=1||!dominates(f,makeLoc,load){return fail("actual independent Copy destination allocation dominance")}
  allowed:=map[typedIRManualResourceLocation]bool{}
  aliases:=map[*types.Var]int{};aliasSource:=map[*types.Var]typedIROwnedTransientCopyAlias{}
  for _,alias:=range site.Aliases{obj:=alias.object;if obj==nil||obj==site.object{return fail("different source destination alias")};if _,exists:=aliases[obj];exists{return fail("duplicate source destination alias")};aliases[obj]=0;aliasSource[obj]=alias}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   for _,pl:=range op.Places{
    obj,_,ok:=typedIROwnedTransientIRPlaceObject(p,f,pl)
    if !ok{continue}
    at:=typedIRManualResourceLocation{f,block.ID,j}
    if _,isAlias:=aliases[obj];isAlias&&op.Op==IRStore{
     if len(op.Inputs)!=1||len(op.Places)!=1{return fail("different actual destination alias store")}
     sliceAt,slice,ok:=typedIRManualResourceProducer(f,op.Inputs[0])
     actual:=aliasSource[obj]
     if !ok||slice.Op!=IRSliceView||slice.Span!=actual.Span||slice.BoundMask!=actual.BoundMask||len(slice.Inputs)!=1+len(actual.Bounds)||len(slice.Places)!=0||!dominates(f,sliceAt,at)||!dominates(f,at,loc){return fail("actual destination alias not exact independent local slice window")}
     for k,bound:=range actual.Bounds{v,ok:=typedIROwnedTransientIRConstant(f,slice.Inputs[k+1]);if !ok||v!=bound{return fail("actual destination alias exact bound")}}
     original,loadAt,ok:=typedIROwnedTransientIRLoadObject(p,f,slice.Inputs[0])
     if !ok||original!=site.object||!dominates(f,loadAt,sliceAt){return fail("actual destination alias unrelated backing")}
     aliases[obj]++;allowed[at]=true
     continue
    }
    if obj!=site.object{continue}
    switch op.Op{
    case IRLoad:
     // Local slice descriptor loads for the exact independent copy,
     // or the original source's independently captured local window.
    case IRStore:
     if len(op.Inputs)!=1||op.Inputs[0]!=makeValue||!dominates(f,makeLoc,typedIRManualResourceLocation{f,block.ID,j})||
      !dominates(f,typedIRManualResourceLocation{f,block.ID,j},load){return fail("actual destination rebind or unrelated producer")}
     stores++;allowed[at]=true
    default:return fail("actual destination address/escape")
    }
   }
  }}
  if stores!=1{return fail("actual independent Copy destination store")}
  for _,count:=range aliases{if count!=1{return fail("actual destination alias store census")}}
  if err=typedIROwnedTransientIREpoch(f,makeLoc,loc,func(block IRBlockID,j int,op IRInstr)bool{
   at:=typedIRManualResourceLocation{f,block,j}
   if op.Op==IRStore{return !allowed[at]}
   return !typedIROwnedTransientIRPassive(op.Op)
  });err!=nil{return nil,err}
  out.Copies++
 }
 for _,site:=range source.Views{
  loc,i,err:=find(site.Call,site.call,source.ViewDeclaration);if err!=nil{return nil,err}
  f:=loc.function
  if !typedIROwnedTransientViewOperands(i)||len(i.Results)!=2||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Results[0]))||
   !types.Identical(typedIRMethodSiteValueType(p,f,i.Results[1]),errorType){return fail("actual view byte/error result")}
  seed,errorResult:=i.Results[0],i.Results[1]
  values:=map[IRValueID]bool{seed:true}
  slotSymbols:=map[IRSymbolID]bool{}
  allowedStores:=map[typedIRManualResourceLocation]bool{}
  var storeLoc typedIRManualResourceLocation
  stores,errorStores:=0,0
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   for _,pl:=range op.Places{
    obj,symbol,ok:=typedIROwnedTransientIRPlaceObject(p,f,pl);if !ok{continue}
    at:=typedIRManualResourceLocation{f,block.ID,j}
    if obj==site.object{
     slotSymbols[symbol]=true
     switch op.Op{
     case IRStore:
      if len(op.Inputs)!=1||op.Inputs[0]!=seed||len(op.Places)!=1||!dominates(f,loc,at){return fail("actual view local store/rebind")}
      storeLoc=at;allowedStores[at]=true;stores++
     case IRLoad:
      if len(op.Results)!=1||len(op.Places)!=1||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,op.Results[0])){return fail("actual view header load")}
      values[op.Results[0]]=true
     default:return fail("actual local view address/mutation")
     }
    }else if obj==site.errorObject&&op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==errorResult&&len(op.Places)==1&&dominates(f,loc,at){
     allowedStores[at]=true;errorStores++
    }
   }
  }}
  if stores!=1||errorStores!=1||len(slotSymbols)!=1{return fail("actual exact local view/error result slots")}
  observations:=map[typedIRManualResourceLocation]bool{}
  producer:=map[IRValueID]int{seed:1}
  copyOut:=map[typedIRManualResourceLocation]bool{}
  expected:=map[IRSpan]string{}
  for _,use:=range site.Uses{if expected[use.Consumer]!=""{return fail("duplicate source consumer span")};expected[use.Consumer]=use.Kind}
  consumed:=map[IRSpan]bool{}
  semantic:=func(at typedIRManualResourceLocation,op IRInstr,kind string)error{
   if expected[op.Span]!=kind||consumed[op.Span]{return fmt.Errorf("actual IR view consumer differs from checked source site")}
   consumed[op.Span]=true;observations[at]=true
   if kind=="independent_copy_out"{out.IndependentCopies++}else{out.ScalarObservations++}
   return nil
  }
  indexed:=map[IRPlaceID]bool{}
  for _,place:=range f.Places[1:]{
   if values[place.Base]{
    if place.Kind!=IRPlaceIndex||place.Parent!=0||place.Index==0||!types.Identical(typedIRMethodSiteType(p,place.Type),types.Typ[types.Uint8]){
     return fail("view projected to unsupported place")
    }
    indexed[place.ID]=true
   }
   if values[place.Index]{return fail("view escapes place index")}
  }
  for _,place:=range f.Places[1:]{if indexed[place.Parent]{return fail("view escapes derived place")}}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   at:=typedIRManualResourceLocation{f,block.ID,j}
   if values[op.Callee]{return fail("view escapes callable")}
   for _,selectCase:=range op.SelectCases{if values[selectCase.Channel]||values[selectCase.Send]{return fail("view escapes select operands")}}
   if op.Symbol!=0&&slotSymbols[op.Symbol]&&op.Op!=IRDeclare{return fail("view escapes symbolic slot observation")}
   for _,pl:=range op.Places{
    obj,_,ok:=typedIROwnedTransientIRPlaceObject(p,f,pl)
    if ok&&obj==site.object&&op.Op==IRLoad{
     if !dominates(f,storeLoc,at){return fail("view loaded before actual assignment")}
     producer[op.Results[0]]++;observations[at]=true;out.ViewLoads++
    }
    if !indexed[pl]{continue}
    if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,op.Results[0]),types.Typ[types.Uint8]){return fail("view index mutation or address escape")}
    base:=f.Places[pl].Base;def,_,ok:=typedIRManualResourceProducer(f,base)
    if !ok||!dominates(f,def,at){return fail("view index lacks actual dominating sampled base")}
    if err=semantic(at,op,"byte_read");err!=nil{return nil,err}
   }
   for arg,v:=range op.Inputs{
    if !values[v]{continue}
    def,_,ok:=typedIRManualResourceProducer(f,v);if !ok||!dominates(f,def,at){return fail("view input lacks actual dominating producer")}
    switch op.Op{
    case IRStore:
     if v!=seed||arg!=0||!allowedStores[at]{return fail("view aliases other storage")}
    case IRIsNil:
     if arg!=0||len(op.Inputs)!=1||(op.Token!=token.EQL&&op.Token!=token.NEQ){return fail("actual unsupported nil observation")}
     if err=semantic(at,op,"nil_test");err!=nil{return nil,err}
    case IRLen:
     if arg!=0||len(op.Inputs)!=1{return fail("actual unsupported length observation")}
     if err=semantic(at,op,"length");err!=nil{return nil,err}
    case IRAppend:
     if arg!=1||len(op.Inputs)!=2||len(op.Results)!=1||!op.Spread||values[op.Inputs[0]]||f.Decl!=copyMethod.Declaration.decl||
      f.ManualAdapter!=0||len(f.Params)!=1{return fail("copy-out must be actual ordinary generated spread append")}
     dest,destOp,ok:=typedIRManualResourceProducer(f,op.Inputs[0])
     if !ok||!dominates(f,dest,at)||destOp.Op!=IRSliceView||destOp.BoundMask!=2||len(destOp.Inputs)!=2||len(destOp.Places)!=0{return fail("actual copy-out destination slice view")}
     zero,ok:=typedIROwnedTransientIRConstant(f,destOp.Inputs[1]);param,paramLoad,pok:=typedIROwnedTransientIRLoadObject(p,f,destOp.Inputs[0])
     if !ok||zero!=0||!pok||!dominates(f,paramLoad,dest)||param!=copyMethod.Origin.Type().(*types.Signature).Params().At(0){return fail("actual Copy dst[:0] parameter")}
     for _,bb:=range f.Blocks[1:]{for _,parameterUse:=range bb.Instrs{for _,pl:=range parameterUse.Places{
      obj,_,ok:=typedIROwnedTransientIRPlaceObject(p,f,pl)
      if ok&&obj==param&&parameterUse.Op!=IRLoad{return fail("actual generated Copy parameter rebinding or address escape")}
     }}}
     if out.copyAppendFunction!=nil{return fail("duplicate actual generated bounded Copy append site")}
     out.copyAppendFunction=f;out.copyAppendInstruction=typedIROwnedTransientCopyCloneInstruction(op)
     out.CopyAppend=typedIROwnedTransientCopyAppendSite{Instance:f.Instance,Block:block.ID,Instruction:j,Span:op.Span}
     copyOut[at]=true
     if err=semantic(at,op,"independent_copy_out");err!=nil{return nil,err}
    default:return fail("view escapes unsupported actual IR operation")
    }
   }
   for _,v:=range op.Results{
    if values[v]&&v!=seed&&op.Op!=IRLoad{return fail("view produced by unsupported actual IR operation")}
   }
  }
  for _,v:=range block.Term.Inputs{if values[v]{return fail("view escapes actual control/return")}}
  }
  if len(consumed)!=len(expected){return fail("incomplete actual checked IR consumer census")}
  for v:=range values{if producer[v]!=1{return fail("incomplete actual view producer census")}}
  for at:=range observations{
   err=typedIROwnedTransientIREpoch(f,loc,at,func(block IRBlockID,j int,op IRInstr)bool{
    current:=typedIRManualResourceLocation{f,block,j}
    if op.Op==IRStore{return !allowedStores[current]}
    if op.Op==IRAppend{return !copyOut[current]}
    return !typedIROwnedTransientIRPassive(op.Op)
   })
   if err!=nil{return nil,err}
  }
  out.Views++;out.LocalViewSlots++
 }
 if out.Views!=len(source.Views)||out.Copies!=len(source.Copies)||out.IndependentCopies!=1||out.copyAppendFunction==nil{return fail("incomplete final actual source/IR view/copy census")}
 return out,nil
}
