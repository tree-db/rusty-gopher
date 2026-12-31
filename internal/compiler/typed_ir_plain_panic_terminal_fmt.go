package compiler

import(
 "go/ast"
 "go/constant"
 "go/types"
 "go/token"
 "reflect"
)

// Shared actual sole terminal string sink. This is only the value
// receipt: the whole import/mode retains the ordinary no-unwind gate.
func typedIRPlainPanicTotalFmtTerminal(p *IRProgram,q *typedIRInterfacePlanner,d *typedIRFmtDomain,src *Package,
    f *IRFunction,block IRBlock,at int,call IRInstr,node *ast.CallExpr)bool{
    if p==nil||q==nil||d==nil||src==nil||src.Info==nil||f==nil||node==nil||
        len(call.Results)!=1||at<0||at+1>=len(block.Instrs)||
        !reflect.DeepEqual(block.Instrs[at],call){return false}
    value:=call.Results[0]
    if value==0||d.uses[value]!=1{return false}
    actual,err:=irInterfaceValueType(p,f,value)
    checkedValue:=src.Info.TypeOf(node)
    if err!=nil||actual==nil||checkedValue==nil||!types.Identical(actual,types.Typ[types.String])||
        !types.Identical(checkedValue,types.Typ[types.String]){return false}
    panicOp:=block.Instrs[at+1]
    builtin:=types.Universe.Lookup("panic")
    if panicOp.Symbol==0||int(panicOp.Symbol)>=len(p.Symbols){return false}
    sym:=p.Symbols[panicOp.Symbol]
    if sym.ID!=panicOp.Symbol||sym.Kind!=IRSymbolBuiltin||sym.Object!=builtin||
        p.symbolIDs[builtin]!=panicOp.Symbol{return false}
    source:=typedIRRecoverSourceCall(p,f,panicOp,false)
    if source==nil||source.Ellipsis.IsValid()||len(source.Args)!=1||ast.Unparen(source.Args[0])!=node{return false}
    ident,ok:=ast.Unparen(source.Fun).(*ast.Ident)
    if !ok||src.Info.Uses[ident]!=builtin{return false}
    var resultType IRTypeID
    if checked:=src.Info.TypeOf(source);checked!=nil{
        if q.familyBindings==nil||q.familyBindings.Graph==nil{return false}
        want,e:=q.familyBindings.Graph.ActualType(f.Instance,checked)
        if e!=nil||want==nil||panicOp.Type==0||int(panicOp.Type)>=len(p.Types)||
            !types.Identical(p.Types[panicOp.Type].Go,want){return false}
        resultType=panicOp.Type
    }
    if !reflect.DeepEqual(panicOp,IRInstr{Op:IRCall,Symbol:panicOp.Symbol,Type:resultType,
        Span:p.SpanNode(source),Inputs:[]IRValueID{value}}){return false}
    if at+1==len(block.Instrs)-1{return true}
    return typedIRPlainPanicTerminalBoolReturn(p,q,src,f,block,at+1,source)
}

// Ordinary lowering keeps an explicit source return after a direct panic
// as typed IR. This separate narrow receipt changes neither its lowering
// nor the whole-program no-unwind transaction. The other source branch
// and every statement remain present in normal generated code.
func typedIRPlainPanicTerminalBoolReturn(p *IRProgram,q *typedIRInterfacePlanner,src *Package,
 f *IRFunction,block IRBlock,panicAt int,source *ast.CallExpr)bool{
 if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||
  q.familyBindings.Graph==nil||src==nil||src.Info==nil||f==nil||source==nil||
  f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||p.Function(f.Symbol)!=f||
  block.ID==0||int(block.ID)>=len(f.Blocks)||!reflect.DeepEqual(f.Blocks[block.ID],block)||
  panicAt<0||panicAt+1!=len(block.Instrs)-1{return false}
 binding:=q.familyBindings
 owner,inst,roots:=typedIRMethodSiteSourceRoots(binding,f)
 if owner!=src||inst==nil||len(roots)!=1||roots[0]!=f.Body{return false}
 actualOwner,actualInst:=typedIRMethodSiteSourceOwner(binding,f,source)
 if actualOwner!=src||actualInst!=inst{return false}
 id,ok:=ast.Unparen(source.Fun).(*ast.Ident)
 if !ok||src.Info.Uses[id]!=types.Universe.Lookup("panic")||len(source.Args)!=1||source.Ellipsis.IsValid(){return false}
 panicOp:=block.Instrs[panicAt]
 if panicOp.Symbol==0||int(panicOp.Symbol)>=len(p.Symbols)||panicOp.Op!=IRCall||
  p.Symbols[panicOp.Symbol].Object!=types.Universe.Lookup("panic")||
  panicOp.Span!=p.SpanNode(source)||typedIRRecoverSourceCall(p,f,panicOp,false)!=source{return false}
 var ret *ast.ReturnStmt
 occurrences:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  body,ok:=n.(*ast.BlockStmt);if !ok{return true}
  for i,stmt:=range body.List{
   expr,ok:=stmt.(*ast.ExprStmt)
   if !ok||ast.Unparen(expr.X)!=source{continue}
   occurrences++
   if i+1==len(body.List)-1{ret,_=body.List[i+1].(*ast.ReturnStmt)}
  }
  return true
 })
 if occurrences!=1||ret==nil||len(ret.Results)!=1{return false}
 expr:=ret.Results[0]
 exprOwner,exprInst:=typedIRMethodSiteSourceOwner(binding,f,expr)
 if exprOwner!=src||exprInst!=inst{return false}
 checked:=src.Info.Types[expr]
 if checked.Type==nil||checked.Value==nil||checked.Value.Kind()!=constant.Bool||
  !types.Identical(checked.Type,types.Typ[types.Bool]){return false}
 actual,e:=binding.Graph.ActualType(f.Instance,checked.Type)
 if e!=nil||actual==nil||!types.Identical(actual,types.Typ[types.Bool]){return false}
 // The canonical physical signature alone may omit source result names.
 sourceSig,ok:=src.Info.TypeOf(f.Decl.Name).(*types.Signature)
 if !ok||sourceSig.Results().Len()!=1||sourceSig.Results().At(0).Name()!=""||
  !types.Identical(sourceSig.Results().At(0).Type(),types.Typ[types.Bool]){return false}
 if f.Signature==0||int(f.Signature)>=len(p.Types){return false}
 sig,ok:=p.Types[f.Signature].Go.(*types.Signature)
 if !ok||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
  !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return false}
 sample:=block.Instrs[panicAt+1]
 if sample.Op!=IRConst||len(sample.Results)!=1||sample.Type==0||int(sample.Type)>=len(p.Types)||
  p.Types[sample.Type].ID!=sample.Type||p.Types[sample.Type].Go==nil||
  !types.Identical(p.Types[sample.Type].Go,actual)||sample.Constant==nil||
  sample.Constant.Kind()!=constant.Bool||constant.BoolVal(sample.Constant)!=constant.BoolVal(checked.Value){return false}
 exprSpan,retSpan:=p.SpanNode(expr),p.SpanNode(ret)
 if exprSpan.File!=f.File||retSpan.File!=f.File||exprSpan.Start<retSpan.Start||exprSpan.End>retSpan.End||
  retSpan.Start<panicOp.Span.End{return false}
 v:=sample.Results[0]
 if v==0||int(v)>=len(f.Values)||
  !reflect.DeepEqual(f.Values[v],IRValue{ID:v,Type:sample.Type,Span:exprSpan})||
  !reflect.DeepEqual(sample,IRInstr{Op:IRConst,Type:sample.Type,Results:[]IRValueID{v},Constant:checked.Value,Span:exprSpan})||
  !reflect.DeepEqual(block.Term,IRTerminator{Kind:IRReturn,Inputs:[]IRValueID{v},Span:retSpan}){return false}
 // All control targets enter blocks, never a suffix instruction. Require
 // actual complete unique local block identities and target resolution.
 if f.Entry==0||int(f.Entry)>=len(f.Blocks){return false}
 producers:=0
 for j:=1;j<len(f.Blocks);j++{
  actual:=f.Blocks[j]
  if actual.ID!=IRBlockID(j){return false}
  for _,target:=range actual.Term.Targets{
   if target==0||int(target)>=len(f.Blocks)||f.Blocks[target].ID!=target{return false}
  }
  for _,row:=range actual.Instrs{for _,result:=range row.Results{if result==v{producers++}}}
 }
 return producers==1&&typedIRClosedIndexedEdges(f).uses[v]==1
}


// A finite prepared dynamic family is sufficient here only when every
// member is a concrete predeclared callback-free scalar. Named types,
// interface unknowns, aggregates and native/error callbacks remain
// with their separate old leaf owners.
func typedIRPlainPanicMixedScalar(t types.Type,verb byte)bool{
 if t==nil{return false}
 b,ok:=types.Unalias(t).(*types.Basic)
 if !ok||b.Kind()==types.Uintptr||b.Info()&types.IsUntyped!=0{return false}
 switch verb{
 case 'd':return b.Info()&types.IsInteger!=0||b.Kind()==types.String
 case 'q':return b.Kind()==types.String
 case 'v':return b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)!=0
 }
 return false
}

// Ordinary checked samples, not an application-shaped source matcher.
// Calls and allocations are not silently treated as total data reads.
// A checker constant expression is independently matched by the
// existing exact source/physical constant witness.
func typedIRPlainPanicMixedRead(x *typedIRExplicitReceiverStorage,arg ast.Expr)bool{
 if x==nil||x.source==nil||x.source.Info==nil||arg==nil{return false}
 arg=ast.Unparen(arg)
 if v:=x.source.Info.Types[arg].Value;v!=nil{return v.Kind()!=constant.Unknown}
 switch e:=arg.(type){
 case *ast.Ident:return true
 case *ast.SelectorExpr:return typedIRPlainPanicMixedRead(x,e.X)
 case *ast.StarExpr:return typedIRPlainPanicMixedRead(x,e.X)
 case *ast.IndexExpr:
  t:=x.actual(e.X)
  if t==nil{return false}
  // No map lookup, user method or hidden operation through this
  // initial terminal read class.
  switch u:=types.Unalias(t).Underlying().(type){
  case *types.Array,*types.Slice:
  case *types.Pointer:if _,ok:=types.Unalias(u.Elem()).Underlying().(*types.Array);!ok{return false}
  case *types.Basic:if u.Kind()!=types.String{return false}
  default:return false
  }
  return typedIRPlainPanicMixedRead(x,e.X)&&typedIRPlainPanicMixedRead(x,e.Index)
 }
 return false
}

// Independently authenticate the actual source/physical argument
// corridor for a complete terminal Sprintf site. This never renders
// fmt itself or grants an arbitrary package/callback permission.
func typedIRPlainPanicTerminalMixedFmtSite(p *IRProgram,q *typedIRInterfacePlanner,d *typedIRFmtDomain,src *Package,
 f *IRFunction,block IRBlock,at int,call IRInstr,node *ast.CallExpr)bool{
 if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||
  q.familyBindings.Graph==nil||d==nil||d.q!=q||d.fn!=f||f==nil||src==nil||src.Info==nil||
  node==nil||len(node.Args)<1||len(node.Args)>17||node.Ellipsis.IsValid()||
  len(call.Inputs)!=2||len(call.Results)!=1||p.SpanNode(node)!=call.Span||
  !typedIRPlainPanicTotalFmtTerminal(p,q,d,src,f,block,at,call,node){return false}
 defer func(){d.spec=nil}()
 c:=typedIRClosedIndexedEdges(f)
 if c.uses[call.Results[0]]!=1{return false}
 ix:=newTypedIRStaticCallableIndex(q.familyBindings,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil||ix.base.source!=src{return false}
 atPos:=typedIRStaticCallablePosition{block.ID,at}
 if !ix.instructionAt(atPos,call){return false}
 literal,ok:=ast.Unparen(node.Args[0]).(*ast.BasicLit)
 if !ok{return false}
 cv:=src.Info.Types[literal].Value
 if cv==nil||cv.Kind()!=constant.String{return false}
 format:=constant.StringVal(cv)
 if len(format)>4096{return false}
 n:=len(node.Args)-1
 parsed,err:=parseTypedIRFmtMode(format,n,false)
 saved,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:call.Inputs[0],pack:call.Inputs[1],symbol:call.Symbol}]
 if err!=nil||!ok||!reflect.DeepEqual(parsed,saved){return false}
 specs:=make([]typedIRFmtSpec,n);next:=0
 for _,piece:=range parsed{
  if piece.index<0{continue}
  if piece.index!=next||next>=n||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return false}
  switch piece.spec.verb{case 'd','v','q','p':default:return false}
  specs[next]=piece.spec;next++
 }
 if next!=n{return false}
 original,err:=d.formatLiteral(call.Inputs[0],map[IRValueID]bool{})
 if err!=nil||original!=format{return false}
 values,err:=d.packedValues(call.Inputs[1])
 if err!=nil||len(values)!=n{return false}
 anyType:=types.Universe.Lookup("any").Type()
 formatID,packID:=call.Inputs[0],call.Inputs[1]
 valid:=func(id IRValueID,t types.Type,span IRSpan)bool{
  return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==span&&
   typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,id),t)
 }
 if c.uses[formatID]!=1||c.uses[packID]!=1||
  !valid(formatID,types.Typ[types.String],p.SpanNode(literal))||
  !valid(packID,types.NewSlice(anyType),call.Span){return false}
 fmtOp,ok:=ix.producer(formatID);fmtAt:=ix.positions[formatID]
 pack,yes:=ix.producer(packID);packAt:=ix.positions[packID]
 if !ok||!yes||fmtAt.block!=block.ID||packAt.block!=block.ID||fmtAt.index>=packAt.index||
  packAt.index!=at-1||!ix.instructionAt(fmtAt,fmtOp)||!ix.instructionAt(packAt,pack)||
  fmtOp.Constant==nil||fmtOp.Constant.Kind()!=constant.String||!constant.Compare(cv,token.EQL,fmtOp.Constant){return false}
 plainFmt:=fmtOp;plainFmt.Constant=nil
 if !reflect.DeepEqual(plainFmt,IRInstr{Op:IRConst,Type:f.Values[formatID].Type,Span:p.SpanNode(literal),Results:[]IRValueID{formatID}}){return false}
 if n==0{
  return packAt.index==fmtAt.index+1&&reflect.DeepEqual(pack,IRInstr{Op:IRZero,Type:f.Values[packID].Type,
   Span:call.Span,Results:[]IRValueID{packID}})
 }
 keys:=make([][]int,n)
 for j:=range keys{keys[j]=[]int{j}}
 if !reflect.DeepEqual(pack,IRInstr{Op:IRComposite,Type:f.Values[packID].Type,Span:call.Span,
  Inputs:values,Results:[]IRValueID{packID},CompositeKeys:keys,Index:n}){return false}
 auth:=map[typedIRStaticCallablePosition]bool{}
 x:=&typedIRExplicitReceiverStorage{b:q.familyBindings,p:p,f:f,index:ix,source:src,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:block.ID,after:fmtAt,authenticated:auth}
 type sample struct{arg ast.Expr;typ types.Type;value,boxed IRValueID;boxAt typedIRStaticCallablePosition;box bool}
 samples:=make([]sample,n)
 firstBox:=packAt.index
 boxCount:=0
 for j,arg:=range node.Args[1:]{
  if !typedIRPlainPanicMixedRead(x,arg){return false}
  actual:=x.actual(arg)
  if actual==nil{return false}
  actual=types.Default(actual)
  v:=values[j]
  if c.uses[v]!=1{return false}
  s:=sample{arg:arg,typ:actual,value:v,boxed:v}
  if !types.Identical(actual,anyType){
   op,ok:=ix.producer(v);pos:=ix.positions[v]
   if !ok||pos.block!=block.ID||pos.index<=fmtAt.index||pos.index>=packAt.index||
    len(op.Inputs)!=1||!valid(v,anyType,call.Span)||
    !reflect.DeepEqual(op,IRInstr{Op:IRBox,Type:f.Values[v].Type,Span:call.Span,Inputs:op.Inputs,Results:[]IRValueID{v}})||
    !ix.instructionAt(pos,op){return false}
   s.value=op.Inputs[0];s.boxAt=pos;s.box=true;boxCount++
   if pos.index<firstBox{firstBox=pos.index}
  }else if !valid(v,anyType,p.SpanNode(ast.Unparen(arg)))&& !valid(v,anyType,p.SpanNode(arg)){return false}
  if c.uses[s.value]!=1||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,s.value),actual){return false}
  samples[j]=s
 }
 if firstBox!=packAt.index-boxCount{return false}
 nextBox:=firstBox
 for j,s:=range samples{
  before:=typedIRStaticCallablePosition{block.ID,firstBox}
  if !x.value(s.arg,s.value,s.typ,before,0,false){return false}
  from:=ix.positions[s.value]
  if from.block!=block.ID||from.index<=x.after.index||from.index>=firstBox{return false}
  x.after=from
  if s.box{
   if s.boxAt.index!=nextBox{return false}
   auth[s.boxAt]=true;nextBox++
  }
  spec:=specs[j];d.spec=&spec
  if types.Identical(s.typ,anyType){
   // Exact selected indexed-formal receipt, never an arbitrary
   // dynamic/forwarded interface. Existing current caller proof is
   // reused unchanged.
   if s.box||spec.verb!='v'{return false}
   load,ok:=ix.producer(s.value);if !ok{return false}
   family,ok:=q.closedIndexedInterfaceFormalFamily(f,s.value,load)
   if !ok||len(family)==0{return false}
   for atom:=range family{
    if atom!=(typedIRDirectAtom{kind:directFamilyConcrete,typ:atom.typ})||
     atom.typ==0||int(atom.typ)>=len(p.Types)||!typedIRPlainPanicMixedScalar(p.Types[atom.typ].Go,'v'){return false}
   }
  }else{
   if !s.box{return false}
   proof,e:=q.Box(s.typ,anyType)
   if e!=nil||proof==nil||proof.Nil||proof.ReuseDynamic||proof.Dynamic==nil||!types.Identical(proof.Dynamic.Go,s.typ){return false}
   if spec.verb=='p'{
    // Existing pointer owner proves actual diagnostic carrier,
    // full observed-address compatibility and actual sole sink.
    if !typedIRFmtPointerAddressType(p,s.typ){return false}
   }else if !typedIRPlainPanicMixedScalar(s.typ,spec.verb){return false}
  }
  if err:=d.value(s.boxed);err!=nil{return false}
 }
 if nextBox!=packAt.index{return false}
 // Every physical op between literal and pack belongs to a checked
 // operand/box, no hidden reordered or unmatched sample/effect.
 for j:=fmtAt.index+1;j<packAt.index;j++{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if !auth[pos]{return false}
  op:=block.Instrs[j]
  if len(op.Results)!=1||c.uses[op.Results[0]]!=1{return false}
 }
 for pos:=range auth{if pos.block!=block.ID||pos.index<=fmtAt.index||pos.index>=packAt.index{return false}}
 return true
}
