package compiler

import ("fmt";"go/types")

// The stock complex scalar renderer is also sound within an independently
// certified ordinary representation component. A shared worker somewhere
// in the command is not itself a complex carrier. Prove the actual owner
// of every complex slot/value/place/operation, and continue to reject any
// complex transport or aggregate in this first composition profile.
func typedIRRegionComplexScalars(p *IRProgram,shared *typedIRSharedPointerPlan,q *typedIRInterfacePlanner)(bool,error){
 bad:=func()(bool,error){return false,fmt.Errorf("typed complex values require the checked ordinary region scalar ownership profile")}
 if p==nil||shared==nil||shared.program!=p||shared.region==nil||shared.region.p!=p||q==nil||q.program!=p||q.inventoryPending||
    q.familyBindings==nil||q.familyBindings.Program!=p||!typedIRAMD64SignedFloatProfile(p){return bad()}
 r:=shared.region
 for _,demand:=range q.demanded{if demand{return bad()}}
 has:=func(t types.Type)bool{return typedIRContainsComplex(t,map[types.Type]bool{})}
 scalar:=func(t types.Type)bool{
  if t==nil||typedIRComplexKind(t)==types.Invalid{return false}
  if n,ok:=types.Unalias(t).(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
  return true
 }
 tuple:=func(t *types.Tuple)bool{if t==nil{return false};for j:=0;j<t.Len();j++{v:=t.At(j).Type();if has(v)&&!scalar(v){return false}};return true}
 typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
 for _,t:=range p.Types{
  if !has(t.Go)||scalar(t.Go){continue}
  switch x:=types.Unalias(t.Go).Underlying().(type){
  case *types.Tuple:if t.Kind!=IRTypeTuple||!tuple(x){return bad()}
  case *types.Signature:if t.Kind!=IRTypeSignature||x.Recv()!=nil||x.TypeParams().Len()!=0||!tuple(x.Params())||!tuple(x.Results()){return bad()}
  default:return bad()
  }
 }
 for _,s:=range p.Symbols[1:]{
  if s.Kind!=IRSymbolVar||!has(typ(s.Type))||!s.Global&&!s.External{continue}
  if s.External||!r.globalSlot(s.ID)&&!shared.blankGlobal(s.ID){return bad()}
 }
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return bad()}
  ordinary:=r.owns(f)
  if has(typ(f.Signature))&&!ordinary{return bad()}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{
   if id==0||int(id)>=len(p.Symbols){return bad()}
   if has(typ(p.Symbols[id].Type))&&!ordinary&&!r.slot(f,id){return bad()}
  }}
  valHas:=func(v IRValueID)(bool,bool){
   if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Type==0||int(f.Values[v].Type)>=len(p.Types)||p.Types[f.Values[v].Type].ID!=f.Values[v].Type{return false,false}
   return has(typ(f.Values[v].Type)),true
  }
  for _,v:=range f.Values[1:]{
   related,ok:=valHas(v.ID);if !ok||related&&!ordinary&&!r.value(f,v.ID){return bad()}
  }
  for _,pl:=range f.Places[1:]{
   if pl.Kind==IRPlaceBlank{continue}
   if pl.Type==0||int(pl.Type)>=len(p.Types)||p.Types[pl.Type].ID!=pl.Type{return bad()}
   if has(typ(pl.Type))&&!ordinary&&!r.place(f,pl.ID){return bad()}
  }
  for _,block:=range f.Blocks[1:]{
   for _,v:=range block.Term.Inputs{related,ok:=valHas(v);if !ok||related&&(!ordinary||block.Term.Kind!=IRReturn){return bad()}}
   for j,i:=range block.Instrs{
    used:=has(typ(i.Type))||has(typ(i.DeclaringReceiver))
    for _,ids:=range [][]IRValueID{i.Inputs,i.Results}{for _,v:=range ids{
     related,ok:=valHas(v);if !ok{return bad()};used=used||related
    }}
    if i.Callee!=0{related,ok:=valHas(i.Callee);if !ok{return bad()};used=used||related}
    for _,row:=range i.SelectCases{
     related,ok:=valHas(row.Channel);if !ok{return bad()};used=used||related||has(typ(row.ChannelType))
     if row.Send!=0{related,ok=valHas(row.Send);if !ok{return bad()};used=used||related}
    }
    for _,id:=range i.Places{
     if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return bad()}
     pl:=f.Places[id];used=used||has(typ(pl.Type))
     if pl.Parent!=0||pl.Base!=0||pl.Index!=0{
      // No complex aggregate or pointer is in the admitted type
      // inventory. A projected scalar complex carrier would contradict
      // that independent type check.
      if has(typ(pl.Type)){return bad()}
     }
    }
    if i.Symbol!=0{if int(i.Symbol)>=len(p.Symbols){return bad()};used=used||has(typ(p.Symbols[i.Symbol].Type))}
    if !used{continue}
    if !ordinary&&!r.at(f,block.ID,j,i){return bad()}
    switch i.Op{
    case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract:
    case IRBox,IRTypeAssert:
     if !typedIRComplexOrdinaryInterfaceSite(p,q,f,i){return bad()}
    case IRCall:
     if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone{return bad()}
     row:=p.Symbols[i.Symbol]
     if row.Kind==IRSymbolFunc{
      target,ok:=typedIRRegionDirectTarget(q.familyBindings,f,i);if !ok||!r.owns(target){return bad()}
     }else{
      if row.Kind!=IRSymbolBuiltin||types.Universe.Lookup(row.Name)!=row.Object{return bad()}
      switch row.Name{case "complex","real","imag","print","println":default:return bad()}
     }
    default:return bad()
    }
   }
  }
 }
 return true,nil
}
