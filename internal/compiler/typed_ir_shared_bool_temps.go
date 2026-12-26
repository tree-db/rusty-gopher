package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Untyped boolean expressions have no source-addressable storage, but the
// common short-circuit CFG builder materializes one private temporary. The
// shared renderer can use an ordinary bool for that exact temporary. Do not
// permit any new Go untyped variable, field, pointer, channel, or capture.
type typedIRSharedBoolTemps struct{
 slots map[*IRFunction]map[IRSymbolID]bool
 places map[*IRFunction]map[IRPlaceID]bool
}

func prepareTypedIRSharedBoolTemps(p *IRProgram,q *typedIRInterfacePlanner)*typedIRSharedBoolTemps{
 out:=&typedIRSharedBoolTemps{slots:map[*IRFunction]map[IRSymbolID]bool{},places:map[*IRFunction]map[IRPlaceID]bool{}}
 if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p{return out}
 untyped:=types.Typ[types.UntypedBool]
 var owners=map[IRSymbolID]*IRFunction{}
 ambiguous:=map[IRSymbolID]bool{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return out}
  for _,id:=range f.Locals{
   if id==0||int(id)>=len(p.Symbols){return out}
   if owners[id]!=nil{ambiguous[id]=true};owners[id]=f
  }
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range ids{ambiguous[id]=true}}
 }
 for id,f:=range owners{
  sym:=p.Symbols[id]
  if ambiguous[id]||sym.ID!=id||sym.Kind!=IRSymbolVar||sym.Object!=nil||sym.Global||sym.External||sym.Package!=f.Package||
   sym.Type==0||int(sym.Type)>=len(p.Types)||p.Types[sym.Type].ID!=sym.Type||!types.Identical(p.Types[sym.Type].Go,untyped){continue}
  expr,src,_,ok:=typedIRWorkerLocalSource(q.familyBindings,f,sym.Span,func(e ast.Expr)bool{
   b,ok:=e.(*ast.BinaryExpr);return ok&&(b.Op==token.LAND||b.Op==token.LOR)
  })
  if !ok||expr==nil||src==nil||src.Info==nil{continue}
  actual:=src.Info.TypeOf(expr);if actual==nil||!types.Identical(actual,untyped){continue}
  roots:=map[IRPlaceID]bool{}
  good:=true
  for _,pl:=range f.Places[1:]{
   if pl.Symbol!=id{continue}
   if pl.ID==0||int(pl.ID)>=len(f.Places)||pl.Span!=sym.Span||pl.Kind!=IRPlaceSymbol||pl.Type!=sym.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{good=false;break}
   if roots[pl.ID]{good=false;break};roots[pl.ID]=true
  }
  if !good||len(roots)==0{continue}
  for _,pl:=range f.Places[1:]{if roots[pl.Parent]{good=false;break}}
  if !good{continue}
  val:=func(v IRValueID)bool{return v!=0&&int(v)<len(f.Values)&&f.Values[v].ID==v&&f.Values[v].Type==sym.Type}
  declares,stores,loads:=0,0,0
  for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
   if i.Symbol==id {
    if i.Op!=IRDeclare||i.Type!=sym.Type||i.Span!=sym.Span||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{good=false}
    declares++
   }
   for _,pl:=range i.Places{
    if !roots[pl]{continue}
    if i.Span!=sym.Span||len(i.Places)!=1||i.Symbol!=0||i.Callee!=0{good=false;continue}
    switch{
    case i.Op==IRStore&&len(i.Inputs)==1&&val(i.Inputs[0])&&len(i.Results)==0:stores++
    case i.Op==IRLoad&&len(i.Inputs)==0&&len(i.Results)==1&&val(i.Results[0]):loads++
    default:good=false
    }
   }
  }}
  // The common builder declares once, initializes to zero, writes the
  // skip/RHS arms exactly once each and loads the joined result once.
  if !good||declares!=1||stores!=3||loads!=1{continue}
  if out.slots[f]==nil{out.slots[f]=map[IRSymbolID]bool{}}
  if out.places[f]==nil{out.places[f]=map[IRPlaceID]bool{}}
  out.slots[f][id]=true
  for pl:=range roots{out.places[f][pl]=true}
 }
 return out
}
