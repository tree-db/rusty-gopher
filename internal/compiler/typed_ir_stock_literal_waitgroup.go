package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Exact nominal source eligibility for a provisional shared group capture.
// It is not a Send grant: the ordinary stock transaction must subsequently
// authenticate the whole command/physical batch before emission.
func typedIRLiteralWaitGroupType(t types.Type) *types.Named {
 if t==nil{return nil}
 n,_:=types.Unalias(t).(*types.Named)
 if n==nil||n.Obj()==nil||n.Obj().Pkg()==nil||!n.Obj().Pkg().Complete()||
  n.Obj().Pkg().Path()!="sync"||n.Obj().Pkg().Name()!="sync"||
  n.Obj().Name()!="WaitGroup"||n.Obj().Parent()!=n.Obj().Pkg().Scope()||
  n.Obj().Pkg().Scope().Lookup("WaitGroup")!=n.Obj()||n.TypeParams().Len()!=0{return nil}
 return n
}
func typedIRLiteralWaitGroupGo(parents map[ast.Node]ast.Node,lit *ast.FuncLit,owner ast.Node)bool{
 if lit==nil||owner==nil{return false}
 var n ast.Node=lit
 for {
  par,ok:=parents[n].(*ast.ParenExpr)
  if !ok{break};if par.X!=n{return false};n=par
 }
 call,ok:=parents[n].(*ast.CallExpr)
 if !ok||call.Fun!=n||call.Ellipsis.IsValid(){return false}
 spawn,ok:=parents[call].(*ast.GoStmt)
 return ok&&spawn.Call==call&&typedIRNearestOwner(parents,spawn)==owner
}
// A provisional occurrence is either an immediate expression or the
// actual enclosing defer statement. The whole stock transaction below
// still binds the original physical registration and completion path.
func typedIRLiteralWaitGroupCallParent(parents map[ast.Node]ast.Node,call *ast.CallExpr)(*ast.DeferStmt,bool){
 switch stmt:=parents[call].(type){
 case *ast.ExprStmt:return nil,stmt.X==call
 case *ast.DeferStmt:return stmt,stmt.Call==call
 default:return nil,false
 }
}
func typedIRLiteralWaitGroupCapture(pkg *Package,capture typedIRCapture)bool{
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||capture.Var==nil||capture.Var.Pkg()!=pkg.Type||
  capture.Var.IsField()||capture.Var.Parent()==pkg.Type.Scope()||!capture.SharedCell||
  capture.Iteration!=typedIRCaptureOrdinary{return false}
 record:=typedIRLiteralWaitGroupType(capture.Type)
 if record==nil||!types.Identical(capture.Var.Type(),record)||len(pkg.Type.Imports())!=1||pkg.Type.Imports()[0]!=record.Obj().Pkg(){return false}
 owner,ok:=capture.Owner.(*ast.FuncDecl)
 if !ok||owner.Recv!=nil||owner.Body==nil||owner.Name==nil||owner.Name.Name!="main"||pkg.Type.Name()!="main"||
  pkg.Info.Defs[owner.Name]!=pkg.Type.Scope().Lookup("main"){return false}
 id,ok:=capture.Declaration.(*ast.Ident)
 if !ok||pkg.Info.Defs[id]!=capture.Var{return false}
 var parents map[ast.Node]ast.Node
 for _,f:=range pkg.Files{if f.Pos()<=id.Pos()&&id.End()<=f.End(){
  if parents!=nil{return false};parents=parentNodes(f)
 }}
 if parents==nil||typedIRNearestOwner(parents,id)!=owner{return false}
 decl,ok:=parents[id].(*ast.ValueSpec)
 if !ok||len(decl.Names)!=1||decl.Names[0]!=id||len(decl.Values)!=0||decl.Type==nil||!types.Identical(pkg.Info.TypeOf(decl.Type),record){return false}
 gen,ok:=parents[decl].(*ast.GenDecl)
 if !ok||gen.Tok!=token.VAR{return false}
 ds,ok:=parents[gen].(*ast.DeclStmt)
 if !ok||ds.Decl!=gen||parents[ds]!=owner.Body{return false}
 defs,add,wait:=0,0,0
 immediate,deferred:=0,0
 workers:=map[*ast.FuncLit]int{}
 for n,obj:=range pkg.Info.Defs{if obj==capture.Var{if n!=id{return false};defs++}}
 for n,obj:=range pkg.Info.Uses{
  if obj!=capture.Var{continue}
  if parents[n]==nil{return false}
  sel,ok:=parents[n].(*ast.SelectorExpr)
  if !ok||sel.X!=n{return false}
  selection:=pkg.Info.Selections[sel]
  if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||
   !types.Identical(selection.Recv(),record)||pkg.Info.Uses[sel.Sel]!=selection.Obj(){return false}
  fn,ok:=selection.Obj().(*types.Func)
  if !ok||fn.Origin()!=fn||fn.Pkg()!=record.Obj().Pkg(){return false}
  exact:=types.NewMethodSet(types.NewPointer(record)).Lookup(fn.Pkg(),fn.Name())
  if exact==nil||exact.Obj()!=fn{return false}
  call,ok:=parents[sel].(*ast.CallExpr);if !ok||call.Fun!=sel||call.Ellipsis.IsValid(){return false}
  deferStmt,ok:=typedIRLiteralWaitGroupCallParent(parents,call);if !ok{return false}
  switch actual:=typedIRNearestOwner(parents,n).(type){
  case *ast.FuncDecl:
   if actual!=owner||deferStmt!=nil{return false}
   switch fn.Name(){case "Add":if len(call.Args)!=1{return false};add++;case "Wait":if len(call.Args)!=0{return false};wait++;default:return false}
  case *ast.FuncLit:
   if fn.Name()!="Done"||len(call.Args)!=0||!typedIRLiteralWaitGroupGo(parents,actual,owner){return false}
   if deferStmt!=nil{deferred++}else{immediate++}
   workers[actual]++
  default:return false
  }
 }
 if defs!=1||add!=1||wait!=1||len(workers)==0||len(workers)>64||immediate!=0&&deferred!=0{return false}
 for _,n:=range workers{if n!=1{return false}}
 return true
}

func typedIRLiteralWaitGroupMode(p *IRProgram)bool{
 if p==nil{return false}
 for _,f:=range p.Functions{if f!=nil&&len(f.Blocks)>0{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{if i.Op==IRGoClosure{return true}}}}}
 return false
}
func typedIRLiteralWaitGroupHasSlot(slots []IRSymbolID,root IRSymbolID)bool{
 count:=0
 for _,id:=range slots{if id==root{count++}}
 return count==1
}
func typedIRLiteralWaitGroupFrame(f *IRFunction,entry bool,root IRSymbolID)bool{
 if f==nil||root==0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||f.Receiver!=0||
  f.Body==nil||typedIRSharedDynamicFrameFor(f)==nil||len(f.Results)!=0{return false}
 if entry{return f.Closure==0&&f.Decl!=nil&&f.Body==f.Decl.Body&&len(f.Captures)==0&&typedIRLiteralWaitGroupHasSlot(f.CapturedCells,root)}
 return f.Decl==nil&&f.Closure!=0&&len(f.CapturedCells)==0&&typedIRLiteralWaitGroupHasSlot(f.Captures,root)
}

// Source launch inverse uses the actual closure and its exact ordered
// binding slots, not a type/name lookup or a copied capture descriptor.
func typedIRLiteralWaitGroupLaunch(b *typedIRInstanceBindings,p *IRProgram,entry *IRFunction,source *Package,stmt *ast.GoStmt,root IRSymbolID,obj *types.Var)(*IRFunction,int,bool){
 if b==nil||b.Program!=p||b.Graph==nil||stmt==nil||stmt.Call==nil{return nil,0,false}
 literal,ok:=ast.Unparen(stmt.Call.Fun).(*ast.FuncLit)
 if !ok||stmt.Call.Ellipsis.IsValid(){return nil,0,false}
 ref,known:=b.Graph.Resolve(entry.Instance,stmt.Call.Fun)
 if !known||ref.Kind!=typedIRClosureValue||ref.Closure==0{return nil,0,false}
 closure:=b.Graph.Closure(ref.Closure)
 if closure==nil||closure.Literal!=literal||closure.Package!=source||closure.Instance!=entry.Instance||closure.Range!=nil||
  closure.Signature==nil||closure.Signature.Variadic()||closure.Signature.Results().Len()!=0||closure.Signature.Params().Len()!=len(stmt.Call.Args){return nil,0,false}
 target:=p.Function(b.closures[closure.ID])
 if !typedIRLiteralWaitGroupFrame(target,false,root)||target.Body!=literal.Body||target.Closure!=closure.ID||target.Instance!=entry.Instance||
  b.actualRangeReturnShell(closure)!=target{return nil,0,false}
 slots,err:=b.ClosureCaptures(closure.ID)
 actual,sourceErr:=b.closureSourceCaptures(closure.ID)
 if err!=nil||sourceErr!=nil||!typedIRRangeReturnIDsSame(slots,actual)||!typedIRRangeReturnIDsSame(slots,target.Captures)||len(slots)!=len(closure.Captures){return nil,0,false}
 n:=-1
 for k,c:=range closure.Captures{
  if c.Var!=obj{if typedIRLiteralWaitGroupType(c.Type)!=nil{return nil,0,false};continue}
  if n>=0||slots[k]!=root||!typedIRLiteralWaitGroupCapture(source,c){return nil,0,false};n=k
 }
 return target,n,n>=0
}
func(q *typedIRWaitGroupProvider) literalFrame(f *IRFunction)bool{
 if q==nil||!q.literal{return false}
 if f!=q.entry&&!q.workers[f]{return false}
 return typedIRLiteralWaitGroupFrame(f,f==q.entry,q.root)
}

// Physical capture load has no corresponding explicit Go value expression:
// its source is the actual literal. The root place is used by this one
// load and the launch descriptor, with one result use. All other group
// values/places are separately censused by the existing local provider.
func(q *typedIRWaitGroupProvider) literalSample(f *IRFunction,block IRBlockID,j,n int,op IRInstr,stmt *ast.GoStmt,defs *typedIRSharedDynamicFrame,valueUses map[IRValueID]int,placeUses map[IRPlaceID]int)(typedIRRecoverSite,typedIRWaitGroupSite,bool){
 var site typedIRRecoverSite;var row typedIRWaitGroupSite
 if q==nil||q.transaction==nil{return site,row,false}
 p,b:=q.transaction.program,q.transaction.bindings
 if !q.literal||f!=q.entry||op.Op!=IRGoClosure||n<0||n>=op.Index||n>=len(op.Places)||n>=len(op.Inputs)||
  verifyTypedIRGoClosureBinding(b,f,op,true)!=nil||stmt==nil{return site,row,false}
 lit,ok:=ast.Unparen(stmt.Call.Fun).(*ast.FuncLit)
 if !ok{return site,row,false}
 id:=op.Inputs[n];pt,ok:=defs.defs[id];sample:=pt.op
 if !ok||pt.block!=block||pt.at>=j||sample.Op!=IRLoad||sample.Symbol!=0||sample.Instance!=0||sample.Callee!=0||sample.Closure!=0||
  sample.Receiver!=IRReceiverNone||sample.DeclaringReceiver!=0||len(sample.FieldPath)!=0||sample.Spread||sample.Ellipsis||
  sample.Token!=0||sample.Constant!=nil||sample.BoundMask!=0||sample.Index!=0||len(sample.CompositeKeys)!=0||len(sample.SelectCases)!=0||
  len(sample.Inputs)!=0||len(sample.Results)!=1||sample.Results[0]!=id||len(sample.Places)!=1||sample.Places[0]!=op.Places[n]||
  !q.localRecordType(p,sample.Type)||!q.value(f,id,q.record)||f.Values[id].Type!=sample.Type||
  sample.Span!=p.SpanNode(lit)||f.Values[id].Span!=sample.Span||valueUses[id]!=1||placeUses[sample.Places[0]]!=2||
  !typedIRLocalWaitGroupSlot(p,f,q.root,sample.Places[0],p.SpanNode(lit)){return site,row,false}
 site=typedIRRecoverSite{owner:f,block:block,index:pt.at}
 row=typedIRWaitGroupSite{kind:"capture",op:typedIRRecoverCopiedInstruction(sample),rootPlace:f.Places[sample.Places[0]]}
 return site,row,true
}
