package compiler

import (
 "go/constant"
 "go/types"
)

// A header read from a finite, read-only checked slice backing may have a
// much smaller dynamic tag set than the program inventory. Keep backing
// allocation identity separate from the header SSA/slot copies. A slice
// view, write, address, unknown call/transport/capture or unknown alias
// invalidates the affected backing before any element origin is claimed.
type typedIRParentSliceLoad struct{ f *IRFunction; i IRInstr; dst typedIRParentOriginNode }
type typedIRParentSliceRow struct{
 goType types.Type
 roots map[typedIRParentOriginNode]bool
 top,unsafe,nilBacking bool
}
type typedIRParentSliceBacking struct{
 length int
 elem map[int]typedIRParentOriginNode // absent element is exact zero header
 unsafe bool
}
type typedIRParentSliceFlow struct{from,to typedIRParentOriginNode}

func typedIRParentInterfaceSlice(t types.Type)*types.Slice{
 if t==nil{return nil}
 s,ok:=types.Unalias(t).Underlying().(*types.Slice);if !ok{return nil}
 if _,iface:=typedIRRuntimeInterface(s.Elem());!iface{return nil}
 return s
}
func typedIRParentSliceElementPlace(p *IRProgram,f *IRFunction,id IRPlaceID)(IRValueID,IRValueID,bool){
 if p==nil||f==nil||p.Function(f.Symbol)!=f||id==0||int(id)>=len(f.Places){return 0,0,false}
 pl:=f.Places[id]
 if pl.ID!=id||pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Symbol!=0||pl.Base==0||pl.Index==0||len(pl.Field)!=0||
  pl.Type==0||int(pl.Type)>=len(p.Types)||p.Types[pl.Type].ID!=pl.Type{return 0,0,false}
 base,e:=irInterfaceValueType(p,f,pl.Base);idx,e2:=irInterfaceValueType(p,f,pl.Index)
 slice:=typedIRParentInterfaceSlice(base)
 if e!=nil||e2!=nil||slice==nil||idx==nil||!types.Identical(slice.Elem(),p.Types[pl.Type].Go){return 0,0,false}
 kind,ok:=types.Unalias(idx).Underlying().(*types.Basic)
 if !ok||kind.Info()&types.IsInteger==0{return 0,0,false}
 return pl.Base,pl.Index,true
}

func typedIRParentSliceLoadOrigins(p *IRProgram,q *typedIRInterfacePlanner,o *typedIRParentDynamicOrigins,
 loads []typedIRParentSliceLoad,copyTag func(typedIRParentOriginNode,typedIRParentOriginNode,bool),
 topTag,nilTag func(typedIRParentOriginNode))bool{
 if len(loads)==0{return true}
 if p==nil||q==nil||o==nil||o.p!=p||o.q!=q||q.familyBindings==nil||q.familyBindings.Program!=p{return false}
 rows:=map[typedIRParentOriginNode]*typedIRParentSliceRow{}
 backs:=map[typedIRParentOriginNode]*typedIRParentSliceBacking{}
 flow:=[]typedIRParentSliceFlow{}
 value:=func(f *IRFunction,v IRValueID)typedIRParentOriginNode{n:=typedIRParentOriginNode{f:f,value:v};if rows[n]==nil{return typedIRParentOriginNode{}};return n}
 slot:=func(v IRSymbolID)typedIRParentOriginNode{n:=typedIRParentOriginNode{slot:v};if rows[n]==nil{return typedIRParentOriginNode{}};return n}
 result:=func(f *IRFunction,j int)typedIRParentOriginNode{n:=typedIRParentOriginNode{f:f,result:j+1};if rows[n]==nil{return typedIRParentOriginNode{}};return n}
 typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
 add:=func(n typedIRParentOriginNode,t types.Type){
  if typedIRParentInterfaceSlice(t)!=nil{rows[n]=&typedIRParentSliceRow{goType:t,roots:map[typedIRParentOriginNode]bool{}}}
 }
 top:=func(n typedIRParentOriginNode){if r:=rows[n];r!=nil{r.top=true}}
 unsafe:=func(n typedIRParentOriginNode){if r:=rows[n];r!=nil{r.unsafe=true}}
 nilBacking:=func(n typedIRParentOriginNode){if r:=rows[n];r!=nil{r.nilBacking=true}}
 edge:=func(a,b typedIRParentOriginNode){
  x,y:=rows[a],rows[b];if y==nil{return}
  if x==nil||!types.AssignableTo(x.goType,y.goType){top(b);unsafe(a);return}
  flow=append(flow,typedIRParentSliceFlow{a,b})
 }
 // Header variables are actual symbol identities. No package-global slice
 // summary is granted by this first local backing proof.
 for _,sy:=range p.Symbols[1:]{if sy.Kind==IRSymbolVar&&typedIRParentInterfaceSlice(typ(sy.Type))!=nil{
  n:=typedIRParentOriginNode{slot:sy.ID};add(n,typ(sy.Type))
  if sy.Global||sy.External{top(n);unsafe(n)}
 }}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return false}
  for _,v:=range f.Values[1:]{add(typedIRParentOriginNode{f:f,value:v.ID},typ(v.Type))}
  for _,id:=range f.Locals{nilBacking(slot(id))}
  for j,id:=range f.Results{
   if id==0||int(id)>=len(p.Symbols){return false}
   add(typedIRParentOriginNode{f:f,result:j+1},typ(p.Symbols[id].Type))
   nilBacking(slot(id))
  }
  for _,ids:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range ids{top(slot(id));unsafe(slot(id))}}
 }
 plain:=func(f *IRFunction,id IRPlaceID)typedIRParentOriginNode{
  if id==0||int(id)>=len(f.Places){return typedIRParentOriginNode{}}
  pl:=f.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||
   pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||p.Symbols[pl.Symbol].Type!=pl.Type{return typedIRParentOriginNode{}}
  return slot(pl.Symbol)
 }
 producer:=map[typedIRParentOriginNode]int{}
 constants:=map[struct{f *IRFunction;v IRValueID}]int{}
 constantCount:=map[struct{f *IRFunction;v IRValueID}]int{}
 callsSeen:=map[*IRFunction]bool{};unknownCallable:=false
 for _,f:=range p.Functions{
  for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
   for _,v:=range i.Results{
    k:=struct{f *IRFunction;v IRValueID}{f,v};constantCount[k]++
    if i.Op==IRConst&&len(i.Results)==1&&len(i.Inputs)==0&&len(i.Places)==0&&i.Constant!=nil&&i.Constant.Kind()==constant.Int{
     if n,ok:=constant.Int64Val(i.Constant);ok&&n>=0&&n<=256{constants[k]=int(n)}
    }
   }
  }}
  for _,pl:=range f.Places[1:]{
   if pl.Symbol!=0&&rows[slot(pl.Symbol)]!=nil&&plain(f,pl.ID)==(typedIRParentOriginNode{}){top(slot(pl.Symbol));unsafe(slot(pl.Symbol))}
   if pl.Parent!=0{n:=plain(f,pl.Parent);if rows[n]!=nil{top(n);unsafe(n)}}
  }
  returned:=false
  for _,b:=range f.Blocks[1:]{
   if b.Term.Kind==IRReturn{
    returned=true
    for j,id:=range f.Results{
     dst:=result(f,j);if rows[dst]==nil{continue}
     if b.Term.UseResultSlots&&len(b.Term.Inputs)==0{edge(slot(id),dst)
     }else if !b.Term.UseResultSlots&&len(b.Term.Inputs)==len(f.Results){edge(value(f,b.Term.Inputs[j]),dst)
     }else{top(dst)}
    }
   }else{for _,v:=range b.Term.Inputs{unsafe(value(f,v))}}
   for _,i:=range b.Instrs{
    var results []typedIRParentOriginNode
    for _,v:=range i.Results{n:=value(f,v);if rows[n]!=nil{results=append(results,n);producer[n]++}}
    known,readOnly:=false,false
    if i.Callee!=0{unknownCallable=true}
    switch i.Op{
    case IRComposite:
     if len(results)==1&&len(i.Results)==1&&len(i.Places)==0&&i.Type==f.Values[i.Results[0]].Type&&
      i.Index>=0&&i.Index<=256&&len(i.CompositeKeys)==len(i.Inputs){
      dst:=results[0];s:=typedIRParentInterfaceSlice(rows[dst].goType)
      if s!=nil{
       alloc:=&typedIRParentSliceBacking{length:i.Index,elem:map[int]typedIRParentOriginNode{}}
       ok:=true
       for j,path:=range i.CompositeKeys{
        n:=o.node(f,i.Inputs[j])
        if len(path)!=1||path[0]<0||path[0]>=i.Index||alloc.elem[path[0]]!=(typedIRParentOriginNode{})||
         o.rows[n]==nil||!types.Identical(o.rows[n].goType,s.Elem()){ok=false;break}
        alloc.elem[path[0]]=n
       }
       if ok&&backs[dst]==nil{backs[dst]=alloc;rows[dst].roots[dst]=true;known=true}
      }
     }
    case IRZero:
     if len(results)==1&&len(i.Results)==1&&len(i.Inputs)==0&&len(i.Places)==0{nilBacking(results[0]);known=true}
    case IRLoad:
     if len(results)==1&&len(i.Results)==1&&len(i.Inputs)==0&&len(i.Places)==1{edge(plain(f,i.Places[0]),results[0]);known=true}
     if len(i.Inputs)==0&&len(i.Results)==1&&len(i.Places)==1{
      if base,_,ok:=typedIRParentSliceElementPlace(p,f,i.Places[0]);ok&&rows[value(f,base)]!=nil{readOnly=true}
     }
    case IRStore:
     if len(i.Inputs)==1&&len(i.Results)==0&&len(i.Places)==1{
      dst:=plain(f,i.Places[0])
      if rows[dst]!=nil{edge(value(f,i.Inputs[0]),dst);known=true;readOnly=true}
     }
    case IRConvert:
     if len(results)==1&&len(i.Results)==1&&len(i.Inputs)==1&&len(i.Places)==0{
      src,dst:=value(f,i.Inputs[0]),results[0]
      if rows[src]!=nil{
       a,b:=typedIRParentInterfaceSlice(rows[src].goType),typedIRParentInterfaceSlice(rows[dst].goType)
       if a!=nil&&b!=nil&&types.Identical(a.Elem(),b.Elem())&&types.ConvertibleTo(rows[src].goType,rows[dst].goType){
        // Header conversion preserves exact backing, although defined
        // slice names need not be assignable to each other.
        flow=append(flow,typedIRParentSliceFlow{src,dst});known=true;readOnly=true
       }
      }
     }
    case IRLen,IRCap:readOnly=true
    case IRCall:
     if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Kind==IRSymbolFunc{
      if target,ok:=typedIRParentDirectTarget(q.familyBindings,f,i);ok{
       callsSeen[target]=true
       for j,id:=range target.Params{edge(value(f,i.Inputs[j]),slot(id))}
       for j,id:=range i.Results{edge(result(target,j),value(f,id))}
       known=true;readOnly=true
      }else if t:=p.Function(i.Symbol);t!=nil{for _,id:=range t.Params{top(slot(id));unsafe(slot(id))}}else{unknownCallable=true}
     }
    case IRGo,IRGoClosure:
     if t:=p.Function(i.Symbol);t!=nil{for _,id:=range t.Params{top(slot(id));unsafe(slot(id))}}else{unknownCallable=true}
    case IRFuncRef,IRMethodRef,IRMakeClosure,IRCallInterface,IRGoIndirect,IRGoMethod,IRRangeFuncCall,IRDefer:unknownCallable=true
    }
    if !known{for _,n:=range results{top(n)}}
    if !readOnly{for _,v:=range i.Inputs{unsafe(value(f,v))}}
    if i.Op!=IRDeclare&&rows[slot(i.Symbol)]!=nil{top(slot(i.Symbol));unsafe(slot(i.Symbol))}
    for _,id:=range i.Places{
     if id==0||int(id)>=len(f.Places){return false}
     pl:=f.Places[id]
     if n:=plain(f,id);rows[n]!=nil&&i.Op!=IRLoad&&i.Op!=IRStore{top(n);unsafe(n)}
     if rows[value(f,pl.Base)]!=nil&&!readOnly{unsafe(value(f,pl.Base))}
    }
    for _,sc:=range i.SelectCases{unsafe(value(f,sc.Channel));unsafe(value(f,sc.Send))}
   }
  }
  if !returned{for j:=range f.Results{top(result(f,j))}}
 }
 for _,f:=range p.Functions{if unknownCallable||!callsSeen[f]{
  for _,id:=range f.Params{top(slot(id));unsafe(slot(id))}
  if unknownCallable{for j:=range f.Results{unsafe(result(f,j))}}
 }}
 for n:=range rows{if n.value!=0&&producer[n]!=1{top(n);unsafe(n)}}
 // All unchecked producers are top. For exact aliases, backing IDs
 // flow monotonically across whole slice copies and checked calls.
 propagate:=func()bool{
  for changed:=true;changed;{
   changed=false
   for _,e:=range flow{
    a,b:=rows[e.from],rows[e.to];if a==nil||b==nil{return false}
    if a.top&&!b.top{b.top=true;changed=true}
    if a.nilBacking&&!b.nilBacking{b.nilBacking=true;changed=true}
    for root:=range a.roots{if !b.roots[root]{b.roots[root]=true;changed=true}}
   }
  }
  return true
 }
 if !propagate(){return false}
 for n,r:=range rows{if len(r.roots)==0&&!r.nilBacking{top(n)}}
 if !propagate(){return false}
 // A potentially mutating/escaping unknown alias could reach any
 // tracked backing; conservatively widen all rather than infer a
 // pointer identity. Known aliases invalidate only their exact roots.
 for _,r:=range rows{if r.unsafe{
  if r.top{for _,a:=range backs{a.unsafe=true}}
  for root:=range r.roots{a:=backs[root];if a==nil{return false};a.unsafe=true}
 }}
 for _,load:=range loads{
  i,f:=load.i,load.f
  if f==nil||o.rows[load.dst]==nil||i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1||load.dst!=o.node(f,i.Results[0]){return false}
  base,index,ok:=typedIRParentSliceElementPlace(p,f,i.Places[0])
  k:=struct{f *IRFunction;v IRValueID}{f,index};n,known:=constants[k]
  row:=rows[value(f,base)]
  if !ok||!known||constantCount[k]!=1||row==nil||row.top||len(row.roots)==0{topTag(load.dst);continue}
  good:=true
  for root:=range row.roots{
   a:=backs[root]
   if a==nil||a.unsafe||n>=a.length{good=false;break}
  }
  if !good{topTag(load.dst);continue}
  // A nil header has no successful indexed load. A known nonnil
  // backing supplies the actual result tag; this does not grant any
  // new behavior for nil/out-of-range indexing itself.
  for root:=range row.roots{
   a:=backs[root]
   if src,ok:=a.elem[n];ok{copyTag(src,load.dst,false)}else{nilTag(load.dst)}
  }
 }
 return true
}
