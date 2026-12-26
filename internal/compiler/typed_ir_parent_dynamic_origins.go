package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Representation-equivalence is not a possible-dynamic-type relation. A
// comparison can inspect a payload only when both runtime tags agree. This
// separate monotone dataflow tracks actual checked interface SSA values,
// whole slots and direct callable result slots. Unknown projections or
// opaque sources become top, never an invented concrete tag.
type typedIRParentOriginNode struct{
 f *IRFunction
 value IRValueID
 slot IRSymbolID
 result int // positive, formal result index+1
}
type typedIRParentOriginRow struct{
 goType types.Type
 tags map[IRTypeID]bool // zero denotes nil interface, not typed-nil payload
 top bool
}
type typedIRParentOriginEdge struct{
 from,to typedIRParentOriginNode
 filter bool // checked interface assertion may discard non-implementing tags
}
type typedIRParentDynamicOrigins struct{
 p *IRProgram
 q *typedIRInterfacePlanner
 rows map[typedIRParentOriginNode]*typedIRParentOriginRow
 boxed map[IRTypeID]*typedIRDynamicType
 producer map[typedIRParentOriginNode]IRInstr
 concreteBoxes map[typedIRParentOriginNode]IRTypeID
}
func(o *typedIRParentDynamicOrigins) node(f *IRFunction,v IRValueID)typedIRParentOriginNode{
 if o==nil||f==nil||v==0{return typedIRParentOriginNode{}}
 n:=typedIRParentOriginNode{f:f,value:v}
 if o.rows[n]==nil{return typedIRParentOriginNode{}}
 return n
}
func(o *typedIRParentDynamicOrigins) slot(id IRSymbolID)typedIRParentOriginNode{
 if o==nil||id==0{return typedIRParentOriginNode{}}
 n:=typedIRParentOriginNode{slot:id}
 if o.rows[n]==nil{return typedIRParentOriginNode{}}
 return n
}
func(o *typedIRParentDynamicOrigins) result(f *IRFunction,j int)typedIRParentOriginNode{
 n:=typedIRParentOriginNode{f:f,result:j+1}
 if o==nil||o.rows[n]==nil{return typedIRParentOriginNode{}}
 return n
}
func(o *typedIRParentDynamicOrigins) possible(n typedIRParentOriginNode)map[IRTypeID]bool{
 if o==nil||o.rows[n]==nil{return nil}
 r:=o.rows[n];if !r.top{return r.tags}
 tags:=map[IRTypeID]bool{0:true}
 for id,d:=range o.boxed{if types.AssignableTo(d.Go,r.goType){tags[id]=true}}
 return tags
}
// Return only common possible nonnil dynamic types of the actual two
// operands. On different tags Go does not inspect either payload, even if
// one concrete type is not comparable. Aggregate field projections still
// use the independent conservative fallback until they have a checked
// field/index origin proof.
func(o *typedIRParentDynamicOrigins) common(f *IRFunction,i IRInstr)([]types.Type,bool){
 if o==nil||o.p==nil||f==nil||o.p.Function(f.Symbol)!=f||i.Op!=IRBinary||
  i.Token!=token.EQL&&i.Token!=token.NEQ||len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0{return nil,false}
 a,b:=o.node(f,i.Inputs[0]),o.node(f,i.Inputs[1])
 x,y:=o.rows[a],o.rows[b]
 if x==nil||y==nil||!types.AssignableTo(x.goType,y.goType)&&!types.AssignableTo(y.goType,x.goType){return nil,false}
 expr,src,_,ok:=typedIRWorkerLocalSource(o.q.familyBindings,f,i.Span,func(e ast.Expr)bool{v,ok:=e.(*ast.BinaryExpr);return ok&&v.Op==i.Token})
 if !ok||expr==nil||src==nil||src.Info==nil{return nil,false}
 orig:=expr.(*ast.BinaryExpr)
 result,e:=irInterfaceValueType(o.p,f,i.Results[0])
 if e!=nil||src.Info.TypeOf(orig)==nil||!types.Identical(src.Info.TypeOf(orig),result){return nil,false}
 operand:=func(expr ast.Expr,n typedIRParentOriginNode)bool{
  t:=src.Info.TypeOf(expr);r:=o.rows[n]
  if t==nil||r==nil{return false}
  if _,iface:=typedIRRuntimeInterface(t);iface{return types.Identical(t,r.goType)||types.AssignableTo(t,r.goType)}
  prod,ok:=o.producer[n];if !ok||prod.Op!=IRBox||prod.Span!=o.p.SpanNode(expr)||len(prod.Inputs)!=1{return false}
  actual,err:=irInterfaceValueType(o.p,f,prod.Inputs[0])
  return err==nil&&actual!=nil&&types.Identical(types.Default(t),types.Default(actual))&&types.AssignableTo(actual,r.goType)
 }
 if !operand(orig.X,a)||!operand(orig.Y,b){return nil,false}
 left,right:=o.possible(a),o.possible(b)
 if left==nil||right==nil{return nil,false}
 var same []types.Type
 for id:=range left{if id!=0&&right[id]{d:=o.boxed[id];if d==nil{return nil,false};same=append(same,d.Go)}}
 return same,true
}
func prepareTypedIRParentDynamicOrigins(p *IRProgram,q *typedIRInterfacePlanner)*typedIRParentDynamicOrigins{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
  q.familyBindings.Graph==nil||len(p.Packages)!=2||p.Entry==0||len(p.TestRoots)!=0||p.checkSourceSnapshot()!=nil||
  p.archiveSource!=nil||p.manualPlan!=nil||p.externalPlan!=nil||p.externalManualProvider!=nil||p.ownedV7!=nil||
  q.nativeReturned!=nil||q.nativeStringReader!=nil||q.nativeNumError!=nil{return nil}
 src:=p.SourcePackage(1);if src==nil||src.Type==nil||src.Info==nil||!src.Type.Complete()||len(src.Type.Imports())!=0{return nil}
 o:=&typedIRParentDynamicOrigins{p:p,q:q,rows:map[typedIRParentOriginNode]*typedIRParentOriginRow{},boxed:map[IRTypeID]*typedIRDynamicType{},producer:map[typedIRParentOriginNode]IRInstr{},concreteBoxes:map[typedIRParentOriginNode]IRTypeID{}}
 seen:=map[IRTypeID]bool{}
 for _,d:=range q.dynamic{
  if d==nil||d.Go==nil||d.ID==0||int(d.ID)>=len(p.Types)||p.Types[d.ID].ID!=d.ID||seen[d.ID]||
   !types.Identical(p.Types[d.ID].Go,d.Go)||d.Comparable!=types.Comparable(d.Go){return nil}
  seen[d.ID]=true;if q.boxed[d.ID]{o.boxed[d.ID]=d}
 }
 for id,v:=range q.boxed{if v&&!seen[id]{return nil}}
 typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
 iface:=func(t types.Type)bool{_,ok:=typedIRRuntimeInterface(t);return ok}
 add:=func(n typedIRParentOriginNode,t types.Type){
  if iface(t){o.rows[n]=&typedIRParentOriginRow{goType:t,tags:map[IRTypeID]bool{}}}
 }
 top:=func(n typedIRParentOriginNode){if r:=o.rows[n];r!=nil{r.top=true}}
 nilTag:=func(n typedIRParentOriginNode){if r:=o.rows[n];r!=nil{r.tags[0]=true}}
 for j,s:=range p.Symbols[1:]{
  if s.ID!=IRSymbolID(j+1){return nil}
  if s.Kind!=IRSymbolVar||!iface(typ(s.Type)){continue}
  n:=typedIRParentOriginNode{slot:s.ID};add(n,typ(s.Type));nilTag(n)
  if s.External||s.Package!=1{top(n)}
  if s.Global{
   v,ok:=s.Object.(*types.Var)
   if !ok||v.Pkg()!=src.Type||v.Parent()!=src.Type.Scope()||src.Type.Scope().Lookup(v.Name())!=v||
    !types.Identical(v.Type(),typ(s.Type)){top(n)}
  }
 }
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||f.Package!=1{return nil}
  for j,v:=range f.Values[1:]{
   if v.ID!=IRValueID(j+1)||v.Type==0||int(v.Type)>=len(p.Types)||p.Types[v.Type].ID!=v.Type{return nil}
   if t:=typ(v.Type);iface(t){add(typedIRParentOriginNode{f:f,value:v.ID},t)}
  }
  for j,id:=range f.Results{if id==0||int(id)>=len(p.Symbols){return nil};if t:=typ(p.Symbols[id].Type);iface(t){add(typedIRParentOriginNode{f:f,result:j+1},t)}}
  for _,ids:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range ids{top(o.slot(id))}}
 }
 edges:=[]typedIRParentOriginEdge{}
 copyEdge:=func(a,b typedIRParentOriginNode,filter bool){
  x,y:=o.rows[a],o.rows[b];if y==nil{return}
  if x==nil||!filter&&!types.AssignableTo(x.goType,y.goType){top(b);return}
  edges=append(edges,typedIRParentOriginEdge{a,b,filter})
 }
 plain:=func(f *IRFunction,id IRPlaceID)typedIRParentOriginNode{
  if id==0||int(id)>=len(f.Places){return typedIRParentOriginNode{}}
  pl:=f.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||
   pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||p.Symbols[pl.Symbol].Type!=pl.Type{return typedIRParentOriginNode{}}
  return o.slot(pl.Symbol)
 }
 canonical:=newTypedIRParentOriginTypeIndex(o.boxed)
 producers:=map[typedIRParentOriginNode]int{}
 var sliceLoads []typedIRParentSliceLoad
 callsSeen:=map[*IRFunction]bool{};unknownCallable:=false
 for _,f:=range p.Functions{
  for _,pl:=range f.Places[1:]{
   if pl.Symbol!=0&&o.rows[o.slot(pl.Symbol)]!=nil&&plain(f,pl.ID)==(typedIRParentOriginNode{}){top(o.slot(pl.Symbol))}
   if pl.Parent!=0{top(plain(f,pl.Parent))}
  }
  returned:=false
  for _,b:=range f.Blocks[1:]{
   if b.Term.Kind==IRReturn{
    returned=true
    for j,id:=range f.Results{
     dst:=o.result(f,j);if o.rows[dst]==nil{continue}
     if b.Term.UseResultSlots&&len(b.Term.Inputs)==0{copyEdge(o.slot(id),dst,false)
     }else if !b.Term.UseResultSlots&&len(b.Term.Inputs)==len(f.Results){copyEdge(o.node(f,b.Term.Inputs[j]),dst,false)
     }else{top(dst)}
    }
   }
   for _,i:=range b.Instrs{
    results:=[]typedIRParentOriginNode{}
    for _,id:=range i.Results{n:=o.node(f,id);if o.rows[n]!=nil{results=append(results,n);producers[n]++;o.producer[n]=i}}
    known:=false
    if i.Callee!=0{unknownCallable=true}
    switch i.Op{
    case IRBox:
     if len(i.Inputs)==1&&len(i.Results)==1&&len(i.Places)==0&&i.Symbol==0&&i.Callee==0&&len(results)==1{
      dst:=results[0]
      source,err:=irInterfaceValueType(p,f,i.Inputs[0]);target:=o.rows[dst].goType
      if err==nil&&source!=nil&&i.Type==f.Values[i.Results[0]].Type&&types.AssignableTo(source,target){
       if types.Identical(source,types.Typ[types.UntypedNil]){nilTag(dst);known=true
       }else if iface(source){copyEdge(o.node(f,i.Inputs[0]),dst,false);known=true
       }else if id:=canonical.lookup(types.Default(source));id!=0{ o.rows[dst].tags[id]=true;o.concreteBoxes[dst]=id;known=true
       }else{return nil} // a complete inventory must include every actual concrete box
      }
     }
     if len(results)!=0&&!known{return nil}
    case IRConvert:
     // Existing interface-to-interface representation changes preserve
     // tags. Any other concrete interface producer needs a real box row.
     if len(results)!=0{
      if len(i.Inputs)!=1||len(i.Results)!=1||len(results)!=1{return nil}
      src:=o.node(f,i.Inputs[0]);if o.rows[src]==nil{return nil}
      if !types.ConvertibleTo(o.rows[src].goType,o.rows[results[0]].goType){return nil}
      copyEdge(src,results[0],false);known=true
     }
    case IRZero:
     if len(i.Inputs)==0&&len(i.Results)==1&&len(i.Places)==0&&len(results)==1{nilTag(results[0]);known=true}
    case IRLoad:
     if len(i.Inputs)==0&&len(i.Results)==1&&len(i.Places)==1&&len(results)==1{
      if _,_,ok:=typedIRParentSliceElementPlace(p,f,i.Places[0]);ok{
       sliceLoads=append(sliceLoads,typedIRParentSliceLoad{f,i,results[0]})
      }else{copyEdge(plain(f,i.Places[0]),results[0],false)}
      known=true
     }
    case IRStore:
     if len(i.Inputs)==1&&len(i.Results)==0&&len(i.Places)==1{
      copyEdge(o.node(f,i.Inputs[0]),plain(f,i.Places[0]),false);known=true
     }
    case IRTypeAssert:
     if len(i.Inputs)==1&&len(i.Results)>=1&&len(i.Results)<=2&&len(i.Places)==0&&len(results)==1&&results[0]==o.node(f,i.Results[0]){
      if len(i.Results)==2{nilTag(results[0])}
      copyEdge(o.node(f,i.Inputs[0]),results[0],true);known=true
     }
    case IRCall:
     if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Kind==IRSymbolBuiltin&&
       p.Symbols[i.Symbol].Object==types.Universe.Lookup("recover"){return nil}
     if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Kind==IRSymbolFunc{
      if target,ok:=typedIRParentDirectTarget(q.familyBindings,f,i);ok{
       callsSeen[target]=true
       for j,id:=range target.Params{copyEdge(o.node(f,i.Inputs[j]),o.slot(id),false)}
       for j,id:=range i.Results{copyEdge(o.result(target,j),o.node(f,id),false)}
       known=true
      }else{
       if t:=p.Function(i.Symbol);t!=nil{for _,id:=range t.Params{top(o.slot(id))}}else{unknownCallable=true}
      }
     }else if i.Callee!=0{unknownCallable=true}
    case IRGo,IRGoClosure:
     if t:=p.Function(i.Symbol);t!=nil{for _,id:=range t.Params{top(o.slot(id))}}else{unknownCallable=true}
    case IRFuncRef,IRMethodRef,IRMakeClosure,IRCallInterface,IRGoIndirect,IRGoMethod,IRRangeFuncCall,IRDefer:unknownCallable=true
    case IRManualInvoke,IRManualInit,IRManualLocalResourceInvoke:return nil
    }
    // Unknown results cannot be taken as an empty possible-tag set.
    if !known{for _,n:=range results{top(n)}}
    // A whole root may be modified via an address/projection or a
    // different effect. Widen it rather than trusting its last store.
    if i.Op!=IRLoad&&i.Op!=IRStore{
     for _,id:=range i.Places{top(plain(f,id))}
    }
    if i.Op!=IRDeclare&&o.rows[o.slot(i.Symbol)]!=nil{top(o.slot(i.Symbol))}
   }
  }
  if !returned{for j:=range f.Results{top(o.result(f,j))}}
 }
 for _,f:=range p.Functions{
  if unknownCallable||!callsSeen[f]{for _,id:=range f.Params{top(o.slot(id))}}
 }
 for n:=range o.rows{if n.value!=0&&producers[n]!=1{top(n)}}
 if !typedIRParentSliceLoadOrigins(p,q,o,sliceLoads,copyEdge,top,nilTag){
  for _,load:=range sliceLoads{top(load.dst)}
 }
 // Finite monotone fixed point. Top propagates conservatively; a concrete
 // edge copies only tags assignable to the exact checked destination
 // (assertion failure is separately represented by nil).
 propagate:=func()bool{
  for changed:=true;changed;{
   changed=false
   for _,e:=range edges{
    a,b:=o.rows[e.from],o.rows[e.to];if a==nil||b==nil{return false}
    if b.top{continue}
    if a.top{b.top=true;changed=true;continue}
    for id:=range a.tags{
     if b.tags[id]{continue}
     if id!=0{
      d:=o.boxed[id];if d==nil{return false}
      if !types.AssignableTo(d.Go,b.goType){
       if e.filter{continue};b.top=true;changed=true;break
      }
     }
     b.tags[id]=true;changed=true
    }
   }
  }
  return true
 }
 if !propagate(){return nil}
 // An unseeded/cyclic component is not a proof of an impossible
 // runtime value. Widen it and propagate again rather than admitting
 // equality from an accidentally empty intersection.
 for n,r:=range o.rows{if len(r.tags)==0{top(n)}}
 if !propagate(){return nil}
 return o
}
