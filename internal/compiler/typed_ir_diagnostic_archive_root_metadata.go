package compiler

import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "slices"
 "reflect"
)

// This explicitly caller-owned metadata cut records a checked standard
// method, not a provider, a file layout, or permission to execute I/O.
// The initial readonly method grammar is bounded to an early nil guard
// and a terminal direct boolean cut with a nested metadata result.
type typedIRArchiveRootMetadataSource struct{
 root *typedIRArchiveFocusDecl
 method *types.Func
 call,outer *ast.CallExpr
 guard *ast.IfStmt
 logical,left,right *ast.BinaryExpr
 recv *ast.Ident
 guardField,callField,scalarField *ast.SelectorExpr
 falseReturn,finalReturn *ast.ReturnStmt
 operand int
 site typedIRArchiveDiagnosticFocusedCall
 sourceSHA,declSHA string
}
type typedIRArchiveRootMetadataCallReceipt struct{
 Site typedIRArchiveDiagnosticSourceCall `json:"site"`
 Signature string `json:"signature"`
 SDKFile string `json:"sdk_file"`
 SDKFileSHA256 string `json:"sdk_file_sha256"`
 SDKDeclarationSHA256 string `json:"sdk_declaration_sha256"`
 Instance IRInstanceID `json:"instance"`
 Symbol IRSymbolID `json:"symbol"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 MethodValue,ReceiverValue,ReceiverBase,Result IRValueID
 CallerOwned bool `json:"caller_owned"`
}
type typedIRArchiveRootMetadataReceipt struct{
 Call typedIRArchiveRootMetadataCallReceipt `json:"call"`
 Guard,ShortCircuit typedIRArchiveLexicalConditional
 FileField,ScalarField int
 LogicalSlot IRSymbolID
 OuterBlock IRBlockID
 OuterInstruction int
 OuterMetadataOperand int
}
func typedIRArchiveRootMetadataSourceFor(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,sig *types.Signature,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootMetadataSource,error){
 fail:=func(reason string)(*typedIRArchiveRootMetadataSource,error){return nil,fmt.Errorf("unproved readonly metadata method source: %s",reason)}
 if l==nil||root==nil||root.owner==nil||root.owner.Info==nil||root.decl==nil||root.decl.Body==nil||focus==nil||
  sig==nil||sig.Recv()==nil||sig.Params().Len()!=0||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
  !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])||len(root.decl.Body.List)!=2||len(focus.Sites)!=2||len(focus.CutDeclarations)!=1{return fail("bounded readonly receiver method")}
 if _,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);!ok{return fail("checked pointer receiver")}
 info:=root.owner.Info
 guard,ok:=root.decl.Body.List[0].(*ast.IfStmt);if !ok||guard.Init!=nil||guard.Else!=nil||len(guard.Body.List)!=1{return fail("exact early nil guard")}
 logical,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr);if !ok||logical.Op!=token.LOR{return fail("short-circuit receiver/file nil guard")}
 left,lok:=ast.Unparen(logical.X).(*ast.BinaryExpr);right,rok:=ast.Unparen(logical.Y).(*ast.BinaryExpr)
 if !lok||!rok||left.Op!=token.EQL||right.Op!=token.EQL{return fail("exact source nil comparisons")}
 isNil:=func(x ast.Expr)bool{id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&info.Uses[id]==types.Universe.Lookup("nil")}
 recv,ok:=ast.Unparen(left.X).(*ast.Ident);if !ok||info.Uses[recv]!=sig.Recv()||!isNil(left.Y)||!isNil(right.Y){return fail("exact checked receiver nil operand")}
 field:=func(x ast.Expr)(*ast.SelectorExpr,*types.Var,bool){
  n,ok:=ast.Unparen(x).(*ast.SelectorExpr);if !ok{return nil,nil,false}
  id,ok:=ast.Unparen(n.X).(*ast.Ident);if !ok||info.Uses[id]!=sig.Recv(){return nil,nil,false}
  sel:=info.Selections[n];if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||!types.Identical(sel.Recv(),sig.Recv().Type()){return nil,nil,false}
  obj,ok:=sel.Obj().(*types.Var);return n,obj,ok&&info.Uses[n.Sel]==obj
 }
 guardField,obj,ok:=field(right.X);if !ok{return fail("exact checked file field nil operand")}
 ptr,ok:=types.Unalias(obj.Type()).(*types.Pointer);if !ok{return fail("opaque pointer field")}
 named,ok:=types.Unalias(ptr.Elem()).(*types.Named)
 if !ok||named.Obj().Pkg()==nil||named.Obj().Pkg().Path()!="os"||named.Obj().Name()!="File"{return fail("canonical opaque file pointer type")}
 actual,e:=l.check("os");if e!=nil||actual!=named.Obj().Pkg()||!actual.Complete()||actual.Scope().Lookup("File")!=named.Obj()||entries["os"]!=nil{return fail("actual canonical opaque SDK owner")}
 falseReturn,ok:=guard.Body.List[0].(*ast.ReturnStmt);if !ok||len(falseReturn.Results)!=1{return fail("exact source false exit")}
 tv:=info.Types[ast.Unparen(falseReturn.Results[0])];if tv.Value==nil||tv.Value.Kind()!=constant.Bool||constant.BoolVal(tv.Value){return fail("exact false exit value")}
 finalReturn,ok:=root.decl.Body.List[1].(*ast.ReturnStmt);if !ok||len(finalReturn.Results)!=1{return fail("terminal direct checked call")}
 outer,ok:=ast.Unparen(finalReturn.Results[0]).(*ast.CallExpr);if !ok||outer.Ellipsis.IsValid()||len(outer.Args)!=2{return fail("bounded direct cut arguments")}
 fn,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,outer.Fun)
 target,ok:=fn.(*types.Func);if !ok||generic||sel!=nil||kind!="direct_function"||target.Pkg()==nil||target.Origin()!=target{return fail("direct checked terminal cut")}
 cs,ok:=target.Type().(*types.Signature);if !ok||cs.Recv()!=nil||cs.Variadic()||cs.Params().Len()!=2||cs.Results().Len()!=1||!types.Identical(cs.Results().At(0).Type(),types.Typ[types.Bool]){return fail("actual direct boolean cut signature")}
 var call *ast.CallExpr;at:=-1;var scalar *ast.SelectorExpr
 for j,arg:=range outer.Args{
  if x,ok:=ast.Unparen(arg).(*ast.CallExpr);ok{if call!=nil{return fail("one nested metadata call")};call=x;at=j;continue}
  n,v,ok:=field(arg);if !ok||v==obj||!typedIRArchiveLexicalType(v.Type(),false)||!types.Identical(v.Type(),cs.Params().At(j).Type()){return fail("checked primitive receiver field argument")};scalar=n
 }
 if call==nil||scalar==nil||at<0||call.Ellipsis.IsValid()||len(call.Args)!=0||!types.Identical(cs.Params().At(at).Type(),types.Typ[types.String]){return fail("nested checked metadata string")}
 methodFun,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual metadata selector")}
 callField,v,ok:=field(methodFun.X);if !ok||v!=obj{return fail("metadata receiver differs from guarded file field")}
 method,ok:=info.Uses[methodFun.Sel].(*types.Func);selection:=info.Selections[methodFun]
 if !ok||method.Name()!="Name"||method.Pkg()!=actual||method.Origin()!=method||selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=method||
  !types.Identical(selection.Recv(),obj.Type())||len(selection.Index())!=1||!selection.Indirect(){return fail("canonical checked selected metadata method")}
 ms,ok:=method.Type().(*types.Signature);if !ok||ms.Recv()==nil||!types.Identical(ms.Recv().Type(),obj.Type())||ms.Variadic()||ms.Params().Len()!=0||
  ms.Results().Len()!=1||!types.Identical(ms.Results().At(0).Type(),types.Typ[types.String]){return fail("exact canonical metadata method signature")}
 found,index,indirect:=types.LookupFieldOrMethod(obj.Type(),true,actual,"Name")
 if found!=method||!slices.Equal(index,selection.Index())||indirect!=selection.Indirect(){return fail("independently checked metadata method selection")}
 tf:=l.c.fs.File(root.file.Pos());if tf==nil{return fail("exact checked source extent")}
 var site typedIRArchiveDiagnosticFocusedCall
 for _,row:=range focus.Sites{
  if row.Site.Start==tf.Offset(call.Pos())&&row.Site.End==tf.Offset(call.End())&&row.Site.Kind=="opaque_callable"&&row.Boundary=="opaque_package"&&row.Site.Package=="os"&&row.Site.Name=="Name"&&row.Site.Target==""&&row.Site.Receiver=="*os.File"&&
   typedIRArchiveClosureSelectionMatches(selection,row.Site){site=row}
 }
 if site.Site.Owner!=root.row.ID{return fail("exact opaque metadata source call receipt")}
 const sha="85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"
 const decl="864ada6f103e2f3a0e490ea8b4490dde145a1f493e6032a738ebf993182efdc1"
 raw:=typedIRArchiveLexicalSDKSource("os","file.go",sha,rows,budget,map[string][]byte{})
 if len(raw)!=30167||budget.spendHash(46)!=nil||externalSHA(raw[2015:2061])!=decl||string(raw[2015:2061])!="func (f *File) Name() string { return f.name }"{return fail("different selected canonical SDK metadata source")}
 return &typedIRArchiveRootMetadataSource{root:root,method:method,call:call,outer:outer,guard:guard,logical:logical,left:left,right:right,recv:recv,guardField:guardField,callField:callField,scalarField:scalar,falseReturn:falseReturn,finalReturn:finalReturn,operand:at,site:site,sourceSHA:sha,declSHA:decl},nil
}

func typedIRRootMetadataFieldSample(p *IRProgram,f *IRFunction,expr *ast.SelectorExpr,sample ast.Node,id IRValueID,points map[IRValueID]typedIRArchiveRootCutProducer,fields map[IRPlaceID]typedIRArchiveRootCutField)(IRValueID,IRPlaceID,IRPlaceID,IRPlaceID,bool){
 if p==nil||f==nil||expr==nil||sample==nil||id==0||int(id)>=len(f.Values){return 0,0,0,0,false}
 a,ok:=points[id];op:=a.op
 if !ok||op.Op!=IRLoad||op.Span!=p.SpanNode(sample)||len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]!=id||op.Type!=f.Values[id].Type||f.Values[id].Span!=op.Span{return 0,0,0,0,false}
 pi:=op.Places[0];if pi==0||int(pi)>=len(f.Places){return 0,0,0,0,false}
 pl:=f.Places[pi];field:=fields[pi]
 if field.expr!=expr||field.field==nil||pl.Kind!=IRPlaceField||pl.Span!=p.SpanNode(expr)||pl.Type!=op.Type||len(pl.Field)!=1||pl.Field[0]!=field.ordinal||
  pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Base!=0||pl.Index!=0||pl.Symbol!=0{return 0,0,0,0,false}
 parent:=f.Places[pl.Parent]
 if parent.Kind!=IRPlaceDeref||parent.Base==0||int(parent.Base)>=len(f.Values)||parent.Parent!=0||parent.Index!=0||parent.Symbol!=0||len(parent.Field)!=0{return 0,0,0,0,false}
 base,ok:=points[parent.Base];x,okID:=ast.Unparen(expr.X).(*ast.Ident)
 if !ok||!okID||base.op.Op!=IRLoad||base.op.Span!=p.SpanNode(x)||len(base.op.Places)!=1||len(base.op.Results)!=1||base.op.Results[0]!=parent.Base||
  base.op.Type!=f.Values[parent.Base].Type||base.block!=a.block||base.index>=a.index{return 0,0,0,0,false}
 slot:=base.op.Places[0];if slot==0||int(slot)>=len(f.Places){return 0,0,0,0,false}
 root:=f.Places[slot]
 if root.Kind!=IRPlaceSymbol||root.Symbol!=f.Receiver||root.Span!=p.SpanNode(x)||root.Type!=base.op.Type||root.Parent!=0||root.Base!=0||root.Index!=0||len(root.Field)!=0{return 0,0,0,0,false}
 return parent.Base,pi,pl.Parent,slot,true
}
func(m *typedIRArchiveRootMetadataSource)callPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,i int,op IRInstr,
 points map[IRValueID]typedIRArchiveRootCutProducer,fields map[IRPlaceID]typedIRArchiveRootCutField,symbol IRSymbolID,instance IRInstanceID)(*typedIRArchiveRootMetadataCallReceipt,error){
 fail:=func()(*typedIRArchiveRootMetadataCallReceipt,error){return nil,fmt.Errorf("different exact sampled opaque metadata method call")}
 if m==nil||p==nil||b==nil||b.Graph==nil||f==nil||symbol==0||instance==0||block==0||int(block)>=len(f.Blocks)||i<0||i>=len(f.Blocks[block].Instrs){return fail()}
 goType:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go}
 value:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values){return nil};return goType(f.Values[id].Type)}
 ref,ok:=b.Graph.Resolve(f.Instance,m.call.Fun)
 if !ok||ref.Origin!=m.method||ref.Instance!=instance||ref.Signature==nil||ref.DynamicInterface||
  ref.Kind!=typedIRBoundMethod||ref.Selection==nil||!typedIRArchiveClosureSelectionMatches(ref.Selection,m.site.Site)||ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0||
  !types.Identical(ref.Signature,m.method.Type())||
  !types.Identical(goType(op.Type),ref.Signature)||op.Op!=IRCall||op.Span!=p.SpanNode(m.call)||op.Symbol!=0||op.Instance!=0||op.Callee==0||
  len(op.Inputs)!=0||len(op.Results)!=1||len(op.Places)!=0||op.Ellipsis||op.Spread||!types.Identical(value(op.Results[0]),types.Typ[types.String]){return fail()}
 method,ok:=points[op.Callee]
 if !ok||method.block!=block||method.index>=i||method.op.Op!=IRMethodRef||method.op.Symbol!=symbol||method.op.Instance!=instance||
  method.op.Span!=p.SpanNode(m.call.Fun)||method.op.Receiver!=IRReceiverPointer||len(method.op.FieldPath)!=0||
  len(method.op.Inputs)!=1||len(method.op.Results)!=1||method.op.Results[0]!=op.Callee||!types.Identical(goType(method.op.Type),ref.Signature){return fail()}
 recv:=method.op.Inputs[0]
 if !types.Identical(value(recv),m.method.Type().(*types.Signature).Recv().Type())||!types.Identical(ref.DeclaredReceiver,m.method.Type().(*types.Signature).Recv().Type()){return fail()}
 expr,ok:=ast.Unparen(ref.ReceiverBase).(*ast.SelectorExpr);if !ok||expr!=m.callField{return fail()}
 base,_,_,_,ok:=typedIRRootMetadataFieldSample(p,f,expr,m.call.Fun,recv,points,fields)
 if !ok||points[base].block!=block||points[recv].block!=block||points[recv].index>=method.index{return fail()}
 return &typedIRArchiveRootMetadataCallReceipt{Site:m.site.Site,Signature:"func() string",SDKFile:"os/file.go",
  SDKFileSHA256:m.sourceSHA,SDKDeclarationSHA256:m.declSHA,Instance:instance,Symbol:symbol,Block:block,Instruction:i,MethodValue:op.Callee,
  ReceiverValue:recv,ReceiverBase:base,Result:op.Results[0],CallerOwned:true},nil
}

func(m *typedIRArchiveRootMetadataSource)physical(p *IRProgram,f *IRFunction,points map[IRValueID]typedIRArchiveRootCutProducer,
 fields map[IRPlaceID]typedIRArchiveRootCutField,call *typedIRArchiveRootMetadataCallReceipt,outer []typedIRArchiveRootCutIRCallRow)(*typedIRArchiveRootMetadataReceipt,error){
 fail:=func(reason string)(*typedIRArchiveRootMetadataReceipt,error){return nil,fmt.Errorf("unproved readonly metadata physical IR: %s",reason)}
 if m==nil||p==nil||f==nil||call==nil||!call.CallerOwned||len(outer)!=1||len(f.Params)!=0||len(f.Locals)!=1||len(f.Results)!=1||
  f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||p.Symbols[f.Receiver].Object!=m.root.origin.Type().(*types.Signature).Recv(){return fail("bounded private receiver method frame")}
 slot:=f.Locals[0];if slot==0||int(slot)>=len(p.Symbols)||slot==f.Receiver{return fail("one logical guard temporary")}
 temp:=p.Symbols[slot]
 if temp.ID!=slot||temp.Object!=nil||temp.Kind!=IRSymbolVar||temp.Package!=f.Package||temp.Global||temp.External||temp.Span!=p.SpanNode(m.logical)||
  temp.Type==0||int(temp.Type)>=len(p.Types)||!types.Identical(p.Types[temp.Type].Go,m.root.owner.Info.TypeOf(m.logical))||
  !types.Identical(p.Types[temp.Type].Go,types.Typ[types.Bool])&&!types.Identical(p.Types[temp.Type].Go,types.Typ[types.UntypedBool]){return fail("exact synthetic boolean guard temporary")}
 q:=&typedIRArchiveLexicalPhysical{p:p,f:f,info:m.root.owner.Info,points:points,owned:map[IRSymbolID]bool{f.Receiver:true,slot:true},
  used:map[[2]int]bool{},places:map[IRPlaceID]bool{},branches:map[IRBlockID]bool{},returns:map[IRBlockID]bool{},
  joins:map[IRSpan]IRBlockID{},jumpOrigins:map[IRBlockID]typedIRArchiveLexicalJumpOrigin{}}
 mark:=func(id IRValueID)bool{a,ok:=q.point(id);return ok&&q.mark(a.block,a.index)}
 fieldSample:=func(expr *ast.SelectorExpr,id IRValueID)(IRValueID,bool){
  var sample ast.Node=expr;if expr==m.callField{sample=m.call.Fun}
  base,pl,parent,root,ok:=typedIRRootMetadataFieldSample(p,f,expr,sample,id,points,fields)
  if !ok||!mark(base)||!mark(id){return 0,false}
  q.places[pl]=true;q.places[parent]=true;q.places[root]=true;return base,true
 }
 var left,right IRValueID
 seen:=map[IRValueID]*ast.BinaryExpr{}
 var nilValue func(*ast.BinaryExpr,IRValueID,int)bool
 nilValue=func(expr *ast.BinaryExpr,id IRValueID,depth int)bool{
  if depth>2{return false};if old:=seen[id];old!=nil{return old==expr}
  a,ok:=q.point(id);if !ok{return false};op:=a.op;row:=f.Values[id];sp:=p.SpanNode(expr)
  actual,want:=q.goType(row.Type),q.info.TypeOf(expr)
  boolean:=func(t types.Type)bool{return types.Identical(t,types.Typ[types.Bool])||types.Identical(t,types.Typ[types.UntypedBool])}
  if !boolean(actual)||!boolean(want)||!types.AssignableTo(want,actual)||row.Span!=op.Span||op.Type!=row.Type{return false}
  if op.Op==IRConvert{
   if !irIsUntyped(want)||len(op.Inputs)!=1||len(op.Places)!=0||op.Span!=sp&&op.Span!=p.SpanNode(m.logical)||
    !q.before(op.Inputs[0],a.block,a.index)||!nilValue(expr,op.Inputs[0],depth+1)||!mark(id){return false}
   seen[id]=expr;return true
  }
  if op.Op!=IRIsNil||op.Token!=token.EQL||op.Span!=sp||len(op.Inputs)!=1||len(op.Places)!=0||op.Symbol!=0||op.Callee!=0||op.Constant!=nil||
   !q.before(op.Inputs[0],a.block,a.index)||!mark(id){return false}
  seen[id]=expr;v:=op.Inputs[0]
  if expr==m.left{
   if left!=0{return false};left=id
   x,ok:=q.point(v);if !ok||x.op.Op!=IRLoad||x.op.Span!=p.SpanNode(m.recv)||len(x.op.Places)!=1||
    !q.whole(x.op.Places[0],f.Receiver,p.SpanNode(m.recv))||!mark(v){return false}
  }else{
   if expr!=m.right||right!=0{return false};right=id
   if _,ok:=fieldSample(m.guardField,v);!ok{return false}
  }
  return true
 }
 logicalBranch,t,ok:=q.branch(m.logical)
 if !ok||logicalBranch!=f.Entry||!q.before(t.Inputs[0],logicalBranch,len(f.Blocks[logicalBranch].Instrs))||!nilValue(m.left,t.Inputs[0],0){return fail("exact receiver nil short-circuit entry")}
 // OR evaluates the second comparison only on the first false edge.
 rhs,skip:=t.Targets[1],t.Targets[0]
 guardBranch,g,ok:=q.branch(m.guard);if !ok||guardBranch!=skip+1||skip!=rhs+1{return fail("exact nil guard join")}
 joined,ok:=q.point(g.Inputs[0]);sp:=p.SpanNode(m.logical)
 if !ok||joined.block!=guardBranch||joined.op.Op!=IRLoad||joined.op.Span!=sp||len(joined.op.Places)!=1||
  !q.whole(joined.op.Places[0],slot,sp)||!q.before(g.Inputs[0],guardBranch,len(f.Blocks[guardBranch].Instrs))||!mark(g.Inputs[0])||
  !q.setJoin(sp,guardBranch)||!q.expectJump(skip,guardBranch,sp){return fail("exact joined nil predicate storage")}
 var initial,skipped,evaluated typedIRArchiveRootCutProducer
 for _,a:=range q.stores(slot){
  if !q.store(a,slot,sp,sp){return fail("different exact nil guard temporary store")}
  switch{
  case a.block==logicalBranch:if initial.block!=0{return fail("duplicate initial guard store")};initial=a
  case a.block==skip:if skipped.block!=0{return fail("duplicate skipped guard store")};skipped=a
  case a.block==rhs:if evaluated.block!=0{return fail("duplicate right guard store")};evaluated=a
  default:return fail("unexpected nil temporary store")
  }
 }
 if initial.block==0||skipped.block==0||evaluated.block==0{return fail("complete short-circuit guard stores")}
 d,ok:=q.declare(slot,sp);if !ok||d.block!=logicalBranch||d.index+2!=initial.index{return fail("exact guard temporary initialization")}
 zeroID:=initial.op.Inputs[0];zero,ok:=q.point(zeroID)
 if !ok||zero.block!=logicalBranch||zero.index!=d.index+1||zero.op.Op!=IRZero||zero.op.Span!=sp||len(zero.op.Inputs)!=0||len(zero.op.Places)!=0||
  zero.op.Type!=temp.Type||f.Values[zeroID].Type!=temp.Type||f.Values[zeroID].Span!=sp||!mark(zeroID){return fail("exact guard zero producer")}
 if !nilValue(m.left,skipped.op.Inputs[0],0)||!nilValue(m.right,evaluated.op.Inputs[0],0)||left==0||right==0||
  !q.region(m.right,rhs,skip)||!q.expectJump(rhs,guardBranch,sp){return fail("exact short-circuit right nil predicate")}
 yes,no:=g.Targets[0],g.Targets[1];done:=no+1;guardSpan:=p.SpanNode(m.guard)
 if no!=yes+1||!q.setJoin(guardSpan,done)||len(f.Blocks[no].Instrs)!=0||!q.expectJump(no,done,guardSpan)||
  !q.region(m.guard.Body,yes,no){return fail("exact early return and safe continuation")}
 tFalse:=f.Blocks[yes].Term
 if tFalse.Kind!=IRReturn||tFalse.Span!=p.SpanNode(m.falseReturn)||len(tFalse.Inputs)!=1||len(tFalse.Targets)!=0||tFalse.UseResultSlots{return fail("exact nil early false return")}
 zeroRet,ok:=q.point(tFalse.Inputs[0]);if !ok||zeroRet.block!=yes||zeroRet.op.Op!=IRConst||zeroRet.op.Span!=p.SpanNode(m.falseReturn.Results[0])||
  zeroRet.op.Constant==nil||zeroRet.op.Constant.Kind()!=constant.Bool||constant.BoolVal(zeroRet.op.Constant)||!types.Identical(q.goType(f.Values[tFalse.Inputs[0]].Type),types.Typ[types.Bool])||
  !q.before(tFalse.Inputs[0],yes,len(f.Blocks[yes].Instrs))||!mark(tFalse.Inputs[0]){return fail("exact early false constant")}
 actual:=outer[0];if actual.Block!=done||call.Block!=done||actual.Instruction<=call.Instruction||
  len(actual.Inputs)!=2||len(actual.Results)!=1||actual.Inputs[m.operand]!=call.Result||actual.Site.Start!=p.SpanNode(m.outer).Start||
  !q.reach(f.Entry,done)||q.reachAvoid(f.Entry,done,no){return fail("exact guarded nested metadata return continuation")}
 opaqueBase,ok:=fieldSample(m.callField,call.ReceiverValue);if !ok||opaqueBase!=call.ReceiverBase||!mark(call.MethodValue)||!mark(call.Result){return fail("exact guarded metadata receiver sample")}
 scalarID:=actual.Inputs[1-m.operand]
 scalarBase,ok:=fieldSample(m.scalarField,scalarID);if !ok{return fail("exact outer primitive source field sample")}
 if points[scalarBase].block!=done||points[scalarID].block!=done||points[opaqueBase].block!=done||
  points[call.ReceiverValue].index>=points[call.MethodValue].index||points[call.MethodValue].index>=call.Instruction||
  m.operand==0&&call.Instruction>=points[scalarBase].index||m.operand==1&&points[scalarID].index>=points[opaqueBase].index{return fail("exact nested metadata argument execution chronology")}
 result:=actual.Results[0];a,ok:=q.point(result)
 if !ok||a.block!=done||a.index!=actual.Instruction||a.op.Op!=IRCall||a.op.Span!=p.SpanNode(m.outer)||!slices.Equal(a.op.Inputs,actual.Inputs)||
  a.op.Symbol!=actual.Symbol||a.op.Instance!=actual.Instance||a.op.Callee!=0||!mark(result){return fail("exact outer direct boolean cut")}
 ret:=f.Blocks[done].Term
 if ret.Kind!=IRReturn||ret.Span!=p.SpanNode(m.finalReturn)||ret.UseResultSlots||len(ret.Targets)!=0||len(ret.Inputs)!=1||ret.Inputs[0]!=result||
  !q.before(result,done,len(f.Blocks[done].Instrs)){return fail("exact terminal direct cut result")}
 total,jumps,branches,returns:=0,0,0,0
 for _,block:=range f.Blocks[1:]{
  total+=len(block.Instrs)
  switch block.Term.Kind{
  case IRJump:origin,ok:=q.jumpOrigins[block.ID];if !ok||!q.jump(block.ID,origin.target,origin.span){return fail("unproved metadata continuation")};jumps++
  case IRBranch:if !q.branches[block.ID]{return fail("unproved metadata branch")};branches++
  case IRReturn:if block.ID!=yes&&block.ID!=done{return fail("unproved metadata return")};returns++
  default:return fail("unproved metadata terminator")
  }
 }
 if total!=len(q.used)||len(q.places)!=len(f.Places)-1||jumps!=len(q.jumpOrigins)||branches!=2||returns!=2{return fail("complete exact readonly metadata instruction/place/CFG custody")}
 file:=m.root.owner.Info.Selections[m.callField];scalar:=m.root.owner.Info.Selections[m.scalarField]
 return &typedIRArchiveRootMetadataReceipt{Call:*call,Guard:q.conditional(guardBranch,yes,no,done,guardSpan),
  ShortCircuit:q.conditional(logicalBranch,skip,rhs,guardBranch,sp),FileField:file.Index()[0],ScalarField:scalar.Index()[0],LogicalSlot:slot,
  OuterBlock:actual.Block,OuterInstruction:actual.Instruction,OuterMetadataOperand:m.operand},nil
}

/* Rejoin the actual selected SDK bytes, checked source, and the complete
   private physical frame before and after ordinary metadata rendering.
   The diagnostic source-only route has no emission authority itself. */
func typedIRArchiveRootMetadataEmissionRejoin(l *typedIRLoader,rows []map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)error{
 fail:=func(reason string)error{return fmt.Errorf("different exact rejoined readonly metadata fragment: %s",reason)}
 if l==nil||len(rows)!=1||p==nil||b==nil||b.Program!=p||f==nil||plan==nil||plan.root==nil||plan.root.origin==nil||plan.metadata==nil||local==nil||local.Metadata==nil||budget==nil||
  len(plan.scalarReads)!=0||len(plan.readIndexes)!=0||len(plan.errorReads)!=0||plan.alias!=nil||plan.descriptor!=nil||
  typedIRArchiveRootCutSliceArgumentCount(plan)!=0||local.SliceArgumentViews!=0||local.Alias!=nil||local.ReceiverDescriptor!=nil||
  len(local.ScalarReads)!=0||len(local.ErrorReads)!=0||len(local.ReadIndexes)!=0||len(local.Calls)!=1||len(plan.targets)!=2||
  len(f.Params)!=0||len(f.Results)!=1||f.Results[0]==0||int(f.Results[0])>=len(p.Symbols){return fail("bounded metadata-only caller surface")}
 sig,ok:=plan.root.origin.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||sig.Params().Len()!=0||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return fail("canonical boolean result")}
 result:=p.Symbols[f.Results[0]]
 if b.locals[f.Instance][sig.Results().At(0)]!=f.Results[0]||result.ID!=f.Results[0]||result.Kind!=IRSymbolVar||result.Package!=f.Package||result.Global||result.External||
  result.Type==0||int(result.Type)>=len(p.Types)||!types.Identical(p.Types[result.Type].Go,types.Typ[types.Bool])||result.Object!=sig.Results().At(0){return fail("exact actual ordinary boolean result slot")}
 source,e:=typedIRArchiveRootMetadataSourceFor(l,rows[0],entries,plan.root,plan.focus,sig,budget);if e!=nil{return e}
 if !reflect.DeepEqual(source,plan.metadata){return fail("same actual selected SDK and checked source metadata")}
 actual,e:=plan.verifiedIR(p,b,f,budget);if e!=nil{return e}
 if actual==nil||!reflect.DeepEqual(actual,local){return fail("same actual ordinary physical metadata receipt")}
 return nil
}
