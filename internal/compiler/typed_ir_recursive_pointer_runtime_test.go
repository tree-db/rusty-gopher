package compiler

import ("go/ast";"go/token";"go/types";"testing")

// A new actual pointer command checks cross-call header copies, nil
// and identity without constructing an ownership cycle. Mutation of
// an allocated cell is visible through its earlier copied header.
func TestTypedIRRecursiveNamedPointerFreshParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
type Link *Link
type A *B
type B *A
func push(old *Link)*Link{ cell:=new(Link); *cell=old; return cell }
func pop(cell *Link)*Link{return *cell}
func main(){
 var zero Link
 var empty *Link
 first:=push(empty)
 second:=push(first)
 var saved Link=second
 println(zero==nil,first==nil,first!=nil,second==first,second!=first,pop(second)==first,pop(second)==nil,pop(first)==nil)
 *second=empty
 println(saved==first,saved==second,pop(saved)!=nil,pop(saved)==nil,pop(first)==nil)
 var left A
 var right B
 x:=new(A)
 y:=new(B)
 *x=y
 var alias B=x
 println(left==nil,right==nil,alias==x,*x==y,*y==nil)
 *x=nil
 println(alias==x,*x==nil,x==nil)
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("fresh recursive pointer checked ordinary source",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("fresh actual ordinary recursive pointer IR",err)}
 typedIRRecursivePointerFreshPhysical(t,p)
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("fresh recursive pointer actual source emission",err)}
 const expected="true false true false true true false true\nfalse true false true true\ntrue true true true true\ntrue true false\n"
 typedIRNumericProductionParityExactStreams(t,"example.test/recursive-named-pointer-live",source,"",expected)
}

type typedIRRecursiveFreshPoint struct{block IRBlockID;row int;op IRInstr}
func typedIRRecursivePointerFreshPhysical(t *testing.T,p *IRProgram){
 t.Helper()
 push:=readableStraightActualFunction(t,p,"push")
 pop:=readableStraightActualFunction(t,p,"pop")
 main:=readableStraightActualFunction(t,p,"main")
 sp:=p.SourcePackage(push.Package)
 if sp==nil||sp.Info==nil||len(push.Params)!=1||len(pop.Params)!=1{t.Fatal("missing actual recursive pointer source owner")}
 info:=sp.Info
 points:=func(fn *IRFunction)map[IRValueID]typedIRRecursiveFreshPoint{
  out:=map[IRValueID]typedIRRecursiveFreshPoint{}
  for _,b:=range fn.Blocks[1:]{for j,op:=range b.Instrs{for _,id:=range op.Results{
   if id==0||out[id].block!=0{t.Fatal("duplicate actual recursive pointer SSA producer")}
   out[id]=typedIRRecursiveFreshPoint{b.ID,j,op}
  }}}
  return out
 }
 // Every sampled original source operand must come from its own
 // physical load, dereference, direct pop call or checked conversion.
 var value func(*IRFunction,map[IRValueID]typedIRRecursiveFreshPoint,IRValueID,ast.Expr,IRBlockID,int)bool
 object:=func(id IRSymbolID)types.Object{if id==0||int(id)>=len(p.Symbols){return nil};return p.Symbols[id].Object}
 symbolPlace:=func(fn *IRFunction,id IRPlaceID,want types.Object)bool{
  if id==0||int(id)>=len(fn.Places)||want==nil{return false}
  pl:=fn.Places[id]
  var actual IRSymbolID
  for _,group:=range [][]IRSymbolID{fn.Params,fn.Locals}{for _,slot:=range group{if object(slot)==want{
   if actual!=0{return false};actual=slot
  }}}
  return actual!=0&&pl.Symbol==actual&&pl.Kind==IRPlaceSymbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&object(pl.Symbol)==want
 }
 value=func(fn *IRFunction,defs map[IRValueID]typedIRRecursiveFreshPoint,id IRValueID,expr ast.Expr,block IRBlockID,before int)bool{
  x:=ast.Unparen(expr);at:=defs[id]
  if id==0||at.block!=block||at.row>=before||len(at.op.Results)!=1||at.op.Results[0]!=id||at.op.Span!=p.SpanNode(x){return false}
  if at.op.Op==IRConvert{
   return len(at.op.Inputs)==1&&len(at.op.Places)==0&&value(fn,defs,at.op.Inputs[0],x,block,at.row)
  }
  switch n:=x.(type){
  case *ast.Ident:
   return at.op.Op==IRLoad&&len(at.op.Inputs)==0&&len(at.op.Places)==1&&symbolPlace(fn,at.op.Places[0],info.Uses[n])
  case *ast.StarExpr:
   if at.op.Op!=IRLoad||len(at.op.Inputs)!=0||len(at.op.Places)!=1{return false}
   place:=at.op.Places[0];if place==0||int(place)>=len(fn.Places){return false}
   row:=fn.Places[place]
   return row.Kind==IRPlaceDeref&&row.Parent==0&&row.Base!=0&&row.Span==p.SpanNode(n)&&value(fn,defs,row.Base,n.X,block,at.row)
  case *ast.CallExpr:
   callee,ok:=ast.Unparen(n.Fun).(*ast.Ident)
   if !ok||info.Uses[callee]!=object(pop.Symbol)||at.op.Op!=IRCall||at.op.Symbol!=pop.Symbol||at.op.Callee!=0||
    len(n.Args)!=1||len(at.op.Inputs)!=1{return false}
   arg:=n.Args[0];actual:=at.op.Inputs[0]
   if value(fn,defs,actual,arg,block,at.row){return true}
   // Lowering samples an implicit named-to-unnamed pointer conversion
   // at the call span, not the identifier span. Join the actual checked
   // formal and original ordered sampled argument independently.
   cv:=defs[actual]
   sig,sigOK:=info.TypeOf(n.Fun).(*types.Signature)
   typeOfValue:=func(id IRValueID)types.Type{
    if id==0||int(id)>=len(fn.Values){return nil};ty:=fn.Values[id].Type
    if ty==0||int(ty)>=len(p.Types){return nil};return p.Types[ty].Go
   }
   if !sigOK||sig.Params().Len()!=1||len(pop.Params)!=1||cv.block!=block||cv.row>=at.row||
    cv.op.Op!=IRConvert||cv.op.Span!=p.SpanNode(n)||len(cv.op.Results)!=1||cv.op.Results[0]!=actual||
    len(cv.op.Inputs)!=1||len(cv.op.Places)!=0||cv.op.Symbol!=0||cv.op.Callee!=0{return false}
   original:=info.TypeOf(arg);formal:=sig.Params().At(0).Type()
   incoming,outgoing:=typeOfValue(cv.op.Inputs[0]),typeOfValue(actual)
   if original==nil||formal==nil||incoming==nil||outgoing==nil||!types.AssignableTo(original,formal)||
    !types.Identical(incoming,original)||!types.Identical(outgoing,formal)||
    object(pop.Params[0])!=sig.Params().At(0){return false}
   pa,aok:=types.Unalias(original).Underlying().(*types.Pointer)
   pb,bok:=types.Unalias(formal).Underlying().(*types.Pointer)
   return aok&&bok&&types.Identical(pa.Elem(),pb.Elem())&&value(fn,defs,cv.op.Inputs[0],arg,block,cv.row)
  }
  return false
 }
 if len(push.Body.List)!=3||len(pop.Body.List)!=1{t.Fatal("different actual pointer helper source statements")}
 decl,ok:=push.Body.List[0].(*ast.AssignStmt);write,ok2:=push.Body.List[1].(*ast.AssignStmt);ret,ok3:=push.Body.List[2].(*ast.ReturnStmt)
 if !ok||!ok2||!ok3||decl.Tok!=token.DEFINE||len(decl.Lhs)!=1||len(decl.Rhs)!=1||len(write.Lhs)!=1||len(write.Rhs)!=1||len(ret.Results)!=1{t.Fatal("different original pointer helper source shape")}
 cell,ok:=decl.Lhs[0].(*ast.Ident);alloc,ok2:=decl.Rhs[0].(*ast.CallExpr);dst,ok3:=write.Lhs[0].(*ast.StarExpr)
 if !ok||!ok2||!ok3{t.Fatal("different original allocated pointer storage")}
 newID,ok:=alloc.Fun.(*ast.Ident);if !ok||info.Uses[newID]!=types.Universe.Lookup("new"){t.Fatal("different source allocation object")}
 cellObj:=info.Defs[cell];if cellObj==nil{t.Fatal("missing actual declared cell object")}
 defs:=points(push)
 var created,initialized,stored typedIRRecursiveFreshPoint
 for _,b:=range push.Blocks[1:]{for j,op:=range b.Instrs{
  at:=typedIRRecursiveFreshPoint{b.ID,j,op}
  if op.Op==IRNew{if created.block!=0||op.Span!=p.SpanNode(alloc)||len(op.Results)!=1||object(op.Symbol)!=types.Universe.Lookup("new"){t.Fatal("different unique actual allocation")};created=at}
  if op.Op==IRStore&&len(op.Places)==1{
   if symbolPlace(push,op.Places[0],cellObj){if initialized.block!=0||op.Span!=p.SpanNode(decl){t.Fatal("different actual cell initialization")};initialized=at}
   if push.Places[op.Places[0]].Kind==IRPlaceDeref{if stored.block!=0||op.Span!=p.SpanNode(write){t.Fatal("different actual dereference store")};stored=at}
  }
 }}
 if created.block==0||initialized.block!=created.block||stored.block!=created.block||created.row>=initialized.row||initialized.row>=stored.row||
  len(initialized.op.Inputs)!=1||initialized.op.Inputs[0]!=created.op.Results[0]||len(stored.op.Inputs)!=1{t.Fatal("different actual allocation/local initialization/store chronology")}
 destination:=push.Places[stored.op.Places[0]]
 if destination.Span!=p.SpanNode(dst)||!value(push,defs,destination.Base,dst.X,stored.block,stored.row)||
  defs[destination.Base].row<=initialized.row{t.Fatal("dereference store does not use actual newly initialized cell")}
 src:=defs[stored.op.Inputs[0]]
 if src.block!=stored.block||src.row>=stored.row||src.op.Op!=IRConvert||src.op.Span!=p.SpanNode(write)||
  len(src.op.Inputs)!=1||!value(push,defs,src.op.Inputs[0],write.Rhs[0],stored.block,src.row){t.Fatal("different actual old pointer store operand")}
 retCount:=0
 for _,b:=range push.Blocks[1:]{if b.Term.Kind==IRReturn{
  retCount++;if b.ID!=initialized.block||b.Term.UseResultSlots||len(b.Term.Inputs)!=1||
   !value(push,defs,b.Term.Inputs[0],ret.Results[0],b.ID,len(b.Instrs))||
   defs[b.Term.Inputs[0]].row<=stored.row{t.Fatal("return does not use actual allocated cell")}
 }}
 if retCount!=1{t.Fatal("different exact push return roster")}
 popRet,ok:=pop.Body.List[0].(*ast.ReturnStmt);if !ok||len(popRet.Results)!=1{t.Fatal("different pop source return")}
 pd:=points(pop);retCount=0
 for _,b:=range pop.Blocks[1:]{if b.Term.Kind==IRReturn{
  retCount++
  if b.Term.UseResultSlots||len(b.Term.Inputs)!=1{t.Fatal("different pop return term")}
  cv:=pd[b.Term.Inputs[0]]
  if cv.block!=b.ID||cv.op.Op!=IRConvert||cv.op.Span!=p.SpanNode(popRet)||len(cv.op.Inputs)!=1||
   !value(pop,pd,cv.op.Inputs[0],popRet.Results[0],b.ID,cv.row){t.Fatal("pop does not dereference its checked original parameter")}
 }}
 if retCount!=1{t.Fatal("different exact pop return roster")}
 md:=points(main)
 nilSource:=func(e ast.Expr)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==types.Universe.Lookup("nil")}
 printCount:=0;used:=map[IRValueID]bool{}
 ast.Inspect(main.Body,func(n ast.Node)bool{
  call,ok:=n.(*ast.CallExpr);if !ok{return true}
  name,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||info.Uses[name]!=types.Universe.Lookup("println"){return true}
  var at typedIRRecursiveFreshPoint
  for _,b:=range main.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRCall&&op.Span==p.SpanNode(call)&&object(op.Symbol)==types.Universe.Lookup("println"){
   if at.block!=0{t.Fatal("duplicate checked println physical site")};at=typedIRRecursiveFreshPoint{b.ID,j,op}
  }}}
  if at.block==0||len(at.op.Inputs)!=len(call.Args){t.Fatal("different actual printed pointer results")}
  previous:=-1
  for j,arg:=range call.Args{
   cmp,ok:=ast.Unparen(arg).(*ast.BinaryExpr);id:=at.op.Inputs[j];sample:=md[id]
   if !ok||used[id]||sample.block!=at.block||sample.row<=previous||sample.row>=at.row||
    sample.op.Span!=p.SpanNode(cmp)||sample.op.Token!=cmp.Op||len(sample.op.Results)!=1||sample.op.Results[0]!=id{t.Fatal("different original ordered printed pointer comparison")}
   used[id]=true;previous=sample.row
   if nilSource(cmp.X)||nilSource(cmp.Y){
    operand:=cmp.X;if nilSource(cmp.X){operand=cmp.Y}
    if sample.op.Op!=IRIsNil||len(sample.op.Inputs)!=1||!value(main,md,sample.op.Inputs[0],operand,at.block,sample.row){
     t.Logf("actual nil comparison source position %+v operand kind %T span %+v checker type %v; printed arg %d, physical block %d row %d %+v",
      p.Compiler.fs.Position(cmp.Pos()),operand,p.SpanNode(operand),info.TypeOf(operand),j,sample.block,sample.row,sample.op)
     ast.Inspect(operand,func(n ast.Node)bool{
      if id,ok:=n.(*ast.Ident);ok{t.Logf("actual checked operand identifier %s span %+v object %v",id.Name,p.SpanNode(id),info.Uses[id])}
      return true
     })
     var dump func(IRValueID,int)
     dump=func(v IRValueID,depth int){
      if v==0||depth>4{return};producer:=md[v]
      t.Logf("actual operand SSA %d block %d row %d op %+v",v,producer.block,producer.row,producer.op)
      if producer.op.Symbol!=0{t.Logf("actual direct operand symbol %d object %v expected pop %d object %v",producer.op.Symbol,object(producer.op.Symbol),pop.Symbol,object(pop.Symbol))}
      for _,id:=range producer.op.Places{if id!=0&&int(id)<len(main.Places){
       place:=main.Places[id];t.Logf("actual operand place %+v object %v",place,object(place.Symbol));dump(place.Base,depth+1)
      }}
      for _,id:=range producer.op.Inputs{dump(id,depth+1)}
     }
     for _,id:=range sample.op.Inputs{dump(id,0)}
     t.Fatal("different exact checked pointer nil comparison operand")
    }
   }else if sample.op.Op!=IRBinary||len(sample.op.Inputs)!=2||
    !value(main,md,sample.op.Inputs[0],cmp.X,at.block,sample.row)||!value(main,md,sample.op.Inputs[1],cmp.Y,at.block,sample.row){
    t.Fatal("different exact checked pointer identity operands")
   }
  }
  printCount++;return true
 })
 if printCount!=4||len(used)!=21{t.Fatal("different actual four println comparison roster",printCount,len(used))}
}
