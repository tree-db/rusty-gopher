package compiler

import (
 "go/ast"
 "go/types"
 "reflect"
)

// A canonical ordinary slice range state is an internal iteration
// cursor, not a Go value or address observation. Authenticate the
// original range expression and its complete physical state-use
// envelope before excluding it from a census of observable Go values.
// Unknown missing Go types (including other synthetic carriers) are
// not covered by this receipt.
func typedIRClosedOrdinaryRangeState(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,state IRValue)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||p.Function(f.Symbol)!=f||
  f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.Decl==nil||f.Body!=f.Decl.Body||f.Body==nil||
  state.ID==0||int(state.ID)>=len(f.Values)||f.Values[state.ID]!=state||
  state.Type==0||int(state.Type)>=len(p.Types)||state.Span.File==0{return false}
 row:=p.Types[state.Type]
 if row.ID!=state.Type||row.Kind!=IRTypeRangeState||!reflect.DeepEqual(row,IRType{
  ID:state.Type,Kind:IRTypeRangeState,RangeSource:row.RangeSource,RangeKey:row.RangeKey,RangeValue:row.RangeValue,
 }){return false}
 for i,other:=range p.Types[1:]{
  if other.Kind==IRTypeRangeState&&other.RangeSource==row.RangeSource&&other.RangeKey==row.RangeKey&&
   other.RangeValue==row.RangeValue&&IRTypeID(i+1)!=row.ID{return false}
 }
 goType:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
  return p.Types[id].Go
 }
 sourceType,keyType,elementType:=goType(row.RangeSource),goType(row.RangeKey),goType(row.RangeValue)
 if sourceType==nil||keyType==nil||elementType==nil{return false}
 slice,ok:=types.Unalias(sourceType).Underlying().(*types.Slice)
 if !ok||!types.Identical(keyType,types.Typ[types.Int])||!types.Identical(elementType,slice.Elem()){return false}
 // The state is never named Go storage, even if a copied IR attempts
 // to manufacture a slot or Place for the synthetic type.
 for _,symbol:=range p.Symbols[1:]{if symbol.Type==state.Type{return false}}
 for _,place:=range f.Places[1:]{
  if place.Type==state.Type||place.Base==state.ID||place.Index==state.ID{return false}
 }
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil||ix.base.source==nil||ix.base.source.Info==nil||ix.base.source!=p.SourcePackage(f.Package){return false}
 var source *ast.RangeStmt
 occurrences:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  if r,ok:=n.(*ast.RangeStmt);ok&&p.SpanNode(r)==state.Span{source=r;occurrences++}
  return true
 })
 if occurrences!=1||source==nil||irRangeArity(source)!=2{return false}

 var init,next IRInstr
 var initAt,nextAt typedIRStaticCallablePosition
 definitions,uses:=0,0
 for bi,block:=range f.Blocks{
  if bi==0{continue}
  if block.ID!=IRBlockID(bi){return false}
  for j,op:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if op.Callee==state.ID{return false}
   for _,c:=range op.SelectCases{if c.Channel==state.ID||c.Send==state.ID{return false}}
   for _,v:=range op.Results{if v==state.ID{definitions++;init,initAt=op,at}}
   for _,v:=range op.Inputs{if v==state.ID{uses++;next,nextAt=op,at}}
  }
  for _,v:=range block.Term.Inputs{if v==state.ID{return false}}
 }
 if definitions!=1||uses!=1||initAt.block==0||nextAt.block==0||
  len(init.Inputs)!=1||len(next.Results)!=3{return false}
 if !reflect.DeepEqual(init,IRInstr{Op:IRRangeInit,Inputs:[]IRValueID{init.Inputs[0]},
  Results:[]IRValueID{state.ID},Type:state.Type,Index:2,Span:state.Span})||
  !reflect.DeepEqual(next,IRInstr{Op:IRRangeNext,Inputs:[]IRValueID{state.ID},
  Results:next.Results,Type:state.Type,Index:2,Span:state.Span}){return false}
 storage:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:ix.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 sample:=init.Inputs[0]
 if sample==0||int(sample)>=len(f.Values)||f.Values[sample].ID!=sample||f.Values[sample].Type!=row.RangeSource||
  !typedIRMethodSiteIdentical(storage.actual(source.X),sourceType)||
  !storage.value(source.X,sample,sourceType,initAt,0,false){return false}
 seen:=map[IRValueID]bool{state.ID:true}
 for i,id:=range next.Results{
  if id==0||int(id)>=len(f.Values)||seen[id]||f.Values[id].ID!=id||f.Values[id].Span!=state.Span{return false}
  seen[id]=true
  t:=goType(f.Values[id].Type)
  if t==nil{return false}
  if i==0&&!types.Identical(t,types.Typ[types.Bool])||i==1&&f.Values[id].Type!=row.RangeKey||
   i==2&&f.Values[id].Type!=row.RangeValue{return false}
  producer,ok:=ix.producer(id)
  if !ok||ix.positions[id]!=nextAt||!reflect.DeepEqual(producer,next){return false}
 }
 first,last:=f.Blocks[initAt.block],f.Blocks[nextAt.block]
 // Ordinary range lowering allocates next, body, done consecutively
 // before emitting the branch. Do not derive semantic branch order
 // from the very target list being authenticated.
 body,done:=nextAt.block+1,nextAt.block+2
 if body<=nextAt.block||done<=body||int(done)>=len(f.Blocks)||f.Blocks[body].ID!=body||f.Blocks[done].ID!=done{return false}
 if initAt.block==nextAt.block||initAt.index!=len(first.Instrs)-1||nextAt.index!=0||len(last.Instrs)!=1||
  !reflect.DeepEqual(first.Term,IRTerminator{Kind:IRJump,Targets:[]IRBlockID{nextAt.block},Span:state.Span})||
  !reflect.DeepEqual(last.Term,IRTerminator{Kind:IRBranch,Inputs:[]IRValueID{next.Results[0]},Targets:[]IRBlockID{body,done},Span:state.Span})||
  !ix.dominates(initAt,nextAt){return false}
 return true
}
