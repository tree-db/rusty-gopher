package compiler

import (
 "go/ast"
 "go/types"
 "reflect"
)

// The existing dynamic origin analysis is a may-tag set. The zero tag
// seeded for a local slot must not simply be discarded on a later
// load. This separate, transaction-local must proof only observes an
// actual unaliased local interface cell; it never refines its concrete
// possible tags, grants alias ownership, or proves a pointer payload
// inside an interface nonnil.
type typedIRRegionLocalNonnilKey struct{f *IRFunction;slot IRSymbolID}
type typedIRRegionLocalNonnilRow struct{loads map[IRValueID]bool;ok bool}
type typedIRRegionLocalNonnil struct{
 b *typedIRInstanceBindings
 o *typedIRParentDynamicOrigins
 cache map[typedIRRegionLocalNonnilKey]typedIRRegionLocalNonnilRow
 ownershipBuilt bool
 ownership *typedIRRegionLocalNonnilOwnershipCensus
}

// One exact physical program census for the immutable local-proof
// transaction. Slot ownership and OTHER-frame physical references are
// independent of the selected load and CFG. Retain every old rejection
// (including receiver/formals/captures and duplicate local entries)
// while computing them once instead of rescanning all frames per slot.
type typedIRRegionLocalNonnilOwnershipRow struct{
 localCount int
 localOwner *IRFunction
 prohibited bool
 physicalOwner *IRFunction
 multiplePhysicalOwners bool
}
type typedIRRegionLocalNonnilOwnershipCensus struct{
 p *IRProgram
 rows map[IRSymbolID]typedIRRegionLocalNonnilOwnershipRow
}
func prepareTypedIRRegionLocalNonnilOwnership(p *IRProgram)*typedIRRegionLocalNonnilOwnershipCensus{
 if p==nil{return nil}
 out:=&typedIRRegionLocalNonnilOwnershipCensus{p:p,rows:map[IRSymbolID]typedIRRegionLocalNonnilOwnershipRow{}}
 for _,f:=range p.Functions{
  if f==nil{return nil}
  forbid:=func(id IRSymbolID){
   if id==0{return}
   row:=out.rows[id];row.prohibited=true;out.rows[id]=row
  }
  forbid(f.Receiver)
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range ids{forbid(id)}}
  for _,id:=range f.Locals{
   if id==0{continue}
   row:=out.rows[id];if row.localCount==0{row.localOwner=f};row.localCount++;out.rows[id]=row
  }
  physical:=func(id IRSymbolID){
   if id==0{return}
   row:=out.rows[id]
   if row.physicalOwner==nil{row.physicalOwner=f}else if row.physicalOwner!=f{row.multiplePhysicalOwners=true}
   out.rows[id]=row
  }
  // Keep the original full physical census, including sentinel rows
  // and blocks. Only an exact owner frame may use this local symbol.
  for _,pl:=range f.Places{physical(pl.Symbol)}
  for _,block:=range f.Blocks{for _,i:=range block.Instrs{physical(i.Symbol)}}
 }
 return out
}
func(x *typedIRRegionLocalNonnilOwnershipCensus) allows(p *IRProgram,f *IRFunction,id IRSymbolID)bool{
 if x==nil||p==nil||x.p!=p||f==nil||id==0{return false}
 row,ok:=x.rows[id]
 return ok&&!row.prohibited&&row.localCount==1&&row.localOwner==f&&!row.multiplePhysicalOwners&&
    (row.physicalOwner==nil||row.physicalOwner==f)
}

func newTypedIRRegionLocalNonnil(b *typedIRInstanceBindings,o *typedIRParentDynamicOrigins)*typedIRRegionLocalNonnil{
 if b==nil||b.Program==nil||o==nil||o.p!=b.Program||o.q==nil||o.q.familyBindings!=b{return nil}
 return &typedIRRegionLocalNonnil{b:b,o:o,cache:map[typedIRRegionLocalNonnilKey]typedIRRegionLocalNonnilRow{}}
}

// Rejoin the actual sampled receiver place with its original source
// variable. The load instruction itself can carry the full call span;
// the place has the actual receiver expression's checked source span.
// No projected receiver or slot reached through a pointer is admitted.
func(x *typedIRRegionLocalNonnil) receiver(f *IRFunction,src *Package,expr ast.Expr,v IRValueID,prod IRInstr)bool{
 if x==nil||x.b==nil||x.o==nil||f==nil||src==nil||src.Info==nil||src.Type==nil||
    prod.Op!=IRLoad||len(prod.Inputs)!=0||len(prod.Results)!=1||prod.Results[0]!=v||len(prod.Places)!=1{return false}
 p:=x.b.Program
 ident,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return false}
 obj,ok:=src.Info.Uses[ident].(*types.Var)
 if !ok||obj.Pkg()!=src.Type||obj.Parent()==nil||obj.Parent()==src.Type.Scope(){return false}
 owner,inst:=typedIRMethodSiteSourceOwner(x.b,f,ident)
 if owner!=src||inst==nil||inst.ID!=f.Instance{return false}
 id:=x.b.locals[f.Instance][obj]
 if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object!=obj{return false}
 sy:=p.Symbols[id];placeID:=prod.Places[0]
 if placeID==0||int(placeID)>=len(f.Places){return false}
 place:=f.Places[placeID]
 if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=id||place.Parent!=0||place.Base!=0||place.Index!=0||
    len(place.Field)!=0||place.Type!=sy.Type||
    place.Span!=p.SpanNode(expr)&&place.Span!=p.SpanNode(ident){return false}
 actual,err:=x.b.Graph.ActualType(f.Instance,obj.Type())
 if err!=nil||!typedIRMethodSiteIdentical(actual,typedIRMethodSiteType(p,sy.Type))||
    !typedIRMethodSiteIdentical(actual,typedIRMethodSiteValueType(p,f,v)){return false}
 node:=x.o.node(f,v)
 if !reflect.DeepEqual(x.o.producer[node],prod){return false}
 key:=typedIRRegionLocalNonnilKey{f,id}
 row,known:=x.cache[key]
 if !known{
  loads,ok:=x.slotLoads(f,id)
  row=typedIRRegionLocalNonnilRow{loads:loads,ok:ok}
  x.cache[key]=row
 }
 return row.ok&&row.loads[v]
}

type typedIRRegionLocalNonnilSite struct{block IRBlockID;index int}
type typedIRRegionLocalNonnilEffect struct{op IROp;value IRValueID;nonnil bool}
type typedIRRegionLocalNonnilState uint8
const(
 typedIRRegionLocalUndeclared typedIRRegionLocalNonnilState=iota+1
 typedIRRegionLocalMayNil
 typedIRRegionLocalDefinitelyNonnil
)

// Complete physical whole-slot use and owner census, followed by a
// finite three-state CFG check over actual dynamic declaration/store/load
// order. A declaration resets on every loop visit. A load must see a
// declared nonnil header on EVERY reachable arrival; an unreachable
// load is not a proof. No branch correlation/inferred narrowing.
func(x *typedIRRegionLocalNonnil) slotLoads(f *IRFunction,id IRSymbolID)(map[IRValueID]bool,bool){
 fail:=func()(map[IRValueID]bool,bool){return nil,false}
 p:=x.b.Program
 if f==nil||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||len(f.Places)==0||len(f.Blocks)<2||
    id==0||int(id)>=len(p.Symbols)||
    !typedIRStaticCallableFamilyBody(x.b,f){return fail()}
 if f.Blocks[0].ID!=0||len(f.Blocks[0].Instrs)!=0||len(f.Blocks[0].Term.Inputs)!=0||len(f.Blocks[0].Term.Targets)!=0||
    f.Places[0].ID!=0||f.Places[0].Symbol!=0||f.Places[0].Parent!=0||f.Places[0].Base!=0||f.Places[0].Index!=0||len(f.Places[0].Field)!=0{return fail()}
 sy:=p.Symbols[id]
 obj,ok:=sy.Object.(*types.Var)
 typ:=typedIRMethodSiteType(p,sy.Type)
 iface,okIface:=typedIRRuntimeInterface(typ)
 if sy.ID!=id||sy.Kind!=IRSymbolVar||sy.Global||sy.External||!ok||!okIface||iface.NumMethods()==0||
    x.b.locals[f.Instance][obj]!=id{return fail()}
 if !x.ownershipBuilt{x.ownership=prepareTypedIRRegionLocalNonnilOwnership(p);x.ownershipBuilt=true}
 if !x.ownership.allows(p,f,id){return fail()}
 roots:=map[IRPlaceID]bool{}
 for j,pl:=range f.Places[1:]{
  if pl.ID!=IRPlaceID(j+1){return fail()}
  if pl.Symbol!=id{continue}
  if pl.Kind!=IRPlaceSymbol||pl.Type!=sy.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail()}
  roots[pl.ID]=true
 }
 if len(roots)==0{return fail()}
 for _,pl:=range f.Places[1:]{if roots[pl.Parent]{return fail()}}
 effects:=map[typedIRRegionLocalNonnilSite]typedIRRegionLocalNonnilEffect{}
 declarations:=0
 loads:=map[IRValueID]bool{}
 for j,block:=range f.Blocks[1:]{
  if block.ID!=IRBlockID(j+1){return fail()}
  for k,i:=range block.Instrs{
   site:=typedIRRegionLocalNonnilSite{block.ID,k}
   if i.Symbol==id{
    if i.Op!=IRDeclare||i.Type!=sy.Type||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0||i.Callee!=0{return fail()}
    declarations++;effects[site]=typedIRRegionLocalNonnilEffect{op:IRDeclare}
   }
   touches:=false
   for _,pl:=range i.Places{if roots[pl]{touches=true}}
   if !touches{continue}
   if len(i.Places)!=1||i.Symbol!=0||i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||
      i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.SelectCases)!=0{return fail()}
   switch i.Op{
   case IRLoad:
    if i.Type!=sy.Type||len(i.Inputs)!=0||len(i.Results)!=1{return fail()}
    v:=i.Results[0];row:=x.o.rows[x.o.node(f,v)]
    if row==nil||loads[v]||!types.Identical(row.goType,typ)||!reflect.DeepEqual(x.o.producer[x.o.node(f,v)],i){return fail()}
    loads[v]=true;effects[site]=typedIRRegionLocalNonnilEffect{op:IRLoad,value:v}
   case IRStore:
    if i.Type!=0||len(i.Inputs)!=1||len(i.Results)!=0{return fail()}
    row:=x.o.rows[x.o.node(f,i.Inputs[0])]
    if row==nil||!types.Identical(row.goType,typ){return fail()}
    nonnil:=!row.top&&len(row.tags)!=0
    for tag,on:=range row.tags{if !on||tag==0{nonnil=false}}
    effects[site]=typedIRRegionLocalNonnilEffect{op:IRStore,nonnil:nonnil}
   default:return fail()
   }
  }
 }
 if declarations!=1||len(loads)==0{return fail()}
 reachable,ok:=typedIRStaticCallableReach(f,0);if !ok{return fail()}
 type arrival struct{block IRBlockID;state typedIRRegionLocalNonnilState}
 todo:=[]arrival{{f.Entry,typedIRRegionLocalUndeclared}}
 seen:=map[arrival]bool{}
 masks:=map[IRValueID]uint8{}
 for len(todo)>0{
  a:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if seen[a]{continue}
  if !reachable[a.block]{return fail()}
  seen[a]=true;state:=a.state
  block:=f.Blocks[a.block]
  for j:=range block.Instrs{
   effect,ok:=effects[typedIRRegionLocalNonnilSite{a.block,j}];if !ok{continue}
   switch effect.op{
   case IRDeclare:state=typedIRRegionLocalMayNil
   case IRStore:
    if state==typedIRRegionLocalUndeclared{return fail()}
    state=typedIRRegionLocalMayNil
    if effect.nonnil{state=typedIRRegionLocalDefinitelyNonnil}
   case IRLoad:
    if state==typedIRRegionLocalUndeclared{return fail()}
    masks[effect.value]|=1<<state
   }
  }
  for _,target:=range block.Term.Targets{todo=append(todo,arrival{target,state})}
 }
 result:=map[IRValueID]bool{}
 for v:=range loads{if masks[v]==1<<typedIRRegionLocalDefinitelyNonnil{result[v]=true}}
 return result,true
}
