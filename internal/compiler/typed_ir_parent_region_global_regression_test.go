package compiler

import ("go/types";"strings";"testing")

// Common source-only witnesses for earlier deliberately conservative
// scalar-specialized fixtures that now compose with the generic region.
// These assert the actual replacement proof, not an unconditional flip
// from refusal to success.
type typedIRGlobalRegionRegression struct{
 t *testing.T
 p *IRProgram
 q *typedIRInterfacePlanner
 shared *typedIRSharedPointerPlan
 r *typedIRParentRegion
 globals map[string]IRSymbolID
}
func requireTypedIRGlobalRegionRegression(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan,err error,names ...string)*typedIRGlobalRegionRegression{
 t.Helper()
 if err!=nil||shared==nil||!shared.region.globalScope()||shared.parentCalls!=nil||shared.parentMaps!=nil{t.Fatalf("missing independent global-region proof: %v",err)}
 w:=&typedIRGlobalRegionRegression{t:t,p:p,q:q,shared:shared,r:shared.region,globals:map[string]IRSymbolID{}}
 for _,id:=range p.Packages[1].Globals{if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v.Name()!="_"{w.globals[v.Name()]=id}}
 for _,name:=range names{
  id:=w.globals[name]
  if id==0||w.r.census.roots[id]==nil||!w.r.globalSlot(id)||shared.workerGlobals.allows(id){t.Fatal("actual root did not remain ordinary",name)}
 }
 return w
}
func(w *typedIRGlobalRegionRegression) fn(name string)*IRFunction{
 w.t.Helper();var found *IRFunction
 for _,f:=range w.p.Functions{if v,ok:=w.p.Symbols[f.Symbol].Object.(*types.Func);ok&&v.Name()==name{if found!=nil{w.t.Fatal("duplicate actual source function",name)};found=f}}
 if found==nil{w.t.Fatal("missing actual source function",name)}
 return found
}
func(w *typedIRGlobalRegionRegression) call(caller,target *IRFunction,reference bool){
 w.t.Helper()
 if !w.r.owns(target){w.t.Fatal("target did not retain ordinary representation",target.Symbol)}
 found,ref:=false,false
 for _,block:=range caller.Blocks[1:]{for j,i:=range block.Instrs{
  f,ok:=typedIRRegionDirectTarget(w.q.familyBindings,caller,i);if !ok||f!=target{continue}
  if !w.r.owns(caller)&&!w.r.at(caller,block.ID,j,i){w.t.Fatal("actual ordinary helper call crossed representation")}
  for _,ids:=range [][]IRValueID{i.Inputs,i.Results}{for _,v:=range ids{
   t,e:=irInterfaceValueType(w.p,caller,v);if e!=nil{w.t.Fatal(e)}
   if !typedIRRegionCommonValue(t,w.p.GoSizes,map[types.Type]bool{}){
    ref=true;if !w.r.owns(caller)&&!w.r.value(caller,v){w.t.Fatal("actual reference ABI value lost ordinary ownership")}
   }
  }}
  found=true
 }}
 if !found||reference&&!ref{w.t.Fatal("missing actual required helper call/reference edge",target.Symbol)}
}
func(w *typedIRGlobalRegionRegression) op(f *IRFunction,kind IROp,check func(IRInstr)bool){
 w.t.Helper();found:=false
 for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
  if i.Op!=kind||check!=nil&&!check(i){continue}
  if !w.r.owns(f)&&!w.r.at(f,b.ID,j,i){w.t.Fatal("actual ordinary operation crossed region",kind)}
  found=true
 }}
 if !found{w.t.Fatal("missing actual ordinary operation",kind)}
}
func(w *typedIRGlobalRegionRegression) emit(markers ...string){
 w.t.Helper();if err:=emitTypedIR(w.p,w.q);err!=nil{w.t.Fatal(err)}
 rs:=string(w.p.Compiler.files["src/go/program.rs"])
 for _,m:=range append([]string{"crate::go_memory::Place<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"},markers...){if !strings.Contains(rs,m){w.t.Fatal("missing actual emitted carrier "+m)}}
 if strings.Contains(rs,"SharedPlace<crate::go_map::Map<")||strings.Contains(rs,"SharedPlace<crate::go_interface::InterfaceValue>"){w.t.Fatal("ordinary map/header entered shared Place carrier")}
}
func typedIRRegionRegressionOrigin(o *typedIRParentDynamicOrigins,f *IRFunction,v IRValueID,want types.Type)bool{
 actual:=o.rows[o.node(f,v)];if actual==nil||actual.top{return false}
 found:=0
 for id,set:=range actual.tags{if !set||id==0{continue};d:=o.boxed[id];if d==nil||!types.Identical(d.Go,want){return false};found++}
 return found==1
}
// Follow only the checked physical whole-slot chain needed by these source
// controls. A load is not treated as a literal nil, and a typed nil pointer
// must use a real concrete shared descriptor with a zero pointer payload.
type typedIRRegionRegressionSendOrigin struct{dynamic IRTypeID;loaded,zeroPointer bool}
func(w *typedIRGlobalRegionRegression) producer(f *IRFunction,v IRValueID)(IRInstr,IRBlockID,int,bool){
 var found IRInstr;var block IRBlockID;at,count:=0,0
 for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{for _,r:=range i.Results{if r==v{found=i;block=b.ID;at=j;count++}}}}
 return found,block,at,count==1
}
func(w *typedIRGlobalRegionRegression) localSlotStores(f *IRFunction,place IRPlaceID,loadBlock IRBlockID,loadAt int)([]IRValueID,bool){
 if place==0||int(place)>=len(f.Places){return nil,false}
 root:=f.Places[place];id:=root.Symbol
 if id==0||int(id)>=len(w.p.Symbols)||root.Kind!=IRPlaceSymbol||root.Parent!=0||root.Base!=0||root.Index!=0||len(root.Field)!=0{return nil,false}
 row:=w.p.Symbols[id];if row.Global||row.External||row.Kind!=IRSymbolVar{return nil,false}
 local:=false;for _,x:=range f.Locals{if x==id{local=true}}
 if !local{return nil,false}
 for _,ids:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,x:=range ids{if x==id{return nil,false}}}
 places:=map[IRPlaceID]bool{}
 for _,pl:=range f.Places[1:]{
  if pl.Symbol==id{
   if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Index!=0||pl.Base!=0||len(pl.Field)!=0||pl.Type!=row.Type{return nil,false};places[pl.ID]=true
  }
 }
 for _,pl:=range f.Places[1:]{if places[pl.Parent]{return nil,false}}
 type site struct{b IRBlockID;at int}
 decl,stored,load:=site{},site{},site{loadBlock,loadAt}
 declared,foundLoad:=0,false;var stores []IRValueID
 for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
  here:=site{b.ID,j}
  if i.Symbol==id{if i.Op!=IRDeclare{return nil,false};declared++;decl=here}
  for _,pl:=range i.Places{
   if !places[pl]{continue}
   switch{
   case i.Op==IRLoad&&len(i.Places)==1&&len(i.Inputs)==0&&len(i.Results)==1:
    if here==load{if pl!=place||foundLoad{return nil,false};foundLoad=true}
   case i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1&&len(i.Results)==0:
    stores=append(stores,i.Inputs[0]);stored=here
   default:return nil,false
   }
  }
 }}
 if declared!=1||len(stores)>1||!foundLoad{return nil,false}
 // Prove that the same physical declaration and optional initializer
 // reach every dynamic execution of this load. Re-entering a declaration
 // clears its initialization state. Unlike an order-only census, this
 // rejects a store on a different path, a store after the load, and an
 // earlier loop iteration whose cell was subsequently reset.
 const (undeclared=0;zero=1;initialized=2)
 want:=zero;if len(stores)==1{want=initialized}
 type step struct{block IRBlockID;state int}
 todo:=[]step{{f.Entry,undeclared}};seen:=map[step]bool{};reached:=false
 for len(todo)>0{
  x:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if seen[x]{continue};seen[x]=true
  if x.block==0||int(x.block)>=len(f.Blocks)||f.Blocks[x.block].ID!=x.block{return nil,false}
  block:=f.Blocks[x.block];state:=x.state
  for j:=range block.Instrs{
   here:=site{x.block,j}
   if here==decl{state=zero}
   if len(stores)==1&&here==stored{if state==undeclared{return nil,false};state=initialized}
   if here==load{reached=true;if state!=want{return nil,false}}
  }
  switch block.Term.Kind{
  case IRJump:if len(block.Term.Targets)!=1{return nil,false}
  case IRBranch:if len(block.Term.Targets)!=2{return nil,false}
  case IRReturn,IRUnreachable:if len(block.Term.Targets)!=0{return nil,false}
  default:return nil,false
  }
  for _,dst:=range block.Term.Targets{todo=append(todo,step{dst,state})}
 }
 return stores,reached
}
func(w *typedIRGlobalRegionRegression) pointerZero(f *IRFunction,v IRValueID,seen map[IRValueID]bool)bool{
 if seen[v]{return false};seen[v]=true
 t,e:=irInterfaceValueType(w.p,f,v);if e!=nil||t==nil{return false};if _,ok:=t.Underlying().(*types.Pointer);!ok{return false}
 i,b,j,ok:=w.producer(f,v);if !ok||w.r.at(f,b,j,i)||w.r.value(f,v){return false}
 if i.Op==IRZero&&len(i.Inputs)==0&&len(i.Results)==1{return true}
 if i.Op==IRLoad&&len(i.Places)==1{
  stores,ok:=w.localSlotStores(f,i.Places[0],b,j);if !ok||len(stores)>1{return false}
  if len(stores)==0{return true}
  return w.pointerZero(f,stores[0],seen)
 }
 if i.Op==IRConvert&&len(i.Inputs)==1{src,e:=irInterfaceValueType(w.p,f,i.Inputs[0]);return e==nil&&types.Identical(src,types.Typ[types.UntypedNil])}
 return false
}
func(w *typedIRGlobalRegionRegression) origin(f *IRFunction,v IRValueID,seen map[IRValueID]bool)(typedIRRegionRegressionSendOrigin,bool){
 bad:=typedIRRegionRegressionSendOrigin{}
 if seen[v]||w.r.owns(f)||w.r.value(f,v){return bad,false};seen[v]=true
 i,b,j,ok:=w.producer(f,v);if !ok||w.r.at(f,b,j,i){return bad,false}
 switch i.Op{
 case IRZero:
  t,e:=irInterfaceValueType(w.p,f,v);return bad,e==nil&&typedIRSharedEmptyInterface(t)&&len(i.Inputs)==0
 case IRLoad:
  if len(i.Places)!=1{return bad,false}
  stores,ok:=w.localSlotStores(f,i.Places[0],b,j);if !ok||len(stores)>1{return bad,false}
  if len(stores)==0{return typedIRRegionRegressionSendOrigin{loaded:true},true}
  origin,ok:=w.origin(f,stores[0],seen);origin.loaded=true;return origin,ok
 case IRBox,IRTypeAssert:
  if i.Op!=IRBox{return bad,false}
  bind,ok:=w.shared.interfaceBinding(f,i);if !ok||len(i.Inputs)!=1{return bad,false}
  if bind.reuse{return w.origin(f,i.Inputs[0],seen)}
  if bind.nilBox{return bad,true}
  if bind.dynamic==0||int(bind.dynamic)>=len(w.p.Types){return bad,false}
  t:=w.p.Types[bind.dynamic].Go
  out:=typedIRRegionRegressionSendOrigin{dynamic:bind.dynamic}
  if _,ok:=t.Underlying().(*types.Pointer);ok{out.zeroPointer=w.pointerZero(f,i.Inputs[0],map[IRValueID]bool{})}
  return out,true
 case IRConvert:
  if len(i.Inputs)==1{return w.origin(f,i.Inputs[0],seen)}
 }
 return bad,false
}
// Require the actual channel transport to stay on the ordinary shared
// provider, separately from the newly ordinary package map. A finite
// concrete array/pointer tag and the typed-zero pointer are authenticated;
// an actual loaded nil is deliberately not a source-literal certificate.
func(w *typedIRGlobalRegionRegression) send(f *IRFunction,want types.Type,loaded,typedNil,selectOnly bool,count int){
 w.t.Helper();found:=0
 sourceNil:=typedIRParentDirectNilHeaders(w.p,w.p.SourcePackage(1))
 for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
  var values []IRValueID
  if i.Op==IRChanSend&&!selectOnly&&len(i.Inputs)==2{values=append(values,i.Inputs[1])}
  if i.Op==IRSelectCommit&&selectOnly{
   if err:=w.shared.verifySelectSite(w.p,f,i);err!=nil{w.t.Fatal(err)}
   for _,row:=range i.SelectCases{if row.Send!=0{values=append(values,row.Send)}}
  }
  for _,v:=range values{
   found++
   if w.r.owns(f)||w.r.at(f,b.ID,j,i)||w.r.value(f,v){w.t.Fatal("actual worker/transport gained ordinary representation")}
   actual,ok:=w.origin(f,v,map[IRValueID]bool{});if !ok{w.t.Fatal("missing actual shared header origin")}
   if actual.loaded!=loaded||actual.zeroPointer!=typedNil||sourceNil[typedIRSharedInterfaceSite{f,v}]{w.t.Fatal("loaded/typed-nil/actual non-literal transport conflated")}
   if want==nil{
    if actual.dynamic!=0{w.t.Fatal("nil empty header acquired concrete tag")}
   }else if actual.dynamic==0||!types.Identical(w.p.Types[actual.dynamic].Go,want){w.t.Fatal("actual shared concrete payload tag lost")}
  }
 }}
 if found!=count{w.t.Fatalf("actual shared send sites %d, want %d",found,count)}
}
