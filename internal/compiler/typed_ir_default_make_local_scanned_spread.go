package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// Same-header spread from a checked direct value-range field into an
// ordinary fresh make-owned local slice. The pinned walk/slice analysis
// does not select the special stack-growth transform for a make-assigned
// header. This is a growth-class receipt, not a no-growth or sum proof.
// The runtime retains sampled descriptor/backing and scanned value copy.
func (e irRustEmitter) defaultMakeLocalScannedSpreadSite(i IRInstr) bool {
 p,f:=e.p,e.fn
 if !typedIRCheckedConstantEarlyReturnOrdinaryProgram(p)||!typedIRMathPureOrdinaryCommand(p,p.StockProfile)||
  p.IntBits!=64||p.GoSizes==nil||p.Compiler.heapClasses!=""||p.privateBoundedValueAppend!=nil||
  p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||p.manualUnsafeRegions!=nil||
  p.manualResourcePlan!=nil||p.selectedSubsetUse!=nil||p.externalValueEmission!=nil||
  p.externalManualProvider!=nil||p.dependencyCapsuleProgram!=nil||len(p.manualBodies)!=0||len(p.manualInitializers)!=0||
  e.sharedPointers!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.defaultGlobalAppend==nil||
  f==nil||p.Function(f.Symbol)!=f||f.Decl==nil||f.Body!=f.Decl.Body||f.Body==nil||f.Decl.Type.TypeParams!=nil||
  f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Receiver!=0||f.localResource!=nil||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Instance==0||e.interfaces==nil||e.interfaces.program!=p||
  e.interfaces.inventoryPending||verifyTypedIRFunction(p,f)!=nil{return false}
 b:=e.interfaces.familyBindings
 if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||b.functions[f.Instance]!=f.Symbol||
  b.Graph.manualPlan!=nil||b.Graph.selectedSourceProgram!=nil||b.Graph.archiveCutObservation!=nil{return false}
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Type==nil||src.Info==nil||p.packageIDs[src.Type]!=f.Package||b.Graph.packages[src.Type]!=src||
  f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].AST==nil||p.Files[f.File].Package!=f.Package{return false}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Package!=src||inst.Decl!=f.Decl||inst.Origin==nil||inst.External||inst.InitOwner||
  inst.Manual!=nil||inst.LocalResource!=nil||len(inst.Args)!=0||f.Decl.Name==nil||src.Info.Defs[f.Decl.Name]!=inst.Origin{return false}
 if e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex!=4{return false}
 block,at:=f.Blocks[e.block],e.instructionIndex
 plain:=i;plain.Spread=false
 if block.ID!=e.block||len(block.Instrs)!=6||!reflect.DeepEqual(block.Instrs[at],i)||
  i.Op!=IRAppend||!i.Spread||i.Ellipsis||!typedIRDefaultGlobalAppendShape(plain)||!typedIRNoGrowthIRBuiltin(p,i,"append")||
  len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0{return false}
 assignments:=e.defaultGlobalAppend.assignments(p,f,i.Span)
 if len(assignments)!=1{return false}
 a:=assignments[0]
 if a==nil||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return false}
 c,ok:=a.Rhs[0].(*ast.CallExpr)
 if !ok||!c.Ellipsis.IsValid()||len(c.Args)!=2||p.SpanNode(c)!=i.Span{return false}
 owner,instance:=typedIRMethodSiteSourceOwner(b,f,c)
 if owner!=src||instance!=inst{return false}
 builtin,bok:=c.Fun.(*ast.Ident);lhs,lok:=a.Lhs[0].(*ast.Ident);base,dok:=c.Args[0].(*ast.Ident);field,fok:=c.Args[1].(*ast.SelectorExpr)
 if !bok||!lok||!dok||!fok||src.Info.Uses[builtin]!=types.Universe.Lookup("append"){return false}
 lex:=func(id *ast.Ident,obj types.Object)bool{
  if id==nil||obj==nil{return false}
  _,_,actual:=typedIRProcessLexicalBinding(src.Info,p.Files[f.File].AST,id)
  return actual==obj
 }
 if !lex(builtin,types.Universe.Lookup("append")){return false}
 obj,slot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,src,lhs)
 if !ok{return false}
 same,sameSlot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,src,base)
 if !ok||same!=obj||sameSlot!=slot{return false}
 local:=func(id IRSymbolID)bool{
  n:=0;for _,s:=range f.Locals{if s==id{n++}}
  if n!=1||f.Receiver==id{return false}
  for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,s:=range group{if s==id{return false}}}
  return true
 }
 if !local(slot){return false}
 sl,ok:=types.Unalias(obj.Type()).Underlying().(*types.Slice)
 if !ok{return false}
 // Restrict the scanned payload to the measured representation family:
 // a Go slice descriptor copied as a value, not arbitrary scanned types.
 if _,ok:=types.Unalias(sl.Elem()).Underlying().(*types.Slice);!ok{return false}
 layout,ok:=concreteGoMemoryLayout(sl.Elem(),types.SizesFor("gc","amd64"))
 actual,actualOK:=concreteGoMemoryLayout(sl.Elem(),p.GoSizes)
 if !ok||!actualOK||layout!=actual||layout.Width!=24||layout.Alignment!=8||!layout.Scan{return false}
 root,ok:=field.X.(*ast.Ident);if !ok{return false}
 tailObj,tailSlot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,src,root)
 if !ok||tailSlot==slot||!local(tailSlot){return false}
 record,ok:=types.Unalias(tailObj.Type()).Underlying().(*types.Struct)
 sel:=src.Info.Selections[field]
 if !ok||sel==nil||sel.Kind()!=types.FieldVal||sel.Indirect()||len(sel.Index())!=1||
  !types.Identical(sel.Recv(),tailObj.Type())||!types.Identical(sel.Type(),obj.Type())||
  !types.Identical(src.Info.TypeOf(field),obj.Type())||!types.Identical(src.Info.TypeOf(c),obj.Type()){return false}
 ordinal:=sel.Index()[0]
 if ordinal<0||ordinal>=record.NumFields(){return false}
 member:=record.Field(ordinal)
 if member==nil||member.Embedded()||member.Name()=="_"||sel.Obj()!=member||src.Info.Uses[field.Sel]!=member||
  !types.Identical(member.Type(),obj.Type()){return false}
 // One direct top-level fresh make assignment, then the exact one-body
 // value-range loop. No assumption about the supplied capacity expression.
 var init *ast.AssignStmt;var initCall *ast.CallExpr;var initName *ast.Ident;var loop *ast.RangeStmt
 initIndex,loopIndex:=-1,-1
 for j,stmt:=range f.Body.List{
  if q,ok:=stmt.(*ast.AssignStmt);ok&&q.Tok==token.DEFINE&&len(q.Lhs)==1&&len(q.Rhs)==1{
   id,ok:=q.Lhs[0].(*ast.Ident)
   if ok&&src.Info.Defs[id]==obj{
    if init!=nil{return false}
    call,ok:=q.Rhs[0].(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=3{return false}
    name,ok:=call.Fun.(*ast.Ident);if !ok||src.Info.Uses[name]!=types.Universe.Lookup("make")||!lex(name,types.Universe.Lookup("make"))||
     !types.Identical(src.Info.TypeOf(call),obj.Type())||!types.Identical(src.Info.TypeOf(call.Args[0]),obj.Type()){return false}
    init,initCall,initName,initIndex=q,call,id,j
   }
  }
  if q,ok:=stmt.(*ast.RangeStmt);ok&&len(q.Body.List)==1&&q.Body.List[0]==a{
   if loop!=nil{return false};loop,loopIndex=q,j
  }
 }
 if init==nil||loop==nil||initIndex>=loopIndex||loop.Tok!=token.DEFINE{return false}
 key,kok:=loop.Key.(*ast.Ident);val,vok:=loop.Value.(*ast.Ident);rangeRoot,rok:=loop.X.(*ast.Ident)
 if !kok||key.Name!="_"||!vok||!rok||src.Info.Defs[val]!=tailObj{return false}
 rangeObj,rangeSlot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,src,rangeRoot)
 if !ok||rangeSlot==slot||rangeSlot==tailSlot{return false}
 inputSlice,ok:=types.Unalias(rangeObj.Type()).Underlying().(*types.Slice)
 if !ok||!types.Identical(inputSlice.Elem(),tailObj.Type()){return false}
 // All source references to header storage are checked lexical reads or
 // the sole make/append write. A reslice/value copy may retain backing,
 // never the actual header storage. Reject address-taking/capture/goto.
 reads:=map[IRSpan]*ast.Ident{}
 sourceUses:=map[*ast.Ident]bool{}
 valid:=true
 parents:=parentNodes(f.Body)
 ast.Inspect(f.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.FuncLit,*ast.GoStmt,*ast.LabeledStmt:valid=false;return false
  case *ast.BranchStmt:if x.Tok==token.GOTO{valid=false;return false}
  }
  id,ok:=n.(*ast.Ident);if !ok||id==initName{return true}
  if id.Name!=obj.Name()&&src.Info.Uses[id]!=obj{return true}
  if src.Info.Uses[id]!=obj||!lex(id,obj){valid=false;return false}
  sourceUses[id]=true
  if id==lhs{return true}
  // The physical census below requires an actual value load at every
  // other source use, including by-value descriptor return/argument.
  if u,ok:=parents[id].(*ast.UnaryExpr);ok&&u.Op==token.AND{valid=false;return false}
  span:=p.SpanNode(id);if span.File!=f.File||reads[span]!=nil{valid=false;return false}
  reads[span]=id
  return true
 })
 if !valid||!sourceUses[lhs]||!sourceUses[base]{return false}
 for id,v:=range src.Info.Uses{if v==obj&&!sourceUses[id]{return false}}
 for _,other:=range p.Functions{
  if other==nil{return false};if other==f{continue}
  if other.Receiver==slot{return false}
  for _,group:=range [][]IRSymbolID{other.Params,other.Locals,other.Results,other.Captures,other.CapturedCells}{for _,s:=range group{if s==slot{return false}}}
  for _,pl:=range other.Places{if pl.Symbol==slot{return false}}
  for _,bb:=range other.Blocks[1:]{for _,op:=range bb.Instrs{if op.Symbol==slot{return false}}}
 }
 typ:=p.Symbols[slot].Type
 sameType:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&types.Identical(p.Types[id].Go,t)}
 valueType:=func(id IRValueID,t types.Type)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&sameType(f.Values[id].Type,t)}
 if i.Type!=typ||!valueType(i.Inputs[0],obj.Type())||!valueType(i.Inputs[1],obj.Type())||!valueType(i.Results[0],obj.Type()){return false}
 type point=typedIRStaticCallablePosition
 unique:=func(v IRValueID,def,use point)bool{return typedIRDefaultLocalSpreadUniqueValue(f,v,def,use)}
 // Physical range state and checked range value declaration/store.
 var state IRValueID;var next IRInstr;var nextAt point;countInit,countNext:=0,0
 rangeSpan:=p.SpanNode(loop)
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
  if op.Span!=rangeSpan{continue}
  if op.Op==IRRangeInit{
   if len(op.Results)!=1||len(op.Inputs)!=1||j<1||!typedIRDefaultPointerFieldAppendLoad(p,f,bb.Instrs[j-1],op.Inputs[0],rangeRoot,rangeObj,rangeSlot)||
    !unique(op.Inputs[0],point{bb.ID,j-1},point{bb.ID,j}){return false}
   state=op.Results[0];countInit++
  }
  if op.Op==IRRangeNext{next=op;nextAt=point{bb.ID,j};countNext++}
 }}
 if countInit!=1||countNext!=1||state==0||int(state)>=len(f.Values)||!typedIRClosedOrdinaryRangeState(p,b,f,f.Values[state])||
  len(next.Inputs)!=1||next.Inputs[0]!=state||len(next.Results)!=3||nextAt.block==0||
  !valueType(next.Results[2],tailObj.Type()){return false}
 head:=f.Blocks[nextAt.block].Term
 if head.Kind!=IRBranch||len(head.Inputs)!=1||head.Inputs[0]!=next.Results[0]||len(head.Targets)!=2||head.Targets[0]!=block.ID{return false}
 if block.Term.Kind!=IRJump||len(block.Term.Targets)!=1||block.Term.Targets[0]!=nextAt.block||block.Term.Span!=rangeSpan{return false}
 // Only the checked range-next true edge may enter the append body,
 // and its header has exactly the checked preheader and backedge.
 bodyPred,headerPred,preheaderPred:=0,0,0
 for _,bb:=range f.Blocks[1:]{for _,target:=range bb.Term.Targets{
  if target==block.ID{if bb.ID!=nextAt.block{return false};bodyPred++}
  if target==nextAt.block{headerPred++;if bb.ID!=block.ID{
   if len(bb.Instrs)==0{return false};last:=bb.Instrs[len(bb.Instrs)-1]
   if last.Op!=IRRangeInit||last.Span!=rangeSpan||len(last.Results)!=1||last.Results[0]!=state{return false};preheaderPred++
  }}
 }}
 if bodyPred!=1||headerPred!=2||preheaderPred!=1{return false}
 tailDecl,tailStore:=block.Instrs[0],block.Instrs[1]
 if !typedIRReadableLocalDeclareShape(tailDecl)||tailDecl.Symbol!=tailSlot||tailDecl.Span!=rangeSpan||tailDecl.Type!=p.Symbols[tailSlot].Type||
  !typedIRDefaultGlobalAppendShape(tailStore)||tailStore.Op!=IRStore||tailStore.Span!=rangeSpan||
  len(tailStore.Inputs)!=1||tailStore.Inputs[0]!=next.Results[2]||len(tailStore.Results)!=0||len(tailStore.Places)!=1||
  !typedIRDefaultGlobalAppendPlace(p,f,tailStore.Places[0],tailObj,rangeSpan,false)||
  f.Places[tailStore.Places[0]].Symbol!=tailSlot||!unique(next.Results[2],nextAt,point{block.ID,1}){return false}
 header,tail,store:=block.Instrs[2],block.Instrs[3],block.Instrs[5]
 if !typedIRDefaultPointerFieldAppendLoad(p,f,header,i.Inputs[0],base,obj,slot)||
  !unique(i.Inputs[0],point{block.ID,2},point{block.ID,4})||
  !typedIRDefaultGlobalAppendShape(tail)||tail.Op!=IRLoad||tail.Span!=p.SpanNode(field)||tail.Type!=typ||
  len(tail.Inputs)!=0||len(tail.Results)!=1||tail.Results[0]!=i.Inputs[1]||len(tail.Places)!=1||
  !unique(i.Inputs[1],point{block.ID,3},point{block.ID,4}){return false}
 pid:=tail.Places[0]
 if pid==0||int(pid)>=len(f.Places){return false}
 pl:=f.Places[pid]
 if pl.Parent==0||int(pl.Parent)>=len(f.Places)||
  !reflect.DeepEqual(pl,IRPlace{ID:pid,Kind:IRPlaceField,Type:typ,Parent:pl.Parent,Field:[]int{ordinal},Span:p.SpanNode(field)})||
  !typedIRDefaultGlobalAppendPlace(p,f,pl.Parent,tailObj,p.SpanNode(root),false)||f.Places[pl.Parent].Symbol!=tailSlot{return false}
 if !typedIRDefaultGlobalAppendShape(store)||store.Op!=IRStore||store.Type!=0||store.Span!=p.SpanNode(a)||
  len(store.Inputs)!=1||store.Inputs[0]!=i.Results[0]||len(store.Results)!=0||len(store.Places)!=1||
  !typedIRDefaultGlobalAppendPlace(p,f,store.Places[0],obj,p.SpanNode(lhs),false)||f.Places[store.Places[0]].Symbol!=slot||
  !unique(i.Results[0],point{block.ID,4},point{block.ID,5}){return false}
 var makeAt point;var initPlace IRPlaceID
 makeCount:=0
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
  if op.Op!=IRMake||op.Span!=p.SpanNode(initCall){continue}
  makeCount++
  normalized:=op;normalized.Symbol=0
  if !typedIRDefaultGlobalAppendShape(normalized)||!typedIRNoGrowthIRBuiltin(p,op,"make")||op.Type!=typ||
   len(op.Inputs)!=2||len(op.Results)!=1||len(op.Places)!=0||!valueType(op.Results[0],obj.Type())||
   j+2>=len(bb.Instrs){return false}
  for k,v:=range op.Inputs{
   q,ok:=typedIRNoGrowthProducer(f,v)
   if !ok||q.block!=bb.ID||q.index>=j||q.op.Span!=p.SpanNode(initCall.Args[k+1])||
    !valueType(v,types.Typ[types.Int])||!unique(v,point{q.block,q.index},point{bb.ID,j}){return false}
  }
  decl,st:=bb.Instrs[j+1],bb.Instrs[j+2]
  if !typedIRReadableLocalDeclareShape(decl)||decl.Symbol!=slot||decl.Type!=typ||decl.Span!=p.SpanNode(init)||
   !typedIRDefaultGlobalAppendShape(st)||st.Op!=IRStore||st.Type!=0||st.Span!=p.SpanNode(init)||
   len(st.Inputs)!=1||st.Inputs[0]!=op.Results[0]||len(st.Results)!=0||len(st.Places)!=1||
   !typedIRDefaultGlobalAppendPlace(p,f,st.Places[0],obj,p.SpanNode(initName),false)||f.Places[st.Places[0]].Symbol!=slot||
   !unique(op.Results[0],point{bb.ID,j},point{bb.ID,j+2}){return false}
  makeAt=point{bb.ID,j+2};initPlace=st.Places[0]
 }}
 if makeCount!=1||!typedIRStaticCallableDominates(f,makeAt,point{block.ID,4}){return false}
 // Complete physical census of the destination header storage: exact
 // make/append writes, all other occurrences one actual lexical load.
 seenReads:=map[IRSpan]bool{};usedPlaces:=map[IRPlaceID]bool{}
 stores,declares:=0,0
 for _,place:=range f.Places[1:]{
  if place.Parent!=0&&int(place.Parent)<len(f.Places)&&f.Places[place.Parent].Symbol==slot{return false}
  if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&p.Symbols[place.Symbol].Object==obj&&place.Symbol!=slot{return false}
 }
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
  pt:=point{bb.ID,j}
  if op.Symbol==slot{
   if op.Op!=IRDeclare||pt!=(point{makeAt.block,makeAt.index-1}){return false};declares++
  }
  for _,pid:=range op.Places{
   if pid==0||int(pid)>=len(f.Places){return false}
   q:=f.Places[pid];if q.Symbol!=slot{continue}
   if usedPlaces[pid]||len(op.Places)!=1{return false};usedPlaces[pid]=true
   if op.Op==IRStore{
    if !(pt==makeAt&&pid==initPlace)&&!(pt==(point{block.ID,5})&&pid==store.Places[0]){return false}
    stores++;continue
   }
   id:=reads[op.Span]
   if op.Op!=IRLoad||id==nil||seenReads[op.Span]||len(op.Results)!=1||
    !typedIRDefaultPointerFieldAppendLoad(p,f,op,op.Results[0],id,obj,slot)||
    !typedIRStaticCallableDominates(f,makeAt,pt){return false}
   seenReads[op.Span]=true
  }
 }}
 for _,pl:=range f.Places[1:]{if pl.Symbol==slot&&!usedPlaces[pl.ID]{return false}}
 return stores==2&&declares==1&&len(seenReads)==len(reads)&&typedIRDefaultPointerFieldAppendSerial(p)
}

func (e irRustEmitter) defaultMakeLocalScannedSpreadClasses(i IRInstr) string {
 if !e.defaultMakeLocalScannedSpreadSite(i)||!typedIRDefaultPointerFieldAppendSDK(e.p){return ""}
 return e.defaultGlobalAppend.getSpread(e.p)
}
