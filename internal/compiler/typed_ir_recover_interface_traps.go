package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// A finite typed ordinary data receipt, not a general interface
// recovery mode. The actual empty-interface sample is immutable and
// its concrete dynamic type is separately checked against the ordinary
// interface planner. Only exact physical trap operations get the
// private language marker; adjacent successful data operations keep
// their existing ordinary emitter. No foreign Rust panic is converted.
type typedIRRecoverInterfaceTrapKind uint8
const (
 typedIRRecoverInterfaceAssertion typedIRRecoverInterfaceTrapKind=iota+1
 typedIRRecoverInterfaceEquality
 typedIRRecoverInterfaceMapKey
 typedIRRecoverInterfaceMissingMethod
)
type typedIRRecoverInterfaceTrap struct{
 site typedIRRecoverSite
 instruction IRInstr
 kind typedIRRecoverInterfaceTrapKind
 dynamic, asserted types.Type
 dynamicName, assertedName string
 missing *typedIRRecoverMissingMethod
}
type typedIRRecoverInterfaceFrame struct{
 owner *IRFunction
 locals map[IRSymbolID]bool
 values map[IRValueID]bool
 indexed map[IRPlaceID]IRPlace
 operations map[typedIRRecoverSite]IRInstr
 traps map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap
}

func typedIRRecoverInterfaceTypeName(t types.Type)(string,bool){
 if !typedIRRecoverCapturedCurrentType(t){return "",false}
 t=types.Unalias(t)
 switch a:=t.(type){
 case *types.Basic:
  if a.Info()&types.IsUntyped!=0||a.Kind()==types.Invalid||a.Kind()==types.UnsafePointer||a.Kind()==types.Uintptr{return "",false}
 case *types.Named:
  if a.Obj()==nil||a.Obj().Pkg()==nil||a.Origin()!=a||a.TypeParams().Len()!=0||a.TypeArgs().Len()!=0{return "",false}
 default:return "",false
 }
 name,ok:=typedIRFmtTypeSpelling(t)
 if !ok{return "",false}
 for _,r:=range name{if r<32||r>126{return "",false}}
 return name,name!=""
}

func typedIRRecoverInterfaceFrameType(f *typedIRRecoverInterfaceFrame,id IRValueID)bool{
 return f!=nil&&f.values[id]
}
func typedIRRecoverInterfaceFrameLocal(f *typedIRRecoverInterfaceFrame,id IRSymbolID)bool{
 return f!=nil&&f.locals[id]
}
func typedIRRecoverInterfaceFramePlace(f *typedIRRecoverInterfaceFrame,pl IRPlace)bool{
 if f==nil{return false};old,ok:=f.indexed[pl.ID];return ok&&reflect.DeepEqual(old,pl)
}
func typedIRRecoverInterfaceFrameOperation(p *IRProgram,f *typedIRRecoverInterfaceFrame,k typedIRRecoverSite,i IRInstr)bool{
 if f==nil||f.owner!=k.owner{return false};old,ok:=f.operations[k]
 return ok&&reflect.DeepEqual(old,i)&&typedIRRecoverExactInstruction(p,k,i)
}

// For a noncomparable concrete boxed record, the only non-scalar
// source before boxing in this profile is its independently checked
// zero-initialized local. The ordinary data renderer owns the actual
// record layout; no pointer, method, alias or slice mutation is added.
func typedIRRecoverInterfaceZeroRecord(t types.Type,owner *types.Package)bool{
 if !typedIRRecoverCapturedCurrentType(t){return false}
 n,ok:=types.Unalias(t).(*types.Named)
 if !ok||n==nil||n.Obj()==nil||n.Obj().Pkg()!=owner||n.Origin()!=n||n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0||
    types.Comparable(n)||types.NewMethodSet(n).Len()!=0{return false}
 st,ok:=n.Underlying().(*types.Struct)
 if !ok||st.NumFields()==0{return false}
 haveSlice:=false
 for k:=0;k<st.NumFields();k++{
  field:=st.Field(k);if field.Embedded()||field.Name()=="_"{return false}
  if typedIRRecoverScalar(field.Type()){continue}
  sl,ok:=types.Unalias(field.Type()).(*types.Slice)
  if !ok||!typedIRRecoverScalar(sl.Elem()){return false}
  haveSlice=true
 }
 return haveSlice
}

type typedIRRecoverInterfaceBinding struct{
 node ast.Node
 ident *ast.Ident
 object *types.Var
 rhs ast.Expr
 explicitType ast.Expr
}

func typedIRRecoverInterfaceDataFrame(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(*typedIRRecoverInterfaceFrame,bool){
 return typedIRRecoverInterfaceDataFrameWithTransfers(p,q,f,nil)
}
func typedIRRecoverInterfaceDataFrameWithTransfers(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,transfers map[typedIRRecoverSite]*typedIRRecoverTransparentTransfer)(*typedIRRecoverInterfaceFrame,bool){
 return typedIRRecoverInterfaceDataFrameWithCarrier(p,q,f,transfers,nil)
}
func typedIRRecoverInterfaceDataFrameWithCarrier(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,transfers map[typedIRRecoverSite]*typedIRRecoverTransparentTransfer,capture *typedIRRecoverCapturedFormalReceipt)(*typedIRRecoverInterfaceFrame,bool){
 fail:=func()(*typedIRRecoverInterfaceFrame,bool){return nil,false}
 if p==nil||q==nil||f==nil||p.Function(f.Symbol)!=f{return fail()}
 boxes:=0
 for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRBox{boxes++}}}
 if boxes==0{return nil,true}
 if transfers==nil&&capture==nil&&boxes==1{if known,ok:=typedIRRecoverKnownMissingMethodFrame(p,q,f);ok&&known!=nil{return known,true}}
 // Start with complete straight-line ordinary source frames; never
 // infer a finite dynamic type across a branch/reentry. All unrelated
 // operations continue through the original recovery planner below.
 if boxes!=1||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
    f.InitOwner||f.Closure!=0||f.Receiver!=0||f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||
    len(f.Params)!=0||len(f.Results)!=0||len(f.Blocks)!=2||f.Entry!=1||f.Blocks[1].ID!=1||
    f.Blocks[1].Term.Kind!=IRReturn||len(f.Blocks[1].Term.Inputs)!=0||len(f.Blocks[1].Term.Targets)!=0||
    f.Blocks[1].Term.UseResultSlots{return fail()}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Info==nil||source.Type==nil||!source.Type.Complete(){return fail()}
 anyType:=types.Universe.Lookup("any").Type()
 boxType:=anyType
 var nonempty *typedIRRecoverNonemptyIdentityReceipt
 if capture!=nil&&capture.carrier!=nil&&capture.carrier.nonempty!=nil{
  nonempty=capture.carrier.nonempty
  if transfers!=nil||capture.nonempty!=nonempty||nonempty.owner!=f||nonempty.cell!=capture.slot||
     !typedIRRecoverTransparentSame(nonempty.carrier,capture.object.Type()){return fail()}
  boxType=nonempty.carrier
 }
 same:=typedIRRecoverTransparentSame
 typ:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
 }
 valueType:=func(id IRValueID)types.Type{
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return typ(f.Values[id].Type)
 }
 body:=f.Blocks[1].Instrs
 // In this straight-line receipt, the actual original top-level
 // checked source statement order also binds each physical
 // operation's extent. It is independent of the selected trap
 // operand and forbids a complete trap sample/operation moved over
 // another original statement while keeping its operand identities.
 previousStatement:=-1
 for _,i:=range body{
  matched:=-1
  for k,stmt:=range f.Body.List{
   span:=p.SpanNode(stmt)
   if span.File!=0&&i.Span.File==span.File&&i.Span.Start>=span.Start&&
      i.Span.End<=span.End&&i.Span.End>i.Span.Start{
    if matched!=-1{return fail()};matched=k
   }
  }
  if matched<0||matched<previousStatement{return fail()};previousStatement=matched
 }
 for j,i:=range body{
  if i.Op==IRMakeClosure&&capture!=nil&&capture.owner==f&&capture.formation==(typedIRRecoverSite{f,1,j}){continue}
  if i.Op==IRCallInterface||i.Op==IRMethodRef||i.Op==IRMakeClosure||i.Op==IRFuncRef{return fail()}
  if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("recover"){return fail()}
 }
 site:=func(j int)typedIRRecoverSite{return typedIRRecoverSite{f,1,j}}
 defs:=map[IRValueID]int{}
 for j,i:=range body{for _,v:=range i.Results{if _,ok:=defs[v];ok{return fail()};defs[v]=j}}
 produce:=func(v IRValueID)(int,IRInstr,bool){
  j,ok:=defs[v];if !ok||v==0||j<0||j>=len(body){return 0,IRInstr{},false};return j,body[j],true
 }
 out:=&typedIRRecoverInterfaceFrame{owner:f,locals:map[IRSymbolID]bool{},values:map[IRValueID]bool{},
  indexed:map[IRPlaceID]IRPlace{},operations:map[typedIRRecoverSite]IRInstr{},traps:map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap{}}
 markChecked:=func(j int,checkedConstant constant.Value)bool{
  if j<0||j>=len(body){return false};at:=site(j);i:=body[j]
  plain:=i
  // The carrier's independently checked scalar constant is a real
  // sampled value, not plain local effect metadata. Normalize only the
  // envelope tested below; retain its full original typed instruction.
  if checkedConstant!=nil{
   if capture==nil||i.Op!=IRConst||i.Constant==nil||i.Constant.Kind()!=checkedConstant.Kind()||
      !constant.Compare(i.Constant,token.EQL,checkedConstant)||len(i.Inputs)+len(i.Places)!=0||len(i.Results)!=1||i.Symbol!=0{return false}
   plain.Constant=nil
  }
  if old,ok:=out.operations[at];ok{return reflect.DeepEqual(old,i)}
  if plain.Op==IRBinary&&(plain.Token==token.EQL||plain.Token==token.NEQ){plain.Token=token.ILLEGAL}
  if !typedIRRetainedPlainLocalEffect(plain)||!typedIRRecoverExactInstruction(p,at,i){return false}
  out.operations[at]=typedIRRecoverCopiedInstruction(i)
  for _,v:=range i.Inputs{if valueType(v)==nil{return false};out.values[v]=true}
  for _,v:=range i.Results{if valueType(v)==nil{return false};out.values[v]=true}
  return true
 }
 mark:=func(j int)bool{return markChecked(j,nil)}
 exact:=func(op IROp,node ast.Node)(int,IRInstr,bool){
  if node==nil{return 0,IRInstr{},false}
  count,j:=0,0;span:=p.SpanNode(node)
  for k,i:=range body{if i.Op==op&&i.Span==span{j=k;count++}}
  if count!=1{return 0,IRInstr{},false};return j,body[j],true
 }
 whole:=func(id IRPlaceID,s IRSymbolID,want types.Type)bool{
  if id==0||int(id)>=len(f.Places)||s==0{return false};pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==s&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&same(typ(pl.Type),want)
 }
 slot:=func(obj *types.Var)(IRSymbolID,bool){
  if obj==nil||q.familyBindings.locals[f.Instance]==nil{return 0,false}
  id:=q.familyBindings.locals[f.Instance][obj]
  if id==0||int(id)>=len(p.Symbols){return 0,false};row:=p.Symbols[id]
  if row.Object!=obj||row.Kind!=IRSymbolVar||row.Global||row.External||!same(typ(row.Type),obj.Type()){return 0,false}
  count:=0;for _,x:=range f.Locals{if x==id{count++}}
  return id,count==1
 }
 sourceUses:=map[*types.Var]map[*ast.Ident]bool{}
 bindings:=map[*types.Var]typedIRRecoverInterfaceBinding{}
 sourceValid:=true
 addBinding:=func(node ast.Node,id *ast.Ident,rhs ast.Expr,declType ast.Expr){
  if id==nil{return};o,ok:=source.Info.Defs[id].(*types.Var)
  if !ok||o==nil{return}
  if bindings[o].node!=nil{sourceValid=false;return}
  bindings[o]=typedIRRecoverInterfaceBinding{node,id,o,rhs,declType}
 }
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if lit,nested:=n.(*ast.FuncLit);nested{if capture==nil||capture.owner!=f||capture.literal!=lit{sourceValid=false};return false}
  switch x:=n.(type){
  case *ast.AssignStmt:
   if x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1{
    id,_:=ast.Unparen(x.Lhs[0]).(*ast.Ident);addBinding(x,id,x.Rhs[0],nil)
   }
  case *ast.ValueSpec:
   if len(x.Names)==1&&len(x.Values)<=1{
    var rhs ast.Expr;if len(x.Values)==1{rhs=x.Values[0]}
    addBinding(x,x.Names[0],rhs,x.Type)
   }
  case *ast.Ident:
   if o,ok:=source.Info.Uses[x].(*types.Var);ok&&o!=nil{
    if sourceUses[o]==nil{sourceUses[o]=map[*ast.Ident]bool{}}
    sourceUses[o][x]=true
   }
  }
  return true
 })
 if !sourceValid{return fail()}
 object:=func(e ast.Expr)(*ast.Ident,*types.Var){
  id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil,nil};o,_:=source.Info.Uses[id].(*types.Var);return id,o
 }
 directUse:=func(v IRValueID,want int)bool{
  n:=0
  for j,i:=range body{
   for _,x:=range i.Inputs{if x==v{if j!=want{return false};n++}}
   if i.Callee==v{return false}
  }
  for _,pl:=range f.Places[1:]{if pl.Base==v||pl.Index==v{return false}}
  return n==1
 }
 placeUse:=func(v IRValueID,place IRPlaceID,index bool)bool{
  n:=0
  for _,i:=range body{for _,x:=range i.Inputs{if x==v{return false}};if i.Callee==v{return false}}
  for _,pl:=range f.Places[1:]{
   if pl.Base==v{if index||pl.ID!=place{return false};n++}
   if pl.Index==v{if !index||pl.ID!=place{return false};n++}
  }
  return n==1
 }
 // Every physical use of a private whole local is one original
 // declaration, one exact store, and the complete load census. Zero
 // locals declare before their actual zero; initialized locals sample
 // before declaration, as in the checked ordinary lowering.
 oneStore:=func(o *types.Var,b typedIRRecoverInterfaceBinding,producer int,value IRValueID,zero bool)(IRSymbolID,map[IRValueID]int,bool){
  id,ok:=slot(o);if !ok||b.node==nil{return 0,nil,false}
  decl,store:=-1,-1;loads:=map[IRValueID]int{};want:=o.Type();span:=p.SpanNode(b.node)
  for _,pl:=range f.Places[1:]{if pl.Symbol==id&&!whole(pl.ID,id,want){return 0,nil,false}}
  for j,i:=range body{
   if i.Symbol==id{
    if decl!=-1||i.Op!=IRDeclare||i.Span!=span||!same(typ(i.Type),want)||len(i.Inputs)+len(i.Results)+len(i.Places)!=0{return 0,nil,false};decl=j
   }
   for _,pl:=range i.Places{if whole(pl,id,want){
    if len(i.Places)!=1{return 0,nil,false}
    switch i.Op{
    case IRMakeClosure:
     if capture==nil||capture.owner!=f||capture.object!=o||capture.slot!=id||capture.formation!=(typedIRRecoverSite{f,1,j})||!reflect.DeepEqual(capture.places[capture.formation],f.Places[pl]){return 0,nil,false}
    case IRStore:
     if store!=-1||i.Symbol!=0||i.Span!=span||len(i.Inputs)!=1||i.Inputs[0]!=value||len(i.Results)!=0{return 0,nil,false};store=j
    case IRLoad:
     if i.Symbol!=0||len(i.Inputs)!=0||len(i.Results)!=1||!same(valueType(i.Results[0]),want){return 0,nil,false}
     if _,exists:=loads[i.Results[0]];exists{return 0,nil,false};loads[i.Results[0]]=j
    default:return 0,nil,false
    }
   }}
  }
  if decl<0||store<0||producer<0||producer>=store||decl>=store||!directUse(value,store)||
     capture!=nil&&capture.object==o&&capture.formation.index<=store||
     zero&&!(decl+1==producer&&producer+1==store)||
     !zero&&!(producer+1==decl&&decl+1==store){return 0,nil,false}
  if !mark(decl)||!mark(store){return 0,nil,false}
  for _,j:=range loads{if j<=store||!mark(j){return 0,nil,false}}
  out.locals[id]=true;return id,loads,true
 }

 // Exactly one original checked empty-interface construction. Accept
 // the ordinary explicit conversion or the actual contextual variable
 // initialization with the same checked binding/physical chronology.
 var boxed typedIRRecoverInterfaceBinding
 var boxExpr ast.Expr
 var concreteSource ast.Expr
 var boxNode ast.Node
 for o,b:=range bindings{
  if !same(o.Type(),boxType)||b.rhs==nil{continue}
  if boxed.node!=nil{return fail()}
  // The carrier's declaration/explicit conversion is an actual current
  // source receipt, not merely a cached TypeOf of the original box.
  if capture!=nil&&(!typedIRRecoverCurrentLexicalObjectDef(source,b.ident,o)||
     b.explicitType!=nil&&!typedIRRecoverCurrentTypeExpression(p,source,b.explicitType,boxType)){return fail()}
  rhs:=ast.Unparen(b.rhs)
  if call,ok:=rhs.(*ast.CallExpr);ok&&source.Info.Types[call.Fun].IsType()&&same(source.Info.TypeOf(call),boxType){
   if len(call.Args)!=1||call.Ellipsis.IsValid()||
      capture!=nil&&!typedIRRecoverCurrentTypeExpression(p,source,call.Fun,boxType){return fail()}
   concreteSource=call.Args[0];boxExpr=call;boxNode=call
  }else{
   if _,ok:=b.node.(*ast.ValueSpec);!ok||b.explicitType==nil||!same(source.Info.TypeOf(b.explicitType),boxType){return fail()}
   concreteSource=b.rhs;boxExpr=b.rhs;boxNode=b.node
  }
  boxed=b
 }
 if boxed.node==nil||boxExpr==nil||concreteSource==nil||boxNode==nil{return fail()}
 checked:=source.Info.TypeOf(concreteSource)
 if !typedIRRecoverCapturedCurrentType(checked)||!typedIRRecoverCapturedCurrentType(boxType){return fail()}
 dynamicType:=types.Default(checked)
 if !typedIRRecoverCapturedCurrentType(dynamicType)||!types.AssignableTo(checked,boxType)||same(dynamicType,boxType){return fail()}
 if !typedIRRecoverScalar(dynamicType)&&!typedIRRecoverInterfaceZeroRecord(dynamicType,source.Type){return fail()}
 if transfers!=nil&&!typedIRRecoverTransparentScalar(dynamicType){return fail()}
 if capture!=nil&&!typedIRRecoverCapturedScalar(p,q,f,dynamicType,true){return fail()}
 if capture!=nil&&nonempty==nil&&!typedIRRecoverTransparentScalar(dynamicType)&&
    !typedIRRecoverCapturedNamedConversion(source,concreteSource,dynamicType){return fail()}
 dynamicName,ok:=typedIRRecoverInterfaceTypeName(dynamicType);if !ok{return fail()}
 // The existing checked concrete type and demand census remain the
 // ordinary interface ABI authority; no guessed dynamic tag.
 var dynamic *typedIRDynamicType
 for _,d:=range q.dynamic{if d!=nil&&same(d.Go,dynamicType){
  if dynamic!=nil{return fail()};dynamic=d
 }}
 if dynamic==nil||!q.boxed[dynamic.ID]||!same(typ(dynamic.ID),dynamicType)||
    dynamic.Name!=dynamicName||dynamic.Comparable!=types.Comparable(dynamicType)||
    len(dynamic.Methods)!=0&&(capture==nil||transfers!=nil||typedIRRecoverTransparentScalar(dynamicType)||
      !typedIRRecoverCapturedScalar(p,q,f,dynamicType,true)){return fail()}
 boxAt,box,ok:=exact(IRBox,boxNode)
 if nonempty!=nil&&(!ok||site(boxAt)!=nonempty.box||dynamic.ID!=nonempty.dynamic||box.Type!=nonempty.interfaceID||!types.Implements(dynamicType,nonempty.carrier.Underlying().(*types.Interface))){return fail()}
 if !ok||box.Symbol!=0||len(box.Inputs)!=1||len(box.Results)!=1||len(box.Places)!=0||!same(typ(box.Type),boxType)||
    !same(valueType(box.Results[0]),boxType)||!typedIRRecoverCapturedCurrentType(valueType(box.Inputs[0]))||!same(types.Default(valueType(box.Inputs[0])),dynamicType){return fail()}
 sampleAt,sample,ok:=produce(box.Inputs[0])
 if !ok||sampleAt+1!=boxAt||len(sample.Results)!=1||sample.Results[0]!=box.Inputs[0]||
    sample.Span!=p.SpanNode(ast.Unparen(concreteSource))||!directUse(box.Inputs[0],boxAt){return fail()}
 if typedIRRecoverScalar(dynamicType){
  tv,known:=source.Info.Types[ast.Unparen(concreteSource)]
  if !known||!typedIRRecoverCapturedCurrentType(tv.Type){return fail()}
  if tv.Value!=nil{
   if sample.Op!=IRConst||sample.Symbol!=0||sample.Callee!=0||len(sample.Inputs)+len(sample.Places)!=0||
      sample.Constant==nil||sample.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(sample.Constant,token.EQL,tv.Value)||
      !same(types.Default(tv.Type),dynamicType)||!typedIRRecoverCapturedCurrentType(typ(sample.Type))||!same(types.Default(typ(sample.Type)),dynamicType){return fail()}
  }else if !typedIRRecoverSampledScalarValues(p,f,site(boxAt),box.Inputs,[]ast.Expr{concreteSource},[]types.Type{dynamicType}){return fail()}
 }else{
  id,o:=object(concreteSource);b:=bindings[o]
  if id==nil||o==nil||b.node==nil||b.rhs!=nil||b.explicitType==nil||
     !same(o.Type(),dynamicType)||!same(source.Info.TypeOf(b.explicitType),dynamicType)||len(sourceUses[o])!=1||!sourceUses[o][id]{return fail()}
  if _,ok:=b.node.(*ast.ValueSpec);!ok{return fail()}
  zeroAt,z,ok:=exact(IRZero,b.node)
  if !ok||z.Symbol!=0||len(z.Inputs)+len(z.Places)!=0||len(z.Results)!=1||!same(typ(z.Type),dynamicType)||!same(valueType(z.Results[0]),dynamicType){return fail()}
  recordSlot,loads,ok:=oneStore(o,b,zeroAt,z.Results[0],true)
  if !ok||len(loads)!=1||loads[box.Inputs[0]]!=sampleAt||sample.Op!=IRLoad||len(sample.Places)!=1||
     !whole(sample.Places[0],recordSlot,dynamicType)||!mark(zeroAt){return fail()}
 }
 if !mark(boxAt){return fail()}
 boxSlot,boxLoads,ok:=oneStore(boxed.object,boxed,boxAt,box.Results[0],false)
 if capture!=nil{
  checkedSample,known:=source.Info.Types[ast.Unparen(concreteSource)]
  if transfers!=nil||capture.carrier==nil||capture.owner!=f||capture.object!=boxed.object||capture.slot!=boxSlot||!ok||len(boxLoads)!=0||len(sourceUses[boxed.object])!=0||
     !known||checkedSample.Value==nil||!markChecked(sampleAt,checkedSample.Value){return fail()}
  capture.carrier.dynamic=dynamicType
  capture.carrier.binding=boxed.node
  return out,true
 }
 if !ok||len(boxLoads)==0||len(boxLoads)!=len(sourceUses[boxed.object]){return fail()}
 seenValues:=map[IRValueID]bool{};seenSource:=map[*ast.Ident]bool{}
 sampleBox:=func(v IRValueID,expr ast.Expr,at int)bool{
  id,o:=object(expr);j,ok:=boxLoads[v]
  if id==nil||o!=boxed.object||!sourceUses[o][id]||seenSource[id]||seenValues[v]||!ok||j>=at||
     body[j].Span!=p.SpanNode(id){return false}
  seenValues[v]=true;seenSource[id]=true;return true
 }
 // The transfer mode is independently joined to the exact source and
 // actual generated assertion leaf. Do not mark direct calls as plain
 // data operations: their nonzero instance and real call graph matter.
 if transfers!=nil{
  added:=0
  for j,i:=range body{
   if i.Op!=IRCall||len(i.Inputs)!=1{continue}
   loadAt,owned:=boxLoads[i.Inputs[0]];if !owned{continue}
   call,id,target,ok:=typedIRRecoverTransparentSourceCall(p,q,f,i)
   if !ok||loadAt+1!=j||!sampleBox(i.Inputs[0],call.Args[0],j)||
      !directUse(i.Inputs[0],j)||!typedIRRecoverExactInstruction(p,site(j),i)||transfers[site(j)]!=nil{return fail()}
   transfers[site(j)]=&typedIRRecoverTransparentTransfer{site(j),typedIRRecoverCopiedInstruction(i),call,id,target,dynamicType}
   added++
  }
  if added==0||len(seenValues)!=len(boxLoads)||len(seenSource)!=len(sourceUses[boxed.object]){return fail()}
  return out,true
 }
 trap:=func(j int,kind typedIRRecoverInterfaceTrapKind,asserted types.Type,assertedName string)bool{
  at:=site(j);if out.traps[at]!=nil||!mark(j){return false}
  out.traps[at]=&typedIRRecoverInterfaceTrap{site:at,instruction:typedIRRecoverCopiedInstruction(body[j]),
   kind:kind,dynamic:dynamicType,asserted:asserted,dynamicName:dynamicName,assertedName:assertedName};return true
 }
 
 // Recover exact source operations that use the one checked finite
 // interface slot. Other references are not silently covered: the
 // whole lexical and physical use census must be consumed below.
 var assertions []*ast.TypeAssertExpr
 var comparisons []*ast.BinaryExpr
 var indexes []*ast.IndexExpr
 storeExpressions:=map[*ast.IndexExpr]*ast.AssignStmt{}
 var mapObject *types.Var
 ast.Inspect(f.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.TypeAssertExpr:
   _,o:=object(x.X);if o==boxed.object{assertions=append(assertions,x)}
  case *ast.BinaryExpr:
   _,l:=object(x.X);_,r:=object(x.Y)
   if l==boxed.object||r==boxed.object{
    if l!=boxed.object||r!=boxed.object||x.Op!=token.EQL&&x.Op!=token.NEQ{sourceValid=false}else{comparisons=append(comparisons,x)}
   }
  case *ast.IndexExpr:
   _,key:=object(x.Index)
   if key==boxed.object{
    _,base:=object(x.X)
    if base==nil||mapObject!=nil&&mapObject!=base{sourceValid=false}else{mapObject=base;indexes=append(indexes,x)}
   }
  case *ast.AssignStmt:
   if len(x.Lhs)==1{
    if ix,ok:=ast.Unparen(x.Lhs[0]).(*ast.IndexExpr);ok{
     _,key:=object(ix.Index)
     if key==boxed.object{
      if x.Tok!=token.ASSIGN||len(x.Rhs)!=1||storeExpressions[ix]!=nil{sourceValid=false}else{storeExpressions[ix]=x}
     }
    }
   }
  }
  return true
 })
 if !sourceValid||len(assertions)+len(comparisons)+len(indexes)==0{return fail()}
 for _,expr:=range assertions{
  if expr.Type==nil||!source.Info.Types[ast.Unparen(expr.Type)].IsType(){return fail()}
  target:=source.Info.TypeOf(expr.Type)
  if !typedIRRecoverCapturedCurrentType(target)||!same(source.Info.TypeOf(expr),target){return fail()}
  iface,ok:=typedIRRuntimeInterface(anyType)
  if !ok||!types.AssertableTo(iface,target){return fail()}
  if _,interfaceTarget:=typedIRRuntimeInterface(target);interfaceTarget{return fail()}
  targetName,ok:=typedIRRecoverInterfaceTypeName(target);if !ok{return fail()}
  var targetRow *typedIRDynamicType
  for _,d:=range q.dynamic{if d!=nil&&same(d.Go,target){
   if targetRow!=nil{return fail()};targetRow=d
  }}
  if targetRow==nil||!same(typ(targetRow.ID),target)||targetRow.Name!=targetName{return fail()}
  j,i,ok:=exact(IRTypeAssert,expr)
  if !ok||i.Symbol!=0||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||
     !same(typ(i.Type),target)||!same(valueType(i.Results[0]),target)||
     !sampleBox(i.Inputs[0],expr.X,j)||!directUse(i.Inputs[0],j){return fail()}
  if same(dynamicType,target){
   // A successful ordinary assertion is not a trap marker, and a
   // scalar result stays in the independent existing ordinary ABI.
   if !typedIRRecoverScalar(target)||!mark(j){return fail()}
   continue
  }
  if targetName==dynamicName||!trap(j,typedIRRecoverInterfaceAssertion,target,targetName){return fail()}
  if !typedIRRecoverScalar(target){
   // The first non-scalar assertion result scope is an actual
   // impossible predeclared floating result used by its own direct
   // original scalar print. The emitted language marker never returns,
   // but the source consumer and typed storage remain ordinary. No
   // newly successful floating, aggregate or unrelated result authority.
   basic,ok:=types.Unalias(target).(*types.Basic)
   if !ok||basic.Kind()!=types.Float32&&basic.Kind()!=types.Float64{return fail()}
   result:=i.Results[0];consumer:=-1
   for k,call:=range body{for _,v:=range call.Inputs{if v==result{
    if consumer!=-1{return fail()};consumer=k
   }}}
   if consumer<=j||!directUse(result,consumer){return fail()}
   call:=body[consumer]
   if call.Op!=IRCall||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||len(call.Inputs)!=1||
      call.Inputs[0]!=result||len(call.Results)+len(call.Places)!=0{return fail()}
   obj:=p.Symbols[call.Symbol].Object
   if obj!=types.Universe.Lookup("print")&&obj!=types.Universe.Lookup("println"){return fail()}
   original:=typedIRRecoverSourceCall(p,f,call,false)
   if original==nil||len(original.Args)!=1||ast.Unparen(original.Args[0])!=expr||
      !typedIRRecoverBuiltinSource(p,f,call,obj)||!mark(consumer){return fail()}
  }
 }
 for _,expr:=range comparisons{
  j,i,ok:=exact(IRBinary,expr)
  if !ok||i.Symbol!=0||i.Token!=expr.Op||len(i.Inputs)!=2||i.Inputs[0]==i.Inputs[1]||len(i.Results)!=1||len(i.Places)!=0||
     !same(typ(i.Type),source.Info.TypeOf(expr))||!same(valueType(i.Results[0]),source.Info.TypeOf(expr))||
     !sampleBox(i.Inputs[0],expr.X,j)||!sampleBox(i.Inputs[1],expr.Y,j)||boxLoads[i.Inputs[0]]>=boxLoads[i.Inputs[1]]||
     !directUse(i.Inputs[0],j)||!directUse(i.Inputs[1],j){return fail()}
  result:=valueType(i.Results[0])
  if !same(result,types.Typ[types.Bool])&&!same(result,types.Typ[types.UntypedBool]){return fail()}
  if dynamic.Comparable{if !mark(j){return fail()}}else{
   if !trap(j,typedIRRecoverInterfaceEquality,nil,""){return fail()}
  }
 }
 if len(indexes)!=0{
  b:=bindings[mapObject]
  if b.node==nil||b.rhs==nil||mapObject==nil{return fail()}
  mapType:=mapObject.Type()
  actualMap,ok:=mapType.Underlying().(*types.Map)
  if !ok||!same(actualMap.Key(),anyType)||!typedIRRecoverScalar(actualMap.Elem()){return fail()}
  call,ok:=ast.Unparen(b.rhs).(*ast.CallExpr)
  if !ok||len(call.Args)!=1||call.Ellipsis.IsValid()||!same(source.Info.TypeOf(call),mapType)||
     !source.Info.Types[ast.Unparen(call.Args[0])].IsType()||!same(source.Info.TypeOf(call.Args[0]),mapType){return fail()}
  makeAt,makeOp,ok:=exact(IRMake,call)
  if !ok||makeOp.Symbol==0||int(makeOp.Symbol)>=len(p.Symbols)||p.Symbols[makeOp.Symbol].Object!=types.Universe.Lookup("make")||
     !typedIRRecoverBuiltinSource(p,f,makeOp,types.Universe.Lookup("make"))||
     len(makeOp.Inputs)+len(makeOp.Places)!=0||len(makeOp.Results)!=1||!same(typ(makeOp.Type),mapType)||
     !same(valueType(makeOp.Results[0]),mapType)||!mark(makeAt){return fail()}
  _,mapLoads,ok:=oneStore(mapObject,b,makeAt,makeOp.Results[0],false)
  if !ok||len(mapLoads)!=len(indexes)||len(sourceUses[mapObject])!=len(indexes){return fail()}
  mapSeen:=map[IRValueID]bool{};mapSource:=map[*ast.Ident]bool{}
  indexSeen:=map[*ast.IndexExpr]bool{}
  for _,expr:=range indexes{
   if indexSeen[expr]{return fail()};indexSeen[expr]=true
   var j int;var op IRInstr;var ok bool
   assignment:=storeExpressions[expr]
   if assignment!=nil{
    j,op,ok=exact(IRStore,assignment)
    if !ok||op.Symbol!=0||len(op.Inputs)!=1||len(op.Results)!=0||
       !typedIRRecoverSampledScalars(p,f,site(j),op,assignment.Rhs,[]types.Type{actualMap.Elem()}){return fail()}
   }else{
    // The first unhashable-key profile covers the actual fresh-map
    // store trap. Do not assume a nil/empty map lookup's trap ordering
    // or grant unproved dynamic map lookup semantics.
    if !dynamic.Comparable{return fail()}
    j,op,ok=exact(IRMapLookup,expr)
    if !ok||op.Symbol!=0||len(op.Inputs)!=0||len(op.Results)!=1||!same(typ(op.Type),actualMap.Elem())||!same(valueType(op.Results[0]),actualMap.Elem()){return fail()}
   }
   if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return fail()}
   pl:=f.Places[op.Places[0]]
   if pl.ID!=op.Places[0]||pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||
      pl.Span!=p.SpanNode(expr)||!same(typ(pl.Type),actualMap.Elem())||
      !same(valueType(pl.Base),mapType)||!same(valueType(pl.Index),anyType)||
      !placeUse(pl.Base,pl.ID,false)||!placeUse(pl.Index,pl.ID,true){return fail()}
   if _,seen:=out.indexed[pl.ID];seen{return fail()}
   uses:=0
   for k,other:=range body{for _,id:=range other.Places{if id==pl.ID{if k!=j{return fail()};uses++}}}
   if uses!=1{return fail()}
   base,ob:=object(expr.X);baseAt,ok:=mapLoads[pl.Base]
   if base==nil||ob!=mapObject||!sourceUses[ob][base]||mapSource[base]||mapSeen[pl.Base]||
      !ok||baseAt>=j||body[baseAt].Span!=p.SpanNode(base)||
      !sampleBox(pl.Index,expr.Index,j)||baseAt>=boxLoads[pl.Index]{return fail()}
   if assignment!=nil&&boxLoads[pl.Index]>=j-1{return fail()}
   mapSeen[pl.Base]=true;mapSource[base]=true;out.indexed[pl.ID]=pl
   if !mark(j){return fail()}
   if !dynamic.Comparable{
    if assignment==nil||!trap(j,typedIRRecoverInterfaceMapKey,nil,""){return fail()}
   }
  }
  if len(mapSeen)!=len(mapLoads)||len(mapSource)!=len(sourceUses[mapObject]){return fail()}
  for expr:=range storeExpressions{if !indexSeen[expr]{return fail()}}
 }else if len(storeExpressions)!=0{return fail()}
 if len(seenValues)!=len(boxLoads)||len(seenSource)!=len(sourceUses[boxed.object]){return fail()}
 // Every non-scalar operation and data use remains accounted by exact
 // registered positions in the enclosing original recovery planner.
 // This receipt does not itself authorize the ordinary frame or any
 // trap context; the complete named owner/queue proof must rejoin it.
 return out,true
}

// Rejoin the selected marker against the complete current checked
// finite data receipt before emission. Equality of the trap row
// alone is insufficient: an earlier original box or map-key Place
// could have changed while still leaving the same typed trap inputs.
// The private straight-line receipt is recomputed, never cached over
// a mutation; the ordinary program still supplies all actual operands.
func typedIRRecoverInterfaceTrapCurrent(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,k typedIRRecoverSite,i IRInstr)bool{
 return typedIRRecoverInterfaceTrapCurrentObserved(p,q,s,k,i,nil)
}
func typedIRRecoverInterfaceTrapCurrentObserved(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,k typedIRRecoverSite,i IRInstr,rebuilds *int)bool{
 if s==nil||s.program!=p||k.owner==nil{return false}
 old:=s.interfaceTrapSites[k];frame:=s.interfaceFrames[k.owner]
 if old==nil||frame==nil||frame.owner!=k.owner||frame.traps[k]!=old||old.site!=k||
    !reflect.DeepEqual(old.instruction,i)||!typedIRRecoverExactInstruction(p,k,i){return false}
 current,ok:=typedIRRecoverInterfaceDataFrameForEmission(p,q,k.owner,rebuilds)
 if !ok||current==nil{return false}
 proof:=current.traps[k]
 if proof==nil||proof.site!=k||proof.kind!=old.kind||!reflect.DeepEqual(proof.instruction,old.instruction)||
    !types.Identical(proof.dynamic,old.dynamic)||proof.dynamicName!=old.dynamicName||proof.assertedName!=old.assertedName||!reflect.DeepEqual(proof.missing,old.missing){return false}
 if old.asserted==nil{return proof.asserted==nil}
 return proof.asserted!=nil&&types.Identical(proof.asserted,old.asserted)
}
