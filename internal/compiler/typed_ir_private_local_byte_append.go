package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// A separate ordinary local descriptor route. The chosen growth capacity is
// not asserted to equal an SSA stack-buffer capacity. The complete local
// source and IR census must prove that capacity and backing identity have no
// observer. Only byte slices with a fresh make and immediate self stores.
type typedIRPrivateLocalBytePoint struct{ block IRBlockID; row int; op IRInstr }
type typedIRPrivateLocalByteUse struct{ id *ast.Ident; expr ast.Expr; kind string }
type typedIRPrivateLocalByteSite struct{ assign *ast.AssignStmt; call *ast.CallExpr; lhs,base *ast.Ident; view *ast.SliceExpr }
type typedIRPrivateLocalByteProof struct{
 p *IRProgram
 f *IRFunction
 source *Package
 b *typedIRInstanceBindings
 obj *types.Var
 slot IRSymbolID
 used map[IRPlaceID]bool
 stores map[typedIRStaticCallablePosition]bool
 loads map[*ast.Ident]typedIRPrivateLocalBytePoint
}
func(d *typedIRPrivateLocalByteProof) point(expr ast.Node,kind IROp)(typedIRPrivateLocalBytePoint,bool){
 if expr==nil{return typedIRPrivateLocalBytePoint{},false}
 span:=d.p.SpanNode(expr);var out typedIRPrivateLocalBytePoint;count:=0
 for _,b:=range d.f.Blocks[1:]{for row,op:=range b.Instrs{if op.Span==span&&op.Op==kind{count++;out=typedIRPrivateLocalBytePoint{b.ID,row,op}}}}
 return out,count==1
}
func(d *typedIRPrivateLocalByteProof) pos(x typedIRPrivateLocalBytePoint)typedIRStaticCallablePosition{return typedIRStaticCallablePosition{block:x.block,index:x.row}}
func(d *typedIRPrivateLocalByteProof) unique(v IRValueID,producer,consumer typedIRPrivateLocalBytePoint)bool{
 defs,uses:=0,0
 for _,pl:=range d.f.Places[1:]{if pl.Base==v||pl.Index==v{return false}}
 for _,b:=range d.f.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Callee==v{return false}
  for _,s:=range op.SelectCases{if s.Channel==v||s.Send==v{return false}}
  for _,x:=range op.Results{if x==v{if b.ID!=producer.block||j!=producer.row{return false};defs++}}
  for _,x:=range op.Inputs{if x==v{if b.ID!=consumer.block||j!=consumer.row{return false};uses++}}
 };for _,x:=range b.Term.Inputs{if x==v{return false}}}
 return v!=0&&defs==1&&uses==1
}
// A value feeding a projected place must have exactly that one consumer.
// Ordinary input-use proof rejects projection contacts outright.
func(d *typedIRPrivateLocalByteProof) uniquePlace(v IRValueID,producer,consumer typedIRPrivateLocalBytePoint,id IRPlaceID)bool{
 defs,uses:=0,0
 for _,pl:=range d.f.Places[1:]{if pl.Base==v||pl.Index==v{if pl.ID!=id||pl.Base==v&&pl.Index==v{return false};uses++}}
 for _,bb:=range d.f.Blocks[1:]{for j,op:=range bb.Instrs{
  if op.Callee==v{return false};for _,q:=range op.SelectCases{if q.Channel==v||q.Send==v{return false}}
  for _,x:=range op.Results{if x==v{if bb.ID!=producer.block||j!=producer.row{return false};defs++}}
  for _,x:=range op.Inputs{if x==v{return false}}
 };for _,x:=range bb.Term.Inputs{if x==v{return false}}}
 return v!=0&&defs==1&&uses==1&&len(consumer.op.Places)==1&&consumer.op.Places[0]==id
}
func(d *typedIRPrivateLocalByteProof) lexicalArg(x ast.Expr,want types.Type)(typedIRPrivateLocalBytePoint,bool){
 id,ok:=ast.Unparen(x).(*ast.Ident);if !ok{return typedIRPrivateLocalBytePoint{},false}
 obj,ok:=d.source.Info.Uses[id].(*types.Var);if !ok||obj==d.obj||!types.Identical(obj.Type(),want){return typedIRPrivateLocalBytePoint{},false}
 slot:=d.b.locals[d.f.Instance][obj]
 if slot==0||int(slot)>=len(d.p.Symbols)||d.p.Symbols[slot].Object!=obj||d.p.Symbols[slot].Global||d.p.Symbols[slot].External{return typedIRPrivateLocalBytePoint{},false}
 return d.load(id,obj,slot)
}
func(d *typedIRPrivateLocalByteProof) exactArg(x ast.Expr,q typedIRPrivateLocalBytePoint,v IRValueID,want types.Type)bool{
 if q.op.Span!=d.p.SpanNode(x)||len(q.op.Results)!=1||q.op.Results[0]!=v{return false}
 if tv:=d.source.Info.Types[x];tv.Value!=nil{
  return q.op.Op==IRConst&&len(q.op.Inputs)==0&&len(q.op.Places)==0&&q.op.Constant!=nil&&q.op.Constant.Kind()==tv.Value.Kind()&&constant.Compare(q.op.Constant,token.EQL,tv.Value)
 }
 switch n:=ast.Unparen(x).(type){
 case *ast.Ident:
  a,ok:=d.lexicalArg(n,want);return ok&&d.pos(a)==d.pos(q)
 case *ast.IndexExpr:
  if q.op.Op!=IRLoad||len(q.op.Inputs)!=0||len(q.op.Places)!=1||!types.Identical(want,types.Typ[types.Byte]){return false}
  a,ok:=d.lexicalArg(n.X,types.Typ[types.String]);if !ok{return false}
  z,ok:=d.lexicalArg(n.Index,types.Typ[types.Int]);if !ok{return false}
  id:=q.op.Places[0];if id==0||int(id)>=len(d.f.Places){return false};pl:=d.f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceIndex&&pl.Symbol==0&&pl.Parent==0&&len(pl.Field)==0&&pl.Span==d.p.SpanNode(n)&&pl.Type==q.op.Type&&
   pl.Base==a.op.Results[0]&&pl.Index==z.op.Results[0]&&a.block==q.block&&z.block==q.block&&a.row<z.row&&z.row<q.row&&
   d.uniquePlace(pl.Base,a,q,id)&&d.uniquePlace(pl.Index,z,q,id)
 case *ast.CallExpr:
  tv:=d.source.Info.Types[n.Fun];if !tv.IsType()||!types.Identical(tv.Type,types.Typ[types.Byte])||!types.Identical(want,tv.Type)||len(n.Args)!=1||n.Ellipsis.IsValid()||q.op.Op!=IRConvert||len(q.op.Inputs)!=1||len(q.op.Places)!=0{return false}
  a,ok:=d.lexicalArg(n.Args[0],types.Typ[types.Rune])
  return ok&&a.block==q.block&&a.row<q.row&&q.op.Inputs[0]==a.op.Results[0]&&d.unique(a.op.Results[0],a,q)
 case *ast.SliceExpr:
  if !types.Identical(want,types.NewSlice(types.Typ[types.Byte]))||q.op.Op!=IRSliceView||n.Slice3||n.Low!=nil||n.Max!=nil{return false}
  if n.High!=nil{
   a,ok:=d.lexicalArg(n.X,want);if !ok{return false}
   z,ok:=d.lexicalArg(n.High,types.Typ[types.Int]);if !ok{return false}
   return q.op.BoundMask==2&&len(q.op.Inputs)==2&&len(q.op.Places)==0&&a.block==q.block&&z.block==q.block&&a.row<z.row&&z.row<q.row&&q.op.Inputs[0]==a.op.Results[0]&&q.op.Inputs[1]==z.op.Results[0]&&d.unique(a.op.Results[0],a,q)&&d.unique(z.op.Results[0],z,q)
  }
  id,ok:=ast.Unparen(n.X).(*ast.Ident);if !ok{return false};obj,ok:=d.source.Info.Uses[id].(*types.Var);if !ok||obj.Pkg()!=d.source.Type||obj.Parent()!=obj.Pkg().Scope(){return false}
  ar,ok:=obj.Type().Underlying().(*types.Array);if !ok||ar.Len()<=0||!types.Identical(ar.Elem(),types.Typ[types.Byte])||q.op.BoundMask!=0||len(q.op.Inputs)!=0||len(q.op.Places)!=1{return false}
  return typedIRDefaultGlobalAppendPlace(d.p,d.f,q.op.Places[0],obj,d.p.SpanNode(id),true)
 }
 return false
}
func(d *typedIRPrivateLocalByteProof) markPlace(id IRPlaceID,obj *types.Var,slot IRSymbolID,span IRSpan)bool{
 if d.used[id]||!typedIRDefaultGlobalAppendPlace(d.p,d.f,id,obj,span,false)||d.f.Places[id].Symbol!=slot{return false}
 d.used[id]=true;return true
}
func(d *typedIRPrivateLocalByteProof) load(id *ast.Ident,obj *types.Var,slot IRSymbolID)(typedIRPrivateLocalBytePoint,bool){
 if id==nil||d.source.Info.Uses[id]!=obj{return typedIRPrivateLocalBytePoint{},false}
 if old,ok:=d.loads[id];ok{return old,true}
 at,ok:=d.point(id,IRLoad);if !ok||len(at.op.Results)!=1||len(at.op.Places)!=1||
 !typedIRDefaultPointerFieldAppendLoad(d.p,d.f,at.op,at.op.Results[0],id,obj,slot)||
 !d.markPlace(at.op.Places[0],obj,slot,d.p.SpanNode(id)){return at,false}
 d.loads[id]=at;return at,true
}
func(d *typedIRPrivateLocalByteProof) store(at typedIRPrivateLocalBytePoint,id *ast.Ident,obj *types.Var,slot IRSymbolID,v IRValueID,span IRSpan)bool{
 op:=at.op
 if !typedIRDefaultGlobalAppendShape(op)||op.Op!=IRStore||op.Span!=span||op.Type!=0||len(op.Results)!=0||
 len(op.Inputs)!=1||op.Inputs[0]!=v||len(op.Places)!=1||!d.markPlace(op.Places[0],obj,slot,d.p.SpanNode(id)){return false}
 d.stores[d.pos(at)]=true;return true
}
func(d *typedIRPrivateLocalByteProof) next(at typedIRPrivateLocalBytePoint,delta int)(typedIRPrivateLocalBytePoint,bool){
 if at.block==0||int(at.block)>=len(d.f.Blocks){return typedIRPrivateLocalBytePoint{},false}
 b:=d.f.Blocks[at.block];r:=at.row+delta
 if r<0||r>=len(b.Instrs){return typedIRPrivateLocalBytePoint{},false}
 return typedIRPrivateLocalBytePoint{b.ID,r,b.Instrs[r]},true
}
func(d *typedIRPrivateLocalByteProof) canonical(call *ast.CallExpr,name string)bool{
 if call==nil||call.Ellipsis.IsValid()&&name!="append"{return false}
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident);return ok&&d.source.Info.Uses[id]==types.Universe.Lookup(name)
}
func(d *typedIRPrivateLocalByteProof) isObj(x ast.Expr,obj *types.Var)(*ast.Ident,bool){
 id,ok:=ast.Unparen(x).(*ast.Ident);return id,ok&&d.source.Info.Uses[id]==obj
}
func(d *typedIRPrivateLocalByteProof) checkedLen(call *ast.CallExpr,obj *types.Var,slot IRSymbolID)(typedIRPrivateLocalBytePoint,bool){
 at,ok:=d.point(call,IRLen);if !ok||!d.canonical(call,"len")||len(call.Args)!=1||len(at.op.Inputs)!=1||len(at.op.Results)!=1||
 !typedIRNoGrowthIRBuiltin(d.p,at.op,"len")||!types.Identical(typedIRNoGrowthValueType(d.p,d.f,at.op.Results[0]),types.Typ[types.Int]){return at,false}
 id,ok:=d.isObj(call.Args[0],obj);if !ok{return at,false}
 load,ok:=d.load(id,obj,slot)
 return at,ok&&load.block==at.block&&load.row<at.row&&at.op.Inputs[0]==load.op.Results[0]&&d.unique(load.op.Results[0],load,at)
}
// The physical corridor after a measured width-return call and before the
// reslice must not rebind the sampled descriptor. Reject a relevant cycle.
func(d *typedIRPrivateLocalByteProof) unchangedBetween(from,to typedIRPrivateLocalBytePoint)bool{
 if !typedIRStaticCallableDominates(d.f,d.pos(from),d.pos(to)){return false}
 can:=map[IRBlockID]bool{to.block:true}
 for changed:=true;changed;{
  changed=false
  for _,b:=range d.f.Blocks[1:]{if can[b.ID]{continue};for _,t:=range b.Term.Targets{if can[t]{can[b.ID]=true;changed=true;break}}}
 }
 seen,active:=map[IRBlockID]bool{},map[IRBlockID]bool{}
 var walk func(IRBlockID)bool
 walk=func(id IRBlockID)bool{
  if !can[id]{return true};if active[id]{return false};if seen[id]{return true};if id==0||int(id)>=len(d.f.Blocks){return false}
  active[id]=true;b:=d.f.Blocks[id];lo,hi:=0,len(b.Instrs);if id==from.block{lo=from.row+1};if id==to.block{hi=to.row}
  if lo>hi{return false};for j:=lo;j<hi;j++{if d.stores[typedIRStaticCallablePosition{block:id,index:j}]{return false}}
  if id!=to.block{for _,next:=range b.Term.Targets{if !walk(next){return false}}}
  delete(active,id);seen[id]=true;return true
 }
 return walk(from.block)&&seen[to.block]
}

func(e irRustEmitter) privateLocalByteAppendSite(current IRInstr)bool{
 p,f:=e.p,e.fn
 if p==nil||f==nil||p.Compiler==nil||p.IntBits!=64||p.GoSizes==nil||p.Compiler.heapClasses!=""||p.Entry==0||len(p.TestRoots)!=0||
 p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||p.dependencyCapsuleProgram!=nil||p.dependencyCapsuleInput!=nil||
 p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil||p.selectedSubsetUse!=nil||p.privateInitializerPartition!=nil||p.manualUnsafeRegions!=nil||len(p.manualBodies)!=0||len(p.manualInitializers)!=0||p.externalValueStartup!=nil||p.externalValueEmission!=nil||p.externalManualProvider!=nil||len(p.externalManualEmissions)!=0||p.externalPlan!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||p.manualLocalResourceSource!=nil||
 p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||e.sharedPointers!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||
 e.interfaces==nil||e.interfaces.program!=p||e.interfaces.inventoryPending||e.defaultGlobalAppend==nil||
 f.Decl==nil||f.Decl.Body!=f.Body||f.Body==nil||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.Receiver!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
 f.Decl.Type==nil||f.Decl.Type.TypeParams!=nil||p.Function(f.Symbol)!=f||e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex<0||
 e.instructionIndex>=len(f.Blocks[e.block].Instrs)||!reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex],current)||current.Op!=IRAppend{return false}
 b:=e.interfaces.familyBindings
 if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||b.functions[f.Instance]!=f.Symbol{return false}
 source:=p.SourcePackage(f.Package);if source==nil||source.Info==nil||source.Type==nil||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].AST==nil{return false}
 inst:=b.Graph.Instance(f.Instance);if inst==nil||inst.Package!=source||inst.Decl!=f.Decl||inst.Origin==nil||source.Info.Defs[f.Decl.Name]!=inst.Origin||inst.External||len(inst.Args)!=0{return false}
 if p.packageIDs[source.Type]!=f.Package||b.Graph.packages[source.Type]!=source||p.Files[f.File].Package!=f.Package{return false};declCount:=0;for _,decl:=range p.Files[f.File].AST.Decls{if decl==f.Decl{declCount++}};if declCount!=1{return false}
 if verifyTypedIRFunction(p,f)!=nil{return false}
 d:=&typedIRPrivateLocalByteProof{p:p,f:f,b:b,source:source,used:map[IRPlaceID]bool{},stores:map[typedIRStaticCallablePosition]bool{},loads:map[*ast.Ident]typedIRPrivateLocalBytePoint{}}
 // Find exact current source assignment and destination object; all other
 // source writes to that same object must independently be proved.
 var selected *ast.AssignStmt;selectedCount:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{if _,nested:=n.(*ast.FuncLit);nested{return false};a,ok:=n.(*ast.AssignStmt);if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return true};call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if ok&&p.SpanNode(call)==current.Span{selectedCount++;selected=a};return true})
 if selected==nil||selectedCount!=1{return false}
 id,ok:=ast.Unparen(selected.Lhs[0]).(*ast.Ident);if !ok{return false}
 obj,slot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,source,id);if !ok||!types.Identical(obj.Type(),types.NewSlice(types.Typ[types.Byte])){return false}
 d.obj,d.slot=obj,slot
 local:=0;for _,s:=range f.Locals{if s==slot{local++}};if local!=1{return false}
 // No descriptor aliases. The only permitted checked references are
 // self append, len, string(copy), and selected last-rune decode.
 allowed:=map[*ast.Ident]bool{}
 uses:=map[*ast.Ident]typedIRPrivateLocalByteUse{}
 sites:=[]typedIRPrivateLocalByteSite{}
 var init *ast.AssignStmt;var makeCall *ast.CallExpr;var makeID *ast.Ident
 var decode *ast.CallExpr;var decodeWidth *types.Var;var decodeAssign *ast.AssignStmt;var widthID *ast.Ident
 bad:=false
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  if bad{return false}
  switch a:=n.(type){
  case *ast.AssignStmt:
   for _,lhs:=range a.Lhs{lid,ok:=ast.Unparen(lhs).(*ast.Ident);if !ok||source.Info.ObjectOf(lid)!=obj{continue}
    if len(a.Lhs)!=1||len(a.Rhs)!=1{bad=true;return false}
    call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok{bad=true;return false}
    if a.Tok==token.DEFINE&&source.Info.Defs[lid]==obj{
     if init!=nil||!d.canonical(call,"make")||len(call.Args)!=3{bad=true;return false}
     init,makeCall,makeID=a,call,lid;continue
    }
    if a.Tok!=token.ASSIGN||!d.canonical(call,"append")||len(call.Args)!=2{bad=true;return false}
    actualBase:=ast.Unparen(call.Args[0]);var base *ast.Ident;var view *ast.SliceExpr
    if v,ok:=actualBase.(*ast.SliceExpr);ok{view=v;if v.Slice3||v.Low!=nil||v.High==nil||v.Max!=nil{bad=true;return false};base,_=ast.Unparen(v.X).(*ast.Ident)}else{base,_=actualBase.(*ast.Ident)}
    if base==nil||source.Info.Uses[base]!=obj||allowed[lid]||allowed[base]{bad=true;return false}
    allowed[lid]=true;allowed[base]=true;uses[base]=typedIRPrivateLocalByteUse{base,actualBase,"append"}
    sites=append(sites,typedIRPrivateLocalByteSite{a,call,lid,base,view})
   }
   if len(a.Rhs)==1&&len(a.Lhs)==2&&a.Tok==token.DEFINE{
    c,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if ok&&len(c.Args)==1{
     if vid,ok:=d.isObj(c.Args[0],obj);ok{
      sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok{return true};fn,_:=source.Info.Uses[sel.Sel].(*types.Func)
      if fn!=nil&&fn.Pkg()!=nil&&fn.Pkg().Path()=="unicode/utf8"&&fn.Name()=="DecodeLastRune"&&fn.Pkg().Scope().Lookup(fn.Name())==fn&&source.Info.Selections[sel]==nil{
       wid,ok:=ast.Unparen(a.Lhs[1]).(*ast.Ident);if !ok||decode!=nil{bad=true;return false}
       w,_:=source.Info.Defs[wid].(*types.Var);if w==nil||!types.Identical(w.Type(),types.Typ[types.Int])||allowed[vid]{bad=true;return false}
       decode,decodeWidth,decodeAssign,widthID=c,w,a,wid;allowed[vid]=true;uses[vid]=typedIRPrivateLocalByteUse{vid,c,"decode"}
      }
     }
    }
   }
  case *ast.CallExpr:
   if len(a.Args)!=1||a.Ellipsis.IsValid(){return true};vid,ok:=d.isObj(a.Args[0],obj);if !ok{return true}
   if allowed[vid]{return true}
   kind:=""
   if d.canonical(a,"len"){kind="len"} else if tv,ok:=source.Info.Types[a.Fun];ok&&tv.IsType()&&types.Identical(tv.Type,types.Typ[types.String]){kind="string"}
   if kind!=""{allowed[vid]=true;uses[vid]=typedIRPrivateLocalByteUse{vid,a,kind}}
  }
  return true
 })
 if bad||init==nil||len(sites)==0{return false}
 for id,actual:=range source.Info.Uses{if actual==obj&&!allowed[id]{return false}}
 // Initial explicit dynamic capacity must be canonical len(string formal).
 lenCall,ok:=ast.Unparen(makeCall.Args[2]).(*ast.CallExpr);if !ok||!d.canonical(lenCall,"len")||len(lenCall.Args)!=1{return false}
 capID,ok:=ast.Unparen(lenCall.Args[0]).(*ast.Ident);if !ok{return false}
 formal,ok:=source.Info.Uses[capID].(*types.Var);if !ok||!types.Identical(formal.Type(),types.Typ[types.String]){return false}
 capSlot:=b.locals[f.Instance][formal];formalFound:=false;for _,s:=range f.Params{if s==capSlot{formalFound=true}}
 if capSlot==0||int(capSlot)>=len(p.Symbols)||!formalFound{return false}
 zero:=source.Info.Types[makeCall.Args[1]].Value;if zero==nil||zero.Kind()!=constant.Int||constant.Sign(zero)!=0{return false}
 makeAt,ok:=d.point(makeCall,IRMake);if !ok||!typedIRNoGrowthIRBuiltin(p,makeAt.op,"make")||!typedIRDefaultGlobalAppendShape(func()IRInstr{q:=makeAt.op;q.Symbol=0;return q}())||makeAt.op.Type!=p.Symbols[slot].Type||len(makeAt.op.Inputs)!=2||len(makeAt.op.Results)!=1||
 !types.Identical(typedIRNoGrowthValueType(p,f,makeAt.op.Results[0]),obj.Type()){return false}
 z,zok:=d.point(makeCall.Args[1],IRConst);cap,cok:=d.checkedLen(lenCall,formal,capSlot)
 if !zok||!cok||z.block!=makeAt.block||cap.block!=makeAt.block||z.row>=cap.row||cap.row>=makeAt.row||len(z.op.Results)!=1||
 z.op.Constant==nil||z.op.Constant.Kind()!=constant.Int||constant.Sign(z.op.Constant)!=0||!types.Identical(typedIRNoGrowthValueType(p,f,z.op.Results[0]),types.Typ[types.Int])||len(cap.op.Results)!=1||
 makeAt.op.Inputs[0]!=z.op.Results[0]||makeAt.op.Inputs[1]!=cap.op.Results[0]||!d.unique(z.op.Results[0],z,makeAt)||!d.unique(cap.op.Results[0],cap,makeAt){return false}
 decl,dok:=d.next(makeAt,1);st,sok:=d.next(makeAt,2)
 if !dok||!sok||!typedIRReadableLocalDeclareShape(decl.op)||decl.op.Symbol!=slot||decl.op.Type!=p.Symbols[slot].Type||decl.op.Span!=p.SpanNode(init)||
 !d.store(st,makeID,obj,slot,makeAt.op.Results[0],p.SpanNode(init))||!d.unique(makeAt.op.Results[0],makeAt,st){return false}
 // Authenticate all Make/Append stores before proving the view corridor.
 actualSites:=map[*ast.CallExpr]typedIRPrivateLocalBytePoint{}
 for _,s:=range sites{
  at,ok:=d.point(s.call,IRAppend);if !ok||len(at.op.Inputs)!=2||len(at.op.Results)!=1||at.op.Spread!=s.call.Ellipsis.IsValid()||
   !typedIRNoGrowthIRBuiltin(p,at.op,"append")||!typedIRDefaultGlobalAppendShape(func()IRInstr{q:=at.op;q.Spread=false;return q}())||at.op.Type!=p.Symbols[slot].Type||len(at.op.Places)!=0||!types.Identical(typedIRNoGrowthValueType(p,f,at.op.Results[0]),obj.Type())||
   !typedIRStaticCallableDominates(f,d.pos(st),d.pos(at)){return false}
  store,ok:=d.next(at,1);if !ok||!d.store(store,s.lhs,obj,slot,at.op.Results[0],p.SpanNode(s.assign))||!d.unique(at.op.Results[0],at,store){return false}
  actualSites[s.call]=at
 }
 // Join selected width source and actual return/store only if a prefix
 // view needs it. The exact provider operation check is non-emitting.
 var widthStore,decodeAt typedIRPrivateLocalBytePoint
 widthSlot:=IRSymbolID(0)
 if decode!=nil{
  u:=e.interfaces.stock;if u==nil||u.utf8==nil||!u.utf8.lastRune{return false}
  var ok bool;decodeAt,ok=d.point(decode,IRCall);if !ok||decodeAt.op.Symbol==0||int(decodeAt.op.Symbol)>=len(p.Symbols)||len(decodeAt.op.Inputs)!=1||len(decodeAt.op.Results)!=2{return false}
  op,err:=u.utf8.operation(f,decodeAt.op);if err!=nil||op!="decode_last_bytes"{return false}
  widthSlot=b.locals[f.Instance][decodeWidth];if widthSlot==0||int(widthSlot)>=len(p.Symbols)||p.Symbols[widthSlot].Object!=decodeWidth||p.Symbols[widthSlot].Global||p.Symbols[widthSlot].External{return false}
  nlocal:=0;for _,s:=range f.Locals{if s==widthSlot{nlocal++}};if nlocal!=1{return false};for _,xs:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range xs{if id==widthSlot{return false}}}
  for off:=1;off<=4;off++{q,ok:=d.next(decodeAt,off);if !ok{return false};if q.op.Op==IRStore&&len(q.op.Inputs)==1&&q.op.Inputs[0]==decodeAt.op.Results[1]{if widthStore.block!=0{return false};widthStore=q}}
  if widthStore.block==0||!d.store(widthStore,widthID,decodeWidth,widthSlot,decodeAt.op.Results[1],p.SpanNode(decodeAssign))||!d.unique(decodeAt.op.Results[1],decodeAt,widthStore){return false}
  for j:=decodeAt.row+1;j<widthStore.row;j++{if d.stores[typedIRStaticCallablePosition{block:decodeAt.block,index:j}]{return false}}
 }
 widthUses:=map[*ast.Ident]bool{}
 for _,s:=range sites{
  at:=actualSites[s.call];load,ok:=d.load(s.base,obj,slot);if !ok||load.block!=at.block||load.row>=at.row{return false}
  if s.view==nil{
   if at.op.Inputs[0]!=load.op.Results[0]||!d.unique(load.op.Results[0],load,at){return false}
  }else{
   if decode==nil{return false}
   sub,ok:=ast.Unparen(s.view.High).(*ast.BinaryExpr);if !ok||sub.Op!=token.SUB{return false}
   l,ok:=ast.Unparen(sub.X).(*ast.CallExpr);if !ok{return false}
   n,ok:=d.isObj(sub.Y,decodeWidth);if !ok||widthUses[n]{return false};widthUses[n]=true
   lenAt,ok:=d.checkedLen(l,obj,slot);if !ok{return false}
   nAt,ok:=d.load(n,decodeWidth,widthSlot);if !ok{return false}
   diff,ok:=d.point(sub,IRBinary);if !ok||diff.op.Token!=token.SUB||len(diff.op.Inputs)!=2||len(diff.op.Results)!=1||diff.op.Inputs[0]!=lenAt.op.Results[0]||diff.op.Inputs[1]!=nAt.op.Results[0]||
   !d.unique(lenAt.op.Results[0],lenAt,diff)||!d.unique(nAt.op.Results[0],nAt,diff)||!typedIRStaticCallableDominates(f,d.pos(widthStore),d.pos(nAt)){return false}
   view,ok:=d.point(s.view,IRSliceView);if !ok||view.op.BoundMask!=2||len(view.op.Inputs)!=2||len(view.op.Results)!=1||len(view.op.Places)!=0||
   view.op.Inputs[0]!=load.op.Results[0]||view.op.Inputs[1]!=diff.op.Results[0]||at.op.Inputs[0]!=view.op.Results[0]||
   !d.unique(load.op.Results[0],load,view)||!d.unique(diff.op.Results[0],diff,view)||!d.unique(view.op.Results[0],view,at)||
   !d.unchangedBetween(widthStore,view){return false}
   if !(load.block==view.block&&lenAt.block==view.block&&nAt.block==view.block&&diff.block==view.block&&view.block==at.block&&load.row<lenAt.row&&lenAt.row<nAt.row&&nAt.row<diff.row&&diff.row<view.row&&view.row<at.row){return false}
  }
  // The non-destination value must be the exact checked source expression,
  // of byte or []byte as appropriate, and sampled once before append.
  want:=types.Type(types.Typ[types.Byte]);if at.op.Spread{want=obj.Type()}
  arg:=s.call.Args[1]
  if !types.Identical(source.Info.TypeOf(arg),want)&&source.Info.Types[arg].Value==nil{return false}
  q,ok:=typedIRNoGrowthProducer(f,at.op.Inputs[1]);if !ok||q.block!=at.block||q.index<=load.row||q.index>=at.row||q.op.Span!=p.SpanNode(arg)||
   !types.Identical(typedIRNoGrowthValueType(p,f,at.op.Inputs[1]),want)||
   !d.unique(at.op.Inputs[1],typedIRPrivateLocalBytePoint{q.block,q.index,q.op},at)||!d.exactArg(arg,typedIRPrivateLocalBytePoint{q.block,q.index,q.op},at.op.Inputs[1],want){return false}
 }
 // Complete each permitted checked source load with exact visible consumer.
 for id,u:=range uses{
  if u.kind=="append"{continue}
  load,ok:=d.load(id,obj,slot);if !ok{return false}
  var at typedIRPrivateLocalBytePoint
  switch u.kind{
  case "len":c,ok:=u.expr.(*ast.CallExpr);if !ok{return false};at,ok=d.checkedLen(c,obj,slot);if !ok{return false}
  case "string":var ok bool;at,ok=d.point(u.expr,IRConvert);if !ok||len(at.op.Results)!=1||!types.Identical(typedIRNoGrowthValueType(p,f,at.op.Results[0]),types.Typ[types.String]){return false}
  case "decode":at=decodeAt;sel,ok:=ast.Unparen(decode.Fun).(*ast.SelectorExpr);if !ok||at.op.Symbol==0||int(at.op.Symbol)>=len(p.Symbols)||p.Symbols[at.op.Symbol].Object!=source.Info.Uses[sel.Sel]{return false}
  default:return false
  }
  if load.block!=at.block||load.row+1!=at.row||len(at.op.Inputs)!=1||at.op.Inputs[0]!=load.op.Results[0]||!d.unique(load.op.Results[0],load,at)||!typedIRStaticCallableDominates(f,d.pos(st),d.pos(load)){return false}
 }
 if decodeWidth!=nil{for id,v:=range source.Info.Uses{if v==decodeWidth&&!widthUses[id]{return false}}}
 // Authenticate every actual target and width slot place and declaration.
 // No projected/addressed/retained header or checked alias may escape.
 target:=map[IRSymbolID]bool{slot:true};if widthSlot!=0{target[widthSlot]=true}
 for _,pl:=range f.Places[1:]{if target[pl.Symbol]&&!d.used[pl.ID]{return false};if pl.Parent!=0&&int(pl.Parent)<len(f.Places)&&target[f.Places[pl.Parent].Symbol]{return false}}
 declared:=map[IRSymbolID]int{}
 actualUse:=map[IRPlaceID]int{}
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
  if target[op.Symbol]{if op.Op!=IRDeclare{return false};declared[op.Symbol]++}
  for _,pid:=range op.Places{if pid==0||int(pid)>=len(f.Places){return false};pl:=f.Places[pid];if !target[pl.Symbol]{continue};if !d.used[pid]||len(op.Places)!=1{return false};actualUse[pid]++
   if op.Op==IRStore{if !d.stores[typedIRStaticCallablePosition{block:bb.ID,index:j}]{return false}}else if op.Op!=IRLoad{return false}
  }
 }}
 for _,pl:=range f.Places[1:]{if target[pl.Symbol]&&actualUse[pl.ID]!=1{return false}}
 if declared[slot]!=1||widthSlot!=0&&declared[widthSlot]!=1{return false}
 for _,other:=range p.Functions{if other==nil||len(other.Places)==0{continue};for _,pl:=range other.Places[1:]{if pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){continue};v:=p.Symbols[pl.Symbol].Object;if v==obj||decodeWidth!=nil&&v==decodeWidth{if other!=f||!target[pl.Symbol]{return false}}}}
 return typedIRDefaultPointerFieldAppendSerial(p)
}

func(e irRustEmitter) privateLocalByteAppendClasses(i IRInstr)string{
 if !e.privateLocalByteAppendSite(i)||!typedIRDefaultPointerFieldAppendSDK(e.p){return ""}
 // Existing selected heap policy is a private growth choice only.
 // This route has independently excluded all capacity/identity observers.
 if i.Spread{return e.defaultGlobalAppend.getSpread(e.p)}
 return e.defaultGlobalAppend.get(e.p)
}
