package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Synchronous source admission is an additional bounded recovery profile.
// Keep the exact existing receipt for the formal and capture ownership,
// then independently rejoin the original scalar effects. No escaping
// callback, unknown target, boxed payload or new trap class is admitted.
type typedIRRecoverSynchronousActive struct {
 formal *typedIRRecoverSynchronousFormalReceipt
 frames map[*IRFunction]IRFunction
 roots []typedIRLoweredReceiverRootSnapshot
 callbacks map[*IRFunction]bool
 formations map[typedIRRecoverSite]bool
 transfers map[typedIRRecoverSite]bool
}

func typedIRRecoverSynchronousEffectSource(p *IRProgram,f *IRFunction,readonly bool)bool{
 if p==nil||f==nil||f.Body==nil||f.Closure==0||f.Entry!=1||len(f.Blocks)!=2||
  len(f.Params)!=0||len(f.Results)!=0||len(f.Body.List)>32{return false}
 block:=f.Blocks[1]
 if block.ID!=1||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=0||len(block.Term.Targets)!=0{return false}
 source:=p.SourcePackage(f.Package);if source==nil||source.Info==nil{return false}
 info:=source.Info
 census,ok:=typedIRRecoverSynchronousFrameCensus(f);if !ok{return false}
 captured:=map[*types.Var]IRSymbolID{}
 for _,slot:=range f.Captures{
  if slot==0||int(slot)>=len(p.Symbols){return false}
  obj,ok:=p.Symbols[slot].Object.(*types.Var)
  if !ok||obj==nil||captured[obj]!=0{return false};captured[obj]=slot
 }
 capturedSlot:=func(e ast.Expr)IRSymbolID{
  id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return 0}
  obj,_:=info.Uses[id].(*types.Var);return captured[obj]
 }
 builtin:=func(c *ast.CallExpr,name string)bool{
  id,ok:=ast.Unparen(c.Fun).(*ast.Ident);return ok&&info.Uses[id]==types.Universe.Lookup(name)&&!c.Ellipsis.IsValid()
 }
 typ:=func(v IRValueID)types.Type{return typedIRMethodSiteValueType(p,f,v)}
 same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
 one:=func(v IRValueID)bool{return v!=0&&census.uses[v]==1}
 row:=0
 take:=func(kind IROp,span IRSpan)(IRInstr,bool){
  if row>=len(block.Instrs){return IRInstr{},false}
  op:=block.Instrs[row];row++
  return op,op.Op==kind&&op.Span==span&&op.Callee==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&len(op.SelectCases)==0&&!op.SelectDefault
 }
 sample:=func(expr ast.Expr,span IRSpan)(IRValueID,bool){
  slot:=capturedSlot(expr);if slot==0{return 0,false}
  op,ok:=take(IRLoad,span)
  if !ok||op.Symbol!=0||len(op.Inputs)!=0||len(op.Results)!=1||len(op.Places)!=1||
     !typedIRRecoverSynchronousWhole(p,f,op.Places[0],slot)||
     f.Places[op.Places[0]].Span!=p.SpanNode(ast.Unparen(expr))||
     !same(typ(op.Results[0]),p.Symbols[slot].Object.Type())||!one(op.Results[0]){return 0,false}
  return op.Results[0],true
 }
 called:=func(call *ast.CallExpr,name string,args []IRValueID,result bool)(IRValueID,bool){
  op,ok:=take(IRCall,p.SpanNode(call))
  if !ok||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=types.Universe.Lookup(name)||
      op.Instance!=0||len(op.Places)!=0||len(op.Inputs)!=len(args)||typedIRRecoverSourceCall(p,f,op,false)!=call{return 0,false}
  for j,v:=range args{if op.Inputs[j]!=v{return 0,false}}
  if !result{return 0,len(op.Results)==0}
  if len(op.Results)!=1||!one(op.Results[0]){return 0,false};return op.Results[0],true
 }
 if readonly{
  // One straight-line observer prints original scalar captured
  // operands and exactly one actual direct recover nil observation.
  if len(f.Body.List)!=1{return false}
  stmt,ok:=f.Body.List[0].(*ast.ExprStmt);if !ok{return false}
  call,ok:=ast.Unparen(stmt.X).(*ast.CallExpr);if !ok{return false}
  name:="println";if !builtin(call,name){return false}
  values:=[]IRValueID{};recoverCount:=0
  for _,arg:=range call.Args{
   a:=ast.Unparen(arg)
   if capturedSlot(a)!=0{
    v,ok:=sample(a,p.SpanNode(a));if !ok{return false};values=append(values,v);continue
   }
   cond,ok:=a.(*ast.BinaryExpr);if !ok||cond.Op!=token.EQL&&cond.Op!=token.NEQ{return false}
   left,right:=ast.Unparen(cond.X),ast.Unparen(cond.Y)
   nilID,ok:=right.(*ast.Ident);if !ok||info.Uses[nilID]!=types.Universe.Lookup("nil"){return false}
   recv,ok:=left.(*ast.CallExpr);if !ok||!builtin(recv,"recover")||len(recv.Args)!=0{return false}
   v,ok:=called(recv,"recover",nil,true);if !ok||!typedIRRecoveryObservationType(typ(v)){return false}
   op,ok:=take(IRIsNil,p.SpanNode(cond))
   if !ok||op.Symbol!=0||op.Token!=cond.Op||len(op.Inputs)!=1||op.Inputs[0]!=v||len(op.Results)!=1||
     len(op.Places)!=0||!same(typ(op.Results[0]),info.TypeOf(cond))||!one(op.Results[0]){return false}
   values=append(values,op.Results[0]);recoverCount++
  }
  _,ok=called(call,name,values,false)
  return ok&&recoverCount==1&&row==len(block.Instrs)
 }
 if len(f.Body.List)==0{return false}
 for k,s:=range f.Body.List{
  switch stmt:=s.(type){
  case *ast.IncDecStmt:
   slot:=capturedSlot(stmt.X);if slot==0||stmt.Tok!=token.INC&&stmt.Tok!=token.DEC{return false}
   typObject:=p.Symbols[slot].Object.Type()
   basic,ok:=types.Unalias(typObject).Underlying().(*types.Basic);if !ok||basic.Info()&types.IsInteger==0{return false}
   span:=p.SpanNode(stmt)
   v,ok:=sample(stmt.X,span);if !ok{return false}
   oneOp,ok:=take(IRConst,span)
   if !ok||oneOp.Symbol!=0||len(oneOp.Inputs)!=0||len(oneOp.Places)!=0||len(oneOp.Results)!=1||
     oneOp.Constant==nil||oneOp.Constant.Kind()!=constant.Int||oneOp.Constant.ExactString()!="1"||
     !same(typ(oneOp.Results[0]),typObject)||!one(oneOp.Results[0]){return false}
   op,ok:=take(IRBinary,span);want:=token.ADD;if stmt.Tok==token.DEC{want=token.SUB}
   if !ok||op.Symbol!=0||op.Token!=want||len(op.Inputs)!=2||op.Inputs[0]!=v||op.Inputs[1]!=oneOp.Results[0]||
     len(op.Places)!=0||len(op.Results)!=1||!same(typ(op.Results[0]),typObject)||!one(op.Results[0]){return false}
   store,ok:=take(IRStore,span)
   if !ok||store.Symbol!=0||len(store.Inputs)!=1||store.Inputs[0]!=op.Results[0]||len(store.Results)!=0||
     len(store.Places)!=1||!typedIRRecoverSynchronousWhole(p,f,store.Places[0],slot)||
     f.Places[store.Places[0]].Span!=p.SpanNode(ast.Unparen(stmt.X)){return false}
  case *ast.ExprStmt:
   call,ok:=ast.Unparen(stmt.X).(*ast.CallExpr)
   if !ok||k!=len(f.Body.List)-1||!builtin(call,"panic")||len(call.Args)!=1{return false}
   expr:=ast.Unparen(call.Args[0]);tv:=info.Types[expr]
   op,ok:=take(IRConst,p.SpanNode(expr))
   if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String||op.Constant==nil||op.Constant.Kind()!=constant.String||
     !constant.Compare(tv.Value,token.EQL,op.Constant)||len(op.Results)!=1||len(op.Inputs)!=0||len(op.Places)!=0||
     !one(op.Results[0])||(!same(typ(op.Results[0]),types.Typ[types.String])&&!same(typ(op.Results[0]),types.Typ[types.UntypedString])){return false}
   if _,ok=called(call,"panic",[]IRValueID{op.Results[0]},false);!ok{return false}
  default:return false
  }
 }
 return row==len(block.Instrs)
}

func prepareTypedIRRecoverSynchronousActive(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRRecoverSynchronousActive,bool){
 if p==nil||q==nil||q.familyBindings==nil{return nil,false}
 var helper *IRFunction
 for _,f:=range p.Functions{if f!=nil{for _,slot:=range f.Params{
  if slot!=0&&int(slot)<len(p.Symbols)&&typedIRRecoverCallable(typedIRMethodSiteType(p,p.Symbols[slot].Type)){
   if helper!=nil{return nil,false};helper=f
  }
 }}}
 if helper==nil{return nil,true}
 if len(p.Functions)>36||len(p.Packages)!=2||p.SourcePackage(1)==nil||p.SourcePackage(1).Type==nil||p.SourcePackage(1).Info==nil||
   len(p.SourcePackage(1).Type.Imports())!=0||len(p.SourcePackage(1).Info.InitOrder)!=0||len(p.Packages[1].InitFuncs)!=0{return nil,false}
 receipt,e:=prepareTypedIRRecoverSynchronousFormalTargets(p,q.familyBindings,helper)
 if e!=nil||receipt==nil||!typedIRRecoverSynchronousEffectSource(p,receipt.observer,true){return nil,false}
 a:=&typedIRRecoverSynchronousActive{formal:receipt,frames:map[*IRFunction]IRFunction{},callbacks:map[*IRFunction]bool{},formations:map[typedIRRecoverSite]bool{},transfers:map[typedIRRecoverSite]bool{}}
 entry:=p.Function(p.Entry);if entry==nil||entry.Decl==nil{return nil,false}
 for _,target:=range receipt.targets{
  if !typedIRRecoverSynchronousEffectSource(p,target.target,false){return nil,false}
  a.callbacks[target.target]=true;a.formations[target.formation]=true;a.transfers[target.transfer]=true
 }
 for _,f:=range p.Functions{
  if f==nil{return nil,false}
  if f!=entry&&f!=helper&&f!=receipt.observer&&!a.callbacks[f]{
   if !f.InitOwner||len(f.Blocks)!=2||len(f.Blocks[1].Instrs)!=0{return nil,false}
  }
  snapshot:=typedIRInterfaceInventoryCloneBody(f)
  snapshot.readableGlobalOrigin=nil
  a.frames[f]=snapshot
 }
 roots,ok:=typedIRLoweredReceiverRootSnapshots(p,[]ast.Node{helper.Decl,entry.Decl})
 if !ok{return nil,false};a.roots=roots
 for _,row:=range p.Symbols[1:]{if row.Kind==IRSymbolVar&&(row.Global||row.External){return nil,false}}
 return a,true
}

func(a *typedIRRecoverSynchronousActive) current(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if a==nil{return true}
 next,ok:=prepareTypedIRRecoverSynchronousActive(p,q)
 return ok&&next!=nil&&reflect.DeepEqual(a,next)
}

func(a *typedIRRecoverSynchronousActive) captureFrame(f *IRFunction)bool{
 return a!=nil&&(f==a.formal.helper||f==a.formal.observer||a.callbacks[f]||f==a.formal.program.Function(a.formal.program.Entry))
}

func(e irRustEmitter) recoverSynchronousDeferred(i IRInstr)(string,error){
 a:=e.recoverPlan.synchronous
 if a==nil||!a.current(e.p,e.interfaces)||a.formal.registration!=e.recoverPlan.site(e)||i.Callee==0{return "",fmt.Errorf("different prepared synchronous recovery registration")}
 f:=a.formal.observerFormation
 form:=f.owner.Blocks[f.block].Instrs[f.index]
 if form.Op!=IRMakeClosure||len(form.Results)!=1||form.Results[0]!=i.Callee||len(form.Places)!=len(a.formal.observerCaptures){return "",fmt.Errorf("different actual captured recovery formation")}
 code:="{ let go_formed_literal = "+e.value(i.Callee)+"; go_formed_literal.require_formed();\n"
 args:=[]string{}
 for j,pl:=range form.Places{
  expr,_,err:=e.callableCapturePlace(e.fn,pl);if err!=nil{return "",err}
  name:=fmt.Sprintf("_go_recover_capture_%d",j)
  code+="let "+name+" = "+expr+";\n";args=append(args,name+".clone()")
 }
 args=append(args,"go_recovery")
 code+="go_deferred.push(Box::new(move |go_recovery| { "+e.symbol(a.formal.observer.Symbol)+"("
 for j,arg:=range args{if j>0{code+=", "};code+=arg}
 return code+"); }));\n}\n",nil
}
